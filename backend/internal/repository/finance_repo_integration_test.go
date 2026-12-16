//go:build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

var financeIntegrationSeq atomic.Uint64

type financeIntegrationWallet struct {
	Balance            decimal.Decimal
	PaidBalance        decimal.Decimal
	BonusBalance       decimal.Decimal
	TotalRecharged     decimal.Decimal
	TotalPaidRecharged decimal.Decimal
}

type financeIntegrationLedgerRow struct {
	Operation  string
	Reference  sql.NullString
	OperatorID sql.NullInt64
	Reason     sql.NullString
	PaidDelta  decimal.Decimal
	BonusDelta decimal.Decimal
	PaidAfter  decimal.Decimal
	BonusAfter decimal.Decimal
}

func newFinanceIntegrationService(t *testing.T) (*service.FinanceService, service.FinanceRepository) {
	t.Helper()
	client := testEntClient(t)
	repo := NewFinanceRepository(client)
	return service.NewFinanceService(repo), repo
}

func createFinanceIntegrationUser(
	t *testing.T,
	prefix string,
	role string,
	balance string,
	bonus string,
) *service.User {
	t.Helper()
	client := testEntClient(t)
	suffix := fmt.Sprintf("%d-%d", time.Now().UnixNano(), financeIntegrationSeq.Add(1))
	user := mustCreateUser(t, client, &service.User{
		Email:    prefix + "-" + suffix + "@example.com",
		Username: prefix + "-" + suffix,
		Role:     role,
		Status:   service.StatusActive,
		Balance:  0,
	})
	setFinanceIntegrationWallet(t, user.ID, balance, bonus)
	return user
}

func setFinanceIntegrationWallet(t *testing.T, userID int64, balance, bonus string) {
	t.Helper()
	_, err := integrationDB.ExecContext(
		context.Background(),
		`UPDATE users
		 SET balance = $2::numeric,
		     bonus_balance = $3::numeric,
		     total_recharged = $2::numeric,
		     total_paid_recharged = $2::numeric - $3::numeric
		 WHERE id = $1`,
		userID,
		balance,
		bonus,
	)
	require.NoError(t, err)
}

func loadFinanceIntegrationWallet(t *testing.T, userID int64) financeIntegrationWallet {
	t.Helper()
	var wallet financeIntegrationWallet
	err := scanSingleRow(
		context.Background(),
		integrationDB,
		`SELECT balance, paid_balance, bonus_balance, total_recharged, total_paid_recharged
		 FROM users WHERE id = $1`,
		[]any{userID},
		&wallet.Balance,
		&wallet.PaidBalance,
		&wallet.BonusBalance,
		&wallet.TotalRecharged,
		&wallet.TotalPaidRecharged,
	)
	require.NoError(t, err)
	return wallet
}

func requireFinanceIntegrationWallet(
	t *testing.T,
	userID int64,
	balance, paid, bonus, totalRecharged, totalPaidRecharged string,
) {
	t.Helper()
	wallet := loadFinanceIntegrationWallet(t, userID)
	requireFinanceDecimalEqual(t, balance, wallet.Balance)
	requireFinanceDecimalEqual(t, paid, wallet.PaidBalance)
	requireFinanceDecimalEqual(t, bonus, wallet.BonusBalance)
	requireFinanceDecimalEqual(t, totalRecharged, wallet.TotalRecharged)
	requireFinanceDecimalEqual(t, totalPaidRecharged, wallet.TotalPaidRecharged)
}

func requireFinanceDecimalEqual(t *testing.T, expected string, actual decimal.Decimal) {
	t.Helper()
	want := decimal.RequireFromString(expected)
	require.Truef(t, want.Equal(actual), "expected %s, got %s", want.String(), actual.String())
}

func loadFinanceIntegrationLedgerRow(t *testing.T, userID int64, reference string) financeIntegrationLedgerRow {
	t.Helper()
	var row financeIntegrationLedgerRow
	err := scanSingleRow(
		context.Background(),
		integrationDB,
		`SELECT operation, reference, operator_id, reason, paid_delta, bonus_delta, paid_after, bonus_after
		 FROM wallet_ledger
		 WHERE user_id = $1 AND reference = $2`,
		[]any{userID, reference},
		&row.Operation,
		&row.Reference,
		&row.OperatorID,
		&row.Reason,
		&row.PaidDelta,
		&row.BonusDelta,
		&row.PaidAfter,
		&row.BonusAfter,
	)
	require.NoError(t, err)
	return row
}

