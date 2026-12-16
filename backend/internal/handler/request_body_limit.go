package handler

import (
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/service"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// handleRequestBodyReadError handles cancellation and temporary capacity errors
// before callers classify malformed or oversized request bodies.
//
// A read deadline on HTTP/1 also cancels the request context, so a body read
// timeout is left to requestBodyReadFailure (408) instead of being reported as
// a client that went away (499).
func handleRequestBodyReadError(c *gin.Context, reqLog *zap.Logger, err error) bool {
	if err != nil && !pkghttputil.IsRequestBodyReadTimeout(err) && failoverClientGone(c) {
		logRequestBodyReadFailure(reqLog, pkghttputil.DescribeRequestBodyReadFailure(c.Request, err))
		c.Abort()
		return true
	}
	return middleware2.RejectRequestBodyMemoryOverload(c, err)
}

func readLenientJSONRequestBodyWithPrealloc(req *http.Request, cfg *config.Config) ([]byte, error) {
	return pkghttputil.ReadLenientJSONRequestBodyWithPrealloc(req, gatewayMaxBodySize(cfg))
}

// readUsageRequestBody 读取请求体并把读取耗时写入 gin context，供延迟三段拆分使用。
func readUsageRequestBody(c *gin.Context, cfg *config.Config) ([]byte, error) {
	started := time.Now()
	body, err := readLenientJSONRequestBodyWithPrealloc(c.Request, cfg)
	if err != nil {
		return nil, err
	}
	finished := time.Now()
	uploadStart := service.UsageRequestStart(c)
	if uploadStart.IsZero() {
		uploadStart = started
	}
	service.SetUsageUploadLatencyMs(c, finished.Sub(uploadStart).Milliseconds())
	service.MarkUsageLatencyAnchorAt(c, finished)
	return body, nil
}

// usageLatencyBreakdownInput 取出写入用量记录的上传、本站、上游三段耗时。
func usageLatencyBreakdownInput(c *gin.Context) (uploadMs, siteMs, upstreamMs *int) {
	breakdown := service.BuildUsageLatencyBreakdown(c)
	if breakdown == nil {
		return nil, nil, nil
	}
	return breakdown.UploadMs, breakdown.SiteMs, breakdown.UpstreamMs
}

func gatewayMaxBodySize(cfg *config.Config) int64 {
	if cfg == nil {
		return 0
	}
	return cfg.Gateway.MaxBodySize
}
