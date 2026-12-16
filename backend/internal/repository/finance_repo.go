package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

var _ service.FinanceRepository = (*financeRepository)(nil)

type financeRepository struct {
	client *dbent.Client
}

func NewFinanceRepository(client *dbent.Client) service.FinanceRepository {
	return &financeRepository{client: client}
}

func (r *financeRepository) RunInTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	if dbent.TxFromContext(ctx) != nil {
		return fn(ctx)
	}
	client := clientFromContext(ctx, r.client)
	tx, err := client.Tx(ctx)
	if err != nil {
		if errors.Is(err, dbent.ErrTxStarted) {
			return fn(ctx)
		}
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(dbent.NewTxContext(ctx, tx)); err != nil {
		return err
	}
	return tx.Commit()
}

const manualCreditRecordColumns = `
	id, user_id, paid_amount, bonus_amount, reason, reference, remark,
	idempotency_key, operator_id, created_at`

const manualCreditSelectBase = `
SELECT mc.id, mc.user_id,
       COALESCE(target_user.email, ''), COALESCE(target_user.username, ''),
       mc.paid_amount, mc.bonus_amount,
       mc.reason, mc.reference, mc.remark,
       mc.idempotency_key, mc.operator_id,
       COALESCE(operator_user.username, ''),
       mc.created_at,
       reversal.id, reversal.created_at, COALESCE(reversal.reason, ''), reversal.operator_id,
       COALESCE(reversal_operator.username, '')
FROM manual_credits mc
JOIN users target_user ON target_user.id = mc.user_id
LEFT JOIN users operator_user ON operator_user.id = mc.operator_id
LEFT JOIN manual_credit_reversals reversal ON reversal.manual_credit_id = mc.id
LEFT JOIN users reversal_operator ON reversal_operator.id = reversal.operator_id`

func (r *financeRepository) FindManualCreditByIdempotencyKey(
	ctx context.Context,
	operatorID int64,
	key string,
) (*domain.ManualCreditRecord, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT ` + manualCreditRecordColumns + `
		FROM manual_credits
		WHERE operator_id = $1 AND idempotency_key = $2`
	var record domain.ManualCreditRecord
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{operatorID, key},
		&record.ID,
		&record.UserID,
		&record.PaidAmount,
		&record.BonusAmount,
		&record.Reason,
		&record.Reference,
		&record.Remark,
		&record.IdempotencyKey,
		&record.OperatorID,
		&record.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	record.CreatedAt = record.CreatedAt.UTC()
	return &record, nil
}

func (r *financeRepository) InsertManualCreditIfAbsent(
	ctx context.Context,
	record *domain.ManualCreditRecord,
) (*domain.ManualCreditRecord, bool, error) {
	if record == nil {
		return nil, false, errors.New("manual credit record is nil")
	}
	client := clientFromContext(ctx, r.client)
	query := `INSERT INTO manual_credits
		(user_id, paid_amount, bonus_amount, reason, reference, remark, idempotency_key, operator_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (operator_id, idempotency_key) DO NOTHING
		RETURNING ` + manualCreditRecordColumns
	inserted := &domain.ManualCreditRecord{}
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{
			record.UserID,
			domain.FormatFinanceAmount(record.PaidAmount),
			domain.FormatFinanceAmount(record.BonusAmount),
			record.Reason,
			record.Reference,
			record.Remark,
			record.IdempotencyKey,
			record.OperatorID,
		},
		&inserted.ID,
		&inserted.UserID,
		&inserted.PaidAmount,
		&inserted.BonusAmount,
		&inserted.Reason,
		&inserted.Reference,
		&inserted.Remark,
		&inserted.IdempotencyKey,
		&inserted.OperatorID,
		&inserted.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	inserted.CreatedAt = inserted.CreatedAt.UTC()
	return inserted, true, nil
}

func (r *financeRepository) LockManualCredit(
	ctx context.Context,
	id int64,
) (*domain.ManualCreditRecord, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT ` + manualCreditRecordColumns + `
		FROM manual_credits
		WHERE id = $1
		FOR UPDATE`
	var record domain.ManualCreditRecord
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{id},
		&record.ID,
		&record.UserID,
		&record.PaidAmount,
		&record.BonusAmount,
		&record.Reason,
		&record.Reference,
		&record.Remark,
		&record.IdempotencyKey,
		&record.OperatorID,
		&record.CreatedAt,
	)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrManualCreditNotFound, nil)
	}
	record.CreatedAt = record.CreatedAt.UTC()
	return &record, nil
}

