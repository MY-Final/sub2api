package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type emailSendStatisticsRepository struct {
	db *sql.DB
}

func NewEmailSendStatisticsRepository(db *sql.DB) service.EmailSendStatisticsRepository {
	return &emailSendStatisticsRepository{db: db}
}

func (r *emailSendStatisticsRepository) Record(ctx context.Context, stat service.EmailSendStat) error {
	if r == nil || r.db == nil {
		return errors.New("database is not configured")
	}
	date, err := normalizeStatDate(stat.Date)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO email_send_stats (stat_date, purpose, provider, delivered, failed)
		VALUES ($1::date, $2, $3, $4, $5)
		ON CONFLICT (stat_date, purpose, provider) DO UPDATE
		SET delivered = email_send_stats.delivered + EXCLUDED.delivered,
			failed = email_send_stats.failed + EXCLUDED.failed,
			updated_at = NOW()`,
		date,
		stat.Purpose,
		stat.Provider,
		stat.Delivered,
		stat.Failed,
	)
	if err != nil {
		return fmt.Errorf("record email send statistics: %w", err)
	}
	return nil
}

func (r *emailSendStatisticsRepository) ListRange(ctx context.Context, startDate, endDate string) ([]service.EmailSendStat, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("database is not configured")
	}
	start, err := normalizeStatDate(startDate)
	if err != nil {
		return nil, err
	}
	end, err := normalizeStatDate(endDate)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT TO_CHAR(stat_date, 'YYYY-MM-DD'), purpose, provider, delivered, failed
		FROM email_send_stats
		WHERE stat_date >= $1::date AND stat_date <= $2::date
		ORDER BY stat_date ASC, purpose ASC, provider ASC`,
		start,
		end,
	)
	if err != nil {
		return nil, fmt.Errorf("query email send statistics: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.EmailSendStat, 0)
	for rows.Next() {
		var item service.EmailSendStat
		if err := rows.Scan(&item.Date, &item.Purpose, &item.Provider, &item.Delivered, &item.Failed); err != nil {
			return nil, fmt.Errorf("scan email send statistics: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate email send statistics: %w", err)
	}
	return items, nil
}

func normalizeStatDate(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid email send statistic date %q: %w", value, err)
	}
	return parsed.Format("2006-01-02"), nil
}
