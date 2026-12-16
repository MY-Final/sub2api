package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type DailyUsageReportService struct {
	repo        DailyUsageReportStore
	settingRepo SettingRepository
	sender      EmailPurposeSender
	lockCache   LeaderLockCache
	db          *sql.DB
	instanceID  string
	now         func() time.Time

	startOnce sync.Once
	stopOnce  sync.Once
	cancel    context.CancelFunc
	wg        sync.WaitGroup

	lastCleanup atomic.Int64
}

func NewDailyUsageReportService(
	repo DailyUsageReportStore,
	settingRepo SettingRepository,
	sender EmailPurposeSender,
	lockCache LeaderLockCache,
	db *sql.DB,
) *DailyUsageReportService {
	return &DailyUsageReportService{
		repo:        repo,
		settingRepo: settingRepo,
		sender:      sender,
		lockCache:   lockCache,
		db:          db,
		instanceID:  newDailyUsageInstanceID(),
		now:         time.Now,
	}
}

func newDailyUsageInstanceID() string {
	hostname, _ := os.Hostname()
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return fmt.Sprintf("%s-%d", hostname, time.Now().UnixNano())
	}
	return hostname + "-" + hex.EncodeToString(suffix)
}

type dailyUsageAggregate struct {
	UserID            int64
	RequestCount      int64
	WalletCost        float64
	SubscriptionUsage float64
	TotalCost         float64
	TotalTokens       int64
	Groups            []DailyUsageGroupBreakdown
	groupIndex        map[string]int
}

func aggregateDailyUsageRows(rows []DailyUsageAggregateRow) map[int64]*dailyUsageAggregate {
	result := make(map[int64]*dailyUsageAggregate)
	for _, row := range rows {
		user := result[row.UserID]
		if user == nil {
			user = &dailyUsageAggregate{UserID: row.UserID, groupIndex: make(map[string]int)}
			result[row.UserID] = user
		}
		key := dailyUsageAggregateGroupKey(row.GroupID, row.GroupName)
		index, exists := user.groupIndex[key]
		if !exists {
			index = len(user.Groups)
			user.groupIndex[key] = index
			user.Groups = append(user.Groups, DailyUsageGroupBreakdown{
				GroupID: row.GroupID,
				Group:   row.GroupName,
			})
		}
		group := &user.Groups[index]
		group.RequestCount += row.RequestCount
		group.WalletCost += row.WalletCost
		group.SubscriptionUsage += row.SubscriptionUsage
		group.TotalCost += row.TotalCost
		group.TotalTokens += row.TotalTokens

		user.RequestCount += row.RequestCount
		user.WalletCost += row.WalletCost
		user.SubscriptionUsage += row.SubscriptionUsage
		user.TotalCost += row.TotalCost
		user.TotalTokens += row.TotalTokens
	}
	for _, user := range result {
		sort.SliceStable(user.Groups, func(i, j int) bool {
			if user.Groups[i].TotalCost != user.Groups[j].TotalCost {
				return user.Groups[i].TotalCost > user.Groups[j].TotalCost
			}
			if user.Groups[i].TotalTokens != user.Groups[j].TotalTokens {
				return user.Groups[i].TotalTokens > user.Groups[j].TotalTokens
			}
			return user.Groups[i].Group < user.Groups[j].Group
		})
		user.groupIndex = nil
	}
	return result
}

func dailyUsageAggregateGroupKey(groupID *int64, groupName string) string {
	if groupID != nil {
		return fmt.Sprintf("id:%d", *groupID)
	}
	return "name:" + groupName
}

func (s *DailyUsageReportService) RunOnce(ctx context.Context, now time.Time) {
	if s == nil || s.repo == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	now = DailyUsageNow(now)
	if err := s.generateDue(ctx, now); err != nil {
		slog.Warn("daily usage report generation failed", "error", err)
	}
	if err := s.deliverDue(ctx, now); err != nil {
		slog.Warn("daily usage report delivery failed", "error", err)
	}
	if err := s.cleanupIfDue(ctx, now); err != nil {
		slog.Warn("daily usage report cleanup failed", "error", err)
	}
}

func (s *DailyUsageReportService) generationDate(ctx context.Context, now time.Time) (string, bool, error) {
	if now.Hour() >= DailyUsageWindowEndHour {
		return DailyUsageDate(now), true, nil
	}
	yesterday := DailyUsageDate(now.AddDate(0, 0, -1))
	needsRecovery, err := s.repo.ReportRunNeedsRecovery(ctx, yesterday, now)
	if err != nil {
		return "", false, err
	}
	if needsRecovery {
		return yesterday, true, nil
	}
	return "", false, nil
}

