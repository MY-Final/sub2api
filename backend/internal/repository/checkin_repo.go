package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.CheckinRepository = (*userRepository)(nil)

func (r *userRepository) RecordCheckin(ctx context.Context, userID int64, record service.CheckinRecord) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	txCtx := dbent.NewTxContext(ctx, tx)
	var operation, reference string
	err = scanSingleRow(txCtx, tx.Client(), `INSERT INTO daily_checkins (user_id, checkin_date, amount)
		VALUES ($1, $2, $3) ON CONFLICT (user_id, checkin_date) DO NOTHING
		RETURNING set_config('wallet.operation','checkin',true),
			set_config('wallet.reference', to_char(checkin_date,'YYYY-MM-DD'),true)`,
		[]any{userID, record.Date, record.Amount}, &operation, &reference)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrAlreadyCheckedIn
	}
	if err != nil {
		return err
	}
	if err := r.creditWallet(txCtx, userID, record.Amount, record.Amount, false); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *userRepository) CheckinStats(ctx context.Context, userID int64, today, monthStart string) (*service.CheckinStats, error) {
	const query = `WITH history AS (
		SELECT checkin_date, amount, MAX(checkin_date) OVER () AS latest,
			ROW_NUMBER() OVER (ORDER BY checkin_date DESC)::int AS position
		FROM daily_checkins WHERE user_id = $1 AND checkin_date <= $2::date
	)
	SELECT COUNT(*), COALESCE(SUM(amount),0), COALESCE(MAX(checkin_date) = $2::date, false),
		COUNT(*) FILTER (WHERE latest >= $2::date - 1 AND latest - checkin_date = position - 1),
		COALESCE(json_agg(json_build_object('checkin_date',checkin_date,'amount',amount) ORDER BY checkin_date DESC)
			FILTER (WHERE checkin_date >= $3::date AND checkin_date < $3::date + INTERVAL '1 month'), '[]')
	FROM history`
	stats := &service.CheckinStats{Today: today}
	var records []byte
	err := scanSingleRow(ctx, r.client, query, []any{userID, today, monthStart}, &stats.TotalCheckins, &stats.TotalAmount,
		&stats.CheckedInToday, &stats.CurrentStreak, &records)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(records, &stats.Records); err != nil {
		return nil, err
	}
	stats.CheckinCount = len(stats.Records)
	return stats, nil
}
