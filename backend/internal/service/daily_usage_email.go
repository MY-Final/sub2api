package service

import (
	"context"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	SettingKeyQuotaDisplayType                = "quota_display_type"
	SettingKeyCustomCurrencySymbol            = "custom_currency_symbol"
	SettingKeyCustomCurrencyExchangeRate      = "custom_currency_exchange_rate"
	SettingKeyUSDToCNYRate                    = "usd_to_cny_rate"
	SettingKeyPaymentSubscriptionUSDToCNYRate = "payment_subscription_usd_to_cny_rate"
)

type dailyUsageQuotaDisplay struct {
	DisplayType string
	Symbol      string
	Rate        float64
}

func (s *DailyUsageReportService) loadQuotaDisplay(ctx context.Context) dailyUsageQuotaDisplay {
	display := dailyUsageQuotaDisplay{DisplayType: "USD", Symbol: "$", Rate: 1}
	if s == nil || s.settingRepo == nil {
		return display
	}
	settings, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyQuotaDisplayType,
		SettingKeyCustomCurrencySymbol,
		SettingKeyCustomCurrencyExchangeRate,
		SettingKeyUSDToCNYRate,
		SettingKeyPaymentSubscriptionUSDToCNYRate,
		SettingSubscriptionUSDToCNYRate,
	})
	if err != nil {
		return display
	}
	display.DisplayType = strings.ToUpper(strings.TrimSpace(settings[SettingKeyQuotaDisplayType]))
	switch display.DisplayType {
	case "CNY":
		display.Symbol = "¥"
		display.Rate = parsePositiveFloat(settings[SettingKeyUSDToCNYRate])
		if display.Rate <= 0 {
			display.Rate = parsePositiveFloat(settings[SettingKeyPaymentSubscriptionUSDToCNYRate])
		}
		if display.Rate <= 0 {
			display.Rate = parsePositiveFloat(settings[SettingSubscriptionUSDToCNYRate])
		}
		if display.Rate <= 0 {
			display.Rate = 1
		}
	case "CUSTOM":
		display.Symbol = strings.TrimSpace(settings[SettingKeyCustomCurrencySymbol])
		if display.Symbol == "" {
			display.Symbol = "¤"
		}
		display.Rate = parsePositiveFloat(settings[SettingKeyCustomCurrencyExchangeRate])
		if display.Rate <= 0 {
			display.Rate = 1
		}
	case "TOKENS":
		display.Symbol = ""
		display.Rate = 1
	default:
		display.DisplayType = "USD"
		display.Symbol = "$"
		display.Rate = 1
	}
	return display
}

func parsePositiveFloat(raw string) float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func (d dailyUsageQuotaDisplay) Format(cost float64) string {
	amount := cost * d.Rate
	if d.DisplayType == "TOKENS" {
		return formatDailyUsageAmount(amount)
	}
	return formatMoneyWithSymbol(d.Symbol, amount)
}

func formatMoneyWithSymbol(symbol string, amount float64) string {
	negative := amount < 0
	formatted := formatDailyUsageAmount(math.Abs(amount))
	if negative {
		return "-" + symbol + formatted
	}
	return symbol + formatted
}

func formatDailyUsageAmount(amount float64) string {
	decimals := 2
	if amount != 0 && math.Abs(amount) < 0.01 {
		decimals = 6
	}
	return strconv.FormatFloat(amount, 'f', decimals, 64)
}

func formatDailyUsageCount(value int64) string {
	negative := value < 0
	if negative {
		value = -value
	}
	digits := strconv.FormatInt(value, 10)
	var builder strings.Builder
	for index, digit := range digits {
		if index > 0 && (len(digits)-index)%3 == 0 {
			builder.WriteByte(',')
		}
		builder.WriteRune(digit)
	}
	if negative {
		return "-" + builder.String()
	}
	return builder.String()
}

func dailyUsageNormalizeLocale(locale string) string {
	trimmed := strings.ToLower(strings.TrimSpace(locale))
	if strings.HasPrefix(trimmed, "zh") || trimmed == "cn" {
		return "zh"
	}
	return "en"
}

func (s *DailyUsageReportService) resolveUserLocale(ctx context.Context, userID int64) string {
	if s == nil || s.settingRepo == nil || userID <= 0 {
		return "en"
	}
	raw, err := s.settingRepo.GetValue(ctx, notificationEmailLocaleUserKeyPrefix+strconv.FormatInt(userID, 10))
	if err != nil || strings.TrimSpace(raw) == "" {
		return "en"
	}
	return dailyUsageNormalizeLocale(raw)
}

func (s *DailyUsageReportService) siteName(ctx context.Context) string {
	if s != nil && s.settingRepo != nil {
		if raw, err := s.settingRepo.GetValue(ctx, SettingKeySiteName); err == nil && strings.TrimSpace(raw) != "" {
			return strings.TrimSpace(raw)
		}
	}
	return defaultSiteName
}

func dailyUsageTimeLabel(t time.Time) string {
	return t.In(dailyUsageLocation).Format("2006-01-02 15:04")
}

func dailyUsageCompactTimeLabel(t time.Time) string {
	return t.In(dailyUsageLocation).Format("15:04")
}

func dailyUsageRangeLabel(start, end time.Time) string {
	start = start.In(dailyUsageLocation)
	end = end.In(dailyUsageLocation)
	if start.Format("2006-01-02") == end.Format("2006-01-02") {
		return start.Format("2006-01-02 15:04") + "–" + dailyUsageCompactTimeLabel(end)
	}
	return dailyUsageTimeLabel(start) + " – " + dailyUsageTimeLabel(end)
}

