package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type financeTestEnvelope struct {
	Code     int               `json:"code"`
	Message  string            `json:"message"`
	Reason   string            `json:"reason"`
	Metadata map[string]string `json:"metadata"`
}

func decodeFinanceTestEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) financeTestEnvelope {
	t.Helper()
	var envelope financeTestEnvelope
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	return envelope
}

func newFinanceHandlerTestContext(method, target string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, target, nil)
	return c, recorder
}

func TestParseFinanceListFilter(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(http.MethodGet, "/api/v1/admin/finance/manual-credits")
		filter, ok := parseFinanceListFilter(c, true)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, 1, filter.Page)
		require.Equal(t, 20, filter.PageSize)
		require.Nil(t, filter.UserID)
		require.Nil(t, filter.OperatorID)
		require.Nil(t, filter.StartAt)
		require.Nil(t, filter.EndAt)
		require.Empty(t, filter.Keyword)
		require.Empty(t, filter.Status)
	})

	t.Run("all filters and date boundaries", func(t *testing.T) {
		url := "/api/v1/admin/finance/manual-credits?page=2&page_size=50&user_id=12&operator_id=3" +
			"&start_at=2026-12-16&end_at=2026-12-16&timezone=Asia%2FShanghai&keyword=%20bank%20&status=reversed"
		c, recorder := newFinanceHandlerTestContext(http.MethodGet, url)
		filter, ok := parseFinanceListFilter(c, true)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, 2, filter.Page)
		require.Equal(t, 50, filter.PageSize)
		require.NotNil(t, filter.UserID)
		require.Equal(t, int64(12), *filter.UserID)
		require.NotNil(t, filter.OperatorID)
		require.Equal(t, int64(3), *filter.OperatorID)
		require.Equal(t, "bank", filter.Keyword)
		require.Equal(t, domain.ManualCreditStatusReversed, filter.Status)
		require.NotNil(t, filter.StartAt)
		require.NotNil(t, filter.EndAt)
		require.Equal(t, time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), filter.StartAt.UTC())
		require.Equal(t, time.Date(2026, 12, 16, 15, 59, 59, 999999000, time.UTC), filter.EndAt.UTC())
	})

	t.Run("rfc3339 timestamps", func(t *testing.T) {
		url := "/api/v1/admin/finance/manual-credits?start_at=2026-12-16T08%3A00%3A00%2B08%3A00" +
			"&end_at=2026-12-16T09%3A30%3A00.123456789Z&timezone=UTC"
		c, recorder := newFinanceHandlerTestContext(http.MethodGet, url)
		filter, ok := parseFinanceListFilter(c, true)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), filter.StartAt.UTC())
		require.Equal(t, time.Date(2026, 12, 16, 9, 30, 0, 123456789, time.UTC), filter.EndAt.UTC())
	})

	t.Run("default timezone uses server location", func(t *testing.T) {
		originalLocation := time.Local
		shanghai := time.FixedZone("Asia/Shanghai", 8*3600)
		time.Local = shanghai
		t.Cleanup(func() { time.Local = originalLocation })

		c, recorder := newFinanceHandlerTestContext(http.MethodGet, "/api/v1/admin/finance/manual-credits?start_at=2026-12-16")
		filter, ok := parseFinanceListFilter(c, true)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), filter.StartAt.UTC())
		require.Equal(t, timezone.Location().String(), "Asia/Shanghai")
	})

	t.Run("export ignores pagination", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(
			http.MethodGet,
			"/api/v1/admin/finance/manual-credits/export?page=abc&page_size=9999&user_id=5",
		)
		filter, ok := parseFinanceListFilter(c, false)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, domain.FinanceDefaultPage, filter.Page)
		require.Equal(t, domain.FinanceDefaultPageSize, filter.PageSize)
		require.NotNil(t, filter.UserID)
		require.Equal(t, int64(5), *filter.UserID)
	})

	t.Run("huge page is clamped before offset calculation", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(
			http.MethodGet,
			"/api/v1/admin/finance/manual-credits?page="+strconv.FormatInt(int64(^uint(0)>>1), 10)+"&page_size=1000",
		)
		filter, ok := parseFinanceListFilter(c, true)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Positive(t, filter.Page)
		require.LessOrEqual(t, int64(filter.Page-1)*int64(filter.PageSize), int64(^uint(0)>>1))
	})

	tests := []struct {
		name   string
		query  string
		reason string
	}{
		{name: "page zero", query: "page=0", reason: domain.ErrFinancePageInvalid.Reason},
		{name: "page non numeric", query: "page=abc", reason: domain.ErrFinancePageInvalid.Reason},
		{name: "page negative", query: "page=-1", reason: domain.ErrFinancePageInvalid.Reason},
		{name: "page size zero", query: "page_size=0", reason: domain.ErrFinancePageSizeInvalid.Reason},
		{name: "page size too large", query: "page_size=1001", reason: domain.ErrFinancePageSizeInvalid.Reason},
		{name: "page size non numeric", query: "page_size=20.5", reason: domain.ErrFinancePageSizeInvalid.Reason},
		{name: "user id invalid", query: "user_id=0", reason: domain.ErrFinanceUserIDInvalid.Reason},
		{name: "user id non numeric", query: "user_id=abc", reason: domain.ErrFinanceUserIDInvalid.Reason},
		{name: "operator id invalid", query: "operator_id=-3", reason: domain.ErrFinanceOperatorIDInvalid.Reason},
		{name: "timezone invalid", query: "timezone=Bad%2FZone", reason: domain.ErrFinanceTimezoneInvalid.Reason},
		{name: "start date invalid", query: "start_at=2026-13-01", reason: domain.ErrFinanceTimeInvalid.Reason},
		{name: "end time invalid", query: "end_at=not-a-time", reason: domain.ErrFinanceTimeInvalid.Reason},
		{name: "start after end", query: "start_at=2026-12-17&end_at=2026-12-16", reason: domain.ErrFinanceTimeRangeInvalid.Reason},
		{name: "status invalid", query: "status=done", reason: domain.ErrFinanceStatusInvalid.Reason},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, recorder := newFinanceHandlerTestContext(
				http.MethodGet,
				"/api/v1/admin/finance/manual-credits?"+tc.query,
			)
			_, ok := parseFinanceListFilter(c, true)
			require.False(t, ok)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Equal(t, tc.reason, decodeFinanceTestEnvelope(t, recorder).Reason)
		})
	}
}

