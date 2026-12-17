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
	"github.com/Wei-Shaw/sub2api/ent/usersubscription"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

var _ service.RefundCenterRepository = (*refundCenterRepository)(nil)

type refundCenterRepository struct {
	client *dbent.Client
}

func NewRefundCenterRepository(client *dbent.Client) service.RefundCenterRepository {
	return &refundCenterRepository{client: client}
}

const refundSourceCTE = `
WITH refund_sources AS (
    SELECT
        'payment_order'::text AS source_type,
        po.id AS source_id,
        po.user_id,
        COALESCE(NULLIF(u.email, ''), po.user_email, '') AS user_email,
        COALESCE(NULLIF(u.username, ''), po.user_name, '') AS user_username,
        po.order_type AS source_kind,
        COALESCE(po.out_trade_no, '') AS reference,
        COALESCE(NULLIF(po.payment_type, ''), NULLIF(po.provider_key, ''), '') AS description,
        po.status AS source_status,
        po.amount::numeric(20,8) AS amount,
        CASE WHEN po.order_type = 'subscription' THEN po.amount
             ELSE GREATEST(po.amount - po.bonus_amount, 0) END::numeric(20,8) AS paid_amount,
        CASE WHEN po.order_type = 'subscription' THEN 0 ELSE po.bonus_amount END::numeric(20,8) AS bonus_amount,
        po.pay_amount::numeric(20,8) AS pay_amount,
        COALESCE(NULLIF(upper(po.provider_snapshot->>'currency'), ''), 'USD') AS currency,
        COALESCE(po.provider_key, '') AS provider_key,
        COALESCE(po.subscription_days, 0) AS subscription_days,
        COALESCE(u.balance, 0)::numeric(20,8) AS current_balance,
        COALESCE(u.paid_balance, 0)::numeric(20,8) AS current_paid_balance,
        COALESCE(u.bonus_balance, 0)::numeric(20,8) AS current_bonus_balance,
        po.created_at,
        po.refund_at AS processed_at
    FROM payment_orders po
    LEFT JOIN users u ON u.id = po.user_id
    WHERE po.status IN ('COMPLETED', 'REFUND_REQUESTED', 'REFUNDING', 'REFUND_PENDING', 'REFUND_FAILED', 'REFUNDED', 'PARTIALLY_REFUNDED')
    UNION ALL
    SELECT
        'manual_credit'::text,
        mc.id,
        mc.user_id,
        COALESCE(u.email, ''),
        COALESCE(u.username, ''),
        'manual_credit'::text,
        COALESCE(NULLIF(mc.reference, ''), '#' || mc.id::text),
        mc.reason,
        CASE WHEN reversal.id IS NULL THEN 'completed' ELSE 'reversed' END,
        (mc.paid_amount + mc.bonus_amount)::numeric(20,8),
        mc.paid_amount,
        mc.bonus_amount,
        0::numeric(20,8),
        'USD'::text,
        ''::text,
        0,
        COALESCE(u.balance, 0)::numeric(20,8),
        COALESCE(u.paid_balance, 0)::numeric(20,8),
        COALESCE(u.bonus_balance, 0)::numeric(20,8),
        mc.created_at,
        reversal.created_at
    FROM manual_credits mc
    LEFT JOIN users u ON u.id = mc.user_id
    LEFT JOIN manual_credit_reversals reversal ON reversal.manual_credit_id = mc.id
)
`

const refundStateSQL = `CASE
    WHEN source_status IN ('REFUNDED', 'PARTIALLY_REFUNDED', 'reversed') THEN 'refunded'
    WHEN source_status IN ('REFUNDING', 'REFUND_PENDING') THEN 'processing'
    ELSE 'refundable'
END`

