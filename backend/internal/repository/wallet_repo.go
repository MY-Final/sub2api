package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

func (r *userRepository) ChargeUsage(ctx context.Context, charge *service.UsageBillingCommand) error {
	charge.Normalize()
	if charge.RequestID == "" {
		return service.ErrUsageBillingRequestIDRequired
	}
	if charge.BalanceCost <= 0 {
		return nil
	}
	_, err := deductWalletUsage(ctx, clientFromContext(ctx, r.client), charge.UserID, usageBillingAmount(charge.BalanceCost), []*service.UsageBillingCommand{charge})
	return err
}

func validWalletAmounts(amount, bonus float64) bool {
	return amount >= 0 && !math.IsInf(amount, 0) && bonus >= 0 && bonus <= amount &&
		decimal.NewFromFloat(amount).Exponent() >= -8 && decimal.NewFromFloat(bonus).Exponent() >= -8
}

func (r *userRepository) CreditWallet(ctx context.Context, id int64, amount, bonus float64) error {
	return r.creditWallet(ctx, id, amount, bonus, true)
}

func (r *userRepository) RestoreRefundWallet(ctx context.Context, id int64, amount, bonus float64) error {
	return r.creditWallet(ctx, id, amount, bonus, false)
}

func (r *userRepository) creditWallet(ctx context.Context, id int64, amount, bonus float64, recharge bool) error {
	if !validWalletAmounts(amount, bonus) {
		return errors.New("invalid wallet allocation")
	}
	update := clientFromContext(ctx, r.client).User.UpdateOneID(id).AddBalance(amount).AddBonusBalance(bonus)
	if recharge {
		paid := decimal.NewFromFloat(amount).Sub(decimal.NewFromFloat(bonus))
		update.AddTotalRecharged(amount).AddTotalPaidRecharged(paid.InexactFloat64())
	}
	return translatePersistenceError(update.Exec(ctx), service.ErrUserNotFound, nil)
}

func (r *userRepository) DeductRefundWallet(ctx context.Context, id int64, amount, bonus float64) (float64, float64, error) {
	if !validWalletAmounts(amount, bonus) {
		return 0, 0, errors.New("invalid refund allocation")
	}
	const query = `WITH target AS (
		SELECT id, balance, paid_balance, LEAST(GREATEST(bonus_balance, 0), $3::numeric) AS gift
		FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	), refund AS (
		SELECT id, gift, LEAST($2::numeric, GREATEST(0, balance), GREATEST(0, paid_balance) + gift) AS amount
		FROM target
	)
	UPDATE users u SET balance = u.balance - refund.amount,
		bonus_balance = u.bonus_balance - LEAST(refund.amount, refund.gift), updated_at = NOW()
	FROM refund WHERE u.id = refund.id RETURNING refund.amount, LEAST(refund.amount, refund.gift)`
	var deducted, gift float64
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), query, []any{id, amount, bonus}, &deducted, &gift)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, service.ErrUserNotFound
	}
	return deducted, gift, err
}

func (r *userRepository) AdjustWallet(ctx context.Context, id int64, amount float64, bonus *float64, operation string) (service.BalanceChange, error) {
	const query = `WITH target AS (
		SELECT id, balance, bonus_balance, paid_balance FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	), changes AS (
		SELECT *, CASE $4::text WHEN 'set' THEN $2::numeric - balance WHEN 'subtract' THEN -$2::numeric ELSE $2::numeric END AS delta
		FROM target
	), allocation AS (
		SELECT *, CASE WHEN $3::numeric IS NULL THEN -LEAST(GREATEST(bonus_balance, 0), GREATEST(-delta, 0))
			WHEN $4 = 'set' THEN $3 - bonus_balance WHEN $4 = 'subtract' THEN -$3 ELSE $3 END AS gift
		FROM changes
	)
	UPDATE users u SET balance = a.balance + a.delta, bonus_balance = a.bonus_balance + a.gift,
		total_paid_recharged = u.total_paid_recharged + CASE WHEN $4 = 'add' THEN a.delta - a.gift ELSE 0 END,
		updated_at = NOW()
	FROM allocation a WHERE u.id = a.id AND (a.balance + a.delta >= 0 OR $4 = 'add')
		AND ($4 <> 'subtract' OR $3 IS NULL OR
			(GREATEST(a.bonus_balance, 0) >= -a.gift AND GREATEST(a.paid_balance, 0) >= a.gift - a.delta))
	RETURNING a.balance, u.balance, a.delta, a.gift`
	var change service.BalanceChange
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), query, []any{id, amount, bonus, operation},
		&change.Old, &change.New, &change.Delta, &change.BonusDelta)
	return change, err
}