func (r *financeRepository) GetManualCreditByID(
	ctx context.Context,
	id int64,
) (*domain.ManualCredit, error) {
	client := clientFromContext(ctx, r.client)
	query := manualCreditSelectBase + ` WHERE mc.id = $1`
	rows, err := client.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrManualCreditNotFound
	}
	record, err := scanManualCredit(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *financeRepository) GetReversalByManualCreditID(
	ctx context.Context,
	creditID int64,
) (*domain.ManualCreditReversal, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT id, manual_credit_id, operator_id, reason, created_at
		FROM manual_credit_reversals
		WHERE manual_credit_id = $1`
	var reversal domain.ManualCreditReversal
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{creditID},
		&reversal.ID,
		&reversal.ManualCreditID,
		&reversal.OperatorID,
		&reversal.Reason,
		&reversal.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	reversal.CreatedAt = reversal.CreatedAt.UTC()
	return &reversal, nil
}

func (r *financeRepository) CreateManualCreditReversalIfAbsent(
	ctx context.Context,
	reversal *domain.ManualCreditReversal,
) (*domain.ManualCreditReversal, bool, error) {
	if reversal == nil {
		return nil, false, errors.New("manual credit reversal is nil")
	}
	client := clientFromContext(ctx, r.client)
	query := `INSERT INTO manual_credit_reversals
		(manual_credit_id, operator_id, reason, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (manual_credit_id) DO NOTHING
		RETURNING id, manual_credit_id, operator_id, reason, created_at`
	createdAt := reversal.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	inserted := &domain.ManualCreditReversal{}
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{reversal.ManualCreditID, reversal.OperatorID, reversal.Reason, createdAt.UTC()},
		&inserted.ID,
		&inserted.ManualCreditID,
		&inserted.OperatorID,
		&inserted.Reason,
		&inserted.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	inserted.CreatedAt = inserted.CreatedAt.UTC()
	return inserted, true, nil
}

func (r *financeRepository) LockUserWallet(
	ctx context.Context,
	userID int64,
) (*domain.FinanceUserWallet, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT id, balance, paid_balance, bonus_balance, total_recharged, total_paid_recharged
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE`
	var wallet domain.FinanceUserWallet
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{userID},
		&wallet.UserID,
		&wallet.Balance,
		&wallet.PaidBalance,
		&wallet.BonusBalance,
		&wallet.TotalRecharged,
		&wallet.TotalPaidRecharged,
	)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrUserNotFound, nil)
	}
	return &wallet, nil
}

func (r *financeRepository) ApplyManualCreditBalance(
	ctx context.Context,
	userID int64,
	balance, bonus, totalRecharged, totalPaidRecharged decimal.Decimal,
) error {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(
		ctx,
		`UPDATE users
		 SET balance = $2::numeric,
		     bonus_balance = $3::numeric,
		     total_recharged = $4::numeric,
		     total_paid_recharged = $5::numeric,
		     updated_at = NOW()
		 WHERE id = $1 AND deleted_at IS NULL`,
		userID,
		domain.FormatFinanceAmount(balance),
		domain.FormatFinanceAmount(bonus),
		domain.FormatFinanceAmount(totalRecharged),
		domain.FormatFinanceAmount(totalPaidRecharged),
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrUserNotFound
	}
	return nil
}

func (r *financeRepository) ApplyManualCreditReversalBalance(
	ctx context.Context,
	userID int64,
	balance, bonus decimal.Decimal,
) error {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(
		ctx,
		`UPDATE users
		 SET balance = $2::numeric,
		     bonus_balance = $3::numeric,
		     updated_at = NOW()
		 WHERE id = $1 AND deleted_at IS NULL`,
		userID,
		domain.FormatFinanceAmount(balance),
		domain.FormatFinanceAmount(bonus),
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrUserNotFound
	}
	return nil
}

func (r *financeRepository) SetWalletContext(
	ctx context.Context,
	operation string,
	operatorID int64,
	reason, reference string,
) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(
		ctx,
		`SELECT set_config('wallet.operation', $1, true),
		        set_config('wallet.operator_id', $2, true),
		        set_config('wallet.reason', $3, true),
		        set_config('wallet.reference', $4, true)`,
		operation,
		strconv.FormatInt(operatorID, 10),
		reason,
		reference,
	)
	return err
}

