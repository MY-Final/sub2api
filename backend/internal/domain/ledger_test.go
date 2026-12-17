package domain

import (
	"strings"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestValidateLedgerFilter(t *testing.T) {
	userID := int64(12)
	operatorID := int64(3)
	start := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)

	t.Run("trims text fields", func(t *testing.T) {
		filter, err := ValidateLedgerFilter(LedgerFilter{
			Page:       1,
			PageSize:   20,
			UserID:     &userID,
			OperatorID: &operatorID,
			Operation:  "  manual_credit  ",
			Keyword:    "  bank  ",
			StartAt:    &start,
			EndAt:      &end,
			Timezone:   "  Asia/Shanghai  ",
		})
		require.NoError(t, err)
		require.Equal(t, "manual_credit", filter.Operation)
		require.Equal(t, "bank", filter.Keyword)
		require.Equal(t, "Asia/Shanghai", filter.Timezone)
	})

	invalid := []struct {
		name   string
		filter LedgerFilter
		reason string
	}{
		{
			name:   "page zero",
			filter: LedgerFilter{Page: 0, PageSize: 20},
			reason: ErrFinancePageInvalid.Reason,
		},
		{
			name:   "page size too large",
			filter: LedgerFilter{Page: 1, PageSize: FinanceMaxPageSize + 1},
			reason: ErrFinancePageSizeInvalid.Reason,
		},
		{
			name:   "user id invalid",
			filter: LedgerFilter{Page: 1, PageSize: 20, UserID: ptrInt64(0)},
			reason: ErrFinanceUserIDInvalid.Reason,
		},
		{
			name:   "operator id invalid",
			filter: LedgerFilter{Page: 1, PageSize: 20, OperatorID: ptrInt64(-1)},
			reason: ErrFinanceOperatorIDInvalid.Reason,
		},
		{
			name:   "time range invalid",
			filter: LedgerFilter{Page: 1, PageSize: 20, StartAt: &end, EndAt: &start},
			reason: ErrFinanceTimeRangeInvalid.Reason,
		},
		{
			name:   "keyword too long",
			filter: LedgerFilter{Page: 1, PageSize: 20, Keyword: strings.Repeat("a", LedgerMaxKeywordLen+1)},
			reason: ErrFinanceInputInvalid.Reason,
		},
		{
			name:   "operation too long",
			filter: LedgerFilter{Page: 1, PageSize: 20, Operation: strings.Repeat("a", LedgerMaxOperationLen+1)},
			reason: ErrFinanceInputInvalid.Reason,
		},
		{
			name:   "nul character",
			filter: LedgerFilter{Page: 1, PageSize: 20, Keyword: "bad\x00text"},
			reason: ErrFinanceInputInvalid.Reason,
		},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateLedgerFilter(tc.filter)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}
}

func TestLedgerAmountHelpers(t *testing.T) {
	summary := LedgerSummary{
		RangePaidCost:  decimal.RequireFromString("10.5"),
		RangeBonusCost: decimal.RequireFromString("2.25"),
	}
	require.Equal(t, "12.75", summary.RangeTotalCost().String())

	cost := LedgerCostSummary{
		PaidCost:  decimal.RequireFromString("3"),
		BonusCost: decimal.RequireFromString("1.5"),
	}
	require.Equal(t, "4.5", cost.TotalCost().String())

	daily := LedgerDailyUsage{
		PaidCost:  decimal.RequireFromString("0.5"),
		BonusCost: decimal.RequireFromString("0.25"),
	}
	require.Equal(t, "0.75", daily.TotalCost().String())

	credit := LedgerCreditItem{
		PaidIn:  decimal.RequireFromString("10"),
		BonusIn: decimal.RequireFromString("2"),
	}
	require.Equal(t, "12", credit.TotalIn().String())
}

func TestFinancePageCount(t *testing.T) {
	require.Equal(t, 1, FinancePageCount(0, 20))
	require.Equal(t, 1, FinancePageCount(20, 20))
	require.Equal(t, 2, FinancePageCount(21, 20))
	require.Equal(t, 3, FinancePageCount(41, 20))
	require.Equal(t, 1, FinancePageCount(10, 0))
}
