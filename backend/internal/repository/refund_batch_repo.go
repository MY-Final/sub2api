package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.RefundBatchRepository = (*refundBatchRepository)(nil)

type refundBatchRepository struct {
	client *dbent.Client
}

func NewRefundBatchRepository(client *dbent.Client) service.RefundBatchRepository {
	return &refundBatchRepository{client: client}
}

const refundBatchSelectColumns = `
	id, operator_id, reason, mode, status, idempotency_scope, idempotency_key,
	total_count, processed_count, succeeded_count, failed_count, error_message,
	started_at, finished_at, created_at, updated_at`

const refundBatchAliasedColumns = `
	b.id, b.operator_id, b.reason, b.mode, b.status, b.idempotency_scope, b.idempotency_key,
	b.total_count, b.processed_count, b.succeeded_count, b.failed_count, b.error_message,
	b.started_at, b.finished_at, b.created_at, b.updated_at`

const refundBatchItemSelectColumns = `
	id, batch_id, sequence_no, source_type, source_id, user_id,
	user_email, user_username, reference, description,
	refund_amount::numeric(20,8), paid_amount::numeric(20,8),
	bonus_amount::numeric(20,8), subscription_days, status,
	error_code, error_message, refund_record_id, processed_at, created_at, updated_at`

func (r *refundBatchRepository) RunInTransaction(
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

func (r *refundBatchRepository) CreateRefundBatch(
	ctx context.Context,
	batch *domain.RefundBatch,
	items []domain.RefundBatchItem,
) (*domain.RefundBatch, bool, error) {
	if batch == nil {
		return nil, false, errors.New("refund batch is nil")
	}
	var result *domain.RefundBatch
	var inserted bool
	err := r.RunInTransaction(ctx, func(txCtx context.Context) error {
		client := clientFromContext(txCtx, r.client)
		now := batch.CreatedAt
		if now.IsZero() {
			now = time.Now().UTC()
		}
		query := `INSERT INTO refund_batches
			(operator_id, reason, mode, status, idempotency_scope, idempotency_key, total_count,
			 processed_count, succeeded_count, failed_count, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 0, 0, 0, $8, $8)
			ON CONFLICT (operator_id, idempotency_scope, idempotency_key) DO NOTHING
			RETURNING ` + refundBatchSelectColumns
		created, scanErr := scanRefundBatch(
			txCtx,
			client,
			query,
			[]any{
				batch.OperatorID,
				batch.Reason,
				batch.Mode,
				batch.Status,
				batch.IdempotencyScope,
				batch.IdempotencyKey,
				batch.TotalCount,
				now.UTC(),
			},
		)
		if errors.Is(scanErr, sql.ErrNoRows) {
			existing, existingErr := r.getRefundBatchByIdempotencyKeyTx(
				txCtx,
				client,
				batch.OperatorID,
				batch.IdempotencyScope,
				batch.IdempotencyKey,
			)
			if existingErr != nil {
				return existingErr
			}
			result = existing
			inserted = false
			return nil
		}
		if scanErr != nil {
			return scanErr
		}
		created.Items = make([]domain.RefundBatchItem, 0, len(items))
		for index := range items {
			item := items[index]
			item.BatchID = created.ID
			if item.SequenceNo <= 0 {
				item.SequenceNo = index + 1
			}
			if item.Status == "" {
				item.Status = domain.RefundBatchItemStatusPending
			}
			if item.CreatedAt.IsZero() {
				item.CreatedAt = now.UTC()
			}
			item.UpdatedAt = item.CreatedAt
			insertQuery := `INSERT INTO refund_batch_items
				(batch_id, sequence_no, source_type, source_id, user_id,
				 user_email, user_username, reference, description,
				 refund_amount, paid_amount, bonus_amount, subscription_days,
				 status, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,
				        $10::numeric, $11::numeric, $12::numeric, $13, $14, $15, $15)
				RETURNING id, created_at, updated_at`
			insertErr := scanSingleRow(
				txCtx,
				client,
				insertQuery,
				[]any{
					item.BatchID,
					item.SequenceNo,
					item.SourceType,
					item.SourceID,
					item.UserID,
					item.UserEmail,
					item.UserUsername,
					item.Reference,
					item.Description,
					domain.FormatFinanceAmount(item.RefundAmount),
					domain.FormatFinanceAmount(item.PaidAmount),
					domain.FormatFinanceAmount(item.BonusAmount),
					item.SubscriptionDays,
					item.Status,
					item.CreatedAt.UTC(),
				},
				&item.ID,
				&item.CreatedAt,
				&item.UpdatedAt,
			)
			if insertErr != nil {
				return insertErr
			}
			item.CreatedAt = item.CreatedAt.UTC()
			item.UpdatedAt = item.UpdatedAt.UTC()
			created.Items = append(created.Items, item)
		}
		result = created
		inserted = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return result, inserted, nil
}

func (r *refundBatchRepository) GetRefundBatch(
	ctx context.Context,
	batchID int64,
) (*domain.RefundBatch, error) {
	var result *domain.RefundBatch
	err := r.RunInTransaction(ctx, func(txCtx context.Context) error {
		client := clientFromContext(txCtx, r.client)
		batch, err := r.getRefundBatchTx(txCtx, client, batchID)
		if err != nil {
			return err
		}
		result = batch
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *refundBatchRepository) getRefundBatchTx(
	ctx context.Context,
	client *dbent.Client,
	batchID int64,
) (*domain.RefundBatch, error) {
	query := `SELECT ` + refundBatchSelectColumns + `
		FROM refund_batches
		WHERE id = $1`
	batch, err := scanRefundBatch(ctx, client, query, []any{batchID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRefundBatchNotFound
	}
	if err != nil {
		return nil, err
	}
	items, err := listRefundBatchItems(ctx, client, batchID)
	if err != nil {
		return nil, err
	}
	batch.Items = items
	return batch, nil
}

func (r *refundBatchRepository) getRefundBatchByIdempotencyKeyTx(
	ctx context.Context,
	client *dbent.Client,
	operatorID int64,
	idempotencyScope string,
	idempotencyKey string,
) (*domain.RefundBatch, error) {
	query := `SELECT ` + refundBatchSelectColumns + `
		FROM refund_batches
		WHERE operator_id = $1 AND idempotency_scope = $2 AND idempotency_key = $3`
	batch, err := scanRefundBatch(
		ctx,
		client,
		query,
		[]any{operatorID, idempotencyScope, idempotencyKey},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRefundBatchNotFound
	}
	if err != nil {
		return nil, err
	}
	items, err := listRefundBatchItems(ctx, client, batch.ID)
	if err != nil {
		return nil, err
	}
	batch.Items = items
	return batch, nil
}

func (r *refundBatchRepository) ListRefundBatches(
	ctx context.Context,
	filter domain.RefundBatchFilter,
) ([]domain.RefundBatch, int64, error) {
	client := clientFromContext(ctx, r.client)
	where := ""
	args := make([]any, 0, 3)
	if filter.Status != "" && filter.Status != domain.RefundBatchStatusAll {
		args = append(args, filter.Status)
		where = " WHERE status = $1"
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM refund_batches` + where
	if err := scanSingleRow(ctx, client, countQuery, args, &total); err != nil {
		return nil, 0, err
	}

	listArgs := append([]any{}, args...)
	limitPlaceholder := "$" + strconv.Itoa(len(listArgs)+1)
	listArgs = append(listArgs, filter.PageSize)
	offsetPlaceholder := "$" + strconv.Itoa(len(listArgs)+1)
	listArgs = append(listArgs, int64(filter.Page-1)*int64(filter.PageSize))
	query := `SELECT ` + refundBatchSelectColumns + `
		FROM refund_batches` + where +
		` ORDER BY created_at DESC, id DESC LIMIT ` + limitPlaceholder +
		` OFFSET ` + offsetPlaceholder
	rows, err := client.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	batches := make([]domain.RefundBatch, 0)
	for rows.Next() {
		batch, rowErr := scanRefundBatchRow(rows)
		if rowErr != nil {
			return nil, 0, rowErr
		}
		batches = append(batches, *batch)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return batches, total, nil
}

func (r *refundBatchRepository) ClaimRefundBatch(
	ctx context.Context,
	leaseOwner string,
	leaseTTL time.Duration,
	now time.Time,
) (*domain.RefundBatch, error) {
	var claimed *domain.RefundBatch
	err := r.RunInTransaction(ctx, func(txCtx context.Context) error {
		client := clientFromContext(txCtx, r.client)
		expiresAt := now.Add(leaseTTL).UTC()
		query := `WITH candidate AS (
			SELECT id
			FROM refund_batches
			WHERE status = 'pending'
			   OR (status = 'running' AND (lease_expires_at IS NULL OR lease_expires_at <= $3))
			ORDER BY id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE refund_batches b
		SET status = 'running',
		    lease_owner = $1,
		    lease_expires_at = $2,
		    started_at = COALESCE(b.started_at, $3),
		    updated_at = $3
		FROM candidate
		WHERE b.id = candidate.id
		RETURNING ` + refundBatchAliasedColumns
		batch, scanErr := scanRefundBatch(
			txCtx,
			client,
			query,
			[]any{leaseOwner, expiresAt, now.UTC()},
		)
		if errors.Is(scanErr, sql.ErrNoRows) {
			return nil
		}
		if scanErr != nil {
			return scanErr
		}
		items, itemsErr := listRefundBatchItems(txCtx, client, batch.ID)
		if itemsErr != nil {
			return itemsErr
		}
		batch.Items = items
		claimed = batch
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

func (r *refundBatchRepository) RenewRefundBatchLease(
	ctx context.Context,
	batchID int64,
	leaseOwner string,
	leaseTTL time.Duration,
	now time.Time,
) (bool, error) {
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(
		ctx,
		`UPDATE refund_batches
		 SET lease_expires_at = $3,
		     updated_at = $4
		 WHERE id = $1
		   AND status = 'running'
		   AND lease_owner = $2
		   AND lease_expires_at IS NOT NULL
		   AND lease_expires_at > $4`,
		batchID,
		leaseOwner,
		now.Add(leaseTTL).UTC(),
		now.UTC(),
	)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (r *refundBatchRepository) UpdateRefundBatchItem(
	ctx context.Context,
	batchID int64,
	itemID int64,
	result domain.RefundBatchItemResult,
	now time.Time,
) error {
	client := clientFromContext(ctx, r.client)
	var refundRecordID any
	if result.RefundRecordID != nil {
		refundRecordID = *result.RefundRecordID
	}
	processedAt := result.ProcessedAt
	if processedAt.IsZero() {
		processedAt = now
	}
	execResult, err := client.ExecContext(
		ctx,
		`UPDATE refund_batch_items
		 SET status = $3,
		     error_code = $4,
		     error_message = $5,
		     refund_record_id = $6,
		     refund_amount = $7::numeric,
		     paid_amount = $8::numeric,
		     bonus_amount = $9::numeric,
		     subscription_days = $10,
		     processed_at = $11,
		     updated_at = $11
		 WHERE id = $1 AND batch_id = $2`,
		itemID,
		batchID,
		result.Status,
		result.ErrorCode,
		result.ErrorMessage,
		refundRecordID,
		domain.FormatFinanceAmount(result.RefundAmount),
		domain.FormatFinanceAmount(result.PaidAmount),
		domain.FormatFinanceAmount(result.BonusAmount),
		result.SubscriptionDays,
		processedAt.UTC(),
	)
	if err != nil {
		return err
	}
	affected, err := execResult.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrRefundBatchItemNotFound
	}
	return recomputeRefundBatchCounts(ctx, client, batchID, now)
}

func (r *refundBatchRepository) FinishRefundBatch(
	ctx context.Context,
	batchID int64,
	leaseOwner string,
	status string,
	errorMessage string,
	now time.Time,
) error {
	return r.RunInTransaction(ctx, func(txCtx context.Context) error {
		client := clientFromContext(txCtx, r.client)
		var lockedID int64
		err := scanSingleRow(
			txCtx,
			client,
			`SELECT id FROM refund_batches
			 WHERE id = $1
			   AND status = 'running'
			   AND lease_owner = $2
			   AND lease_expires_at IS NOT NULL
			   AND lease_expires_at > $3
			 FOR UPDATE`,
			[]any{batchID, leaseOwner, now.UTC()},
			&lockedID,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrRefundBatchLeaseLost
		}
		if err != nil {
			return err
		}
		if err := recomputeRefundBatchCounts(txCtx, client, batchID, now); err != nil {
			return err
		}
		_, err = client.ExecContext(
			txCtx,
			`UPDATE refund_batches
			 SET status = $3,
			     error_message = $4,
			     finished_at = $5,
			     lease_owner = '',
			     lease_expires_at = NULL,
			     updated_at = $5
			 WHERE id = $1 AND status = 'running' AND lease_owner = $2`,
			batchID,
			leaseOwner,
			status,
			errorMessage,
			now.UTC(),
		)
		return err
	})
}

func recomputeRefundBatchCounts(
	ctx context.Context,
	client *dbent.Client,
	batchID int64,
	now time.Time,
) error {
	_, err := client.ExecContext(
		ctx,
		`UPDATE refund_batches b
		 SET processed_count = counts.processed,
		     succeeded_count = counts.succeeded,
		     failed_count = counts.failed,
		     updated_at = $2
		 FROM (
		     SELECT
		         COUNT(*) FILTER (WHERE status IN ('succeeded', 'failed'))::int AS processed,
		         COUNT(*) FILTER (WHERE status = 'succeeded')::int AS succeeded,
		         COUNT(*) FILTER (WHERE status = 'failed')::int AS failed
		     FROM refund_batch_items
		     WHERE batch_id = $1
		 ) counts
		 WHERE b.id = $1`,
		batchID,
		now.UTC(),
	)
	return err
}

func scanRefundBatch(
	ctx context.Context,
	client *dbent.Client,
	query string,
	args []any,
) (*domain.RefundBatch, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	batch, err := scanRefundBatchRow(rows)
	if err != nil {
		return nil, err
	}
	return batch, rows.Err()
}

type refundBatchScanner interface {
	Scan(dest ...any) error
}

func scanRefundBatchRow(scanner refundBatchScanner) (*domain.RefundBatch, error) {
	var batch domain.RefundBatch
	var startedAt sql.NullTime
	var finishedAt sql.NullTime
	err := scanner.Scan(
		&batch.ID,
		&batch.OperatorID,
		&batch.Reason,
		&batch.Mode,
		&batch.Status,
		&batch.IdempotencyScope,
		&batch.IdempotencyKey,
		&batch.TotalCount,
		&batch.ProcessedCount,
		&batch.SucceededCount,
		&batch.FailedCount,
		&batch.ErrorMessage,
		&startedAt,
		&finishedAt,
		&batch.CreatedAt,
		&batch.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if startedAt.Valid {
		value := startedAt.Time.UTC()
		batch.StartedAt = &value
	}
	if finishedAt.Valid {
		value := finishedAt.Time.UTC()
		batch.FinishedAt = &value
	}
	batch.CreatedAt = batch.CreatedAt.UTC()
	batch.UpdatedAt = batch.UpdatedAt.UTC()
	return &batch, nil
}

func listRefundBatchItems(
	ctx context.Context,
	client *dbent.Client,
	batchID int64,
) ([]domain.RefundBatchItem, error) {
	query := `SELECT ` + refundBatchItemSelectColumns + `
		FROM refund_batch_items
		WHERE batch_id = $1
		ORDER BY sequence_no ASC, id ASC`
	rows, err := client.QueryContext(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]domain.RefundBatchItem, 0)
	for rows.Next() {
		var item domain.RefundBatchItem
		var refundRecordID sql.NullInt64
		var processedAt sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.BatchID,
			&item.SequenceNo,
			&item.SourceType,
			&item.SourceID,
			&item.UserID,
			&item.UserEmail,
			&item.UserUsername,
			&item.Reference,
			&item.Description,
			&item.RefundAmount,
			&item.PaidAmount,
			&item.BonusAmount,
			&item.SubscriptionDays,
			&item.Status,
			&item.ErrorCode,
			&item.ErrorMessage,
			&refundRecordID,
			&processedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if refundRecordID.Valid {
			value := refundRecordID.Int64
			item.RefundRecordID = &value
		}
		if processedAt.Valid {
			value := processedAt.Time.UTC()
			item.ProcessedAt = &value
		}
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
