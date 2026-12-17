CREATE TABLE IF NOT EXISTS refund_batches (
    id BIGSERIAL PRIMARY KEY,
    operator_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT NOT NULL,
    mode VARCHAR(16) NOT NULL DEFAULT 'cash',
    status VARCHAR(16) NOT NULL DEFAULT 'pending',
    idempotency_key VARCHAR(128) NOT NULL,
    total_count INTEGER NOT NULL DEFAULT 0,
    processed_count INTEGER NOT NULL DEFAULT 0,
    succeeded_count INTEGER NOT NULL DEFAULT 0,
    failed_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT NOT NULL DEFAULT '',
    lease_owner VARCHAR(128) NOT NULL DEFAULT '',
    lease_expires_at TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT refund_batches_operator_idempotency_unique
        UNIQUE (operator_id, idempotency_key),
    CONSTRAINT refund_batches_mode_check CHECK (mode = 'cash'),
    CONSTRAINT refund_batches_status_check
        CHECK (status IN ('pending', 'running', 'succeeded', 'failed')),
    CONSTRAINT refund_batches_counts_check
        CHECK (
            total_count BETWEEN 1 AND 200
            AND processed_count >= 0
            AND succeeded_count >= 0
            AND failed_count >= 0
            AND processed_count <= total_count
            AND succeeded_count <= processed_count
            AND failed_count <= processed_count
            AND succeeded_count + failed_count = processed_count
        ),
    CONSTRAINT refund_batches_reason_check
        CHECK (char_length(btrim(reason)) > 0 AND char_length(reason) <= 500)
);

CREATE INDEX IF NOT EXISTS idx_refund_batches_created
    ON refund_batches(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_refund_batches_claim
    ON refund_batches(status, lease_expires_at, id)
    WHERE status IN ('pending', 'running');

CREATE TABLE IF NOT EXISTS refund_batch_items (
    id BIGSERIAL PRIMARY KEY,
    batch_id BIGINT NOT NULL REFERENCES refund_batches(id) ON DELETE CASCADE,
    sequence_no INTEGER NOT NULL,
    source_type VARCHAR(32) NOT NULL,
    source_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL DEFAULT 0,
    user_email VARCHAR(255) NOT NULL DEFAULT '',
    user_username VARCHAR(100) NOT NULL DEFAULT '',
    reference VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    refund_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    paid_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    bonus_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    subscription_days INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(16) NOT NULL DEFAULT 'pending',
    error_code VARCHAR(64) NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    refund_record_id BIGINT REFERENCES refund_records(id) ON DELETE SET NULL,
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT refund_batch_items_sequence_unique UNIQUE (batch_id, sequence_no),
    CONSTRAINT refund_batch_items_source_unique UNIQUE (batch_id, source_type, source_id),
    CONSTRAINT refund_batch_items_sequence_check CHECK (sequence_no BETWEEN 1 AND 200),
    CONSTRAINT refund_batch_items_source_type_check
        CHECK (source_type IN ('payment_order', 'manual_credit')),
    CONSTRAINT refund_batch_items_status_check
        CHECK (status IN ('pending', 'succeeded', 'failed')),
    CONSTRAINT refund_batch_items_amounts_check
        CHECK (
            refund_amount >= 0
            AND paid_amount >= 0
            AND bonus_amount >= 0
            AND subscription_days >= 0
        )
);

CREATE INDEX IF NOT EXISTS idx_refund_batch_items_batch_sequence
    ON refund_batch_items(batch_id, sequence_no);
CREATE INDEX IF NOT EXISTS idx_refund_batch_items_unfinished
    ON refund_batch_items(batch_id, status)
    WHERE status <> 'succeeded';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'refund_records_batch_id_fkey'
    ) THEN
        ALTER TABLE refund_records
            ADD CONSTRAINT refund_records_batch_id_fkey
            FOREIGN KEY (batch_id) REFERENCES refund_batches(id)
            ON DELETE SET NULL;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'refund_records_batch_item_id_fkey'
    ) THEN
        ALTER TABLE refund_records
            ADD CONSTRAINT refund_records_batch_item_id_fkey
            FOREIGN KEY (batch_item_id) REFERENCES refund_batch_items(id)
            ON DELETE SET NULL;
    END IF;
END
$$;
