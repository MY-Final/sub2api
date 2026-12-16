//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

var inviteCodeIntegrationSeq atomic.Int64

type inviteCodeIntegrationCleanup struct {
	mu      sync.Mutex
	userIDs []int64
	codeIDs []int64
}

func (c *inviteCodeIntegrationCleanup) addUser(ids ...int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range ids {
		if id > 0 {
			c.userIDs = append(c.userIDs, id)
		}
	}
}

func (c *inviteCodeIntegrationCleanup) addCode(ids ...int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range ids {
		if id > 0 {
			c.codeIDs = append(c.codeIDs, id)
		}
	}
}

func (c *inviteCodeIntegrationCleanup) run(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c.mu.Lock()
	userIDs := append([]int64(nil), c.userIDs...)
	codeIDs := append([]int64(nil), c.codeIDs...)
	c.mu.Unlock()

	if len(userIDs) > 0 {
		_, err := integrationDB.ExecContext(
			ctx,
			`DELETE FROM wallet_ledger WHERE user_id = ANY($1)`,
			pq.Array(userIDs),
		)
		require.NoError(t, err)
	}
	if len(codeIDs) > 0 {
		_, err := integrationDB.ExecContext(
			ctx,
			`DELETE FROM invite_code_claims WHERE invite_code_id = ANY($1)`,
			pq.Array(codeIDs),
		)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(
			ctx,
			`DELETE FROM invite_codes WHERE id = ANY($1)`,
			pq.Array(codeIDs),
		)
		require.NoError(t, err)
	}
	if len(userIDs) > 0 {
		_, err := integrationDB.ExecContext(
			ctx,
			`DELETE FROM auth_identities WHERE user_id = ANY($1)`,
			pq.Array(userIDs),
		)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(
			ctx,
			`DELETE FROM users WHERE id = ANY($1)`,
			pq.Array(userIDs),
		)
		require.NoError(t, err)
	}
}

func inviteCodeIntegrationSuffix(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), inviteCodeIntegrationSeq.Add(1))
}

func inviteCodeIntegrationUser(
	t *testing.T,
	cleanup *inviteCodeIntegrationCleanup,
	client *dbent.Client,
	username string,
	balance float64,
) *service.User {
	t.Helper()
	user := mustCreateUser(t, client, &service.User{
		Email:    inviteCodeIntegrationSuffix("invite-user") + "@example.com",
		Username: username,
		Balance:  balance,
	})
	cleanup.addUser(user.ID)
	return user
}