func TestRequireFinanceIdempotencyKey(t *testing.T) {
	t.Run("required", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(http.MethodPost, "/api/v1/admin/finance/manual-credits")
		_, ok := requireFinanceIdempotencyKey(c)
		require.False(t, ok)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
		require.Equal(t, "IDEMPOTENCY_KEY_REQUIRED", decodeFinanceTestEnvelope(t, recorder).Reason)
	})

	t.Run("normalizes surrounding whitespace", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(http.MethodPost, "/api/v1/admin/finance/manual-credits")
		c.Request.Header.Set("Idempotency-Key", "  manual-001  ")
		key, ok := requireFinanceIdempotencyKey(c)
		require.True(t, ok)
		require.Equal(t, "manual-001", key)
		require.Equal(t, "manual-001", c.Request.Header.Get("Idempotency-Key"))
		require.Equal(t, http.StatusOK, recorder.Code)
	})

	invalid := []string{
		strings.Repeat("a", 129),
		"bad key",
		"line\nbreak",
		"非ascii",
	}
	for _, raw := range invalid {
		t.Run("invalid "+raw[:min(len(raw), 12)], func(t *testing.T) {
			c, recorder := newFinanceHandlerTestContext(http.MethodPost, "/api/v1/admin/finance/manual-credits")
			c.Request.Header.Set("Idempotency-Key", raw)
			_, ok := requireFinanceIdempotencyKey(c)
			require.False(t, ok)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Equal(t, "IDEMPOTENCY_KEY_INVALID", decodeFinanceTestEnvelope(t, recorder).Reason)
		})
	}
}