func (s *DailyUsageReportService) generateDue(ctx context.Context, now time.Time) error {
	date, due, err := s.generationDate(ctx, now)
	if err != nil || !due {
		return err
	}
	leaseUntil := now.Add(DailyUsageStaleAfterMinutes * time.Minute)
	claimed, err := s.repo.ClaimReportRun(ctx, date, s.instanceID, now, leaseUntil)
	if err != nil || !claimed {
		return err
	}
	start, end, err := DailyUsageWindow(date)
	if err != nil {
		_ = s.repo.FinalizeReportRun(ctx, date, true, truncateDailyUsageError(err.Error()), now)
		return err
	}
	_, buildErr := s.buildSnapshots(ctx, date, start, end, now)
	if buildErr != nil {
		_ = s.repo.FinalizeReportRun(ctx, date, true, truncateDailyUsageError(buildErr.Error()), now)
		return buildErr
	}
	if err := s.repo.FinalizeReportRun(ctx, date, false, "", now); err != nil {
		return err
	}
	return nil
}

func (s *DailyUsageReportService) buildSnapshots(ctx context.Context, date string, start, end, now time.Time) (int, error) {
	rows, err := s.repo.AggregateUsageByUserAndGroup(ctx, start, end, nil)
	if err != nil {
		return 0, err
	}
	usageByUser := aggregateDailyUsageRows(rows)
	if len(usageByUser) == 0 {
		return 0, nil
	}
	userIDs := make([]int64, 0, len(usageByUser))
	for userID := range usageByUser {
		userIDs = append(userIDs, userID)
	}
	contacts, err := s.repo.LoadUserContacts(ctx, userIDs)
	if err != nil {
		return 0, err
	}
	preferences, err := s.repo.LoadPreferences(ctx, userIDs)
	if err != nil {
		return 0, err
	}
	createdCount := 0
	for _, userID := range userIDs {
		contact, ok := contacts[userID]
		if !ok || contact.Status != StatusActive {
			continue
		}
		if preference := preferences[userID]; preference != nil && preference.UsageReportDisabled {
			continue
		}
		usage := usageByUser[userID]
		if usage == nil || usage.RequestCount == 0 {
			continue
		}
		recipients := verifiedNotificationRecipients(contact.ExtraEmails)
		report := &DailyUsageReport{
			UserID:            userID,
			ReportDate:        date,
			WindowStart:       start,
			WindowEnd:         end,
			RequestCount:      usage.RequestCount,
			WalletCost:        usage.WalletCost,
			SubscriptionUsage: usage.SubscriptionUsage,
			TotalCost:         usage.TotalCost,
			TotalTokens:       usage.TotalTokens,
			Groups:            usage.Groups,
			StatsVersion:      DailyUsageStatsVersion,
			Status:            DailyUsageReportStatusPending,
			GeneratedAt:       now,
		}
		if len(recipients) == 0 {
			report.Status = DailyUsageReportStatusFailed
			report.LastError = DailyUsageNoRecipientError
		} else {
			nextAttemptAt := now
			report.NextAttemptAt = &nextAttemptAt
		}
		created, err := s.repo.SaveDailyUsageReport(ctx, report, recipients)
		if err != nil {
			return createdCount, err
		}
		if created {
			createdCount++
		}
	}
	return createdCount, nil
}

func (s *DailyUsageReportService) deliverDue(ctx context.Context, now time.Time) error {
	staleBefore := now.Add(-DailyUsageStaleAfterMinutes * time.Minute)
	if err := s.repo.RecoverStaleDailyUsageReports(ctx, staleBefore, now); err != nil {
		return err
	}
	reports, err := s.repo.ListDueDailyUsageReports(ctx, now, 200)
	if err != nil {
		return err
	}
	for _, report := range reports {
		if report == nil {
			continue
		}
		if err := s.deliverCandidate(ctx, report, now); err != nil {
			slog.Warn("daily usage report candidate delivery failed", "report_id", report.ID, "error", err)
		}
	}
	return nil
}

