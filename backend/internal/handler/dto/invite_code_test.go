package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestInviteCodeDTOJSON(t *testing.T) {
	location := time.FixedZone("UTC+8", 8*3600)
	startsAt := time.Date(2026, 12, 16, 8, 0, 0, 0, location)
	endsAt := startsAt.Add(24 * time.Hour)
	inviterID := int64(9)
	item := domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "冬季活动",
		CampaignTag:        "winter",
		Remark:             "备注",
		Enabled:            true,
		MaxClaims:          100,
		ClaimedCount:       1,
		StartsAt:           &startsAt,
		EndsAt:             &endsAt,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2.5"),
		InviterUserID:      &inviterID,
		InviterUsername:    "helper",
		CreatedBy:          1,
		CreatedByUsername:  "admin",
		CreatedAt:          startsAt,
		UpdatedAt:          endsAt,
	}
	payload, err := json.Marshal(InviteCodeFromDomain(&item))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 1,
		"code": "winter-2026",
		"name": "冬季活动",
		"campaign_tag": "winter",
		"remark": "备注",
		"enabled": true,
		"max_claims": 100,
		"claimed_count": 1,
		"remaining_claims": 99,
		"unlimited": false,
		"starts_at": "2026-12-16T00:00:00Z",
		"ends_at": "2026-12-17T00:00:00Z",
		"invitee_bonus_reward": "5.00000000",
		"inviter_bonus_reward": "2.50000000",
		"inviter_user_id": 9,
		"inviter_username": "helper",
		"created_by": 1,
		"created_by_username": "admin",
		"created_at": "2026-12-16T00:00:00Z",
		"updated_at": "2026-12-17T00:00:00Z"
	}`, string(payload))

	item.MaxClaims = 0
	item.InviterUserID = nil
	item.StartsAt = nil
	item.EndsAt = nil
	payload, err = json.Marshal(InviteCodeFromDomain(&item))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 1,
		"code": "winter-2026",
		"name": "冬季活动",
		"campaign_tag": "winter",
		"remark": "备注",
		"enabled": true,
		"max_claims": 0,
		"claimed_count": 1,
		"remaining_claims": null,
		"unlimited": true,
		"starts_at": null,
		"ends_at": null,
		"invitee_bonus_reward": "5.00000000",
		"inviter_bonus_reward": "2.50000000",
		"inviter_user_id": null,
		"inviter_username": "helper",
		"created_by": 1,
		"created_by_username": "admin",
		"created_at": "2026-12-16T00:00:00Z",
		"updated_at": "2026-12-17T00:00:00Z"
	}`, string(payload))
}

