package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SettingKeyEmailTemplateOverrides = "email_template_overrides"
	SettingKeyEmailLayout            = "email_layout"
	SettingKeyEmailPurposeRouting    = "email_purpose_routing"
	SettingKeyEmailResendConfig      = "email_resend_config"
	SettingKeyEmailResendQuota       = "email_resend_quota"

	EmailProviderSMTP   = "smtp"
	EmailProviderResend = "resend"
)

var (
	ErrInvalidEmailPurpose      = infraerrors.BadRequest("INVALID_EMAIL_PURPOSE", "unsupported email purpose")
	ErrInvalidEmailTemplate     = infraerrors.BadRequest("INVALID_EMAIL_TEMPLATE", "invalid email template")
	ErrInvalidEmailLayout       = infraerrors.BadRequest("INVALID_EMAIL_LAYOUT", "invalid email layout")
	ErrInvalidEmailRouting      = infraerrors.BadRequest("INVALID_EMAIL_ROUTING", "invalid email purpose routing")
	ErrInvalidEmailResendCfg    = infraerrors.BadRequest("INVALID_RESEND_CONFIG", "invalid Resend configuration")
	ErrInvalidEmailResendQuota  = infraerrors.BadRequest("INVALID_RESEND_QUOTA", "invalid Resend quota")
	ErrEmailResendQuotaReached  = infraerrors.TooManyRequests("EMAIL_RESEND_QUOTA_REACHED", "Resend sending quota reached")
	ErrEmailResendNotConfigured = infraerrors.ServiceUnavailable("EMAIL_RESEND_NOT_CONFIGURED", "Resend email service is not configured")
)

var emailPurposeOrder = []string{
	EmailPurposeVerify,
	EmailPurposeReset,
	EmailPurposeBinding,
	EmailPurposeSecurity,
	EmailPurposeQuota,
	EmailPurposeUsage,
	EmailPurposeTicket,
	EmailPurposeNotification,
}

type EmailPurposeRouting struct {
	Global   string            `json:"global"`
	Purposes map[string]string `json:"purposes"`
}

type EmailLayout struct {
	Brand  string `json:"brand"`
	Footer string `json:"footer"`
}

type ResendConfig struct {
	APIKey  string `json:"api_key"`
	From    string `json:"from"`
	ReplyTo string `json:"reply_to"`
}

type ResendConfigView struct {
	APIKeyConfigured bool   `json:"api_key_configured"`
	From             string `json:"from"`
	ReplyTo          string `json:"reply_to"`
}

type ResendConfigUpdateInput struct {
	APIKey      string `json:"api_key"`
	From        string `json:"from"`
	ReplyTo     string `json:"reply_to"`
	ClearAPIKey bool   `json:"clear_api_key"`
}

type ResendQuota struct {
	Daily   int64 `json:"daily"`
	Monthly int64 `json:"monthly"`
}

type resendQuotaJSON struct {
	Daily   *int64 `json:"daily"`
	Monthly *int64 `json:"monthly"`
}

func DefaultResendQuota() ResendQuota {
	return ResendQuota{Daily: 100, Monthly: 3000}
}

func SupportedEmailPurposes() []string {
	return append([]string(nil), emailPurposeOrder...)
}

func normalizeEmailPurpose(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func isValidEmailPurpose(raw string) bool {
	purpose := normalizeEmailPurpose(raw)
	for _, candidate := range emailPurposeOrder {
		if purpose == candidate {
			return true
		}
	}
	return false
}

func (s *EmailService) settingValue(ctx context.Context, key string) (string, error) {
	if s == nil || s.settingRepo == nil {
		return "", ErrSettingNotFound
	}
	return s.settingRepo.GetValue(ctx, key)
}

func (s *EmailService) loadEmailPurposeRouting(ctx context.Context) (EmailPurposeRouting, error) {
	raw, err := s.settingValue(ctx, SettingKeyEmailPurposeRouting)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return normalizeEmailPurposeRouting(EmailPurposeRouting{})
		}
		return EmailPurposeRouting{}, err
	}
	if strings.TrimSpace(raw) == "" {
		return normalizeEmailPurposeRouting(EmailPurposeRouting{})
	}
	var stored EmailPurposeRouting
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return EmailPurposeRouting{}, fmt.Errorf("%w: decode purpose routing: %v", ErrInvalidEmailRouting, err)
	}
	return normalizeEmailPurposeRouting(stored)
}

