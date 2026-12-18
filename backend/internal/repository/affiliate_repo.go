package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

const (
	affiliateCodeLength      = 12
	affiliateCodeMaxAttempts = 12
)

var affiliateCodeCharset = []byte("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")

const affiliateUserOverviewSQL = `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.aff_code,
       COALESCE(ua.aff_rebate_rate_percent, 0)::double precision,
       (ua.aff_rebate_rate_percent IS NOT NULL) AS has_custom_rate,
       ua.aff_count,
       COALESCE(rebated.rebated_invitee_count, 0),
       (ua.aff_quota + COALESCE(matured.matured_frozen_quota, 0))::double precision,
       ua.aff_history_quota::double precision,
       ua.aff_debt_quota::double precision,
       (ua.aff_frozen_quota - COALESCE(matured.matured_frozen_quota, 0))::double precision,
       u.balance::double precision
FROM user_affiliates ua
JOIN users u ON u.id = ua.user_id
LEFT JOIN (
    SELECT user_id, COUNT(DISTINCT source_user_id)::integer AS rebated_invitee_count
    FROM user_affiliate_ledger
    WHERE action = 'accrue' AND source_user_id IS NOT NULL
    GROUP BY user_id
) rebated ON rebated.user_id = ua.user_id
LEFT JOIN (
    SELECT user_id, COALESCE(SUM(GREATEST(amount - debt_offset_amount - reversed_amount, 0)), 0) AS matured_frozen_quota
    FROM user_affiliate_ledger
    WHERE action = 'accrue' AND frozen_until IS NOT NULL AND frozen_until <= NOW()
    GROUP BY user_id
) matured ON matured.user_id = ua.user_id
WHERE ua.user_id = $1
LIMIT 1`

type affiliateQueryExecer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type affiliateRepository struct {
	client *dbent.Client
}

func NewAffiliateRepository(client *dbent.Client, _ *sql.DB) service.AffiliateRepository {
	return &affiliateRepository{client: client}
}

func (r *affiliateRepository) EnsureUserAffiliate(ctx context.Context, userID int64) (*service.AffiliateSummary, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	client := clientFromContext(ctx, r.client)
	return ensureUserAffiliateWithClient(ctx, client, userID)
}

func (r *affiliateRepository) GetAffiliateByCode(ctx context.Context, code string) (*service.AffiliateSummary, error) {
	client := clientFromContext(ctx, r.client)
	return queryAffiliateByCode(ctx, client, code)
}

func (r *affiliateRepository) BindInviter(ctx context.Context, userID, inviterID int64) (bool, error) {
	var bound bool
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, inviterID); err != nil {
			return err
		}

		res, err := txClient.ExecContext(txCtx,
			"UPDATE user_affiliates SET inviter_id = $1, updated_at = NOW() WHERE user_id = $2 AND inviter_id IS NULL",
			inviterID, userID,
		)
		if err != nil {
			return fmt.Errorf("bind inviter: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			bound = false
			return nil
		}

		if _, err = txClient.ExecContext(txCtx,
			"UPDATE user_affiliates SET aff_count = aff_count + 1, updated_at = NOW() WHERE user_id = $1",
			inviterID,
		); err != nil {
			return fmt.Errorf("increment inviter aff_count: %w", err)
		}
		bound = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return bound, nil
}

func (r *affiliateRepository) AccrueQuota(ctx context.Context, inviterID, inviteeUserID int64, amount float64, freezeHours int, sourceOrderID *int64) (bool, error) {
	if amount <= 0 {
		return false, nil
	}

	var applied bool
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		// freezeHours > 0: add to frozen quota; == 0: add to available quota directly
		var updateSQL string
		if freezeHours > 0 {
			updateSQL = "UPDATE user_affiliates SET aff_frozen_quota = aff_frozen_quota + $1, aff_history_quota = aff_history_quota + $1, updated_at = NOW() WHERE user_id = $2"
		} else {
			updateSQL = "UPDATE user_affiliates SET aff_quota = aff_quota + $1, aff_history_quota = aff_history_quota + $1, updated_at = NOW() WHERE user_id = $2"
		}
		res, err := txClient.ExecContext(txCtx, updateSQL, amount, inviterID)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			applied = false
			return nil
		}

		if freezeHours > 0 {
			if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, source_order_id, frozen_until, scheduled_thaw_at, created_at, updated_at)
VALUES ($1, 'accrue', $2, $3, $4, NOW() + make_interval(hours => $5), NOW() + make_interval(hours => $5), NOW(), NOW())`,
				inviterID, amount, inviteeUserID, nullableInt64Arg(sourceOrderID), freezeHours); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		} else {
			if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, source_order_id, created_at, updated_at)
VALUES ($1, 'accrue', $2, $3, $4, NOW(), NOW())`, inviterID, amount, inviteeUserID, nullableInt64Arg(sourceOrderID)); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		}

		applied = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return applied, nil
}

func roundAffiliateAmount(v float64) float64 {
	return math.Round(v*1e8) / 1e8
}

func (r *affiliateRepository) AccrueRebate(ctx context.Context, params service.AffiliateAccrualParams) (bool, error) {
	if params.InviterID <= 0 || params.InviteeID <= 0 || params.RebateAmount <= 0 || params.SourceKey == "" {
		return false, nil
	}
	applied := false
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, params.InviterID); err != nil {
			return err
		}

		rows, err := txClient.QueryContext(txCtx, `
INSERT INTO affiliate_rebates (
    inviter_id, invitee_id, source_type, source_id, source_key,
    base_amount, rate_percent, rebate_amount, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
ON CONFLICT (source_key) DO NOTHING
RETURNING id`,
			params.InviterID,
			params.InviteeID,
			params.SourceType,
			nullableInt64Arg(params.SourceID),
			params.SourceKey,
			params.BaseAmount,
			params.RatePercent,
			params.RebateAmount,
		)
		if err != nil {
			return fmt.Errorf("insert affiliate rebate: %w", err)
		}
		var rebateID int64
		if rows.Next() {
			if scanErr := rows.Scan(&rebateID); scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if rebateID == 0 {
			return nil
		}

		debtRows, err := txClient.QueryContext(txCtx, `
SELECT aff_debt_quota::double precision
FROM user_affiliates
WHERE user_id = $1
FOR UPDATE`, params.InviterID)
		if err != nil {
			return fmt.Errorf("lock affiliate debt: %w", err)
		}
		var debt float64
		if debtRows.Next() {
			if scanErr := debtRows.Scan(&debt); scanErr != nil {
				_ = debtRows.Close()
				return scanErr
			}
		}
		if err := debtRows.Close(); err != nil {
			return err
		}

		offset := roundAffiliateAmount(math.Min(debt, params.RebateAmount))
		if offset < 0 {
			offset = 0
		}
		remaining := roundAffiliateAmount(params.RebateAmount - offset)
		if remaining < 0 {
			remaining = 0
		}
		var quotaAdd, frozenAdd float64
		if params.FreezeHours > 0 {
			frozenAdd = remaining
		} else {
			quotaAdd = remaining
		}

		if _, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_debt_quota = GREATEST(aff_debt_quota - $1, 0),
    aff_quota = aff_quota + $2,
    aff_frozen_quota = aff_frozen_quota + $3,
    aff_history_quota = aff_history_quota + $4,
    updated_at = NOW()
WHERE user_id = $5`,
			offset, quotaAdd, frozenAdd, params.RebateAmount, params.InviterID,
		); err != nil {
			return fmt.Errorf("update affiliate quota: %w", err)
		}

		var sourceOrderID any
		if params.SourceType == "topup" && params.SourceID != nil && *params.SourceID > 0 {
			sourceOrderID = *params.SourceID
		}
		if params.FreezeHours > 0 {
			if _, err := txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id, action, amount, source_user_id, source_order_id, rebate_id,
    frozen_until, scheduled_thaw_at, debt_offset_amount, created_at, updated_at
)
VALUES ($1, 'accrue', $2, $3, $4, $5, NOW() + make_interval(hours => $6), NOW() + make_interval(hours => $6), $7, NOW(), NOW())`,
				params.InviterID, params.RebateAmount, params.InviteeID, sourceOrderID, rebateID, params.FreezeHours, offset,
			); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		} else {
			if _, err := txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id, action, amount, source_user_id, source_order_id, rebate_id,
    created_at, updated_at
)
VALUES ($1, 'accrue', $2, $3, $4, $5, NOW(), NOW())`,
				params.InviterID, params.RebateAmount, params.InviteeID, sourceOrderID, rebateID,
			); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		}

		if offset > 0 {
			if _, err := txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id, action, amount, source_user_id, source_order_id, rebate_id,
    created_at, updated_at
)
VALUES ($1, 'debt_offset', $2, $3, $4, $5, NOW(), NOW())`,
				params.InviterID, offset, params.InviteeID, sourceOrderID, rebateID,
			); err != nil {
				return fmt.Errorf("insert affiliate debt offset ledger: %w", err)
			}
		}

		applied = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return applied, nil
}

