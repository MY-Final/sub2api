//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAffiliateRepository_AccrueRebate_IdempotentAndDebtOffset(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	txCtx := dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	repo := NewAffiliateRepository(client, integrationDB)

	inviter := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-rebate-inviter-%d@example.com", time.Now().UnixNano())})
	invitee := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-rebate-invitee-%d@example.com", time.Now().UnixNano())})
	_, err := repo.EnsureUserAffiliate(txCtx, inviter.ID)
	require.NoError(t, err)
	_, err = repo.EnsureUserAffiliate(txCtx, invitee.ID)
	require.NoError(t, err)
	_, err = client.ExecContext(txCtx, `UPDATE user_affiliates SET aff_debt_quota = 0.4 WHERE user_id = $1`, inviter.ID)
	require.NoError(t, err)

	sourceID := int64(900001)
	applied, err := repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "redeem",
		SourceID:     &sourceID,
		SourceKey:    "redeem:900001",
		BaseAmount:   10,
		RatePercent:  10,
		RebateAmount: 1,
	})
	require.NoError(t, err)
	require.True(t, applied)

	applied, err = repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "redeem",
		SourceID:     &sourceID,
		SourceKey:    "redeem:900001",
		BaseAmount:   10,
		RatePercent:  10,
		RebateAmount: 1,
	})
	require.NoError(t, err)
	require.False(t, applied)

	require.InDelta(t, 1.0, querySingleFloat(t, txCtx, client, `SELECT aff_history_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
	require.InDelta(t, 0.6, querySingleFloat(t, txCtx, client, `SELECT aff_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
	require.InDelta(t, 0.0, querySingleFloat(t, txCtx, client, `SELECT aff_debt_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
	require.Equal(t, 1, querySingleInt(t, txCtx, client, `SELECT COUNT(*) FROM affiliate_rebates WHERE inviter_id = $1`, inviter.ID))
	require.Equal(t, 1, querySingleInt(t, txCtx, client, `SELECT COUNT(*) FROM user_affiliate_ledger WHERE user_id = $1 AND action = 'debt_offset'`, inviter.ID))
}

func TestAffiliateRepository_ReverseRebate_FrozenAndReplay(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	txCtx := dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	repo := NewAffiliateRepository(client, integrationDB)

	inviter := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-reverse-inviter-%d@example.com", time.Now().UnixNano())})
	invitee := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-reverse-invitee-%d@example.com", time.Now().UnixNano())})
	_, err := repo.EnsureUserAffiliate(txCtx, inviter.ID)
	require.NoError(t, err)
	_, err = repo.EnsureUserAffiliate(txCtx, invitee.ID)
	require.NoError(t, err)

	sourceID := int64(700001)
	applied, err := repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "topup",
		SourceID:     &sourceID,
		SourceKey:    "topup:700001",
		BaseAmount:   10,
		RatePercent:  20,
		RebateAmount: 2,
		FreezeHours:  24,
	})
	require.NoError(t, err)
	require.True(t, applied)
	require.InDelta(t, 2.0, querySingleFloat(t, txCtx, client, `SELECT aff_frozen_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)

	snapshot, err := repo.GetAffiliateRebateBySourceKey(txCtx, "topup:700001")
	require.NoError(t, err)
	result, err := repo.ReverseRebate(txCtx, service.AffiliateReverseParams{
		RebateID:    snapshot.ID,
		TargetTotal: 2,
		Reason:      "payment refund",
		OperatorID:  1,
	})
	require.NoError(t, err)
	require.False(t, result.Replayed)
	require.InDelta(t, 2.0, result.DeductedFrozen, 1e-9)
	require.InDelta(t, 0.0, result.FrozenAfter, 1e-9)
	require.Equal(t, "reversed", result.Status)

	replayed, err := repo.ReverseRebate(txCtx, service.AffiliateReverseParams{
		RebateID:    snapshot.ID,
		TargetTotal: 2,
		Reason:      "payment refund",
		OperatorID:  1,
	})
	require.NoError(t, err)
	require.True(t, replayed.Replayed)
	require.InDelta(t, 0.0, replayed.ReversedDelta, 1e-9)

	_, err = client.ExecContext(txCtx, `UPDATE user_affiliate_ledger SET frozen_until = NOW() - INTERVAL '1 minute' WHERE rebate_id = $1 AND action = 'accrue'`, snapshot.ID)
	require.NoError(t, err)
	thawed, err := repo.ThawFrozenQuota(txCtx, inviter.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.0, thawed, 1e-9)
	require.InDelta(t, 0.0, querySingleFloat(t, txCtx, client, `SELECT aff_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
}

func TestAffiliateRepository_ReverseRebate_TransferredBalanceAndDebt(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	txCtx := dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	repo := NewAffiliateRepository(client, integrationDB)

	inviter := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-reverse-balance-%d@example.com", time.Now().UnixNano())})
	invitee := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("aff-reverse-balance-invitee-%d@example.com", time.Now().UnixNano())})
	_, err := repo.EnsureUserAffiliate(txCtx, inviter.ID)
	require.NoError(t, err)
	_, err = repo.EnsureUserAffiliate(txCtx, invitee.ID)
	require.NoError(t, err)

	sourceID := int64(700002)
	_, err = repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "topup",
		SourceID:     &sourceID,
		SourceKey:    "topup:700002",
		BaseAmount:   10,
		RatePercent:  20,
		RebateAmount: 2,
	})
	require.NoError(t, err)
	transferred, _, err := repo.TransferQuotaToBalance(txCtx, inviter.ID)
	require.NoError(t, err)
	require.InDelta(t, 2.0, transferred, 1e-9)

	snapshot, err := repo.GetAffiliateRebateBySourceKey(txCtx, "topup:700002")
	require.NoError(t, err)
	result, err := repo.ReverseRebate(txCtx, service.AffiliateReverseParams{
		RebateID:    snapshot.ID,
		TargetTotal: 2,
		Reason:      "manual reversal",
		OperatorID:  1,
	})
	require.NoError(t, err)
	require.InDelta(t, 2.0, result.DeductedBalance, 1e-9)
	require.InDelta(t, 0.0, result.AddedDebt, 1e-9)
	require.InDelta(t, 0.0, querySingleFloat(t, txCtx, client, `SELECT bonus_balance::double precision FROM users WHERE id = $1`, inviter.ID), 1e-9)
	require.InDelta(t, 0.0, querySingleFloat(t, txCtx, client, `SELECT balance::double precision FROM users WHERE id = $1`, inviter.ID), 1e-9)

	sourceID2 := int64(700003)
	_, err = repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "redeem",
		SourceID:     &sourceID2,
		SourceKey:    "redeem:700003",
		BaseAmount:   10,
		RatePercent:  20,
		RebateAmount: 2,
	})
	require.NoError(t, err)
	snapshot2, err := repo.GetAffiliateRebateBySourceKey(txCtx, "redeem:700003")
	require.NoError(t, err)
	result2, err := repo.ReverseRebate(txCtx, service.AffiliateReverseParams{
		RebateID:    snapshot2.ID,
		TargetTotal: 2,
		Reason:      "manual reversal",
		OperatorID:  1,
	})
	require.NoError(t, err)
	require.InDelta(t, 2.0, result2.AddedDebt, 1e-9)
	require.InDelta(t, 2.0, querySingleFloat(t, txCtx, client, `SELECT aff_debt_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)

	sourceID3 := int64(700004)
	applied, err := repo.AccrueRebate(txCtx, service.AffiliateAccrualParams{
		InviterID:    inviter.ID,
		InviteeID:    invitee.ID,
		SourceType:   "redeem",
		SourceID:     &sourceID3,
		SourceKey:    "redeem:700004",
		BaseAmount:   10,
		RatePercent:  20,
		RebateAmount: 1,
	})
	require.NoError(t, err)
	require.True(t, applied)
	require.InDelta(t, 1.0, querySingleFloat(t, txCtx, client, `SELECT aff_debt_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
	require.InDelta(t, 0.0, querySingleFloat(t, txCtx, client, `SELECT aff_quota::double precision FROM user_affiliates WHERE user_id = $1`, inviter.ID), 1e-9)
}