func countFinanceIntegrationRows(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	var count int64
	require.NoError(t, integrationDB.QueryRowContext(context.Background(), query, args...).Scan(&count))
	return count
}

func financeIntegrationLetterToken() string {
	value := financeIntegrationSeq.Add(1)
	if value == 0 {
		return "a"
	}
	var builder strings.Builder
	for value > 0 {
		builder.WriteByte(byte('a' + value%26))
		value /= 26
	}
	return builder.String()
}

func TestFinanceManualCreditLifecycleIntegration(t *testing.T) {
	ctx := context.Background()
	svc, _ := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "finance-op-lifecycle", service.RoleAdmin, "0", "0")
	target := createFinanceIntegrationUser(t, "finance-user-lifecycle", service.RoleUser, "100", "30")
	request := domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "10.25",
		BonusAmount: "2.5",
		Reason:      "  线下转账  ",
		Reference:   " BANK-LIFECYCLE-001 ",
		Remark:      " 首笔充值 ",
	}

	record, err := svc.CreateManualCredit(ctx, operator.ID, "lifecycle-idempotency-key", request)
	require.NoError(t, err)
	require.NotZero(t, record.ID)
	require.Equal(t, target.ID, record.UserID)
	require.Equal(t, target.Email, record.UserEmail)
	require.Equal(t, target.Username, record.UserUsername)
	requireFinanceDecimalEqual(t, "10.25", record.PaidAmount)
	requireFinanceDecimalEqual(t, "2.5", record.BonusAmount)
	require.Equal(t, "线下转账", record.Reason)
	require.Equal(t, "BANK-LIFECYCLE-001", record.Reference)
	require.Equal(t, "首笔充值", record.Remark)
	require.Equal(t, "lifecycle-idempotency-key", record.IdempotencyKey)
	require.Equal(t, operator.ID, record.OperatorID)
	require.Equal(t, operator.Username, record.OperatorUsername)
	require.Equal(t, domain.ManualCreditStatusCompleted, record.Status)
	require.Nil(t, record.ReversedAt)
	require.Nil(t, record.ReversalOperatorID)

	requireFinanceIntegrationWallet(t, target.ID, "112.75", "80.25", "32.5", "112.75", "80.25")
	ledger := loadFinanceIntegrationLedgerRow(t, target.ID, fmt.Sprintf("manual_credit:%d", record.ID))
	require.Equal(t, domain.FinancialOperationTypeManualCredit, ledger.Operation)
	require.True(t, ledger.Reference.Valid)
	require.True(t, ledger.OperatorID.Valid)
	require.Equal(t, operator.ID, ledger.OperatorID.Int64)
	require.True(t, ledger.Reason.Valid)
	require.Equal(t, "线下转账", ledger.Reason.String)
	requireFinanceDecimalEqual(t, "10.25", ledger.PaidDelta)
	requireFinanceDecimalEqual(t, "2.5", ledger.BonusDelta)
	requireFinanceDecimalEqual(t, "80.25", ledger.PaidAfter)
	requireFinanceDecimalEqual(t, "32.5", ledger.BonusAfter)

	detail, err := svc.GetManualCreditDetail(ctx, record.ID)
	require.NoError(t, err)
	requireFinanceDecimalEqual(t, "100", detail.Before.Balance)
	requireFinanceDecimalEqual(t, "70", detail.Before.PaidBalance)
	requireFinanceDecimalEqual(t, "30", detail.Before.BonusBalance)
	requireFinanceDecimalEqual(t, "112.75", detail.After.Balance)
	requireFinanceDecimalEqual(t, "80.25", detail.After.PaidBalance)
	requireFinanceDecimalEqual(t, "32.5", detail.After.BonusBalance)
	require.Len(t, detail.Operations, 1)
	creation := detail.Operations[0]
	require.Equal(t, domain.FinancialOperationTypeManualCredit, creation.OperationType)
	require.Equal(t, operator.ID, creation.OperatorID)
	require.Equal(t, operator.Username, creation.OperatorUsername)
	require.Equal(t, target.ID, creation.TargetUserID)
	require.Equal(t, record.ID, creation.ManualCreditID)
	require.Nil(t, creation.ReversalID)
	requireFinanceDecimalEqual(t, "10.25", creation.PaidDelta)
	requireFinanceDecimalEqual(t, "2.5", creation.BonusDelta)
	requireFinanceDecimalEqual(t, "70", creation.PaidBefore)
	requireFinanceDecimalEqual(t, "30", creation.BonusBefore)
	requireFinanceDecimalEqual(t, "80.25", creation.PaidAfter)
	requireFinanceDecimalEqual(t, "32.5", creation.BonusAfter)
	require.Equal(t, "线下转账", creation.Reason)

	repeatRequest := request
	repeatRequest.PaidAmount = "10.25000000"
	repeatRequest.BonusAmount = "2.50000000"
	repeat, err := svc.CreateManualCredit(ctx, operator.ID, "  lifecycle-idempotency-key  ", repeatRequest)
	require.NoError(t, err)
	require.Equal(t, record.ID, repeat.ID)
	requireFinanceIntegrationWallet(t, target.ID, "112.75", "80.25", "32.5", "112.75", "80.25")
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credits WHERE operator_id = $1 AND idempotency_key = $2`,
		operator.ID,
		"lifecycle-idempotency-key",
	))
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM financial_operations WHERE manual_credit_id = $1`,
		record.ID,
	))
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM wallet_ledger WHERE user_id = $1 AND reference = $2`,
		target.ID,
		fmt.Sprintf("manual_credit:%d", record.ID),
	))

	conflictRequest := request
	conflictRequest.PaidAmount = "10.26"
	_, err = svc.CreateManualCredit(ctx, operator.ID, "lifecycle-idempotency-key", conflictRequest)
	require.ErrorIs(t, err, service.ErrIdempotencyKeyConflict)
	requireFinanceIntegrationWallet(t, target.ID, "112.75", "80.25", "32.5", "112.75", "80.25")

	_, err = svc.CreateManualCredit(ctx, operator.ID, "missing-user-key", domain.ManualCreditRequest{
		UserID:     target.ID + 1000000,
		PaidAmount: "1",
		Reason:     "missing user",
	})
	require.ErrorIs(t, err, service.ErrUserNotFound)
	require.EqualValues(t, 0, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credits WHERE operator_id = $1 AND idempotency_key = $2`,
		operator.ID,
		"missing-user-key",
	))

	otherOperator := createFinanceIntegrationUser(t, "finance-op-second", service.RoleAdmin, "0", "0")
	secondRecord, err := svc.CreateManualCredit(ctx, otherOperator.ID, "lifecycle-idempotency-key", request)
	require.NoError(t, err)
	require.NotEqual(t, record.ID, secondRecord.ID)
	require.Equal(t, otherOperator.ID, secondRecord.OperatorID)
}