func TestParseFinanceCreditID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, raw := range []string{"abc", "0", "-1", ""} {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/finance/manual-credits/"+raw, nil)
		c.Params = gin.Params{{Key: "id", Value: raw}}
		_, ok := parseFinanceCreditID(c)
		require.False(t, ok)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
		require.Equal(t, financeCreditIDInvalidReason, decodeFinanceTestEnvelope(t, recorder).Reason)
	}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/finance/manual-credits/42", nil)
	c.Params = gin.Params{{Key: "id", Value: "42"}}
	creditID, ok := parseFinanceCreditID(c)
	require.True(t, ok)
	require.Equal(t, int64(42), creditID)
}

func TestFinanceHandlerValidationErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewFinanceHandler(nil)
	router := gin.New()
	router.POST("/api/v1/admin/finance/manual-credits", handler.CreateManualCredit)
	router.GET("/api/v1/admin/finance/manual-credits", handler.ListManualCredits)
	router.GET("/api/v1/admin/finance/manual-credits/export", handler.ExportManualCredits)
	router.GET("/api/v1/admin/finance/manual-credits/:id", handler.GetManualCredit)
	router.POST("/api/v1/admin/finance/manual-credits/:id/reverse", handler.ReverseManualCredit)

	tests := []struct {
		name        string
		method      string
		path        string
		key         string
		body        string
		contentType string
		status      int
		reason      string
	}{
		{
			name:        "create missing idempotency key",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			body:        `{"user_id":2,"paid_amount":"10","reason":"r"}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      "IDEMPOTENCY_KEY_REQUIRED",
		},
		{
			name:        "create invalid json",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      financeRequestBodyInvalidReason,
		},
		{
			name:        "create rejects non-json content type",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"0.01","bonus_amount":"0","reason":"r"}`,
			contentType: "text/plain",
			status:      http.StatusBadRequest,
			reason:      financeRequestBodyInvalidReason,
		},
		{
			name:        "create accepts json charset parameter",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"0","bonus_amount":"0","reason":"r"}`,
			contentType: "application/json; charset=utf-8",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceAmountZero.Reason,
		},
		{
			name:        "create accepts omitted content type",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"0","bonus_amount":"0","reason":"r"}`,
			contentType: "",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceAmountZero.Reason,
		},
		{
			name:        "create zero amount",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"0","bonus_amount":"0","reason":"r"}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceAmountZero.Reason,
		},
		{
			name:        "create too precise amount",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"1.123456789","reason":"r"}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceAmountInvalid.Reason,
		},
		{
			name:        "create missing reason",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"10","reason":"  "}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceReasonInvalid.Reason,
		},
		{
			name:        "create reason too long",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits",
			key:         "k-1",
			body:        `{"user_id":2,"paid_amount":"10","reason":"` + strings.Repeat("x", domain.ManualCreditReasonMaxLen+1) + `"}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceReasonInvalid.Reason,
		},
		{
			name:   "list invalid page size",
			method: http.MethodGet,
			path:   "/api/v1/admin/finance/manual-credits?page_size=1001",
			status: http.StatusBadRequest,
			reason: domain.ErrFinancePageSizeInvalid.Reason,
		},
		{
			name:   "list invalid timezone",
			method: http.MethodGet,
			path:   "/api/v1/admin/finance/manual-credits?timezone=Invalid%2FZone",
			status: http.StatusBadRequest,
			reason: domain.ErrFinanceTimezoneInvalid.Reason,
		},
		{
			name:   "detail invalid id",
			method: http.MethodGet,
			path:   "/api/v1/admin/finance/manual-credits/abc",
			status: http.StatusBadRequest,
			reason: financeCreditIDInvalidReason,
		},
		{
			name:        "reverse missing idempotency key",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits/1/reverse",
			body:        `{"reason":"r"}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      "IDEMPOTENCY_KEY_REQUIRED",
		},
		{
			name:        "reverse invalid json",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits/1/reverse",
			key:         "k-1",
			body:        `{`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      financeRequestBodyInvalidReason,
		},
		{
			name:        "reverse blank reason",
			method:      http.MethodPost,
			path:        "/api/v1/admin/finance/manual-credits/1/reverse",
			key:         "k-1",
			body:        `{"reason":"  "}`,
			contentType: "application/json",
			status:      http.StatusBadRequest,
			reason:      domain.ErrFinanceReasonInvalid.Reason,
		},
		{
			name:   "export invalid filter",
			method: http.MethodGet,
			path:   "/api/v1/admin/finance/manual-credits/export?status=pending",
			status: http.StatusBadRequest,
			reason: domain.ErrFinanceStatusInvalid.Reason,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, bytes.NewReader([]byte(tc.body)))
			if tc.contentType != "" {
				request.Header.Set("Content-Type", tc.contentType)
			}
			if tc.key != "" {
				request.Header.Set("Idempotency-Key", tc.key)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			require.Equal(t, tc.status, recorder.Code, recorder.Body.String())
			envelope := decodeFinanceTestEnvelope(t, recorder)
			require.Equal(t, tc.reason, envelope.Reason)
		})
	}
}

