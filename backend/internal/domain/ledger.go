package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

const (
	LedgerMaxOperationLen = 64
	LedgerMaxKeywordLen   = 128
	LedgerCheckinTimezone = "UTC+8"
)

type LedgerFilter struct {
	Page       int
	PageSize   int
	UserID     *int64
	OperatorID *int64
	Operation  string
	Keyword    string
	StartAt    *time.Time
	EndAt      *time.Time
	Timezone   string
}

type LedgerCreditItem struct {
	Operation string
	PaidIn    decimal.Decimal
	BonusIn   decimal.Decimal
	Count     int64
}

func (i LedgerCreditItem) TotalIn() decimal.Decimal {
	return i.PaidIn.Add(i.BonusIn)
}

type LedgerSummary struct {
	TotalBalance       decimal.Decimal
	PaidBalance        decimal.Decimal
	BonusBalance       decimal.Decimal
	FrozenBalance      decimal.Decimal
	FrozenPaidBalance  decimal.Decimal
	FrozenBonusBalance decimal.Decimal
	RangePaidCost      decimal.Decimal
	RangeBonusCost     decimal.Decimal
	RangeRequests      int64
	TodayCheckinAmount decimal.Decimal
	TodayCheckinUsers  int64
	DebtUsers          int64
	DebtAmount         decimal.Decimal
	Credits            []LedgerCreditItem
}

func (s LedgerSummary) RangeTotalCost() decimal.Decimal {
	return s.RangePaidCost.Add(s.RangeBonusCost)
}

type LedgerCostSummary struct {
	PaidCost  decimal.Decimal
	BonusCost decimal.Decimal
	Requests  int64
}

func (s LedgerCostSummary) TotalCost() decimal.Decimal {
	return s.PaidCost.Add(s.BonusCost)
}

type LedgerDailyUsage struct {
	UserID       int64
	UserEmail    string
	UserUsername string
	Date         string
	PaidCost     decimal.Decimal
	BonusCost    decimal.Decimal
	Requests     int64
}

func (u LedgerDailyUsage) TotalCost() decimal.Decimal {
	return u.PaidCost.Add(u.BonusCost)
}

type LedgerDailyUsagePage struct {
	Items    []LedgerDailyUsage
	Total    int64
	Page     int
	PageSize int
	Pages    int
	Summary  LedgerCostSummary
}

type LedgerTransaction struct {
	ID               int64
	UserID           int64
	UserEmail        string
	UserUsername     string
	Operation        string
	Reference        string
	OperatorID       *int64
	OperatorUsername string
	Reason           string
	PaidDelta        decimal.Decimal
	BonusDelta       decimal.Decimal
	PaidAfter        decimal.Decimal
	BonusAfter       decimal.Decimal
	FrozenPaidAfter  decimal.Decimal
	FrozenBonusAfter decimal.Decimal
	CreatedAt        time.Time
}

type LedgerTransactionPage struct {
	Items    []LedgerTransaction
	Total    int64
	Page     int
	PageSize int
	Pages    int
}

type UserLedgerSnapshot struct {
	Balance            decimal.Decimal
	PaidBalance        decimal.Decimal
	BonusBalance       decimal.Decimal
	FrozenBalance      decimal.Decimal
	FrozenPaidBalance  decimal.Decimal
	FrozenBonusBalance decimal.Decimal
}

type UserLedger struct {
	Snapshot UserLedgerSnapshot
	Items    []LedgerTransaction
	Total    int64
	Page     int
	PageSize int
	Pages    int
}

func ValidateLedgerFilter(filter LedgerFilter) (LedgerFilter, error) {
	if filter.Page < 1 {
		return filter, ErrFinancePageInvalid
	}
	if filter.PageSize < 1 || filter.PageSize > FinanceMaxPageSize {
		return filter, ErrFinancePageSizeInvalid
	}
	if filter.UserID != nil && *filter.UserID <= 0 {
		return filter, ErrFinanceUserIDInvalid
	}
	if filter.OperatorID != nil && *filter.OperatorID <= 0 {
		return filter, ErrFinanceOperatorIDInvalid
	}
	operation, err := normalizeLedgerText(filter.Operation, LedgerMaxOperationLen, ErrFinanceInputInvalid)
	if err != nil {
		return filter, err
	}
	filter.Operation = operation
	keyword, err := normalizeLedgerText(filter.Keyword, LedgerMaxKeywordLen, ErrFinanceInputInvalid)
	if err != nil {
		return filter, err
	}
	filter.Keyword = keyword
	filter.Timezone = strings.TrimSpace(filter.Timezone)
	if filter.StartAt != nil && filter.EndAt != nil && filter.StartAt.After(*filter.EndAt) {
		return filter, ErrFinanceTimeRangeInvalid
	}
	return filter, nil
}

func normalizeLedgerText(raw string, maxLen int, invalidErr error) (string, error) {
	text := strings.TrimSpace(raw)
	if strings.ContainsRune(text, 0) {
		return "", invalidErr
	}
	if utf8.RuneCountInString(text) > maxLen {
		return "", invalidErr
	}
	return text, nil
}

func FinancePageCount(total int64, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 1
	}
	pages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		return 1
	}
	return pages
}
