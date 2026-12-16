CREATE TABLE IF NOT EXISTS manual_credits (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    paid_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    bonus_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    reason TEXT NOT NULL,
    reference VARCHAR(128) NOT NULL DEFAULT '',
    remark VARCHAR(500) NOT NULL DEFAULT '',
    idempotency_key VARCHAR(128) NOT NULL,
    operator_id BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT manual_credits_amounts_check
        CHECK (paid_amount >= 0 AND bonus_amount >= 0 AND paid_amount + bonus_amount > 0),
    CONSTRAINT manual_credits_reason_check
        CHECK (char_length(btrim(reason)) > 0 AND char_length(reason) <= 500),
    CONSTRAINT manual_credits_operator_idempotency_unique
        UNIQUE (operator_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_manual_credits_user_created
    ON manual_credits(user_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_manual_credits_operator_created
    ON manual_credits(operator_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_manual_credits_created
    ON manual_credits(created_at DESC, id DESC);