func buildUsageReportGroupTable(groups []DailyUsageGroupBreakdown, display dailyUsageQuotaDisplay, locale string) string {
	labels := []string{"Group", "Requests", "Quota", "Tokens"}
	emptyLabel := "No usage by group"
	if locale == "zh" {
		labels = []string{"分组", "请求数", "额度", "Tokens"}
		emptyLabel = "暂无分组用量"
	}
	var builder strings.Builder
	builder.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">`)
	builder.WriteString(`<tr style="color:#64748b;font-size:12px;text-align:left;">`)
	for _, label := range labels {
		builder.WriteString(`<th style="padding:6px 4px;border-bottom:1px solid #e2e8f0;font-weight:500;">`)
		builder.WriteString(html.EscapeString(label))
		builder.WriteString(`</th>`)
	}
	builder.WriteString(`</tr>`)
	if len(groups) == 0 {
		builder.WriteString(`<tr><td colspan="4" style="padding:12px 4px;color:#94a3b8;">`)
		builder.WriteString(html.EscapeString(emptyLabel))
		builder.WriteString(`</td></tr>`)
	}
	for _, group := range groups {
		name := strings.TrimSpace(group.Group)
		if name == "" {
			name = "-"
		}
		builder.WriteString(`<tr style="border-bottom:1px solid #f1f5f9;">`)
		builder.WriteString(`<td style="padding:8px 4px;">`)
		builder.WriteString(html.EscapeString(name))
		builder.WriteString(`</td><td style="padding:8px 4px;">`)
		builder.WriteString(html.EscapeString(formatDailyUsageCount(group.RequestCount)))
		builder.WriteString(`</td><td style="padding:8px 4px;">`)
		builder.WriteString(html.EscapeString(display.Format(group.TotalCost)))
		builder.WriteString(`</td><td style="padding:8px 4px;">`)
		builder.WriteString(html.EscapeString(formatDailyUsageCount(group.TotalTokens)))
		builder.WriteString(`</td></tr>`)
	}
	builder.WriteString(`</table>`)
	return builder.String()
}

func buildDailyUsageEmailInput(
	report *DailyUsageReport,
	contact *DailyUsageUserContact,
	recipient string,
	locale string,
	display dailyUsageQuotaDisplay,
	siteName string,
	now time.Time,
	manual bool,
) EmailPurposeSendInput {
	locale = dailyUsageNormalizeLocale(locale)
	name := strings.TrimSpace(contact.Username)
	if name == "" {
		if at := strings.Index(recipient, "@"); at > 0 {
			name = recipient[:at]
		} else {
			name = recipient
		}
	}
	if strings.TrimSpace(name) == "" {
		if locale == "zh" {
			name = "用户"
		} else {
			name = "there"
		}
	}
	rangeText := dailyUsageRangeLabel(report.WindowStart, report.WindowEnd)
	greetingPeriod := rangeText
	if !manual {
		greetingPeriod = report.ReportDate
	}
	quotaNote := fmt.Sprintf(
		"Wallet usage %s, subscription usage %s, total %s.",
		display.Format(report.WalletCost),
		display.Format(report.SubscriptionUsage),
		display.Format(report.TotalCost),
	)
	dateRange := "Period: " + rangeText + " (UTC+8)"
	greeting := "Hello " + name + ", here is your usage report for " + greetingPeriod + "."
	groupTitle := "Group breakdown"
	footer := "Statistics collected at " + dailyUsageTimeLabel(report.WindowEnd) + " (UTC+8)."
	if manual {
		footer = "Sent on demand by an administrator for " + rangeText + " (UTC+8)."
	}
	if locale == "zh" {
		quotaNote = fmt.Sprintf(
			"余额消耗 %s，订阅消耗 %s，合计 %s。",
			display.Format(report.WalletCost),
			display.Format(report.SubscriptionUsage),
			display.Format(report.TotalCost),
		)
		dateRange = "统计范围：" + rangeText + "（UTC+8）"
		greeting = name + "，您好。以下是 " + greetingPeriod + " 的用量报告。"
		groupTitle = "分组明细"
		if manual {
			footer = "本邮件由管理员按需发送，统计范围：" + rangeText + "（UTC+8）。"
		} else {
			footer = "统计截止时间：" + dailyUsageTimeLabel(report.WindowEnd) + "（UTC+8）。"
		}
	}
	variables := map[string]string{
		"site_name":       siteName,
		"brand":           siteName,
		"recipient_name":  name,
		"recipient_email": recipient,
		"greeting":        greeting,
		"date_range":      dateRange,
		"request_count":   formatDailyUsageCount(report.RequestCount),
		"quota":           display.Format(report.TotalCost),
		"total_tokens":    formatDailyUsageCount(report.TotalTokens),
		"quota_note":      quotaNote,
		"group_title":     groupTitle,
		"footer":          footer,
	}
	return EmailPurposeSendInput{
		Purpose:     EmailPurposeUsage,
		Recipient:   recipient,
		Locale:      locale,
		Variables:   variables,
		TrustedHTML: map[string]string{EmailVariableUsageTable: buildUsageReportGroupTable(report.Groups, display, locale)},
	}
}

func truncateDailyUsageError(message string) string {
	message = strings.TrimSpace(message)
	if len(message) > 480 {
		return message[:480]
	}
	return message
}

func dailyUsageNextRetryAt(attempts int, now time.Time) time.Time {
	if attempts <= 1 {
		return now.Add(5 * time.Minute)
	}
	return now.Add(15 * time.Minute)
}
