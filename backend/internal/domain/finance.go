package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	FinanceAmountScale                        = 8
	FinanceMaxIntegerDigits                   = 12
	ManualCreditReasonMaxLen                  = 500
	ManualCreditReferenceMaxLen               = 128
	ManualCreditRemarkMaxLen                  = 500
	ManualCreditStatusCompleted               = "completed"
	ManualCreditStatusReversed                = "reversed"
	FinancialOperationTypeManualCredit        = "manual_credit"
	FinancialOperationTypeManualCreditReverse = "manual_credit_reversal"
	FinanceDefaultPage                        = 1
	FinanceDefaultPageSize                    = 20
	FinanceMaxPageSize                        = 1000
)

var (
	ErrFinanceUserIDInvalid = infraerrors.BadRequest(
		"FINANCE_USER_ID_INVALID",
		"user_id must be a positive integer",
	)
	ErrFinanceOperatorIDInvalid = infraerrors.BadRequest(
		"FINANCE_OPERATOR_ID_INVALID",
		"operator_id must be a positive integer",
	)
	ErrFinanceAmountInvalid = infraerrors.BadRequest(
		"FINANCE_AMOUNT_INVALID",
		"amount must be a non-negative decimal string with at most 8 fractional digits",
	)
	ErrFinanceAmountOutOfRange = infraerrors.BadRequest(
		"FINANCE_AMOUNT_OUT_OF_RANGE",
		"amount must not exceed 999999999999.99999999",
	)
	ErrFinanceAmountZero = infraerrors.BadRequest(
		"FINANCE_AMOUNT_ZERO",
		"paid_amount and bonus_amount cannot both be zero",
	)
	ErrFinanceReasonInvalid = infraerrors.BadRequest(
		"FINANCE_REASON_INVALID",
		"reason must contain 1 to 500 characters",
	)
	ErrFinanceReferenceInvalid = infraerrors.BadRequest(
		"FINANCE_REFERENCE_INVALID",
		"reference must contain at most 128 characters",
	)
	ErrFinanceRemarkInvalid = infraerrors.BadRequest(
		"FINANCE_REMARK_INVALID",
		"remark must contain at most 500 characters",
	)
	ErrFinanceInputInvalid = infraerrors.BadRequest(
		"FINANCE_INPUT_INVALID",
		"input contains unsupported control characters",
	)
	ErrFinanceStatusInvalid = infraerrors.BadRequest(
		"FINANCE_STATUS_INVALID",
		"status must be completed or reversed",
	)
	ErrFinancePageInvalid = infraerrors.BadRequest(
		"FINANCE_PAGE_INVALID",
		"page must be a positive integer",
	)
	ErrFinancePageSizeInvalid = infraerrors.BadRequest(
		"FINANCE_PAGE_SIZE_INVALID",
		"page_size must be between 1 and 1000",
	)
	ErrFinanceTimezoneInvalid = infraerrors.BadRequest(
		"FINANCE_TIMEZONE_INVALID",
		"timezone must be a valid IANA timezone name",
	)
	ErrFinanceTimeInvalid = infraerrors.BadRequest(
		"FINANCE_TIME_INVALID",
		"time must be an RFC3339 timestamp or YYYY-MM-DD date",
	)
	ErrFinanceTimeRangeInvalid = infraerrors.BadRequest(
		"FINANCE_TIME_RANGE_INVALID",
		"start_at must not be after end_at",
	)
)

var maxFinanceAmount = decimal.RequireFromString("999999999999.99999999")

func MaxFinanceAmount() decimal.Decimal {
	return maxFinanceAmount
}

type ManualCreditRequest struct {
	UserID      int64
	PaidAmount  string
	BonusAmount string
	Reason      string
	Reference   string
	Remark      string
}

type ManualCreditInput struct {
	UserID      int64
	PaidAmount  decimal.Decimal
	BonusAmount decimal.Decimal
	Reason      string
	Reference   string
	Remark      string
}

