package service

import (
	"context"
	"strings"
	"time"
)

func (s *UserNotificationService) GetEmailBindingPrompt(ctx context.Context, userID int64, now time.Time) (*EmailBindingPromptState, error) {
	contact, err := s.repo.GetUserContact(ctx, userID)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, ErrDailyUsageUserNotFound
	}
	preference, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.evaluateEmailBindingPrompt(ctx, userID, contact, preference, now)
}

func (s *UserNotificationService) ApplyEmailReminderAction(ctx context.Context, userID int64, action string, now time.Time) (*EmailBindingPromptState, error) {
	now = DailyUsageNow(now)
	policy, until, err := emailReminderActionDecision(action, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ApplyEmailReminderAction(ctx, userID, policy, until, now); err != nil {
		return nil, err
	}
	return s.GetEmailBindingPrompt(ctx, userID, now)
}

func emailReminderActionDecision(action string, now time.Time) (string, int64, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case EmailReminderActionSnoozeToday:
		day, err := time.ParseInLocation("2006-01-02", DailyUsageDate(now), dailyUsageLocation)
		if err != nil {
			return "", 0, err
		}
		return EmailReminderPolicySnooze, day.AddDate(0, 0, 1).Unix(), nil
	case EmailReminderActionSnoozeWeek:
		return EmailReminderPolicySnooze, now.Add(7 * 24 * time.Hour).Unix(), nil
	case EmailReminderActionOff:
		return EmailReminderPolicyOff, 0, nil
	case EmailReminderActionReset:
		return EmailReminderPolicyNormal, 0, nil
	default:
		return "", 0, ErrEmailReminderActionInvalid
	}
}

func (s *UserNotificationService) evaluateEmailBindingPrompt(
	ctx context.Context,
	userID int64,
	contact *DailyUsageUserContact,
	preference *UserNotificationPreferences,
	now time.Time,
) (*EmailBindingPromptState, error) {
	recipients := verifiedNotificationRecipients(contact.ExtraEmails)
	policy := preference.EmailReminderPolicy
	until := preference.EmailReminderUntil
	state := &EmailBindingPromptState{
		VerifiedEmails: recipients,
		Policy:         policy,
		Until:          until,
	}
	if len(recipients) > 0 {
		if policy != EmailReminderPolicyNormal || until != 0 {
			if err := s.repo.ApplyEmailReminderAction(ctx, userID, EmailReminderPolicyNormal, 0, now); err != nil {
				return nil, err
			}
			state.Policy = EmailReminderPolicyNormal
			state.Until = 0
		}
		return state, nil
	}
	state.NeedsBinding = true
	switch policy {
	case EmailReminderPolicyOff:
		state.ShouldPrompt = false
	case EmailReminderPolicySnooze:
		state.ShouldPrompt = until <= now.Unix()
	default:
		state.ShouldPrompt = true
	}
	return state, nil
}

func verifiedNotificationRecipients(entries []NotifyEmailEntry) []string {
	recipients := make([]string, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.Disabled || !entry.Verified {
			continue
		}
		email := strings.TrimSpace(entry.Email)
		if email == "" {
			continue
		}
		key := strings.ToLower(email)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		recipients = append(recipients, email)
	}
	return recipients
}
