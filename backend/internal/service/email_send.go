package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrInvalidEmailRecipient          = infraerrors.BadRequest("INVALID_EMAIL_RECIPIENT", "invalid email recipient")
	ErrInvalidEmailSendInput          = infraerrors.BadRequest("INVALID_EMAIL_SEND_INPUT", "invalid email send input")
	ErrEmailResendDailyQuotaReached   = infraerrors.TooManyRequests("EMAIL_RESEND_QUOTA_REACHED", "Resend daily sending quota reached")
	ErrEmailResendMonthlyQuotaReached = infraerrors.TooManyRequests("EMAIL_RESEND_QUOTA_REACHED", "Resend monthly sending quota reached")
)

var _ EmailPurposeSender = (*EmailService)(nil)

func validateEmailPurposeTrustedHTML(purpose string, trusted map[string]string) error {
	if purpose != EmailPurposeUsage {
		if trusted != nil {
			return fmt.Errorf("%w: trusted HTML is only allowed for the usage purpose", ErrInvalidEmailTemplate)
		}
		return nil
	}
	for name := range trusted {
		if name != EmailVariableUsageTable {
			return fmt.Errorf("%w: unsupported trusted HTML variable %q", ErrInvalidEmailTemplate, name)
		}
	}
	return nil
}

func (s *EmailService) SendByPurpose(ctx context.Context, input EmailPurposeSendInput) error {
	if s == nil {
		return ErrEmailNotConfigured
	}
	if ctx == nil {
		ctx = context.Background()
	}
	purpose := normalizeEmailPurpose(input.Purpose)
	if !isValidEmailPurpose(purpose) {
		return fmt.Errorf("%w: %q", ErrInvalidEmailPurpose, input.Purpose)
	}
	if err := validateEmailPurposeTrustedHTML(purpose, input.TrustedHTML); err != nil {
		return err
	}
	recipient, err := parseSMTPAddress(input.Recipient, "recipient")
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEmailRecipient, err)
	}
	locale := normalizeEmailLocale(input.Locale)
	subject, htmlBody, err := s.renderEmailForPurpose(ctx, purpose, locale, recipient.Address, input.Variables, input.TrustedHTML)
	if err != nil {
		return err
	}
	return s.deliverEmail(ctx, purpose, recipient.Address, subject, htmlBody)
}

func (s *EmailService) renderEmailForPurpose(
	ctx context.Context,
	purpose string,
	locale string,
	recipient string,
	variables map[string]string,
	trusted map[string]string,
) (string, string, error) {
	if purpose == EmailPurposeNotification {
		subject := ""
		htmlBody := ""
		if variables != nil {
			subject = sanitizeRenderedEmailSubject(variables["subject"])
			htmlBody = variables["html"]
			if strings.TrimSpace(htmlBody) == "" {
				htmlBody = variables["body"]
			}
		}
		if subject == "" || strings.TrimSpace(htmlBody) == "" {
			return "", "", fmt.Errorf("%w: notification subject and html are required", ErrInvalidEmailSendInput)
		}
		return subject, htmlBody, nil
	}

	spec, ok := emailTemplateSpecFor(purpose)
	if !ok {
		return "", "", fmt.Errorf("%w: %q", ErrInvalidEmailPurpose, purpose)
	}
	merged := make(map[string]string, len(variables)+4)
	for key, value := range variables {
		merged[key] = value
	}
	if strings.TrimSpace(merged["recipient_email"]) == "" {
		merged["recipient_email"] = recipient
	}
	if strings.TrimSpace(merged["recipient_name"]) == "" {
		merged["recipient_name"] = emailRecipientName(recipient)
	}
	trustedValues := map[string]string{}
	if purpose == EmailPurposeUsage {
		for key, value := range trusted {
			trustedValues[key] = value
		}
	}
	rendered, err := s.renderEmailTemplateForSend(ctx, spec, locale, merged, trustedValues)
	if err != nil {
		return "", "", err
	}
	return rendered.Subject, rendered.HTML, nil
}