func scanAffiliateRebateSnapshot(rows *sql.Rows) (*service.AffiliateRebateSnapshot, error) {
	var out service.AffiliateRebateSnapshot
	var inviteeID sql.NullInt64
	var reversedAt sql.NullTime
	if err := rows.Scan(
		&out.ID,
		&out.InviterID,
		&inviteeID,
		&out.SourceType,
		&out.SourceKey,
		&out.BaseAmount,
		&out.RatePercent,
		&out.RebateAmount,
		&out.ReversedAmount,
		&out.Status,
		&reversedAt,
	); err != nil {
		return nil, err
	}
	if inviteeID.Valid {
		v := inviteeID.Int64
		out.InviteeID = &v
	}
	return &out, nil
}

func (r *affiliateRepository) GetAffiliateRebateByID(ctx context.Context, rebateID int64) (*service.AffiliateRebateSnapshot, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT id, inviter_id, invitee_id, source_type, source_key,
       base_amount::double precision, rate_percent::double precision,
       rebate_amount::double precision, reversed_amount::double precision,
       status, reversed_at
FROM affiliate_rebates
WHERE id = $1
LIMIT 1`, rebateID)
	if err != nil {
		return nil, fmt.Errorf("get affiliate rebate: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateRebateNotFound
	}
	return scanAffiliateRebateSnapshot(rows)
}

func (r *affiliateRepository) GetAffiliateRebateBySourceKey(ctx context.Context, sourceKey string) (*service.AffiliateRebateSnapshot, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT id, inviter_id, invitee_id, source_type, source_key,
       base_amount::double precision, rate_percent::double precision,
       rebate_amount::double precision, reversed_amount::double precision,
       status, reversed_at
FROM affiliate_rebates
WHERE source_key = $1
LIMIT 1`, sourceKey)
	if err != nil {
		return nil, fmt.Errorf("get affiliate rebate by source key: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateRebateNotFound
	}
	return scanAffiliateRebateSnapshot(rows)
}

