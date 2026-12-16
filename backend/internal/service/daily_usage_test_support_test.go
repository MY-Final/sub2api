package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

type fakeUsageRow struct {
	At  time.Time
	Row DailyUsageAggregateRow
}

type fakeStoredReport struct {
	Report    *DailyUsageReport
	UpdatedAt time.Time
}

type fakeReportRun struct {
	Status         string
	Attempts       int
	LeaseOwner     string
	LeaseExpiresAt time.Time
	StartedAt      time.Time
	FinishedAt     *time.Time
	LastError      string
}

type fakeAggregateCall struct {
	Start  time.Time
	End    time.Time
	UserID *int64
}

type fakeDailyUsageStore struct {
	mu              sync.Mutex
	prefs           map[int64]*UserNotificationPreferences
	contacts        map[int64]DailyUsageUserContact
	usageRows       []fakeUsageRow
	runs            map[string]*fakeReportRun
	reports         map[int64]*fakeStoredReport
	recipients      map[int64][]DailyUsageReportRecipient
	nextReportID    int64
	nextRecipientID int64
	aggregateCalls  []fakeAggregateCall
	cleanupCalls    []string
}

func newFakeDailyUsageStore() *fakeDailyUsageStore {
	return &fakeDailyUsageStore{
		prefs:           make(map[int64]*UserNotificationPreferences),
		contacts:        make(map[int64]DailyUsageUserContact),
		runs:            make(map[string]*fakeReportRun),
		reports:         make(map[int64]*fakeStoredReport),
		recipients:      make(map[int64][]DailyUsageReportRecipient),
		nextReportID:    1,
		nextRecipientID: 1,
	}
}

func (f *fakeDailyUsageStore) GetPreference(_ context.Context, userID int64) (*UserNotificationPreferences, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pref := f.prefs[userID]; pref != nil {
		copy := *pref
		return &copy, nil
	}
	return defaultUserNotificationPreferences(userID), nil
}

func (f *fakeDailyUsageStore) SetUsageReportDisabled(_ context.Context, userID int64, disabled bool, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	pref := f.prefs[userID]
	if pref == nil {
		pref = defaultUserNotificationPreferences(userID)
		f.prefs[userID] = pref
	}
	pref.UsageReportDisabled = disabled
	pref.UsageReportEnabled = !disabled
	pref.UpdatedAt = now
	if disabled {
		for _, stored := range f.reports {
			userIDInReport := stored.Report.UserID
			if userIDInReport == userID && (stored.Report.Status == DailyUsageReportStatusPending || stored.Report.Status == DailyUsageReportStatusRetry) {
				stored.Report.Status = DailyUsageReportStatusCancelled
				stored.Report.NextAttemptAt = nil
				stored.UpdatedAt = now
			}
		}
	}
	return nil
}

func (f *fakeDailyUsageStore) ApplyEmailReminderAction(_ context.Context, userID int64, policy string, until int64, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	pref := f.prefs[userID]
	if pref == nil {
		pref = defaultUserNotificationPreferences(userID)
		f.prefs[userID] = pref
	}
	pref.EmailReminderPolicy = policy
	pref.EmailReminderUntil = until
	pref.UpdatedAt = now
	return nil
}

func (f *fakeDailyUsageStore) GetUserContact(_ context.Context, userID int64) (*DailyUsageUserContact, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	contact, ok := f.contacts[userID]
	if !ok {
		return nil, nil
	}
	contact.ExtraEmails = append([]NotifyEmailEntry(nil), contact.ExtraEmails...)
	return &contact, nil
}

func (f *fakeDailyUsageStore) LoadPreferences(_ context.Context, userIDs []int64) (map[int64]*UserNotificationPreferences, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make(map[int64]*UserNotificationPreferences)
	for _, userID := range userIDs {
		if pref := f.prefs[userID]; pref != nil {
			copy := *pref
			result[userID] = &copy
		}
	}
	return result, nil
}

