package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func beijingTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, dailyUsageLocation)
}

func int64Pointer(value int64) *int64 {
	return &value
}

func mapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func TestDailyUsageReportServiceGeneratesSnapshotAndDeliversLocalizedEmail(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:   1,
		Username: "张明",
		Email:    "primary@example.com",
		Status:   StatusActive,
		ExtraEmails: []NotifyEmailEntry{
			{Email: "a@example.com", Verified: true},
			{Email: "b@example.com", Verified: true},
			{Email: "A@example.com", Verified: true},
			{Email: "disabled@example.com", Verified: true, Disabled: true},
			{Email: "unverified@example.com", Verified: false},
		},
	}
	store.contacts[2] = DailyUsageUserContact{
		UserID:      2,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "two@example.com", Verified: true}},
	}
	store.contacts[3] = DailyUsageUserContact{
		UserID:      3,
		Status:      "disabled",
		ExtraEmails: []NotifyEmailEntry{{Email: "three@example.com", Verified: true}},
	}
	store.prefs[2] = &UserNotificationPreferences{
		UserID:              2,
		UsageReportDisabled: true,
		UsageReportEnabled:  false,
		EmailReminderPolicy: EmailReminderPolicyNormal,
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 16, 1, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(1), GroupName: "VIP", RequestCount: 2,
			WalletCost: 1.2, SubscriptionUsage: 0.3, TotalCost: 1.5, TotalTokens: 100,
		}},
		{At: beijingTime(2026, 12, 16, 12, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(2), GroupName: "Default", RequestCount: 1,
			WalletCost: 0.5, TotalCost: 0.5, TotalTokens: 50,
		}},
		{At: beijingTime(2026, 12, 16, 22, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(1), GroupName: "VIP", RequestCount: 9,
			WalletCost: 9, TotalCost: 9, TotalTokens: 900,
		}},
		{At: beijingTime(2026, 12, 16, 12, 0), Row: DailyUsageAggregateRow{
			UserID: 2, GroupID: int64Pointer(1), GroupName: "VIP", RequestCount: 1,
			WalletCost: 1, TotalCost: 1, TotalTokens: 10,
		}},
		{At: beijingTime(2026, 12, 16, 12, 0), Row: DailyUsageAggregateRow{
			UserID: 3, GroupID: int64Pointer(1), GroupName: "VIP", RequestCount: 1,
			WalletCost: 1, TotalCost: 1, TotalTokens: 10,
		}},
	}
	settings := &fakeUsageSettingReader{values: map[string]string{
		notificationEmailLocaleUserKeyPrefix + "1": "zh-CN",
		SettingKeySiteName:                         "测试站点",
		SettingKeyQuotaDisplayType:                 "CNY",
		SettingKeyUSDToCNYRate:                     "7",
	}}
	sender := newFakeUsageEmailSender()
	reportService := NewDailyUsageReportService(store, settings, sender, nil, nil)
	now := beijingTime(2026, 12, 16, 22, 1)

	reportService.RunOnce(context.Background(), now)

	store.mu.Lock()
	require.Len(t, store.reports, 1)
	var report *DailyUsageReport
	for _, stored := range store.reports {
		report = cloneFakeReport(stored.Report)
	}
	run := store.runs["2026-12-16"]
	store.mu.Unlock()

	require.NotNil(t, report)
	require.Equal(t, int64(1), report.UserID)
	require.Equal(t, "2026-12-16", report.ReportDate)
	require.Equal(t, int64(3), report.RequestCount)
	require.InDelta(t, 1.7, report.WalletCost, 1e-9)
	require.InDelta(t, 0.3, report.SubscriptionUsage, 1e-9)
	require.InDelta(t, 2.0, report.TotalCost, 1e-9)
	require.Equal(t, int64(150), report.TotalTokens)
	require.Len(t, report.Groups, 2)
	require.Equal(t, "VIP", report.Groups[0].Group)
	require.Equal(t, "Default", report.Groups[1].Group)
	require.Equal(t, DailyUsageReportStatusSent, report.Status)
	require.NotNil(t, run)
	require.Equal(t, DailyUsageRunStatusFinished, run.Status)

	calls := sender.snapshotCalls()
	require.Len(t, calls, 2)
	require.Equal(t, "a@example.com", calls[0].Recipient)
	require.Equal(t, "b@example.com", calls[1].Recipient)
	for _, call := range calls {
		require.Equal(t, EmailPurposeUsage, call.Purpose)
		require.Equal(t, "zh", call.Locale)
		require.Equal(t, "3", call.Variables["request_count"])
		require.Equal(t, "¥14.00", call.Variables["quota"])
		require.Equal(t, "150", call.Variables["total_tokens"])
		require.Contains(t, call.Variables["quota_note"], "¥11.90")
		require.Contains(t, call.Variables["quota_note"], "¥2.10")
		require.Contains(t, call.Variables["quota_note"], "¥14.00")
		require.Contains(t, call.Variables["date_range"], "2026-12-16 00:00–22:00")
		require.Equal(t, "测试站点", call.Variables["site_name"])
		require.Equal(t, "张明", call.Variables["recipient_name"])
		_, hasUsageTableVariable := call.Variables["usage_table"]
		require.False(t, hasUsageTableVariable)
		require.Equal(t, []string{"usage_table"}, mapKeys(call.TrustedHTML))
		require.Contains(t, call.TrustedHTML["usage_table"], "VIP")
		require.Contains(t, call.TrustedHTML["usage_table"], "Default")
	}
	require.Equal(t, "a@example.com", calls[0].Variables["recipient_email"])
	require.Equal(t, "b@example.com", calls[1].Variables["recipient_email"])

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 2))
	require.Len(t, sender.snapshotCalls(), 2)
}

