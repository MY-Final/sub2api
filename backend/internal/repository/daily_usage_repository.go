package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *DailyUsageRepository) AggregateUsageByUserAndGroup(ctx context.Context, start, end time.Time, userID *int64) ([]service.DailyUsageAggregateRow, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	query := `
		SELECT ul.user_id,
		       ul.group_id,
		       COALESCE(g.name, '') AS group_name,
		       COUNT(*)::bigint AS request_count,
		       COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.billing_type = 0), 0)::double precision AS wallet_cost,
		       COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.billing_type = 1), 0)::double precision AS subscription_usage,
		       COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.billing_type IN (0, 1)), 0)::double precision AS total_cost,
		       COALESCE(SUM(
		           ul.input_tokens::bigint + ul.output_tokens::bigint +
		           ul.cache_creation_tokens::bigint + ul.cache_read_tokens::bigint
		       ), 0)::bigint AS total_tokens
		FROM usage_logs ul
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE ul.created_at >= $1 AND ul.created_at < $2`
	args := []any{start, end}
	if userID != nil {
		query += ` AND ul.user_id = $3`
		args = append(args, *userID)
	}
	query += `
		GROUP BY ul.user_id, ul.group_id, g.name
		ORDER BY ul.user_id ASC, total_cost DESC, total_tokens DESC, group_name ASC`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("aggregate daily usage: %w", err)
	}
	defer func() { _ = rows.Close() }()
	items := make([]service.DailyUsageAggregateRow, 0)
	for rows.Next() {
		var item service.DailyUsageAggregateRow
		var groupID sql.NullInt64
		if err := rows.Scan(
			&item.UserID,
			&groupID,
			&item.GroupName,
			&item.RequestCount,
			&item.WalletCost,
			&item.SubscriptionUsage,
			&item.TotalCost,
			&item.TotalTokens,
		); err != nil {
			return nil, fmt.Errorf("scan daily usage aggregate: %w", err)
		}
		if groupID.Valid {
			value := groupID.Int64
			item.GroupID = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily usage aggregates: %w", err)
	}
	return items, nil
}