func TestDecodeFinanceIdempotentData(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	original := dto.ManualCreditFromDomain(&domain.ManualCredit{
		ID:               17,
		UserID:           22,
		UserEmail:        "user@example.com",
		UserUsername:     "user",
		PaidAmount:       decimal.RequireFromString("10"),
		BonusAmount:      decimal.RequireFromString("2"),
		Reason:           "线下转账",
		Reference:        "BANK-001",
		IdempotencyKey:   "manual-017",
		OperatorID:       1,
		OperatorUsername: "admin",
		Status:           domain.ManualCreditStatusCompleted,
		CreatedAt:        createdAt,
	})
	require.Same(t, original, decodeFinanceIdempotentData[dto.ManualCredit](original))

	encoded, err := json.Marshal(original)
	require.NoError(t, err)
	var stored any
	require.NoError(t, json.Unmarshal(encoded, &stored))
	replayed, ok := decodeFinanceIdempotentData[dto.ManualCredit](stored).(*dto.ManualCredit)
	require.True(t, ok)
	require.Equal(t, original, replayed)

	detailOriginal := &dto.ManualCreditDetail{
		Record: *original,
		Before: dto.BalanceSnapshot{
			Balance:      "0.00000000",
			PaidBalance:  "0.00000000",
			BonusBalance: "0.00000000",
		},
		After: dto.BalanceSnapshot{
			Balance:      "12.00000000",
			PaidBalance:  "10.00000000",
			BonusBalance: "2.00000000",
		},
		Operations: []dto.FinancialOperation{
			{
				ID:               1,
				OperationType:    domain.FinancialOperationTypeManualCredit,
				OperatorID:       1,
				OperatorUsername: "admin",
				TargetUserID:     22,
				ManualCreditID:   17,
				PaidDelta:        "10.00000000",
				BonusDelta:       "2.00000000",
				PaidBefore:       "0.00000000",
				BonusBefore:      "0.00000000",
				PaidAfter:        "10.00000000",
				BonusAfter:       "2.00000000",
				Reason:           "线下转账",
				CreatedAt:        createdAt,
			},
		},
	}
	encoded, err = json.Marshal(detailOriginal)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(encoded, &stored))
	detailReplayed, ok := decodeFinanceIdempotentData[dto.ManualCreditDetail](stored).(*dto.ManualCreditDetail)
	require.True(t, ok)
	require.Equal(t, detailOriginal, detailReplayed)
}
