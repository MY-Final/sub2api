package service

import (
	"context"
	"strings"
	"time"
)

type UserNotificationService struct {
	repo UserNotificationStore
}

func NewUserNotificationService(repo UserNotificationStore) *UserNotificationService {
	return &UserNotificationService{repo: repo}
}

func (s *UserNotificationService) GetPreferences(ctx context.Context, userID int64) (*UserNotificationPreferences, error) {
	preference, err := s.repo.GetPreference(ctx, userID)
	if err != nil {
		return nil, err
	}
	return normalizeUserNotificationPreferences(userID, preference), nil
}

func (s *UserNotificationService) SetUsageReportEnabled(ctx context.Context, userID int64, enabled bool, now time.Time) (*UserNotificationPreferences, error) {
	if err := s.repo.SetUsageReportDisabled(ctx, userID, !enabled, now); err != nil {
		return nil, err
	}
	return s.GetPreferences(ctx, userID)
}

func normalizeUserNotificationPreferences(userID int64, preference *UserNotificationPreferences) *UserNotificationPreferences {
	if preference == nil {
		return defaultUserNotificationPreferences(userID)
	}
	normalized := *preference
	normalized.UserID = userID
	normalized.UsageReportEnabled = !normalized.UsageReportDisabled
	normalized.EmailReminderPolicy = normalizeEmailReminderPolicy(normalized.EmailReminderPolicy)
	if normalized.EmailReminderPolicy != EmailReminderPolicySnooze {
		normalized.EmailReminderUntil = 0
	}
	return &normalized
}

func normalizeEmailReminderPolicy(policy string) string {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case EmailReminderPolicySnooze:
		return EmailReminderPolicySnooze
	case EmailReminderPolicyOff:
		return EmailReminderPolicyOff
	default:
		return EmailReminderPolicyNormal
	}
}
