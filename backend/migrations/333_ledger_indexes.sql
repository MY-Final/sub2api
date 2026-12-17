CREATE INDEX IF NOT EXISTS wallet_ledger_created_idx
    ON wallet_ledger (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS wallet_ledger_operation_created_idx
    ON wallet_ledger (operation, created_at DESC);

CREATE INDEX IF NOT EXISTS wallet_usage_user_created_idx
    ON wallet_usage (user_id, created_at);

CREATE INDEX IF NOT EXISTS daily_checkins_date_idx
    ON daily_checkins (checkin_date);