func (r *financeRepository) CreateFinancialOperation(
	ctx context.Context,
	operation *domain.FinancialOperation,
) error {
	if operation == nil {
		return errors.New("financial operation is nil")
	}
	client := clientFromContext(ctx, r.client)
	var reversalID any
	if operation.ReversalID != nil {
		reversalID = *operation.ReversalID
	}
	createdAt := operation.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	return scanSingleRow(
		ctx,
		client,
		`INSERT INTO financial_operations
			(operation_type, operator_id, target_user_id, manual_credit_id, reversal_id,
			 paid_delta, bonus_delta, paid_before, bonus_before, paid_after, bonus_after,
			 reason, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		 RETURNING id`,
		[]any{
			operation.OperationType,
			operation.OperatorID,
			operation.TargetUserID,
			operation.ManualCreditID,
			reversalID,
			domain.FormatFinanceAmount(operation.PaidDelta),
			domain.FormatFinanceAmount(operation.BonusDelta),
			domain.FormatFinanceAmount(operation.PaidBefore),
			domain.FormatFinanceAmount(operation.BonusBefore),
			domain.FormatFinanceAmount(operation.PaidAfter),
			domain.FormatFinanceAmount(operation.BonusAfter),
			operation.Reason,
			createdAt.UTC(),
		},
		&operation.ID,
	)
}

func (r *financeRepository) ListManualCredits(
	ctx context.Context,
	filter domain.FinanceListFilter,
	page, pageSize int,
) ([]domain.ManualCredit, int64, domain.ManualCreditSummary, error) {
	where, args := buildManualCreditFilter(filter)
	client := clientFromContext(ctx, r.client)
	summaryQuery := `SELECT COUNT(*), COALESCE(SUM(mc.paid_amount), 0), COALESCE(SUM(mc.bonus_amount), 0)
		FROM manual_credits mc
		JOIN users target_user ON target_user.id = mc.user_id
		LEFT JOIN manual_credit_reversals reversal ON reversal.manual_credit_id = mc.id` + where
	var summary domain.ManualCreditSummary
	err := scanSingleRow(
		ctx,
		client,
		summaryQuery,
		args,
		&summary.Count,
		&summary.PaidAmount,
		&summary.BonusAmount,
	)
	if err != nil {
		return nil, 0, domain.ManualCreditSummary{}, err
	}
	offset := int64(page-1) * int64(pageSize)
	listArgs := append([]any{}, args...)
	limitPlaceholder := fmt.Sprintf("$%d", len(listArgs)+1)
	listArgs = append(listArgs, pageSize)
	offsetPlaceholder := fmt.Sprintf("$%d", len(listArgs)+1)
	listArgs = append(listArgs, offset)
	query := manualCreditSelectBase + where +
		` ORDER BY mc.created_at DESC, mc.id DESC LIMIT ` + limitPlaceholder +
		` OFFSET ` + offsetPlaceholder
	items, err := queryManualCredits(ctx, client, query, listArgs)
	if err != nil {
		return nil, 0, domain.ManualCreditSummary{}, err
	}
	return items, summary.Count, summary, nil
}

func (r *financeRepository) ListManualCreditsForExport(
	ctx context.Context,
	filter domain.FinanceListFilter,
) ([]domain.ManualCredit, error) {
	where, args := buildManualCreditFilter(filter)
	client := clientFromContext(ctx, r.client)
	query := manualCreditSelectBase + where + ` ORDER BY mc.created_at DESC, mc.id DESC`
	return queryManualCredits(ctx, client, query, args)
}

