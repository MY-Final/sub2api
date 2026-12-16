package dto

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type InviteCodeTimestamp struct {
	Time *time.Time
}

func (t *InviteCodeTimestamp) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		t.Time = nil
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		t.Time = nil
		return nil
	}
	var parsed time.Time
	var err error
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		parsed, err = time.Parse(layout, raw)
		if err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	utc := parsed.UTC()
	t.Time = &utc
	return nil
}

type CreateInviteCodeRequest struct {
	Code               string              `json:"code"`
	Name               string              `json:"name"`
	CampaignTag        string              `json:"campaign_tag"`
	Remark             string              `json:"remark"`
	Enabled            *bool               `json:"enabled"`
	MaxClaims          *int64              `json:"max_claims"`
	StartsAt           InviteCodeTimestamp `json:"starts_at"`
	EndsAt             InviteCodeTimestamp `json:"ends_at"`
	InviteeBonusReward string              `json:"invitee_bonus_reward"`
	InviterBonusReward string              `json:"inviter_bonus_reward"`
	InviterUserID      *int64              `json:"inviter_user_id"`
}

type UpdateInviteCodeRequest struct {
	Code               string              `json:"code"`
	Name               string              `json:"name"`
	CampaignTag        string              `json:"campaign_tag"`
	Remark             string              `json:"remark"`
	Enabled            bool                `json:"enabled"`
	MaxClaims          int64               `json:"max_claims"`
	StartsAt           InviteCodeTimestamp `json:"starts_at"`
	EndsAt             InviteCodeTimestamp `json:"ends_at"`
	InviteeBonusReward string              `json:"invitee_bonus_reward"`
	InviterBonusReward string              `json:"inviter_bonus_reward"`
	InviterUserID      *int64              `json:"inviter_user_id"`
}

func (r CreateInviteCodeRequest) ToDomainInput() (*domain.CreateInviteCodeInput, error) {
	inviteeReward, err := domain.ParseInviteCodeRewardAmount(r.InviteeBonusReward)
	if err != nil {
		return nil, err
	}
	inviterReward, err := domain.ParseInviteCodeRewardAmount(r.InviterBonusReward)
	if err != nil {
		return nil, err
	}
	enabled := true
	if r.Enabled != nil {
		enabled = *r.Enabled
	}
	var maxClaims int64
	if r.MaxClaims != nil {
		maxClaims = *r.MaxClaims
	}
	return &domain.CreateInviteCodeInput{
		Code:               r.Code,
		Name:               r.Name,
		CampaignTag:        r.CampaignTag,
		Remark:             r.Remark,
		Enabled:            enabled,
		MaxClaims:          maxClaims,
		StartsAt:           r.StartsAt.Time,
		EndsAt:             r.EndsAt.Time,
		InviteeBonusReward: inviteeReward,
		InviterBonusReward: inviterReward,
		InviterUserID:      r.InviterUserID,
	}, nil
}

func (r UpdateInviteCodeRequest) ToDomainInput(
	codeProvided bool,
	claimedCountProvided bool,
) (domain.UpdateInviteCodeInput, error) {
	inviteeReward, err := domain.ParseInviteCodeRewardAmount(r.InviteeBonusReward)
	if err != nil {
		return domain.UpdateInviteCodeInput{}, err
	}
	inviterReward, err := domain.ParseInviteCodeRewardAmount(r.InviterBonusReward)
	if err != nil {
		return domain.UpdateInviteCodeInput{}, err
	}
	return domain.UpdateInviteCodeInput{
		Code:                 r.Code,
		CodeProvided:         codeProvided,
		ClaimedCountProvided: claimedCountProvided,
		Name:                 r.Name,
		CampaignTag:          r.CampaignTag,
		Remark:               r.Remark,
		Enabled:              r.Enabled,
		MaxClaims:            r.MaxClaims,
		StartsAt:             r.StartsAt.Time,
		EndsAt:               r.EndsAt.Time,
		InviteeBonusReward:   inviteeReward,
		InviterBonusReward:   inviterReward,
		InviterUserID:        r.InviterUserID,
	}, nil
}

type InviteCode struct {
	ID                 int64      `json:"id"`
	Code               string     `json:"code"`
	Name               string     `json:"name"`
	CampaignTag        string     `json:"campaign_tag"`
	Remark             string     `json:"remark"`
	Enabled            bool       `json:"enabled"`
	MaxClaims          int64      `json:"max_claims"`
	ClaimedCount       int64      `json:"claimed_count"`
	RemainingClaims    *int64     `json:"remaining_claims"`
	Unlimited          bool       `json:"unlimited"`
	StartsAt           *time.Time `json:"starts_at"`
	EndsAt             *time.Time `json:"ends_at"`
	InviteeBonusReward string     `json:"invitee_bonus_reward"`
	InviterBonusReward string     `json:"inviter_bonus_reward"`
	InviterUserID      *int64     `json:"inviter_user_id"`
	InviterUsername    string     `json:"inviter_username"`
	CreatedBy          int64      `json:"created_by"`
	CreatedByUsername  string     `json:"created_by_username"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type InviteCodeSummary struct {
	TotalCodes     int64 `json:"total_codes"`
	EnabledCount   int64 `json:"enabled_count"`
	TotalClaimed   int64 `json:"total_claimed"`
	UnlimitedCount int64 `json:"unlimited_count"`
}

type InviteCodeList struct {
	Items    []InviteCode      `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
	Summary  InviteCodeSummary `json:"summary"`
}