func TestDailyUsageReportRetriesOnlyFailedRecipientAgainstStoredSnapshot(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID: 1,
		Status: StatusActive,
		ExtraEmails: []NotifyEmailEntry{
			{Email: "a@example.com", Verified: true},
			{Email: "b@example.com", Verified: true},
		},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 16, 10, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(1), GroupName: "Default", RequestCount: 3,
			WalletCost: 2, TotalCost: 2, TotalTokens: 150,
		}},
	}
	sender := newFakeUsageEmailSender()
	sender.remainingFailures["a@example.com"] = 2
	reportService := NewDailyUsageReportService(store, nil, sender, nil, nil)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 1))
	require.Len(t, sender.snapshotCalls(), 2)
	store.mu.Lock()
	store.usageRows = append(store.usageRows, fakeUsageRow{
		At: beijingTime(2026, 12, 16, 20, 0),
		Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(1), GroupName: "Default", RequestCount: 99,
			WalletCost: 99, TotalCost: 99, TotalTokens: 9900,
		},
	})
	require.Equal(t, DailyUsageReportStatusRetry, store.reports[1].Report.Status)
	store.mu.Unlock()

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 5))
	require.Len(t, sender.snapshotCalls(), 2)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 7))
	require.Len(t, sender.snapshotCalls(), 3)
	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 23))
	calls := sender.snapshotCalls()
	require.Len(t, calls, 4)
	for _, call := range calls {
		if call.Recipient == "a@example.com" {
			require.Equal(t, "3", call.Variables["request_count"])
			require.Equal(t, "$2.00", call.Variables["quota"])
			require.Equal(t, "150", call.Variables["total_tokens"])
		}
	}
	store.mu.Lock()
	report := cloneFakeReport(store.reports[1].Report)
	recipients := append([]DailyUsageReportRecipient(nil), store.recipients[1]...)
	store.mu.Unlock()
	require.Equal(t, DailyUsageReportStatusSent, report.Status)
	require.Equal(t, 3, recipients[0].Attempts)
	require.Equal(t, DailyUsageRecipientStatusSent, recipients[0].Status)
	require.Equal(t, 1, recipients[1].Attempts)
	require.Equal(t, DailyUsageRecipientStatusSent, recipients[1].Status)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 23, 30))
	require.Len(t, sender.snapshotCalls(), 4)
}

func TestDailyUsageReportMarksRecipientFailedAtAttemptLimit(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "fail@example.com", Verified: true}},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 16, 10, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupName: "Default", RequestCount: 1, TotalCost: 1, TotalTokens: 10,
		}},
	}
	sender := newFakeUsageEmailSender()
	sender.permanentFailures["fail@example.com"] = errors.New("smtp unavailable")
	reportService := NewDailyUsageReportService(store, nil, sender, nil, nil)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 1))
	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 7))
	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 23))
	require.Len(t, sender.snapshotCalls(), 3)

	store.mu.Lock()
	report := cloneFakeReport(store.reports[1].Report)
	recipients := append([]DailyUsageReportRecipient(nil), store.recipients[1]...)
	store.mu.Unlock()
	require.Equal(t, DailyUsageReportStatusFailed, report.Status)
	require.Equal(t, DailyUsageRecipientStatusFailed, recipients[0].Status)
	require.Equal(t, 3, recipients[0].Attempts)
	require.Contains(t, recipients[0].LastError, "smtp unavailable")

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 17, 9, 0))
	require.Len(t, sender.snapshotCalls(), 3)
}

