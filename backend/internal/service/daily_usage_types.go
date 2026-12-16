package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	DailyUsageWindowEndHour      = 22
	DailyUsageMaxAttempts        = 3
	DailyUsageRetentionDays      = 90
	DailyUsageStaleAfterMinutes  = 15
	DailyUsageStatsVersion       = 1
	DailyUsageMaxManualRangeDays = 31

	DailyUsageReportStatusPending   = "pending"
	DailyUsageReportStatusRetry     = "retry"
	DailyUsageReportStatusSending   = "sending"
	DailyUsageReportStatusSent      = "sent"
	DailyUsageReportStatusFailed    = "failed"
	DailyUsageReportStatusCancelled = "cancelled"

	DailyUsageRecipientStatusPending = "pending"
	DailyUsageRecipientStatusSent    = "sent"
	DailyUsageRecipientStatusFailed  = "failed"

	DailyUsageRunStatusRunning  = "running"
	DailyUsageRunStatusFinished = "finished"
	DailyUsageRunStatusFailed   = "failed"

	EmailReminderPolicyNormal = "normal"
	EmailReminderPolicySnooze = "snooze"
	EmailReminderPolicyOff    = "off"

	EmailReminderActionSnoozeToday = "snooze_today"
	EmailReminderActionSnoozeWeek  = "snooze_week"
	EmailReminderActionOff         = "off"
	EmailReminderActionReset       = "reset"

	DailyUsageNoRecipientError = "no verified recipient email"
)

var (
	dailyUsageLocation = time.FixedZone("UTC+8", 8*60*60)

	ErrDailyUsageNoUsage          = infraerrors.BadRequest("DAILY_USAGE_NO_USAGE", "user has no usage in selected period")
	ErrDailyUsageNoRecipient      = infraerrors.BadRequest("DAILY_USAGE_NO_RECIPIENT", "user has no verified notification email")
	ErrDailyUsageInvalidRange     = infraerrors.BadRequest("DAILY_USAGE_INVALID_RANGE", "invalid daily usage report range")
	ErrDailyUsageRangeTooLarge    = infraerrors.BadRequest("DAILY_USAGE_RANGE_TOO_LARGE", "date range cannot exceed 31 days")
	ErrDailyUsageUserNotFound     = infraerrors.NotFound("DAILY_USAGE_USER_NOT_FOUND", "user not found")
	ErrEmailReminderActionInvalid = infraerrors.BadRequest("EMAIL_REMINDER_ACTION_INVALID", "unsupported email reminder action")
)

type DailyUsageGroupBreakdown struct {
	GroupID           *int64  `json:"group_id,omitempty"`
	Group             string  `json:"group"`
	RequestCount      int64   `json:"request_count"`
	WalletCost        float64 `json:"wallet_cost"`
	SubscriptionUsage float64 `json:"subscription_usage"`
	TotalCost         float64 `json:"total_cost"`
	TotalTokens       int64   `json:"total_tokens"`
}

type DailyUsageReport struct {
	ID                int64
	UserID            int64
	ReportDate        string
	WindowStart       time.Time
	WindowEnd         time.Time
	RequestCount      int64
	WalletCost        float64
	SubscriptionUsage float64
	TotalCost         float64
	TotalTokens       int64
	Groups            []DailyUsageGroupBreakdown
	StatsVersion      int
	Status            string
	Attempts          int
	NextAttemptAt     *time.Time
	LastError         string
	GeneratedAt       time.Time
	SentAt            *time.Time
}

type DailyUsageReportRecipient struct {
	ID        int64
	ReportID  int64
	Email     string
	Status    string
	Attempts  int
	LastError string
	SentAt    *time.Time
	UpdatedAt time.Time
}

type DailyUsageAggregateRow struct {
	UserID            int64
	GroupID           *int64
	GroupName         string
	RequestCount      int64
	WalletCost        float64
	SubscriptionUsage float64
	TotalCost         float64
	TotalTokens       int64
}

type DailyUsageUserContact struct {
	UserID      int64
	Username    string
	Email       string
	Status      string
	ExtraEmails []NotifyEmailEntry
}

type UserNotificationPreferences struct {
	UserID              int64
	UsageReportDisabled bool
	UsageReportEnabled  bool
	EmailReminderPolicy string
	EmailReminderUntil  int64
	UpdatedAt           time.Time
}

