//go:build unit

package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestValidateInviteCode(t *testing.T) {
	valid64 := strings.Repeat("a", 64)
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "trim and lowercase", raw: "  Winter-2026  ", want: "winter-2026"},
		{name: "minimum length", raw: "a_1", want: "a_1"},
		{name: "maximum length", raw: valid64, want: valid64},
		{name: "too short", raw: "ab", wantErr: true},
		{name: "too long", raw: valid64 + "a", wantErr: true},
		{name: "leading hyphen", raw: "-abc", wantErr: true},
		{name: "leading underscore", raw: "_abc", wantErr: true},
		{name: "space inside", raw: "ab cd", wantErr: true},
		{name: "non ascii", raw: "邀请码", wantErr: true},
		{name: "empty", raw: "   ", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateInviteCode(tc.raw)
			if tc.wantErr {
				require.ErrorIs(t, err, ErrInviteCodeInvalid)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestParseInviteCodeRewardAmount(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "empty defaults zero", raw: "  ", want: "0"},
		{name: "integer", raw: "12", want: "12"},
		{name: "maximum precision", raw: "1.23456789", want: "1.23456789"},
		{name: "maximum amount", raw: InviteCodeRewardMaxString, want: InviteCodeRewardMaxString},
		{name: "excessive precision", raw: "1.234567891", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "scientific notation", raw: "1e2", wantErr: true},
		{name: "non numeric", raw: "abc", wantErr: true},
		{name: "above maximum", raw: "1000000000000", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseInviteCodeRewardAmount(tc.raw)
			if tc.wantErr {
				require.ErrorIs(t, err, ErrInviteCodeInvalid)
				return
			}
			require.NoError(t, err)
			require.True(t, got.Equal(decimal.RequireFromString(tc.want)), got.String())
		})
	}
}

func TestInviteCodeCreateInputNormalizeAndValidate(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	end := start.Add(24 * time.Hour)
	inviterID := int64(9)
	input := CreateInviteCodeInput{
		Code:               "  WINTER-2026 ",
		Name:               "  冬季活动  ",
		CampaignTag:        " winter ",
		Remark:             "首尾空格保留",
		Enabled:            true,
		MaxClaims:          100,
		StartsAt:           &start,
		EndsAt:             &end,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2.5"),
		InviterUserID:      &inviterID,
	}
	normalized, err := input.NormalizeAndValidate()
	require.NoError(t, err)
	require.Equal(t, "winter-2026", normalized.Code)
	require.Equal(t, "冬季活动", normalized.Name)
	require.Equal(t, "winter", normalized.CampaignTag)
	require.Equal(t, "首尾空格保留", normalized.Remark)
	require.Equal(t, time.UTC, normalized.StartsAt.Location())
	require.True(t, normalized.StartsAt.Equal(start))
	require.True(t, normalized.EndsAt.Equal(end))

	invalidCases := []struct {
		name   string
		mutate func(*CreateInviteCodeInput)
	}{
		{name: "invalid code", mutate: func(in *CreateInviteCodeInput) { in.Code = "A!" }},
		{name: "blank name", mutate: func(in *CreateInviteCodeInput) { in.Name = "   " }},
		{name: "name too long", mutate: func(in *CreateInviteCodeInput) { in.Name = strings.Repeat("名", 101) }},
		{name: "campaign tag too long", mutate: func(in *CreateInviteCodeInput) { in.CampaignTag = strings.Repeat("a", 51) }},
		{name: "remark too long", mutate: func(in *CreateInviteCodeInput) { in.Remark = strings.Repeat("a", 501) }},
		{name: "negative max claims", mutate: func(in *CreateInviteCodeInput) { in.MaxClaims = -1 }},
		{name: "max claims too large", mutate: func(in *CreateInviteCodeInput) { in.MaxClaims = InviteCodeMaxClaimsLimit + 1 }},
		{name: "negative invitee reward", mutate: func(in *CreateInviteCodeInput) { in.InviteeBonusReward = decimal.NewFromInt(-1) }},
		{name: "invitee reward precision", mutate: func(in *CreateInviteCodeInput) { in.InviteeBonusReward = decimal.RequireFromString("0.000000001") }},
		{name: "negative inviter reward", mutate: func(in *CreateInviteCodeInput) { in.InviterBonusReward = decimal.NewFromInt(-1) }},
		{name: "inviter id zero", mutate: func(in *CreateInviteCodeInput) { zero := int64(0); in.InviterUserID = &zero }},
		{name: "equal time window", mutate: func(in *CreateInviteCodeInput) { equal := start; in.EndsAt = &equal }},
		{name: "reversed time window", mutate: func(in *CreateInviteCodeInput) { earlier := start.Add(-time.Second); in.EndsAt = &earlier }},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			value := input
			tc.mutate(&value)
			_, err := value.NormalizeAndValidate()
			require.ErrorIs(t, err, ErrInviteCodeInvalid)
		})
	}
}