func TestDailyUsageGenerationBeforeWindowOnlyRecoversYesterday(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "one@example.com", Verified: true}},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 15, 10, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupName: "Default", RequestCount: 1, TotalCost: 1, TotalTokens: 10,
		}},
		{At: beijingTime(2026, 12, 16, 10, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupName: "Default", RequestCount: 2, TotalCost: 2, TotalTokens: 20,
		}},
	}
	sender := newFakeUsageEmailSender()
	reportService := NewDailyUsageReportService(store, nil, sender, nil, nil)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 21, 0))
	store.mu.Lock()
	require.Empty(t, store.reports)
	require.Empty(t, store.runs)
	store.runs["2026-12-15"] = &fakeReportRun{
		Status:         DailyUsageRunStatusRunning,
		Attempts:       1,
		LeaseOwner:     "peer",
		LeaseExpiresAt: beijingTime(2026, 12, 16, 21, 10),
		StartedAt:      beijingTime(2026, 12, 15, 22, 0),
	}
	store.mu.Unlock()
	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 21, 1))
	store.mu.Lock()
	require.Empty(t, store.reports)
	store.runs["2026-12-15"].LeaseExpiresAt = beijingTime(2026, 12, 16, 20, 59)
	store.mu.Unlock()

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 21, 2))
	store.mu.Lock()
	require.Len(t, store.reports, 1)
	recovered := store.reports[1].Report
	recoveredRun := *store.runs["2026-12-15"]
	store.mu.Unlock()
	require.Equal(t, "2026-12-15", recovered.ReportDate)
	require.Equal(t, beijingTime(2026, 12, 15, 0, 0), recovered.WindowStart)
	require.Equal(t, beijingTime(2026, 12, 15, 22, 0), recovered.WindowEnd)
	require.Equal(t, DailyUsageRunStatusFinished, recoveredRun.Status)

	reportService.RunOnce(context.Background(), beijingTime(2026, 12, 16, 22, 0))
	store.mu.Lock()
	require.Len(t, store.reports, 2)
	today := store.reports[2].Report
	todayRun := *store.runs["2026-12-16"]
	store.mu.Unlock()
	require.Equal(t, "2026-12-16", today.ReportDate)
	require.Equal(t, beijingTime(2026, 12, 16, 0, 0), today.WindowStart)
	require.Equal(t, beijingTime(2026, 12, 16, 22, 0), today.WindowEnd)
	require.Equal(t, DailyUsageRunStatusFinished, todayRun.Status)
}

func TestDisablingUsageReportCancelsUnsentSnapshotAndKeepsReminderPolicy(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "one@example.com", Verified: true}},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 16, 10, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupName: "Default", RequestCount: 1, TotalCost: 1, TotalTokens: 10,
		}},
	}
	sender := newFakeUsageEmailSender()
	sender.permanentFailures["one@example.com"] = errors.New("temporary")
	reportService := NewDailyUsageReportService(store, nil, sender, nil, nil)
	now := beijingTime(2026, 12, 16, 22, 1)
	reportService.RunOnce(context.Background(), now)
	require.Len(t, sender.snapshotCalls(), 1)

	store.mu.Lock()
	store.prefs[1] = &UserNotificationPreferences{
		UserID:              1,
		UsageReportDisabled: false,
		UsageReportEnabled:  true,
		EmailReminderPolicy: EmailReminderPolicySnooze,
		EmailReminderUntil:  now.Add(7 * 24 * time.Hour).Unix(),
	}
	store.mu.Unlock()
	preferenceService := NewUserNotificationService(store)
	preferences, err := preferenceService.SetUsageReportEnabled(context.Background(), 1, false, now.Add(time.Minute))
	require.NoError(t, err)
	require.False(t, preferences.UsageReportEnabled)
	require.Equal(t, EmailReminderPolicySnooze, preferences.EmailReminderPolicy)
	store.mu.Lock()
	require.Equal(t, DailyUsageReportStatusCancelled, store.reports[1].Report.Status)
	store.mu.Unlock()

	reportService.RunOnce(context.Background(), now.Add(10*time.Minute))
	require.Len(t, sender.snapshotCalls(), 1)
	store.mu.Lock()
	require.Equal(t, DailyUsageReportStatusCancelled, store.reports[1].Report.Status)
	store.mu.Unlock()
}