func TestInviteCodeRepository_CRUDClaimsAndDeleteProtection(t *testing.T) {
	ctx := context.Background()
	cleanup := &inviteCodeIntegrationCleanup{}
	t.Cleanup(func() { cleanup.run(t) })

	admin := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "invite-admin", 0)
	inviter := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "invite-helper", 0)
	claimant := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "invite-claimant", 0)
	repo := NewInviteCodeRepository(integrationEntClient, integrationDB)

	tag := inviteCodeIntegrationSuffix("tag")
	code1 := inviteCodeIntegrationSuffix("winter")
	startsAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	endsAt := startsAt.Add(48 * time.Hour)
	created, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:               code1,
		Name:               "冬季活动",
		CampaignTag:        tag,
		Remark:             "首轮",
		Enabled:            true,
		MaxClaims:          2,
		StartsAt:           &startsAt,
		EndsAt:             &endsAt,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2"),
		InviterUserID:      &inviter.ID,
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(created.ID)
	require.Equal(t, code1, created.Code)
	require.Equal(t, "冬季活动", created.Name)
	require.Equal(t, tag, created.CampaignTag)
	require.True(t, created.Enabled)
	require.Equal(t, int64(2), created.MaxClaims)
	require.Zero(t, created.ClaimedCount)
	require.Equal(t, admin.ID, created.CreatedBy)
	require.Equal(t, "invite-admin", created.CreatedByUsername)
	require.Equal(t, "invite-helper", created.InviterUsername)
	require.NotNil(t, created.RemainingClaims())
	require.Equal(t, int64(2), *created.RemainingClaims())
	require.False(t, created.IsUnlimited())
	require.True(t, created.InviteeBonusReward.Equal(decimal.RequireFromString("5")))
	require.True(t, created.InviterBonusReward.Equal(decimal.RequireFromString("2")))
	require.NotNil(t, created.StartsAt)
	require.True(t, created.StartsAt.Equal(startsAt))
	require.NotNil(t, created.EndsAt)
	require.True(t, created.EndsAt.Equal(endsAt))

	_, err = repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:    code1,
		Name:    "重复活动",
		Enabled: true,
	}, admin.ID)
	require.ErrorIs(t, err, domain.ErrInviteCodeExists)

	code2 := inviteCodeIntegrationSuffix("spring")
	created2, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:        code2,
		Name:        "春季不限量",
		CampaignTag: tag,
		Enabled:     false,
		MaxClaims:   0,
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(created2.ID)
	require.True(t, created2.IsUnlimited())
	require.Nil(t, created2.RemainingClaims())
	require.False(t, created2.Enabled)

	items, page, summary, err := repo.List(
		ctx,
		domain.InviteCodeListFilter{CampaignTag: tag},
		pagination.PaginationParams{Page: 1, PageSize: 1},
	)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, created2.ID, items[0].ID)
	require.Equal(t, int64(2), page.Total)
	require.Equal(t, 1, page.Page)
	require.Equal(t, 1, page.PageSize)
	require.Equal(t, 2, page.Pages)
	require.Equal(t, domain.InviteCodeSummary{
		TotalCodes:     2,
		EnabledCount:   1,
		TotalClaimed:   0,
		UnlimitedCount: 1,
	}, summary)

	items, page, summary, err = repo.List(
		ctx,
		domain.InviteCodeListFilter{CampaignTag: tag},
		pagination.PaginationParams{Page: 2, PageSize: 1},
	)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, created.ID, items[0].ID)
	require.Equal(t, 2, page.Pages)
	require.Equal(t, int64(2), summary.TotalCodes)

	enabled := true
	items, page, summary, err = repo.List(
		ctx,
		domain.InviteCodeListFilter{Enabled: &enabled, CampaignTag: tag},
		pagination.PaginationParams{Page: 1, PageSize: 20},
	)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, created.ID, items[0].ID)
	require.Equal(t, int64(1), page.Total)
	require.Equal(t, int64(1), summary.EnabledCount)

	items, page, _, err = repo.List(
		ctx,
		domain.InviteCodeListFilter{Keyword: "冬季", CampaignTag: tag},
		pagination.PaginationParams{Page: 1, PageSize: 20},
	)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, created.ID, items[0].ID)
	require.Equal(t, int64(1), page.Total)

	future := time.Now().UTC().Add(time.Hour)
	items, page, _, err = repo.List(
		ctx,
		domain.InviteCodeListFilter{CampaignTag: tag, CreatedFrom: &future},
		pagination.PaginationParams{Page: 1, PageSize: 20},
	)
	require.NoError(t, err)
	require.Empty(t, items)
	require.Zero(t, page.Total)

	updated, err := repo.Update(ctx, created.ID, domain.UpdateInviteCodeInput{
		Code:               code1,
		CodeProvided:       true,
		Name:               "冬季活动更新",
		CampaignTag:        tag,
		Remark:             "已更新",
		Enabled:            true,
		MaxClaims:          3,
		StartsAt:           &startsAt,
		EndsAt:             &endsAt,
		InviteeBonusReward: decimal.RequireFromString("6.5"),
		InviterBonusReward: decimal.RequireFromString("3.25"),
		InviterUserID:      &inviter.ID,
	})
	require.NoError(t, err)
	require.Equal(t, code1, updated.Code)
	require.Equal(t, "冬季活动更新", updated.Name)
	require.Equal(t, int64(3), updated.MaxClaims)
	require.Equal(t, int64(0), updated.ClaimedCount)
	require.True(t, updated.InviteeBonusReward.Equal(decimal.RequireFromString("6.5")))
	require.True(t, updated.InviterBonusReward.Equal(decimal.RequireFromString("3.25")))

	_, err = repo.Update(ctx, created.ID, domain.UpdateInviteCodeInput{
		Code:         inviteCodeIntegrationSuffix("other"),
		CodeProvided: true,
		Name:         "不可变",
		Enabled:      true,
	})
	require.ErrorIs(t, err, domain.ErrInviteCodeImmutable)

	_, err = repo.Update(ctx, created.ID, domain.UpdateInviteCodeInput{
		Name:                 "只读计数",
		Enabled:              true,
		ClaimedCountProvided: true,
	})
	require.ErrorIs(t, err, domain.ErrInviteCodeClaimedCountReadOnly)

	now := time.Now().UTC().Truncate(time.Microsecond)
	reserved, err := repo.ReserveForRegistration(ctx, code1, now)
	require.NoError(t, err)
	require.Equal(t, int64(1), reserved.ClaimedCount)
	require.NotNil(t, reserved.RemainingClaims())
	require.Equal(t, int64(2), *reserved.RemainingClaims())

	outcome, err := repo.ApplyRegistrationClaim(
		ctx,
		reserved,
		claimant.ID,
		"203.0.113.10",
		now,
	)
	require.NoError(t, err)
	require.Equal(t, domain.InviteCodeRewardStatusCredited, outcome.RewardStatus)
	require.NotNil(t, outcome.InviterUserID)
	require.Equal(t, inviter.ID, *outcome.InviterUserID)
	require.True(t, outcome.InviteeRewardAmount.Equal(decimal.RequireFromString("6.5")))
	require.True(t, outcome.InviterRewardAmount.Equal(decimal.RequireFromString("3.25")))

	loaded, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, int64(1), loaded.ClaimedCount)
	require.NotNil(t, loaded.RemainingClaims())
	require.Equal(t, int64(2), *loaded.RemainingClaims())

	claims, claimsPage, err := repo.ListClaims(
		ctx,
		created.ID,
		pagination.PaginationParams{Page: 1, PageSize: 20},
	)
	require.NoError(t, err)
	require.Equal(t, int64(1), claimsPage.Total)
	require.Len(t, claims, 1)
	require.Equal(t, claimant.ID, claims[0].UserID)
	require.Equal(t, "invite-claimant", claims[0].Username)
	require.Equal(t, claimant.Email, claims[0].Email)
	require.NotNil(t, claims[0].InviterUserID)
	require.Equal(t, inviter.ID, *claims[0].InviterUserID)
	require.Equal(t, "invite-helper", claims[0].InviterUsername)
	require.Equal(t, domain.InviteCodeRewardStatusCredited, claims[0].RewardStatus)
	require.True(t, claims[0].InviteeRewardAmount.Equal(decimal.RequireFromString("6.5")))
	require.True(t, claims[0].InviterRewardAmount.Equal(decimal.RequireFromString("3.25")))

	code3 := inviteCodeIntegrationSuffix("duplicate-user")
	created3, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:               code3,
		Name:               "重复领取约束",
		CampaignTag:        tag,
		Enabled:            true,
		MaxClaims:          1,
		InviteeBonusReward: decimal.RequireFromString("1"),
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(created3.ID)
	_, err = repo.ApplyRegistrationClaim(ctx, created3, claimant.ID, "203.0.113.11", now)
	require.ErrorIs(t, err, domain.ErrInviteCodeInvalid)

	_, _, summary, err = repo.List(
		ctx,
		domain.InviteCodeListFilter{CampaignTag: tag},
		pagination.PaginationParams{Page: 1, PageSize: 20},
	)
	require.NoError(t, err)
	require.Equal(t, int64(1), summary.TotalClaimed)

	require.ErrorIs(t, repo.Delete(ctx, created.ID), domain.ErrInviteCodeHasClaims)
	require.NoError(t, repo.Delete(ctx, created2.ID))
	require.ErrorIs(t, repo.Delete(ctx, created2.ID), domain.ErrInviteCodeNotFound)
	require.NoError(t, repo.Delete(ctx, created3.ID))

	_, err = repo.GetByID(ctx, 0)
	require.ErrorIs(t, err, domain.ErrInviteCodeNotFound)
	_, err = repo.GetByCode(ctx, "")
	require.ErrorIs(t, err, domain.ErrInviteCodeNotFound)
	_, err = repo.GetByCode(ctx, code2)
	require.ErrorIs(t, err, domain.ErrInviteCodeNotFound)

	_, _, err = repo.ListClaims(ctx, created.ID+999999, pagination.PaginationParams{Page: 1, PageSize: 20})
	require.ErrorIs(t, err, domain.ErrInviteCodeNotFound)
}