func (r *DailyUsageRepository) ClaimReportRun(ctx context.Context, date string, owner string, now, leaseUntil time.Time) (bool, error) {
	if err := r.requireDB(); err != nil {
		return false, err
	}
	var claimedDate string
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO daily_usage_report_runs
			(report_date, status, attempts, lease_owner, lease_expires_at, started_at, finished_at, last_error, updated_at)
		VALUES ($1::date, 'running', 1, $2, $3, $4, NULL, '', $4)
		ON CONFLICT (report_date) DO UPDATE
		SET status = 'running',
			attempts = daily_usage_report_runs.attempts + 1,
			lease_owner = EXCLUDED.lease_owner,
			lease_expires_at = EXCLUDED.lease_expires_at,
			started_at = EXCLUDED.started_at,
			finished_at = NULL,
			last_error = '',
			updated_at = EXCLUDED.updated_at
		WHERE daily_usage_report_runs.status <> 'finished'
		  AND (
		      daily_usage_report_runs.status = 'failed'
		      OR daily_usage_report_runs.lease_expires_at <= $4
		  )
		RETURNING to_char(report_date, 'YYYY-MM-DD')`,
		date, owner, leaseUntil, now).Scan(&claimedDate)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim daily usage report run: %w", err)
	}
	return claimedDate != "", nil
}

func (r *DailyUsageRepository) FinalizeReportRun(ctx context.Context, date string, failed bool, lastError string, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	status := service.DailyUsageRunStatusFinished
	if failed {
		status = service.DailyUsageRunStatusFailed
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_report_runs
		SET status = $2, finished_at = $3, last_error = $4, updated_at = $3
		WHERE report_date = $1::date`,
		date, status, now, lastError)
	if err != nil {
		return fmt.Errorf("finalize daily usage report run: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) ReportRunNeedsRecovery(ctx context.Context, date string, now time.Time) (bool, error) {
	if err := r.requireDB(); err != nil {
		return false, err
	}
	var needs bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM daily_usage_report_runs
			WHERE report_date = $1::date
			  AND (
			      status = 'failed'
			      OR (status = 'running' AND lease_expires_at <= $2)
			  )
		)`, date, now).Scan(&needs)
	if err != nil {
		return false, fmt.Errorf("check daily usage report run recovery: %w", err)
	}
	return needs, nil
}

func (r *DailyUsageRepository) SaveDailyUsageReport(ctx context.Context, report *service.DailyUsageReport, recipients []string) (bool, error) {
	if err := r.requireDB(); err != nil {
		return false, err
	}
	groupsJSON, err := json.Marshal(report.Groups)
	if err != nil {
		return false, fmt.Errorf("encode daily usage group breakdown: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin daily usage snapshot transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var reportID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO daily_usage_reports (
			user_id, report_date, window_start, window_end, request_count,
			wallet_cost, subscription_usage, total_cost, total_tokens, group_breakdown,
			stats_version, status, attempts, next_attempt_at, last_error, generated_at, created_at, updated_at
		) VALUES (
			$1, $2::date, $3, $4, $5,
			$6, $7, $8, $9, $10::jsonb,
			$11, $12, 0, $13, $14, $15, $15, $15
		)
		ON CONFLICT (user_id, report_date) DO NOTHING
		RETURNING id`,
		report.UserID, report.ReportDate, report.WindowStart, report.WindowEnd, report.RequestCount,
		report.WalletCost, report.SubscriptionUsage, report.TotalCost, report.TotalTokens, string(groupsJSON),
		report.StatsVersion, report.Status, report.NextAttemptAt, report.LastError, report.GeneratedAt,
	).Scan(&reportID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("insert daily usage report: %w", err)
	}
	report.ID = reportID
	for _, email := range recipients {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO daily_usage_report_recipients (report_id, email, status, attempts, last_error, updated_at)
			VALUES ($1, $2, 'pending', 0, '', $3)
			ON CONFLICT (report_id, email) DO NOTHING`,
			reportID, email, report.GeneratedAt); err != nil {
			return false, fmt.Errorf("insert daily usage report recipient: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit daily usage snapshot transaction: %w", err)
	}
	return true, nil
}

const dailyUsageReportColumns = `
	id, user_id, to_char(report_date, 'YYYY-MM-DD'), window_start, window_end,
	request_count, wallet_cost::double precision, subscription_usage::double precision,
	total_cost::double precision, total_tokens, group_breakdown, stats_version,
	status, attempts, next_attempt_at, last_error, generated_at, sent_at`

func scanDailyUsageReport(scanner interface{ Scan(dest ...any) error }) (*service.DailyUsageReport, error) {
	report := &service.DailyUsageReport{}
	var rawGroups []byte
	var nextAttemptAt sql.NullTime
	var sentAt sql.NullTime
	if err := scanner.Scan(
		&report.ID, &report.UserID, &report.ReportDate, &report.WindowStart, &report.WindowEnd,
		&report.RequestCount, &report.WalletCost, &report.SubscriptionUsage,
		&report.TotalCost, &report.TotalTokens, &rawGroups, &report.StatsVersion,
		&report.Status, &report.Attempts, &nextAttemptAt, &report.LastError, &report.GeneratedAt, &sentAt,
	); err != nil {
		return nil, err
	}
	if len(rawGroups) > 0 {
		if err := json.Unmarshal(rawGroups, &report.Groups); err != nil {
			return nil, fmt.Errorf("decode daily usage group breakdown: %w", err)
		}
	}
	if nextAttemptAt.Valid {
		value := nextAttemptAt.Time
		report.NextAttemptAt = &value
	}
	if sentAt.Valid {
		value := sentAt.Time
		report.SentAt = &value
	}
	return report, nil
}

func (r *DailyUsageRepository) GetDailyUsageReport(ctx context.Context, id int64) (*service.DailyUsageReport, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	report, err := scanDailyUsageReport(r.db.QueryRowContext(ctx, `
		SELECT `+dailyUsageReportColumns+`
		FROM daily_usage_reports
		WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load daily usage report: %w", err)
	}
	return report, nil
}

func (r *DailyUsageRepository) ListDueDailyUsageReports(ctx context.Context, now time.Time, limit int) ([]*service.DailyUsageReport, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 200
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+dailyUsageReportColumns+`
		FROM daily_usage_reports
		WHERE status IN ('pending', 'retry')
		  AND (next_attempt_at IS NULL OR next_attempt_at <= $1)
		ORDER BY id ASC
		LIMIT $2`, now, limit)
	if err != nil {
		return nil, fmt.Errorf("list due daily usage reports: %w", err)
	}
	defer func() { _ = rows.Close() }()
	reports := make([]*service.DailyUsageReport, 0)
	for rows.Next() {
		report, err := scanDailyUsageReport(rows)
		if err != nil {
			return nil, fmt.Errorf("scan due daily usage report: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due daily usage reports: %w", err)
	}
	return reports, nil
}

