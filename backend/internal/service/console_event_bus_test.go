//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newConsoleEventTestRedis(t *testing.T, database int) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{
		Addr: server.Addr(),
		DB:   database,
	})
	t.Cleanup(func() {
		_ = client.Close()
	})
	return server, client
}

func receiveConsoleEvent(t *testing.T, events <-chan domain.ConsoleEvent) domain.ConsoleEvent {
	t.Helper()
	select {
	case event, ok := <-events:
		require.True(t, ok, "console event channel closed before receiving an event")
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for console event")
		return domain.ConsoleEvent{}
	}
}

func requireNoConsoleEvent(t *testing.T, events <-chan domain.ConsoleEvent, wait time.Duration) {
	t.Helper()
	select {
	case event, ok := <-events:
		if ok {
			t.Fatalf("unexpected console event: %v", event.Topics)
		}
		t.Fatal("console event channel closed unexpectedly")
	case <-time.After(wait):
	}
}

func TestConsoleEventBusPublishesNormalizedTopicsLocally(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)

	bus.Publish(context.Background(), "unknown", ConsoleTopicAnnouncements, " "+ConsoleTopicAnnouncements+" ", ConsoleTopicNotice)

	event := receiveConsoleEvent(t, events)
	require.Equal(t, []string{ConsoleTopicAnnouncements, ConsoleTopicNotice}, event.Topics)
	requireNoConsoleEvent(t, events, 30*time.Millisecond)
}

func TestConsoleEventBusPublishSettingChangesOnlyBroadcastsRealChanges(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)

	bus.PublishSettingChange(context.Background(), ConsoleTopicAnnouncements, "same", "same")
	bus.PublishSettingChanges(context.Background(),
		ConsoleSettingChange{Topic: ConsoleTopicAnnouncements, Before: "same", After: "same"},
		ConsoleSettingChange{Topic: "unknown", Before: "old", After: "new"},
	)
	requireNoConsoleEvent(t, events, 30*time.Millisecond)

	bus.PublishSettingChanges(context.Background(),
		ConsoleSettingChange{Topic: ConsoleTopicNotice, Before: "", After: "visible"},
		ConsoleSettingChange{Topic: ConsoleTopicAnnouncements, Before: "1", After: "2"},
		ConsoleSettingChange{Topic: ConsoleTopicNotice, Before: "a", After: "b"},
	)
	require.Equal(t, []string{ConsoleTopicNotice, ConsoleTopicAnnouncements}, receiveConsoleEvent(t, events).Topics)
}

func TestConsoleEventBusPublishSettingDiffComparesStoredValues(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)
	keyTopics := map[string]string{
		"announcements_enabled": ConsoleTopicAnnouncements,
		"notice":                ConsoleTopicNotice,
		"unrelated":             ConsoleTopicAnnouncements,
	}

	bus.PublishSettingDiff(context.Background(),
		map[string]string{"announcements_enabled": "true", "notice": "old", "unrelated": "1"},
		map[string]string{"announcements_enabled": "true", "notice": "new", "unrelated": "1"},
		keyTopics,
	)
	require.Equal(t, []string{ConsoleTopicNotice}, receiveConsoleEvent(t, events).Topics)
	requireNoConsoleEvent(t, events, 30*time.Millisecond)

	bus.PublishSettingDiff(context.Background(),
		map[string]string{"announcements_enabled": "true", "notice": "new"},
		map[string]string{"announcements_enabled": "false", "notice": "changed"},
		keyTopics,
	)
	require.Equal(t, []string{ConsoleTopicAnnouncements, ConsoleTopicNotice}, receiveConsoleEvent(t, events).Topics)
}

func TestConsoleEventBusPublishUpdatedSettingsIgnoresOmittedKeys(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)
	keyTopics := map[string]string{
		"announcements_enabled": ConsoleTopicAnnouncements,
		"notice":                ConsoleTopicNotice,
	}

	bus.PublishUpdatedSettings(context.Background(),
		map[string]string{"announcements_enabled": "true", "notice": "old"},
		map[string]string{"announcements_enabled": "true"},
		keyTopics,
	)
	requireNoConsoleEvent(t, events, 30*time.Millisecond)

	bus.PublishUpdatedSettings(context.Background(),
		map[string]string{"announcements_enabled": "true", "notice": "old"},
		map[string]string{"announcements_enabled": "false", "notice": "new"},
		keyTopics,
	)
	require.Equal(t, []string{ConsoleTopicAnnouncements, ConsoleTopicNotice}, receiveConsoleEvent(t, events).Topics)
}