type EmailBindingPromptState struct {
	NeedsBinding   bool     `json:"needs_binding"`
	VerifiedEmails []string `json:"verified_emails"`
	Policy         string   `json:"email_reminder_policy"`
	Until          int64    `json:"email_reminder_until"`
	ShouldPrompt   bool     `json:"should_prompt"`
}

type DailyUsageReportSendInput struct {
	UserID int64
	Start  time.Time
	End    time.Time
}

type DailyUsageReportSendResult struct {
	Recipients        []string                   `json:"recipients"`
	Sent              int                        `json:"sent"`
	Failed            int                        `json:"failed"`
	WindowStart       time.Time                  `json:"window_start"`
	WindowEnd         time.Time                  `json:"window_end"`
	RequestCount      int64                      `json:"request_count"`
	WalletCost        float64                    `json:"wallet_cost"`
	SubscriptionUsage float64                    `json:"subscription_usage"`
	TotalCost         float64                    `json:"total_cost"`
	TotalTokens       int64                      `json:"total_tokens"`
	Groups            []DailyUsageGroupBreakdown `json:"groups"`
}

type UserNotificationStore interface {
	GetPreference(ctx context.Context, userID int64) (*UserNotificationPreferences, error)
	SetUsageReportDisabled(ctx context.Context, userID int64, disabled bool, now time.Time) error
	ApplyEmailReminderAction(ctx context.Context, userID int64, policy string, until int64, now time.Time) error
	GetUserContact(ctx context.Context, userID int64) (*DailyUsageUserContact, error)
}

type DailyUsageReportStore interface {
	UserNotificationStore
	LoadPreferences(ctx context.Context, userIDs []int64) (map[int64]*UserNotificationPreferences, error)
	LoadUserContacts(ctx context.Context, userIDs []int64) (map[int64]DailyUsageUserContact, error)
	AggregateUsageByUserAndGroup(ctx context.Context, start, end time.Time, userID *int64) ([]DailyUsageAggregateRow, error)
	ClaimReportRun(ctx context.Context, date string, owner string, now, leaseUntil time.Time) (bool, error)
	FinalizeReportRun(ctx context.Context, date string, failed bool, lastError string, now time.Time) error
	ReportRunNeedsRecovery(ctx context.Context, date string, now time.Time) (bool, error)
	SaveDailyUsageReport(ctx context.Context, report *DailyUsageReport, recipients []string) (bool, error)
	ListDueDailyUsageReports(ctx context.Context, now time.Time, limit int) ([]*DailyUsageReport, error)
	RecoverStaleDailyUsageReports(ctx context.Context, staleBefore, now time.Time) error
	ClaimDailyUsageReport(ctx context.Context, id int64, now time.Time) (bool, error)
	GetDailyUsageReport(ctx context.Context, id int64) (*DailyUsageReport, error)
	ListDailyUsageReportRecipients(ctx context.Context, reportID int64) ([]DailyUsageReportRecipient, error)
	MarkDailyUsageRecipientSent(ctx context.Context, recipientID int64, now time.Time) error
	MarkDailyUsageRecipientFailure(ctx context.Context, recipientID int64, final bool, lastError string, now time.Time) error
	FinishDailyUsageReport(ctx context.Context, id int64, status string, nextAttemptAt *time.Time, lastError string, now time.Time) error
	CancelDailyUsageReport(ctx context.Context, id int64, now time.Time) error
	CleanupDailyUsageReports(ctx context.Context, beforeDate string, limit int) (int64, error)
}

func DailyUsageNow(t time.Time) time.Time {
	return t.In(dailyUsageLocation)
}

func DailyUsageDate(t time.Time) string {
	return t.In(dailyUsageLocation).Format("2006-01-02")
}

func DailyUsageWindow(date string) (time.Time, time.Time, error) {
	day, err := time.ParseInLocation("2006-01-02", date, dailyUsageLocation)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return day, day.Add(DailyUsageWindowEndHour * time.Hour), nil
}

func defaultUserNotificationPreferences(userID int64) *UserNotificationPreferences {
	return &UserNotificationPreferences{
		UserID:              userID,
		UsageReportEnabled:  true,
		EmailReminderPolicy: EmailReminderPolicyNormal,
	}
}