func TestInviteCodeRepository_RegistrationRewardsLedgerAndAtomicRollback(t *testing.T) {
	ctx := context.Background()
	cleanup := &inviteCodeIntegrationCleanup{}
	t.Cleanup(func() { cleanup.run(t) })

	admin := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "reward-admin", 0)
	inviter := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "reward-helper", 1)
	repo := NewInviteCodeRepository(integrationEntClient, integrationDB)

	code := inviteCodeIntegrationSuffix("reward")
	tag := inviteCodeIntegrationSuffix("reward-tag")
	created, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:               code,
		Name:               "奖励活动",
		CampaignTag:        tag,
		Enabled:            true,
		MaxClaims:          10,
		InviteeBonusReward: decimal.RequireFromString("5.5"),
		InviterBonusReward: decimal.RequireFromString("2.25"),
		InviterUserID:      &inviter.ID,
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(created.ID)

	now := time.Now().UTC().Truncate(time.Microsecond)
	tx, err := integrationEntClient.Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	reserved, err := repo.ReserveForRegistration(txCtx, code, now)
	require.NoError(t, err)
	require.Equal(t, int64(1), reserved.ClaimedCount)

	claimant, err := tx.Client().User.Create().
		SetEmail(inviteCodeIntegrationSuffix("reward-claimant") + "@example.com").
		SetPasswordHash("test-password-hash").
		SetUsername("reward-claimant").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		SetBalance(3.5).
		SetBonusBalance(3.5).
		SetConcurrency(5).
		Save(txCtx)
	require.NoError(t, err)
	outcome, err := repo.ApplyRegistrationClaim(
		txCtx,
		reserved,
		claimant.ID,
		"203.0.113.55",
		now,
	)
	require.NoError(t, err)
	require.Equal(t, domain.InviteCodeRewardStatusCredited, outcome.RewardStatus)
	require.NoError(t, tx.Commit())
	cleanup.addUser(claimant.ID)

	requireDecimalColumn(t, ctx, `SELECT balance::text FROM users WHERE id = $1`, claimant.ID, "9")
	requireDecimalColumn(t, ctx, `SELECT bonus_balance::text FROM users WHERE id = $1`, claimant.ID, "9")
	requireDecimalColumn(t, ctx, `SELECT paid_balance::text FROM users WHERE id = $1`, claimant.ID, "0")
	requireDecimalColumn(t, ctx, `SELECT balance::text FROM users WHERE id = $1`, inviter.ID, "3.25")
	requireDecimalColumn(t, ctx, `SELECT bonus_balance::text FROM users WHERE id = $1`, inviter.ID, "2.25")
	requireDecimalColumn(t, ctx, `SELECT paid_balance::text FROM users WHERE id = $1`, inviter.ID, "1")

	var claimID int64
	var storedInviterID sql.NullInt64
	var storedStatus string
	var storedInviteeReward string
	var storedInviterReward string
	var sourceIP string
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT id, inviter_user_id, reward_status, invitee_reward_amount::text, inviter_reward_amount::text, source_ip
		 FROM invite_code_claims WHERE user_id = $1`,
		claimant.ID,
	).Scan(
		&claimID,
		&storedInviterID,
		&storedStatus,
		&storedInviteeReward,
		&storedInviterReward,
		&sourceIP,
	))
	require.True(t, storedInviterID.Valid)
	require.Equal(t, inviter.ID, storedInviterID.Int64)
	require.Equal(t, domain.InviteCodeRewardStatusCredited, storedStatus)
	require.True(t, decimal.RequireFromString(storedInviteeReward).Equal(decimal.RequireFromString("5.5")))
	require.True(t, decimal.RequireFromString(storedInviterReward).Equal(decimal.RequireFromString("2.25")))
	require.Equal(t, "203.0.113.55", sourceIP)

	reference := fmt.Sprintf("invite_code_claim:%d", claimID)
	requireWalletLedgerReward(t, ctx, claimant.ID, reference, "5.5")
	requireWalletLedgerReward(t, ctx, inviter.ID, reference, "2.25")

	var ledgerCount int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM wallet_ledger WHERE reference = $1 AND operation = 'invite_code_reward'`,
		reference,
	).Scan(&ledgerCount))
	require.Equal(t, int64(2), ledgerCount)

	zeroCode := inviteCodeIntegrationSuffix("zero")
	zeroCreated, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:        zeroCode,
		Name:        "零奖励",
		CampaignTag: tag,
		Enabled:     true,
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(zeroCreated.ID)

	txZero, err := integrationEntClient.Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = txZero.Rollback() }()
	txZeroCtx := dbent.NewTxContext(ctx, txZero)
	reservedZero, err := repo.ReserveForRegistration(txZeroCtx, zeroCode, now)
	require.NoError(t, err)
	zeroUser, err := txZero.Client().User.Create().
		SetEmail(inviteCodeIntegrationSuffix("zero-claimant") + "@example.com").
		SetPasswordHash("test-password-hash").
		SetUsername("zero-claimant").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		SetBalance(0).
		SetBonusBalance(0).
		SetConcurrency(5).
		Save(txZeroCtx)
	require.NoError(t, err)
	zeroOutcome, err := repo.ApplyRegistrationClaim(
		txZeroCtx,
		reservedZero,
		zeroUser.ID,
		"203.0.113.56",
		now,
	)
	require.NoError(t, err)
	require.Equal(t, domain.InviteCodeRewardStatusNoReward, zeroOutcome.RewardStatus)
	require.Nil(t, zeroOutcome.InviterUserID)
	require.True(t, zeroOutcome.InviteeRewardAmount.IsZero())
	require.True(t, zeroOutcome.InviterRewardAmount.IsZero())
	require.NoError(t, txZero.Commit())
	cleanup.addUser(zeroUser.ID)

	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM wallet_ledger
		 WHERE user_id = $1 AND operation = 'invite_code_reward'`,
		zeroUser.ID,
	).Scan(&ledgerCount))
	require.Zero(t, ledgerCount)

	overflowInviter := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "overflow-helper", 999999999999)
	rollbackCode := inviteCodeIntegrationSuffix("rollback")
	rollbackCreated, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:               rollbackCode,
		Name:               "回滚验证",
		CampaignTag:        tag,
		Enabled:            true,
		MaxClaims:          5,
		InviteeBonusReward: decimal.RequireFromString("1"),
		InviterBonusReward: decimal.RequireFromString("2"),
		InviterUserID:      &overflowInviter.ID,
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(rollbackCreated.ID)

	rollbackEmail := inviteCodeIntegrationSuffix("rollback-user") + "@example.com"
	txRollback, err := integrationEntClient.Tx(ctx)
	require.NoError(t, err)
	txRollbackCtx := dbent.NewTxContext(ctx, txRollback)
	reservedRollback, err := repo.ReserveForRegistration(txRollbackCtx, rollbackCode, now)
	require.NoError(t, err)
	require.Equal(t, int64(1), reservedRollback.ClaimedCount)
	rollbackUser, err := txRollback.Client().User.Create().
		SetEmail(rollbackEmail).
		SetPasswordHash("test-password-hash").
		SetUsername("rollback-user").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		SetBalance(3.5).
		SetBonusBalance(3.5).
		SetConcurrency(5).
		Save(txRollbackCtx)
	require.NoError(t, err)
	_, err = repo.ApplyRegistrationClaim(
		txRollbackCtx,
		reservedRollback,
		rollbackUser.ID,
		"203.0.113.57",
		now,
	)
	require.Error(t, err)
	require.NoError(t, txRollback.Rollback())

	var rolledBackUsers int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM users WHERE email = $1`,
		rollbackEmail,
	).Scan(&rolledBackUsers))
	require.Zero(t, rolledBackUsers)

	var rolledBackClaims int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM invite_code_claims WHERE invite_code_id = $1`,
		rollbackCreated.ID,
	).Scan(&rolledBackClaims))
	require.Zero(t, rolledBackClaims)

	var rolledBackLedger int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM wallet_ledger WHERE reference LIKE 'invite_code_claim:%'
		 AND user_id = $1`,
		rollbackUser.ID,
	).Scan(&rolledBackLedger))
	require.Zero(t, rolledBackLedger)

	afterRollback, err := repo.GetByID(ctx, rollbackCreated.ID)
	require.NoError(t, err)
	require.Zero(t, afterRollback.ClaimedCount)
}