func TestConsoleEventBusIgnoresMalformedAndOwnOriginRedisMessages(t *testing.T) {
	_, client := newConsoleEventTestRedis(t, 0)
	bus := NewConsoleEventBusWithInstanceID(client, "instance-a")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, bus.Start(ctx))
	t.Cleanup(bus.Shutdown)

	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)

	require.NoError(t, client.Publish(ctx, bus.channel, "not-json").Err())
	ownPayload, err := json.Marshal(consoleEventRedisMessage{
		Topics: []string{ConsoleTopicAnnouncements},
		Origin: "instance-a",
	})
	require.NoError(t, err)
	require.NoError(t, client.Publish(ctx, bus.channel, ownPayload).Err())
	foreignPayload, err := json.Marshal(consoleEventRedisMessage{
		Topics: []string{ConsoleTopicNotice},
		Origin: "instance-b",
	})
	require.NoError(t, err)
	require.NoError(t, client.Publish(ctx, bus.channel, foreignPayload).Err())

	require.Equal(t, []string{ConsoleTopicNotice}, receiveConsoleEvent(t, events).Topics)
	requireNoConsoleEvent(t, events, 50*time.Millisecond)
}

func TestConsoleEventBusForwardsAcrossInstancesAndIsolatesRedisDatabases(t *testing.T) {
	server := miniredis.RunT(t)
	clientA := redis.NewClient(&redis.Options{Addr: server.Addr(), DB: 1})
	clientB := redis.NewClient(&redis.Options{Addr: server.Addr(), DB: 1})
	clientOtherDB := redis.NewClient(&redis.Options{Addr: server.Addr(), DB: 2})
	t.Cleanup(func() {
		_ = clientA.Close()
		_ = clientB.Close()
		_ = clientOtherDB.Close()
	})

	busA := NewConsoleEventBusWithInstanceID(clientA, "instance-a")
	busB := NewConsoleEventBusWithInstanceID(clientB, "instance-b")
	busOtherDB := NewConsoleEventBusWithInstanceID(clientOtherDB, "instance-c")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, busA.Start(ctx))
	require.NoError(t, busB.Start(ctx))
	require.NoError(t, busOtherDB.Start(ctx))
	t.Cleanup(busA.Shutdown)
	t.Cleanup(busB.Shutdown)
	t.Cleanup(busOtherDB.Shutdown)

	eventsA, unsubscribeA := busA.Subscribe()
	t.Cleanup(unsubscribeA)
	eventsB, unsubscribeB := busB.Subscribe()
	t.Cleanup(unsubscribeB)
	eventsOtherDB, unsubscribeOtherDB := busOtherDB.Subscribe()
	t.Cleanup(unsubscribeOtherDB)

	busA.Publish(ctx, ConsoleTopicAnnouncements)
	require.Equal(t, []string{ConsoleTopicAnnouncements}, receiveConsoleEvent(t, eventsA).Topics)
	require.Equal(t, []string{ConsoleTopicAnnouncements}, receiveConsoleEvent(t, eventsB).Topics)
	requireNoConsoleEvent(t, eventsA, 80*time.Millisecond)
	requireNoConsoleEvent(t, eventsOtherDB, 30*time.Millisecond)

	busOtherDB.Publish(ctx, ConsoleTopicNotice)
	require.Equal(t, []string{ConsoleTopicNotice}, receiveConsoleEvent(t, eventsOtherDB).Topics)
	requireNoConsoleEvent(t, eventsA, 50*time.Millisecond)
	require.Equal(t, fmt.Sprintf("sub2api:console-events:db:%d", 1), busA.channel)
	require.Equal(t, fmt.Sprintf("sub2api:console-events:db:%d", 2), busOtherDB.channel)
}

