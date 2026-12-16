package service

import (
	"context"
	"sort"
)

type ConsoleSettingChange struct {
	Topic  string
	Before string
	After  string
}

func (b *ConsoleEventBus) PublishSettingChange(ctx context.Context, topic, before, after string) {
	b.PublishSettingChanges(ctx, ConsoleSettingChange{
		Topic:  topic,
		Before: before,
		After:  after,
	})
}

func (b *ConsoleEventBus) PublishSettingChanges(ctx context.Context, changes ...ConsoleSettingChange) {
	if b == nil {
		return
	}
	topics := make([]string, 0, len(changes))
	seen := make(map[string]struct{}, len(changes))
	for _, change := range changes {
		if change.Before == change.After {
			continue
		}
		topic := change.Topic
		if !isConsoleTopic(topic) {
			continue
		}
		if _, ok := seen[topic]; ok {
			continue
		}
		seen[topic] = struct{}{}
		topics = append(topics, topic)
	}
	if len(topics) == 0 {
		return
	}
	b.Publish(ctx, topics...)
}

func (b *ConsoleEventBus) PublishSettingDiff(
	ctx context.Context,
	before map[string]string,
	after map[string]string,
	keyTopics map[string]string,
) {
	if b == nil {
		return
	}
	topics := make([]string, 0, len(keyTopics))
	for key, topic := range keyTopics {
		if before[key] == after[key] {
			continue
		}
		if isConsoleTopic(topic) {
			topics = append(topics, topic)
		}
	}
	topics = normalizeConsoleTopics(topics)
	sort.Strings(topics)
	if len(topics) == 0 {
		return
	}
	b.Publish(ctx, topics...)
}

func (b *ConsoleEventBus) PublishUpdatedSettings(
	ctx context.Context,
	before map[string]string,
	updates map[string]string,
	keyTopics map[string]string,
) {
	if b == nil {
		return
	}
	topics := make([]string, 0, len(keyTopics))
	for key, topic := range keyTopics {
		next, updated := updates[key]
		if !updated || before[key] == next {
			continue
		}
		if isConsoleTopic(topic) {
			topics = append(topics, topic)
		}
	}
	topics = normalizeConsoleTopics(topics)
	sort.Strings(topics)
	if len(topics) == 0 {
		return
	}
	b.Publish(ctx, topics...)
}