func TestInviteCodeRepository_ConcurrentReservationsRespectLimit(t *testing.T) {
	ctx := context.Background()
	cleanup := &inviteCodeIntegrationCleanup{}
	t.Cleanup(func() { cleanup.run(t) })

	admin := inviteCodeIntegrationUser(t, cleanup, integrationEntClient, "race-admin", 0)
	repo := NewInviteCodeRepository(integrationEntClient, integrationDB)
	tag := inviteCodeIntegrationSuffix("race-tag")
	code := inviteCodeIntegrationSuffix("race")
	const limit = 3
	const attempts = 5
	created, err := repo.Create(ctx, &domain.CreateInviteCodeInput{
		Code:               code,
		Name:               "并发限额",
		CampaignTag:        tag,
		Enabled:            true,
		MaxClaims:          limit,
		InviteeBonusReward: decimal.RequireFromString("1"),
	}, admin.ID)
	require.NoError(t, err)
	cleanup.addCode(created.ID)

	emailPrefix := inviteCodeIntegrationSuffix("race-user")
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	now := time.Now().UTC().Truncate(time.Microsecond)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			tx, txErr := integrationEntClient.Tx(ctx)
			if txErr != nil {
				results <- txErr
				return
			}
			defer func() { _ = tx.Rollback() }()
			txCtx := dbent.NewTxContext(ctx, tx)
			reserved, reserveErr := repo.ReserveForRegistration(txCtx, code, now)
			if reserveErr != nil {
				results <- reserveErr
				return
			}
			user, createErr := tx.Client().User.Create().
				SetEmail(fmt.Sprintf("%s-%d@example.com", emailPrefix, index)).
				SetPasswordHash("test-password-hash").
				SetUsername(fmt.Sprintf("race-user-%d", index)).
				SetRole(service.RoleUser).
				SetStatus(service.StatusActive).
				SetBalance(0).
				SetBonusBalance(0).
				SetConcurrency(5).
				Save(txCtx)
			if createErr != nil {
				results <- createErr
				return
			}
			if _, applyErr := repo.ApplyRegistrationClaim(
				txCtx,
				reserved,
				user.ID,
				"203.0.113.78",
				now,
			); applyErr != nil {
				results <- applyErr
				return
			}
			if commitErr := tx.Commit(); commitErr != nil {
				results <- commitErr
				return
			}
			cleanup.addUser(user.ID)
			results <- nil
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	limitReached := 0
	var unexpected error
	for result := range results {
		switch {
		case result == nil:
			successes++
		case errors.Is(result, domain.ErrInviteCodeLimitReached):
			limitReached++
		default:
			unexpected = result
		}
	}
	require.NoError(t, unexpected)
	require.Equal(t, limit, successes)
	require.Equal(t, attempts-limit, limitReached)

	loaded, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, int64(limit), loaded.ClaimedCount)
	require.NotNil(t, loaded.RemainingClaims())
	require.Zero(t, *loaded.RemainingClaims())

	var claimCount int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM invite_code_claims WHERE invite_code_id = $1`,
		created.ID,
	).Scan(&claimCount))
	require.Equal(t, int64(limit), claimCount)

	var userCount int64
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM users WHERE email LIKE $1`,
		emailPrefix+"-%",
	).Scan(&userCount))
	require.Equal(t, int64(limit), userCount)

	_, err = repo.ReserveForRegistration(ctx, code, now)
	require.ErrorIs(t, err, domain.ErrInviteCodeLimitReached)
}

