package service

import "context"

const (
	ConsoleTopicAnnouncements = "announcements"
	ConsoleTopicNotice        = "notice"
)

type ConsoleEventPublisher interface {
	Publish(ctx context.Context, topics ...string)
}
