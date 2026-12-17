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

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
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

func readConsoleEventBlockFromReader(reader *bufio.Reader) (string, error) {
	var block strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		block.WriteString(line)
		if line == "\n" {
			return block.String(), nil
		}
	}
}

func startConsoleEventBlockReader(reader *bufio.Reader) (<-chan string, <-chan error) {
	blocks := make(chan string, 256)
	errs := make(chan error, 1)
	go func() {
		defer close(blocks)
		for {
			block, err := readConsoleEventBlockFromReader(reader)
			if err != nil {
				errs <- err
				return
			}
			blocks <- block
		}
	}()
	return blocks, errs
}

func nextConsoleEventBlock(t *testing.T, blocks <-chan string) string {
	t.Helper()
	select {
	case block, ok := <-blocks:
		require.True(t, ok, "stream closed before receiving expected event")
		return block
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for console event block")
		return ""
	}
}

func requireNoConsoleEventBlock(t *testing.T, blocks <-chan string, wait time.Duration) {
	t.Helper()
	select {
	case block, ok := <-blocks:
		if ok {
			t.Fatalf("unexpected console event block: %q", block)
		}
	case <-time.After(wait):
	}
}

func streamUsageWithContext(
	t *testing.T,
	path string,
	handler gin.HandlerFunc,
	userID int64,
	role string,
) (*http.Response, context.CancelFunc) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET(path, func(c *gin.Context) {
		if userID > 0 {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID})
		}
		if role != "" {
			c.Set(string(middleware.ContextKeyUserRole), role)
		}
		c.Next()
	}, handler)
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+path, nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = response.Body.Close()
	})
	return response, cancel
}

func TestConsoleEventHandlerUsageUserStreamsReadyAndOnlyOwnChanges(t *testing.T) {
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)
	events.usageHeartbeat = time.Minute
	events.usageResync = time.Minute
	events.usageStreamLifetime = time.Minute

	response, _ := streamUsageWithContext(t, "/api/v1/usage/stream", events.StreamUsageUser, 7, "")
	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "text/event-stream", response.Header.Get("Content-Type"))
	require.Equal(t, "no-store, no-transform", response.Header.Get("Cache-Control"))
	require.Equal(t, "no", response.Header.Get("X-Accel-Buffering"))

	blocks, errs := startConsoleEventBlockReader(bufio.NewReader(response.Body))
	require.Equal(t, "event: ready\ndata: {\"refresh_interval_ms\":3000}\n\n", nextConsoleEventBlock(t, blocks))

	bus.Publish(context.Background(),
		service.ConsoleTopicAnnouncements,
		service.ConsoleUsageUserTopic(8),
		service.ConsoleTopicUsageAdmin,
	)
	requireNoConsoleEventBlock(t, blocks, 50*time.Millisecond)

	bus.Publish(context.Background(), service.ConsoleUsageUserTopic(7))
	require.Equal(t, "event: changed\ndata: {}\n\n", nextConsoleEventBlock(t, blocks))

	bus.Shutdown()
	select {
	case err := <-errs:
		require.ErrorIs(t, err, io.EOF)
	case <-time.After(time.Second):
		t.Fatal("usage stream was not closed after shutdown")
	}
}

func TestConsoleEventHandlerUsageAdminStreamsReadyAndAllUsageChanges(t *testing.T) {
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)
	events.usageHeartbeat = time.Minute
	events.usageResync = time.Minute
	events.usageStreamLifetime = time.Minute

	response, _ := streamUsageWithContext(
		t,
		"/api/v1/admin/usage/stream",
		events.StreamUsageAdmin,
		1,
		service.RoleAdmin,
	)
	require.Equal(t, http.StatusOK, response.StatusCode)

	blocks, _ := startConsoleEventBlockReader(bufio.NewReader(response.Body))
	require.Equal(t, "event: ready\ndata: {\"refresh_interval_ms\":5000}\n\n", nextConsoleEventBlock(t, blocks))

	bus.Publish(context.Background(),
		service.ConsoleTopicAnnouncements,
		service.ConsoleUsageUserTopic(7),
	)
	requireNoConsoleEventBlock(t, blocks, 50*time.Millisecond)

	bus.Publish(context.Background(), service.ConsoleTopicUsageAdmin)
	require.Equal(t, "event: changed\ndata: {}\n\n", nextConsoleEventBlock(t, blocks))
}

func TestConsoleEventHandlerUsageStreamSendsHeartbeatResyncAndClosesAtLifetime(t *testing.T) {
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)
	events.usageHeartbeat = 15 * time.Millisecond
	events.usageResync = 25 * time.Millisecond
	events.usageStreamLifetime = 250 * time.Millisecond

	response, _ := streamUsageWithContext(t, "/api/v1/usage/stream", events.StreamUsageUser, 7, "")
	blocks, errs := startConsoleEventBlockReader(bufio.NewReader(response.Body))
	require.Equal(t, "event: ready\ndata: {\"refresh_interval_ms\":3000}\n\n", nextConsoleEventBlock(t, blocks))

	seenHeartbeat := false
	seenResync := false
	deadline := time.After(2 * time.Second)
	for !seenHeartbeat || !seenResync {
		select {
		case block, ok := <-blocks:
			require.True(t, ok, "stream closed before heartbeat and resync")
			if block == "event: heartbeat\ndata: {}\n\n" {
				seenHeartbeat = true
			}
			if block == "event: resync\ndata: {}\n\n" {
				seenResync = true
			}
		case <-deadline:
			t.Fatal("timed out waiting for heartbeat and resync")
		}
	}

	select {
	case err := <-errs:
		require.ErrorIs(t, err, io.EOF)
	case <-time.After(2 * time.Second):
		t.Fatal("usage stream did not close after its lifetime")
	}
}

func TestConsoleEventHandlerUsageStreamRequiresAuthenticationAndAdminRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := service.NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events := NewConsoleEventHandler(bus)

	userEngine := gin.New()
	userEngine.GET("/api/v1/usage/stream", events.StreamUsageUser)
	userRecorder := httptest.NewRecorder()
	userEngine.ServeHTTP(userRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/usage/stream", nil))
	require.Equal(t, http.StatusUnauthorized, userRecorder.Code)

	adminEngine := gin.New()
	adminEngine.GET("/api/v1/admin/usage/stream", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleUser)
		c.Next()
	}, events.StreamUsageAdmin)
	adminRecorder := httptest.NewRecorder()
	adminEngine.ServeHTTP(adminRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/admin/usage/stream", nil))
	require.Equal(t, http.StatusForbidden, adminRecorder.Code)
}