func normalizeEmailPurposeRouting(input EmailPurposeRouting) (EmailPurposeRouting, error) {
	normalized := EmailPurposeRouting{
		Global:   EmailProviderSMTP,
		Purposes: make(map[string]string, len(emailPurposeOrder)),
	}
	for _, purpose := range emailPurposeOrder {
		normalized.Purposes[purpose] = ""
	}
	global := strings.ToLower(strings.TrimSpace(input.Global))
	if global == "" {
		global = EmailProviderSMTP
	}
	if global != EmailProviderSMTP && global != EmailProviderResend {
		return EmailPurposeRouting{}, fmt.Errorf("%w: global transport must be smtp or resend", ErrInvalidEmailRouting)
	}
	normalized.Global = global
	for rawPurpose, rawProvider := range input.Purposes {
		purpose := normalizeEmailPurpose(rawPurpose)
		if !isValidEmailPurpose(purpose) {
			return EmailPurposeRouting{}, fmt.Errorf("%w: unknown purpose %q", ErrInvalidEmailRouting, rawPurpose)
		}
		provider := strings.ToLower(strings.TrimSpace(rawProvider))
		if provider != "" && provider != EmailProviderSMTP && provider != EmailProviderResend {
			return EmailPurposeRouting{}, fmt.Errorf("%w: transport for purpose %q must be smtp, resend, or empty", ErrInvalidEmailRouting, purpose)
		}
		normalized.Purposes[purpose] = provider
	}
	return normalized, nil
}

func (s *EmailService) GetEmailPurposeRouting(ctx context.Context) (EmailPurposeRouting, error) {
	return s.loadEmailPurposeRouting(ctx)
}

func (s *EmailService) UpdateEmailPurposeRouting(ctx context.Context, input EmailPurposeRouting) (EmailPurposeRouting, error) {
	normalized, err := normalizeEmailPurposeRouting(input)
	if err != nil {
		return EmailPurposeRouting{}, err
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return EmailPurposeRouting{}, err
	}
	if s == nil || s.settingRepo == nil {
		return EmailPurposeRouting{}, errors.New("setting repository is not configured")
	}
	if err := s.settingRepo.Set(ctx, SettingKeyEmailPurposeRouting, string(encoded)); err != nil {
		return EmailPurposeRouting{}, err
	}
	return normalized, nil
}

func (s *EmailService) resolveEmailProvider(ctx context.Context, purpose string) string {
	routing, err := s.loadEmailPurposeRouting(ctx)
	if err != nil {
		slog.Warn("failed to load email purpose routing, using SMTP", "error", err)
		return EmailProviderSMTP
	}
	if provider := routing.Purposes[purpose]; provider != "" {
		return provider
	}
	return routing.Global
}

func (s *EmailService) GetEmailLayout(ctx context.Context) (EmailLayout, error) {
	raw, err := s.settingValue(ctx, SettingKeyEmailLayout)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return EmailLayout{}, nil
		}
		return EmailLayout{}, err
	}
	if strings.TrimSpace(raw) == "" {
		return EmailLayout{}, nil
	}
	var layout EmailLayout
	if err := json.Unmarshal([]byte(raw), &layout); err != nil {
		return EmailLayout{}, fmt.Errorf("%w: decode layout: %v", ErrInvalidEmailLayout, err)
	}
	layout.Brand = strings.TrimSpace(layout.Brand)
	layout.Footer = strings.TrimSpace(layout.Footer)
	if err := validateEmailLayout(layout); err != nil {
		return EmailLayout{}, err
	}
	return layout, nil
}

func (s *EmailService) UpdateEmailLayout(ctx context.Context, input EmailLayout) (EmailLayout, error) {
	layout := EmailLayout{
		Brand:  strings.TrimSpace(input.Brand),
		Footer: strings.TrimSpace(input.Footer),
	}
	if err := validateEmailLayout(layout); err != nil {
		return EmailLayout{}, err
	}
	encoded, err := json.Marshal(layout)
	if err != nil {
		return EmailLayout{}, err
	}
	if s == nil || s.settingRepo == nil {
		return EmailLayout{}, errors.New("setting repository is not configured")
	}
	if err := s.settingRepo.Set(ctx, SettingKeyEmailLayout, string(encoded)); err != nil {
		return EmailLayout{}, err
	}
	return layout, nil
}

func validateEmailLayout(layout EmailLayout) error {
	if err := validateEmailTemplateText(layout.Brand, emailBrandLimit); err != nil {
		return fmt.Errorf("%w: brand: %v", ErrInvalidEmailLayout, err)
	}
	if hasControlChar(layout.Brand, false) {
		return fmt.Errorf("%w: brand must be a single line without control characters", ErrInvalidEmailLayout)
	}
	if err := validateEmailTemplateText(layout.Footer, emailFooterLimit); err != nil {
		return fmt.Errorf("%w: footer: %v", ErrInvalidEmailLayout, err)
	}
	if err := validateEmailTemplateSource("brand", layout.Brand); err != nil {
		return fmt.Errorf("%w: brand: %v", ErrInvalidEmailLayout, err)
	}
	if err := validateEmailTemplateSource("footer", layout.Footer); err != nil {
		return fmt.Errorf("%w: footer: %v", ErrInvalidEmailLayout, err)
	}
	return nil
}

