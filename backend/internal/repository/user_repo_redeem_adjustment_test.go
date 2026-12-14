package repository

import (
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestApplyRedeemAdjustment(t *testing.T) {
	db := walletTestDB(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := newUserRepositoryWithSQL(client, db)
	ctx := t.Context()
	_, err := db.Exec(`INSERT INTO users(id,email,password_hash,balance,bonus_balance,concurrency)
		VALUES (42,'redeem@example.test','',10,3,2),(43,'debt@example.test','',-5,0,1)`)
	require.NoError(t, err)
	require.NoError(t, repo.ApplyRedeemBalanceAdjustment(ctx, 42, -7))
	require.NoError(t, repo.ApplyRedeemConcurrencyAdjustment(ctx, 42, -7))
	user, err := repo.GetByID(ctx, 42)
	require.NoError(t, err)
	require.Equal(t, 3.0, user.PaidBalance)
	require.Zero(t, user.BonusBalance)
	require.Zero(t, user.Concurrency)
	require.NoError(t, repo.ApplyRedeemBalanceAdjustment(ctx, 42, -7))
	require.NoError(t, repo.ApplyRedeemBalanceAdjustment(ctx, 43, -1))
	require.ErrorIs(t, repo.ApplyRedeemBalanceAdjustment(ctx, 404, -1), service.ErrUserNotFound)
	for id, expected := range map[int64]float64{42: 0, 43: -5} {
		user, err := repo.GetByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, expected, user.Balance)
	}
}
