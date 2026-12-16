-- 邮件发送统计按日期、用途与传输聚合，用于配额判断与统计展示。
CREATE TABLE IF NOT EXISTS email_send_stats (
    id          BIGSERIAL PRIMARY KEY,
    stat_date   DATE        NOT NULL,
    purpose     VARCHAR(32) NOT NULL,
    provider    VARCHAR(16) NOT NULL,
    delivered   BIGINT      NOT NULL DEFAULT 0 CHECK (delivered >= 0),
    failed      BIGINT      NOT NULL DEFAULT 0 CHECK (failed >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_email_send_stats_bucket
    ON email_send_stats (stat_date, purpose, provider);
CREATE INDEX IF NOT EXISTS idx_email_send_stats_date
    ON email_send_stats (stat_date);

COMMENT ON TABLE email_send_stats IS '邮件发送统计：按日期、用途、传输聚合的投递与失败计数。';
COMMENT ON COLUMN email_send_stats.stat_date IS '统计日期（服务器本地日历日）。';
COMMENT ON COLUMN email_send_stats.purpose IS '邮件用途。';
COMMENT ON COLUMN email_send_stats.provider IS '实际传输：smtp 或 resend。';
COMMENT ON COLUMN email_send_stats.delivered IS '投递成功次数。';
COMMENT ON COLUMN email_send_stats.failed IS '投递失败次数。';
