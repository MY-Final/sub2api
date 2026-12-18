ALTER TABLE user_affiliates ADD COLUMN IF NOT EXISTS aff_freeze_hours INTEGER CHECK (aff_freeze_hours BETWEEN 0 AND 720);
ALTER TABLE user_affiliate_ledger
    ADD COLUMN IF NOT EXISTS scheduled_thaw_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS thawed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS debt_offset_amount DECIMAL(20,8) NOT NULL DEFAULT 0;

UPDATE user_affiliate_ledger SET scheduled_thaw_at = frozen_until
WHERE frozen_until IS NOT NULL AND scheduled_thaw_at IS NULL;

UPDATE user_affiliate_ledger a SET debt_offset_amount = d.total
FROM (SELECT rebate_id, SUM(amount) AS total FROM user_affiliate_ledger
      WHERE action = 'debt_offset' GROUP BY rebate_id) d
WHERE a.action = 'accrue' AND a.rebate_id = d.rebate_id;

CREATE INDEX IF NOT EXISTS idx_affiliate_due ON user_affiliate_ledger (frozen_until, user_id)
    WHERE frozen_until IS NOT NULL AND action = 'accrue';