type InviteCodeClaim struct {
	ID                  int64     `json:"id"`
	InviteCodeID        int64     `json:"invite_code_id"`
	UserID              int64     `json:"user_id"`
	Username            string    `json:"username"`
	Email               string    `json:"email"`
	InviterUserID       *int64    `json:"inviter_user_id"`
	InviterUsername     string    `json:"inviter_username"`
	ClaimedAt           time.Time `json:"claimed_at"`
	RewardStatus        string    `json:"reward_status"`
	FailureReason       string    `json:"failure_reason"`
	InviteeRewardAmount string    `json:"invitee_reward_amount"`
	InviterRewardAmount string    `json:"inviter_reward_amount"`
}

type PublicInviteCode struct {
	Available       bool   `json:"available"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	CampaignTag     string `json:"campaign_tag"`
	Required        bool   `json:"required"`
	Unlimited       bool   `json:"unlimited"`
	RemainingClaims *int64 `json:"remaining_claims"`
	ReasonCode      string `json:"reason_code"`
}

func InviteCodeFromDomain(item *domain.InviteCode) *InviteCode {
	if item == nil {
		return nil
	}
	var inviterUserID *int64
	if item.InviterUserID != nil {
		value := *item.InviterUserID
		inviterUserID = &value
	}
	return &InviteCode{
		ID:                 item.ID,
		Code:               item.Code,
		Name:               item.Name,
		CampaignTag:        item.CampaignTag,
		Remark:             item.Remark,
		Enabled:            item.Enabled,
		MaxClaims:          item.MaxClaims,
		ClaimedCount:       item.ClaimedCount,
		RemainingClaims:    item.RemainingClaims(),
		Unlimited:          item.IsUnlimited(),
		StartsAt:           utcTimePointer(item.StartsAt),
		EndsAt:             utcTimePointer(item.EndsAt),
		InviteeBonusReward: item.InviteeBonusReward.StringFixed(domain.InviteCodeRewardScale),
		InviterBonusReward: item.InviterBonusReward.StringFixed(domain.InviteCodeRewardScale),
		InviterUserID:      inviterUserID,
		InviterUsername:    item.InviterUsername,
		CreatedBy:          item.CreatedBy,
		CreatedByUsername:  item.CreatedByUsername,
		CreatedAt:          item.CreatedAt.UTC(),
		UpdatedAt:          item.UpdatedAt.UTC(),
	}
}

func InviteCodesFromDomain(items []domain.InviteCode) []InviteCode {
	out := make([]InviteCode, 0, len(items))
	for i := range items {
		if converted := InviteCodeFromDomain(&items[i]); converted != nil {
			out = append(out, *converted)
		}
	}
	return out
}

func InviteCodeSummaryFromDomain(summary domain.InviteCodeSummary) InviteCodeSummary {
	return InviteCodeSummary{
		TotalCodes:     summary.TotalCodes,
		EnabledCount:   summary.EnabledCount,
		TotalClaimed:   summary.TotalClaimed,
		UnlimitedCount: summary.UnlimitedCount,
	}
}

func InviteCodeClaimFromDomain(item *domain.InviteCodeClaim) *InviteCodeClaim {
	if item == nil {
		return nil
	}
	var inviterUserID *int64
	if item.InviterUserID != nil {
		value := *item.InviterUserID
		inviterUserID = &value
	}
	return &InviteCodeClaim{
		ID:                  item.ID,
		InviteCodeID:        item.InviteCodeID,
		UserID:              item.UserID,
		Username:            item.Username,
		Email:               item.Email,
		InviterUserID:       inviterUserID,
		InviterUsername:     item.InviterUsername,
		ClaimedAt:           item.ClaimedAt.UTC(),
		RewardStatus:        item.RewardStatus,
		FailureReason:       item.FailureReason,
		InviteeRewardAmount: item.InviteeRewardAmount.StringFixed(domain.InviteCodeRewardScale),
		InviterRewardAmount: item.InviterRewardAmount.StringFixed(domain.InviteCodeRewardScale),
	}
}

func InviteCodeClaimsFromDomain(items []domain.InviteCodeClaim) []InviteCodeClaim {
	out := make([]InviteCodeClaim, 0, len(items))
	for i := range items {
		if converted := InviteCodeClaimFromDomain(&items[i]); converted != nil {
			out = append(out, *converted)
		}
	}
	return out
}

func PublicInviteCodeFromDomain(item *domain.PublicInviteCodeInfo) *PublicInviteCode {
	if item == nil {
		return &PublicInviteCode{
			Available:  false,
			ReasonCode: domain.InviteCodeUnavailableReason,
		}
	}
	var remaining *int64
	if item.RemainingClaims != nil {
		value := *item.RemainingClaims
		remaining = &value
	}
	return &PublicInviteCode{
		Available:       item.Available,
		Code:            item.Code,
		Name:            item.Name,
		CampaignTag:     item.CampaignTag,
		Required:        item.Required,
		Unlimited:       item.Unlimited,
		RemainingClaims: remaining,
		ReasonCode:      item.ReasonCode,
	}
}

func utcTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}
