package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUserNotificationPreferenceDefaultsAndIndependentSwitches(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "one@example.com", Verified: false}},
	}
	service := NewUserNotificationService(store)
	now := beijingTime(2026, 12, 16, 10, 0)

	preferences, err := service.GetPreferences(context.Background(), 1)
	require.NoError(t, err)
	require.True(t, preferences.UsageReportEnabled)
	require.False(t, preferences.UsageReportDisabled)
	require.Equal(t, EmailReminderPolicyNormal, preferences.EmailReminderPolicy)

	preferences, err = service.SetUsageReportEnabled(context.Background(), 1, false, now)
	require.NoError(t, err)
	require.False(t, preferences.UsageReportEnabled)
	require.True(t, preferences.UsageReportDisabled)

	state, err := service.ApplyEmailReminderAction(context.Background(), 1, EmailReminderActionSnoozeToday, now)
	require.NoError(t, err)
	require.Equal(t, EmailReminderPolicySnooze, state.Policy)
	preferences, err = service.GetPreferences(context.Background(), 1)
	require.NoError(t, err)
	require.False(t, preferences.UsageReportEnabled)
	require.Equal(t, EmailReminderPolicySnooze, preferences.EmailReminderPolicy)

	preferences, err = service.SetUsageReportEnabled(context.Background(), 1, true, now.Add(time.Minute))
	require.NoError(t, err)
	require.True(t, preferences.UsageReportEnabled)
	require.Equal(t, EmailReminderPolicySnooze, preferences.EmailReminderPolicy)
}

func TestEmailBindingPromptPoliciesAndExpiry(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID: 1,
		Status: StatusActive,
		ExtraEmails: []NotifyEmailEntry{
			{Email: "disabled@example.com", Verified: true, Disabled: true},
			{Email: "unverified@example.com", Verified: false},
		},
	}
	service := NewUserNotificationService(store)
	now := beijingTime(2026, 12, 16, 10, 0)

	state, err := service.GetEmailBindingPrompt(context.Background(), 1, now)
	require.NoError(t, err)
	require.True(t, state.NeedsBinding)
	require.True(t, state.ShouldPrompt)
	require.Equal(t, EmailReminderPolicyNormal, state.Policy)
	require.Empty(t, state.VerifiedEmails)

	state, err = service.ApplyEmailReminderAction(context.Background(), 1, EmailReminderActionSnoozeToday, now)
	require.NoError(t, err)
	nextMidnight := beijingTime(2026, 12, 17, 0, 0)
	require.Equal(t, EmailReminderPolicySnooze, state.Policy)
	require.Equal(t, nextMidnight.Unix(), state.Until)
	require.False(t, state.ShouldPrompt)

	state, err = service.GetEmailBindingPrompt(context.Background(), 1, nextMidnight.Add(-time.Second))
	require.NoError(t, err)
	require.False(t, state.ShouldPrompt)
	state, err = service.GetEmailBindingPrompt(context.Background(), 1, nextMidnight)
	require.NoError(t, err)
	require.True(t, state.ShouldPrompt)

	state, err = service.ApplyEmailReminderAction(context.Background(), 1, EmailReminderActionSnoozeWeek, now)
	require.NoError(t, err)
	require.Equal(t, EmailReminderPolicySnooze, state.Policy)
	require.Equal(t, now.Add(7*24*time.Hour).Unix(), state.Until)
	require.False(t, state.ShouldPrompt)

	state, err = service.ApplyEmailReminderAction(context.Background(), 1, EmailReminderActionOff, now)
	require.NoError(t, err)
	require.Equal(t, EmailReminderPolicyOff, state.Policy)
	require.False(t, state.ShouldPrompt)

	state, err = service.ApplyEmailReminderAction(context.Background(), 1, EmailReminderActionReset, now)
	require.NoError(t, err)
	require.Equal(t, EmailReminderPolicyNormal, state.Policy)
	require.True(t, state.ShouldPrompt)

	_, err = service.ApplyEmailReminderAction(context.Background(), 1, "unknown", now)
	require.ErrorIs(t, err, ErrEmailReminderActionInvalid)
}

func TestEmailBindingPromptResetsReminderPolicyOnceRecipientVerified(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "verified@example.com", Verified: true}},
	}
	store.prefs[1] = &UserNotificationPreferences{
		UserID:              1,
		UsageReportDisabled: true,
		UsageReportEnabled:  false,
		EmailReminderPolicy: EmailReminderPolicySnooze,
		EmailReminderUntil:  beijingTime(2026, 12, 20, 0, 0).Unix(),
	}
	service := NewUserNotificationService(store)
	now := beijingTime(2026, 12, 16, 10, 0)

	state, err := service.GetEmailBindingPrompt(context.Background(), 1, now)
	require.NoError(t, err)
	require.False(t, state.NeedsBinding)
	require.False(t, state.ShouldPrompt)
	require.Equal(t, EmailReminderPolicyNormal, state.Policy)
	require.Zero(t, state.Until)
	require.Equal(t, []string{"verified@example.com"}, state.VerifiedEmails)

	preferences, err := service.GetPreferences(context.Background(), 1)
	require.NoError(t, err)
	require.False(t, preferences.UsageReportEnabled)
	require.True(t, preferences.UsageReportDisabled)
	require.Equal(t, EmailReminderPolicyNormal, preferences.EmailReminderPolicy)
	require.Zero(t, preferences.EmailReminderUntil)
}

func TestEmailBindingPromptMissingUser(t *testing.T) {
	store := newFakeDailyUsageStore()
	service := NewUserNotificationService(store)
	_, err := service.GetEmailBindingPrompt(context.Background(), 42, time.Now())
	require.ErrorIs(t, err, ErrDailyUsageUserNotFound)
}
