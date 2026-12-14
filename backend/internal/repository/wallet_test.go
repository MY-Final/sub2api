package repository

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func walletTestDB(test *testing.T) *sql.DB {
	test.Helper()
	dsn := os.Getenv("WALLET_TEST_DSN")
	if dsn == "" {
		test.Skip("设置 WALLET_TEST_DSN 后运行 PostgreSQL 资金测试")
	}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := pq.ParseURL(dsn)
		require.NoError(test, err)
		dsn = parsed
	}
	admin, err := sql.Open("postgres", dsn)
	require.NoError(test, err)
	test.Cleanup(func() { require.NoError(test, admin.Close()) })
	name := fmt.Sprintf("wallet_billing_%d", time.Now().UnixNano())
	_, err = admin.Exec("CREATE DATABASE " + name)
	require.NoError(test, err)
	test.Cleanup(func() {
		_, err := admin.Exec("DROP DATABASE " + name)
		require.NoError(test, err)
	})
	db, err := sql.Open("postgres", dsn+" dbname="+name)
	require.NoError(test, err)
	test.Cleanup(func() { require.NoError(test, db.Close()) })
	require.NoError(test, ApplyMigrations(test.Context(), db))
	return db
}

func TestWalletBilling(test *testing.T) {
	db := walletTestDB(test)
	repo := NewUsageBillingRepository(nil, db)
	ctx := test.Context()
	_, err := db.Exec(`INSERT INTO users(id, email, password_hash, balance, bonus_balance)
		SELECT id, id || '@example.com', '', 10, 3 FROM generate_series(41, 48) AS id;
		INSERT INTO api_keys(id, user_id, key, name, deleted_at) VALUES (7,42,'deleted','deleted',NOW()), (8,43,'active','active',NULL);
		INSERT INTO accounts(id, name, platform, type, extra, deleted_at) VALUES
		(9,'deleted','openai','apikey','{}',NOW()),
		(10,'daily','openai','apikey','{"quota_used":10,"quota_limit":100,"quota_daily_limit":50}',NULL),
		(11,'weekly','openai','apikey','{"quota_weekly_limit":20}',NULL)`)
	require.NoError(test, err)
	checkWallet := func(test *testing.T, userID int64, balance, bonus, frozen, frozenBonus float64) {
		test.Helper()
		var actual [4]float64
		err := db.QueryRow(`SELECT balance, bonus_balance, frozen_balance, frozen_bonus_balance FROM users WHERE id = $1`, userID).
			Scan(&actual[0], &actual[1], &actual[2], &actual[3])
		require.NoError(test, err)
		require.Equal(test, [4]float64{balance, bonus, frozen, frozenBonus}, actual)
	}
	test.Run("BalanceAndOverdraft", func(test *testing.T) {
		for _, charge := range []struct {
			request              string
			cost, balance, bonus float64
		}{{"sufficient", 2.5, 7.5, .5}, {"overdraft", 12.5, -5, 0}} {
			result, err := repo.Apply(ctx, &service.UsageBillingCommand{RequestID: charge.request, UserID: 41, APIKeyID: 1, BalanceCost: charge.cost})
			require.NoError(test, err)
			require.True(test, result.Applied)
			require.Equal(test, charge.balance, *result.NewBalance)
			require.Equal(test, charge.balance < 0, result.BalanceOverdrafted)
			checkWallet(test, 41, charge.balance, charge.bonus, 0, 0)
		}
		_, err := repo.Apply(ctx, &service.UsageBillingCommand{RequestID: "missing-user", UserID: 999, BalanceCost: 10})
		require.ErrorIs(test, err, service.ErrUserNotFound)
	})
	test.Run("DeletedKeyAndAccount", func(test *testing.T) {
		result, err := repo.Apply(ctx, &service.UsageBillingCommand{
			RequestID: "deleted-key", UserID: 42, APIKeyID: 7, BalanceCost: 10, APIKeyQuotaCost: 10, APIKeyRateLimitCost: 10,
		})
		require.NoError(test, err)
		require.Equal(test, 0.0, *result.NewBalance)
		require.False(test, result.APIKeyQuotaExhausted)
		checkWallet(test, 42, 0, 0, 0, 0)
		result, err = repo.Apply(ctx, &service.UsageBillingCommand{
			RequestID: "deleted-account", UserID: 48, APIKeyID: 4, BalanceCost: 10,
			AccountID: 9, AccountType: service.AccountTypeServiceAccount, AccountQuotaCost: 4,
		})
		require.NoError(test, err)
		require.Equal(test, 0.0, *result.NewBalance)
		require.Nil(test, result.QuotaState)
		checkWallet(test, 48, 0, 0, 0, 0)
	})
	test.Run("CounterFailureRollsBack", func(test *testing.T) {
		_, err := db.Exec(`ALTER TABLE api_keys ADD CONSTRAINT wallet_test_usage CHECK (usage_5h < 10)`)
		require.NoError(test, err)
		command := &service.UsageBillingCommand{RequestID: "rollback", UserID: 43, APIKeyID: 8, BalanceCost: 4, APIKeyRateLimitCost: 10}
		_, err = repo.Apply(ctx, command)
		require.ErrorContains(test, err, "wallet_test_usage")
		checkWallet(test, 43, 10, 3, 0, 0)
		var clean bool
		err = db.QueryRow(`SELECT NOT EXISTS (SELECT FROM usage_billing_dedup WHERE request_id='rollback')
			AND NOT EXISTS (SELECT FROM wallet_usage WHERE user_id=43)
			AND NOT EXISTS (SELECT FROM wallet_ledger WHERE user_id=43 AND paid_delta < 0)`).Scan(&clean)
		require.NoError(test, err)
		require.True(test, clean)
		_, err = db.Exec(`ALTER TABLE api_keys DROP CONSTRAINT wallet_test_usage`)
		require.NoError(test, err)
		result, err := repo.Apply(ctx, command)
		require.NoError(test, err)
		require.True(test, result.Applied)
		checkWallet(test, 43, 6, 0, 0, 0)
	})
	test.Run("AccountQuotaHints", func(test *testing.T) {
		for _, account := range []int64{10, 11} {
			result, err := repo.Apply(ctx, &service.UsageBillingCommand{
				RequestID: fmt.Sprintf("quota-%d", account), UserID: 44, AccountID: account, AccountType: service.AccountTypeAPIKey,
				AccountQuotaCost: 2.5, AccountQuotaHasDailyLimit: account == 10,
			})
			require.NoError(test, err)
			if account == 10 {
				require.Equal(test, 12.5, result.QuotaState.TotalUsed)
				require.Equal(test, 2.5, result.QuotaState.DailyUsed)
			} else {
				require.Equal(test, 2.5, result.QuotaState.WeeklyUsed)
				require.Equal(test, 20.0, result.QuotaState.WeeklyLimit)
			}
		}
		tx, err := db.BeginTx(ctx, nil)
		require.NoError(test, err)
		defer tx.Rollback()
		for _, hints := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			state, err := incrementUsageBillingAccountQuota(ctx, tx, 9, 2.5, hints[0], hints[1])
			require.ErrorIs(test, err, service.ErrAccountNotFound, "hints=%v", hints)
			require.Nil(test, state)
		}
	})
	test.Run("ConcurrentDuplicateCharges", func(test *testing.T) {
		var group sync.WaitGroup
		var outcomes [16]service.UsageBillingBatchOutcome
		for index := range outcomes {
			group.Go(func() {
				outcomes[index].Result, outcomes[index].Err = repo.Apply(ctx, &service.UsageBillingCommand{
					RequestID: fmt.Sprintf("parallel-%d", index%8), UserID: 45, APIKeyID: 5, BalanceCost: 1,
				})
			})
		}
		group.Wait()
		var applied int
		for _, outcome := range outcomes {
			require.NoError(test, outcome.Err)
			if outcome.Result.Applied {
				applied++
			}
		}
		require.Equal(test, 8, applied)
		checkWallet(test, 45, 2, 0, 0, 0)
		var verified bool
		err := db.QueryRow(`SELECT count(*)=8 AND sum(paid_cost)=5 AND sum(bonus_cost)=3 FROM wallet_usage WHERE user_id=45`).Scan(&verified)
		require.NoError(test, err)
		require.True(test, verified)
	})
	test.Run("BatchAllocation", func(test *testing.T) {
		commands := []*service.UsageBillingCommand{
			{UserID: 46, APIKeyID: 6, RequestID: "first", BalanceCost: 2},
			{UserID: 46, APIKeyID: 1, RequestID: "second", BalanceCost: 4},
			{UserID: 46, APIKeyID: 3, RequestID: "last", BalanceCost: 5},
		}
		outcomes, err := repo.ApplyBatch(ctx, commands)
		require.NoError(test, err)
		for index, balance := range []float64{8, 4, -1} {
			require.NoError(test, outcomes[index].Err)
			require.Equal(test, balance, *outcomes[index].Result.NewBalance)
			require.Equal(test, balance < 0, outcomes[index].Result.BalanceOverdrafted)
			var paid, bonus float64
			err := db.QueryRow(`SELECT paid_cost, bonus_cost FROM wallet_usage WHERE user_id=46 AND request_id=$1`, commands[index].RequestID).Scan(&paid, &bonus)
			require.NoError(test, err)
			require.Equal(test, []float64{2, 1, 0}[index], bonus)
			require.Equal(test, commands[index].BalanceCost, paid+bonus)
		}
		outcomes, err = repo.ApplyBatch(ctx, commands)
		require.NoError(test, err)
		for _, outcome := range outcomes {
			require.NoError(test, outcome.Err)
			require.False(test, outcome.Result.Applied)
		}
		checkWallet(test, 46, -1, 0, 0, 0)
	})
	test.Run("ImageHolds", func(test *testing.T) {
		hold := func(batch string, amount float64) *service.BatchImageBalanceHoldCommand {
			return &service.BatchImageBalanceHoldCommand{
				RequestID: service.BatchImageHoldRequestID(batch), BatchID: batch, UserID: 47, APIKeyID: 6, HoldAmount: amount,
			}
		}
		_, err := repo.ReserveBatchImageBalance(ctx, hold("excess", 11))
		require.ErrorIs(test, err, service.ErrBatchImageInsufficientBalance)
		result, err := repo.ReserveBatchImageBalance(ctx, hold("first", 2.5))
		require.NoError(test, err)
		require.Equal(test, 7.5, *result.NewBalance)
		require.Equal(test, 2.5, *result.FrozenBalance)
		_, err = repo.ReserveBatchImageBalance(ctx, hold("second", 4))
		require.NoError(test, err)
		checkWallet(test, 47, 3.5, 0, 6.5, 3)

		phantom := hold("missing", 1)
		phantom.RequestID = service.BatchImageReleaseRequestID(phantom.BatchID)
		result, err = repo.ReleaseBatchImageBalance(ctx, phantom)
		require.NoError(test, err)
		require.Nil(test, result.NewBalance)
		require.Nil(test, result.FrozenBalance)
		capture := hold("second", 4)
		capture.RequestID = service.BatchImageCaptureRequestID(capture.BatchID)
		capture.ActualAmount = 5
		_, err = repo.CaptureBatchImageBalance(ctx, capture)
		require.ErrorIs(test, err, service.ErrBatchImageSettlementCostExceedsHold)
		checkWallet(test, 47, 3.5, 0, 6.5, 3)

		capture.ActualAmount, capture.RequestFingerprint = 1.25, ""
		result, err = repo.CaptureBatchImageBalance(ctx, capture)
		require.NoError(test, err)
		require.Equal(test, 6.25, *result.NewBalance)
		require.Equal(test, 2.5, *result.FrozenBalance)
		checkWallet(test, 47, 6.25, 0, 2.5, 2.5)
		var paid, bonus float64
		err = db.QueryRow(`SELECT paid_cost, bonus_cost FROM wallet_usage WHERE user_id=47 AND request_id=$1`, capture.RequestID).Scan(&paid, &bonus)
		require.NoError(test, err)
		require.Equal(test, .75, paid)
		require.Equal(test, .5, bonus)
		result, err = repo.CaptureBatchImageBalance(ctx, capture)
		require.NoError(test, err)
		require.False(test, result.Applied)

		release := hold("first", 2.5)
		release.RequestID = service.BatchImageReleaseRequestID(release.BatchID)
		result, err = repo.ReleaseBatchImageBalance(ctx, release)
		require.NoError(test, err)
		require.Equal(test, 8.75, *result.NewBalance)
		require.Equal(test, 0.0, *result.FrozenBalance)
		checkWallet(test, 47, 8.75, 2.5, 0, 0)
	})
}
