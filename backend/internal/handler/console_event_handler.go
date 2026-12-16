package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const defaultConsoleEventHeartbeat = 25 * time.Second

type ConsoleEventHandler struct {
	events    *service.ConsoleEventBus
	heartbeat time.Duration
}

func NewConsoleEventHandler(events *service.ConsoleEventBus) *ConsoleEventHandler {
	return &ConsoleEventHandler{
		events:    events,
		heartbeat: defaultConsoleEventHeartbeat,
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
