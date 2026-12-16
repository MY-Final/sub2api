package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type adminInviteCodeRepoStub struct {
	service.InviteCodeRepository

	mu sync.Mutex

	items        map[int64]*domain.InviteCode
	nextID       int64
	claims       map[int64][]domain.InviteCodeClaim
	users        map[int64]bool
	listItems    []domain.InviteCode
	listResult   *pagination.PaginationResult
	listSummary  domain.InviteCodeSummary
	claimsResult *pagination.PaginationResult

	lastFilter       domain.InviteCodeListFilter
	lastListParams   pagination.PaginationParams
	lastClaimsID     int64
	lastClaimsParams pagination.PaginationParams
}

func newAdminInviteCodeRepoStub() *adminInviteCodeRepoStub {
	return &adminInviteCodeRepoStub{
		items:  make(map[int64]*domain.InviteCode),
		nextID: 1,
		claims: make(map[int64][]domain.InviteCodeClaim),
		users:  make(map[int64]bool),
	}
}

func cloneAdminInviteCodeTest(item *domain.InviteCode) *domain.InviteCode {
	if item == nil {
		return nil
	}
	clone := *item
	if item.StartsAt != nil {
		value := *item.StartsAt
		clone.StartsAt = &value
	}
	if item.EndsAt != nil {
		value := *item.EndsAt
		clone.EndsAt = &value
	}
	if item.InviterUserID != nil {
		value := *item.InviterUserID
		clone.InviterUserID = &value
	}
	return &clone
}

func (r *adminInviteCodeRepoStub) Create(
	_ context.Context,
	input *domain.CreateInviteCodeInput,
	actorID int64,
) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.Code == input.Code {
			return nil, domain.ErrInviteCodeExists
		}
	}
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	item := &domain.InviteCode{
		ID:                 r.nextID,
		Code:               input.Code,
		Name:               input.Name,
		CampaignTag:        input.CampaignTag,
		Remark:             input.Remark,
		Enabled:            input.Enabled,
		MaxClaims:          input.MaxClaims,
		StartsAt:           input.StartsAt,
		EndsAt:             input.EndsAt,
		InviteeBonusReward: input.InviteeBonusReward,
		InviterBonusReward: input.InviterBonusReward,
		InviterUserID:      input.InviterUserID,
		CreatedBy:          actorID,
		CreatedByUsername:  "admin",
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if input.InviterUserID != nil && r.users[*input.InviterUserID] {
		item.InviterUsername = "helper"
	}
	r.nextID++
	r.items[item.ID] = cloneAdminInviteCodeTest(item)
	return cloneAdminInviteCodeTest(item), nil
}

func (r *adminInviteCodeRepoStub) GetByID(_ context.Context, id int64) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, domain.ErrInviteCodeNotFound
	}
	return cloneAdminInviteCodeTest(item), nil
}

func (r *adminInviteCodeRepoStub) List(
	_ context.Context,
	filter domain.InviteCodeListFilter,
	params pagination.PaginationParams,
) ([]domain.InviteCode, *pagination.PaginationResult, domain.InviteCodeSummary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastFilter = filter
	r.lastListParams = params
	items := make([]domain.InviteCode, 0, len(r.listItems))
	for i := range r.listItems {
		items = append(items, *cloneAdminInviteCodeTest(&r.listItems[i]))
	}
	result := &pagination.PaginationResult{}
	if r.listResult != nil {
		copied := *r.listResult
		result = &copied
	}
	return items, result, r.listSummary, nil
}

func (r *adminInviteCodeRepoStub) Update(
	_ context.Context,
	id int64,
	input domain.UpdateInviteCodeInput,
) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, domain.ErrInviteCodeNotFound
	}
	if input.CodeProvided && domain.NormalizeInviteCode(input.Code) != item.Code {
		return nil, domain.ErrInviteCodeImmutable
	}
	if input.MaxClaims > 0 && input.MaxClaims < item.ClaimedCount {
		return nil, domain.ErrInviteCodeLimitBelowClaimed
	}
	item.Name = input.Name
	item.CampaignTag = input.CampaignTag
	item.Remark = input.Remark
	item.Enabled = input.Enabled
	item.MaxClaims = input.MaxClaims
	item.StartsAt = input.StartsAt
	item.EndsAt = input.EndsAt
	item.InviteeBonusReward = input.InviteeBonusReward
	item.InviterBonusReward = input.InviterBonusReward
	item.InviterUserID = input.InviterUserID
	if input.InviterUserID != nil && r.users[*input.InviterUserID] {
		item.InviterUsername = "helper"
	} else {
		item.InviterUsername = ""
	}
	item.UpdatedAt = item.UpdatedAt.Add(time.Minute)
	return cloneAdminInviteCodeTest(item), nil
}