func (r *affiliateRepository) ReverseRebate(ctx context.Context, params service.AffiliateReverseParams) (*service.AffiliateReverseResult, error) {
	var result *service.AffiliateReverseResult
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		rows, err := txClient.QueryContext(txCtx, `
SELECT id, inviter_id, invitee_id, source_type, source_key,
       base_amount::double precision, rate_percent::double precision,
       rebate_amount::double precision, reversed_amount::double precision,
       status, reversed_at
FROM affiliate_rebates
WHERE id = $1
FOR UPDATE`, params.RebateID)
		if err != nil {
			return fmt.Errorf("lock affiliate rebate: %w", err)
		}
		if !rows.Next() {
			_ = rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			return service.ErrAffiliateRebateNotFound
		}
		rebate, err := scanAffiliateRebateSnapshot(rows)
		if err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}

		accountRows, err := txClient.QueryContext(txCtx, `
SELECT ua.aff_quota::double precision,
       ua.aff_frozen_quota::double precision,
       ua.aff_debt_quota::double precision,
       ua.aff_history_quota::double precision,
       u.balance::double precision,
       u.bonus_balance::double precision
FROM user_affiliates ua
JOIN users u ON u.id = ua.user_id
WHERE ua.user_id = $1
FOR UPDATE OF ua, u`, rebate.InviterID)
		if err != nil {
			return fmt.Errorf("lock affiliate account: %w", err)
		}
		var affQuota, affFrozen, affDebt, affHistory, userBalance, userBonus float64
		if accountRows.Next() {
			if scanErr := accountRows.Scan(&affQuota, &affFrozen, &affDebt, &affHistory, &userBalance, &userBonus); scanErr != nil {
				_ = accountRows.Close()
				return scanErr
			}
		}
		if err := accountRows.Close(); err != nil {
			return err
		}

		target := roundAffiliateAmount(params.TargetTotal)
		if target <= 0 || target > rebate.RebateAmount {
			target = rebate.RebateAmount
		}
		if target <= rebate.ReversedAmount {
			status := rebate.Status
			if status == "" {
				status = "active"
			}
			result = &service.AffiliateReverseResult{
				RebateID:        rebate.ID,
				Status:          status,
				RebateAmount:    rebate.RebateAmount,
				ReversedDelta:   0,
				ReversedTotal:   rebate.ReversedAmount,
				RemainingAmount: roundAffiliateAmount(rebate.RebateAmount - rebate.ReversedAmount),
				Replayed:        true,
				AvailableAfter:  affQuota,
				FrozenAfter:     affFrozen,
				DebtAfter:       affDebt,
				BalanceAfter:    userBalance,
			}
			return nil
		}

		delta := roundAffiliateAmount(target - rebate.ReversedAmount)
		remaining := delta

		// 1) 未解冻的返利先核减冻结流水与冻结额度。
		frozenRows, err := txClient.QueryContext(txCtx, `
SELECT id, GREATEST(amount - debt_offset_amount - reversed_amount, 0)::double precision
FROM user_affiliate_ledger
WHERE rebate_id = $1
  AND action = 'accrue'
  AND frozen_until IS NOT NULL
FOR UPDATE`, rebate.ID)
		if err != nil {
			return fmt.Errorf("lock frozen rebate ledger: %w", err)
		}
		type frozenEntry struct {
			id     int64
			amount float64
		}
		frozenEntries := make([]frozenEntry, 0)
		for frozenRows.Next() {
			var entry frozenEntry
			if scanErr := frozenRows.Scan(&entry.id, &entry.amount); scanErr != nil {
				_ = frozenRows.Close()
				return scanErr
			}
			frozenEntries = append(frozenEntries, entry)
		}
		if err := frozenRows.Err(); err != nil {
			_ = frozenRows.Close()
			return err
		}
		if err := frozenRows.Close(); err != nil {
			return err
		}

		var fromFrozen float64
		for _, entry := range frozenEntries {
			if remaining <= 0 || entry.amount <= 0 {
				continue
			}
			take := roundAffiliateAmount(math.Min(remaining, entry.amount))
			if take <= 0 {
				continue
			}
			if _, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliate_ledger
SET reversed_amount = reversed_amount + $1,
    updated_at = NOW()
WHERE id = $2`, take, entry.id); err != nil {
				return fmt.Errorf("mark frozen rebate reversed: %w", err)
			}
			fromFrozen = roundAffiliateAmount(fromFrozen + take)
			remaining = roundAffiliateAmount(remaining - take)
		}

		// 2) 可提取返利额度；3) 已转入余额的赠送余额；4) 不足部分记欠款。
		var fromQuota, fromBonus, fromDebt float64
		if remaining > 0 {
			fromQuota = roundAffiliateAmount(math.Min(remaining, math.Max(affQuota, 0)))
			remaining = roundAffiliateAmount(remaining - fromQuota)
		}
		if remaining > 0 {
			fromBonus = roundAffiliateAmount(math.Min(remaining, math.Max(userBonus, 0)))
			remaining = roundAffiliateAmount(remaining - fromBonus)
		}
		if remaining > 0 {
			fromDebt = remaining
			remaining = 0
		}

		newAffQuota := roundAffiliateAmount(affQuota - fromQuota)
		newAffFrozen := roundAffiliateAmount(affFrozen - fromFrozen)
		newAffDebt := roundAffiliateAmount(affDebt + fromDebt)
		newBalance := roundAffiliateAmount(userBalance - fromBonus)

		if _, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_quota = $1,
    aff_frozen_quota = $2,
    aff_debt_quota = $3,
    updated_at = NOW()
WHERE user_id = $4`, newAffQuota, newAffFrozen, newAffDebt, rebate.InviterID); err != nil {
			return fmt.Errorf("update affiliate account after reversal: %w", err)
		}
		if fromBonus > 0 {
			if _, err := txClient.ExecContext(txCtx, `
UPDATE users
SET balance = balance - $1,
    bonus_balance = bonus_balance - $1
WHERE id = $2
  AND bonus_balance >= $1`, fromBonus, rebate.InviterID); err != nil {
				return fmt.Errorf("deduct reversed rebate from balance: %w", err)
			}
		}

		newReversed := roundAffiliateAmount(rebate.ReversedAmount + delta)
		newStatus := "active"
		var reversedAt any
		if newReversed >= roundAffiliateAmount(rebate.RebateAmount) {
			newReversed = rebate.RebateAmount
			newStatus = "reversed"
			now := time.Now()
			reversedAt = now
		}
		if _, err := txClient.ExecContext(txCtx, `
UPDATE affiliate_rebates
SET reversed_amount = $1,
    status = $2,
    reversed_at = COALESCE($3, reversed_at),
    reversed_by = $4,
    reverse_reason = $5,
    updated_at = NOW()
WHERE id = $6`,
			newReversed, newStatus, reversedAt, params.OperatorID, params.Reason, rebate.ID,
		); err != nil {
			return fmt.Errorf("update affiliate rebate reversal: %w", err)
		}

		var sourceOrderID any
		if rebate.SourceType == "topup" {
			if srcRows, srcErr := txClient.QueryContext(txCtx, `
SELECT source_id FROM affiliate_rebates WHERE id = $1`, rebate.ID); srcErr == nil {
				if srcRows.Next() {
					var sid sql.NullInt64
					if scanErr := srcRows.Scan(&sid); scanErr == nil && sid.Valid {
						sourceOrderID = sid.Int64
					}
				}
				_ = srcRows.Close()
			}
		}

		if _, err := txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id, action, amount, source_user_id, source_order_id, rebate_id,
    balance_after, aff_quota_after, aff_frozen_quota_after, aff_history_quota_after,
    created_at, updated_at
)
VALUES ($1, 'reverse', $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())`,
			rebate.InviterID,
			delta,
			nullableInt64Arg(rebate.InviteeID),
			sourceOrderID,
			rebate.ID,
			newBalance,
			newAffQuota,
			newAffFrozen,
			affHistory,
		); err != nil {
			return fmt.Errorf("insert affiliate reverse ledger: %w", err)
		}

		result = &service.AffiliateReverseResult{
			RebateID:          rebate.ID,
			Status:            newStatus,
			RebateAmount:      rebate.RebateAmount,
			ReversedDelta:     delta,
			ReversedTotal:     newReversed,
			RemainingAmount:   roundAffiliateAmount(rebate.RebateAmount - newReversed),
			DeductedFrozen:    fromFrozen,
			DeductedAvailable: fromQuota,
			DeductedBalance:   fromBonus,
			AddedDebt:         fromDebt,
			AvailableAfter:    newAffQuota,
			FrozenAfter:       newAffFrozen,
			DebtAfter:         newAffDebt,
			BalanceAfter:      newBalance,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *affiliateRepository) GetAccruedRebateFromInvitee(ctx context.Context, inviterID, inviteeUserID int64) (float64, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)::double precision FROM user_affiliate_ledger WHERE user_id = $1 AND source_user_id = $2 AND action = 'accrue'`,
		inviterID, inviteeUserID)
	if err != nil {
		return 0, fmt.Errorf("query accrued rebate from invitee: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var total float64
	if rows.Next() {
		if err := rows.Scan(&total); err != nil {
			return 0, err
		}
	}
	return total, rows.Close()
}

func (r *affiliateRepository) ThawFrozenQuota(ctx context.Context, userID int64) (float64, error) {
	var thawed float64
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		var err error
		thawed, err = thawFrozenQuotaTx(txCtx, txClient, userID)
		return err
	})
	return thawed, err
}

// thawFrozenQuotaTx moves matured frozen quota to available quota within an existing tx.
func thawFrozenQuotaTx(txCtx context.Context, txClient *dbent.Client, userID int64) (float64, error) {
	if _, err := txClient.ExecContext(txCtx, "SELECT user_id FROM user_affiliates WHERE user_id = $1 FOR UPDATE", userID); err != nil {
		return 0, err
	}
	rows, err := txClient.QueryContext(txCtx, `
WITH matured AS (
    UPDATE user_affiliate_ledger
    SET frozen_until = NULL, thawed_at = CASE WHEN amount > debt_offset_amount + reversed_amount THEN NOW() END, updated_at = NOW()
    WHERE user_id = $1
      AND action = 'accrue'
      AND frozen_until <= NOW()
    RETURNING GREATEST(amount - debt_offset_amount - reversed_amount, 0) AS amount
)
, total AS (SELECT SUM(amount) AS value FROM matured)
UPDATE user_affiliates SET aff_quota = aff_quota + total.value,
    aff_frozen_quota = aff_frozen_quota - total.value, updated_at = NOW()
FROM total WHERE user_id = $1 AND total.value > 0
RETURNING total.value, aff_frozen_quota < 0`, userID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, rows.Err()
	}
	var amount float64
	var negative bool
	if err := rows.Scan(&amount, &negative); err != nil {
		return 0, err
	}
	if negative {
		return 0, fmt.Errorf("insufficient frozen quota for user %d", userID)
	}
	return amount, rows.Close()
}

