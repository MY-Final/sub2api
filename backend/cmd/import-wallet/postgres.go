package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
)

func importWallets(ctx context.Context, dsn string, wallets []wallet, unit decimal.Decimal, apply bool) error {
	if strings.TrimSpace(dsn) == "" {
		return errors.New("请设置 WALLET_IMPORT_DSN")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	options := &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	if apply {
		options = &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	}
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if apply {
		_, err = tx.ExecContext(ctx, `
			SELECT pg_advisory_xact_lock(hashtext('new_api_wallet_imports'));
			SET LOCAL wallet.operation = 'import';
			CREATE TABLE IF NOT EXISTS new_api_wallet_imports (
				old_user_id BIGINT PRIMARY KEY,
				new_user_id BIGINT NOT NULL UNIQUE,
				quota BIGINT NOT NULL,
				bonus_quota BIGINT NOT NULL,
				quota_per_unit NUMERIC NOT NULL,
				imported_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			)`)
		if err != nil {
			return err
		}
	}
	var hasHistory bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass('new_api_wallet_imports') IS NOT NULL`).Scan(&hasHistory); err != nil {
		return err
	}
	for index := range wallets {
		item := &wallets[index]
		item.alreadyApplied, err = reconcile(ctx, tx, *item, unit, hasHistory, apply)
		if err != nil {
			return fmt.Errorf("旧用户 %d → 新用户 %d：%w", item.oldID, item.newID, err)
		}
	}
	return tx.Commit()
}

func reconcile(ctx context.Context, tx *sql.Tx, item wallet, unit decimal.Decimal, hasHistory, apply bool) (bool, error) {
	if hasHistory {
		var identical bool
		err := tx.QueryRowContext(ctx, `
			SELECT old_user_id = $1 AND new_user_id = $2 AND quota = $3 AND bonus_quota = $4 AND quota_per_unit = $5
			FROM new_api_wallet_imports WHERE old_user_id = $1 OR new_user_id = $2`,
			item.oldID, item.newID, item.quota, item.bonusQuota, unit).Scan(&identical)
		switch {
		case identical:
			return true, nil
		case err == nil:
			return false, errors.New("用户映射、额度或换算率与已有导入记录冲突")
		case !errors.Is(err, sql.ErrNoRows):
			return false, err
		}
	}
	const available = ` WHERE id = $1 AND deleted_at IS NULL AND balance = 0 AND bonus_balance = 0 AND paid_balance = 0 AND frozen_balance = 0`
	var result *sql.Row
	if apply {
		if _, err := tx.ExecContext(ctx, `SELECT set_config('wallet.reference', $1, true)`, fmt.Sprintf("new-api:%d", item.oldID)); err != nil {
			return false, err
		}
		result = tx.QueryRowContext(ctx, `UPDATE users SET balance = $2, bonus_balance = $3, updated_at = NOW()`+available+`
			RETURNING balance = $2 AND bonus_balance = $3 AND paid_balance = $4`,
			item.newID, item.balance, item.bonus, item.balance.Sub(item.bonus))
	} else {
		result = tx.QueryRowContext(ctx, `SELECT true FROM users`+available, item.newID)
	}
	var verified bool
	if err := result.Scan(&verified); errors.Is(err, sql.ErrNoRows) {
		return false, errors.New("目标用户不存在、已删除、已有余额或存在冻结金额")
	} else if err != nil {
		return false, err
	}
	if !verified {
		return false, errors.New("写入后的余额与换算结果不符")
	}
	if !apply {
		return false, nil
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO new_api_wallet_imports (old_user_id, new_user_id, quota, bonus_quota, quota_per_unit)
		VALUES ($1, $2, $3, $4, $5)`, item.oldID, item.newID, item.quota, item.bonusQuota, unit)
	return false, err
}