func TestFinanceManualCreditReversalAndAppendOnlyIntegration(t *testing.T) {
	ctx := context.Background()
	svc, _ := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "finance-op-reverse", service.RoleAdmin, "0", "0")
	target := createFinanceIntegrationUser(t, "finance-user-reverse", service.RoleUser, "100", "30")
	record, err := svc.CreateManualCredit(ctx, operator.ID, "reverse-key", domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "10.25",
		BonusAmount: "2.5",
		Reason:      "线下转账",
		Reference:   "BANK-REVERSE-001",
	})
	require.NoError(t, err)
	requireFinanceIntegrationWallet(t, target.ID, "112.75", "80.25", "32.5", "112.75", "80.25")

	detail, err := svc.ReverseManualCredit(ctx, operator.ID, record.ID, "  操作错误  ")
	require.NoError(t, err)
	require.Equal(t, record.ID, detail.Record.ID)
	require.Equal(t, domain.ManualCreditStatusReversed, detail.Record.Status)
	require.NotNil(t, detail.Record.ReversedAt)
	require.Equal(t, "操作错误", detail.Record.ReversalReason)
	require.NotNil(t, detail.Record.ReversalOperatorID)
	require.Equal(t, operator.ID, *detail.Record.ReversalOperatorID)
	require.Equal(t, operator.Username, detail.Record.ReversalOperatorUsername)
	requireFinanceDecimalEqual(t, "10.25", detail.Record.PaidAmount)
	requireFinanceDecimalEqual(t, "2.5", detail.Record.BonusAmount)
	require.Equal(t, "线下转账", detail.Record.Reason)
	require.Equal(t, "BANK-REVERSE-001", detail.Record.Reference)

	requireFinanceDecimalEqual(t, "100", detail.Before.Balance)
	requireFinanceDecimalEqual(t, "112.75", detail.After.Balance)
	requireFinanceIntegrationWallet(t, target.ID, "100", "70", "30", "112.75", "80.25")
	require.Len(t, detail.Operations, 2)
	require.Equal(t, domain.FinancialOperationTypeManualCredit, detail.Operations[0].OperationType)
	reversalOperation := detail.Operations[1]
	require.Equal(t, domain.FinancialOperationTypeManualCreditReverse, reversalOperation.OperationType)
	require.NotNil(t, reversalOperation.ReversalID)
	require.Equal(t, operator.ID, reversalOperation.OperatorID)
	require.Equal(t, operator.Username, reversalOperation.OperatorUsername)
	require.Equal(t, target.ID, reversalOperation.TargetUserID)
	require.Equal(t, record.ID, reversalOperation.ManualCreditID)
	requireFinanceDecimalEqual(t, "-10.25", reversalOperation.PaidDelta)
	requireFinanceDecimalEqual(t, "-2.5", reversalOperation.BonusDelta)
	requireFinanceDecimalEqual(t, "80.25", reversalOperation.PaidBefore)
	requireFinanceDecimalEqual(t, "32.5", reversalOperation.BonusBefore)
	requireFinanceDecimalEqual(t, "70", reversalOperation.PaidAfter)
	requireFinanceDecimalEqual(t, "30", reversalOperation.BonusAfter)
	require.Equal(t, "操作错误", reversalOperation.Reason)

	reversalReference := fmt.Sprintf("manual_credit:%d:reversal:%d", record.ID, *reversalOperation.ReversalID)
	reversalLedger := loadFinanceIntegrationLedgerRow(t, target.ID, reversalReference)
	require.Equal(t, domain.FinancialOperationTypeManualCreditReverse, reversalLedger.Operation)
	requireFinanceDecimalEqual(t, "-10.25", reversalLedger.PaidDelta)
	requireFinanceDecimalEqual(t, "-2.5", reversalLedger.BonusDelta)
	requireFinanceDecimalEqual(t, "70", reversalLedger.PaidAfter)
	requireFinanceDecimalEqual(t, "30", reversalLedger.BonusAfter)

	_, err = svc.ReverseManualCredit(ctx, operator.ID, record.ID, "重复冲正")
	require.ErrorIs(t, err, service.ErrManualCreditAlreadyReversed)
	requireFinanceIntegrationWallet(t, target.ID, "100", "70", "30", "112.75", "80.25")
	require.EqualValues(t, 2, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM financial_operations WHERE manual_credit_id = $1`,
		record.ID,
	))

	insufficientTarget := createFinanceIntegrationUser(t, "finance-user-insufficient", service.RoleUser, "100", "30")
	insufficientRecord, err := svc.CreateManualCredit(ctx, operator.ID, "reverse-insufficient-key", domain.ManualCreditRequest{
		UserID:      insufficientTarget.ID,
		PaidAmount:  "10",
		BonusAmount: "5",
		Reason:      "线下转账",
	})
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`UPDATE users SET balance = balance - 31, bonus_balance = bonus_balance - 31 WHERE id = $1`,
		insufficientTarget.ID,
	)
	require.NoError(t, err)
	requireFinanceIntegrationWallet(t, insufficientTarget.ID, "84", "80", "4", "115", "80")
	_, err = svc.ReverseManualCredit(ctx, operator.ID, insufficientRecord.ID, "余额不足")
	require.ErrorIs(t, err, service.ErrInsufficientBalanceForReversal)
	requireFinanceIntegrationWallet(t, insufficientTarget.ID, "84", "80", "4", "115", "80")
	unchanged, err := svc.GetManualCreditDetail(ctx, insufficientRecord.ID)
	require.NoError(t, err)
	require.Equal(t, domain.ManualCreditStatusCompleted, unchanged.Record.Status)
	require.Len(t, unchanged.Operations, 1)
	require.EqualValues(t, 0, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credit_reversals WHERE manual_credit_id = $1`,
		insufficientRecord.ID,
	))

	_, err = integrationDB.ExecContext(ctx, `UPDATE manual_credits SET reason = 'changed' WHERE id = $1`, record.ID)
	require.Error(t, err)
	_, err = integrationDB.ExecContext(ctx, `DELETE FROM manual_credits WHERE id = $1`, record.ID)
	require.Error(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`UPDATE financial_operations SET reason = 'changed' WHERE manual_credit_id = $1`,
		record.ID,
	)
	require.Error(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`DELETE FROM financial_operations WHERE manual_credit_id = $1`,
		record.ID,
	)
	require.Error(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`UPDATE manual_credit_reversals SET reason = 'changed' WHERE manual_credit_id = $1`,
		record.ID,
	)
	require.Error(t, err)
	_, err = integrationDB.ExecContext(
		ctx,
		`DELETE FROM manual_credit_reversals WHERE manual_credit_id = $1`,
		record.ID,
	)
	require.Error(t, err)
	require.EqualValues(t, 6, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM pg_trigger
		 WHERE NOT tgisinternal
		   AND tgname IN (
		     'trg_manual_credits_append_only',
		     'trg_financial_operations_append_only',
		     'trg_manual_credit_reversals_append_only',
		     'trg_manual_credits_no_truncate',
		     'trg_financial_operations_no_truncate',
		     'trg_manual_credit_reversals_no_truncate'
		   )`,
	))

	stored, err := svc.GetManualCreditDetail(ctx, record.ID)
	require.NoError(t, err)
	require.Equal(t, "线下转账", stored.Record.Reason)
	require.Equal(t, "操作错误", stored.Record.ReversalReason)
	require.Len(t, stored.Operations, 2)
}

func TestFinanceConcurrentCreateIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	svc, _ := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "finance-op-concurrent", service.RoleAdmin, "0", "0")
	target := createFinanceIntegrationUser(t, "finance-user-concurrent", service.RoleUser, "20", "5")

	const workers = 6
	request := domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "10.125",
		BonusAmount: "1.25",
		Reason:      "并发幂等",
		Reference:   "CONCURRENT-IDEMPOTENT",
	}
	results := make([]*domain.ManualCredit, workers)
	errs := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			results[index], errs[index] = svc.CreateManualCredit(
				ctx,
				operator.ID,
				"concurrent-idempotency-key",
				request,
			)
		}(i)
	}
	close(start)
	wg.Wait()

	for i := 0; i < workers; i++ {
		require.NoErrorf(t, errs[i], "worker %d", i)
		require.NotNil(t, results[i])
		require.Equal(t, results[0].ID, results[i].ID)
	}
	requireFinanceIntegrationWallet(t, target.ID, "31.375", "25.125", "6.25", "31.375", "25.125")
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credits WHERE operator_id = $1 AND idempotency_key = $2`,
		operator.ID,
		"concurrent-idempotency-key",
	))
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM financial_operations WHERE manual_credit_id = $1`,
		results[0].ID,
	))
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM wallet_ledger WHERE user_id = $1 AND reference = $2`,
		target.ID,
		fmt.Sprintf("manual_credit:%d", results[0].ID),
	))

	distinctTarget := createFinanceIntegrationUser(t, "finance-user-distinct", service.RoleUser, "20", "5")
	amounts := []string{"1.1", "2.2", "3.3", "4.4", "5.5"}
	distinctErrs := make([]error, len(amounts))
	distinctStart := make(chan struct{})
	for i := range amounts {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-distinctStart
			_, distinctErrs[index] = svc.CreateManualCredit(
				ctx,
				operator.ID,
				fmt.Sprintf("distinct-key-%d", index),
				domain.ManualCreditRequest{
					UserID:     distinctTarget.ID,
					PaidAmount: amounts[index],
					Reason:     "并发不同幂等键",
				},
			)
		}(i)
	}
	close(distinctStart)
	wg.Wait()
	for i := range distinctErrs {
		require.NoErrorf(t, distinctErrs[i], "distinct worker %d", i)
	}
	requireFinanceIntegrationWallet(t, distinctTarget.ID, "36.5", "31.5", "5", "36.5", "31.5")
	require.EqualValues(t, len(amounts), countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credits WHERE user_id = $1`,
		distinctTarget.ID,
	))
}

func TestFinanceConcurrentReversalIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	svc, _ := newFinanceIntegrationService(t)
	operator := createFinanceIntegrationUser(t, "finance-op-reverse-race", service.RoleAdmin, "0", "0")
	target := createFinanceIntegrationUser(t, "finance-user-reverse-race", service.RoleUser, "100", "30")
	first, err := svc.CreateManualCredit(ctx, operator.ID, "reverse-race-first", domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "10.25",
		BonusAmount: "2.5",
		Reason:      "并发冲正",
	})
	require.NoError(t, err)

	const workers = 6
	start := make(chan struct{})
	results := make([]*domain.ManualCreditDetail, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			results[index], errs[index] = svc.ReverseManualCredit(ctx, operator.ID, first.ID, "并发冲正")
		}(i)
	}
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("concurrent reversal did not finish")
	}

	successes := 0
	alreadyReversed := 0
	for i := 0; i < workers; i++ {
		if errs[i] == nil {
			successes++
			require.NotNil(t, results[i])
			require.Equal(t, domain.ManualCreditStatusReversed, results[i].Record.Status)
			continue
		}
		require.ErrorIs(t, errs[i], service.ErrManualCreditAlreadyReversed)
		alreadyReversed++
	}
	require.Equal(t, 1, successes)
	require.Equal(t, workers-1, alreadyReversed)
	requireFinanceIntegrationWallet(t, target.ID, "100", "70", "30", "112.75", "80.25")
	require.EqualValues(t, 1, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM manual_credit_reversals WHERE manual_credit_id = $1`,
		first.ID,
	))
	require.EqualValues(t, 2, countFinanceIntegrationRows(
		t,
		`SELECT COUNT(*) FROM financial_operations WHERE manual_credit_id = $1`,
		first.ID,
	))

	second, err := svc.CreateManualCredit(ctx, operator.ID, "reverse-race-second", domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "3",
		BonusAmount: "1",
		Reason:      "并发冲正第二笔",
	})
	require.NoError(t, err)
	third, err := svc.CreateManualCredit(ctx, operator.ID, "reverse-race-third", domain.ManualCreditRequest{
		UserID:      target.ID,
		PaidAmount:  "7.5",
		BonusAmount: "1.5",
		Reason:      "并发冲正第三笔",
	})
	require.NoError(t, err)
	requireFinanceIntegrationWallet(t, target.ID, "113", "80.5", "32.5", "125.75", "90.75")

	startMix := make(chan struct{})
	mixErrs := make([]error, 3)
	var fourth *domain.ManualCredit
	wg.Add(3)
	go func() {
		defer wg.Done()
		<-startMix
		_, mixErrs[0] = svc.ReverseManualCredit(ctx, operator.ID, second.ID, "并发冲正第二笔")
	}()
	go func() {
		defer wg.Done()
		<-startMix
		_, mixErrs[1] = svc.ReverseManualCredit(ctx, operator.ID, third.ID, "并发冲正第三笔")
	}()
	go func() {
		defer wg.Done()
		<-startMix
		fourth, mixErrs[2] = svc.CreateManualCredit(ctx, operator.ID, "reverse-race-fourth", domain.ManualCreditRequest{
			UserID:      target.ID,
			PaidAmount:  "2",
			BonusAmount: "0.5",
			Reason:      "并发入账第四笔",
		})
	}()
	close(startMix)
	doneMix := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneMix)
	}()
	select {
	case <-doneMix:
	case <-time.After(15 * time.Second):
		t.Fatal("concurrent reversal and credit did not finish")
	}
	for i := range mixErrs {
		require.NoErrorf(t, mixErrs[i], "mixed worker %d", i)
	}
	requireFinanceIntegrationWallet(t, target.ID, "102.5", "72", "30.5", "128.25", "92.75")
	require.Equal(t, domain.ManualCreditStatusReversed, mustLoadManualCreditStatus(t, svc, second.ID))
	require.Equal(t, domain.ManualCreditStatusReversed, mustLoadManualCreditStatus(t, svc, third.ID))
	require.NotNil(t, fourth)
	require.Equal(t, domain.ManualCreditStatusCompleted, mustLoadManualCreditStatus(t, svc, fourth.ID))
}

