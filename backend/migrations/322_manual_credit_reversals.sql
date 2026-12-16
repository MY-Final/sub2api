CREATE TABLE IF NOT EXISTS manual_credit_reversals (
    id BIGSERIAL PRIMARY KEY,
    manual_credit_id BIGINT NOT NULL REFERENCES manual_credits(id),
    operator_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT manual_credit_reversals_manual_credit_unique UNIQUE (manual_credit_id),
    CONSTRAINT manual_credit_reversals_reason_check
        CHECK (char_length(btrim(reason)) > 0 AND char_length(reason) <= 500)
);

CREATE INDEX IF NOT EXISTS idx_manual_credit_reversals_operator
    ON manual_credit_reversals(operator_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_manual_credit_reversals_created
    ON manual_credit_reversals(created_at DESC, id DESC);
