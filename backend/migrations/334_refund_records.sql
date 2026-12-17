CREATE TABLE IF NOT EXISTS refund_records (
    id BIGSERIAL PRIMARY KEY,
    source_type VARCHAR(32) NOT NULL,
    source_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id),
    operator_id BIGINT NOT NULL REFERENCES users(id),
    batch_id BIGINT,
    batch_item_id BIGINT,
    refund_amount DECIMAL(20,8) NOT NULL,
    paid_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    bonus_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    subscription_days INTEGER NOT NULL DEFAULT 0,
    currency VARCHAR(16) NOT NULL DEFAULT 'USD',
    reason TEXT NOT NULL,
    external_refund_completed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT refund_records_source_unique UNIQUE (source_type, source_id),
    CONSTRAINT refund_records_source_type_check
        CHECK (source_type IN ('payment_order', 'manual_credit')),
    CONSTRAINT refund_records_amount_check
        CHECK (
            refund_amount > 0
            AND paid_amount >= 0
            AND bonus_amount >= 0
            AND subscription_days >= 0
            AND paid_amount + bonus_amount <= refund_amount
            AND (
                paid_amount + bonus_amount = refund_amount
                OR subscription_days > 0
            )
        ),
    CONSTRAINT refund_records_reason_check
        CHECK (char_length(btrim(reason)) > 0 AND char_length(reason) <= 500),
    CONSTRAINT refund_records_external_confirmation_check
        CHECK (external_refund_completed)
);

CREATE INDEX IF NOT EXISTS idx_refund_records_user_created
    ON refund_records(user_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_refund_records_operator_created
    ON refund_records(operator_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_refund_records_created
    ON refund_records(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_refund_records_batch
    ON refund_records(batch_id, id)
    WHERE batch_id IS NOT NULL;
