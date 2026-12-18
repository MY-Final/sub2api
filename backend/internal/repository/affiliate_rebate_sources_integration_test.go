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
	_, err = client.ExecContext(txCtx, `INSERT INTO payment_orders(id,user_id,amount,pay_amount,expires_at,out_trade_no) VALUES ($1,$2,20,20,NOW(),$3)`, sourceID, invitee.ID, fmt.Sprintf("affiliate-%d", sourceID))
	require.NoError(t, err)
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
	_, err = client.ExecContext(txCtx, `INSERT INTO payment_orders(id,user_id,amount,pay_amount,expires_at,out_trade_no) VALUES ($1,$2,20,20,NOW(),$3)`, sourceID, invitee.ID, fmt.Sprintf("affiliate-%d", sourceID))
	require.NoError(t, err)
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
	_, err = repo.WithdrawQuota(txCtx, inviter.ID, 2, newAffiliateWithdrawOperationID("before-refund"))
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

func TestAffiliateRepository_AccrueRebate_FrozenDebtAndRefund(t *testing.T) {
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
		FreezeHours:  12,
	})
	require.NoError(t, err)
	require.True(t, applied)

	snapshot, err := repo.GetAffiliateRebateBySourceKey(txCtx, "redeem:900001")
	require.NoError(t, err)
	_, err = repo.ReverseRebate(txCtx, service.AffiliateReverseParams{RebateID: snapshot.ID, TargetTotal: 0.2, Reason: "refund", OperatorID: inviter.ID})
	require.NoError(t, err)
	summary, err := repo.EnsureUserAffiliate(txCtx, inviter.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.4, summary.ThawNextDay, 1e-9)
	filter := service.AffiliateRecordFilter{Page: 1, PageSize: 10, InviterID: &inviter.ID, Status: "frozen"}
	records, _, err := repo.ListAffiliateRebateRecords(txCtx, filter)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.InDelta(t, 0.4, records[0].FrozenAmount, 1e-9)
	require.Equal(t, &sourceID, records[0].SourceID)
	require.Nil(t, records[0].OrderID)
	require.NotNil(t, records[0].ScheduledThawAt)
	_, err = client.ExecContext(txCtx, `UPDATE user_affiliate_ledger SET frozen_until=NOW() WHERE rebate_id=$1 AND action='accrue'`, snapshot.ID)
	require.NoError(t, err)
	overview, err := repo.GetAffiliateUserOverview(txCtx, inviter.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.4, overview.AvailableQuota, 1e-9)
	require.Zero(t, overview.FrozenQuota)
	for _, want := range []float64{0.4, 0} {
		amount, err := repo.ThawFrozenQuota(txCtx, inviter.ID)
		require.NoError(t, err)
		require.InDelta(t, want, amount, 1e-9)
	}
	filter.Status = "thawed"
	records, _, err = repo.ListAffiliateRebateRecords(txCtx, filter)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotNil(t, records[0].ThawedAt)
	require.Zero(t, records[0].FrozenAmount)

	_, err = client.ExecContext(txCtx, `INSERT INTO settings(key,value) VALUES ('affiliate_minimum_transfer','1') ON CONFLICT (key) DO UPDATE SET value='1'`)
	require.NoError(t, err)
	_, _, err = repo.TransferQuotaToBalance(txCtx, inviter.ID)
	require.ErrorIs(t, err, service.ErrAffiliateMinimumTransfer)
}

func TestAffiliateRepository_ScheduledAndOnDemandSettlement(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := NewAffiliateRepository(client, integrationDB)
	u := mustCreateCommittedAffiliateWithdrawUser(t, "settle", 0, 0, 0)
	invitee := mustCreateCommittedAffiliateWithdrawUser(t, "settle-invitee", 0, 0, 0)
	svc := service.NewAffiliateService(repo, nil, nil, nil)
	hours := 24
	require.NoError(t, svc.AdminUpdateUserPolicy(ctx, u.ID, nil, nil, false, &hours, false))
	profile, err := repo.EnsureUserAffiliate(ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, &hours, profile.AffFreezeHours)
	for _, amount := range []float64{1, 2} {
		applied, err := repo.AccrueQuota(ctx, u.ID, invitee.ID, amount, 24, nil)
		require.NoError(t, err)
		require.True(t, applied)
	}
	_, err = client.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NOW() WHERE user_id=$1 AND amount=1`, u.ID)
	require.NoError(t, err)
	stop := svc.StartSettlement(ctx)
	defer stop()
	require.Eventually(t, func() bool {
		profile, err := repo.EnsureUserAffiliate(ctx, u.ID)
		return err == nil && profile.AffQuota == 1 && profile.AffFrozenQuota == 2
	}, 5*time.Second, 20*time.Millisecond)
	_, err = client.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NOW() WHERE user_id=$1 AND amount=2`, u.ID)
	require.NoError(t, err)
	stopSecond := svc.StartSettlement(ctx)
	defer stopSecond()
	detail, err := svc.GetAffiliateDetail(ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, 3.0, detail.AffQuota)
	require.Zero(t, detail.AffFrozenQuota)
}