func (r *affiliateRepository) ListDueAffiliateIDs(ctx context.Context, after int64) ([]int64, error) {
	rows, err := r.client.QueryContext(ctx, `SELECT DISTINCT user_id FROM user_affiliate_ledger
WHERE action='accrue' AND frozen_until <= NOW() AND user_id > $1
ORDER BY user_id LIMIT 100`, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *affiliateRepository) TransferQuotaToBalance(ctx context.Context, userID int64) (float64, float64, error) {
	var transferred float64
	var newBalance float64

	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}

		// Thaw any matured frozen quota before transfer.
		if _, err := thawFrozenQuotaTx(txCtx, txClient, userID); err != nil {
			return fmt.Errorf("thaw before transfer: %w", err)
		}

		var below bool
		if err := scanSingleRow(txCtx, txClient, `SELECT EXISTS (SELECT 1 FROM user_affiliates a JOIN settings s ON s.key=$2 WHERE a.user_id=$1 AND a.aff_quota>0 AND a.aff_quota<NULLIF(s.value,'')::numeric)`, []any{userID, service.SettingKeyAffiliateMinimumTransfer}, &below); err != nil {
			return err
		}
		if below {
			return service.ErrAffiliateMinimumTransfer
		}
		rows, err := txClient.QueryContext(txCtx, `
WITH claimed AS (
	SELECT aff_quota::double precision AS amount
	FROM user_affiliates
	WHERE user_id = $1
	  AND aff_quota > 0
	FOR UPDATE
),
cleared AS (
	UPDATE user_affiliates ua
	SET aff_quota = 0,
	    updated_at = NOW()
	FROM claimed c
	WHERE ua.user_id = $1
	RETURNING c.amount
)
SELECT amount
FROM cleared`, userID)
		if err != nil {
			return fmt.Errorf("claim affiliate quota: %w", err)
		}

		if !rows.Next() {
			_ = rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			return service.ErrAffiliateQuotaEmpty
		}
		if err := rows.Scan(&transferred); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if transferred <= 0 {
			return service.ErrAffiliateQuotaEmpty
		}

		affected, err := txClient.User.Update().
			Where(user.IDEQ(userID)).
			AddBalance(transferred).
			AddBonusBalance(transferred).
			AddTotalRecharged(transferred).
			Save(txCtx)
		if err != nil {
			return fmt.Errorf("credit user balance by affiliate quota: %w", err)
		}
		if affected == 0 {
			return service.ErrUserNotFound
		}

		newBalance, err = queryUserBalance(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		snapshot, err := queryAffiliateTransferSnapshot(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id,
    action,
    amount,
    source_user_id,
    balance_after,
    aff_quota_after,
    aff_frozen_quota_after,
    aff_history_quota_after,
    created_at,
    updated_at
)
VALUES ($1, 'transfer', $2, NULL, $3, $4, $5, $6, NOW(), NOW())`,
			userID,
			transferred,
			snapshot.BalanceAfter,
			snapshot.AvailableQuotaAfter,
			snapshot.FrozenQuotaAfter,
			snapshot.HistoryQuotaAfter,
		); err != nil {
			return fmt.Errorf("insert affiliate transfer ledger: %w", err)
		}

		return nil
	})
	if err != nil {
		return 0, 0, err
	}

	return transferred, newBalance, nil
}

// WithdrawQuota 登记一笔线下提现。operationID 标识一次登记：同一事务内先以
// operation_id 唯一约束写入占位流水，同标识的流水已存在时不重复扣减，用户与金额
// 一致则返回该流水记录的结果（Replayed=true），不一致返回
// ErrIdempotencyKeyConflict。占位成功后先解冻已到期的冻结额度，再以
// aff_quota >= amount 为条件原子扣减并补写额度快照。可提取额度不足或用户没有
// 返利档案时返回 ErrAffiliateQuotaInsufficient，占位随事务回滚，不占用该标识。
func (r *affiliateRepository) WithdrawQuota(ctx context.Context, userID int64, amount float64, operationID string) (*service.AffiliateWithdrawResult, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	if amount <= 0 {
		return nil, service.ErrAffiliateWithdrawAmountInvalid
	}
	if operationID == "" {
		return nil, service.ErrIdempotencyKeyRequired
	}

	var result *service.AffiliateWithdrawResult
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		ledgerID, claimed, err := claimAffiliateWithdrawLedger(txCtx, txClient, userID, amount, operationID)
		if err != nil {
			return err
		}
		if !claimed {
			result, err = findAffiliateWithdrawByOperation(txCtx, txClient, userID, amount, operationID)
			return err
		}

		if _, err := thawFrozenQuotaTx(txCtx, txClient, userID); err != nil {
			return fmt.Errorf("thaw before withdraw: %w", err)
		}
		if err := checkAffiliateMinimum(txCtx, txClient, amount); err != nil {
			return err
		}

		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_quota = aff_quota - $1,
    updated_at = NOW()
WHERE user_id = $2
  AND aff_quota >= $1`, amount, userID)
		if err != nil {
			return fmt.Errorf("deduct affiliate quota: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("deduct affiliate quota: %w", err)
		}
		if affected == 0 {
			return service.ErrAffiliateQuotaInsufficient
		}

		snapshot, err := queryAffiliateTransferSnapshot(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		if _, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliate_ledger
SET balance_after = $1,
    aff_quota_after = $2,
    aff_frozen_quota_after = $3,
    aff_history_quota_after = $4,
    updated_at = NOW()
WHERE id = $5`,
			snapshot.BalanceAfter,
			snapshot.AvailableQuotaAfter,
			snapshot.FrozenQuotaAfter,
			snapshot.HistoryQuotaAfter,
			ledgerID,
		); err != nil {
			return fmt.Errorf("record affiliate withdraw snapshot: %w", err)
		}

		result = &service.AffiliateWithdrawResult{
			LedgerID:            ledgerID,
			UserID:              userID,
			Amount:              amount,
			AvailableQuotaAfter: snapshot.AvailableQuotaAfter,
			FrozenQuotaAfter:    snapshot.FrozenQuotaAfter,
			HistoryQuotaAfter:   snapshot.HistoryQuotaAfter,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// claimAffiliateWithdrawLedger 为有返利档案的用户写入一条带 operation_id 的
// withdraw 占位流水。同标识的流水已存在或用户没有返利档案时 claimed 为 false。
// 同标识的并发事务在唯一索引上等待先写入者结束：先写入者提交后返回 claimed=false，
// 回滚后本事务继续写入。
func claimAffiliateWithdrawLedger(ctx context.Context, client affiliateQueryExecer, userID int64, amount float64, operationID string) (int64, bool, error) {
	rows, err := client.QueryContext(ctx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, operation_id, created_at, updated_at)
SELECT ua.user_id, 'withdraw', $2, $3, NOW(), NOW()
FROM user_affiliates ua
WHERE ua.user_id = $1
ON CONFLICT (operation_id) WHERE operation_id IS NOT NULL DO NOTHING
RETURNING id`, userID, amount, operationID)
	if err != nil {
		return 0, false, fmt.Errorf("claim affiliate withdraw ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, false, fmt.Errorf("claim affiliate withdraw ledger: %w", err)
		}
		return 0, false, nil
	}
	var ledgerID int64
	if err := rows.Scan(&ledgerID); err != nil {
		return 0, false, err
	}
	return ledgerID, true, rows.Close()
}

// findAffiliateWithdrawByOperation 读取 operation_id 已对应的线下提现流水，
// 用户与金额一致时返回该流水记录的登记结果（Replayed=true），不一致返回
// ErrIdempotencyKeyConflict；没有对应流水说明用户没有返利档案，返回
// ErrAffiliateQuotaInsufficient。
func findAffiliateWithdrawByOperation(ctx context.Context, client affiliateQueryExecer, userID int64, amount float64, operationID string) (*service.AffiliateWithdrawResult, error) {
	rows, err := client.QueryContext(ctx, `
SELECT id,
       user_id = $2 AND action = 'withdraw' AND amount = CAST($3 AS DECIMAL(20,8)),
       user_id,
       amount::double precision,
       COALESCE(aff_quota_after, 0)::double precision,
       COALESCE(aff_frozen_quota_after, 0)::double precision,
       COALESCE(aff_history_quota_after, 0)::double precision
FROM user_affiliate_ledger
WHERE operation_id = $1`, operationID, userID, amount)
	if err != nil {
		return nil, fmt.Errorf("query affiliate withdraw by operation: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("query affiliate withdraw by operation: %w", err)
		}
		return nil, service.ErrAffiliateQuotaInsufficient
	}
	var sameRequest bool
	result := &service.AffiliateWithdrawResult{Replayed: true}
	if err := rows.Scan(
		&result.LedgerID,
		&sameRequest,
		&result.UserID,
		&result.Amount,
		&result.AvailableQuotaAfter,
		&result.FrozenQuotaAfter,
		&result.HistoryQuotaAfter,
	); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if !sameRequest {
		return nil, service.ErrIdempotencyKeyConflict
	}
	return result, nil
}

func (r *affiliateRepository) ListInvitees(ctx context.Context, inviterID int64, limit int) ([]service.AffiliateInvitee, error) {
	if limit <= 0 {
		limit = 100
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.created_at,
       COALESCE(SUM(ual.amount), 0)::double precision AS total_rebate
FROM user_affiliates ua
LEFT JOIN users u ON u.id = ua.user_id
LEFT JOIN user_affiliate_ledger ual
       ON ual.user_id = $1
      AND ual.source_user_id = ua.user_id
      AND ual.action = 'accrue'
WHERE ua.inviter_id = $1
GROUP BY ua.user_id, u.email, u.username, ua.created_at
ORDER BY ua.created_at DESC
LIMIT $2`, inviterID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	invitees := make([]service.AffiliateInvitee, 0)
	for rows.Next() {
		var item service.AffiliateInvitee
		var createdAt time.Time
		if err := rows.Scan(&item.UserID, &item.Email, &item.Username, &createdAt, &item.TotalRebate); err != nil {
			return nil, err
		}
		item.CreatedAt = &createdAt
		invitees = append(invitees, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return invitees, nil
}

func (r *affiliateRepository) ListAffiliateInviteRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateInviteRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ua.created_at", []string{
		"inviter.email", "inviter.username", "invitee.email", "invitee.username",
		"ua.inviter_id::text", "ua.user_id::text", "inviter_aff.aff_code",
	})

	total, err := queryAffiliateRecordCount(ctx, client, `
SELECT COUNT(*)
FROM user_affiliates ua
JOIN users invitee ON invitee.id = ua.user_id
JOIN users inviter ON inviter.id = ua.inviter_id
JOIN user_affiliates inviter_aff ON inviter_aff.user_id = ua.inviter_id
`+where, args...)
	if err != nil {
		return nil, 0, err
	}

	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"inviter":      "inviter.email",
		"invitee":      "invitee.email",
		"aff_code":     "inviter_aff.aff_code",
		"total_rebate": "total_rebate",
		"created_at":   "ua.created_at",
	}, "ua.created_at")
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := client.QueryContext(ctx, `
SELECT ua.inviter_id,
       COALESCE(inviter.email, ''),
       COALESCE(inviter.username, ''),
       ua.user_id,
       COALESCE(invitee.email, ''),
       COALESCE(invitee.username, ''),
       COALESCE(inviter_aff.aff_code, ''),
       COALESCE(SUM(ual.amount), 0)::double precision AS total_rebate,
       ua.created_at
FROM user_affiliates ua
JOIN users invitee ON invitee.id = ua.user_id
JOIN users inviter ON inviter.id = ua.inviter_id
JOIN user_affiliates inviter_aff ON inviter_aff.user_id = ua.inviter_id
LEFT JOIN user_affiliate_ledger ual
       ON ual.user_id = ua.inviter_id
      AND ual.source_user_id = ua.user_id
      AND ual.action = 'accrue'
`+where+`
GROUP BY ua.inviter_id, inviter.email, inviter.username, ua.user_id, invitee.email, invitee.username, inviter_aff.aff_code, ua.created_at
`+orderBy+`
LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateInviteRecord, 0)
	for rows.Next() {
		var item service.AffiliateInviteRecord
		if err := rows.Scan(
			&item.InviterID,
			&item.InviterEmail,
			&item.InviterUsername,
			&item.InviteeID,
			&item.InviteeEmail,
			&item.InviteeUsername,
			&item.AffCode,
			&item.TotalRebate,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) ListAffiliateRebateRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateRebateRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ual.created_at", []string{
		"inviter.email", "inviter.username", "invitee.email", "invitee.username",
		"po.id::text", "po.out_trade_no", "po.payment_type", "po.status",
		"COALESCE(ar.source_type, 'legacy')", "COALESCE(ar.source_key, '')",
	})
	clauses := make([]string, 0, 4)
	if where != "" {
		clauses = append(clauses, strings.TrimPrefix(where, "WHERE "))
	}
	if filter.InviterID != nil {
		args = append(args, *filter.InviterID)
		clauses = append(clauses, fmt.Sprintf("ual.user_id = $%d", len(args)))
	}
	if filter.SourceType != "" {
		if filter.SourceType == "legacy" {
			clauses = append(clauses, "ar.source_type IS NULL")
		} else {
			args = append(args, filter.SourceType)
			clauses = append(clauses, fmt.Sprintf("ar.source_type = $%d", len(args)))
		}
	}
	if filter.Status != "" {
		switch filter.Status {
		case "partial":
			clauses = append(clauses, "ar.status='active' AND ar.reversed_amount > 0")
		case "frozen":
			clauses = append(clauses, "ual.frozen_until IS NOT NULL AND ual.amount > ual.debt_offset_amount + ual.reversed_amount")
		case "thawed":
			clauses = append(clauses, "ual.thawed_at IS NOT NULL")
		case "active":
			clauses = append(clauses, "(ar.status IS NULL OR ar.status = 'active')")
		default:
			args = append(args, filter.Status)
			clauses = append(clauses, fmt.Sprintf("COALESCE(ar.status, 'active') = $%d", len(args)))
		}
	}
	where = ""
	if len(clauses) > 0 {
		where = "WHERE " + strings.Join(clauses, " AND ")
	}

	// 返利记录列出全部 accrue 流水：历史无来源流水以 legacy 展示；非订单来源
	// 的流水没有订单，被邀请人账号删除后 source_user_id 为 NULL，均保留。
	baseJoin := `
FROM user_affiliate_ledger ual
JOIN users inviter ON inviter.id = ual.user_id
LEFT JOIN users invitee ON invitee.id = ual.source_user_id
LEFT JOIN payment_orders po ON po.id = ual.source_order_id
LEFT JOIN affiliate_rebates ar ON ar.id = ual.rebate_id
WHERE ual.action = 'accrue'`
	if where != "" {
		where = strings.Replace(where, "WHERE ", " AND ", 1)
	}

	total, err := queryAffiliateRecordCount(ctx, client, "SELECT COUNT(*) "+baseJoin+where, args...)
	if err != nil {
		return nil, 0, err
	}

	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"order":           "po.id",
		"inviter":         "inviter.email",
		"invitee":         "invitee.email",
		"order_amount":    "po.amount",
		"pay_amount":      "po.pay_amount",
		"rebate_amount":   "ual.amount",
		"payment_type":    "po.payment_type",
		"order_status":    "po.status",
		"source_type":     "COALESCE(ar.source_type, 'legacy')",
		"status":          "COALESCE(ar.status, 'active')",
		"base_amount":     "COALESCE(ar.base_amount, ual.amount)",
		"reversed_amount": "COALESCE(ar.reversed_amount, 0)",
		"created_at":      "ual.created_at",
	}, "ual.created_at")
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := client.QueryContext(ctx, `
SELECT ual.rebate_id,
       COALESCE(ar.source_type, 'legacy'),
       ar.source_id,
       COALESCE(ar.source_key, ''),
       COALESCE(ar.base_amount, ual.amount)::double precision,
       COALESCE(ar.rate_percent, 0)::double precision,
       po.id,
       COALESCE(po.out_trade_no, ''),
       ual.user_id,
       COALESCE(inviter.email, ''),
       COALESCE(inviter.username, ''),
       ual.source_user_id,
       COALESCE(invitee.email, ''),
       COALESCE(invitee.username, ''),
       po.amount::double precision,
       po.pay_amount::double precision,
       ual.amount::double precision,
       COALESCE(ar.reversed_amount, 0)::double precision,
       COALESCE(ar.status, 'active'),
       ual.scheduled_thaw_at, ual.thawed_at,
       CASE WHEN ual.frozen_until IS NOT NULL THEN GREATEST(ual.amount - ual.debt_offset_amount - ual.reversed_amount, 0) ELSE 0 END,
       ar.reversed_at,
       COALESCE(ar.reverse_reason, ''),
       COALESCE(po.payment_type, ''),
       COALESCE(po.status, ''),
       ual.created_at
`+baseJoin+where+`
`+orderBy+`
LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateRebateRecord, 0)
	for rows.Next() {
		var item service.AffiliateRebateRecord
		var rebateID sql.NullInt64
		var sourceID sql.NullInt64
		var orderID sql.NullInt64
		var inviteeID sql.NullInt64
		var orderAmount sql.NullFloat64
		var payAmount sql.NullFloat64
		var reversedAt sql.NullTime
		if err := rows.Scan(
			&rebateID,
			&item.SourceType,
			&sourceID,
			&item.SourceKey,
			&item.BaseAmount,
			&item.RatePercent,
			&orderID,
			&item.OutTradeNo,
			&item.InviterID,
			&item.InviterEmail,
			&item.InviterUsername,
			&inviteeID,
			&item.InviteeEmail,
			&item.InviteeUsername,
			&orderAmount,
			&payAmount,
			&item.RebateAmount,
			&item.ReversedAmount,
			&item.Status, &item.ScheduledThawAt, &item.ThawedAt, &item.FrozenAmount,
			&reversedAt,
			&item.ReverseReason,
			&item.PaymentType,
			&item.OrderStatus,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.RebateID = nullableInt64Ptr(rebateID)
		item.SourceID = nullableInt64Ptr(sourceID)
		item.OrderID = nullableInt64Ptr(orderID)
		item.InviteeID = nullableInt64Ptr(inviteeID)
		item.OrderAmount = nullableFloat64Ptr(orderAmount)
		item.PayAmount = nullableFloat64Ptr(payAmount)
		if reversedAt.Valid {
			t := reversedAt.Time
			item.ReversedAt = &t
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) ListAffiliateTransferRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateTransferRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ual.created_at", []string{
		"u.email", "u.username", "u.id::text",
	})
	baseJoin := `
FROM user_affiliate_ledger ual
JOIN users u ON u.id = ual.user_id
WHERE ual.action IN ('transfer', 'withdraw')`
	if where != "" {
		where = strings.Replace(where, "WHERE ", " AND ", 1)
	}

	total, err := queryAffiliateRecordCount(ctx, client, "SELECT COUNT(*) "+baseJoin+where, args...)
	if err != nil {
		return nil, 0, err
	}

	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"user":                  "u.email",
		"action":                "ual.action",
		"amount":                "ual.amount",
		"balance_after":         "ual.balance_after",
		"available_quota_after": "ual.aff_quota_after",
		"frozen_quota_after":    "ual.aff_frozen_quota_after",
		"history_quota_after":   "ual.aff_history_quota_after",
		"created_at":            "ual.created_at",
	}, "ual.created_at")
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := client.QueryContext(ctx, `
SELECT ual.id,
       ual.action,
       ual.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ual.amount::double precision,
       ual.balance_after::double precision,
       ual.aff_quota_after::double precision,
       ual.aff_frozen_quota_after::double precision,
       ual.aff_history_quota_after::double precision,
       ual.created_at
`+baseJoin+where+`
`+orderBy+`
LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateTransferRecord, 0)
	for rows.Next() {
		var item service.AffiliateTransferRecord
		var balanceAfter sql.NullFloat64
		var availableQuotaAfter sql.NullFloat64
		var frozenQuotaAfter sql.NullFloat64
		var historyQuotaAfter sql.NullFloat64
		if err := rows.Scan(
			&item.LedgerID,
			&item.Action,
			&item.UserID,
			&item.UserEmail,
			&item.Username,
			&item.Amount,
			&balanceAfter,
			&availableQuotaAfter,
			&frozenQuotaAfter,
			&historyQuotaAfter,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.BalanceAfter = nullableFloat64Ptr(balanceAfter)
		item.AvailableQuotaAfter = nullableFloat64Ptr(availableQuotaAfter)
		item.FrozenQuotaAfter = nullableFloat64Ptr(frozenQuotaAfter)
		item.HistoryQuotaAfter = nullableFloat64Ptr(historyQuotaAfter)
		item.SnapshotAvailable = balanceAfter.Valid &&
			availableQuotaAfter.Valid &&
			frozenQuotaAfter.Valid &&
			historyQuotaAfter.Valid
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) GetAffiliateUserOverview(ctx context.Context, userID int64) (*service.AffiliateUserOverview, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, affiliateUserOverviewSQL, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrUserNotFound
	}

	var overview service.AffiliateUserOverview
	var customRate float64
	var hasCustomRate bool
	if err := rows.Scan(
		&overview.UserID,
		&overview.Email,
		&overview.Username,
		&overview.AffCode,
		&customRate,
		&hasCustomRate,
		&overview.InvitedCount,
		&overview.RebatedInviteeCount,
		&overview.AvailableQuota,
		&overview.HistoryQuota,
		&overview.DebtQuota,
		&overview.FrozenQuota,
		&overview.Balance,
	); err != nil {
		return nil, err
	}
	if hasCustomRate {
		overview.RebateRatePercent = customRate
		overview.RebateRateCustom = true
	}
	return &overview, rows.Err()
}