type ManualCreditRecord struct {
	ID             int64
	UserID         int64
	PaidAmount     decimal.Decimal
	BonusAmount    decimal.Decimal
	Reason         string
	Reference      string
	Remark         string
	IdempotencyKey string
	OperatorID     int64
	CreatedAt      time.Time
}

func (r ManualCreditRecord) MatchesInput(input ManualCreditInput) bool {
	return r.UserID == input.UserID &&
		r.PaidAmount.Equal(input.PaidAmount) &&
		r.BonusAmount.Equal(input.BonusAmount) &&
		r.Reason == input.Reason &&
		r.Reference == input.Reference &&
		r.Remark == input.Remark
}

type ManualCredit struct {
	ID                       int64
	UserID                   int64
	UserEmail                string
	UserUsername             string
	PaidAmount               decimal.Decimal
	BonusAmount              decimal.Decimal
	Reason                   string
	Reference                string
	Remark                   string
	IdempotencyKey           string
	OperatorID               int64
	OperatorUsername         string
	Status                   string
	CreatedAt                time.Time
	ReversedAt               *time.Time
	ReversalReason           string
	ReversalOperatorID       *int64
	ReversalOperatorUsername string
}

func (c ManualCredit) TotalAmount() decimal.Decimal {
	return c.PaidAmount.Add(c.BonusAmount)
}

type ManualCreditReversal struct {
	ID             int64
	ManualCreditID int64
	OperatorID     int64
	Reason         string
	CreatedAt      time.Time
}

type FinancialOperation struct {
	ID               int64
	OperationType    string
	OperatorID       int64
	OperatorUsername string
	TargetUserID     int64
	ManualCreditID   int64
	ReversalID       *int64
	PaidDelta        decimal.Decimal
	BonusDelta       decimal.Decimal
	PaidBefore       decimal.Decimal
	BonusBefore      decimal.Decimal
	PaidAfter        decimal.Decimal
	BonusAfter       decimal.Decimal
	Reason           string
	CreatedAt        time.Time
}

type BalanceSnapshot struct {
	Balance      decimal.Decimal
	PaidBalance  decimal.Decimal
	BonusBalance decimal.Decimal
}

type ManualCreditDetail struct {
	Record     ManualCredit
	Before     BalanceSnapshot
	After      BalanceSnapshot
	Operations []FinancialOperation
}

type ManualCreditSummary struct {
	Count       int64
	PaidAmount  decimal.Decimal
	BonusAmount decimal.Decimal
}

func (s ManualCreditSummary) TotalAmount() decimal.Decimal {
	return s.PaidAmount.Add(s.BonusAmount)
}

type FinanceListFilter struct {
	Page       int
	PageSize   int
	UserID     *int64
	OperatorID *int64
	StartAt    *time.Time
	EndAt      *time.Time
	Keyword    string
	Status     string
}

type ManualCreditListResult struct {
	Items    []ManualCredit
	Total    int64
	Page     int
	PageSize int
	Pages    int
	Summary  ManualCreditSummary
}

type FinanceUserWallet struct {
	UserID             int64
	Balance            decimal.Decimal
	PaidBalance        decimal.Decimal
	BonusBalance       decimal.Decimal
	TotalRecharged     decimal.Decimal
	TotalPaidRecharged decimal.Decimal
}

func ParseFinanceAmount(raw string) (decimal.Decimal, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return decimal.Zero, ErrFinanceAmountInvalid
	}
	integerPart, fractionPart, hasFraction := strings.Cut(text, ".")
	if integerPart == "" || (hasFraction && fractionPart == "") {
		return decimal.Zero, ErrFinanceAmountInvalid
	}
	for _, r := range integerPart {
		if r < '0' || r > '9' {
			return decimal.Zero, ErrFinanceAmountInvalid
		}
	}
	for _, r := range fractionPart {
		if r < '0' || r > '9' {
			return decimal.Zero, ErrFinanceAmountInvalid
		}
	}
	if len(fractionPart) > FinanceAmountScale {
		return decimal.Zero, ErrFinanceAmountInvalid
	}
	if len(strings.TrimLeft(integerPart, "0")) > FinanceMaxIntegerDigits {
		return decimal.Zero, ErrFinanceAmountOutOfRange
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Zero, ErrFinanceAmountInvalid
	}
	if value.IsNegative() {
		return decimal.Zero, ErrFinanceAmountInvalid
	}
	if value.GreaterThan(maxFinanceAmount) {
		return decimal.Zero, ErrFinanceAmountOutOfRange
	}
	return value, nil
}

