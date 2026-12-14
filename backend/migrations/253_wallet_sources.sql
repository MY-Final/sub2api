ALTER TABLE users
    ADD COLUMN bonus_balance DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN frozen_bonus_balance DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN total_paid_recharged DECIMAL(20,8) NOT NULL DEFAULT 0;

ALTER TABLE users
    ADD COLUMN paid_balance DECIMAL(20,8) GENERATED ALWAYS AS (balance - bonus_balance) STORED,
    ADD COLUMN frozen_paid_balance DECIMAL(20,8) GENERATED ALWAYS AS (frozen_balance - frozen_bonus_balance) STORED,
    ADD CONSTRAINT wallet_frozen_sources CHECK (frozen_bonus_balance BETWEEN 0 AND frozen_balance),
    ADD CONSTRAINT wallet_paid_recharges CHECK (total_paid_recharged >= 0);

ALTER TABLE redeem_codes ADD COLUMN bonus_amount DECIMAL(20,8) NOT NULL DEFAULT 0;
UPDATE redeem_codes AS code SET bonus_amount = orders.bonus_amount
FROM payment_orders AS orders
WHERE code.code = orders.recharge_code AND code.type = 'balance'
  AND orders.order_type = 'balance' AND orders.bonus_amount > 0 AND orders.bonus_amount <= code.value;
ALTER TABLE redeem_codes ADD CONSTRAINT redeem_bonus_range CHECK (
    type <> 'balance' OR bonus_amount BETWEEN 0 AND GREATEST(value, 0)
);

CREATE TABLE wallet_holds (
    batch_id TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    api_key_id BIGINT NOT NULL,
    amount DECIMAL(20,8) NOT NULL CHECK (amount > 0),
    bonus DECIMAL(20,8) NOT NULL CHECK (bonus BETWEEN 0 AND amount)
);

WITH claims AS (
    SELECT request_id, api_key_id FROM usage_billing_dedup WHERE request_id LIKE 'batch_image_%'
    UNION ALL
    SELECT request_id, api_key_id FROM usage_billing_dedup_archive WHERE request_id LIKE 'batch_image_%'
)
INSERT INTO wallet_holds (batch_id, user_id, api_key_id, amount, bonus)
SELECT batch_id, user_id, api_key_id, COALESCE(hold_amount, estimated_cost), 0
FROM batch_image_jobs AS job
WHERE COALESCE(hold_amount, estimated_cost) > 0
  AND EXISTS (SELECT 1 FROM claims WHERE api_key_id = job.api_key_id AND request_id = 'batch_image_hold:' || job.batch_id)
  AND NOT EXISTS (SELECT 1 FROM claims WHERE api_key_id = job.api_key_id AND request_id IN ('batch_image_capture:' || job.batch_id, 'batch_image_release:' || job.batch_id));

CREATE TABLE wallet_usage (
    api_key_id BIGINT NOT NULL,
    request_id TEXT NOT NULL,
    user_id BIGINT NOT NULL,
    paid_cost DECIMAL(20,8) NOT NULL CHECK (paid_cost >= 0),
    bonus_cost DECIMAL(20,8) NOT NULL CHECK (bonus_cost >= 0),
    transaction_id BIGINT NOT NULL DEFAULT txid_current(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (api_key_id, request_id)
);
CREATE INDEX wallet_usage_created_idx ON wallet_usage (created_at);

CREATE TABLE wallet_ledger (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    transaction_id BIGINT NOT NULL DEFAULT txid_current(),
    operation TEXT NOT NULL,
    reference TEXT,
    operator_id BIGINT,
    reason TEXT,
    paid_delta DECIMAL(20,8) NOT NULL,
    bonus_delta DECIMAL(20,8) NOT NULL,
    paid_after DECIMAL(20,8) NOT NULL,
    bonus_after DECIMAL(20,8) NOT NULL,
    frozen_paid_after DECIMAL(20,8) NOT NULL,
    frozen_bonus_after DECIMAL(20,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX wallet_ledger_user_idx ON wallet_ledger (user_id, id DESC);

CREATE FUNCTION record_wallet_change() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    paid_change NUMERIC := NEW.paid_balance - COALESCE(OLD.paid_balance, 0);
    bonus_change NUMERIC := NEW.bonus_balance - COALESCE(OLD.bonus_balance, 0);
    frozen_change NUMERIC := NEW.frozen_balance - COALESCE(OLD.frozen_balance, 0);
BEGIN
    IF paid_change = 0 AND bonus_change = 0 AND frozen_change = 0
       AND NEW.frozen_bonus_balance = COALESCE(OLD.frozen_bonus_balance, 0) THEN
        RETURN NULL;
    END IF;
    INSERT INTO wallet_ledger (user_id, operation, reference, operator_id, reason, paid_delta, bonus_delta,
        paid_after, bonus_after, frozen_paid_after, frozen_bonus_after)
    VALUES (NEW.id, COALESCE(NULLIF(current_setting('wallet.operation', true), ''), CASE
        WHEN TG_OP = 'INSERT' THEN 'initial'
        WHEN frozen_change > 0 THEN 'reserve'
        WHEN frozen_change < 0 THEN 'settle'
        WHEN paid_change + bonus_change < 0 THEN 'debit'
        WHEN paid_change = 0 THEN 'bonus'
        ELSE 'credit' END),
        NULLIF(current_setting('wallet.reference', true), ''),
        NULLIF(current_setting('wallet.operator_id', true), '')::BIGINT,
        NULLIF(current_setting('wallet.reason', true), ''),
        paid_change, bonus_change, NEW.paid_balance, NEW.bonus_balance, NEW.frozen_paid_balance, NEW.frozen_bonus_balance);
    RETURN NULL;
END;
$$;
CREATE TRIGGER wallet_ledger_changes AFTER INSERT OR UPDATE OF balance, bonus_balance, frozen_balance, frozen_bonus_balance
    ON users FOR EACH ROW EXECUTE FUNCTION record_wallet_change();
