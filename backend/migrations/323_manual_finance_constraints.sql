DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'manual_credits_idempotency_key_check'
          AND conrelid = 'manual_credits'::regclass
    ) THEN
        ALTER TABLE manual_credits
            ADD CONSTRAINT manual_credits_idempotency_key_check
            CHECK (char_length(idempotency_key) BETWEEN 1 AND 128);
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'financial_operations_reversal_id_fkey'
          AND conrelid = 'financial_operations'::regclass
    ) THEN
        ALTER TABLE financial_operations
            ADD CONSTRAINT financial_operations_reversal_id_fkey
            FOREIGN KEY (reversal_id) REFERENCES manual_credit_reversals(id);
    END IF;
END
$$;

CREATE OR REPLACE FUNCTION prevent_manual_finance_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'manual finance records are append-only';
END;
$$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_manual_credits_append_only'
          AND tgrelid = 'manual_credits'::regclass
    ) THEN
        CREATE TRIGGER trg_manual_credits_append_only
            BEFORE UPDATE OR DELETE ON manual_credits
            FOR EACH ROW EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_financial_operations_append_only'
          AND tgrelid = 'financial_operations'::regclass
    ) THEN
        CREATE TRIGGER trg_financial_operations_append_only
            BEFORE UPDATE OR DELETE ON financial_operations
            FOR EACH ROW EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_manual_credit_reversals_append_only'
          AND tgrelid = 'manual_credit_reversals'::regclass
    ) THEN
        CREATE TRIGGER trg_manual_credit_reversals_append_only
            BEFORE UPDATE OR DELETE ON manual_credit_reversals
            FOR EACH ROW EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_manual_credits_no_truncate'
          AND tgrelid = 'manual_credits'::regclass
    ) THEN
        CREATE TRIGGER trg_manual_credits_no_truncate
            BEFORE TRUNCATE ON manual_credits
            FOR EACH STATEMENT EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_financial_operations_no_truncate'
          AND tgrelid = 'financial_operations'::regclass
    ) THEN
        CREATE TRIGGER trg_financial_operations_no_truncate
            BEFORE TRUNCATE ON financial_operations
            FOR EACH STATEMENT EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_manual_credit_reversals_no_truncate'
          AND tgrelid = 'manual_credit_reversals'::regclass
    ) THEN
        CREATE TRIGGER trg_manual_credit_reversals_no_truncate
            BEFORE TRUNCATE ON manual_credit_reversals
            FOR EACH STATEMENT EXECUTE FUNCTION prevent_manual_finance_mutation();
    END IF;
END
$$;
