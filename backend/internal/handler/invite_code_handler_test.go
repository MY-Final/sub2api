package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type inviteCodePublicSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (r *inviteCodePublicSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}

type inviteCodePublicRepoStub struct {
	service.InviteCodeRepository
	item  *domain.InviteCode
	calls int
}

func (r *inviteCodePublicRepoStub) GetByCode(_ context.Context, code string) (*domain.InviteCode, error) {
	r.calls++
	if r.item == nil || r.item.Code != code {
		return nil, domain.ErrInviteCodeNotFound
	}
	clone := *r.item
	return &clone, nil
}

type inviteCodeResponseEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

func decodeInviteCodeEnvelope(t *testing.T, body []byte) inviteCodeResponseEnvelope {
	t.Helper()
	var envelope inviteCodeResponseEnvelope
	require.NoError(t, json.Unmarshal(body, &envelope), string(body))
	return envelope
}

func newInviteCodePublicRouter(h *InviteCodeHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/invite-codes/public/:code", h.GetPublic)
	return router
}

func TestInviteCodeHandler_GetPublic(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	endedAt := now.Add(-time.Minute)
	startedAt := now.Add(-time.Hour)
	unlimited := &domain.InviteCode{
		ID:                 5,
		Code:               "unlimited",
		Name:               "不限量",
		CampaignTag:        "open",
		Enabled:            true,
		MaxClaims:          0,
		ClaimedCount:       8,
		InviteeBonusReward: decimal.RequireFromString("5"),
	}
	limited := &domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "冬季活动",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		ClaimedCount:       1,
		StartsAt:           &startedAt,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2"),
	}
	disabled := *limited
	disabled.ID = 2
	disabled.Code = "disabled"
	disabled.Enabled = false
	expired := *limited
	expired.ID = 3
	expired.Code = "expired"
	expired.EndsAt = &endedAt
	full := *limited
	full.ID = 4
	full.Code = "full"
	full.ClaimedCount = full.MaxClaims

	tests := []struct {
		name          string
		enabled       string
		required      string
		item          *domain.InviteCode
		pathCode      string
		wantAvailable bool
		wantRequired  bool
		wantUnlimited bool
		wantRemaining *int64
	}{
		{
			name:          "limited available",
			enabled:       "true",
			required:      "true",
			item:          limited,
			pathCode:      "  WINTER-2026 ",
			wantAvailable: true,
			wantRequired:  true,
			wantRemaining: inviteCodeHandlerInt64Pointer(9),
		},
		{
			name:          "unlimited available",
			enabled:       "true",
			required:      "false",
			item:          unlimited,
			pathCode:      "unlimited",
			wantAvailable: true,
			wantUnlimited: true,
		},
		{
			name:         "disabled",
			enabled:      "true",
			required:     "true",
			item:         &disabled,
			pathCode:     "disabled",
			wantRequired: true,
		},
		{
			name:         "expired",
			enabled:      "true",
			required:     "true",
			item:         &expired,
			pathCode:     "expired",
			wantRequired: true,
		},
		{
			name:         "full",
			enabled:      "true",
			required:     "true",
			item:         &full,
			pathCode:     "full",
			wantRequired: true,
		},
		{
			name:         "missing",
			enabled:      "true",
			required:     "true",
			item:         limited,
			pathCode:     "missing-code",
			wantRequired: true,
		},
		{
			name:         "invalid format",
			enabled:      "true",
			required:     "true",
			item:         limited,
			pathCode:     "bad!",
			wantRequired: true,
		},
		{
			name:         "feature disabled ignores required",
			enabled:      "false",
			required:     "true",
			item:         limited,
			pathCode:     "winter-2026",
			wantRequired: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settingsRepo := &inviteCodePublicSettingRepoStub{values: map[string]string{
				"registration_invite_code_enabled":  tc.enabled,
				"registration_invite_code_required": tc.required,
			}}
			settingsService := service.NewSettingService(settingsRepo, nil)
			repo := &inviteCodePublicRepoStub{item: tc.item}
			inviteService := service.NewInviteCodeService(repo, settingsService, nil, nil)
			router := newInviteCodePublicRouter(NewInviteCodeHandler(inviteService))

			encodedCode := url.PathEscape(tc.pathCode)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(
				http.MethodGet,
				"/api/v1/invite-codes/public/"+encodedCode,
				nil,
			))
			require.Equal(t, http.StatusOK, recorder.Code)
			envelope := decodeInviteCodeEnvelope(t, recorder.Body.Bytes())
			require.Zero(t, envelope.Code)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(envelope.Data, &payload))
			require.Len(t, payload, 8)
			require.Equal(t, tc.wantAvailable, payload["available"])
			require.Equal(t, tc.wantRequired, payload["required"])
			require.Equal(t, tc.wantUnlimited, payload["unlimited"])
			if tc.wantRemaining == nil {
				require.Nil(t, payload["remaining_claims"])
			} else {
				require.Equal(t, float64(*tc.wantRemaining), payload["remaining_claims"])
			}
			if tc.wantAvailable {
				require.Equal(t, tc.item.Code, payload["code"])
				require.Equal(t, tc.item.Name, payload["name"])
				require.Equal(t, tc.item.CampaignTag, payload["campaign_tag"])
				require.Empty(t, payload["reason_code"])
			} else {
				require.Empty(t, payload["code"])
				require.Empty(t, payload["name"])
				require.Empty(t, payload["campaign_tag"])
				require.Equal(t, domain.InviteCodeUnavailableReason, payload["reason_code"])
			}
			for _, sensitive := range []string{
				"created_by",
				"created_by_username",
				"inviter_user_id",
				"inviter_username",
				"invitee_bonus_reward",
				"inviter_bonus_reward",
				"claimed_count",
			} {
				_, exists := payload[sensitive]
				require.False(t, exists, sensitive)
			}
		})
	}
}

func TestInviteCodeHandler_GetPublic_FeatureDisabledSkipsLookup(t *testing.T) {
	settingsRepo := &inviteCodePublicSettingRepoStub{values: map[string]string{
		"registration_invite_code_enabled":  "false",
		"registration_invite_code_required": "true",
	}}
	repo := &inviteCodePublicRepoStub{item: &domain.InviteCode{
		Code:    "winter-2026",
		Name:    "冬季活动",
		Enabled: true,
	}}
	inviteService := service.NewInviteCodeService(
		repo,
		service.NewSettingService(settingsRepo, nil),
		nil,
		nil,
	)
	router := newInviteCodePublicRouter(NewInviteCodeHandler(inviteService))

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/invite-codes/public/winter-2026",
		nil,
	))
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Zero(t, repo.calls)
}

func TestInviteCodeHandler_GetPublic_NilServiceReturnsUnavailable(t *testing.T) {
	router := newInviteCodePublicRouter(NewInviteCodeHandler(nil))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/invite-codes/public/winter-2026",
		nil,
	))
	require.Equal(t, http.StatusOK, recorder.Code)
	envelope := decodeInviteCodeEnvelope(t, recorder.Body.Bytes())
	require.Zero(t, envelope.Code)
	require.JSONEq(t, `{
		"available": false,
		"code": "",
		"name": "",
		"campaign_tag": "",
		"required": false,
		"unlimited": false,
		"remaining_claims": null,
		"reason_code": "INVITE_CODE_UNAVAILABLE"
	}`, string(envelope.Data))
}

func inviteCodeHandlerInt64Pointer(value int64) *int64 {
	return &value
}
