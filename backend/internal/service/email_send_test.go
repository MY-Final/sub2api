package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func configureEmailTestResend(t *testing.T, fixture *emailTestFixture) {
	t.Helper()
	_, err := fixture.service.UpdateResendConfig(context.Background(), ResendConfigUpdateInput{
		APIKey:  "re_test_key",
		From:    "Sub2API <noreply@mail.example.com>",
		ReplyTo: "support@mail.example.com",
	})
	require.NoError(t, err)
}

func TestSendByPurposeSMTPRendersEscapedVariablesAndRecordsStats(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Locale:    "en-US",
		Variables: map[string]string{
			"recipient_name":     `<script>alert("x")</script>`,
			"verification_code":  "123456",
			"expires_in_minutes": "15",
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.smtp.count())
	require.Equal(t, 0, fixture.resend.count())

	call, ok := fixture.smtp.last()
	require.True(t, ok)
	require.Equal(t, "user@example.com", call.To)
	require.Contains(t, call.Subject, "[Sub2API] Email verification code")
	require.Contains(t, call.Body, "123456")
	require.NotContains(t, call.Body, `<script>alert("x")</script>`)
	require.Contains(t, call.Body, `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`)
	require.Contains(t, call.Body, "Sub2API")

	stat, found := fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderSMTP)
	require.True(t, found)
	require.Equal(t, int64(1), stat.Delivered)
	require.Equal(t, int64(0), stat.Failed)
}

func TestSendByPurposeValidation(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   "unknown",
		Recipient: "user@example.com",
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailPurpose), "unexpected error: %v", err)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "not-an-email",
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailRecipient), "unexpected error: %v", err)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:     EmailPurposeVerify,
		Recipient:   "user@example.com",
		TrustedHTML: map[string]string{},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailTemplate), "unexpected error: %v", err)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:     EmailPurposeUsage,
		Recipient:   "user@example.com",
		TrustedHTML: map[string]string{"other": "<b>x</b>"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailTemplate), "unexpected error: %v", err)
	require.Equal(t, 0, fixture.smtp.count())
	require.Equal(t, 0, fixture.resend.count())
}

func TestSendByPurposeUsageAllowsTrustedTableOnly(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeUsage,
		Recipient: "user@example.com",
		Locale:    "en",
		Variables: map[string]string{
			"greeting":      `<b>Hi</b>`,
			"date_range":    "2026-12-16",
			"request_count": "10",
			"quota":         "$1.00",
			"total_tokens":  "1000",
		},
		TrustedHTML: map[string]string{
			EmailVariableUsageTable: `<table id="usage"><tr><td>group</td></tr></table>`,
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.smtp.count())
	call, ok := fixture.smtp.last()
	require.True(t, ok)
	require.Contains(t, call.Body, `<table id="usage">`)
	require.NotContains(t, call.Body, `<b>Hi</b>`)
	require.Contains(t, call.Body, `&lt;b&gt;Hi&lt;/b&gt;`)
}

func TestSendByPurposeNotificationUsesPreRenderedContent(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeNotification,
		Recipient: "user@example.com",
		Variables: map[string]string{
			"subject": "Balance low\r\nInjected",
			"html":    "<p><strong>Balance</strong> is low</p>",
		},
	})
	require.NoError(t, err)
	call, ok := fixture.smtp.last()
	require.True(t, ok)
	require.NotContains(t, call.Subject, "\r")
	require.NotContains(t, call.Subject, "\n")
	require.Contains(t, call.Body, "<p><strong>Balance</strong> is low</p>")
	stat, found := fixture.stats.find("2026-12-16", EmailPurposeNotification, EmailProviderSMTP)
	require.True(t, found)
	require.Equal(t, int64(1), stat.Delivered)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeNotification,
		Recipient: "user@example.com",
		Variables: map[string]string{"subject": "Only subject"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailSendInput), "unexpected error: %v", err)
}