func FormatFinanceAmount(value decimal.Decimal) string {
	return value.StringFixed(FinanceAmountScale)
}

func ParseManualCreditRequest(req ManualCreditRequest) (ManualCreditInput, error) {
	if req.UserID <= 0 {
		return ManualCreditInput{}, ErrFinanceUserIDInvalid
	}
	paidRaw := strings.TrimSpace(req.PaidAmount)
	if paidRaw == "" {
		paidRaw = "0"
	}
	bonusRaw := strings.TrimSpace(req.BonusAmount)
	if bonusRaw == "" {
		bonusRaw = "0"
	}
	paidAmount, err := ParseFinanceAmount(paidRaw)
	if err != nil {
		return ManualCreditInput{}, err
	}
	bonusAmount, err := ParseFinanceAmount(bonusRaw)
	if err != nil {
		return ManualCreditInput{}, err
	}
	if paidAmount.IsZero() && bonusAmount.IsZero() {
		return ManualCreditInput{}, ErrFinanceAmountZero
	}
	if paidAmount.Add(bonusAmount).GreaterThan(maxFinanceAmount) {
		return ManualCreditInput{}, ErrFinanceAmountOutOfRange
	}
	reason, err := normalizeFinanceText(req.Reason, ManualCreditReasonMaxLen, true, ErrFinanceReasonInvalid)
	if err != nil {
		return ManualCreditInput{}, err
	}
	reference, err := normalizeFinanceText(req.Reference, ManualCreditReferenceMaxLen, false, ErrFinanceReferenceInvalid)
	if err != nil {
		return ManualCreditInput{}, err
	}
	remark, err := normalizeFinanceText(req.Remark, ManualCreditRemarkMaxLen, false, ErrFinanceRemarkInvalid)
	if err != nil {
		return ManualCreditInput{}, err
	}
	return ManualCreditInput{
		UserID:      req.UserID,
		PaidAmount:  paidAmount,
		BonusAmount: bonusAmount,
		Reason:      reason,
		Reference:   reference,
		Remark:      remark,
	}, nil
}

func ParseFinanceReversalReason(raw string) (string, error) {
	return normalizeFinanceText(raw, ManualCreditReasonMaxLen, true, ErrFinanceReasonInvalid)
}

func ValidateFinanceListFilter(filter FinanceListFilter) (FinanceListFilter, error) {
	if filter.Page < 1 {
		return filter, ErrFinancePageInvalid
	}
	if filter.PageSize < 1 || filter.PageSize > FinanceMaxPageSize {
		return filter, ErrFinancePageSizeInvalid
	}
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	filter.Status = strings.TrimSpace(filter.Status)
	switch filter.Status {
	case "", ManualCreditStatusCompleted, ManualCreditStatusReversed:
	default:
		return filter, ErrFinanceStatusInvalid
	}
	if filter.UserID != nil && *filter.UserID <= 0 {
		return filter, ErrFinanceUserIDInvalid
	}
	if filter.OperatorID != nil && *filter.OperatorID <= 0 {
		return filter, ErrFinanceOperatorIDInvalid
	}
	if filter.StartAt != nil && filter.EndAt != nil && filter.StartAt.After(*filter.EndAt) {
		return filter, ErrFinanceTimeRangeInvalid
	}
	return filter, nil
}

func normalizeFinanceText(
	raw string,
	maxLen int,
	required bool,
	invalidErr *infraerrors.ApplicationError,
) (string, error) {
	text := strings.TrimSpace(raw)
	if strings.ContainsRune(text, 0) {
		return "", ErrFinanceInputInvalid
	}
	if required && text == "" {
		return "", invalidErr
	}
	if utf8.RuneCountInString(text) > maxLen {
		return "", invalidErr
	}
	return text, nil
}