func (r *DailyUsageRepository) RecoverStaleDailyUsageReports(ctx context.Context, staleBefore, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_reports
		SET status = 'retry', next_attempt_at = $2, updated_at = $2
		WHERE status = 'sending' AND updated_at < $1`, staleBefore, now)
	if err != nil {
		return fmt.Errorf("recover stale daily usage reports: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) ClaimDailyUsageReport(ctx context.Context, id int64, now time.Time) (bool, error) {
	if err := r.requireDB(); err != nil {
		return false, err
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_reports
		SET status = 'sending', attempts = attempts + 1, updated_at = $2
		WHERE id = $1
		  AND status IN ('pending', 'retry')
		  AND (next_attempt_at IS NULL OR next_attempt_at <= $2)`, id, now)
	if err != nil {
		return false, fmt.Errorf("claim daily usage report: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read claimed daily usage report rows: %w", err)
	}
	return affected == 1, nil
}

func (r *DailyUsageRepository) ListDailyUsageReportRecipients(ctx context.Context, reportID int64) ([]service.DailyUsageReportRecipient, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, report_id, email, status, attempts, last_error, sent_at, updated_at
		FROM daily_usage_report_recipients
		WHERE report_id = $1
		ORDER BY id ASC`, reportID)
	if err != nil {
		return nil, fmt.Errorf("list daily usage report recipients: %w", err)
	}
	defer func() { _ = rows.Close() }()
	recipients := make([]service.DailyUsageReportRecipient, 0)
	for rows.Next() {
		var recipient service.DailyUsageReportRecipient
		var sentAt sql.NullTime
		if err := rows.Scan(
			&recipient.ID,
			&recipient.ReportID,
			&recipient.Email,
			&recipient.Status,
			&recipient.Attempts,
			&recipient.LastError,
			&sentAt,
			&recipient.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan daily usage report recipient: %w", err)
		}
		if sentAt.Valid {
			value := sentAt.Time
			recipient.SentAt = &value
		}
		recipients = append(recipients, recipient)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily usage report recipients: %w", err)
	}
	return recipients, nil
}

func (r *DailyUsageRepository) MarkDailyUsageRecipientSent(ctx context.Context, recipientID int64, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_report_recipients
		SET status = 'sent', attempts = attempts + 1, last_error = '', sent_at = $2, updated_at = $2
		WHERE id = $1 AND status = 'pending'`, recipientID, now)
	if err != nil {
		return fmt.Errorf("mark daily usage recipient sent: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) MarkDailyUsageRecipientFailure(ctx context.Context, recipientID int64, final bool, lastError string, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	status := service.DailyUsageRecipientStatusPending
	if final {
		status = service.DailyUsageRecipientStatusFailed
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_report_recipients
		SET status = $2, attempts = attempts + 1, last_error = $3, updated_at = $4
		WHERE id = $1 AND status = 'pending'`, recipientID, status, lastError, now)
	if err != nil {
		return fmt.Errorf("mark daily usage recipient failure: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) FinishDailyUsageReport(ctx context.Context, id int64, status string, nextAttemptAt *time.Time, lastError string, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_reports
		SET status = $2,
			next_attempt_at = $3,
			last_error = $4,
			sent_at = CASE WHEN $2 = 'sent' THEN $5 ELSE sent_at END,
			updated_at = $5
		WHERE id = $1 AND status = 'sending'`, id, status, nextAttemptAt, lastError, now)
	if err != nil {
		return fmt.Errorf("finish daily usage report delivery: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) CancelDailyUsageReport(ctx context.Context, id int64, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE daily_usage_reports
		SET status = 'cancelled', next_attempt_at = NULL, updated_at = $2
		WHERE id = $1 AND status IN ('pending', 'retry', 'sending')`, id, now)
	if err != nil {
		return fmt.Errorf("cancel daily usage report: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) CleanupDailyUsageReports(ctx context.Context, beforeDate string, limit int) (int64, error) {
	if err := r.requireDB(); err != nil {
		return 0, err
	}
	if limit <= 0 {
		limit = 500
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin daily usage cleanup transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `
		DELETE FROM daily_usage_reports
		WHERE id IN (
			SELECT id FROM daily_usage_reports
			WHERE report_date < $1::date
			ORDER BY id ASC
			LIMIT $2
		)`, beforeDate, limit)
	if err != nil {
		return 0, fmt.Errorf("cleanup daily usage reports: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("read daily usage cleanup rows: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM daily_usage_report_runs WHERE report_date < $1::date`, beforeDate); err != nil {
		return 0, fmt.Errorf("cleanup daily usage report runs: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit daily usage cleanup transaction: %w", err)
	}
	return removed, nil
}