func TestInviteCodeUpdateInputRejectsClaimedCount(t *testing.T) {
	_, err := (UpdateInviteCodeInput{
		Name:                 "活动",
		ClaimedCountProvided: true,
	}).NormalizeAndValidate()
	require.ErrorIs(t, err, ErrInviteCodeClaimedCountReadOnly)
}

func TestInviteCodeAvailability(t *testing.T) {
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	base := InviteCode{
		Enabled:      true,
		MaxClaims:    10,
		ClaimedCount: 3,
	}
	require.False(t, base.IsUnlimited())
	remaining := base.RemainingClaims()
	require.NotNil(t, remaining)
	require.Equal(t, int64(7), *remaining)
	require.NoError(t, base.ValidateForRegistration(now))

	overClaimed := base
	overClaimed.ClaimedCount = 12
	remaining = overClaimed.RemainingClaims()
	require.NotNil(t, remaining)
	require.Equal(t, int64(0), *remaining)
	require.ErrorIs(t, overClaimed.ValidateForRegistration(now), ErrInviteCodeLimitReached)

	unlimited := base
	unlimited.MaxClaims = 0
	require.True(t, unlimited.IsUnlimited())
	require.Nil(t, unlimited.RemainingClaims())

	disabled := base
	disabled.Enabled = false
	require.True(t, errors.Is(disabled.ValidateForRegistration(now), ErrInviteCodeInvalid))

	future := now.Add(time.Hour)
	notStarted := base
	notStarted.StartsAt = &future
	require.ErrorIs(t, notStarted.ValidateForRegistration(now), ErrInviteCodeExpired)

	endedAt := now
	ended := base
	ended.EndsAt = &endedAt
	require.ErrorIs(t, ended.ValidateForRegistration(now), ErrInviteCodeExpired)
}

func TestPublicInviteCodeProjection(t *testing.T) {
	unavailable := UnavailablePublicInviteCode(true)
	require.False(t, unavailable.Available)
	require.Empty(t, unavailable.Code)
	require.Empty(t, unavailable.Name)
	require.Empty(t, unavailable.CampaignTag)
	require.True(t, unavailable.Required)
	require.False(t, unavailable.Unlimited)
	require.Nil(t, unavailable.RemainingClaims)
	require.Equal(t, InviteCodeUnavailableReason, unavailable.ReasonCode)

	code := &InviteCode{
		Code:               "winter-2026",
		Name:               "冬季活动",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		ClaimedCount:       1,
		InviteeBonusReward: decimal.NewFromInt(5),
	}
	available := AvailablePublicInviteCode(code, true)
	require.True(t, available.Available)
	require.Equal(t, "winter-2026", available.Code)
	require.Equal(t, "冬季活动", available.Name)
	require.Equal(t, "winter", available.CampaignTag)
	require.True(t, available.Required)
	require.False(t, available.Unlimited)
	require.NotNil(t, available.RemainingClaims)
	require.Equal(t, int64(9), *available.RemainingClaims)
	require.Empty(t, available.ReasonCode)
}