func (r *refundCenterRepository) ListRefundQueue(
	ctx context.Context,
	filter domain.RefundQueueFilter,
	page, pageSize int,
) ([]domain.RefundQueueItem, int64, error) {
	where, args := buildRefundQueueFilter(filter)
	client := clientFromContext(ctx, r.client)

	var total int64
	countQuery := refundSourceCTE + ` SELECT COUNT(*) FROM refund_sources` + where
	if err := scanSingleRow(ctx, client, countQuery, args, &total); err != nil {
		return nil, 0, err
	}

	listArgs := append([]any{}, args...)
	limitPlaceholder := "$" + strconv.Itoa(len(listArgs)+1)
	listArgs = append(listArgs, pageSize)
	offsetPlaceholder := "$" + strconv.Itoa(len(listArgs)+1)
	listArgs = append(listArgs, int64(page-1)*int64(pageSize))
	query := refundSourceCTE + `
		SELECT source_type, source_id, user_id, user_email, user_username,
		       source_kind, reference, description, source_status,
		       amount, paid_amount, bonus_amount, subscription_days, created_at, processed_at
		FROM refund_sources` + where +
		` ORDER BY created_at DESC, source_type ASC, source_id DESC LIMIT ` + limitPlaceholder +
		` OFFSET ` + offsetPlaceholder
	rows, err := client.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]domain.RefundQueueItem, 0)
	for rows.Next() {
		var item domain.RefundQueueItem
		var processedAt sql.NullTime
		if scanErr := rows.Scan(
			&item.SourceType,
			&item.SourceID,
			&item.UserID,
			&item.UserEmail,
			&item.UserUsername,
			&item.SourceKind,
			&item.Reference,
			&item.Description,
			&item.SourceStatus,
			&item.Amount,
			&item.PaidAmount,
			&item.BonusAmount,
			&item.SubscriptionDays,
			&item.CreatedAt,
			&processedAt,
		); scanErr != nil {
			return nil, 0, scanErr
		}
		item.CreatedAt = item.CreatedAt.UTC()
		if processedAt.Valid {
			value := processedAt.Time.UTC()
			item.ProcessedAt = &value
		}
		item.RefundState = domain.RefundStateForSource(item.SourceType, item.SourceStatus)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *refundCenterRepository) GetRefundSource(
	ctx context.Context,
	sourceType string,
	sourceID int64,
) (*domain.RefundSource, error) {
	client := clientFromContext(ctx, r.client)
	query := refundSourceCTE + `
		SELECT source_type, source_id, user_id, user_email, user_username,
		       source_kind, reference, description, source_status,
		       amount, paid_amount, bonus_amount, pay_amount, currency,
		       provider_key, subscription_days, current_balance,
		       current_paid_balance, current_bonus_balance, created_at, processed_at
		FROM refund_sources
		WHERE source_type = $1 AND source_id = $2`
	var source domain.RefundSource
	var processedAt sql.NullTime
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{sourceType, sourceID},
		&source.SourceType,
		&source.SourceID,
		&source.UserID,
		&source.UserEmail,
		&source.UserUsername,
		&source.SourceKind,
		&source.Reference,
		&source.Description,
		&source.SourceStatus,
		&source.Amount,
		&source.PaidAmount,
		&source.BonusAmount,
		&source.PayAmount,
		&source.Currency,
		&source.ProviderKey,
		&source.SubscriptionDays,
		&source.CurrentBalance,
		&source.CurrentPaidBalance,
		&source.CurrentBonusBalance,
		&source.CreatedAt,
		&processedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRefundSourceNotFound
	}
	if err != nil {
		return nil, err
	}
	source.CreatedAt = source.CreatedAt.UTC()
	if processedAt.Valid {
		value := processedAt.Time.UTC()
		source.ProcessedAt = &value
	}
	return &source, nil
}