func (s *EmailService) loadResendConfig(ctx context.Context) (ResendConfig, error) {
	raw, err := s.settingValue(ctx, SettingKeyEmailResendConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return ResendConfig{}, nil
		}
		return ResendConfig{}, err
	}
	if strings.TrimSpace(raw) == "" {
		return ResendConfig{}, nil
	}
	var cfg ResendConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return ResendConfig{}, fmt.Errorf("%w: decode configuration: %v", ErrInvalidEmailResendCfg, err)
	}
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.From = strings.TrimSpace(cfg.From)
	cfg.ReplyTo = strings.TrimSpace(cfg.ReplyTo)
	if cfg.APIKey != "" {
		if err := validateResendAPIKey(cfg.APIKey); err != nil {
			return ResendConfig{}, err
		}
	}
	if err := validateOptionalEmailAddress(cfg.From, "from"); err != nil {
		return ResendConfig{}, fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	if err := validateOptionalEmailAddress(cfg.ReplyTo, "reply_to"); err != nil {
		return ResendConfig{}, fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	return cfg, nil
}

func (s *EmailService) GetResendConfigView(ctx context.Context) (ResendConfigView, error) {
	cfg, err := s.loadResendConfig(ctx)
	if err != nil {
		return ResendConfigView{}, err
	}
	return ResendConfigView{
		APIKeyConfigured: cfg.APIKey != "",
		From:             cfg.From,
		ReplyTo:          cfg.ReplyTo,
	}, nil
}

func (s *EmailService) UpdateResendConfig(ctx context.Context, input ResendConfigUpdateInput) (ResendConfigView, error) {
	cfg, err := s.loadResendConfig(ctx)
	if err != nil {
		return ResendConfigView{}, err
	}
	apiKey := strings.TrimSpace(input.APIKey)
	if input.ClearAPIKey && apiKey != "" {
		return ResendConfigView{}, fmt.Errorf("%w: api_key and clear_api_key cannot be set together", ErrInvalidEmailResendCfg)
	}
	if input.ClearAPIKey {
		cfg.APIKey = ""
	} else if apiKey != "" {
		if err := validateResendAPIKey(apiKey); err != nil {
			return ResendConfigView{}, err
		}
		cfg.APIKey = apiKey
	}
	cfg.From = strings.TrimSpace(input.From)
	cfg.ReplyTo = strings.TrimSpace(input.ReplyTo)
	if err := validateOptionalEmailAddress(cfg.From, "from"); err != nil {
		return ResendConfigView{}, fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	if err := validateOptionalEmailAddress(cfg.ReplyTo, "reply_to"); err != nil {
		return ResendConfigView{}, fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return ResendConfigView{}, err
	}
	if s == nil || s.settingRepo == nil {
		return ResendConfigView{}, errors.New("setting repository is not configured")
	}
	if err := s.settingRepo.Set(ctx, SettingKeyEmailResendConfig, string(encoded)); err != nil {
		return ResendConfigView{}, err
	}
	return ResendConfigView{APIKeyConfigured: cfg.APIKey != "", From: cfg.From, ReplyTo: cfg.ReplyTo}, nil
}

func validateResendAPIKey(apiKey string) error {
	if strings.TrimSpace(apiKey) == "" {
		return fmt.Errorf("%w: api_key is empty", ErrInvalidEmailResendCfg)
	}
	if strings.IndexFunc(apiKey, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
		return fmt.Errorf("%w: api_key contains invalid characters", ErrInvalidEmailResendCfg)
	}
	return nil
}

func validateOptionalEmailAddress(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	if _, err := parseSMTPAddress(value, field); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	return nil
}

func (s *EmailService) GetResendQuota(ctx context.Context) (ResendQuota, error) {
	defaults := DefaultResendQuota()
	raw, err := s.settingValue(ctx, SettingKeyEmailResendQuota)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return defaults, nil
		}
		return ResendQuota{}, err
	}
	if strings.TrimSpace(raw) == "" {
		return defaults, nil
	}
	var stored resendQuotaJSON
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return ResendQuota{}, fmt.Errorf("%w: decode quota: %v", ErrInvalidEmailResendQuota, err)
	}
	quota := defaults
	if stored.Daily != nil {
		quota.Daily = *stored.Daily
	}
	if stored.Monthly != nil {
		quota.Monthly = *stored.Monthly
	}
	if quota.Daily < 0 || quota.Monthly < 0 {
		return ResendQuota{}, fmt.Errorf("%w: quota values cannot be negative", ErrInvalidEmailResendQuota)
	}
	return quota, nil
}

func (s *EmailService) UpdateResendQuota(ctx context.Context, input ResendQuota) (ResendQuota, error) {
	if input.Daily < 0 || input.Monthly < 0 {
		return ResendQuota{}, fmt.Errorf("%w: quota values cannot be negative", ErrInvalidEmailResendQuota)
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return ResendQuota{}, err
	}
	if s == nil || s.settingRepo == nil {
		return ResendQuota{}, errors.New("setting repository is not configured")
	}
	if err := s.settingRepo.Set(ctx, SettingKeyEmailResendQuota, string(encoded)); err != nil {
		return ResendQuota{}, err
	}
	return input, nil
}
