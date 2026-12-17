ALTER TABLE refund_batches
    ADD COLUMN IF NOT EXISTS idempotency_scope VARCHAR(32) NOT NULL DEFAULT 'create';

ALTER TABLE refund_batches
    DROP CONSTRAINT IF EXISTS refund_batches_operator_idempotency_unique;

CREATE UNIQUE INDEX IF NOT EXISTS refund_batches_operator_scope_idempotency_unique
    ON refund_batches(operator_id, idempotency_scope, idempotency_key);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'refund_batches_idempotency_scope_check'
    ) THEN
        ALTER TABLE refund_batches
            ADD CONSTRAINT refund_batches_idempotency_scope_check
            CHECK (idempotency_scope IN ('create', 'retry'));
    END IF;
END
$$;