func TestSendManualUsageReportAggregatesLiveWithoutSnapshot(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID: 1,
		Status: StatusActive,
		ExtraEmails: []NotifyEmailEntry{
			{Email: "a@example.com", Verified: true},
			{Email: "b@example.com", Verified: true},
		},
	}
	store.contacts[2] = DailyUsageUserContact{
		UserID:      2,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "unverified@example.com", Verified: false}},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 14, 9, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(1), GroupName: "Alpha", RequestCount: 2,
			WalletCost: 1.1, SubscriptionUsage: 0.4, TotalCost: 1.5, TotalTokens: 120,
		}},
		{At: beijingTime(2026, 12, 15, 9, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupID: int64Pointer(2), GroupName: "Beta", RequestCount: 1,
			WalletCost: 0.5, TotalCost: 0.5, TotalTokens: 80,
		}},
	}
	sender := newFakeUsageEmailSender()
	sender.permanentFailures["b@example.com"] = errors.New("rejected")
	settings := &fakeUsageSettingReader{values: map[string]string{SettingKeySiteName: "Sub2API"}}
	reportService := NewDailyUsageReportService(store, settings, sender, nil, nil)
	start := beijingTime(2026, 12, 14, 0, 0)
	end := beijingTime(2026, 12, 16, 0, 0)
	now := beijingTime(2026, 12, 16, 12, 0)

	result, err := reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 1,
		Start:  start,
		End:    end,
	}, now)
	require.NoError(t, err)
	require.Equal(t, []string{"a@example.com", "b@example.com"}, result.Recipients)
	require.Equal(t, 1, result.Sent)
	require.Equal(t, 1, result.Failed)
	require.Equal(t, int64(3), result.RequestCount)
	require.InDelta(t, 1.6, result.WalletCost, 1e-9)
	require.InDelta(t, 0.4, result.SubscriptionUsage, 1e-9)
	require.InDelta(t, 2.0, result.TotalCost, 1e-9)
	require.Equal(t, int64(200), result.TotalTokens)
	require.Len(t, result.Groups, 2)
	require.Equal(t, start, result.WindowStart)
	require.Equal(t, end, result.WindowEnd)
	store.mu.Lock()
	require.Empty(t, store.reports)
	require.Empty(t, store.runs)
	require.NotEmpty(t, store.aggregateCalls)
	lastCall := store.aggregateCalls[len(store.aggregateCalls)-1]
	store.mu.Unlock()
	require.NotNil(t, lastCall.UserID)
	require.Equal(t, int64(1), *lastCall.UserID)
	require.Equal(t, start, lastCall.Start)
	require.Equal(t, end, lastCall.End)

	calls := sender.snapshotCalls()
	require.Len(t, calls, 2)
	require.Contains(t, calls[0].Variables["footer"], "Sent on demand by an administrator")
	require.Contains(t, calls[0].Variables["date_range"], "2026-12-14 00:00")

	reportService.RunOnce(context.Background(), now.Add(time.Minute))
	store.mu.Lock()
	require.Empty(t, store.reports)
	require.Empty(t, store.runs)
	store.mu.Unlock()
}

func TestSendManualUsageReportValidationErrors(t *testing.T) {
	store := newFakeDailyUsageStore()
	store.contacts[1] = DailyUsageUserContact{
		UserID:      1,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "one@example.com", Verified: true}},
	}
	store.contacts[2] = DailyUsageUserContact{
		UserID:      2,
		Status:      StatusActive,
		ExtraEmails: []NotifyEmailEntry{{Email: "unverified@example.com", Verified: false}},
	}
	store.usageRows = []fakeUsageRow{
		{At: beijingTime(2026, 12, 1, 9, 0), Row: DailyUsageAggregateRow{
			UserID: 1, GroupName: "Default", RequestCount: 1, TotalCost: 1, TotalTokens: 10,
		}},
	}
	reportService := NewDailyUsageReportService(store, nil, newFakeUsageEmailSender(), nil, nil)
	now := beijingTime(2026, 12, 16, 12, 0)

	_, err := reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 1, Start: now.Add(-32 * 24 * time.Hour), End: now,
	}, now)
	require.ErrorIs(t, err, ErrDailyUsageRangeTooLarge)

	_, err = reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 1, Start: now, End: now.Add(-time.Hour),
	}, now)
	require.ErrorIs(t, err, ErrDailyUsageInvalidRange)

	_, err = reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 1, Start: beijingTime(2026, 12, 10, 0, 0), End: beijingTime(2026, 12, 11, 0, 0),
	}, now)
	require.ErrorIs(t, err, ErrDailyUsageNoUsage)

	_, err = reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 2, Start: beijingTime(2026, 12, 1, 0, 0), End: beijingTime(2026, 12, 2, 0, 0),
	}, now)
	require.ErrorIs(t, err, ErrDailyUsageNoRecipient)

	_, err = reportService.SendManualReport(context.Background(), DailyUsageReportSendInput{
		UserID: 99, Start: now.Add(-time.Hour), End: now,
	}, now)
	require.ErrorIs(t, err, ErrDailyUsageUserNotFound)
}