func (s *EmailService) SendNotificationEmail(ctx context.Context, recipient, subject, htmlBody string) error {
	return s.deliverEmail(ctx, EmailPurposeNotification, recipient, subject, htmlBody)
}

func (s *EmailService) deliverEmail(ctx context.Context, purpose, recipient, subject, htmlBody string) error {
	if s == nil {
		return ErrEmailNotConfigured
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := parseSMTPAddress(recipient, "recipient"); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEmailRecipient, err)
	}
	sanitizedSubject := sanitizeRenderedEmailSubject(subject)
	if sanitizedSubject == "" || strings.TrimSpace(htmlBody) == "" {
		return fmt.Errorf("%w: email subject and body are required", ErrInvalidEmailSendInput)
	}
	provider, err := s.resolveProviderForDelivery(ctx, purpose)
	if err != nil {
		return err
	}

	trimmedRecipient := strings.TrimSpace(recipient)
	var sendErr error
	switch provider {
	case EmailProviderResend:
		cfg, cfgErr := s.loadResendConfig(ctx)
		switch {
		case cfgErr != nil:
			sendErr = cfgErr
		case strings.TrimSpace(cfg.APIKey) == "" || strings.TrimSpace(cfg.From) == "":
			sendErr = ErrEmailResendNotConfigured
		default:
			sendErr = s.resendClientForUse().Send(ctx, cfg, trimmedRecipient, sanitizedSubject, htmlBody)
		}
	case EmailProviderSMTP:
		cfg, cfgErr := s.GetSMTPConfig(ctx)
		if cfgErr != nil {
			sendErr = cfgErr
		} else {
			sendErr = s.smtpMailerForUse().Send(ctx, cfg, trimmedRecipient, sanitizedSubject, htmlBody)
		}
	default:
		sendErr = fmt.Errorf("%w: unsupported transport %q", ErrInvalidEmailRouting, provider)
	}
	s.recordEmailSend(ctx, purpose, provider, sendErr == nil)
	return sendErr
}

func (s *EmailService) resolveProviderForDelivery(ctx context.Context, purpose string) (string, error) {
	provider := s.resolveEmailProvider(ctx, purpose)
	if provider != EmailProviderResend {
		return EmailProviderSMTP, nil
	}
	quota, err := s.GetResendQuota(ctx)
	if err != nil {
		slog.Warn("failed to load Resend quota, using defaults", "error", err)
		quota = DefaultResendQuota()
	}
	todayUsed, monthUsed := s.resendDeliveredCounts(ctx)
	dailyReached := quota.Daily > 0 && todayUsed >= quota.Daily
	monthlyReached := quota.Monthly > 0 && monthUsed >= quota.Monthly
	if !dailyReached && !monthlyReached {
		return EmailProviderResend, nil
	}
	if s.smtpConfigured(ctx) {
		slog.Info("Resend quota reached, switching to SMTP", "purpose", purpose)
		return EmailProviderSMTP, nil
	}
	if dailyReached {
		return "", ErrEmailResendDailyQuotaReached
	}
	return "", ErrEmailResendMonthlyQuotaReached
}

func (s *EmailService) smtpConfigured(ctx context.Context) bool {
	cfg, err := s.GetSMTPConfig(ctx)
	return err == nil && strings.TrimSpace(cfg.Host) != "" && strings.TrimSpace(cfg.From) != ""
}

func (s *EmailService) smtpMailerForUse() EmailSMTPMailer {
	if s != nil && s.smtpMailer != nil {
		return s.smtpMailer
	}
	return defaultEmailSMTPMailer{}
}

func (s *EmailService) resendClientForUse() ResendClient {
	if s != nil && s.resendClient != nil {
		return s.resendClient
	}
	return NewHTTPResendClient(nil)
}