func TestInviteCodeListClaimAndPublicDTOJSON(t *testing.T) {
	claimedAt := time.Date(2026, 12, 16, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	inviterID := int64(2)
	listPayload, err := json.Marshal(InviteCodeList{
		Items: []InviteCode{
			*InviteCodeFromDomain(&domain.InviteCode{
				ID:                 1,
				Code:               "winter-2026",
				Name:               "冬季活动",
				MaxClaims:          10,
				ClaimedCount:       2,
				InviteeBonusReward: decimal.RequireFromString("5"),
				InviterBonusReward: decimal.RequireFromString("2"),
				CreatedAt:          claimedAt,
				UpdatedAt:          claimedAt,
			}),
		},
		Total:    1,
		Page:     1,
		PageSize: 20,
		Pages:    1,
		Summary: InviteCodeSummary{
			TotalCodes:     1,
			EnabledCount:   0,
			TotalClaimed:   2,
			UnlimitedCount: 0,
		},
	})
	require.NoError(t, err)
	var list map[string]any
	require.NoError(t, json.Unmarshal(listPayload, &list))
	require.Equal(t, float64(1), list["total"])
	require.Equal(t, float64(1), list["page"])
	require.Equal(t, float64(20), list["page_size"])
	require.Equal(t, float64(1), list["pages"])
	require.Equal(t, map[string]any{
		"total_codes":     float64(1),
		"enabled_count":   float64(0),
		"total_claimed":   float64(2),
		"unlimited_count": float64(0),
	}, list["summary"])

	claimPayload, err := json.Marshal(InviteCodeClaimFromDomain(&domain.InviteCodeClaim{
		ID:                  3,
		InviteCodeID:        1,
		UserID:              4,
		Username:            "new-user",
		Email:               "new@example.com",
		InviterUserID:       &inviterID,
		InviterUsername:     "helper",
		ClaimedAt:           claimedAt,
		RewardStatus:        domain.InviteCodeRewardStatusCredited,
		InviteeRewardAmount: decimal.RequireFromString("5"),
		InviterRewardAmount: decimal.RequireFromString("2"),
	}))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 3,
		"invite_code_id": 1,
		"user_id": 4,
		"username": "new-user",
		"email": "new@example.com",
		"inviter_user_id": 2,
		"inviter_username": "helper",
		"claimed_at": "2026-12-16T00:00:00Z",
		"reward_status": "credited",
		"failure_reason": "",
		"invitee_reward_amount": "5.00000000",
		"inviter_reward_amount": "2.00000000"
	}`, string(claimPayload))
	require.NotContains(t, string(claimPayload), "source_ip")

	unavailablePayload, err := json.Marshal(PublicInviteCodeFromDomain(
		domain.UnavailablePublicInviteCode(true),
	))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"available": false,
		"code": "",
		"name": "",
		"campaign_tag": "",
		"required": true,
		"unlimited": false,
		"remaining_claims": null,
		"reason_code": "INVITE_CODE_UNAVAILABLE"
	}`, string(unavailablePayload))

	availablePayload, err := json.Marshal(PublicInviteCodeFromDomain(
		domain.AvailablePublicInviteCode(&domain.InviteCode{
			Code:               "winter-2026",
			Name:               "冬季活动",
			CampaignTag:        "winter",
			Enabled:            true,
			MaxClaims:          10,
			ClaimedCount:       1,
			InviteeBonusReward: decimal.RequireFromString("5"),
		}, true),
	))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"available": true,
		"code": "winter-2026",
		"name": "冬季活动",
		"campaign_tag": "winter",
		"required": true,
		"unlimited": false,
		"remaining_claims": 9,
		"reason_code": ""
	}`, string(availablePayload))
	require.NotContains(t, string(availablePayload), "created_by")
	require.NotContains(t, string(availablePayload), "reward")
	require.NotContains(t, string(availablePayload), "claimed_count")
}

func TestInviteCodeRequestParsing(t *testing.T) {
	var create CreateInviteCodeRequest
	require.NoError(t, json.Unmarshal([]byte(`{
		"code": " Winter-2026 ",
		"name": "冬季活动",
		"campaign_tag": "winter",
		"remark": "备注",
		"enabled": true,
		"max_claims": 100,
		"starts_at": "2026-12-16T08:00:00+08:00",
		"ends_at": "2026-12-17",
		"invitee_bonus_reward": "5",
		"inviter_bonus_reward": "2.50000000",
		"inviter_user_id": 9
	}`), &create))
	input, err := create.ToDomainInput()
	require.NoError(t, err)
	require.Equal(t, " Winter-2026 ", input.Code)
	require.Equal(t, "冬季活动", input.Name)
	require.Equal(t, "winter", input.CampaignTag)
	require.Equal(t, "备注", input.Remark)
	require.True(t, input.Enabled)
	require.Equal(t, int64(100), input.MaxClaims)
	require.NotNil(t, input.StartsAt)
	require.Equal(t, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), *input.StartsAt)
	require.NotNil(t, input.EndsAt)
	require.Equal(t, time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), *input.EndsAt)
	require.True(t, input.InviteeBonusReward.Equal(decimal.RequireFromString("5")))
	require.True(t, input.InviterBonusReward.Equal(decimal.RequireFromString("2.5")))
	require.NotNil(t, input.InviterUserID)
	require.Equal(t, int64(9), *input.InviterUserID)

	var defaults CreateInviteCodeRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"默认活动"}`), &defaults))
	defaultInput, err := defaults.ToDomainInput()
	require.NoError(t, err)
	require.True(t, defaultInput.Enabled)
	require.Zero(t, defaultInput.MaxClaims)
	require.True(t, defaultInput.InviteeBonusReward.IsZero())
	require.True(t, defaultInput.InviterBonusReward.IsZero())
	require.Nil(t, defaultInput.StartsAt)
	require.Nil(t, defaultInput.EndsAt)
	require.Nil(t, defaultInput.InviterUserID)

	for _, amount := range []string{"-1", "1.123456789", "1e2", "1000000000000", "abc"} {
		invalidCreate := CreateInviteCodeRequest{
			Name:               "活动",
			InviteeBonusReward: amount,
		}
		_, err := invalidCreate.ToDomainInput()
		require.ErrorIs(t, err, domain.ErrInviteCodeInvalid, amount)

		invalidInviter := CreateInviteCodeRequest{
			Name:               "活动",
			InviterBonusReward: amount,
		}
		_, err = invalidInviter.ToDomainInput()
		require.ErrorIs(t, err, domain.ErrInviteCodeInvalid, amount)
	}

	var update UpdateInviteCodeRequest
	require.NoError(t, json.Unmarshal([]byte(`{
		"code": "winter-2026",
		"name": "更新活动",
		"enabled": true,
		"max_claims": 5,
		"starts_at": null,
		"ends_at": "2026-12-31T23:59:59Z",
		"invitee_bonus_reward": "0",
		"inviter_bonus_reward": "0.00000001"
	}`), &update))
	updateInput, err := update.ToDomainInput(true, false)
	require.NoError(t, err)
	require.True(t, updateInput.CodeProvided)
	require.False(t, updateInput.ClaimedCountProvided)
	require.Nil(t, updateInput.StartsAt)
	require.NotNil(t, updateInput.EndsAt)
	require.True(t, updateInput.InviteeBonusReward.IsZero())
	require.True(t, updateInput.InviterBonusReward.Equal(decimal.RequireFromString("0.00000001")))

	updateInput, err = update.ToDomainInput(false, true)
	require.NoError(t, err)
	require.False(t, updateInput.CodeProvided)
	require.True(t, updateInput.ClaimedCountProvided)
}

