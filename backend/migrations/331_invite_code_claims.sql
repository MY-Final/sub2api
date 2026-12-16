CREATE TABLE IF NOT EXISTS invite_code_claims (
    id BIGSERIAL PRIMARY KEY,
    invite_code_id BIGINT NOT NULL REFERENCES invite_codes(id) ON DELETE RESTRICT,
    user_id BIGINT NOT NULL REFERENCES users(id),
    inviter_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reward_status VARCHAR(20) NOT NULL DEFAULT 'no_reward',
    failure_reason VARCHAR(500) NOT NULL DEFAULT '',
    invitee_reward_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    inviter_reward_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    source_ip VARCHAR(64) NOT NULL DEFAULT '',
    CONSTRAINT invite_code_claims_user_unique UNIQUE (user_id),
    CONSTRAINT invite_code_claims_reward_status_check
        CHECK (reward_status IN ('credited', 'no_reward')),
    CONSTRAINT invite_code_claims_failure_reason_check
        CHECK (char_length(failure_reason) <= 500),
    CONSTRAINT invite_code_claims_rewards_check
        CHECK (invitee_reward_amount >= 0 AND inviter_reward_amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_invite_code_claims_code_claimed
    ON invite_code_claims(invite_code_id, claimed_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_invite_code_claims_inviter_user_id
    ON invite_code_claims(inviter_user_id);