func buildAffiliateRecordWhere(filter service.AffiliateRecordFilter, timeColumn string, searchColumns []string) (string, []any) {
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if filter.StartAt != nil {
		args = append(args, *filter.StartAt)
		clauses = append(clauses, fmt.Sprintf("%s >= $%d", timeColumn, len(args)))
	}
	if filter.EndAt != nil {
		args = append(args, *filter.EndAt)
		clauses = append(clauses, fmt.Sprintf("%s <= $%d", timeColumn, len(args)))
	}
	search := strings.TrimSpace(filter.Search)
	if search != "" && len(searchColumns) > 0 {
		args = append(args, "%"+strings.ToLower(search)+"%")
		parts := make([]string, 0, len(searchColumns))
		for _, col := range searchColumns {
			parts = append(parts, fmt.Sprintf("LOWER(%s) LIKE $%d", col, len(args)))
		}
		clauses = append(clauses, "("+strings.Join(parts, " OR ")+")")
	}
	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func buildAffiliateRecordOrderBy(filter service.AffiliateRecordFilter, sortColumns map[string]string, fallbackColumn string) string {
	column := sortColumns[filter.SortBy]
	if column == "" {
		column = fallbackColumn
	}
	direction := "DESC"
	if !filter.SortDesc {
		direction = "ASC"
	}
	return "ORDER BY " + column + " " + direction + " NULLS LAST"
}

func queryAffiliateRecordCount(ctx context.Context, client affiliateQueryExecer, query string, args ...any) (int64, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return 0, rows.Err()
	}
	var total int64
	if err := rows.Scan(&total); err != nil {
		return 0, err
	}
	return total, rows.Err()
}

