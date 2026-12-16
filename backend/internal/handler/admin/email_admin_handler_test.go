package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type emailAdminTestSettingRepo struct {
	mu     sync.RWMutex
	values map[string]string
}

func newEmailAdminTestSettingRepo() *emailAdminTestSettingRepo {
	return &emailAdminTestSettingRepo{values: map[string]string{
		service.SettingKeySiteName: "Sub2API",
	}}
}

func (r *emailAdminTestSettingRepo) Get(_ context.Context, key string) (*service.Setting, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: value}, nil
}

func (r *emailAdminTestSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	setting, err := r.Get(ctx, key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (r *emailAdminTestSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}

func (r *emailAdminTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (r *emailAdminTestSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *emailAdminTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]string, len(r.values))
	for key, value := range r.values {
		result[key] = value
	}
	return result, nil
}

func (r *emailAdminTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type emailAdminTestStatsRepo struct {
	mu   sync.Mutex
	rows []service.EmailSendStat
}

func (r *emailAdminTestStatsRepo) Record(_ context.Context, stat service.EmailSendStat) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = append(r.rows, stat)
	return nil
}

func (r *emailAdminTestStatsRepo) ListRange(_ context.Context, startDate, endDate string) ([]service.EmailSendStat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]service.EmailSendStat, 0, len(r.rows))
	for _, row := range r.rows {
		if row.Date < startDate || row.Date > endDate {
			continue
		}
		result = append(result, row)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Date != result[j].Date {
			return result[i].Date < result[j].Date
		}
		return result[i].Purpose < result[j].Purpose
	})
	return result, nil
}

type emailAdminEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

func newEmailAdminTestRouter(t *testing.T) (*gin.Engine, *emailAdminTestStatsRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	settingRepo := newEmailAdminTestSettingRepo()
	statsRepo := &emailAdminTestStatsRepo{}
	emailService := service.NewEmailService(settingRepo, nil)
	emailService.SetEmailSendStatisticsRepository(statsRepo)
	handler := NewEmailAdminHandler(emailService)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		role := c.GetHeader("X-Test-Role")
		if role == "" {
			role = service.RoleAdmin
		}
		c.Set(string(middleware.ContextKeyUserRole), role)
		c.Next()
	})
	group := router.Group("/api/v1/admin/email")
	group.GET("/templates", handler.ListTemplates)
	group.GET("/templates/:key", handler.GetTemplate)
	group.PUT("/templates/:key", handler.UpdateTemplate)
	group.POST("/templates/:key/restore", handler.RestoreTemplate)
	group.POST("/templates/:key/preview", handler.PreviewTemplate)
	group.GET("/layout", handler.GetLayout)
	group.PUT("/layout", handler.UpdateLayout)
	group.GET("/routing", handler.GetRouting)
	group.PUT("/routing", handler.UpdateRouting)
	group.GET("/resend/config", handler.GetResendConfig)
	group.PUT("/resend/config", handler.UpdateResendConfig)
	group.GET("/resend/quota", handler.GetResendQuota)
	group.PUT("/resend/quota", handler.UpdateResendQuota)
	group.GET("/statistics", handler.GetStatistics)
	return router, statsRepo
}

func doEmailAdminRequest(
	t *testing.T,
	router *gin.Engine,
	method string,
	path string,
	body string,
	role string,
) (int, emailAdminEnvelope) {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if role != "" {
		req.Header.Set("X-Test-Role", role)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	var envelope emailAdminEnvelope
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), "body=%s", recorder.Body.String())
	return recorder.Code, envelope
}

func TestEmailAdminHandlerRequiresAdminRole(t *testing.T) {
	router, _ := newEmailAdminTestRouter(t)
	status, envelope := doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/templates", "", "user")
	require.Equal(t, http.StatusForbidden, status)
	require.Equal(t, http.StatusForbidden, envelope.Code)
}

func TestEmailAdminHandlerTemplateLifecycle(t *testing.T) {
	router, _ := newEmailAdminTestRouter(t)

	status, envelope := doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/templates", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var list struct {
		Items   []service.EmailTemplateDetail `json:"items"`
		Locales []string                      `json:"locales"`
	}
	require.NoError(t, json.Unmarshal(envelope.Data, &list))
	require.Len(t, list.Items, 7)
	require.ElementsMatch(t, []string{"zh", "en"}, list.Locales)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/templates/verify",
		`{"subject":"[{{.site_name}}] Hi {{.recipient_name}}","body":"<p>{{.verification_code}}</p>"}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var updated service.EmailTemplateDetail
	require.NoError(t, json.Unmarshal(envelope.Data, &updated))
	require.True(t, updated.IsCustom)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/admin/email/templates/verify/preview",
		`{"locale":"en","variables":{"verification_code":"<b>123456</b>"}}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var preview service.EmailTemplatePreview
	require.NoError(t, json.Unmarshal(envelope.Data, &preview))
	require.Contains(t, preview.Subject, "Hi Alex")
	require.Contains(t, preview.HTML, `&lt;b&gt;123456&lt;/b&gt;`)
	require.NotContains(t, preview.HTML, `<b>123456</b>`)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/admin/email/templates/verify/preview",
		`{"locale":"en","trusted_html":{}}`,
		"",
	)
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, "INVALID_EMAIL_TEMPLATE", envelope.Reason)

	status, envelope = doEmailAdminRequest(t, router, http.MethodPost, "/api/v1/admin/email/templates/verify/restore", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var restored service.EmailTemplateDetail
	require.NoError(t, json.Unmarshal(envelope.Data, &restored))
	require.False(t, restored.IsCustom)

	status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/templates/unknown", "", "")
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, "INVALID_EMAIL_TEMPLATE", envelope.Reason)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/templates/verify",
		"{\"subject\":\"line1\\nline2\",\"body\":\"<p>ok</p>\"}",
		"",
	)
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, "INVALID_EMAIL_TEMPLATE", envelope.Reason)
}