func TestInviteCodeTimestampUnmarshalJSON(t *testing.T) {
	validCases := []struct {
		raw  string
		want *time.Time
	}{
		{raw: "null", want: nil},
		{raw: `""`, want: nil},
		{raw: `"2026-12-16"`, want: inviteCodeDTOTime(2026, 12, 16, 0, 0, 0)},
		{raw: `"2026-12-16T08:00:00+08:00"`, want: inviteCodeDTOTime(2026, 12, 16, 0, 0, 0)},
		{raw: `"2026-12-16T00:00:00.123456789Z"`, want: inviteCodeDTONanoTime()},
	}
	for _, tc := range validCases {
		var value InviteCodeTimestamp
		require.NoError(t, json.Unmarshal([]byte(tc.raw), &value), tc.raw)
		if tc.want == nil {
			require.Nil(t, value.Time, tc.raw)
			continue
		}
		require.NotNil(t, value.Time, tc.raw)
		require.Equal(t, *tc.want, *value.Time, tc.raw)
	}

	for _, raw := range []string{`"invalid"`, `123`, `true`} {
		var value InviteCodeTimestamp
		require.Error(t, json.Unmarshal([]byte(raw), &value), raw)
	}
}

func inviteCodeDTOTime(year int, month time.Month, day, hour, minute, second int) *time.Time {
	value := time.Date(year, month, day, hour, minute, second, 0, time.UTC)
	return &value
}

func inviteCodeDTONanoTime() *time.Time {
	value := time.Date(2026, 12, 16, 0, 0, 0, 123456789, time.UTC)
	return &value
}