func (s *DailyUsageReportService) deliverCandidate(ctx context.Context, report *DailyUsageReport, now time.Time) error {
	preference, err := s.repo.GetPreference(ctx, report.UserID)
	if err != nil {
		return err
	}
	if !normalizeUserNotificationPreferences(report.UserID, preference).UsageReportEnabled {
		return s.repo.CancelDailyUsageReport(ctx, report.ID, now)
	}
	claimed, err := s.repo.ClaimDailyUsageReport(ctx, report.ID, now)
	if err != nil || !claimed {
		return err
	}
	fresh, err := s.repo.GetDailyUsageReport(ctx, report.ID)
	if err != nil || fresh == nil {
		return err
	}
	preference, err = s.repo.GetPreference(ctx, fresh.UserID)
	if err != nil {
		return err
	}
	if !normalizeUserNotificationPreferences(fresh.UserID, preference).UsageReportEnabled {
		return s.repo.CancelDailyUsageReport(ctx, fresh.ID, now)
	}
	return s.deliverReport(ctx, fresh, now)
}

func (s *DailyUsageReportService) deliverReport(ctx context.Context, report *DailyUsageReport, now time.Time) error {
	recipients, err := s.repo.ListDailyUsageReportRecipients(ctx, report.ID)
	if err != nil {
		return err
	}
	pending := make([]DailyUsageReportRecipient, 0, len(recipients))
	for _, recipient := range recipients {
		if recipient.Status == DailyUsageRecipientStatusPending {
			pending = append(pending, recipient)
		}
	}
	if len(pending) == 0 {
		return s.finishReportFromRecipients(ctx, report.ID, recipients, "", now)
	}
	contact, err := s.repo.GetUserContact(ctx, report.UserID)
	if err != nil {
		return s.failPendingRecipients(ctx, report.ID, pending, truncateDailyUsageError(err.Error()), now)
	}
	if contact == nil || contact.Status != StatusActive {
		return s.failPendingRecipients(ctx, report.ID, pending, "user is unavailable", now)
	}
	if s.sender == nil {
		return s.failPendingRecipients(ctx, report.ID, pending, "email sender is not configured", now)
	}
	locale := s.resolveUserLocale(ctx, report.UserID)
	display := s.loadQuotaDisplay(ctx)
	siteName := s.siteName(ctx)
	lastError := ""
	for _, recipient := range pending {
		if recipient.Attempts >= DailyUsageMaxAttempts {
			if err := s.repo.MarkDailyUsageRecipientFailure(ctx, recipient.ID, true, "retry limit reached", now); err != nil {
				return err
			}
			continue
		}
		input := buildDailyUsageEmailInput(report, contact, recipient.Email, locale, display, siteName, now, false)
		sendErr := s.sender.SendByPurpose(ctx, input)
		if sendErr == nil {
			if err := s.repo.MarkDailyUsageRecipientSent(ctx, recipient.ID, now); err != nil {
				return err
			}
			continue
		}
		message := truncateDailyUsageError(sendErr.Error())
		lastError = message
		final := recipient.Attempts+1 >= DailyUsageMaxAttempts
		if err := s.repo.MarkDailyUsageRecipientFailure(ctx, recipient.ID, final, message, now); err != nil {
			return err
		}
	}
	updated, err := s.repo.ListDailyUsageReportRecipients(ctx, report.ID)
	if err != nil {
		return err
	}
	return s.finishReportFromRecipients(ctx, report.ID, updated, lastError, now)
}

func (s *DailyUsageReportService) failPendingRecipients(ctx context.Context, reportID int64, pending []DailyUsageReportRecipient, reason string, now time.Time) error {
	for _, recipient := range pending {
		if err := s.repo.MarkDailyUsageRecipientFailure(ctx, recipient.ID, true, reason, now); err != nil {
			return err
		}
	}
	recipients, err := s.repo.ListDailyUsageReportRecipients(ctx, reportID)
	if err != nil {
		return err
	}
	return s.finishReportFromRecipients(ctx, reportID, recipients, reason, now)
}

func (s *DailyUsageReportService) finishReportFromRecipients(ctx context.Context, reportID int64, recipients []DailyUsageReportRecipient, lastError string, now time.Time) error {
	sent := 0
	failed := 0
	pending := 0
	firstError := lastError
	for _, recipient := range recipients {
		switch recipient.Status {
		case DailyUsageRecipientStatusSent:
			sent++
		case DailyUsageRecipientStatusFailed:
			failed++
			if firstError == "" {
				firstError = recipient.LastError
			}
		default:
			pending++
		}
	}
	report, err := s.repo.GetDailyUsageReport(ctx, reportID)
	if err != nil {
		return err
	}
	if report == nil {
		return nil
	}
	status := DailyUsageReportStatusFailed
	var nextAttemptAt *time.Time
	switch {
	case pending > 0:
		status = DailyUsageReportStatusRetry
		next := dailyUsageNextRetryAt(report.Attempts, now)
		nextAttemptAt = &next
	case sent > 0:
		status = DailyUsageReportStatusSent
	}
	return s.repo.FinishDailyUsageReport(ctx, reportID, status, nextAttemptAt, truncateDailyUsageError(firstError), now)
}

