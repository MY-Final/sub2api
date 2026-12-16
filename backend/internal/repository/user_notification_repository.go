package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type DailyUsageRepository struct {
	db *sql.DB
}

func NewDailyUsageRepository(db *sql.DB) *DailyUsageRepository {
	return &DailyUsageRepository{db: db}
}

func (r *DailyUsageRepository) requireDB() error {
	if r == nil || r.db == nil {
		return errors.New("database is not configured")
	}
	return nil
}

func (r *DailyUsageRepository) GetPreference(ctx context.Context, userID int64) (*service.UserNotificationPreferences, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	preference := &service.UserNotificationPreferences{UserID: userID, UsageReportEnabled: true, EmailReminderPolicy: service.EmailReminderPolicyNormal}
	var updatedAt time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT usage_report_disabled, email_reminder_policy, email_reminder_until, updated_at
		FROM user_notification_preferences
		WHERE user_id = $1`, userID).
		Scan(&preference.UsageReportDisabled, &preference.EmailReminderPolicy, &preference.EmailReminderUntil, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return preference, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load user notification preference: %w", err)
	}
	preference.UsageReportEnabled = !preference.UsageReportDisabled
	preference.UpdatedAt = updatedAt
	return preference, nil
}

func (r *DailyUsageRepository) LoadPreferences(ctx context.Context, userIDs []int64) (map[int64]*service.UserNotificationPreferences, error) {
	result := make(map[int64]*service.UserNotificationPreferences, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, usage_report_disabled, email_reminder_policy, email_reminder_until, updated_at
		FROM user_notification_preferences
		WHERE user_id = ANY($1::bigint[])`, pq.Array(userIDs))
	if err != nil {
		return nil, fmt.Errorf("load user notification preferences: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		preference := &service.UserNotificationPreferences{}
		if err := rows.Scan(
			&preference.UserID,
			&preference.UsageReportDisabled,
			&preference.EmailReminderPolicy,
			&preference.EmailReminderUntil,
			&preference.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user notification preference: %w", err)
		}
		preference.UsageReportEnabled = !preference.UsageReportDisabled
		result[preference.UserID] = preference
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user notification preferences: %w", err)
	}
	return result, nil
}

func (r *DailyUsageRepository) SetUsageReportDisabled(ctx context.Context, userID int64, disabled bool, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin notification preference transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_notification_preferences
			(user_id, usage_report_disabled, email_reminder_policy, email_reminder_until, updated_at)
		VALUES ($1, $2, 'normal', 0, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET usage_report_disabled = EXCLUDED.usage_report_disabled,
			updated_at = EXCLUDED.updated_at`,
		userID, disabled, now); err != nil {
		return fmt.Errorf("save usage report preference: %w", err)
	}
	if disabled {
		if _, err := tx.ExecContext(ctx, `
			UPDATE daily_usage_reports
			SET status = 'cancelled', next_attempt_at = NULL, updated_at = $2
			WHERE user_id = $1 AND status IN ('pending', 'retry')`,
			userID, now); err != nil {
			return fmt.Errorf("cancel unsent daily usage reports: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit notification preference transaction: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) ApplyEmailReminderAction(ctx context.Context, userID int64, policy string, until int64, now time.Time) error {
	if err := r.requireDB(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_notification_preferences
			(user_id, usage_report_disabled, email_reminder_policy, email_reminder_until, updated_at)
		VALUES ($1, FALSE, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
		SET email_reminder_policy = EXCLUDED.email_reminder_policy,
			email_reminder_until = EXCLUDED.email_reminder_until,
			updated_at = EXCLUDED.updated_at`,
		userID, policy, until, now)
	if err != nil {
		return fmt.Errorf("save email reminder preference: %w", err)
	}
	return nil
}

func (r *DailyUsageRepository) GetUserContact(ctx context.Context, userID int64) (*service.DailyUsageUserContact, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	contact := &service.DailyUsageUserContact{UserID: userID}
	var rawEmails string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(username, ''), email, status, COALESCE(balance_notify_extra_emails, '[]')
		FROM users
		WHERE id = $1 AND deleted_at IS NULL`, userID).
		Scan(&contact.UserID, &contact.Username, &contact.Email, &contact.Status, &rawEmails)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load daily usage user contact: %w", err)
	}
	contact.ExtraEmails = service.ParseNotifyEmails(rawEmails)
	return contact, nil
}

func (r *DailyUsageRepository) LoadUserContacts(ctx context.Context, userIDs []int64) (map[int64]service.DailyUsageUserContact, error) {
	result := make(map[int64]service.DailyUsageUserContact, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, COALESCE(username, ''), email, status, COALESCE(balance_notify_extra_emails, '[]')
		FROM users
		WHERE id = ANY($1::bigint[]) AND deleted_at IS NULL`, pq.Array(userIDs))
	if err != nil {
		return nil, fmt.Errorf("load daily usage user contacts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var contact service.DailyUsageUserContact
		var rawEmails string
		if err := rows.Scan(&contact.UserID, &contact.Username, &contact.Email, &contact.Status, &rawEmails); err != nil {
			return nil, fmt.Errorf("scan daily usage user contact: %w", err)
		}
		contact.ExtraEmails = service.ParseNotifyEmails(rawEmails)
		result[contact.UserID] = contact
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily usage user contacts: %w", err)
	}
	return result, nil
}
