package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	defaultConsoleEventHeartbeat      = 25 * time.Second
	defaultConsoleUsageHeartbeat      = 15 * time.Second
	defaultConsoleUsageResync         = 60 * time.Second
	defaultConsoleUsageStreamLifetime = 5 * time.Minute
	defaultConsoleUsageUserRefresh    = 3 * time.Second
	defaultConsoleUsageAdminRefresh   = 5 * time.Second
	consoleUsageHeartbeatEvent        = "heartbeat"
	consoleUsageChangedEvent          = "changed"
	consoleUsageResyncEvent           = "resync"
	consoleUsageReadyEvent            = "ready"
	consoleUsageEmptyEventData        = "{}"
)

type ConsoleEventHandler struct {
	events                    *service.ConsoleEventBus
	heartbeat                 time.Duration
	usageHeartbeat            time.Duration
	usageResync               time.Duration
	usageStreamLifetime       time.Duration
	usageUserRefreshInterval  time.Duration
	usageAdminRefreshInterval time.Duration
}

func NewConsoleEventHandler(events *service.ConsoleEventBus) *ConsoleEventHandler {
	return &ConsoleEventHandler{
		events:                    events,
		heartbeat:                 defaultConsoleEventHeartbeat,
		usageHeartbeat:            defaultConsoleUsageHeartbeat,
		usageResync:               defaultConsoleUsageResync,
		usageStreamLifetime:       defaultConsoleUsageStreamLifetime,
		usageUserRefreshInterval:  defaultConsoleUsageUserRefresh,
		usageAdminRefreshInterval: defaultConsoleUsageAdminRefresh,
	}
}

func (h *ConsoleEventHandler) Stream(c *gin.Context) {
	if h == nil || h.events == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	clientIP := c.ClientIP()
	if !h.events.AcquireStream(clientIP) {
		c.AbortWithStatus(http.StatusTooManyRequests)
		return
	}
	defer h.events.ReleaseStream(clientIP)

	events, unsubscribe := h.events.Subscribe()
	defer unsubscribe()

	select {
	case <-h.events.Done():
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	default:
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	if _, err := fmt.Fprint(c.Writer, "event: ready\ndata: {}\n\n"); err != nil {
		return
	}
	flusher.Flush()

	heartbeat := time.NewTicker(h.heartbeat)
	defer heartbeat.Stop()
	requestCtx := c.Request.Context()

	for {
		select {
		case <-requestCtx.Done():
			return
		case <-h.events.Done():
			return
		case <-heartbeat.C:
			if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case event, ok := <-events:
			if !ok {
				return
			}
			for _, topic := range event.Topics {
				if topic != service.ConsoleTopicAnnouncements && topic != service.ConsoleTopicNotice {
					continue
				}
				if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: {}\n\n", topic); err != nil {
					return
				}
			}
			flusher.Flush()
		}
	}
}

func (h *ConsoleEventHandler) StreamUsageUser(c *gin.Context) {
	if h == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	h.streamUsage(c, service.ConsoleUsageUserTopic(subject.UserID), h.usageUserRefreshInterval)
}

func (h *ConsoleEventHandler) StreamUsageAdmin(c *gin.Context) {
	if h == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok || role != service.RoleAdmin {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	h.streamUsage(c, service.ConsoleTopicUsageAdmin, h.usageAdminRefreshInterval)
}

func (h *ConsoleEventHandler) streamUsage(c *gin.Context, matchTopic string, refreshInterval time.Duration) {
	if h == nil || h.events == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	select {
	case <-h.events.Done():
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	default:
	}

	clientIP := c.ClientIP()
	if !h.events.AcquireStream(clientIP) {
		c.AbortWithStatus(http.StatusTooManyRequests)
		return
	}
	defer h.events.ReleaseStream(clientIP)

	events, unsubscribe := h.events.Subscribe()
	defer unsubscribe()

	if refreshInterval <= 0 {
		refreshInterval = defaultConsoleUsageUserRefresh
	}
	heartbeatInterval := h.usageHeartbeat
	if heartbeatInterval <= 0 {
		heartbeatInterval = defaultConsoleUsageHeartbeat
	}
	resyncInterval := h.usageResync
	if resyncInterval <= 0 {
		resyncInterval = defaultConsoleUsageResync
	}
	streamLifetime := h.usageStreamLifetime
	if streamLifetime <= 0 {
		streamLifetime = defaultConsoleUsageStreamLifetime
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-store, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	readyData := fmt.Sprintf(`{"refresh_interval_ms":%d}`, refreshInterval.Milliseconds())
	if !writeConsoleSSEEvent(c.Writer, flusher, consoleUsageReadyEvent, readyData) {
		return
	}

	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()
	resync := time.NewTicker(resyncInterval)
	defer resync.Stop()
	lifetime := time.NewTimer(streamLifetime)
	defer lifetime.Stop()

	requestCtx := c.Request.Context()
	for {
		select {
		case <-requestCtx.Done():
			return
		case <-h.events.Done():
			return
		case <-lifetime.C:
			return
		case <-heartbeat.C:
			if !writeConsoleSSEEvent(c.Writer, flusher, consoleUsageHeartbeatEvent, consoleUsageEmptyEventData) {
				return
			}
		case <-resync.C:
			if !writeConsoleSSEEvent(c.Writer, flusher, consoleUsageResyncEvent, consoleUsageEmptyEventData) {
				return
			}
		case event, ok := <-events:
			if !ok {
				return
			}
			if !consoleEventHasTopic(event.Topics, matchTopic) {
				continue
			}
			if !writeConsoleSSEEvent(c.Writer, flusher, consoleUsageChangedEvent, consoleUsageEmptyEventData) {
				return
			}
		}
	}
}

func writeConsoleSSEEvent(writer http.ResponseWriter, flusher http.Flusher, event string, data string) bool {
	if _, err := fmt.Fprintf(writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return false
	}
	flusher.Flush()
	return true
}

func consoleEventHasTopic(topics []string, want string) bool {
	for _, topic := range topics {
		if topic == want {
			return true
		}
	}
	return false
}