func (f *fakeDailyUsageStore) LoadUserContacts(_ context.Context, userIDs []int64) (map[int64]DailyUsageUserContact, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make(map[int64]DailyUsageUserContact)
	for _, userID := range userIDs {
		if contact, ok := f.contacts[userID]; ok {
			contact.ExtraEmails = append([]NotifyEmailEntry(nil), contact.ExtraEmails...)
			result[userID] = contact
		}
	}
	return result, nil
}

func (f *fakeDailyUsageStore) AggregateUsageByUserAndGroup(_ context.Context, start, end time.Time, userID *int64) ([]DailyUsageAggregateRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	call := fakeAggregateCall{Start: start, End: end}
	if userID != nil {
		value := *userID
		call.UserID = &value
	}
	f.aggregateCalls = append(f.aggregateCalls, call)
	result := make([]DailyUsageAggregateRow, 0)
	for _, row := range f.usageRows {
		if row.At.Before(start) || !row.At.Before(end) {
			continue
		}
		if userID != nil && row.Row.UserID != *userID {
			continue
		}
		copy := row.Row
		if row.Row.GroupID != nil {
			groupID := *row.Row.GroupID
			copy.GroupID = &groupID
		}
		result = append(result, copy)
	}
	return result, nil
}

func (f *fakeDailyUsageStore) ClaimReportRun(_ context.Context, date string, owner string, now, leaseUntil time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	run := f.runs[date]
	if run == nil {
		f.runs[date] = &fakeReportRun{
			Status:         DailyUsageRunStatusRunning,
			Attempts:       1,
			LeaseOwner:     owner,
			LeaseExpiresAt: leaseUntil,
			StartedAt:      now,
		}
		return true, nil
	}
	if run.Status == DailyUsageRunStatusFinished {
		return false, nil
	}
	if run.Status == DailyUsageRunStatusRunning && run.LeaseExpiresAt.After(now) {
		return false, nil
	}
	run.Status = DailyUsageRunStatusRunning
	run.Attempts++
	run.LeaseOwner = owner
	run.LeaseExpiresAt = leaseUntil
	run.StartedAt = now
	run.FinishedAt = nil
	run.LastError = ""
	return true, nil
}

func (f *fakeDailyUsageStore) FinalizeReportRun(_ context.Context, date string, failed bool, lastError string, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	run := f.runs[date]
	if run == nil {
		return errors.New("run not found")
	}
	if failed {
		run.Status = DailyUsageRunStatusFailed
	} else {
		run.Status = DailyUsageRunStatusFinished
	}
	run.LastError = lastError
	run.FinishedAt = &now
	return nil
}

func (f *fakeDailyUsageStore) ReportRunNeedsRecovery(_ context.Context, date string, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	run := f.runs[date]
	if run == nil {
		return false, nil
	}
	if run.Status == DailyUsageRunStatusFailed {
		return true, nil
	}
	return run.Status == DailyUsageRunStatusRunning && !run.LeaseExpiresAt.After(now), nil
}

func (f *fakeDailyUsageStore) SaveDailyUsageReport(_ context.Context, report *DailyUsageReport, recipients []string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, stored := range f.reports {
		if stored.Report.UserID == report.UserID && stored.Report.ReportDate == report.ReportDate {
			return false, nil
		}
	}
	copy := cloneFakeReport(report)
	copy.ID = f.nextReportID
	f.nextReportID++
	if copy.Status == "" {
		copy.Status = DailyUsageReportStatusPending
	}
	f.reports[copy.ID] = &fakeStoredReport{Report: copy, UpdatedAt: report.GeneratedAt}
	for _, email := range recipients {
		recipient := DailyUsageReportRecipient{
			ID:        f.nextRecipientID,
			ReportID:  copy.ID,
			Email:     email,
			Status:    DailyUsageRecipientStatusPending,
			UpdatedAt: report.GeneratedAt,
		}
		f.nextRecipientID++
		f.recipients[copy.ID] = append(f.recipients[copy.ID], recipient)
	}
	return true, nil
}