func mustLoadManualCreditStatus(t *testing.T, svc *service.FinanceService, creditID int64) string {
	t.Helper()
	detail, err := svc.GetManualCreditDetail(context.Background(), creditID)
	require.NoError(t, err)
	return detail.Record.Status
}

func TestFinanceManualCreditListFilterAndExportIntegration(t *testing.T) {
	ctx := context.Background()
	svc, repo := newFinanceIntegrationService(t)
	client := testEntClient(t)
	operatorToken := financeIntegrationLetterToken()
	operator := mustCreateUser(t, client, &service.User{
		Email:    "financelistoperator" + operatorToken + "@example.com",
		Username: "financelistoperator" + operatorToken,
		Role:     service.RoleAdmin,
		Status:   service.StatusActive,
	})
	setFinanceIntegrationWallet(t, operator.ID, "0", "0")
	targetAToken := financeIntegrationLetterToken()
	targetA := mustCreateUser(t, client, &service.User{
		Email:    "financelistalpha" + targetAToken + "@example.com",
		Username: "financelistalpha" + targetAToken,
		Role:     service.RoleUser,
		Status:   service.StatusActive,
	})
	setFinanceIntegrationWallet(t, targetA.ID, "50", "10")
	targetBToken := financeIntegrationLetterToken()
	targetB := mustCreateUser(t, client, &service.User{
		Email:    "financelistbeta" + targetBToken + "@example.com",
		Username: "financelistbeta" + targetBToken,
		Role:     service.RoleUser,
		Status:   service.StatusActive,
	})
	setFinanceIntegrationWallet(t, targetB.ID, "50", "10")

	recordA, err := svc.CreateManualCredit(ctx, operator.ID, "list-key-a", domain.ManualCreditRequest{
		UserID:      targetA.ID,
		PaidAmount:  "10",
		BonusAmount: "1",
		Reason:      "reason-listing-alpha",
		Reference:   "REF-UNIQUE-ALPHA",
		Remark:      "remark-one",
	})
	require.NoError(t, err)
	cut := time.Now().UTC()
	time.Sleep(25 * time.Millisecond)
	recordB, err := svc.CreateManualCredit(ctx, operator.ID, "list-key-b", domain.ManualCreditRequest{
		UserID:      targetB.ID,
		PaidAmount:  "20",
		BonusAmount: "2",
		Reason:      "=formula-alpha",
		Reference:   "REF-UNIQUE-BETA",
		Remark:      "quoted,\"remark\"",
	})
	require.NoError(t, err)
	_, err = svc.ReverseManualCredit(ctx, operator.ID, recordA.ID, "reverse-listing")
	require.NoError(t, err)

	operatorID := operator.ID
	all, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 2, all.Total)
	require.Equal(t, 1, all.Pages)
	require.Equal(t, 1, all.Page)
	require.Equal(t, 20, all.PageSize)
	require.EqualValues(t, 2, all.Summary.Count)
	requireFinanceDecimalEqual(t, "30", all.Summary.PaidAmount)
	requireFinanceDecimalEqual(t, "3", all.Summary.BonusAmount)
	requireFinanceDecimalEqual(t, "33", all.Summary.TotalAmount())
	require.Len(t, all.Items, 2)
	require.Equal(t, recordB.ID, all.Items[0].ID)
	require.Equal(t, domain.ManualCreditStatusCompleted, all.Items[0].Status)
	require.Equal(t, recordA.ID, all.Items[1].ID)
	require.Equal(t, domain.ManualCreditStatusReversed, all.Items[1].Status)
	require.NotNil(t, all.Items[1].ReversedAt)

	pageOne, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   1,
		OperatorID: &operatorID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 2, pageOne.Total)
	require.Equal(t, 2, pageOne.Pages)
	require.Len(t, pageOne.Items, 1)
	require.Equal(t, recordB.ID, pageOne.Items[0].ID)
	require.EqualValues(t, 2, pageOne.Summary.Count)
	requireFinanceDecimalEqual(t, "33", pageOne.Summary.TotalAmount())

	pageTwo, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       2,
		PageSize:   1,
		OperatorID: &operatorID,
	})
	require.NoError(t, err)
	require.Len(t, pageTwo.Items, 1)
	require.Equal(t, recordA.ID, pageTwo.Items[0].ID)

	completed, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
		Status:     domain.ManualCreditStatusCompleted,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, completed.Total)
	require.Len(t, completed.Items, 1)
	require.Equal(t, recordB.ID, completed.Items[0].ID)
	require.EqualValues(t, 1, completed.Summary.Count)
	requireFinanceDecimalEqual(t, "20", completed.Summary.PaidAmount)
	requireFinanceDecimalEqual(t, "2", completed.Summary.BonusAmount)

	reversed, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
		Status:     domain.ManualCreditStatusReversed,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, reversed.Total)
	require.Len(t, reversed.Items, 1)
	require.Equal(t, recordA.ID, reversed.Items[0].ID)
	require.EqualValues(t, 1, reversed.Summary.Count)
	requireFinanceDecimalEqual(t, "10", reversed.Summary.PaidAmount)
	requireFinanceDecimalEqual(t, "1", reversed.Summary.BonusAmount)

	userID := targetA.ID
	byUser, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:     1,
		PageSize: 20,
		UserID:   &userID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, byUser.Total)
	require.Equal(t, recordA.ID, byUser.Items[0].ID)

	keywordCases := []struct {
		keyword string
		wantID  int64
	}{
		{keyword: "REF-UNIQUE-ALPHA", wantID: recordA.ID},
		{keyword: "REF-UNIQUE-BETA", wantID: recordB.ID},
		{keyword: "remark-one", wantID: recordA.ID},
		{keyword: "reason-listing-alpha", wantID: recordA.ID},
		{keyword: targetB.Email, wantID: recordB.ID},
		{keyword: targetB.Username, wantID: recordB.ID},
		{keyword: "=formula-alpha", wantID: recordB.ID},
		{keyword: fmt.Sprintf("%d", targetB.ID), wantID: recordB.ID},
	}
	for _, tc := range keywordCases {
		t.Run("keyword "+tc.keyword, func(t *testing.T) {
			result, listErr := svc.ListManualCredits(ctx, domain.FinanceListFilter{
				Page:       1,
				PageSize:   20,
				OperatorID: &operatorID,
				Keyword:    tc.keyword,
			})
			require.NoError(t, listErr)
			require.EqualValues(t, 1, result.Total)
			require.Len(t, result.Items, 1)
			require.Equal(t, tc.wantID, result.Items[0].ID)
		})
	}

	started, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
		StartAt:    &cut,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, started.Total)
	require.Equal(t, recordB.ID, started.Items[0].ID)

	ended, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
		EndAt:      &cut,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, ended.Total)
	require.Equal(t, recordA.ID, ended.Items[0].ID)

	before := cut.Add(-time.Hour)
	_, err = svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
		StartAt:    &cut,
		EndAt:      &before,
	})
	require.ErrorIs(t, err, domain.ErrFinanceTimeRangeInvalid)

	missingOperatorID := operator.ID + 1000000
	empty, err := svc.ListManualCredits(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &missingOperatorID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 0, empty.Total)
	require.Equal(t, 1, empty.Pages)
	require.NotNil(t, empty.Items)
	require.Empty(t, empty.Items)
	requireFinanceDecimalEqual(t, "0", empty.Summary.TotalAmount())

	exported, err := repo.ListManualCreditsForExport(ctx, domain.FinanceListFilter{
		Page:       1,
		PageSize:   20,
		OperatorID: &operatorID,
	})
	require.NoError(t, err)
	require.Len(t, exported, 2)
	require.Equal(t, recordB.ID, exported[0].ID)
	require.Equal(t, recordA.ID, exported[1].ID)

	csvData, err := domain.BuildManualCreditCSV(exported)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(string(csvData), "\xef\xbb\xbf"))
	csvText := string(csvData)
	require.Contains(t, csvText, "record_id,user_id,username,email,paid_amount,bonus_amount,total_amount,reason,reference,remark,operator_id,operator_username,created_at,status,reversed_at,reversal_reason,reversal_operator_id,reversal_operator_username\r\n")
	require.Contains(t, csvText, "'=formula-alpha")
	require.Contains(t, csvText, "quoted,\"\"remark\"\"")
	require.Contains(t, csvText, "reverse-listing")
}