func TestSendByPurposeRoutingOverrideAndGlobal(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderSMTP,
		Purposes: map[string]string{
			EmailPurposeVerify: EmailProviderResend,
		},
	})
	require.NoError(t, err)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
	resendCall, ok := fixture.resend.last()
	require.True(t, ok)
	require.Equal(t, "user@example.com", resendCall.To)
	require.Contains(t, resendCall.Subject, "Email verification code")
	resendStat, found := fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderResend)
	require.True(t, found)
	require.Equal(t, int64(1), resendStat.Delivered)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeReset,
		Recipient: "user@example.com",
		Variables: map[string]string{"reset_url": "https://example.com/reset?token=abc"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.resend.count())
	require.Equal(t, 1, fixture.smtp.count())
	smtpStat, found := fixture.stats.find("2026-12-16", EmailPurposeReset, EmailProviderSMTP)
	require.True(t, found)
	require.Equal(t, int64(1), smtpStat.Delivered)
}

func TestSendByPurposeResendQuotaFallsBackToSMTP(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)
	fixture.stats.seed(EmailSendStat{
		Date:      "2026-12-16",
		Purpose:   EmailPurposeUsage,
		Provider:  EmailProviderResend,
		Delivered: 100,
	})

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, 0, fixture.resend.count())
	require.Equal(t, 1, fixture.smtp.count())
	stat, found := fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderSMTP)
	require.True(t, found)
	require.Equal(t, int64(1), stat.Delivered)
}

func TestSendByPurposeResendQuotaRejectedWithoutSMTP(t *testing.T) {
	fixture := newEmailTestFixture(map[string]string{
		SettingKeySMTPHost: "-",
		SettingKeySMTPFrom: "-",
	})
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)
	fixture.stats.seed(EmailSendStat{
		Date:      "2026-12-16",
		Purpose:   EmailPurposeUsage,
		Provider:  EmailProviderResend,
		Delivered: 100,
	})

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrEmailResendDailyQuotaReached), "unexpected error: %v", err)
	require.True(t, errors.Is(err, ErrEmailResendQuotaReached), "unexpected error: %v", err)
	require.Equal(t, 0, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
	_, found := fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderSMTP)
	require.False(t, found)
	_, found = fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderResend)
	require.False(t, found)
}

func TestSendByPurposeResendMonthlyQuotaBoundary(t *testing.T) {
	fixture := newEmailTestFixture(map[string]string{
		SettingKeySMTPHost: "-",
		SettingKeySMTPFrom: "-",
	})
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)
	fixture.stats.seed(EmailSendStat{
		Date:      "2026-12-01",
		Purpose:   EmailPurposeUsage,
		Provider:  EmailProviderResend,
		Delivered: 3000,
	})

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrEmailResendMonthlyQuotaReached), "unexpected error: %v", err)
	require.Equal(t, 0, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
}

func TestSendByPurposeResendQuotaUnderLimitUsesResend(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)
	fixture.stats.seed(EmailSendStat{
		Date:      "2026-12-01",
		Purpose:   EmailPurposeUsage,
		Provider:  EmailProviderResend,
		Delivered: 2998,
	})
	fixture.stats.seed(EmailSendStat{
		Date:      "2026-12-16",
		Purpose:   EmailPurposeUsage,
		Provider:  EmailProviderResend,
		Delivered: 1,
	})

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
}

func TestSendByPurposeFailureDoesNotRetryAcrossTransports(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)
	fixture.resend.err = errors.New("resend unavailable")

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "resend unavailable"))
	require.Equal(t, 1, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
	stat, found := fixture.stats.find("2026-12-16", EmailPurposeVerify, EmailProviderResend)
	require.True(t, found)
	require.Equal(t, int64(0), stat.Delivered)
	require.Equal(t, int64(1), stat.Failed)
}

func TestSendStatisticsWriteFailureDoesNotAffectSendResult(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	fixture.stats.recordErr = errors.New("stats storage down")

	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, fixture.smtp.count())
}

func TestSendByPurposeResendNotConfigured(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{Global: EmailProviderResend})
	require.NoError(t, err)

	err = fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeVerify,
		Recipient: "user@example.com",
		Variables: map[string]string{"verification_code": "123456"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrEmailResendNotConfigured), "unexpected error: %v", err)
	require.Equal(t, 0, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
}

func TestLegacySendEmailRoutesAsNotificationPurpose(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	configureEmailTestResend(t, fixture)
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderSMTP,
		Purposes: map[string]string{
			EmailPurposeNotification: EmailProviderResend,
		},
	})
	require.NoError(t, err)

	err = fixture.service.SendEmail(ctx, "user@example.com", "Plain subject", "<p>Plain body</p>")
	require.NoError(t, err)
	require.Equal(t, 1, fixture.resend.count())
	require.Equal(t, 0, fixture.smtp.count())
	stat, found := fixture.stats.find("2026-12-16", EmailPurposeNotification, EmailProviderResend)
	require.True(t, found)
	require.Equal(t, int64(1), stat.Delivered)
}