func (f *fakeDailyUsageStore) ListDueDailyUsageReports(_ context.Context, now time.Time, limit int) ([]*DailyUsageReport, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]int64, 0, len(f.reports))
	for id, stored := range f.reports {
		report := stored.Report
		if report.Status != DailyUsageReportStatusPending && report.Status != DailyUsageReportStatusRetry {
			continue
		}
		if report.NextAttemptAt != nil && report.NextAttemptAt.After(now) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if limit > 0 && len(ids) > limit {
		ids = ids[:limit]
	}
	result := make([]*DailyUsageReport, 0, len(ids))
	for _, id := range ids {
		result = append(result, cloneFakeReport(f.reports[id].Report))
	}
	return result, nil
}

func (f *fakeDailyUsageStore) RecoverStaleDailyUsageReports(_ context.Context, staleBefore, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, stored := range f.reports {
		if stored.Report.Status == DailyUsageReportStatusSending && stored.UpdatedAt.Before(staleBefore) {
			stored.Report.Status = DailyUsageReportStatusRetry
			next := now
			stored.Report.NextAttemptAt = &next
			stored.UpdatedAt = now
		}
	}
	return nil
}

func (f *fakeDailyUsageStore) ClaimDailyUsageReport(_ context.Context, id int64, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := f.reports[id]
	if stored == nil {
		return false, nil
	}
	report := stored.Report
	if report.Status != DailyUsageReportStatusPending && report.Status != DailyUsageReportStatusRetry {
		return false, nil
	}
	if report.NextAttemptAt != nil && report.NextAttemptAt.After(now) {
		return false, nil
	}
	report.Status = DailyUsageReportStatusSending
	report.Attempts++
	stored.UpdatedAt = now
	return true, nil
}

func (f *fakeDailyUsageStore) GetDailyUsageReport(_ context.Context, id int64) (*DailyUsageReport, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := f.reports[id]
	if stored == nil {
		return nil, nil
	}
	return cloneFakeReport(stored.Report), nil
}

func (f *fakeDailyUsageStore) ListDailyUsageReportRecipients(_ context.Context, reportID int64) ([]DailyUsageReportRecipient, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	items := f.recipients[reportID]
	result := make([]DailyUsageReportRecipient, len(items))
	for index := range items {
		result[index] = cloneFakeRecipient(items[index])
	}
	return result, nil
}

func (f *fakeDailyUsageStore) MarkDailyUsageRecipientSent(_ context.Context, recipientID int64, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for reportID := range f.recipients {
		items := f.recipients[reportID]
		for index := range items {
			if items[index].ID != recipientID || items[index].Status != DailyUsageRecipientStatusPending {
				continue
			}
			items[index].Status = DailyUsageRecipientStatusSent
			items[index].Attempts++
			items[index].LastError = ""
			items[index].SentAt = &now
			items[index].UpdatedAt = now
			return nil
		}
	}
	return nil
}

func (f *fakeDailyUsageStore) MarkDailyUsageRecipientFailure(_ context.Context, recipientID int64, final bool, lastError string, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for reportID := range f.recipients {
		items := f.recipients[reportID]
		for index := range items {
			if items[index].ID != recipientID || items[index].Status != DailyUsageRecipientStatusPending {
				continue
			}
			items[index].Attempts++
			items[index].LastError = lastError
			items[index].UpdatedAt = now
			if final {
				items[index].Status = DailyUsageRecipientStatusFailed
			}
			return nil
		}
	}
	return nil
}

func (f *fakeDailyUsageStore) FinishDailyUsageReport(_ context.Context, id int64, status string, nextAttemptAt *time.Time, lastError string, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := f.reports[id]
	if stored == nil {
		return nil
	}
	stored.Report.Status = status
	stored.Report.NextAttemptAt = nextAttemptAt
	stored.Report.LastError = lastError
	if status == DailyUsageReportStatusSent {
		stored.Report.SentAt = &now
	}
	stored.UpdatedAt = now
	return nil
}