func (r *adminInviteCodeRepoStub) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return domain.ErrInviteCodeNotFound
	}
	if len(r.claims[id]) > 0 {
		return domain.ErrInviteCodeHasClaims
	}
	delete(r.items, id)
	return nil
}

func (r *adminInviteCodeRepoStub) ListClaims(
	_ context.Context,
	inviteCodeID int64,
	params pagination.PaginationParams,
) ([]domain.InviteCodeClaim, *pagination.PaginationResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[inviteCodeID]; !ok {
		return nil, nil, domain.ErrInviteCodeNotFound
	}
	r.lastClaimsID = inviteCodeID
	r.lastClaimsParams = params
	items := append([]domain.InviteCodeClaim(nil), r.claims[inviteCodeID]...)
	result := &pagination.PaginationResult{}
	if r.claimsResult != nil {
		copied := *r.claimsResult
		result = &copied
	}
	return items, result, nil
}

func (r *adminInviteCodeRepoStub) UserExists(_ context.Context, userID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.users[userID], nil
}

type adminInviteCodeResponseEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

func decodeAdminInviteCodeEnvelope(t *testing.T, body []byte) adminInviteCodeResponseEnvelope {
	t.Helper()
	var envelope adminInviteCodeResponseEnvelope
	require.NoError(t, json.Unmarshal(body, &envelope), string(body))
	return envelope
}

func newAdminInviteCodeTestRouter(
	h *InviteCodeHandler,
	operatorID int64,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if operatorID > 0 {
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: operatorID})
		}
		c.Next()
	})
	router.GET("/api/v1/admin/invite-codes", h.List)
	router.POST("/api/v1/admin/invite-codes", h.Create)
	router.GET("/api/v1/admin/invite-codes/:id", h.GetByID)
	router.PUT("/api/v1/admin/invite-codes/:id", h.Update)
	router.DELETE("/api/v1/admin/invite-codes/:id", h.Delete)
	router.GET("/api/v1/admin/invite-codes/:id/claims", h.ListClaims)
	return router
}

