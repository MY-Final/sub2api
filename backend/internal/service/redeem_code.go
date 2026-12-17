package service

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

type RedeemCode struct {
	ID          int64
	Code        string
	Type        string
	Value       float64
	BonusAmount float64
	Status      string
	UsedBy      *int64
	UsedAt      *time.Time
	Notes       string
	CreatedAt   time.Time
	ExpiresAt   *time.Time

	GroupID      *int64
	ValidityDays int

	User  *User
	Group *Group
}

type RedeemCodeStats struct {
	Total                int64   `json:"total"`
	Unused               int64   `json:"unused"`
	Used                 int64   `json:"used"`
	Expired              int64   `json:"expired"`
	Disabled             int64   `json:"disabled"`
	IssuedAmount         float64 `json:"issued_amount"`
	AvailableAmount      float64 `json:"available_amount"`
	AvailablePaidAmount  float64 `json:"available_paid_amount"`
	AvailableBonusAmount float64 `json:"available_bonus_amount"`
	RedeemedAmount       float64 `json:"redeemed_amount"`
	RedeemedPaidAmount   float64 `json:"redeemed_paid_amount"`
	RedeemedBonusAmount  float64 `json:"redeemed_bonus_amount"`
	ExpiredAmount        float64 `json:"expired_amount"`
	DisabledAmount       float64 `json:"disabled_amount"`
}

func (r *RedeemCode) PaidAmount() float64 {
	if r.Type != RedeemTypeBalance && r.Type != AdjustmentTypeAdminBalance {
		return 0
	}
	return decimal.NewFromFloat(r.Value).Sub(decimal.NewFromFloat(r.BonusAmount)).InexactFloat64()
}

func ValidateRedeemBonus(codeType string, value, bonus float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return infraerrors.BadRequest("REDEEM_CODE_INVALID", "invalid redeem code value")
	}
	if bonus == 0 {
		return nil
	}
	if codeType != RedeemTypeBalance || !(bonus > 0 && bonus <= value) {
		return infraerrors.BadRequest("INVALID_BONUS_AMOUNT", "bonus_amount requires a positive balance code and cannot exceed value")
	}
	return nil
}

func ValidateGenerateRedeemCodeValue(codeType string, value float64) error {
	if value < 0 || (codeType != RedeemTypeInvitation && value == 0) {
		return ErrRedeemCodeValueInvalid
	}
	return nil
}

func (r *RedeemCode) IsUsed() bool {
	return r.Status == StatusUsed
}

func (r *RedeemCode) IsExpired() bool {
	return r.IsExpiredAt(time.Now())
}

func (r *RedeemCode) IsExpiredAt(now time.Time) bool {
	if r == nil {
		return false
	}
	if r.Status == StatusExpired {
		return true
	}
	return r.Status == StatusUnused && r.ExpiresAt != nil && !r.ExpiresAt.After(now)
}

func (r *RedeemCode) CanUse() bool {
	return r.Status == StatusUnused && !r.IsExpired()
}

func GenerateRedeemCode() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