func (f *fakeDailyUsageStore) CancelDailyUsageReport(_ context.Context, id int64, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := f.reports[id]
	if stored == nil {
		return nil
	}
	if stored.Report.Status == DailyUsageReportStatusPending ||
		stored.Report.Status == DailyUsageReportStatusRetry ||
		stored.Report.Status == DailyUsageReportStatusSending {
		stored.Report.Status = DailyUsageReportStatusCancelled
		stored.Report.NextAttemptAt = nil
		stored.UpdatedAt = now
	}
	return nil
}

func (f *fakeDailyUsageStore) CleanupDailyUsageReports(_ context.Context, beforeDate string, _ int) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cleanupCalls = append(f.cleanupCalls, beforeDate)
	var removed int64
	for id, stored := range f.reports {
		if stored.Report.ReportDate < beforeDate {
			delete(f.reports, id)
			delete(f.recipients, id)
			removed++
		}
	}
	for date := range f.runs {
		if date < beforeDate {
			delete(f.runs, date)
		}
	}
	return removed, nil
}

func cloneFakeReport(report *DailyUsageReport) *DailyUsageReport {
	if report == nil {
		return nil
	}
	copy := *report
	if report.NextAttemptAt != nil {
		next := *report.NextAttemptAt
		copy.NextAttemptAt = &next
	}
	if report.SentAt != nil {
		sent := *report.SentAt
		copy.SentAt = &sent
	}
	copy.Groups = make([]DailyUsageGroupBreakdown, len(report.Groups))
	for index, group := range report.Groups {
		copy.Groups[index] = group
		if group.GroupID != nil {
			groupID := *group.GroupID
			copy.Groups[index].GroupID = &groupID
		}
	}
	return &copy
}

func cloneFakeRecipient(recipient DailyUsageReportRecipient) DailyUsageReportRecipient {
	copy := recipient
	if recipient.SentAt != nil {
		sent := *recipient.SentAt
		copy.SentAt = &sent
	}
	return copy
}

type fakeUsageEmailSender struct {
	mu                sync.Mutex
	calls             []EmailPurposeSendInput
	remainingFailures map[string]int
	permanentFailures map[string]error
}

func newFakeUsageEmailSender() *fakeUsageEmailSender {
	return &fakeUsageEmailSender{
		remainingFailures: make(map[string]int),
		permanentFailures: make(map[string]error),
	}
}

func (f *fakeUsageEmailSender) SendByPurpose(_ context.Context, input EmailPurposeSendInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	copied := input
	copied.Variables = make(map[string]string, len(input.Variables))
	for key, value := range input.Variables {
		copied.Variables[key] = value
	}
	copied.TrustedHTML = make(map[string]string, len(input.TrustedHTML))
	for key, value := range input.TrustedHTML {
		copied.TrustedHTML[key] = value
	}
	f.calls = append(f.calls, copied)
	if err := f.permanentFailures[input.Recipient]; err != nil {
		return err
	}
	if remaining := f.remainingFailures[input.Recipient]; remaining > 0 {
		f.remainingFailures[input.Recipient] = remaining - 1
		return fmt.Errorf("send failed for %s", input.Recipient)
	}
	return nil
}

func (f *fakeUsageEmailSender) snapshotCalls() []EmailPurposeSendInput {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]EmailPurposeSendInput(nil), f.calls...)
}

type fakeUsageSettingReader struct {
	SettingRepository
	values map[string]string
}

func (f *fakeUsageSettingReader) GetValue(_ context.Context, key string) (string, error) {
	if value, ok := f.values[key]; ok {
		return value, nil
	}
	return "", ErrSettingNotFound
}

func (f *fakeUsageSettingReader) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string)
	for _, key := range keys {
		if value, ok := f.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}
