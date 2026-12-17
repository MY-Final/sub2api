package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	ConsoleEventMaxStreamsPerIP = 64

	consoleEventSubscriberBuffer        = 8
	consoleEventRedisChannelPrefix      = "sub2api:console-events"
	consoleEventRedisPublishTimeout     = 3 * time.Second
	consoleEventRedisSubscribeAckWindow = 5 * time.Second
)

var (
	consoleEventInstanceSequence atomic.Uint64
	consoleUsagePublishDelay     = 200 * time.Millisecond
)

type consoleEventRedisMessage struct {
	Topics []string `json:"topics"`
	Origin string   `json:"origin"`
}

type ConsoleEventBus struct {
	rdb        *redis.Client
	channel    string
	instanceID string

	stateMu          sync.Mutex
	stopped          bool
	nextSubscriberID uint64
	subscribers      map[uint64]chan domain.ConsoleEvent

	usageMu            sync.Mutex
	usageStopped       bool
	usageWorkerStarted bool
	usagePendingUsers  map[int64]struct{}
	usageNotifyCh      chan struct{}
	usageWG            sync.WaitGroup

	streamsMu   sync.Mutex
	streamsByIP map[string]int

	startMu sync.Mutex
	started bool
	cancel  context.CancelFunc
	pubsub  *redis.PubSub
	wg      sync.WaitGroup

	shutdownOnce sync.Once
	shutdownCh   chan struct{}
}

func NewConsoleEventBus(rdb *redis.Client) *ConsoleEventBus {
	return NewConsoleEventBusWithInstanceID(rdb, "")
}

func NewConsoleEventBusWithInstanceID(rdb *redis.Client, instanceID string) *ConsoleEventBus {
	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		instanceID = newConsoleEventInstanceID()
	}
	database := 0
	if rdb != nil {
		database = rdb.Options().DB
	}
	return &ConsoleEventBus{
		rdb:               rdb,
		channel:           ConsoleEventRedisChannel(database),
		instanceID:        instanceID,
		subscribers:       make(map[uint64]chan domain.ConsoleEvent),
		usagePendingUsers: make(map[int64]struct{}),
		usageNotifyCh:     make(chan struct{}, 1),
		streamsByIP:       make(map[string]int),
		shutdownCh:        make(chan struct{}),
	}
}

func ConsoleEventRedisChannel(database int) string {
	return fmt.Sprintf("%s:db:%d", consoleEventRedisChannelPrefix, database)
}

func newConsoleEventInstanceID() string {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		host = "node"
	}
	sequence := consoleEventInstanceSequence.Add(1)
	return fmt.Sprintf("%s-%d-%d-%d", host, os.Getpid(), time.Now().UnixNano(), sequence)
}

func (b *ConsoleEventBus) Start(ctx context.Context) error {
	if b == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	b.startMu.Lock()
	defer b.startMu.Unlock()
	if b.started || b.rdb == nil || b.isShutdown() {
		return nil
	}

	pubsub := b.rdb.Subscribe(ctx, b.channel)
	ackCtx, cancelAck := context.WithTimeout(ctx, consoleEventRedisSubscribeAckWindow)
	defer cancelAck()
	if _, err := pubsub.Receive(ackCtx); err != nil {
		_ = pubsub.Close()
		return fmt.Errorf("subscribe to console events: %w", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	b.started = true
	b.cancel = cancel
	b.pubsub = pubsub
	b.wg.Add(1)
	go b.consume(runCtx, pubsub)
	return nil
}

func (b *ConsoleEventBus) consume(ctx context.Context, pubsub *redis.PubSub) {
	defer b.wg.Done()
	defer func() {
		_ = pubsub.Close()
	}()
	messages := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.shutdownCh:
			return
		case message, ok := <-messages:
			if !ok {
				return
			}
			if message != nil {
				b.handleRedisMessage([]byte(message.Payload))
			}
		}
	}
}

func (b *ConsoleEventBus) handleRedisMessage(payload []byte) {
	var message consoleEventRedisMessage
	if err := json.Unmarshal(payload, &message); err != nil {
		slog.Warn("ignore malformed console event payload", "error", err)
		return
	}
	if message.Origin == b.instanceID {
		return
	}
	topics := normalizeConsoleTopics(message.Topics)
	if len(topics) == 0 {
		return
	}
	b.broadcast(topics)
}

func (b *ConsoleEventBus) Publish(ctx context.Context, topics ...string) {
	if b == nil || b.isShutdown() {
		return
	}
	normalized := normalizeConsoleTopics(topics)
	if len(normalized) == 0 {
		return
	}
	b.broadcast(normalized)
	if b.rdb == nil {
		return
	}

	payload, err := json.Marshal(consoleEventRedisMessage{
		Topics: normalized,
		Origin: b.instanceID,
	})
	if err != nil {
		slog.Warn("marshal console event payload failed", "error", err)
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consoleEventRedisPublishTimeout)
	defer cancel()
	if err := b.rdb.Publish(publishCtx, b.channel, payload).Err(); err != nil {
		slog.Warn("publish console event to redis failed", "error", err)
	}
}

func (b *ConsoleEventBus) PublishUsageChanged(userID int64) {
	if b == nil || userID <= 0 || b.isShutdown() {
		return
	}

	b.usageMu.Lock()
	if b.usageStopped {
		b.usageMu.Unlock()
		return
	}
	b.usagePendingUsers[userID] = struct{}{}
	if !b.usageWorkerStarted {
		b.usageWorkerStarted = true
		b.usageWG.Add(1)
		go b.runUsagePublisher()
	}
	b.usageMu.Unlock()

	select {
	case b.usageNotifyCh <- struct{}{}:
	default:
	}
}

