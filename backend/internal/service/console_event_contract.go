package service

import (
	"context"
	"strconv"
	"strings"
)

const (
	ConsoleTopicAnnouncements = "announcements"
	ConsoleTopicNotice        = "notice"
	ConsoleTopicUsageAdmin    = "usage:admin"

	consoleUsageUserTopicPrefix = "usage:user:"
)

type ConsoleEventPublisher interface {
	Publish(ctx context.Context, topics ...string)
}

type UsageLogEventPublisher interface {
	PublishUsageChanged(userID int64)
}

func ConsoleUsageUserTopic(userID int64) string {
	if userID <= 0 {
		return ""
	}
	return consoleUsageUserTopicPrefix + strconv.FormatInt(userID, 10)
}

func parseConsoleUsageUserTopic(topic string) (int64, bool) {
	if !strings.HasPrefix(topic, consoleUsageUserTopicPrefix) {
		return 0, false
	}
	raw := topic[len(consoleUsageUserTopicPrefix):]
	if raw == "" {
		return 0, false
	}
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, false
		}
	}
	userID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || userID <= 0 {
		return 0, false
	}
	return userID, true
}
