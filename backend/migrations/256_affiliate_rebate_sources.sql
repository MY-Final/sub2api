-- 按来源记录每笔返利的基数、费率、金额与冲正状态，并提供来源幂等键。
CREATE TABLE IF NOT EXISTS affiliate_rebates (
    id BIGSERIAL PRIMARY KEY,
    inviter_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invitee_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    source_type VARCHAR(32) NOT NULL,
    source_id BIGINT NULL,
    source_key VARCHAR(160) NOT NULL,
    base_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    rate_percent DECIMAL(10,4) NOT NULL DEFAULT 0,
    rebate_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    reversed_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    status VARCHAR(16) NOT NULL DEFAULT 'active',
    reversed_at TIMESTAMPTZ NULL,
    reversed_by BIGINT NULL,
    reverse_reason TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT affiliate_rebates_source_key_uniq UNIQUE (source_key),
    CONSTRAINT affiliate_rebates_reversed_range CHECK (reversed_amount >= 0 AND reversed_amount <= rebate_amount),
    CONSTRAINT affiliate_rebates_status_check CHECK (status IN ('active', 'reversed'))
);

CREATE INDEX IF NOT EXISTS idx_affiliate_rebates_inviter_created
    ON affiliate_rebates(inviter_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_affiliate_rebates_invitee
    ON affiliate_rebates(invitee_id);
CREATE INDEX IF NOT EXISTS idx_affiliate_rebates_source_type
    ON affiliate_rebates(source_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_affiliate_rebates_status
    ON affiliate_rebates(status);

COMMENT ON TABLE affiliate_rebates IS '按来源记录的邀请返利明细：一行对应一笔可冲正的返利来源';
COMMENT ON COLUMN affiliate_rebates.source_type IS 'topup|redeem|admin_credit';
COMMENT ON COLUMN affiliate_rebates.source_key IS '来源幂等键：topup:{order_id}、redeem:{redeem_code_id}、admin_credit:{redeem_code_id}';
COMMENT ON COLUMN affiliate_rebates.rate_percent IS '入账时生效的返利比例（0-100）';
COMMENT ON COLUMN affiliate_rebates.reversed_amount IS '累计已冲正金额';

ALTER TABLE user_affiliate_ledger
    ADD COLUMN IF NOT EXISTS rebate_id BIGINT NULL REFERENCES affiliate_rebates(id) ON DELETE SET NULL;

ALTER TABLE user_affiliate_ledger
    ADD COLUMN IF NOT EXISTS reversed_amount DECIMAL(20,8) NOT NULL DEFAULT 0;

COMMENT ON COLUMN user_affiliate_ledger.rebate_id IS '关联的返利来源记录';
COMMENT ON COLUMN user_affiliate_ledger.reversed_amount IS '冻结流水已被冲正的金额，解冻时只解冻剩余部分';

CREATE INDEX IF NOT EXISTS idx_user_affiliate_ledger_rebate_id
    ON user_affiliate_ledger(rebate_id)
    WHERE rebate_id IS NOT NULL;

ALTER TABLE user_affiliates
    ADD COLUMN IF NOT EXISTS aff_debt_quota DECIMAL(20,8) NOT NULL DEFAULT 0;

COMMENT ON COLUMN user_affiliates.aff_debt_quota IS '冲正后未能扣回的返利欠款，由后续返利优先抵扣';