func TestGetEmailStatisticsAggregatesAndFiltersWindow(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	_, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderSMTP,
		Purposes: map[string]string{
			EmailPurposeUsage: EmailProviderResend,
		},
	})
	require.NoError(t, err)

	fixture.stats.seed(EmailSendStat{Date: "2026-11-30", Purpose: EmailPurposeUsage, Provider: EmailProviderResend, Delivered: 5, Failed: 1})
	fixture.stats.seed(EmailSendStat{Date: "2026-12-01", Purpose: EmailPurposeUsage, Provider: EmailProviderResend, Delivered: 40, Failed: 2})
	fixture.stats.seed(EmailSendStat{Date: "2026-12-15", Purpose: EmailPurposeVerify, Provider: EmailProviderSMTP, Delivered: 7, Failed: 0})
	fixture.stats.seed(EmailSendStat{Date: "2026-12-16", Purpose: EmailPurposeVerify, Provider: EmailProviderSMTP, Delivered: 3, Failed: 1})
	fixture.stats.seed(EmailSendStat{Date: "2026-12-16", Purpose: EmailPurposeUsage, Provider: EmailProviderResend, Delivered: 4, Failed: 0})

	stats, err := fixture.service.GetEmailStatistics(ctx, 14)
	require.NoError(t, err)
	require.Equal(t, EmailProviderSMTP, stats.Provider)
	require.True(t, stats.ResendInUse)
	require.Equal(t, "2026-12-03", stats.StartDate)
	require.Equal(t, "2026-12-16", stats.EndDate)
	require.Equal(t, EmailStatTotals{Delivered: 7, Failed: 1}, stats.Today)
	require.Equal(t, EmailStatTotals{Delivered: 4, Failed: 0}, stats.ResendToday)
	require.Equal(t, EmailStatTotals{Delivered: 54, Failed: 3}, stats.Month)
	require.Equal(t, EmailStatTotals{Delivered: 44, Failed: 2}, stats.ResendMonth)
	require.Len(t, stats.Purposes, 2)
	require.Equal(t, "usage", stats.Purposes[0].Purpose)
	require.Equal(t, EmailProviderResend, stats.Purposes[0].Provider)
	require.Equal(t, int64(44), stats.Purposes[0].Delivered)
	require.Len(t, stats.Daily, 3)
	require.Equal(t, "2026-12-15", stats.Daily[0].Date)
	require.Equal(t, "2026-12-16", stats.Daily[1].Date)
	require.Equal(t, "2026-12-16", stats.Daily[2].Date)

	defaultDays, err := fixture.service.GetEmailStatistics(ctx, 0)
	require.NoError(t, err)
	require.Equal(t, "2026-12-03", defaultDays.StartDate)

	capped, err := fixture.service.GetEmailStatistics(ctx, 1000)
	require.NoError(t, err)
	require.Equal(t, "2026-12-16", capped.EndDate)
	require.Equal(t, "2026-09-18", capped.StartDate)
}

func TestGetEmailStatisticsWithoutRepositoryReturnsEmptyWindow(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	fixture.service.SetEmailSendStatisticsRepository(nil)
	ctx := context.Background()

	stats, err := fixture.service.GetEmailStatistics(ctx, 14)
	require.NoError(t, err)
	require.Equal(t, "2026-12-03", stats.StartDate)
	require.Equal(t, "2026-12-16", stats.EndDate)
	require.Empty(t, stats.Purposes)
	require.Empty(t, stats.Daily)
}

func TestEmailSendStatsDateUsesConfiguredClock(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	fixture.service.now = func() time.Time {
		return time.Date(2027, 1, 2, 23, 59, 0, 0, time.UTC)
	}
	ctx := context.Background()
	err := fixture.service.SendByPurpose(ctx, EmailPurposeSendInput{
		Purpose:   EmailPurposeSecurity,
		Recipient: "user@example.com",
		Variables: map[string]string{"event": "Password changed"},
	})
	require.NoError(t, err)
	stat, found := fixture.stats.find("2027-01-02", EmailPurposeSecurity, EmailProviderSMTP)
	require.True(t, found)
	require.Equal(t, int64(1), stat.Delivered)
}