func (r *affiliateRepository) withTx(ctx context.Context, fn func(txCtx context.Context, txClient *dbent.Client) error) error {
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return fn(ctx, tx.Client())
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin affiliate transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txCtx := dbent.NewTxContext(ctx, tx)
	if err := fn(txCtx, tx.Client()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit affiliate transaction: %w", err)
	}
	return nil
}

func ensureUserAffiliateWithClient(ctx context.Context, client affiliateQueryExecer, userID int64) (*service.AffiliateSummary, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	var exists bool
	if err := scanSingleRow(ctx, client,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL)`,
		[]any{userID}, &exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, service.ErrUserNotFound
	}
	summary, err := queryAffiliateByUserID(ctx, client, userID)
	if err == nil {
		return summary, nil
	}
	if !errors.Is(err, service.ErrAffiliateProfileNotFound) {
		return nil, err
	}

	for i := 0; i < affiliateCodeMaxAttempts; i++ {
		code, codeErr := generateAffiliateCode()
		if codeErr != nil {
			return nil, codeErr
		}
		_, insertErr := client.ExecContext(ctx, `
INSERT INTO user_affiliates (user_id, aff_code, created_at, updated_at)
VALUES ($1, $2, NOW(), NOW())
ON CONFLICT (user_id) DO NOTHING`, userID, code)
		if insertErr == nil {
			break
		}
		if isAffiliateUniqueViolation(insertErr) {
			continue
		}
		return nil, insertErr
	}

	return queryAffiliateByUserID(ctx, client, userID)
}

func queryAffiliateByUserID(ctx context.Context, client affiliateQueryExecer, userID int64) (*service.AffiliateSummary, error) {
	rows, err := client.QueryContext(ctx, `
SELECT user_id,
       aff_code,
       aff_code_custom,
       aff_rebate_rate_percent, aff_freeze_hours,
       COALESCE((SELECT NULLIF(value,'')::numeric FROM settings WHERE key='affiliate_minimum_transfer'),0),
       (SELECT COALESCE(SUM(GREATEST(amount - debt_offset_amount - reversed_amount, 0)),0) FROM user_affiliate_ledger l
        WHERE l.user_id = user_affiliates.user_id AND l.action='accrue' AND l.frozen_until <= NOW() + interval '24 hours'),
       inviter_id,
       aff_count,
       aff_quota::double precision,
       aff_frozen_quota::double precision,
       aff_debt_quota::double precision,
       aff_history_quota::double precision,
       created_at,
       updated_at
FROM user_affiliates
WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateProfileNotFound
	}

	var out service.AffiliateSummary
	var inviterID sql.NullInt64
	var rebateRate sql.NullFloat64
	if err := rows.Scan(
		&out.UserID,
		&out.AffCode,
		&out.AffCodeCustom,
		&rebateRate, &out.AffFreezeHours, &out.MinimumTransfer, &out.ThawNextDay,
		&inviterID,
		&out.AffCount,
		&out.AffQuota,
		&out.AffFrozenQuota,
		&out.AffDebtQuota,
		&out.AffHistoryQuota,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if inviterID.Valid {
		out.InviterID = &inviterID.Int64
	}
	if rebateRate.Valid {
		v := rebateRate.Float64
		out.AffRebateRatePercent = &v
	}
	return &out, nil
}