func requireDecimalColumn(
	t *testing.T,
	ctx context.Context,
	query string,
	userID int64,
	expected string,
) {
	t.Helper()
	var raw string
	require.NoError(t, integrationDB.QueryRowContext(ctx, query, userID).Scan(&raw))
	actual, err := decimal.NewFromString(raw)
	require.NoError(t, err)
	require.True(
		t,
		actual.Equal(decimal.RequireFromString(expected)),
		"expected %s, got %s",
		expected,
		raw,
	)
}

func requireWalletLedgerReward(
	t *testing.T,
	ctx context.Context,
	userID int64,
	reference string,
	expectedBonus string,
) {
	t.Helper()
	var operation string
	var storedReference string
	var operatorID sql.NullInt64
	var reason sql.NullString
	var paidDelta string
	var bonusDelta string
	require.NoError(t, integrationDB.QueryRowContext(
		ctx,
		`SELECT operation, reference, operator_id, reason, paid_delta::text, bonus_delta::text
		 FROM wallet_ledger
		 WHERE user_id = $1 AND reference = $2 AND operation = 'invite_code_reward'
		 ORDER BY id DESC
		 LIMIT 1`,
		userID,
		reference,
	).Scan(&operation, &storedReference, &operatorID, &reason, &paidDelta, &bonusDelta))
	require.Equal(t, "invite_code_reward", operation)
	require.Equal(t, reference, storedReference)
	require.False(t, operatorID.Valid)
	require.True(t, reason.Valid)
	require.Equal(t, "invite code registration reward", reason.String)
	require.True(t, decimal.RequireFromString(paidDelta).IsZero())
	require.True(t, decimal.RequireFromString(bonusDelta).Equal(decimal.RequireFromString(expectedBonus)))
}