func (b *ConsoleEventBus) runUsagePublisher() {
	defer b.usageWG.Done()
	for {
		select {
		case <-b.shutdownCh:
			return
		case <-b.usageNotifyCh:
		}

		timer := time.NewTimer(consoleUsagePublishDelay)
		select {
		case <-b.shutdownCh:
			timer.Stop()
			return
		case <-timer.C:
		}
		b.flushPendingUsageChanges()
	}
}

func (b *ConsoleEventBus) flushPendingUsageChanges() {
	b.usageMu.Lock()
	if len(b.usagePendingUsers) == 0 {
		b.usageMu.Unlock()
		return
	}
	users := make([]int64, 0, len(b.usagePendingUsers))
	for userID := range b.usagePendingUsers {
		users = append(users, userID)
	}
	b.usagePendingUsers = make(map[int64]struct{})
	stopped := b.usageStopped
	b.usageMu.Unlock()
	if stopped {
		return
	}

	sort.Slice(users, func(i, j int) bool { return users[i] < users[j] })
	topics := make([]string, 0, len(users)+1)
	topics = append(topics, ConsoleTopicUsageAdmin)
	for _, userID := range users {
		topics = append(topics, ConsoleUsageUserTopic(userID))
	}
	b.Publish(context.Background(), topics...)
}

func (b *ConsoleEventBus) Subscribe() (<-chan domain.ConsoleEvent, func()) {
	if b == nil {
		events := make(chan domain.ConsoleEvent)
		close(events)
		return events, func() {}
	}
	events := make(chan domain.ConsoleEvent, consoleEventSubscriberBuffer)

	b.stateMu.Lock()
	if b.stopped {
		b.stateMu.Unlock()
		close(events)
		return events, func() {}
	}
	b.nextSubscriberID++
	id := b.nextSubscriberID
	b.subscribers[id] = events
	b.stateMu.Unlock()

	var once sync.Once
	return events, func() {
		once.Do(func() {
			b.stateMu.Lock()
			defer b.stateMu.Unlock()
			if _, ok := b.subscribers[id]; !ok {
				return
			}
			delete(b.subscribers, id)
			close(events)
		})
	}
}

func (b *ConsoleEventBus) broadcast(topics []string) {
	b.stateMu.Lock()
	defer b.stateMu.Unlock()
	if b.stopped {
		return
	}
	event := domain.ConsoleEvent{Topics: append([]string(nil), topics...)}
	for _, events := range b.subscribers {
		select {
		case events <- event:
		default:
		}
	}
}

func (b *ConsoleEventBus) AcquireStream(ip string) bool {
	if b == nil {
		return false
	}
	b.streamsMu.Lock()
	defer b.streamsMu.Unlock()
	if b.streamsByIP[ip] >= ConsoleEventMaxStreamsPerIP {
		return false
	}
	b.streamsByIP[ip]++
	return true
}

func (b *ConsoleEventBus) ReleaseStream(ip string) {
	if b == nil {
		return
	}
	b.streamsMu.Lock()
	defer b.streamsMu.Unlock()
	if b.streamsByIP[ip] <= 1 {
		delete(b.streamsByIP, ip)
		return
	}
	b.streamsByIP[ip]--
}

func (b *ConsoleEventBus) Shutdown() {
	if b == nil {
		return
	}
	b.shutdownOnce.Do(func() {
		close(b.shutdownCh)

		b.usageMu.Lock()
		b.usageStopped = true
		b.usageMu.Unlock()

		b.stateMu.Lock()
		b.stopped = true
		for id, events := range b.subscribers {
			delete(b.subscribers, id)
			close(events)
		}
		b.stateMu.Unlock()

		b.startMu.Lock()
		cancel := b.cancel
		pubsub := b.pubsub
		b.cancel = nil
		b.pubsub = nil
		b.startMu.Unlock()
		if cancel != nil {
			cancel()
		}
		if pubsub != nil {
			_ = pubsub.Close()
		}
		b.wg.Wait()
		b.usageWG.Wait()
	})
}

func (b *ConsoleEventBus) Done() <-chan struct{} {
	if b == nil {
		done := make(chan struct{})
		close(done)
		return done
	}
	return b.shutdownCh
}

func (b *ConsoleEventBus) isShutdown() bool {
	select {
	case <-b.Done():
		return true
	default:
		return false
	}
}

func normalizeConsoleTopics(topics []string) []string {
	normalized := make([]string, 0, len(topics))
	seen := make(map[string]struct{}, len(topics))
	for _, topic := range topics {
		topic = strings.TrimSpace(topic)
		if !isConsoleTopic(topic) {
			continue
		}
		if _, ok := seen[topic]; ok {
			continue
		}
		seen[topic] = struct{}{}
		normalized = append(normalized, topic)
	}
	return normalized
}

func isConsoleTopic(topic string) bool {
	if topic == ConsoleTopicAnnouncements || topic == ConsoleTopicNotice || topic == ConsoleTopicUsageAdmin {
		return true
	}
	_, ok := parseConsoleUsageUserTopic(topic)
	return ok
}

var _ ConsoleEventPublisher = (*ConsoleEventBus)(nil)
var _ UsageLogEventPublisher = (*ConsoleEventBus)(nil)
