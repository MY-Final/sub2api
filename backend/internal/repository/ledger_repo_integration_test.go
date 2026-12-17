//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestLedgerSummaryAndDailyQueriesIntegration(t *testing.T) {
	ctx := context.Background()
	svc, repo := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "ledger-operator", service.RoleAdmin, "0", "0")
	user := createFinanceIntegrationUser(t, "ledger-user", service.RoleUser, "0", "0")
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM wallet_ledger WHERE user_id = $1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM wallet_usage WHERE user_id = $1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM daily_checkins WHERE user_id = $1`, user.ID)
	})

	startAt := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)
	endAt := time.Date(2021, 6, 3, 0, 0, 0, 0, time.UTC)
	filter := domain.LedgerFilter{
		Page:     1,
		PageSize: 20,
		UserID:   &user.ID,
		StartAt:  &startAt,
		EndAt:    &endAt,
		Timezone: "Asia/Shanghai",
	}
	baseline, err := svc.GetLedgerSummary(ctx, filter)
	require.NoError(t, err)

	setFinanceIntegrationWallet(t, user.ID, "100", "30")
	afterWallet, err := svc.GetLedgerSummary(ctx, filter)
	require.NoError(t, err)
	requireFinanceDecimalEqual(t, "100", afterWallet.TotalBalance.Sub(baseline.TotalBalance))
	requireFinanceDecimalEqual(t, "70", afterWallet.PaidBalance.Sub(baseline.PaidBalance))
	requireFinanceDecimalEqual(t, "30", afterWallet.BonusBalance.Sub(baseline.BonusBalance))

	usageTime := time.Date(2021, 6, 1, 16, 30, 0, 0, time.UTC)
	_, err = integrationDB.ExecContext(
		ctx,
		`INSERT INTO wallet_usage (api_key_id, request_id, user_id, paid_cost, bonus_cost, created_at)
		 VALUES ($1, 'ledger-test-1', $2, 2.5, 1.5, $3)`,
		9001, user.ID, usageTime,
	)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`INSERT INTO wallet_usage (api_key_id, request_id, user_id, paid_cost, bonus_cost, created_at)
		 VALUES ($1, 'ledger-test-2', $2, 0.5, 0, $3)`,
		9001, user.ID, usageTime.Add(-2*time.Hour),
	)
	require.NoError(t, err)

	_, err = integrationDB.ExecContext(
		ctx,
		`INSERT INTO wallet_ledger
		 (user_id, operation, reference, operator_id, reason, paid_delta, bonus_delta,
		  paid_after, bonus_after, frozen_paid_after, frozen_bonus_after, created_at)
		 VALUES ($1, 'manual_credit', 'ledger-manual-1', $2, '线下转账', 10, 2, 80, 32, 0, 0, $3)`,
		user.ID, operator.ID, time.Date(2021, 6, 2, 8, 0, 0, 0, time.UTC),
	)
	require.NoError(t, err)

	today := time.Now().In(time.FixedZone(domain.LedgerCheckinTimezone, 8*3600)).Format("2006-01-02")
	_, err = integrationDB.ExecContext(
		ctx,
		`INSERT INTO daily_checkins (user_id, checkin_date, amount, created_at)
		 VALUES ($1, $2::date, 0.25, $3)
		 ON CONFLICT (user_id, checkin_date) DO NOTHING`,
		user.ID, today, usageTime,
	)
	require.NoError(t, err)

	summary, err := svc.GetLedgerSummary(ctx, filter)
	require.NoError(t, err)
	requireFinanceDecimalEqual(t, "3", summary.RangePaidCost)
	requireFinanceDecimalEqual(t, "1.5", summary.RangeBonusCost)
	require.Equal(t, int64(2), summary.RangeRequests)
	requireFinanceDecimalEqual(t, "100", summary.TotalBalance.Sub(baseline.TotalBalance))
	requireFinanceDecimalEqual(t, "70", summary.PaidBalance.Sub(baseline.PaidBalance))
	requireFinanceDecimalEqual(t, "30", summary.BonusBalance.Sub(baseline.BonusBalance))
	require.Equal(t, afterWallet.TodayCheckinUsers+1, summary.TodayCheckinUsers)
	requireFinanceDecimalEqual(t, "0.25", summary.TodayCheckinAmount.Sub(afterWallet.TodayCheckinAmount))
	foundManualCredit := false
	for _, item := range summary.Credits {
		if item.Operation == "manual_credit" {
			foundManualCredit = true
			requireFinanceDecimalEqual(t, "10", item.PaidIn)
			requireFinanceDecimalEqual(t, "2", item.BonusIn)
			require.Equal(t, int64(1), item.Count)
		}
	}
	require.True(t, foundManualCredit)

	daily, err := svc.ListLedgerDailyUsage(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(2), daily.Total)
	require.Len(t, daily.Items, 2)
	require.Equal(t, "2021-06-02", daily.Items[0].Date)
	requireFinanceDecimalEqual(t, "2.5", daily.Items[0].PaidCost)
	requireFinanceDecimalEqual(t, "1.5", daily.Items[0].BonusCost)
	require.Equal(t, "2021-06-01", daily.Items[1].Date)
	requireFinanceDecimalEqual(t, "0.5", daily.Items[1].PaidCost)
	requireFinanceDecimalEqual(t, "3", daily.Summary.PaidCost)
	requireFinanceDecimalEqual(t, "1.5", daily.Summary.BonusCost)
	require.Equal(t, int64(2), daily.Summary.Requests)

	keyword := user.Username
	filter.Keyword = keyword
	keywordDaily, err := svc.ListLedgerDailyUsage(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(2), keywordDaily.Total)
	require.Len(t, keywordDaily.Items, 2)

	filter.Keyword = "no-such-user-keyword"
	emptyDaily, err := svc.ListLedgerDailyUsage(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(0), emptyDaily.Total)
	require.Empty(t, emptyDaily.Items)

	snapshot, err := repo.GetUserLedgerSnapshot(ctx, user.ID)
	require.NoError(t, err)
	requireFinanceDecimalEqual(t, "100", snapshot.Balance)
	requireFinanceDecimalEqual(t, "70", snapshot.PaidBalance)
	requireFinanceDecimalEqual(t, "30", snapshot.BonusBalance)
}

func TestLedgerTransactionQueriesIntegration(t *testing.T) {
	ctx := context.Background()
	svc, _ := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "ledger-tx-operator", service.RoleAdmin, "0", "0")
	userA := createFinanceIntegrationUser(t, "ledger-tx-a", service.RoleUser, "0", "0")
	userB := createFinanceIntegrationUser(t, "ledger-tx-b", service.RoleUser, "0", "0")
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM wallet_ledger WHERE user_id IN ($1, $2)`, userA.ID, userB.ID)
	})

	_, err := integrationDB.ExecContext(
		ctx,
		`INSERT INTO wallet_ledger
		 (user_id, operation, reference, operator_id, reason, paid_delta, bonus_delta,
		  paid_after, bonus_after, frozen_paid_after, frozen_bonus_after, created_at)
		 VALUES
		 ($1, 'manual_credit', 'tx-a-manual', $3, 'A 手工充值', 5, 1, 5, 1, 0, 0, $4),
		 ($1, 'checkin', '2021-06-02', NULL, '每日签到', 0, 0.5, 5, 1.5, 0, 0, $5),
		 ($2, 'manual_credit', 'tx-b-manual', $3, 'B 手工充值', 9, 0, 9, 0, 0, 0, $4)`,
		userA.ID, userB.ID, operator.ID,
		time.Date(2021, 6, 2, 8, 0, 0, 0, time.UTC),
		time.Date(2021, 6, 2, 9, 0, 0, 0, time.UTC),
	)
	require.NoError(t, err)

	startAt := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)
	endAt := time.Date(2021, 6, 3, 0, 0, 0, 0, time.UTC)
	filter := domain.LedgerFilter{
		Page:     1,
		PageSize: 20,
		UserID:   &userA.ID,
		StartAt:  &startAt,
		EndAt:    &endAt,
		Timezone: "UTC",
	}
	page, err := svc.ListLedgerTransactions(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(2), page.Total)
	require.Len(t, page.Items, 2)
	require.Equal(t, "checkin", page.Items[0].Operation)
	requireFinanceDecimalEqual(t, "0.5", page.Items[0].BonusDelta)
	require.Nil(t, page.Items[0].OperatorID)
	require.Equal(t, "manual_credit", page.Items[1].Operation)
	requireFinanceDecimalEqual(t, "5", page.Items[1].PaidDelta)
	require.NotNil(t, page.Items[1].OperatorID)
	require.Equal(t, operator.ID, *page.Items[1].OperatorID)
	require.Equal(t, operator.Username, page.Items[1].OperatorUsername)

	filter.Operation = "manual_credit"
	filtered, err := svc.ListLedgerTransactions(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total)
	require.Equal(t, "tx-a-manual", filtered.Items[0].Reference)

	filter.Operation = ""
	filter.Keyword = "B 手工充值"
	empty, err := svc.ListLedgerTransactions(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, int64(0), empty.Total)

	userLedger, err := svc.GetUserLedger(ctx, userA.ID, domain.LedgerFilter{
		Page:     1,
		PageSize: 20,
		UserID:   &userB.ID,
		StartAt:  &startAt,
		EndAt:    &endAt,
		Timezone: "UTC",
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), userLedger.Total)
	for _, item := range userLedger.Items {
		require.Equal(t, userA.ID, item.UserID)
	}
	requireFinanceDecimalEqual(t, "0", userLedger.Snapshot.Balance)

	_, err = svc.GetUserLedger(ctx, userA.ID, domain.LedgerFilter{
		Page:     -1,
		PageSize: 20,
		Timezone: "UTC",
	})
	require.Error(t, err)
}