func (s *DailyUsageReportService) cleanupIfDue(ctx context.Context, now time.Time) error {
	last := s.lastCleanup.Load()
	if last != 0 && now.Sub(time.Unix(last, 0)) < dailyUsageReportCleanupEvery {
		return nil
	}
	cutoff := DailyUsageDate(now.AddDate(0, 0, -DailyUsageRetentionDays))
	for range 10 {
		removed, err := s.repo.CleanupDailyUsageReports(ctx, cutoff, 500)
		if err != nil {
			return err
		}
		if removed < 500 {
			break
		}
	}
	s.lastCleanup.Store(now.Unix())
	return nil
}

func (s *DailyUsageReportService) SendManualReport(ctx context.Context, input DailyUsageReportSendInput, now time.Time) (*DailyUsageReportSendResult, error) {
	if s == nil || s.repo == nil {
		return nil, infraerrors.InternalServer("DAILY_USAGE_NOT_CONFIGURED", "daily usage service is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	now = DailyUsageNow(now)
	if input.UserID <= 0 || input.Start.IsZero() || input.End.IsZero() || !input.End.After(input.Start) {
		return nil, ErrDailyUsageInvalidRange
	}
	if input.End.Sub(input.Start) > DailyUsageMaxManualRangeDays*24*time.Hour {
		return nil, ErrDailyUsageRangeTooLarge
	}
	end := input.End
	if end.After(now) {
		end = now
	}
	if !end.After(input.Start) {
		return nil, ErrDailyUsageNoUsage
	}
	contact, err := s.repo.GetUserContact(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, ErrDailyUsageUserNotFound
	}
	recipients := verifiedNotificationRecipients(contact.ExtraEmails)
	if len(recipients) == 0 {
		return nil, ErrDailyUsageNoRecipient
	}
	rows, err := s.repo.AggregateUsageByUserAndGroup(ctx, input.Start, end, &input.UserID)
	if err != nil {
		return nil, err
	}
	usage := aggregateDailyUsageRows(rows)[input.UserID]
	if usage == nil || usage.RequestCount == 0 {
		return nil, ErrDailyUsageNoUsage
	}
	if s.sender == nil {
		return nil, infraerrors.InternalServer("DAILY_USAGE_EMAIL_NOT_CONFIGURED", "email sender is not configured")
	}
	report := &DailyUsageReport{
		UserID:            input.UserID,
		ReportDate:        DailyUsageDate(input.Start),
		WindowStart:       input.Start,
		WindowEnd:         end,
		RequestCount:      usage.RequestCount,
		WalletCost:        usage.WalletCost,
		SubscriptionUsage: usage.SubscriptionUsage,
		TotalCost:         usage.TotalCost,
		TotalTokens:       usage.TotalTokens,
		Groups:            usage.Groups,
		StatsVersion:      DailyUsageStatsVersion,
		GeneratedAt:       now,
	}
	locale := s.resolveUserLocale(ctx, input.UserID)
	display := s.loadQuotaDisplay(ctx)
	siteName := s.siteName(ctx)
	result := &DailyUsageReportSendResult{
		Recipients:        append([]string(nil), recipients...),
		WindowStart:       input.Start,
		WindowEnd:         end,
		RequestCount:      report.RequestCount,
		WalletCost:        report.WalletCost,
		SubscriptionUsage: report.SubscriptionUsage,
		TotalCost:         report.TotalCost,
		TotalTokens:       report.TotalTokens,
		Groups:            report.Groups,
	}
	for _, recipient := range recipients {
		emailInput := buildDailyUsageEmailInput(report, contact, recipient, locale, display, siteName, now, true)
		if err := s.sender.SendByPurpose(ctx, emailInput); err != nil {
			result.Failed++
			slog.Warn("manual daily usage report delivery failed", "user_id", input.UserID, "recipient", recipient, "error", err)
			continue
		}
		result.Sent++
	}
	return result, nil
}
