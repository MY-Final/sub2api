package repository

import (
	"errors"
	"sync"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCheckinPostgres(t *testing.T) {
	db := walletTestDB(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := newUserRepositoryWithSQL(client, db)
	settings := NewSettingRepository(client)
	users := service.NewUserService(repo, settings, nil, nil)
	ctx := t.Context()
	_, err := db.Exec(`INSERT INTO users(id,email,password_hash,balance,bonus_balance,total_recharged,total_paid_recharged)
		VALUES (11,'daily@example.test','',8,2,10,6), (12,'history@example.test','',0,0,0,0),
		(13,'overflow@example.test','',999999999999.99999999,0,0,0)`)
	require.NoError(t, err)
	status, err := users.GetCheckinStatus(ctx, 11, "")
	require.NoError(t, err)
	require.False(t, status.Enabled)
	_, err = users.Checkin(ctx, 11, nil)
	require.ErrorIs(t, err, service.ErrCheckinDisabled)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingKeyCheckinEnabled: "true", service.SettingKeyCheckinTurnstileEnabled: "false",
		service.SettingKeyCheckinMinAmount: "0.01234567", service.SettingKeyCheckinMaxAmount: "0.01234567",
	}))
	_, err = users.GetCheckinStatus(ctx, 11, "2026-13")
	require.Error(t, err)
	_, err = users.Checkin(ctx, 13, nil)
	require.Error(t, err)
	var entries int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM daily_checkins WHERE user_id=13`).Scan(&entries))
	require.Zero(t, entries)

	const attempts = 12
	results := make(chan error, attempts)
	var workers sync.WaitGroup
	for range attempts {
		workers.Go(func() {
			_, checkinErr := users.Checkin(ctx, 11, nil)
			results <- checkinErr
		})
	}
	workers.Wait()
	close(results)
	var successes int
	for result := range results {
		if errors.Is(result, service.ErrAlreadyCheckedIn) {
			continue
		}
		require.NoError(t, result)
		successes++
	}
	require.Equal(t, 1, successes)
	status, err = users.GetCheckinStatus(ctx, 11, "")
	require.NoError(t, err)
	require.True(t, status.Stats.CheckedInToday)
	require.Equal(t, 1, status.Stats.CurrentStreak)
	require.Equal(t, 0.01234567, status.Stats.TotalAmount)
	user, err := repo.GetByID(ctx, 11)
	require.NoError(t, err)
	require.Equal(t, 8.01234567, user.Balance)
	require.Equal(t, 2.01234567, user.BonusBalance)
	require.Equal(t, 6.0, user.PaidBalance)
	require.Equal(t, 6.0, user.TotalPaidRecharged)
	require.Equal(t, 10.0, user.TotalRecharged)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM wallet_ledger WHERE user_id=11 AND operation='checkin'
		AND reference=$1 AND bonus_delta=0.01234567 AND paid_delta=0`, status.Stats.Today).Scan(&entries))
	require.Equal(t, 1, entries)

	for _, date := range []string{"2024-02-26", "2024-02-28", "2024-02-29", "2024-03-01"} {
		require.NoError(t, repo.RecordCheckin(ctx, 12, service.CheckinRecord{Date: date, Amount: 0.01}))
	}
	for today, streak := range map[string]int{"2024-03-01": 3, "2024-03-02": 3, "2024-03-03": 0} {
		history, err := repo.CheckinStats(ctx, 12, today, "2024-02-01")
		require.NoError(t, err)
		require.Equal(t, streak, history.CurrentStreak)
		require.Equal(t, today == "2024-03-01", history.CheckedInToday)
		require.Equal(t, 3, history.CheckinCount)
		require.Equal(t, 4, history.TotalCheckins)
		require.Equal(t, 0.04, history.TotalAmount)
		require.Equal(t, "2024-02-29", history.Records[0].Date)
	}
}
