package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	InviteCodeMinLength            = 3
	InviteCodeMaxLength            = 64
	InviteCodeGeneratedLength      = 16
	InviteCodeMaxNameRunes         = 100
	InviteCodeMaxCampaignTagRunes  = 50
	InviteCodeMaxRemarkRunes       = 500
	InviteCodeMaxClaimsLimit       = int64(1_000_000_000)
	InviteCodeRewardScale          = 8
	InviteCodeRewardMaxString      = "999999999999.99999999"
	InviteCodeRewardStatusCredited = "credited"
	InviteCodeRewardStatusNoReward = "no_reward"
	InviteCodeUnavailableReason    = "INVITE_CODE_UNAVAILABLE"
)

var (
	ErrInviteCodeRequired = infraerrors.BadRequest(
		"INVITE_CODE_REQUIRED",
		"invite code is required",
	)
	ErrInviteCodeInvalid = infraerrors.BadRequest(
		"INVITE_CODE_INVALID",
		"invite code is invalid",
	)
	ErrInviteCodeExpired = infraerrors.BadRequest(
		"INVITE_CODE_EXPIRED",
		"invite code is expired or outside its active window",
	)
	ErrInviteCodeLimitReached = infraerrors.Conflict(
		"INVITE_CODE_LIMIT_REACHED",
		"invite code claim limit has been reached",
	)
	ErrInviteCodeExists = infraerrors.Conflict(
		"INVITE_CODE_EXISTS",
		"invite code already exists",
	)
	ErrInviteCodeNotFound = infraerrors.NotFound(
		"INVITE_CODE_NOT_FOUND",
		"invite code not found",
	)
	ErrInviteCodeImmutable = infraerrors.BadRequest(
		"INVITE_CODE_IMMUTABLE",
		"invite code cannot be changed",
	)
	ErrInviteCodeClaimedCountReadOnly = infraerrors.BadRequest(
		"INVITE_CODE_CLAIMED_COUNT_READ_ONLY",
		"claimed count is read-only",
	)
	ErrInviteCodeLimitBelowClaimed = infraerrors.Conflict(
		"INVITE_CODE_LIMIT_BELOW_CLAIMED",
		"claim limit cannot be lower than claimed count",
	)
	ErrInviteCodeHasClaims = infraerrors.Conflict(
		"INVITE_CODE_HAS_CLAIMS",
		"invite code has claims and cannot be deleted",
	)
)

var (
	inviteCodePattern       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{2,63}$`)
	inviteCodeRewardPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,8})?$`)
	inviteCodeRewardMax     = decimal.RequireFromString(InviteCodeRewardMaxString)
)