func TestConsoleEventBusShutdownClosesStreamsAndStopsDelivery(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)

	bus.Shutdown()
	bus.Shutdown()
	select {
	case <-bus.Done():
	default:
		t.Fatal("Done should be closed after shutdown")
	}
	_, ok := <-events
	require.False(t, ok)

	require.NotPanics(t, func() {
		bus.Publish(context.Background(), ConsoleTopicNotice)
	})
	closedEvents, cancelClosed := bus.Subscribe()
	_, ok = <-closedEvents
	require.False(t, ok)
	cancelClosed()
}

func TestConsoleEventBusPerIPStreamLimit(t *testing.T) {
	bus := NewConsoleEventBus(nil)
	const ip = "203.0.113.7"
	const otherIP = "203.0.113.8"

	for range ConsoleEventMaxStreamsPerIP {
		require.True(t, bus.AcquireStream(ip))
	}
	require.False(t, bus.AcquireStream(ip))
	require.True(t, bus.AcquireStream(otherIP))

	bus.ReleaseStream(ip)
	require.True(t, bus.AcquireStream(ip))
}

func TestConsoleEventBusBatchesUsageChangesByUser(t *testing.T) {
	previousDelay := consoleUsagePublishDelay
	consoleUsagePublishDelay = 15 * time.Millisecond
	t.Cleanup(func() {
		consoleUsagePublishDelay = previousDelay
	})

	bus := NewConsoleEventBus(nil)
	t.Cleanup(bus.Shutdown)
	events, unsubscribe := bus.Subscribe()
	t.Cleanup(unsubscribe)

	bus.PublishUsageChanged(7)
	bus.PublishUsageChanged(7)
	bus.PublishUsageChanged(9)

	event := receiveConsoleEvent(t, events)
	require.Equal(t, []string{
		ConsoleTopicUsageAdmin,
		ConsoleUsageUserTopic(7),
		ConsoleUsageUserTopic(9),
	}, event.Topics)
	requireNoConsoleEvent(t, events, 50*time.Millisecond)

	bus.PublishUsageChanged(0)
	requireNoConsoleEvent(t, events, 50*time.Millisecond)

	bus.PublishUsageChanged(9)
	require.Equal(t, []string{
		ConsoleTopicUsageAdmin,
		ConsoleUsageUserTopic(9),
	}, receiveConsoleEvent(t, events).Topics)
}

func TestConsoleEventBusForwardsUsageChangesAcrossInstances(t *testing.T) {
	previousDelay := consoleUsagePublishDelay
	consoleUsagePublishDelay = 10 * time.Millisecond
	t.Cleanup(func() {
		consoleUsagePublishDelay = previousDelay
	})

	server := miniredis.RunT(t)
	clientA := redis.NewClient(&redis.Options{Addr: server.Addr()})
	clientB := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		_ = clientA.Close()
		_ = clientB.Close()
	})

	busA := NewConsoleEventBusWithInstanceID(clientA, "instance-a")
	busB := NewConsoleEventBusWithInstanceID(clientB, "instance-b")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, busA.Start(ctx))
	require.NoError(t, busB.Start(ctx))
	t.Cleanup(busA.Shutdown)
	t.Cleanup(busB.Shutdown)

	eventsB, unsubscribeB := busB.Subscribe()
	t.Cleanup(unsubscribeB)

	busA.PublishUsageChanged(42)
	require.Equal(t, []string{
		ConsoleTopicUsageAdmin,
		ConsoleUsageUserTopic(42),
	}, receiveConsoleEvent(t, eventsB).Topics)
}

func TestConsoleEventBusValidatesUsageTopics(t *testing.T) {
	require.Equal(t, "usage:user:42", ConsoleUsageUserTopic(42))
	require.Empty(t, ConsoleUsageUserTopic(0))
	require.True(t, isConsoleTopic(ConsoleTopicUsageAdmin))
	require.True(t, isConsoleTopic("usage:user:42"))
	require.False(t, isConsoleTopic("usage:user:"))
	require.False(t, isConsoleTopic("usage:user:0"))
	require.False(t, isConsoleTopic("usage:user:abc"))
}
