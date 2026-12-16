CREATE TABLE IF NOT EXISTS invite_codes (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    campaign_tag VARCHAR(50) NOT NULL DEFAULT '',
    remark VARCHAR(500) NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    max_claims BIGINT NOT NULL DEFAULT 0,
    claimed_count BIGINT NOT NULL DEFAULT 0,
    starts_at TIMESTAMPTZ NULL,
    ends_at TIMESTAMPTZ NULL,
    invitee_bonus_reward DECIMAL(20,8) NOT NULL DEFAULT 0,
    inviter_bonus_reward DECIMAL(20,8) NOT NULL DEFAULT 0,
    inviter_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_by BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT invite_codes_code_unique UNIQUE (code),
    CONSTRAINT invite_codes_code_format_check
        CHECK (code ~ '^[a-z0-9][a-z0-9_-]{2,63}$'),
    CONSTRAINT invite_codes_name_check
        CHECK (char_length(btrim(name)) > 0 AND char_length(name) <= 100),
    CONSTRAINT invite_codes_campaign_tag_check
        CHECK (char_length(campaign_tag) <= 50),
    CONSTRAINT invite_codes_remark_check
        CHECK (char_length(remark) <= 500),
    CONSTRAINT invite_codes_max_claims_check
        CHECK (max_claims >= 0 AND max_claims <= 1000000000),
    CONSTRAINT invite_codes_claimed_count_check
        CHECK (claimed_count >= 0),
    CONSTRAINT invite_codes_claim_limit_check
        CHECK (max_claims = 0 OR claimed_count <= max_claims),
    CONSTRAINT invite_codes_rewards_check
        CHECK (invitee_bonus_reward >= 0 AND inviter_bonus_reward >= 0),
    CONSTRAINT invite_codes_time_window_check
        CHECK (starts_at IS NULL OR ends_at IS NULL OR starts_at < ends_at)
);

CREATE INDEX IF NOT EXISTS idx_invite_codes_enabled
    ON invite_codes(enabled);
CREATE INDEX IF NOT EXISTS idx_invite_codes_campaign_tag
    ON invite_codes(campaign_tag);
CREATE INDEX IF NOT EXISTS idx_invite_codes_created_at
    ON invite_codes(created_at DESC, id DESC);

INSERT INTO settings (key, value, updated_at)
VALUES ('registration_invite_code_enabled', 'false', NOW())
ON CONFLICT (key) DO NOTHING;

INSERT INTO settings (key, value, updated_at)
VALUES ('registration_invite_code_required', 'false', NOW())
ON CONFLICT (key) DO NOTHING;