func (r *refundCenterRepository) RunInTransaction(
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

func (r *refundCenterRepository) GetRefundRecordBySource(
	ctx context.Context,
	sourceType string,
	sourceID int64,
) (*domain.RefundRecord, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT id, source_type, source_id, user_id, operator_id,
		       batch_id, batch_item_id, refund_amount, paid_amount, bonus_amount,
		       subscription_days, currency, reason, external_refund_completed, created_at
		FROM refund_records
		WHERE source_type = $1 AND source_id = $2`
	var record domain.RefundRecord
	var batchID sql.NullInt64
	var batchItemID sql.NullInt64
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{sourceType, sourceID},
		&record.ID,
		&record.SourceType,
		&record.SourceID,
		&record.UserID,
		&record.OperatorID,
		&batchID,
		&batchItemID,
		&record.RefundAmount,
		&record.PaidAmount,
		&record.BonusAmount,
		&record.SubscriptionDays,
		&record.Currency,
		&record.Reason,
		&record.ExternalRefundCompleted,
		&record.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if batchID.Valid {
		value := batchID.Int64
		record.BatchID = &value
	}
	if batchItemID.Valid {
		value := batchItemID.Int64
		record.BatchItemID = &value
	}
	record.CreatedAt = record.CreatedAt.UTC()
	return &record, nil
}

func (r *refundCenterRepository) CreateRefundRecordIfAbsent(
	ctx context.Context,
	record *domain.RefundRecord,
) (*domain.RefundRecord, bool, error) {
	if record == nil {
		return nil, false, errors.New("refund record is nil")
	}
	client := clientFromContext(ctx, r.client)
	createdAt := record.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	var batchID any
	if record.BatchID != nil {
		batchID = *record.BatchID
	}
	var batchItemID any
	if record.BatchItemID != nil {
		batchItemID = *record.BatchItemID
	}
	query := `INSERT INTO refund_records
		(source_type, source_id, user_id, operator_id, batch_id, batch_item_id,
		 refund_amount, paid_amount, bonus_amount, subscription_days, currency,
		 reason, external_refund_completed, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (source_type, source_id) DO NOTHING
		RETURNING id, source_type, source_id, user_id, operator_id,
		          batch_id, batch_item_id, refund_amount, paid_amount, bonus_amount,
		          subscription_days, currency, reason, external_refund_completed, created_at`
	inserted := &domain.RefundRecord{}
	var insertedBatchID sql.NullInt64
	var insertedBatchItemID sql.NullInt64
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{
			record.SourceType,
			record.SourceID,
			record.UserID,
			record.OperatorID,
			batchID,
			batchItemID,
			domain.FormatFinanceAmount(record.RefundAmount),
			domain.FormatFinanceAmount(record.PaidAmount),
			domain.FormatFinanceAmount(record.BonusAmount),
			record.SubscriptionDays,
			record.Currency,
			record.Reason,
			record.ExternalRefundCompleted,
			createdAt.UTC(),
		},
		&inserted.ID,
		&inserted.SourceType,
		&inserted.SourceID,
		&inserted.UserID,
		&inserted.OperatorID,
		&insertedBatchID,
		&insertedBatchItemID,
		&inserted.RefundAmount,
		&inserted.PaidAmount,
		&inserted.BonusAmount,
		&inserted.SubscriptionDays,
		&inserted.Currency,
		&inserted.Reason,
		&inserted.ExternalRefundCompleted,
		&inserted.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if insertedBatchID.Valid {
		value := insertedBatchID.Int64
		inserted.BatchID = &value
	}
	if insertedBatchItemID.Valid {
		value := insertedBatchItemID.Int64
		inserted.BatchItemID = &value
	}
	inserted.CreatedAt = inserted.CreatedAt.UTC()
	return inserted, true, nil
}

func (r *refundCenterRepository) LockPaymentOrderForRefund(
	ctx context.Context,
	orderID int64,
) (*domain.RefundPaymentOrder, error) {
	client := clientFromContext(ctx, r.client)
	query := `SELECT id, user_id, order_type, status,
		       amount::numeric(20,8), bonus_amount::numeric(20,8),
		       subscription_group_id, COALESCE(subscription_days, 0),
		       COALESCE(NULLIF(upper(provider_snapshot->>'currency'), ''), 'USD'),
		       COALESCE(provider_key, ''), COALESCE(payment_type, '')
		FROM payment_orders
		WHERE id = $1
		FOR UPDATE`
	var order domain.RefundPaymentOrder
	var groupID sql.NullInt64
	err := scanSingleRow(
		ctx,
		client,
		query,
		[]any{orderID},
		&order.ID,
		&order.UserID,
		&order.OrderType,
		&order.Status,
		&order.Amount,
		&order.BonusAmount,
		&groupID,
		&order.SubscriptionDays,
		&order.Currency,
		&order.ProviderKey,
		&order.PaymentType,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRefundSourceNotFound
	}
	if err != nil {
		return nil, err
	}
	if groupID.Valid {
		value := groupID.Int64
		order.SubscriptionGroupID = &value
	}
	return &order, nil
}

func (r *refundCenterRepository) LockActiveSubscriptionForRefund(
	ctx context.Context,
	userID int64,
	groupID int64,
) (*service.UserSubscription, error) {
	client := clientFromContext(ctx, r.client)
	sub, err := client.UserSubscription.Query().
		Where(
			usersubscription.UserIDEQ(userID),
			usersubscription.GroupIDEQ(groupID),
			usersubscription.StatusEQ(service.SubscriptionStatusActive),
			usersubscription.ExpiresAtGT(time.Now().UTC()),
		).
		Order(dbent.Desc(usersubscription.FieldExpiresAt)).
		ForUpdate().
		First(ctx)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrSubscriptionNotFound, nil)
	}
	return userSubscriptionEntityToService(sub), nil
}

func (r *refundCenterRepository) LockUserWallet(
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

func (r *refundCenterRepository) ApplyCashRefundWalletBalance(
	ctx context.Context,
	userID int64,
	balance decimal.Decimal,
	bonus decimal.Decimal,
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

func (r *refundCenterRepository) SetWalletContext(
	ctx context.Context,
	operation string,
	operatorID int64,
	reason string,
	reference string,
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

func (r *refundCenterRepository) MarkPaymentOrderCashRefunded(
	ctx context.Context,
	orderID int64,
	amount decimal.Decimal,
	reason string,
	refundedAt time.Time,
) error {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(
		ctx,
		`UPDATE payment_orders
		 SET status = 'REFUNDED',
		     refund_amount = $2::numeric,
		     refund_reason = $3,
		     refund_at = $4,
		     force_refund = FALSE,
		     failed_at = NULL,
		     failed_reason = NULL,
		     updated_at = NOW()
		 WHERE id = $1`,
		orderID,
		domain.FormatFinanceAmount(amount),
		reason,
		refundedAt.UTC(),
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrRefundSourceNotFound
	}
	return nil
}

func (r *refundCenterRepository) WritePaymentRefundAudit(
	ctx context.Context,
	orderID int64,
	action string,
	operator string,
	detail string,
) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(
		ctx,
		`INSERT INTO payment_audit_logs (order_id, action, detail, operator, created_at)
		 VALUES ($1, $2, $3, $4, NOW())
		 ON CONFLICT (order_id, action) DO NOTHING`,
		strconv.FormatInt(orderID, 10),
		action,
		detail,
		operator,
	)
	return err
}

func buildRefundQueueFilter(filter domain.RefundQueueFilter) (string, []any) {
	clauses := make([]string, 0, 7)
	args := make([]any, 0, 7)
	addArgument := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	if filter.UserID != nil {
		clauses = append(clauses, "user_id = "+addArgument(*filter.UserID))
	}
	if filter.SourceType != "" {
		clauses = append(clauses, "source_type = "+addArgument(filter.SourceType))
	}
	switch filter.Status {
	case domain.RefundQueueStatusUnrefunded:
		clauses = append(clauses, "("+refundStateSQL+") IN ('refundable', 'processing')")
	case domain.RefundQueueStatusRefundable, domain.RefundQueueStatusProcessing, domain.RefundQueueStatusRefunded:
		clauses = append(clauses, "("+refundStateSQL+") = "+addArgument(filter.Status))
	}
	if filter.StartAt != nil {
		clauses = append(clauses, "created_at >= "+addArgument(filter.StartAt.UTC()))
	}
	if filter.EndAt != nil {
		clauses = append(clauses, "created_at <= "+addArgument(filter.EndAt.UTC()))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + escapeFinanceLikePattern(keyword) + "%"
		placeholder := addArgument(pattern)
		clauses = append(clauses, fmt.Sprintf(
			"(source_type ILIKE %s ESCAPE '\\' OR source_id::text ILIKE %s ESCAPE '\\' OR user_id::text ILIKE %s ESCAPE '\\' OR user_email ILIKE %s ESCAPE '\\' OR user_username ILIKE %s ESCAPE '\\' OR reference ILIKE %s ESCAPE '\\' OR description ILIKE %s ESCAPE '\\')",
			placeholder,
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
