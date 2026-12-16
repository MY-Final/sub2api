CREATE TABLE IF NOT EXISTS financial_operations (
    id BIGSERIAL PRIMARY KEY,
    operation_type VARCHAR(32) NOT NULL,
    operator_id BIGINT NOT NULL REFERENCES users(id),
    target_user_id BIGINT NOT NULL REFERENCES users(id),
    manual_credit_id BIGINT NOT NULL REFERENCES manual_credits(id),
    reversal_id BIGINT,
    paid_delta DECIMAL(20,8) NOT NULL,
    bonus_delta DECIMAL(20,8) NOT NULL,
    paid_before DECIMAL(20,8) NOT NULL,
    bonus_before DECIMAL(20,8) NOT NULL,
    paid_after DECIMAL(20,8) NOT NULL,
    bonus_after DECIMAL(20,8) NOT NULL,
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT financial_operations_type_check
        CHECK (operation_type IN ('manual_credit', 'manual_credit_reversal')),
    CONSTRAINT financial_operations_reason_check
        CHECK (char_length(btrim(reason)) > 0 AND char_length(reason) <= 500),
    CONSTRAINT financial_operations_balances_check
        CHECK (bonus_after >= 0),
    CONSTRAINT financial_operations_direction_check
        CHECK (
            (operation_type = 'manual_credit'
                AND paid_delta >= 0 AND bonus_delta >= 0 AND paid_delta + bonus_delta > 0 AND reversal_id IS NULL)
            OR
            (operation_type = 'manual_credit_reversal'
                AND paid_delta <= 0 AND bonus_delta <= 0 AND paid_delta + bonus_delta < 0 AND reversal_id IS NOT NULL
                AND paid_after >= 0 AND bonus_after >= 0)
        ),
    CONSTRAINT financial_operations_reversal_shape_check
        CHECK (
            (operation_type = 'manual_credit_reversal' AND paid_delta = paid_after - paid_before AND bonus_delta = bonus_after - bonus_before)
            OR
            (operation_type = 'manual_credit' AND paid_delta = paid_after - paid_before AND bonus_delta = bonus_after - bonus_before)
        )
);

CREATE INDEX IF NOT EXISTS idx_financial_operations_manual_credit
    ON financial_operations(manual_credit_id, id);
CREATE INDEX IF NOT EXISTS idx_financial_operations_target_user
    ON financial_operations(target_user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_financial_operations_operator
    ON financial_operations(operator_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_financial_operations_created
    ON financial_operations(created_at DESC, id DESC);
