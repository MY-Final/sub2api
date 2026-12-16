package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type EmailBindingPromptState struct {
	NeedsBinding   bool     `json:"needs_binding"`
	VerifiedEmails []string `json:"verified_emails"`
	Policy         string   `json:"email_reminder_policy"`
	Until          int64    `json:"email_reminder_until"`
	ShouldPrompt   bool     `json:"should_prompt"`
}

type UserNotificationPreferences struct {
	UsageReportEnabled  bool                    `json:"usage_report_enabled"`
	UsageReportDisabled bool                    `json:"usage_report_disabled"`
	EmailReminderPolicy string                  `json:"email_reminder_policy"`
	EmailReminderUntil  int64                   `json:"email_reminder_until"`
	UpdatedAt           time.Time               `json:"updated_at"`
	EmailBindingPrompt  EmailBindingPromptState `json:"email_binding_prompt"`
}

type UpdateUsageReportPreferenceRequest struct {
	Enabled             *bool `json:"enabled"`
	UsageReportDisabled *bool `json:"usage_report_disabled"`
}

type UpdateEmailBindingPromptRequest struct {
	Action string `json:"action" binding:"required"`
}

type SendDailyUsageReportRequest struct {
	UserID  int64  `json:"user_id"`
	Start   string `json:"start"`
	End     string `json:"end"`
	StartAt *int64 `json:"start_at"`
	EndAt   *int64 `json:"end_at"`
}

type DailyUsageGroupBreakdown struct {
	GroupID           *int64  `json:"group_id,omitempty"`
	Group             string  `json:"group"`
	RequestCount      int64   `json:"request_count"`
	WalletCost        float64 `json:"wallet_cost"`
	SubscriptionUsage float64 `json:"subscription_usage"`
	TotalCost         float64 `json:"total_cost"`
	TotalTokens       int64   `json:"total_tokens"`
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

func EmailBindingPromptStateFromService(state *service.EmailBindingPromptState) EmailBindingPromptState {
	if state == nil {
		return EmailBindingPromptState{}
	}
	return EmailBindingPromptState{
		NeedsBinding:   state.NeedsBinding,
		VerifiedEmails: append([]string(nil), state.VerifiedEmails...),
		Policy:         state.Policy,
		Until:          state.Until,
		ShouldPrompt:   state.ShouldPrompt,
	}
}

func UserNotificationPreferencesFromService(preferences *service.UserNotificationPreferences, prompt *service.EmailBindingPromptState) UserNotificationPreferences {
	if preferences == nil {
		return UserNotificationPreferences{}
	}
	return UserNotificationPreferences{
		UsageReportEnabled:  preferences.UsageReportEnabled,
		UsageReportDisabled: preferences.UsageReportDisabled,
		EmailReminderPolicy: preferences.EmailReminderPolicy,
		EmailReminderUntil:  preferences.EmailReminderUntil,
		UpdatedAt:           preferences.UpdatedAt,
		EmailBindingPrompt:  EmailBindingPromptStateFromService(prompt),
	}
}

func DailyUsageReportSendResultFromService(result *service.DailyUsageReportSendResult) DailyUsageReportSendResult {
	if result == nil {
		return DailyUsageReportSendResult{}
	}
	groups := make([]DailyUsageGroupBreakdown, 0, len(result.Groups))
	for _, group := range result.Groups {
		groups = append(groups, DailyUsageGroupBreakdown{
			GroupID:           group.GroupID,
			Group:             group.Group,
			RequestCount:      group.RequestCount,
			WalletCost:        group.WalletCost,
			SubscriptionUsage: group.SubscriptionUsage,
			TotalCost:         group.TotalCost,
			TotalTokens:       group.TotalTokens,
		})
	}
	return DailyUsageReportSendResult{
		Recipients:        append([]string(nil), result.Recipients...),
		Sent:              result.Sent,
		Failed:            result.Failed,
		WindowStart:       result.WindowStart,
		WindowEnd:         result.WindowEnd,
		RequestCount:      result.RequestCount,
		WalletCost:        result.WalletCost,
		SubscriptionUsage: result.SubscriptionUsage,
		TotalCost:         result.TotalCost,
		TotalTokens:       result.TotalTokens,
		Groups:            groups,
	}
}
