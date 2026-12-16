-- 290: 每日用量日报、通知偏好与邮箱绑定提醒
-- PostgreSQL only. Idempotent and forward-only.

CREATE TABLE IF NOT EXISTS user_notification_preferences (
    user_id                 BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    usage_report_disabled   BOOLEAN NOT NULL DEFAULT FALSE,
    email_reminder_policy   VARCHAR(16) NOT NULL DEFAULT 'normal'
                            CHECK (email_reminder_policy IN ('normal', 'snooze', 'off')),
    email_reminder_until    BIGINT NOT NULL DEFAULT 0,
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS daily_usage_reports (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    report_date         DATE NOT NULL,
    window_start        TIMESTAMPTZ NOT NULL,
    window_end          TIMESTAMPTZ NOT NULL,
    request_count       BIGINT NOT NULL DEFAULT 0,
    wallet_cost         DECIMAL(20, 10) NOT NULL DEFAULT 0,
    subscription_usage  DECIMAL(20, 10) NOT NULL DEFAULT 0,
    total_cost          DECIMAL(20, 10) NOT NULL DEFAULT 0,
    total_tokens        BIGINT NOT NULL DEFAULT 0,
    group_breakdown     JSONB NOT NULL DEFAULT '[]'::jsonb,
    stats_version       INT NOT NULL DEFAULT 1,
    status              VARCHAR(16) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'retry', 'sending', 'sent', 'failed', 'cancelled')),
    attempts            INT NOT NULL DEFAULT 0,
    next_attempt_at     TIMESTAMPTZ,
    last_error          VARCHAR(500) NOT NULL DEFAULT '',
    generated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, report_date)
);

CREATE INDEX IF NOT EXISTS idx_daily_usage_reports_status_due
    ON daily_usage_reports (status, next_attempt_at, id);
CREATE INDEX IF NOT EXISTS idx_daily_usage_reports_user_date
    ON daily_usage_reports (user_id, report_date DESC);
CREATE INDEX IF NOT EXISTS idx_daily_usage_reports_report_date
    ON daily_usage_reports (report_date);

CREATE TABLE IF NOT EXISTS daily_usage_report_recipients (
    id              BIGSERIAL PRIMARY KEY,
    report_id       BIGINT NOT NULL REFERENCES daily_usage_reports(id) ON DELETE CASCADE,
    email           VARCHAR(320) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sent', 'failed')),
    attempts        INT NOT NULL DEFAULT 0,
    last_error      VARCHAR(500) NOT NULL DEFAULT '',
    sent_at         TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (report_id, email)
);

CREATE INDEX IF NOT EXISTS idx_daily_usage_report_recipients_report
    ON daily_usage_report_recipients (report_id, id);

CREATE TABLE IF NOT EXISTS daily_usage_report_runs (
    report_date         DATE PRIMARY KEY,
    status              VARCHAR(16) NOT NULL DEFAULT 'running'
                        CHECK (status IN ('running', 'finished', 'failed')),
    attempts            INT NOT NULL DEFAULT 0,
    lease_owner         VARCHAR(128) NOT NULL DEFAULT '',
    lease_expires_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at         TIMESTAMPTZ,
    last_error          VARCHAR(500) NOT NULL DEFAULT '',
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