type InviteCode struct {
	ID                 int64
	Code               string
	Name               string
	CampaignTag        string
	Remark             string
	Enabled            bool
	MaxClaims          int64
	ClaimedCount       int64
	StartsAt           *time.Time
	EndsAt             *time.Time
	InviteeBonusReward decimal.Decimal
	InviterBonusReward decimal.Decimal
	InviterUserID      *int64
	InviterUsername    string
	CreatedBy          int64
	CreatedByUsername  string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type InviteCodeClaim struct {
	ID                  int64
	InviteCodeID        int64
	UserID              int64
	Username            string
	Email               string
	InviterUserID       *int64
	InviterUsername     string
	ClaimedAt           time.Time
	RewardStatus        string
	FailureReason       string
	InviteeRewardAmount decimal.Decimal
	InviterRewardAmount decimal.Decimal
}

type InviteCodeSummary struct {
	TotalCodes     int64
	EnabledCount   int64
	TotalClaimed   int64
	UnlimitedCount int64
}

type PublicInviteCodeInfo struct {
	Available       bool
	Code            string
	Name            string
	CampaignTag     string
	Required        bool
	Unlimited       bool
	RemainingClaims *int64
	ReasonCode      string
}

type InviteCodeListFilter struct {
	Keyword     string
	Enabled     *bool
	CampaignTag string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

type CreateInviteCodeInput struct {
	Code               string
	Name               string
	CampaignTag        string
	Remark             string
	Enabled            bool
	MaxClaims          int64
	StartsAt           *time.Time
	EndsAt             *time.Time
	InviteeBonusReward decimal.Decimal
	InviterBonusReward decimal.Decimal
	InviterUserID      *int64
}

type UpdateInviteCodeInput struct {
	Code                 string
	CodeProvided         bool
	ClaimedCountProvided bool
	Name                 string
	CampaignTag          string
	Remark               string
	Enabled              bool
	MaxClaims            int64
	StartsAt             *time.Time
	EndsAt               *time.Time
	InviteeBonusReward   decimal.Decimal
	InviterBonusReward   decimal.Decimal
	InviterUserID        *int64
}

type InviteCodeClaimOutcome struct {
	ClaimID             int64
	InviterUserID       *int64
	RewardStatus        string
	InviteeRewardAmount decimal.Decimal
	InviterRewardAmount decimal.Decimal
}

func NormalizeInviteCode(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func ValidateInviteCode(raw string) (string, error) {
	normalized := NormalizeInviteCode(raw)
	if !inviteCodePattern.MatchString(normalized) {
		return "", ErrInviteCodeInvalid
	}
	return normalized, nil
}

func ParseInviteCodeRewardAmount(raw string) (decimal.Decimal, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return decimal.Zero, nil
	}
	if !inviteCodeRewardPattern.MatchString(text) {
		return decimal.Zero, ErrInviteCodeInvalid
	}
	amount, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Zero, ErrInviteCodeInvalid
	}
	if err := ValidateInviteCodeRewardAmount(amount); err != nil {
		return decimal.Zero, err
	}
	return amount, nil
}

func ValidateInviteCodeRewardAmount(amount decimal.Decimal) error {
	if amount.IsNegative() || amount.Exponent() < -InviteCodeRewardScale || amount.GreaterThan(inviteCodeRewardMax) {
		return ErrInviteCodeInvalid
	}
	return nil
}

func (in CreateInviteCodeInput) NormalizeAndValidate() (CreateInviteCodeInput, error) {
	normalized, err := normalizeInviteCodeAdminFields(
		in.Code,
		in.Name,
		in.CampaignTag,
		in.Remark,
		in.MaxClaims,
		in.StartsAt,
		in.EndsAt,
		in.InviteeBonusReward,
		in.InviterBonusReward,
		in.InviterUserID,
		true,
	)
	if err != nil {
		return CreateInviteCodeInput{}, err
	}
	in.Code = normalized.code
	in.Name = normalized.name
	in.CampaignTag = normalized.campaignTag
	in.Remark = normalized.remark
	in.StartsAt = normalized.startsAt
	in.EndsAt = normalized.endsAt
	in.InviterUserID = normalized.inviterUserID
	return in, nil
}

func (in UpdateInviteCodeInput) NormalizeAndValidate() (UpdateInviteCodeInput, error) {
	if in.ClaimedCountProvided {
		return UpdateInviteCodeInput{}, ErrInviteCodeClaimedCountReadOnly
	}
	normalized, err := normalizeInviteCodeAdminFields(
		in.Code,
		in.Name,
		in.CampaignTag,
		in.Remark,
		in.MaxClaims,
		in.StartsAt,
		in.EndsAt,
		in.InviteeBonusReward,
		in.InviterBonusReward,
		in.InviterUserID,
		false,
	)
	if err != nil {
		return UpdateInviteCodeInput{}, err
	}
	in.Code = normalized.code
	in.Name = normalized.name
	in.CampaignTag = normalized.campaignTag
	in.Remark = normalized.remark
	in.StartsAt = normalized.startsAt
	in.EndsAt = normalized.endsAt
	in.InviterUserID = normalized.inviterUserID
	return in, nil
}

type normalizedInviteCodeAdminFields struct {
	code          string
	name          string
	campaignTag   string
	remark        string
	startsAt      *time.Time
	endsAt        *time.Time
	inviterUserID *int64
}

func normalizeInviteCodeAdminFields(
	code string,
	name string,
	campaignTag string,
	remark string,
	maxClaims int64,
	startsAt *time.Time,
	endsAt *time.Time,
	inviteeReward decimal.Decimal,
	inviterReward decimal.Decimal,
	inviterUserID *int64,
	requireCodeSyntax bool,
) (normalizedInviteCodeAdminFields, error) {
	normalizedCode := NormalizeInviteCode(code)
	if requireCodeSyntax && normalizedCode != "" {
		if _, err := ValidateInviteCode(normalizedCode); err != nil {
			return normalizedInviteCodeAdminFields{}, err
		}
	}
	normalizedName := strings.TrimSpace(name)
	if normalizedName == "" || utf8.RuneCountInString(normalizedName) > InviteCodeMaxNameRunes {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	normalizedCampaignTag := strings.TrimSpace(campaignTag)
	if utf8.RuneCountInString(normalizedCampaignTag) > InviteCodeMaxCampaignTagRunes {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	if utf8.RuneCountInString(remark) > InviteCodeMaxRemarkRunes {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	if maxClaims < 0 || maxClaims > InviteCodeMaxClaimsLimit {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	if err := ValidateInviteCodeRewardAmount(inviteeReward); err != nil {
		return normalizedInviteCodeAdminFields{}, err
	}
	if err := ValidateInviteCodeRewardAmount(inviterReward); err != nil {
		return normalizedInviteCodeAdminFields{}, err
	}
	normalizedStartsAt := normalizeOptionalInviteCodeTime(startsAt)
	normalizedEndsAt := normalizeOptionalInviteCodeTime(endsAt)
	if normalizedStartsAt != nil && normalizedEndsAt != nil && !normalizedStartsAt.Before(*normalizedEndsAt) {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	if inviterUserID != nil && *inviterUserID <= 0 {
		return normalizedInviteCodeAdminFields{}, ErrInviteCodeInvalid
	}
	return normalizedInviteCodeAdminFields{
		code:          normalizedCode,
		name:          normalizedName,
		campaignTag:   normalizedCampaignTag,
		remark:        remark,
		startsAt:      normalizedStartsAt,
		endsAt:        normalizedEndsAt,
		inviterUserID: inviterUserID,
	}, nil
}

func normalizeOptionalInviteCodeTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	normalized := value.UTC()
	return &normalized
}

func (c *InviteCode) IsUnlimited() bool {
	return c != nil && c.MaxClaims == 0
}

func (c *InviteCode) RemainingClaims() *int64 {
	if c == nil || c.MaxClaims == 0 {
		return nil
	}
	remaining := c.MaxClaims - c.ClaimedCount
	if remaining < 0 {
		remaining = 0
	}
	return &remaining
}

func (c *InviteCode) IsActiveAt(now time.Time) bool {
	if c == nil {
		return false
	}
	if c.StartsAt != nil && now.Before(*c.StartsAt) {
		return false
	}
	if c.EndsAt != nil && !now.Before(*c.EndsAt) {
		return false
	}
	return true
}

func (c *InviteCode) ValidateForRegistration(now time.Time) error {
	if c == nil || !c.Enabled {
		return ErrInviteCodeInvalid
	}
	if !c.IsActiveAt(now) {
		return ErrInviteCodeExpired
	}
	if c.MaxClaims > 0 && c.ClaimedCount >= c.MaxClaims {
		return ErrInviteCodeLimitReached
	}
	return nil
}

func UnavailablePublicInviteCode(required bool) *PublicInviteCodeInfo {
	return &PublicInviteCodeInfo{
		Available:  false,
		Required:   required,
		Unlimited:  false,
		ReasonCode: InviteCodeUnavailableReason,
	}
}

func AvailablePublicInviteCode(code *InviteCode, required bool) *PublicInviteCodeInfo {
	if code == nil {
		return UnavailablePublicInviteCode(required)
	}
	return &PublicInviteCodeInfo{
		Available:       true,
		Code:            code.Code,
		Name:            code.Name,
		CampaignTag:     code.CampaignTag,
		Required:        required,
		Unlimited:       code.IsUnlimited(),
		RemainingClaims: code.RemainingClaims(),
		ReasonCode:      "",
	}
}
