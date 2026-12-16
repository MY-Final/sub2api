-- usage_logs 延迟分段（毫秒）：上传=读取客户端请求体；本站=读完请求体到发出上游请求之间的本站处理；
-- 上游=上游请求往返。NULL 表示该记录未采集分段（历史行、异步队列等）。
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS upload_ms INT,
    ADD COLUMN IF NOT EXISTS site_ms INT,
    ADD COLUMN IF NOT EXISTS upstream_ms INT;
