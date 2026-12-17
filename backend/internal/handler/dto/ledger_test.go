package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestLedgerSummaryDTOJSON(t *testing.T) {
	summary := &domain.LedgerSummary{
		TotalBalance:       decimal.RequireFromString("100"),
		PaidBalance:        decimal.RequireFromString("70"),
		BonusBalance:       decimal.RequireFromString("30"),
		FrozenBalance:      decimal.RequireFromString("5"),
		FrozenPaidBalance:  decimal.RequireFromString("4"),
		FrozenBonusBalance: decimal.RequireFromString("1"),
		RangePaidCost:      decimal.RequireFromString("10.5"),
		RangeBonusCost:     decimal.RequireFromString("2.25"),
		RangeRequests:      7,
		TodayCheckinAmount: decimal.RequireFromString("0.125"),
		TodayCheckinUsers:  3,
		DebtUsers:          2,
		DebtAmount:         decimal.RequireFromString("1.5"),
		Credits: []domain.LedgerCreditItem{{
			Operation: "manual_credit",
			PaidIn:    decimal.RequireFromString("20"),
			BonusIn:   decimal.RequireFromString("5"),
			Count:     1,
		}},
	}
	converted := LedgerSummaryFromDomain(summary)
	require.NotNil(t, converted)
	payload, err := json.Marshal(converted)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"total_balance": "100.00000000",
		"paid_balance": "70.00000000",
		"bonus_balance": "30.00000000",
		"frozen_balance": "5.00000000",
		"frozen_paid_balance": "4.00000000",
		"frozen_bonus_balance": "1.00000000",
		"range_paid_cost": "10.50000000",
		"range_bonus_cost": "2.25000000",
		"range_total_cost": "12.75000000",
		"range_requests": 7,
		"today_checkin_amount": "0.12500000",
		"today_checkin_users": 3,
		"debt_users": 2,
		"debt_amount": "1.50000000",
		"credits": [{
			"operation": "manual_credit",
			"paid_in": "20.00000000",
			"bonus_in": "5.00000000",
			"total_in": "25.00000000",
			"count": 1
		}]
	}`, string(payload))
}

func TestLedgerDailyUsagePageDTOJSON(t *testing.T) {
	page := &domain.LedgerDailyUsagePage{
		Items: []domain.LedgerDailyUsage{{
			UserID:       7,
			UserEmail:    "user@example.com",
			UserUsername: "user",
			Date:         "2026-12-17",
			PaidCost:     decimal.RequireFromString("1.5"),
			BonusCost:    decimal.RequireFromString("0.5"),
			Requests:     4,
		}},
		Total:    1,
		Page:     1,
		PageSize: 20,
		Pages:    1,
		Summary: domain.LedgerCostSummary{
			PaidCost:  decimal.RequireFromString("1.5"),
			BonusCost: decimal.RequireFromString("0.5"),
			Requests:  4,
		},
	}
	converted := LedgerDailyUsagePageFromDomain(page)
	require.NotNil(t, converted)
	require.Len(t, converted.Items, 1)
	require.Equal(t, "2.00000000", converted.Items[0].TotalCost)
	require.Equal(t, "2.00000000", converted.Summary.TotalCost)
	require.Equal(t, int64(4), converted.Summary.Requests)
}

func TestLedgerTransactionDTOJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 17, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	operatorID := int64(9)
	converted := LedgerTransactionFromDomain(&domain.LedgerTransaction{
		ID:               1,
		UserID:           7,
		UserEmail:        "user@example.com",
		UserUsername:     "user",
		Operation:        "manual_credit",
		Reference:        "manual_credit:1",
		OperatorID:       &operatorID,
		OperatorUsername: "admin",
		Reason:           "线下转账",
		PaidDelta:        decimal.RequireFromString("10"),
		BonusDelta:       decimal.RequireFromString("2"),
		PaidAfter:        decimal.RequireFromString("70"),
		BonusAfter:       decimal.RequireFromString("32"),
		FrozenPaidAfter:  decimal.RequireFromString("1"),
		FrozenBonusAfter: decimal.RequireFromString("0.5"),
		CreatedAt:        createdAt,
	})
	require.NotNil(t, converted)
	payload, err := json.Marshal(converted)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 1,
		"user_id": 7,
		"user_email": "user@example.com",
		"user_username": "user",
		"operation": "manual_credit",
		"reference": "manual_credit:1",
		"operator_id": 9,
		"operator_username": "admin",
		"reason": "线下转账",
		"paid_delta": "10.00000000",
		"bonus_delta": "2.00000000",
		"paid_after": "70.00000000",
		"bonus_after": "32.00000000",
		"frozen_paid_after": "1.00000000",
		"frozen_bonus_after": "0.50000000",
		"created_at": "2026-12-17T00:00:00Z"
	}`, string(payload))
}

func TestUserLedgerFromDomain(t *testing.T) {
	ledger := &domain.UserLedger{
		Snapshot: domain.UserLedgerSnapshot{
			Balance:            decimal.RequireFromString("100"),
			PaidBalance:        decimal.RequireFromString("70"),
			BonusBalance:       decimal.RequireFromString("30"),
			FrozenBalance:      decimal.RequireFromString("5"),
			FrozenPaidBalance:  decimal.RequireFromString("4"),
			FrozenBonusBalance: decimal.RequireFromString("1"),
		},
		Items:    []domain.LedgerTransaction{},
		Total:    0,
		Page:     1,
		PageSize: 20,
		Pages:    1,
	}
	converted := UserLedgerFromDomain(ledger)
	require.NotNil(t, converted)
	require.Equal(t, "100.00000000", converted.Snapshot.Balance)
	require.Equal(t, "70.00000000", converted.Snapshot.PaidBalance)
	require.Equal(t, "30.00000000", converted.Snapshot.BonusBalance)
	require.Equal(t, "5.00000000", converted.Snapshot.FrozenBalance)
	require.Empty(t, converted.Items)
	require.NotNil(t, converted.Items)
	require.Equal(t, 1, converted.Pages)
}
