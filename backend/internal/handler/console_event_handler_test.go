//go:build unit

package handler

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func readConsoleEventBlock(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	var block strings.Builder
	for {
		line, err := reader.ReadString('\n')
		require.NoError(t, err)
		block.WriteString(line)
		if line == "\n" {
			return block.String()
		}
	}
}

func TestConsoleEventHandlerStreamsReadyTopicsHeartbeatAndClosesOnShutdown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)
	events.heartbeat = 10 * time.Second

	engine := gin.New()
	engine.GET("/api/v1/console/events", events.Stream)
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/console/events", nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = response.Body.Close()
	})

	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "text/event-stream", response.Header.Get("Content-Type"))
	require.Equal(t, "no-cache", response.Header.Get("Cache-Control"))
	require.Equal(t, "no", response.Header.Get("X-Accel-Buffering"))

	reader := bufio.NewReader(response.Body)
	require.Equal(t, "event: ready\ndata: {}\n\n", readConsoleEventBlock(t, reader))

	bus.Publish(context.Background(), service.ConsoleTopicAnnouncements)
	require.Equal(t, "event: announcements\ndata: {}\n\n", readConsoleEventBlock(t, reader))

	bus.Publish(context.Background(), service.ConsoleTopicNotice)
	require.Equal(t, "event: notice\ndata: {}\n\n", readConsoleEventBlock(t, reader))

	closed := make(chan error, 1)
	go func() {
		for {
			_, err := reader.ReadString('\n')
			if err != nil {
				closed <- err
				return
			}
		}
	}()
	bus.Shutdown()
	select {
	case err := <-closed:
		require.ErrorIs(t, err, io.EOF)
	case <-time.After(time.Second):
		t.Fatal("stream was not closed after shutdown")
	}
}

func TestConsoleEventHandlerSendsHeartbeat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)
	events.heartbeat = 20 * time.Millisecond

	engine := gin.New()
	engine.GET("/api/v1/console/events", events.Stream)
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/console/events", nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = response.Body.Close()
	})

	reader := bufio.NewReader(response.Body)
	require.Equal(t, "event: ready\ndata: {}\n\n", readConsoleEventBlock(t, reader))
	require.Equal(t, ": keep-alive\n\n", readConsoleEventBlock(t, reader))
}

func TestConsoleEventHandlerRejectsIPOverStreamLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	const clientIP = "203.0.113.10"
	for range service.ConsoleEventMaxStreamsPerIP {
		require.True(t, bus.AcquireStream(clientIP))
	}

	engine := gin.New()
	require.NoError(t, engine.SetTrustedProxies(nil))
	engine.GET("/api/v1/console/events", NewConsoleEventHandler(bus).Stream)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/console/events", nil)
	request.RemoteAddr = clientIP + ":12345"
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
}

func TestConsoleEventHandlerRejectsAfterShutdown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := service.NewConsoleEventBus(nil)
	bus.Shutdown()
	engine := gin.New()
	engine.GET("/api/v1/console/events", NewConsoleEventHandler(bus).Stream)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/console/events", nil)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
}