func performAdminInviteCodeRequest(
	router *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestAdminInviteCodeHandler_Create(t *testing.T) {
	repo := newAdminInviteCodeRepoStub()
	repo.users[2] = true
	router := newAdminInviteCodeTestRouter(
		NewInviteCodeHandler(service.NewInviteCodeService(repo, nil, nil, nil)),
		9,
	)

	createBody := `{
		"code": " WINTER-2026 ",
		"name": " 冬季活动 ",
		"campaign_tag": " winter ",
		"remark": "备注",
		"enabled": true,
		"max_claims": 10,
		"starts_at": "2026-12-16T08:00:00+08:00",
		"ends_at": "2026-12-17T00:00:00Z",
		"inviter_user_id": 2,
		"invitee_bonus_reward": "5",
		"inviter_bonus_reward": "2.5"
	}`
	recorder := performAdminInviteCodeRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/invite-codes",
		createBody,
	)
	require.Equal(t, http.StatusOK, recorder.Code)
	envelope := decodeAdminInviteCodeEnvelope(t, recorder.Body.Bytes())
	require.Zero(t, envelope.Code)
	var created dto.InviteCode
	require.NoError(t, json.Unmarshal(envelope.Data, &created))
	require.Equal(t, int64(1), created.ID)
	require.Equal(t, "winter-2026", created.Code)
	require.Equal(t, "冬季活动", created.Name)
	require.Equal(t, "winter", created.CampaignTag)
	require.Equal(t, "备注", created.Remark)
	require.True(t, created.Enabled)
	require.Equal(t, int64(10), created.MaxClaims)
	require.Zero(t, created.ClaimedCount)
	require.NotNil(t, created.RemainingClaims)
	require.Equal(t, int64(10), *created.RemainingClaims)
	require.False(t, created.Unlimited)
	require.Equal(t, "5.00000000", created.InviteeBonusReward)
	require.Equal(t, "2.50000000", created.InviterBonusReward)
	require.NotNil(t, created.InviterUserID)
	require.Equal(t, int64(2), *created.InviterUserID)
	require.Equal(t, "helper", created.InviterUsername)
	require.Equal(t, int64(9), created.CreatedBy)
	require.Equal(t, "admin", created.CreatedByUsername)
	require.Equal(t, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), created.StartsAt.UTC())
	require.Equal(t, time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), created.EndsAt.UTC())

	duplicate := performAdminInviteCodeRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/invite-codes",
		createBody,
	)
	require.Equal(t, http.StatusConflict, duplicate.Code)
	require.Equal(t, "INVITE_CODE_EXISTS", decodeAdminInviteCodeEnvelope(t, duplicate.Body.Bytes()).Reason)

	invalidCases := []struct {
		name       string
		body       string
		wantStatus int
		wantReason string
	}{
		{
			name:       "claimed count read only",
			body:       `{"code":"read-only","name":"活动","claimed_count":0}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_CLAIMED_COUNT_READ_ONLY",
		},
		{
			name:       "invalid reward",
			body:       `{"code":"bad-reward","name":"活动","invitee_bonus_reward":"1.123456789"}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
		{
			name:       "missing inviter",
			body:       `{"code":"missing-inviter","name":"活动","inviter_user_id":999}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
		{
			name:       "invalid code syntax",
			body:       `{"code":"A!","name":"活动"}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
		{
			name:       "blank name",
			body:       `{"code":"blank-name","name":"   "}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
		{
			name:       "invalid time window",
			body:       `{"code":"bad-window","name":"活动","starts_at":"2026-12-17T00:00:00Z","ends_at":"2026-12-16T00:00:00Z"}`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
		{
			name:       "invalid json",
			body:       `{"code":`,
			wantStatus: http.StatusBadRequest,
			wantReason: "INVITE_CODE_INVALID",
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			response := performAdminInviteCodeRequest(
				router,
				http.MethodPost,
				"/api/v1/admin/invite-codes",
				tc.body,
			)
			require.Equal(t, tc.wantStatus, response.Code)
			require.Equal(t, tc.wantReason, decodeAdminInviteCodeEnvelope(t, response.Body.Bytes()).Reason)
		})
	}

	generated := performAdminInviteCodeRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/invite-codes",
		`{"name":"自动生成"}`,
	)
	require.Equal(t, http.StatusOK, generated.Code)
	var generatedItem dto.InviteCode
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, generated.Body.Bytes()).Data,
		&generatedItem,
	))
	require.Len(t, generatedItem.Code, domain.InviteCodeGeneratedLength)
	_, err := domain.ValidateInviteCode(generatedItem.Code)
	require.NoError(t, err)
}

func TestAdminInviteCodeHandler_CreateRequiresAdminSubject(t *testing.T) {
	repo := newAdminInviteCodeRepoStub()
	router := newAdminInviteCodeTestRouter(
		NewInviteCodeHandler(service.NewInviteCodeService(repo, nil, nil, nil)),
		0,
	)
	recorder := performAdminInviteCodeRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/invite-codes",
		`{"code":"winter-2026","name":"活动"}`,
	)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestAdminInviteCodeHandler_ListAndGet(t *testing.T) {
	repo := newAdminInviteCodeRepoStub()
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	repo.listItems = []domain.InviteCode{
		{
			ID:                 1,
			Code:               "winter-2026",
			Name:               "冬季活动",
			CampaignTag:        "winter",
			Enabled:            true,
			MaxClaims:          10,
			ClaimedCount:       3,
			InviteeBonusReward: decimal.RequireFromString("5"),
			InviterBonusReward: decimal.RequireFromString("2"),
			CreatedBy:          1,
			CreatedByUsername:  "admin",
			CreatedAt:          createdAt,
			UpdatedAt:          createdAt,
		},
	}
	repo.listResult = &pagination.PaginationResult{
		Total:    1,
		Page:     2,
		PageSize: 10,
		Pages:    1,
	}
	repo.listSummary = domain.InviteCodeSummary{
		TotalCodes:     1,
		EnabledCount:   1,
		TotalClaimed:   3,
		UnlimitedCount: 0,
	}
	repo.items[1] = cloneAdminInviteCodeTest(&repo.listItems[0])
	router := newAdminInviteCodeTestRouter(
		NewInviteCodeHandler(service.NewInviteCodeService(repo, nil, nil, nil)),
		9,
	)

	recorder := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes?page=2&page_size=10&keyword=Winter&enabled=true&campaign_tag=winter&start_at=2026-12-01&end_at=2026-12-31&timezone=Asia%2FShanghai",
		"",
	)
	require.Equal(t, http.StatusOK, recorder.Code)
	var list dto.InviteCodeList
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, recorder.Body.Bytes()).Data,
		&list,
	))
	require.Equal(t, int64(1), list.Total)
	require.Equal(t, 2, list.Page)
	require.Equal(t, 10, list.PageSize)
	require.Equal(t, 1, list.Pages)
	require.Equal(t, dto.InviteCodeSummary{
		TotalCodes:     1,
		EnabledCount:   1,
		TotalClaimed:   3,
		UnlimitedCount: 0,
	}, list.Summary)
	require.Len(t, list.Items, 1)
	require.Equal(t, "5.00000000", list.Items[0].InviteeBonusReward)
	require.Equal(t, "2.00000000", list.Items[0].InviterBonusReward)
	require.NotNil(t, list.Items[0].RemainingClaims)
	require.Equal(t, int64(7), *list.Items[0].RemainingClaims)

	require.Equal(t, "Winter", repo.lastFilter.Keyword)
	require.NotNil(t, repo.lastFilter.Enabled)
	require.True(t, *repo.lastFilter.Enabled)
	require.Equal(t, "winter", repo.lastFilter.CampaignTag)
	require.NotNil(t, repo.lastFilter.CreatedFrom)
	require.Equal(t, time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC), *repo.lastFilter.CreatedFrom)
	require.NotNil(t, repo.lastFilter.CreatedTo)
	require.Equal(t, time.Date(2026, 12, 31, 15, 59, 59, 999999999, time.UTC), *repo.lastFilter.CreatedTo)
	require.Equal(t, 2, repo.lastListParams.Page)
	require.Equal(t, 10, repo.lastListParams.PageSize)

	for _, query := range []string{
		"enabled=maybe",
		"timezone=Bad%2FZone",
		"start_at=bad",
		"end_at=bad",
		"start_at=2026-12-31&end_at=2026-12-01",
	} {
		bad := performAdminInviteCodeRequest(
			router,
			http.MethodGet,
			"/api/v1/admin/invite-codes?"+query,
			"",
		)
		require.Equal(t, http.StatusBadRequest, bad.Code, query)
		require.Equal(t, "INVITE_CODE_INVALID", decodeAdminInviteCodeEnvelope(t, bad.Body.Bytes()).Reason, query)
	}

	detail := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes/1",
		"",
	)
	require.Equal(t, http.StatusOK, detail.Code)
	var item dto.InviteCode
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, detail.Body.Bytes()).Data,
		&item,
	))
	require.Equal(t, "winter-2026", item.Code)

	missing := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes/999",
		"",
	)
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Equal(t, "INVITE_CODE_NOT_FOUND", decodeAdminInviteCodeEnvelope(t, missing.Body.Bytes()).Reason)

	invalidID := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes/abc",
		"",
	)
	require.Equal(t, http.StatusBadRequest, invalidID.Code)
	require.Equal(t, "INVITE_CODE_INVALID", decodeAdminInviteCodeEnvelope(t, invalidID.Body.Bytes()).Reason)
}

func TestAdminInviteCodeHandler_Update(t *testing.T) {
	repo := newAdminInviteCodeRepoStub()
	repo.users[2] = true
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	repo.items[1] = &domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "旧名称",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		ClaimedCount:       3,
		InviteeBonusReward: decimal.Zero,
		InviterBonusReward: decimal.Zero,
		CreatedBy:          1,
		CreatedByUsername:  "admin",
		CreatedAt:          createdAt,
		UpdatedAt:          createdAt,
	}
	router := newAdminInviteCodeTestRouter(
		NewInviteCodeHandler(service.NewInviteCodeService(repo, nil, nil, nil)),
		9,
	)

	readOnly := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{"code":"winter-2026","name":"新名称","enabled":true,"max_claims":10,"claimed_count":3,"invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusBadRequest, readOnly.Code)
	require.Equal(t, "INVITE_CODE_CLAIMED_COUNT_READ_ONLY", decodeAdminInviteCodeEnvelope(t, readOnly.Body.Bytes()).Reason)

	immutable := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{"code":"spring-2026","name":"新名称","enabled":true,"max_claims":10,"invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusBadRequest, immutable.Code)
	require.Equal(t, "INVITE_CODE_IMMUTABLE", decodeAdminInviteCodeEnvelope(t, immutable.Body.Bytes()).Reason)

	belowClaimed := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{"code":"winter-2026","name":"新名称","enabled":true,"max_claims":2,"invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusConflict, belowClaimed.Code)
	require.Equal(t, "INVITE_CODE_LIMIT_BELOW_CLAIMED", decodeAdminInviteCodeEnvelope(t, belowClaimed.Body.Bytes()).Reason)

	invalidWindow := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{"code":"winter-2026","name":"新名称","enabled":true,"max_claims":10,"starts_at":"2026-12-17T00:00:00Z","ends_at":"2026-12-16T00:00:00Z","invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusBadRequest, invalidWindow.Code)
	require.Equal(t, "INVITE_CODE_INVALID", decodeAdminInviteCodeEnvelope(t, invalidWindow.Body.Bytes()).Reason)

	updated := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{
			"code":" WINTER-2026 ",
			"name":"新名称",
			"campaign_tag":"winter-new",
			"remark":"更新备注",
			"enabled":false,
			"max_claims":3,
			"starts_at":"2026-12-16T00:00:00Z",
			"ends_at":null,
			"inviter_user_id":2,
			"invitee_bonus_reward":"1",
			"inviter_bonus_reward":"0.5"
		}`,
	)
	require.Equal(t, http.StatusOK, updated.Code)
	var item dto.InviteCode
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, updated.Body.Bytes()).Data,
		&item,
	))
	require.Equal(t, "winter-2026", item.Code)
	require.Equal(t, "新名称", item.Name)
	require.Equal(t, "winter-new", item.CampaignTag)
	require.Equal(t, "更新备注", item.Remark)
	require.False(t, item.Enabled)
	require.Equal(t, int64(3), item.MaxClaims)
	require.Equal(t, int64(3), item.ClaimedCount)
	require.NotNil(t, item.RemainingClaims)
	require.Equal(t, int64(0), *item.RemainingClaims)
	require.Equal(t, "1.00000000", item.InviteeBonusReward)
	require.Equal(t, "0.50000000", item.InviterBonusReward)
	require.NotNil(t, item.InviterUserID)
	require.Equal(t, int64(2), *item.InviterUserID)
	require.Equal(t, "helper", item.InviterUsername)
	require.NotNil(t, item.StartsAt)
	require.Nil(t, item.EndsAt)

	unlimited := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/1",
		`{"code":"winter-2026","name":"不限量","enabled":true,"max_claims":0,"invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusOK, unlimited.Code)
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, unlimited.Body.Bytes()).Data,
		&item,
	))
	require.True(t, item.Unlimited)
	require.Nil(t, item.RemainingClaims)
	require.Equal(t, int64(3), item.ClaimedCount)

	missing := performAdminInviteCodeRequest(
		router,
		http.MethodPut,
		"/api/v1/admin/invite-codes/999",
		`{"code":"missing-code","name":"不存在","enabled":true,"max_claims":1,"invitee_bonus_reward":"0","inviter_bonus_reward":"0"}`,
	)
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Equal(t, "INVITE_CODE_NOT_FOUND", decodeAdminInviteCodeEnvelope(t, missing.Body.Bytes()).Reason)
}

func TestAdminInviteCodeHandler_DeleteAndClaims(t *testing.T) {
	repo := newAdminInviteCodeRepoStub()
	repo.items[1] = &domain.InviteCode{ID: 1, Code: "with-claim", Name: "有领取", MaxClaims: 5, ClaimedCount: 1}
	repo.items[2] = &domain.InviteCode{ID: 2, Code: "without-claim", Name: "无领取"}
	inviterID := int64(7)
	claimedAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	repo.claims[1] = []domain.InviteCodeClaim{
		{
			ID:                  11,
			InviteCodeID:        1,
			UserID:              3,
			Username:            "new-user",
			Email:               "new@example.com",
			InviterUserID:       &inviterID,
			InviterUsername:     "helper",
			ClaimedAt:           claimedAt,
			RewardStatus:        domain.InviteCodeRewardStatusCredited,
			InviteeRewardAmount: decimal.RequireFromString("5"),
			InviterRewardAmount: decimal.RequireFromString("2"),
		},
	}
	repo.claimsResult = &pagination.PaginationResult{
		Total:    1,
		Page:     2,
		PageSize: 1,
		Pages:    1,
	}
	router := newAdminInviteCodeTestRouter(
		NewInviteCodeHandler(service.NewInviteCodeService(repo, nil, nil, nil)),
		9,
	)

	hasClaims := performAdminInviteCodeRequest(
		router,
		http.MethodDelete,
		"/api/v1/admin/invite-codes/1",
		"",
	)
	require.Equal(t, http.StatusConflict, hasClaims.Code)
	require.Equal(t, "INVITE_CODE_HAS_CLAIMS", decodeAdminInviteCodeEnvelope(t, hasClaims.Body.Bytes()).Reason)

	deleted := performAdminInviteCodeRequest(
		router,
		http.MethodDelete,
		"/api/v1/admin/invite-codes/2",
		"",
	)
	require.Equal(t, http.StatusOK, deleted.Code)
	require.JSONEq(t, `{"id":2}`, string(decodeAdminInviteCodeEnvelope(t, deleted.Body.Bytes()).Data))

	missing := performAdminInviteCodeRequest(
		router,
		http.MethodDelete,
		"/api/v1/admin/invite-codes/2",
		"",
	)
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Equal(t, "INVITE_CODE_NOT_FOUND", decodeAdminInviteCodeEnvelope(t, missing.Body.Bytes()).Reason)

	claimsRecorder := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes/1/claims?page=2&page_size=1",
		"",
	)
	require.Equal(t, http.StatusOK, claimsRecorder.Code)
	var claimsPage struct {
		Items    []map[string]any `json:"items"`
		Total    int64            `json:"total"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
		Pages    int              `json:"pages"`
	}
	require.NoError(t, json.Unmarshal(
		decodeAdminInviteCodeEnvelope(t, claimsRecorder.Body.Bytes()).Data,
		&claimsPage,
	))
	require.Equal(t, int64(1), claimsPage.Total)
	require.Equal(t, 2, claimsPage.Page)
	require.Equal(t, 1, claimsPage.PageSize)
	require.Equal(t, 1, claimsPage.Pages)
	require.Len(t, claimsPage.Items, 1)
	claim := claimsPage.Items[0]
	require.Len(t, claim, 12)
	require.Equal(t, "new-user", claim["username"])
	require.Equal(t, "new@example.com", claim["email"])
	require.Equal(t, "helper", claim["inviter_username"])
	require.Equal(t, "credited", claim["reward_status"])
	require.Equal(t, "5.00000000", claim["invitee_reward_amount"])
	require.Equal(t, "2.00000000", claim["inviter_reward_amount"])
	require.Equal(t, "2026-12-15T16:00:00Z", claim["claimed_at"])
	_, hasSourceIP := claim["source_ip"]
	require.False(t, hasSourceIP)
	require.Equal(t, int64(1), repo.lastClaimsID)
	require.Equal(t, 2, repo.lastClaimsParams.Page)
	require.Equal(t, 1, repo.lastClaimsParams.PageSize)

	missingClaims := performAdminInviteCodeRequest(
		router,
		http.MethodGet,
		"/api/v1/admin/invite-codes/999/claims",
		"",
	)
	require.Equal(t, http.StatusNotFound, missingClaims.Code)
	require.Equal(t, "INVITE_CODE_NOT_FOUND", decodeAdminInviteCodeEnvelope(t, missingClaims.Body.Bytes()).Reason)
}