func queryAffiliateByCode(ctx context.Context, client affiliateQueryExecer, code string) (*service.AffiliateSummary, error) {
	rows, err := client.QueryContext(ctx, `
SELECT user_id,
       aff_code,
       aff_code_custom,
       aff_rebate_rate_percent, aff_freeze_hours,
       COALESCE((SELECT NULLIF(value,'')::numeric FROM settings WHERE key='affiliate_minimum_transfer'),0),
       (SELECT COALESCE(SUM(GREATEST(amount - debt_offset_amount - reversed_amount, 0)),0) FROM user_affiliate_ledger l
        WHERE l.user_id = user_affiliates.user_id AND l.action='accrue' AND l.frozen_until <= NOW() + interval '24 hours'),
       inviter_id,
       aff_count,
       aff_quota::double precision,
       aff_frozen_quota::double precision,
       aff_debt_quota::double precision,
       aff_history_quota::double precision,
       created_at,
       updated_at
FROM user_affiliates
WHERE aff_code = $1
LIMIT 1`, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateProfileNotFound
	}

	var out service.AffiliateSummary
	var inviterID sql.NullInt64
	var rebateRate sql.NullFloat64
	if err := rows.Scan(
		&out.UserID,
		&out.AffCode,
		&out.AffCodeCustom,
		&rebateRate, &out.AffFreezeHours, &out.MinimumTransfer, &out.ThawNextDay,
		&inviterID,
		&out.AffCount,
		&out.AffQuota,
		&out.AffFrozenQuota,
		&out.AffDebtQuota,
		&out.AffHistoryQuota,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if inviterID.Valid {
		out.InviterID = &inviterID.Int64
	}
	if rebateRate.Valid {
		v := rebateRate.Float64
		out.AffRebateRatePercent = &v
	}
	return &out, nil
}

func queryUserBalance(ctx context.Context, client affiliateQueryExecer, userID int64) (float64, error) {
	rows, err := client.QueryContext(ctx,
		"SELECT balance::double precision FROM users WHERE id = $1 LIMIT 1",
		userID,
	)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, service.ErrUserNotFound
	}
	var balance float64
	if err := rows.Scan(&balance); err != nil {
		return 0, err
	}
	return balance, nil
}

type affiliateTransferSnapshot struct {
	BalanceAfter        float64
	AvailableQuotaAfter float64
	FrozenQuotaAfter    float64
	HistoryQuotaAfter   float64
}

func queryAffiliateTransferSnapshot(ctx context.Context, client affiliateQueryExecer, userID int64) (*affiliateTransferSnapshot, error) {
	rows, err := client.QueryContext(ctx, `
SELECT u.balance::double precision,
       ua.aff_quota::double precision,
       ua.aff_frozen_quota::double precision,
       ua.aff_history_quota::double precision
FROM users u
JOIN user_affiliates ua ON ua.user_id = u.id
WHERE u.id = $1
LIMIT 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("query affiliate transfer snapshot: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrUserNotFound
	}

	var snapshot affiliateTransferSnapshot
	if err := rows.Scan(
		&snapshot.BalanceAfter,
		&snapshot.AvailableQuotaAfter,
		&snapshot.FrozenQuotaAfter,
		&snapshot.HistoryQuotaAfter,
	); err != nil {
		return nil, err
	}
	return &snapshot, rows.Err()
}

func nullableFloat64Ptr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}

func nullableInt64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func generateAffiliateCode() (string, error) {
	buf := make([]byte, affiliateCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate affiliate code: %w", err)
	}
	for i := range buf {
		buf[i] = affiliateCodeCharset[int(buf[i])%len(affiliateCodeCharset)]
	}
	return string(buf), nil
}

func isAffiliateUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return string(pqErr.Code) == "23505"
	}
	return false
}

// UpdateUserAffCode 改写用户的邀请码（自定义专属邀请码）。
// 唯一性冲突返回 ErrAffiliateCodeTaken。
func (r *affiliateRepository) UpdateUserAffCode(ctx context.Context, userID int64, newCode string) error {
	if userID <= 0 {
		return service.ErrUserNotFound
	}
	code := strings.ToUpper(strings.TrimSpace(newCode))
	if code == "" {
		return service.ErrAffiliateCodeInvalid
	}

	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_code = $1,
    aff_code_custom = true,
    updated_at = NOW()
WHERE user_id = $2`, code, userID)
		if err != nil {
			if isAffiliateUniqueViolation(err) {
				return service.ErrAffiliateCodeTaken
			}
			return fmt.Errorf("update aff_code: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return service.ErrUserNotFound
		}
		return nil
	})
}

