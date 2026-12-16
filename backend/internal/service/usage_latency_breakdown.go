package service

import (
	"time"

	"github.com/gin-gonic/gin"
)

const (
	usageUploadLatencyMsKey = "usage_upload_latency_ms"
	usageSiteLatencyMsKey   = "usage_site_latency_ms"
	usageLatencyAnchorKey   = "usage_latency_anchor"
	usageRequestStartKey    = "usage_request_start"
)

// SetUsageRequestStart 记录 handler 入口时间，作为首字、总耗时与三段耗时的共同起点。
func SetUsageRequestStart(c *gin.Context, started time.Time) {
	if c == nil || started.IsZero() {
		return
	}
	c.Set(usageRequestStartKey, started)
}

// UsageRequestStart 返回 handler 入口时间；未记录时返回零值。
func UsageRequestStart(c *gin.Context) time.Time {
	if c == nil {
		return time.Time{}
	}
	value, ok := c.Get(usageRequestStartKey)
	if !ok {
		return time.Time{}
	}
	started, _ := value.(time.Time)
	return started
}

// usageStartTime 返回本次请求的统一计时起点：优先使用 handler 入口时间，
// 未记录时退化为当前时间，保证首字、总耗时与三段耗时共用同一条时间线。
func usageStartTime(c *gin.Context) time.Time {
	if started := UsageRequestStart(c); !started.IsZero() {
		return started
	}
	return time.Now()
}

// SetUsageUploadLatencyMs 保存读取客户端请求体的耗时，仅由 handler 在读完请求体后写入。
func SetUsageUploadLatencyMs(c *gin.Context, ms int64) {
	if c == nil || ms < 0 {
		return
	}
	c.Set(usageUploadLatencyMsKey, ms)
}

// MarkUsageLatencyAnchor 在读完客户端请求体时打点，用于统计本站处理耗时。
func MarkUsageLatencyAnchor(c *gin.Context) {
	MarkUsageLatencyAnchorAt(c, time.Now())
}

// MarkUsageLatencyAnchorAt 使用指定时间点作为本站耗时的起点。
func MarkUsageLatencyAnchorAt(c *gin.Context, at time.Time) {
	if c == nil {
		return
	}
	c.Set(usageLatencyAnchorKey, at)
}

// markUsageSiteLatencyBeforeUpstream 在发起上游请求前把读完请求体到此刻的区间记为本站耗时。
func markUsageSiteLatencyBeforeUpstream(c *gin.Context) {
	if c == nil {
		return
	}
	if _, done := c.Get(usageSiteLatencyMsKey); done {
		return
	}
	value, ok := c.Get(usageLatencyAnchorKey)
	if !ok {
		return
	}
	anchor, ok := value.(time.Time)
	if !ok || anchor.IsZero() {
		return
	}
	ms := time.Since(anchor).Milliseconds()
	if ms < 0 {
		return
	}
	c.Set(usageSiteLatencyMsKey, ms)
}

// UsageLatencyBreakdown 是使用记录延迟列的三段拆分，nil 表示该段未采集。
type UsageLatencyBreakdown struct {
	UploadMs   *int
	SiteMs     *int
	UpstreamMs *int
}

// BuildUsageLatencyBreakdown 汇总上传、本站、上游三段耗时，三者之和即首字前耗时。
func BuildUsageLatencyBreakdown(c *gin.Context) *UsageLatencyBreakdown {
	if c == nil {
		return nil
	}
	uploadMs := readUsageLatencyMs(c, usageUploadLatencyMsKey)
	siteMs := readUsageLatencyMs(c, usageSiteLatencyMsKey)
	upstreamMs := readUsageLatencyMs(c, OpsUpstreamLatencyMsKey)
	if uploadMs == nil && siteMs == nil && upstreamMs == nil {
		return nil
	}
	return &UsageLatencyBreakdown{UploadMs: uploadMs, SiteMs: siteMs, UpstreamMs: upstreamMs}
}

func readUsageLatencyMs(c *gin.Context, key string) *int {
	value, ok := c.Get(key)
	if !ok {
		return nil
	}
	var raw int64
	switch v := value.(type) {
	case int:
		raw = int64(v)
	case int64:
		raw = v
	case int32:
		raw = int64(v)
	default:
		return nil
	}
	if raw < 0 {
		return nil
	}
	ms := int(raw)
	return &ms
}