func (r *financeRepository) ListFinancialOperationsByCreditID(
	ctx context.Context,
	creditID int64,
) ([]domain.FinancialOperation, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT fo.id, fo.operation_type, fo.operator_id,
		       COALESCE(operator_user.username, ''),
		       fo.target_user_id, fo.manual_credit_id, fo.reversal_id,
		       fo.paid_delta, fo.bonus_delta,
		       fo.paid_before, fo.bonus_before, fo.paid_after, fo.bonus_after,
		       fo.reason, fo.created_at
		FROM financial_operations fo
		LEFT JOIN users operator_user ON operator_user.id = fo.operator_id
		WHERE fo.manual_credit_id = $1
		ORDER BY fo.id ASC`
	rows, err := client.QueryContext(ctx, query, creditID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	operations := make([]domain.FinancialOperation, 0, 2)
	for rows.Next() {
		var operation domain.FinancialOperation
		var reversalID sql.NullInt64
		if scanErr := rows.Scan(
			&operation.ID,
			&operation.OperationType,
			&operation.OperatorID,
			&operation.OperatorUsername,
			&operation.TargetUserID,
			&operation.ManualCreditID,
			&reversalID,
			&operation.PaidDelta,
			&operation.BonusDelta,
			&operation.PaidBefore,
			&operation.BonusBefore,
			&operation.PaidAfter,
			&operation.BonusAfter,
			&operation.Reason,
			&operation.CreatedAt,
		); scanErr != nil {
			return nil, scanErr
		}
		if reversalID.Valid {
			value := reversalID.Int64
			operation.ReversalID = &value
		}
		operation.CreatedAt = operation.CreatedAt.UTC()
		operations = append(operations, operation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return operations, nil
}

func queryManualCredits(
	ctx context.Context,
	client *dbent.Client,
	query string,
	args []any,
) ([]domain.ManualCredit, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]domain.ManualCredit, 0)
	for rows.Next() {
		record, scanErr := scanManualCredit(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func scanManualCredit(rows *sql.Rows) (domain.ManualCredit, error) {
	var record domain.ManualCredit
	var reversalID sql.NullInt64
	var reversedAt sql.NullTime
	var reversalReason string
	var reversalOperatorID sql.NullInt64
	var reversalOperatorUsername string
	err := rows.Scan(
		&record.ID,
		&record.UserID,
		&record.UserEmail,
		&record.UserUsername,
		&record.PaidAmount,
		&record.BonusAmount,
		&record.Reason,
		&record.Reference,
		&record.Remark,
		&record.IdempotencyKey,
		&record.OperatorID,
		&record.OperatorUsername,
		&record.CreatedAt,
		&reversalID,
		&reversedAt,
		&reversalReason,
		&reversalOperatorID,
		&reversalOperatorUsername,
	)
	if err != nil {
		return record, err
	}
	record.CreatedAt = record.CreatedAt.UTC()
	if reversalID.Valid {
		record.Status = domain.ManualCreditStatusReversed
		if reversedAt.Valid {
			value := reversedAt.Time.UTC()
			record.ReversedAt = &value
		}
		record.ReversalReason = reversalReason
		if reversalOperatorID.Valid {
			value := reversalOperatorID.Int64
			record.ReversalOperatorID = &value
		}
		record.ReversalOperatorUsername = reversalOperatorUsername
	} else {
		record.Status = domain.ManualCreditStatusCompleted
	}
	return record, nil
}

func buildManualCreditFilter(filter domain.FinanceListFilter) (string, []any) {
	clauses := make([]string, 0, 6)
	args := make([]any, 0, 6)
	addArgument := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	if filter.UserID != nil {
		clauses = append(clauses, "mc.user_id = "+addArgument(*filter.UserID))
	}
	if filter.OperatorID != nil {
		clauses = append(clauses, "mc.operator_id = "+addArgument(*filter.OperatorID))
	}
	if filter.StartAt != nil {
		clauses = append(clauses, "mc.created_at >= "+addArgument(filter.StartAt.UTC()))
	}
	if filter.EndAt != nil {
		clauses = append(clauses, "mc.created_at <= "+addArgument(filter.EndAt.UTC()))
	}
	switch filter.Status {
	case domain.ManualCreditStatusReversed:
		clauses = append(clauses, "reversal.id IS NOT NULL")
	case domain.ManualCreditStatusCompleted:
		clauses = append(clauses, "reversal.id IS NULL")
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + escapeFinanceLikePattern(keyword) + "%"
		placeholder := addArgument(pattern)
		clauses = append(clauses, fmt.Sprintf(
			"(mc.user_id::text ILIKE %s ESCAPE '\\' OR target_user.email ILIKE %s ESCAPE '\\' OR target_user.username ILIKE %s ESCAPE '\\' OR mc.reference ILIKE %s ESCAPE '\\' OR mc.remark ILIKE %s ESCAPE '\\' OR mc.reason ILIKE %s ESCAPE '\\')",
			placeholder,
			placeholder,
			placeholder,
			placeholder,
			placeholder,
			placeholder,
		))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func escapeFinanceLikePattern(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