// ResetUserAffCode 把 aff_code 还原为系统随机码，并清除 aff_code_custom 标记。
func (r *affiliateRepository) ResetUserAffCode(ctx context.Context, userID int64) (string, error) {
	if userID <= 0 {
		return "", service.ErrUserNotFound
	}
	var newCode string
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		for i := 0; i < affiliateCodeMaxAttempts; i++ {
			candidate, codeErr := generateAffiliateCode()
			if codeErr != nil {
				return codeErr
			}
			res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_code = $1,
    aff_code_custom = false, aff_freeze_hours = NULL,
    updated_at = NOW()
WHERE user_id = $2`, candidate, userID)
			if err != nil {
				if isAffiliateUniqueViolation(err) {
					continue
				}
				return fmt.Errorf("reset aff_code: %w", err)
			}
			affected, _ := res.RowsAffected()
			if affected == 0 {
				return service.ErrUserNotFound
			}
			newCode = candidate
			return nil
		}
		return fmt.Errorf("reset aff_code: exhausted attempts")
	})
	if err != nil {
		return "", err
	}
	return newCode, nil
}

// SetUserRebateRate 设置或清除用户专属返利比例。ratePercent==nil 表示清除（沿用全局）。
func (r *affiliateRepository) SetUserRebateRate(ctx context.Context, userID int64, ratePercent *float64) error {
	if userID <= 0 {
		return service.ErrUserNotFound
	}
	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		// nullableArg lets us use a single UPDATE for both "set value" and
		// "clear" cases — database/sql converts nil interface{} to SQL NULL.
		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_rebate_rate_percent = $1,
    updated_at = NOW()
WHERE user_id = $2`, nullableArg(ratePercent), userID)
		if err != nil {
			return fmt.Errorf("set aff_rebate_rate_percent: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return service.ErrUserNotFound
		}
		return nil
	})
}

func (r *affiliateRepository) UpdateUserSettings(ctx context.Context, userID int64, update service.AffiliateUserSettingsUpdate) error {
	if userID <= 0 {
		return service.ErrUserNotFound
	}
	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		if update.AffCode != nil {
			res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_code = $1,
    aff_code_custom = true,
    updated_at = NOW()
WHERE user_id = $2`, *update.AffCode, userID)
			if err != nil {
				if isAffiliateUniqueViolation(err) {
					return service.ErrAffiliateCodeTaken
				}
				return fmt.Errorf("update aff_code: %w", err)
			}
			affected, _ := res.RowsAffected()
			if affected == 0 {
				return service.ErrUserNotFound
			}
		}
		if update.UpdateFreeze {
			if _, err := txClient.ExecContext(txCtx, "UPDATE user_affiliates SET aff_freeze_hours=$1,updated_at=NOW() WHERE user_id=$2", update.FreezeHours, userID); err != nil {
				return err
			}
		}
		if update.UpdateRebateRate {
			res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_rebate_rate_percent = $1,
    updated_at = NOW()
WHERE user_id = $2`, nullableArg(update.RebateRatePercent), userID)
			if err != nil {
				return fmt.Errorf("set aff_rebate_rate_percent: %w", err)
			}
			affected, _ := res.RowsAffected()
			if affected == 0 {
				return service.ErrUserNotFound
			}
		}
		return nil
	})
}

// BatchSetUserRebateRate 批量为多个用户设置专属比例（nil 清除）。
func (r *affiliateRepository) BatchSetUserRebateRate(ctx context.Context, userIDs []int64, ratePercent *float64) error {
	cleaned := service.NormalizeAffiliateUserIDs(userIDs)
	if len(cleaned) == 0 {
		return nil
	}
	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		for _, uid := range cleaned {
			if _, err := ensureUserAffiliateWithClient(txCtx, txClient, uid); err != nil {
				return err
			}
		}
		_, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_rebate_rate_percent = $1,
    updated_at = NOW()
WHERE user_id = ANY($2)`, nullableArg(ratePercent), pq.Array(cleaned))
		if err != nil {
			return fmt.Errorf("batch set aff_rebate_rate_percent: %w", err)
		}
		return nil
	})
}

// nullableArg unwraps a *float64 into an interface{} suitable for SQL parameter
// binding: nil pointer → SQL NULL, non-nil → the float value.
func nullableArg(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableInt64Arg(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

// ListUsersWithCustomSettings 列出有专属配置（自定义码或专属比例）的用户。
//
// 单一查询同时处理"无搜索"与"按邮箱/用户名模糊搜索"：
// 空 search 时拼接出的 LIKE 模式为 "%%"，匹配所有行；非空时按 ILIKE 子串匹配。
// 这避免了为两种情况维护两份 SQL 模板。
func (r *affiliateRepository) ListUsersWithCustomSettings(ctx context.Context, filter service.AffiliateAdminFilter) ([]service.AffiliateAdminEntry, int64, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	likePattern := "%" + strings.TrimSpace(filter.Search) + "%"

	const baseFrom = `
FROM user_affiliates ua
JOIN users u ON u.id = ua.user_id
WHERE (ua.aff_code_custom = true OR ua.aff_rebate_rate_percent IS NOT NULL OR ua.aff_freeze_hours IS NOT NULL)
  AND u.deleted_at IS NULL
  AND (u.email ILIKE $1 OR u.username ILIKE $1)`

	client := clientFromContext(ctx, r.client)

	total, err := scanInt64(ctx, client, "SELECT COUNT(*)"+baseFrom, likePattern)
	if err != nil {
		return nil, 0, fmt.Errorf("count affiliate admin entries: %w", err)
	}

	listQuery := `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.aff_code,
       ua.aff_code_custom,
       ua.aff_rebate_rate_percent, ua.aff_freeze_hours,
       ua.aff_count` + baseFrom + `
ORDER BY ua.updated_at DESC
LIMIT $2 OFFSET $3`

	rows, err := client.QueryContext(ctx, listQuery, likePattern, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list affiliate admin entries: %w", err)
	}
	defer func() { _ = rows.Close() }()

	entries := make([]service.AffiliateAdminEntry, 0)
	for rows.Next() {
		var e service.AffiliateAdminEntry
		var rebate sql.NullFloat64
		if err := rows.Scan(&e.UserID, &e.Email, &e.Username, &e.AffCode,
			&e.AffCodeCustom, &rebate, &e.AffFreezeHours, &e.AffCount); err != nil {
			return nil, 0, err
		}
		if rebate.Valid {
			v := rebate.Float64
			e.AffRebateRatePercent = &v
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

// scanInt64 runs a query expected to return a single int64 column (e.g. COUNT).
func scanInt64(ctx context.Context, client affiliateQueryExecer, query string, args ...any) (int64, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, nil
	}
	var v int64
	if err := rows.Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

func checkAffiliateMinimum(ctx context.Context, client *dbent.Client, amount float64) error {
	var below bool
	err := scanSingleRow(ctx, client, `SELECT $1::numeric < COALESCE((SELECT NULLIF(value,'')::numeric FROM settings WHERE key=$2),0)`, []any{amount, service.SettingKeyAffiliateMinimumTransfer}, &below)
	if err != nil {
		return err
	}
	if below {
		return service.ErrAffiliateMinimumTransfer
	}
	return nil
}