func TestEmailAdminHandlerLayoutRoutingAndResend(t *testing.T) {
	router, _ := newEmailAdminTestRouter(t)

	status, envelope := doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/layout",
		`{"brand":"Brand","footer":"Sent by {{.site_name}}"}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var layout service.EmailLayout
	require.NoError(t, json.Unmarshal(envelope.Data, &layout))
	require.Equal(t, "Brand", layout.Brand)

	status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/layout", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/routing",
		`{"global":"resend","purposes":{"verify":"smtp","reset":""}}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var routing service.EmailPurposeRouting
	require.NoError(t, json.Unmarshal(envelope.Data, &routing))
	require.Equal(t, "resend", routing.Global)
	require.Equal(t, "smtp", routing.Purposes["verify"])
	require.Empty(t, routing.Purposes["reset"])
	require.Len(t, routing.Purposes, 8)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/routing",
		`{"global":"invalid"}`,
		"",
	)
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, "INVALID_EMAIL_ROUTING", envelope.Reason)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/resend/config",
		`{"api_key":"re_top_secret","from":"noreply@mail.example.com","reply_to":"reply@mail.example.com"}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	require.NotContains(t, string(envelope.Data), "re_top_secret")
	var resendView service.ResendConfigView
	require.NoError(t, json.Unmarshal(envelope.Data, &resendView))
	require.True(t, resendView.APIKeyConfigured)
	require.Equal(t, "noreply@mail.example.com", resendView.From)

	status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/resend/config", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	require.NotContains(t, string(envelope.Data), "re_top_secret")

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/resend/quota",
		`{"daily":200,"monthly":5000}`,
		"",
	)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var quota service.ResendQuota
	require.NoError(t, json.Unmarshal(envelope.Data, &quota))
	require.Equal(t, int64(200), quota.Daily)
	require.Equal(t, int64(5000), quota.Monthly)

	status, _ = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/resend/quota",
		`{"daily":200}`,
		"",
	)
	require.Equal(t, http.StatusBadRequest, status)

	status, envelope = doEmailAdminRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/email/resend/quota",
		`{"daily":-1,"monthly":1}`,
		"",
	)
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, "INVALID_RESEND_QUOTA", envelope.Reason)
}

func TestEmailAdminHandlerStatisticsDaysValidationAndShape(t *testing.T) {
	router, statsRepo := newEmailAdminTestRouter(t)
	now := time.Now()
	today := now.Format("2006-01-02")
	statsRepo.rows = []service.EmailSendStat{
		{Date: today, Purpose: service.EmailPurposeVerify, Provider: service.EmailProviderSMTP, Delivered: 3, Failed: 1},
		{Date: today, Purpose: service.EmailPurposeUsage, Provider: service.EmailProviderResend, Delivered: 2, Failed: 0},
	}

	status, envelope := doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/statistics?days=7", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	var stats service.EmailStatistics
	require.NoError(t, json.Unmarshal(envelope.Data, &stats))
	require.Equal(t, today, stats.EndDate)
	require.Equal(t, now.AddDate(0, 0, -6).Format("2006-01-02"), stats.StartDate)
	require.Equal(t, int64(5), stats.Today.Delivered)
	require.Equal(t, int64(1), stats.Today.Failed)
	require.Equal(t, int64(2), stats.ResendToday.Delivered)
	require.Len(t, stats.Purposes, 2)
	require.Len(t, stats.Daily, 2)

	status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/statistics", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	require.NoError(t, json.Unmarshal(envelope.Data, &stats))
	require.Equal(t, now.AddDate(0, 0, -13).Format("2006-01-02"), stats.StartDate)

	status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/statistics?days=500", "", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 0, envelope.Code)
	require.NoError(t, json.Unmarshal(envelope.Data, &stats))
	require.Equal(t, now.AddDate(0, 0, -89).Format("2006-01-02"), stats.StartDate)

	for _, bad := range []string{"0", "-3", "abc"} {
		status, envelope = doEmailAdminRequest(t, router, http.MethodGet, "/api/v1/admin/email/statistics?days="+bad, "", "")
		require.Equal(t, http.StatusBadRequest, status, "days=%s", bad)
		require.True(t, strings.Contains(envelope.Message, "Invalid days"))
	}
}