func TestDailyUsageEmailDisplaySettingsAndEscaping(t *testing.T) {
	report := &DailyUsageReport{
		UserID:            1,
		ReportDate:        "2026-12-16",
		WindowStart:       beijingTime(2026, 12, 16, 0, 0),
		WindowEnd:         beijingTime(2026, 12, 16, 22, 0),
		RequestCount:      1234,
		WalletCost:        1.7,
		SubscriptionUsage: 0.3,
		TotalCost:         2.0,
		TotalTokens:       1234567,
		Groups: []DailyUsageGroupBreakdown{
			{
				Group: "<script>alert(1)</script>", RequestCount: 1000,
				TotalCost: 1.5, TotalTokens: 900000,
			},
		},
	}
	contact := &DailyUsageUserContact{UserID: 1, Username: "Alex"}
	baseSettings := map[string]string{
		SettingKeySiteName:                        "Sub2API",
		SettingKeyQuotaDisplayType:                "CNY",
		SettingKeyUSDToCNYRate:                    "7",
		SettingKeyPaymentSubscriptionUSDToCNYRate: "6.5",
	}
	settingService := &DailyUsageReportService{settingRepo: &fakeUsageSettingReader{values: baseSettings}}
	display := settingService.loadQuotaDisplay(context.Background())
	require.Equal(t, "CNY", display.DisplayType)
	require.Equal(t, "¥", display.Symbol)
	require.Equal(t, 7.0, display.Rate)

	inputZh := buildDailyUsageEmailInput(report, contact, "recipient@example.com", "zh-CN", display, "测试站点", time.Now(), false)
	require.Equal(t, "zh", inputZh.Locale)
	require.Equal(t, "¥14.00", inputZh.Variables["quota"])
	require.Contains(t, inputZh.Variables["greeting"], "Alex")
	require.Contains(t, inputZh.Variables["quota_note"], "¥11.90")
	require.Contains(t, inputZh.Variables["quota_note"], "¥2.10")
	require.Equal(t, "1,234", inputZh.Variables["request_count"])
	require.Equal(t, "1,234,567", inputZh.Variables["total_tokens"])
	require.Contains(t, inputZh.TrustedHTML["usage_table"], "&lt;script&gt;alert(1)&lt;/script&gt;")
	require.NotContains(t, inputZh.TrustedHTML["usage_table"], "<script>")
	require.NotContains(t, inputZh.Variables, "usage_table")

	customService := &DailyUsageReportService{settingRepo: &fakeUsageSettingReader{values: map[string]string{
		SettingKeyQuotaDisplayType:           "CUSTOM",
		SettingKeyCustomCurrencySymbol:       "CC",
		SettingKeyCustomCurrencyExchangeRate: "2.5",
	}}}
	customDisplay := customService.loadQuotaDisplay(context.Background())
	require.Equal(t, "CC", customDisplay.Symbol)
	require.Equal(t, 2.5, customDisplay.Rate)
	require.Equal(t, "CC5.00", customDisplay.Format(2.0))

	tokensService := &DailyUsageReportService{settingRepo: &fakeUsageSettingReader{values: map[string]string{
		SettingKeyQuotaDisplayType: "TOKENS",
	}}}
	tokensDisplay := tokensService.loadQuotaDisplay(context.Background())
	require.Equal(t, "2.00", tokensDisplay.Format(2.0))

	fallbackSettings := &fakeUsageSettingReader{values: map[string]string{
		SettingKeyQuotaDisplayType:                "CNY",
		SettingKeyPaymentSubscriptionUSDToCNYRate: "7.2",
	}}
	fallbackDisplay := (&DailyUsageReportService{settingRepo: fallbackSettings}).loadQuotaDisplay(context.Background())
	require.Equal(t, 7.2, fallbackDisplay.Rate)
}
