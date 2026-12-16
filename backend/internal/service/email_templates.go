package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	stdhtml "html"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
	"unicode"
	"unicode/utf8"
)

const (
	emailLocaleDefault        = "en"
	emailLocaleChinese        = "zh"
	emailTemplateSubjectLimit = 200
	emailTemplateBodyLimit    = 20000
	emailBrandLimit           = 60
	emailFooterLimit          = 300

	EmailVariableUsageTable = "usage_table"
)

var emailLocales = []string{emailLocaleChinese, emailLocaleDefault}

type EmailTemplateOverride struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type EmailTemplateContent struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type EmailTemplateVariable struct {
	Name        string `json:"name"`
	Sample      string `json:"sample,omitempty"`
	TrustedHTML bool   `json:"trusted_html,omitempty"`
}

type EmailTemplateDetail struct {
	Key           string                          `json:"key"`
	Label         string                          `json:"label"`
	Description   string                          `json:"description"`
	Defaults      map[string]EmailTemplateContent `json:"defaults"`
	Variables     []EmailTemplateVariable         `json:"variables"`
	CustomSubject string                          `json:"custom_subject"`
	CustomBody    string                          `json:"custom_body"`
	IsCustom      bool                            `json:"is_custom"`
}

type EmailTemplatePreviewInput struct {
	Key         string
	Locale      string
	Subject     string
	Body        string
	Brand       *string
	Footer      *string
	Variables   map[string]string
	TrustedHTML map[string]string
}

type EmailTemplatePreview struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

type emailTemplateSpec struct {
	Key            string
	Label          string
	Description    string
	LocaleDefaults map[string]EmailTemplateContent
	Variables      []string
	HTMLVariables  []string
	LocaleSamples  map[string]map[string]string
}

const sampleUsageTableHTML = `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">` +
	`<tr style="color:#64748b;text-align:left;"><th style="padding:6px 4px;border-bottom:1px solid #e2e8f0;">Group</th><th style="padding:6px 4px;border-bottom:1px solid #e2e8f0;">Requests</th><th style="padding:6px 4px;border-bottom:1px solid #e2e8f0;">Quota</th><th style="padding:6px 4px;border-bottom:1px solid #e2e8f0;">Tokens</th></tr>` +
	`<tr><td style="padding:8px 4px;border-bottom:1px solid #f1f5f9;">default</td><td style="padding:8px 4px;border-bottom:1px solid #f1f5f9;">128</td><td style="padding:8px 4px;border-bottom:1px solid #f1f5f9;">$1.23</td><td style="padding:8px 4px;border-bottom:1px solid #f1f5f9;">1,204,880</td></tr></table>`

var emailTemplateSpecs = []emailTemplateSpec{
	{
		Key:         EmailTemplateKeyVerify,
		Label:       "Verification code",
		Description: "Sent for registration, email binding, and account verification codes.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Email verification code",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`<p>Use the verification code below to complete your email verification.</p>` +
					`<p style="font-size:28px;font-weight:700;letter-spacing:6px;text-align:center;">{{.verification_code}}</p>` +
					`<p>The code expires in {{.expires_in_minutes}} minutes. If you did not request it, ignore this message.</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 邮箱验证码",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`<p>请使用以下验证码完成邮箱验证。</p>` +
					`<p style="font-size:28px;font-weight:700;letter-spacing:6px;text-align:center;">{{.verification_code}}</p>` +
					`<p>验证码将在 {{.expires_in_minutes}} 分钟后失效。若非本人操作，请忽略此邮件。</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "verification_code", "expires_in_minutes",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {"verification_code": "123456", "expires_in_minutes": "15"},
			emailLocaleChinese: {"verification_code": "123456", "expires_in_minutes": "15"},
		},
	},
	{
		Key:         EmailTemplateKeyReset,
		Label:       "Password reset",
		Description: "Sent when a user requests a password reset link.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Password reset request",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`<p>We received a request to reset your password. Use the link below to set a new password.</p>` +
					`<p><a href="{{.reset_url}}" style="display:inline-block;padding:10px 18px;border-radius:6px;background:#0f766e;color:#ffffff;text-decoration:none;">Reset password</a></p>` +
					`<p>If the button does not work, copy this link into your browser:<br>{{.reset_url}}</p>` +
					`<p>This link expires in {{.expires_in_minutes}} minutes. If you did not request it, ignore this email.</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 密码重置请求",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`<p>我们收到了密码重置请求，请通过以下链接设置新密码。</p>` +
					`<p><a href="{{.reset_url}}" style="display:inline-block;padding:10px 18px;border-radius:6px;background:#0f766e;color:#ffffff;text-decoration:none;">重置密码</a></p>` +
					`<p>如果按钮无法打开，请复制以下链接到浏览器：<br>{{.reset_url}}</p>` +
					`<p>此链接将在 {{.expires_in_minutes}} 分钟后失效。若非本人操作，请忽略此邮件。</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "reset_url", "expires_in_minutes",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {
				"reset_url":          "https://example.com/reset-password?token=preview",
				"expires_in_minutes": "30",
			},
			emailLocaleChinese: {
				"reset_url":          "https://example.com/reset-password?token=preview",
				"expires_in_minutes": "30",
			},
		},
	},
	{
		Key:         EmailTemplateKeyBinding,
		Label:       "Email binding confirmation",
		Description: "Sent when a user confirms an email address binding.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Email binding confirmation",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`<p>Please confirm the binding of this address: <strong>{{.email}}</strong>.</p>` +
					`{{if .verification_code}}<p>Verification code: <strong>{{.verification_code}}</strong></p>{{end}}` +
					`{{if .binding_url}}<p><a href="{{.binding_url}}">Confirm email binding</a></p>{{end}}` +
					`{{if .expires_in_minutes}}<p>This confirmation expires in {{.expires_in_minutes}} minutes.</p>{{end}}` +
					`<p>If you did not request this change, ignore this email and keep your verification code private.</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 邮箱绑定确认",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`<p>请确认绑定以下邮箱地址：<strong>{{.email}}</strong>。</p>` +
					`{{if .verification_code}}<p>验证码：<strong>{{.verification_code}}</strong></p>{{end}}` +
					`{{if .binding_url}}<p><a href="{{.binding_url}}">确认邮箱绑定</a></p>{{end}}` +
					`{{if .expires_in_minutes}}<p>此确认将在 {{.expires_in_minutes}} 分钟后失效。</p>{{end}}` +
					`<p>若非本人操作，请忽略此邮件，并妥善保管验证码。</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "email", "verification_code", "binding_url", "expires_in_minutes",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {
				"email":              "new-address@example.com",
				"verification_code":  "123456",
				"binding_url":        "https://example.com/email/bind?token=preview",
				"expires_in_minutes": "15",
			},
			emailLocaleChinese: {
				"email":              "new-address@example.com",
				"verification_code":  "123456",
				"binding_url":        "https://example.com/email/bind?token=preview",
				"expires_in_minutes": "15",
			},
		},
	},
	{
		Key:         EmailTemplateKeyQuota,
		Label:       "Quota reminder",
		Description: "Sent when a user's balance or quota reaches a configured threshold.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Quota reminder",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`{{if .title}}<p><strong>{{.title}}</strong></p>{{end}}` +
					`{{if .remaining}}<p>Remaining quota: <strong>{{.remaining}}</strong></p>{{end}}` +
					`{{if .detail}}<p>{{.detail}}</p>{{end}}` +
					`{{if .top_up_url}}<p><a href="{{.top_up_url}}" style="display:inline-block;padding:10px 18px;border-radius:6px;background:#0f766e;color:#ffffff;text-decoration:none;">Recharge now</a></p>{{end}}` +
					`<p>Please recharge in time to avoid service interruption.</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 额度提醒",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`{{if .title}}<p><strong>{{.title}}</strong></p>{{end}}` +
					`{{if .remaining}}<p>当前剩余额度：<strong>{{.remaining}}</strong></p>{{end}}` +
					`{{if .detail}}<p>{{.detail}}</p>{{end}}` +
					`{{if .top_up_url}}<p><a href="{{.top_up_url}}" style="display:inline-block;padding:10px 18px;border-radius:6px;background:#0f766e;color:#ffffff;text-decoration:none;">立即充值</a></p>{{end}}` +
					`<p>请及时充值，以免影响正常使用。</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "title", "remaining", "detail", "top_up_url",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {
				"title":      "Your quota is running low",
				"remaining":  "5,000",
				"detail":     "The alert threshold was reached on your account.",
				"top_up_url": "https://example.com/recharge",
			},
			emailLocaleChinese: {
				"title":      "您的额度即将用尽",
				"remaining":  "5,000",
				"detail":     "您的账号已达到配置的额度提醒阈值。",
				"top_up_url": "https://example.com/recharge",
			},
		},
	},
	{
		Key:         EmailTemplateKeySecurity,
		Label:       "Security notice",
		Description: "Sent when an account security setting changes.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Security notice",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`<p>A security setting on your account changed: <strong>{{.event}}</strong>.</p>` +
					`{{if .detail}}<p>{{.detail}}</p>{{end}}` +
					`<p>If you did not perform this action, secure your account and contact an administrator immediately.</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 账号安全提醒",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`<p>您的账号安全设置发生了变更：<strong>{{.event}}</strong>。</p>` +
					`{{if .detail}}<p>{{.detail}}</p>{{end}}` +
					`<p>若非本人操作，请立即检查账号安全设置并联系管理员。</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "event", "detail",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {"event": "Password changed", "detail": "The change was recorded on 2026-12-16."},
			emailLocaleChinese: {"event": "密码已修改", "detail": "该变更记录于 2026-12-16。"},
		},
	},
	{
		Key:         EmailTemplateKeyTicket,
		Label:       "Support ticket",
		Description: "Sent for support ticket creation and status notifications.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] {{.kind}} #{{.ticket_id}}: {{.title}}",
				Body: `<p>Hello {{.recipient_name}},</p>` +
					`<p><strong>{{.kind}}</strong></p>` +
					`<ul>` +
					`<li>Ticket ID: #{{.ticket_id}}</li>` +
					`<li>Title: {{.title}}</li>` +
					`<li>Category: {{.category}}</li>` +
					`<li>Status: {{.status}}</li>` +
					`<li>User: {{.user}}</li>` +
					`</ul>` +
					`<p style="white-space:pre-wrap;">{{.content}}</p>`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] {{.kind}} #{{.ticket_id}}：{{.title}}",
				Body: `<p>{{.recipient_name}}，您好：</p>` +
					`<p><strong>{{.kind}}</strong></p>` +
					`<ul>` +
					`<li>工单编号：#{{.ticket_id}}</li>` +
					`<li>标题：{{.title}}</li>` +
					`<li>分类：{{.category}}</li>` +
					`<li>状态：{{.status}}</li>` +
					`<li>用户：{{.user}}</li>` +
					`</ul>` +
					`<p style="white-space:pre-wrap;">{{.content}}</p>`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "kind", "ticket_id", "title", "category", "status", "user", "content",
		},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {
				"kind": "New ticket", "ticket_id": "12", "title": "API request fails", "category": "api",
				"status": "pending", "user": "alice", "content": "The request returned HTTP 500 this morning.",
			},
			emailLocaleChinese: {
				"kind": "新工单", "ticket_id": "12", "title": "API 请求失败", "category": "API",
				"status": "待处理", "user": "alice", "content": "今天上午请求持续返回 HTTP 500。",
			},
		},
	},
	{
		Key:         EmailTemplateKeyUsage,
		Label:       "Daily usage report",
		Description: "Sent as a daily usage summary with a server-rendered group table.",
		LocaleDefaults: map[string]EmailTemplateContent{
			emailLocaleDefault: {
				Subject: "[{{.site_name}}] Daily usage report",
				Body: `<p style="margin:0 0 4px;font-size:15px;font-weight:600;">{{.greeting}}</p>` +
					`<p style="margin:0 0 16px;color:#64748b;font-size:13px;">{{.date_range}}</p>` +
					`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:separate;border-spacing:8px 0;"><tr>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">Requests</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.request_count}}</div></td>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">Quota</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.quota}}</div></td>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">Tokens</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.total_tokens}}</div></td>` +
					`</tr></table>` +
					`{{if .quota_note}}<p style="margin:12px 0 0;color:#475569;font-size:13px;">{{.quota_note}}</p>{{end}}` +
					`{{if .group_title}}<p style="margin:20px 0 8px;font-size:14px;font-weight:600;">{{.group_title}}</p>{{end}}` +
					`{{.usage_table}}` +
					`{{if .footer}}<p style="margin:18px 0 0;color:#94a3b8;font-size:12px;">{{.footer}}</p>{{end}}`,
			},
			emailLocaleChinese: {
				Subject: "[{{.site_name}}] 每日用量日报",
				Body: `<p style="margin:0 0 4px;font-size:15px;font-weight:600;">{{.greeting}}</p>` +
					`<p style="margin:0 0 16px;color:#64748b;font-size:13px;">{{.date_range}}</p>` +
					`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:separate;border-spacing:8px 0;"><tr>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">请求数</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.request_count}}</div></td>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">额度消耗</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.quota}}</div></td>` +
					`<td width="33%" style="border:1px solid #e2e8f0;border-radius:8px;padding:10px 12px;"><div style="color:#64748b;font-size:12px;">Tokens</div><div style="font-size:18px;font-weight:600;margin-top:2px;">{{.total_tokens}}</div></td>` +
					`</tr></table>` +
					`{{if .quota_note}}<p style="margin:12px 0 0;color:#475569;font-size:13px;">{{.quota_note}}</p>{{end}}` +
					`{{if .group_title}}<p style="margin:20px 0 8px;font-size:14px;font-weight:600;">{{.group_title}}</p>{{end}}` +
					`{{.usage_table}}` +
					`{{if .footer}}<p style="margin:18px 0 0;color:#94a3b8;font-size:12px;">{{.footer}}</p>{{end}}`,
			},
		},
		Variables: []string{
			"site_name", "brand", "recipient_name", "recipient_email", "greeting", "date_range",
			"request_count", "quota", "total_tokens", "quota_note", "group_title", "usage_table", "footer",
		},
		HTMLVariables: []string{EmailVariableUsageTable},
		LocaleSamples: map[string]map[string]string{
			emailLocaleDefault: {
				"greeting":      "Hello Alex, here is your usage report for 2026-12-16.",
				"date_range":    "Period: 2026-12-16 00:00 to 22:00 (UTC+8)",
				"request_count": "128",
				"quota":         "$1.23",
				"total_tokens":  "1,204,880",
				"quota_note":    "Balance usage $1.00, subscription usage $0.23.",
				"group_title":   "Group breakdown",
				"footer":        "Statistics collected at 22:00 UTC+8.",
			},
			emailLocaleChinese: {
				"greeting":      "张明，您好。以下是 2026-12-16 的用量报告。",
				"date_range":    "统计范围：2026-12-16 00:00 至 22:00（UTC+8）",
				"request_count": "128",
				"quota":         "$1.23",
				"total_tokens":  "1,204,880",
				"quota_note":    "余额消耗 $1.00，订阅消耗 $0.23。",
				"group_title":   "分组明细",
				"footer":        "统计截止时间：UTC+8 22:00。",
			},
		},
	},
}

func SupportedEmailLocales() []string {
	return append([]string(nil), emailLocales...)
}

func emailTemplateSpecFor(key string) (emailTemplateSpec, bool) {
	normalized := strings.ToLower(strings.TrimSpace(key))
	for _, spec := range emailTemplateSpecs {
		if spec.Key == normalized {
			return spec, true
		}
	}
	return emailTemplateSpec{}, false
}

func normalizeEmailLocale(raw string) string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return emailLocaleDefault
	}
	for _, part := range strings.Split(trimmed, ",") {
		tag := strings.TrimSpace(strings.Split(part, ";")[0])
		if strings.HasPrefix(tag, "zh") || tag == "cn" {
			return emailLocaleChinese
		}
		if strings.HasPrefix(tag, "en") {
			return emailLocaleDefault
		}
	}
	return emailLocaleDefault
}

func (s *EmailService) siteNameForEmail(ctx context.Context) string {
	raw, err := s.settingValue(ctx, SettingKeySiteName)
	if err != nil {
		if !errors.Is(err, ErrSettingNotFound) {
			return defaultSiteName
		}
		return defaultSiteName
	}
	if strings.TrimSpace(raw) == "" {
		return defaultSiteName
	}
	return strings.TrimSpace(raw)
}

func (s *EmailService) loadEmailTemplateOverrides(ctx context.Context) (map[string]EmailTemplateOverride, error) {
	raw, err := s.settingValue(ctx, SettingKeyEmailTemplateOverrides)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return map[string]EmailTemplateOverride{}, nil
		}
		return nil, err
	}
	return decodeEmailTemplateOverrides(raw)
}

func decodeEmailTemplateOverrides(raw string) (map[string]EmailTemplateOverride, error) {
	overrides := map[string]EmailTemplateOverride{}
	if strings.TrimSpace(raw) == "" {
		return overrides, nil
	}
	var stored map[string]EmailTemplateOverride
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, fmt.Errorf("%w: decode template overrides: %v", ErrInvalidEmailTemplate, err)
	}
	for key, override := range stored {
		normalizedKey := strings.ToLower(strings.TrimSpace(key))
		if _, ok := emailTemplateSpecFor(normalizedKey); !ok {
			return nil, fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, key)
		}
		if err := validateEmailTemplateEntry(normalizedKey, override.Subject, override.Body); err != nil {
			return nil, err
		}
		overrides[normalizedKey] = EmailTemplateOverride{
			Subject: strings.TrimSpace(override.Subject),
			Body:    override.Body,
		}
	}
	return overrides, nil
}

func (s *EmailService) saveEmailTemplateOverrides(ctx context.Context, overrides map[string]EmailTemplateOverride) error {
	if s == nil || s.settingRepo == nil {
		return errors.New("setting repository is not configured")
	}
	if len(overrides) == 0 {
		if err := s.settingRepo.Delete(ctx, SettingKeyEmailTemplateOverrides); err != nil && !errors.Is(err, ErrSettingNotFound) {
			return err
		}
		return nil
	}
	encoded, err := json.Marshal(overrides)
	if err != nil {
		return err
	}
	return s.settingRepo.Set(ctx, SettingKeyEmailTemplateOverrides, string(encoded))
}

func emailTemplateDetailFor(spec emailTemplateSpec, override EmailTemplateOverride) EmailTemplateDetail {
	defaults := make(map[string]EmailTemplateContent, len(spec.LocaleDefaults))
	for locale, content := range spec.LocaleDefaults {
		defaults[locale] = content
	}
	trusted := make(map[string]struct{}, len(spec.HTMLVariables))
	for _, name := range spec.HTMLVariables {
		trusted[name] = struct{}{}
	}
	sample := spec.LocaleSamples[emailLocaleDefault]
	variables := make([]EmailTemplateVariable, 0, len(spec.Variables))
	for _, name := range spec.Variables {
		sampleValue := sample[name]
		if name == "site_name" || name == "brand" {
			sampleValue = defaultSiteName
		} else if name == "recipient_name" {
			sampleValue = "Alex"
		} else if name == "recipient_email" {
			sampleValue = "alex@example.com"
		} else if name == EmailVariableUsageTable {
			sampleValue = sampleUsageTableHTML
		}
		_, isHTML := trusted[name]
		variables = append(variables, EmailTemplateVariable{Name: name, Sample: sampleValue, TrustedHTML: isHTML})
	}
	customSubject := strings.TrimSpace(override.Subject)
	customBody := override.Body
	return EmailTemplateDetail{
		Key:           spec.Key,
		Label:         spec.Label,
		Description:   spec.Description,
		Defaults:      defaults,
		Variables:     variables,
		CustomSubject: customSubject,
		CustomBody:    customBody,
		IsCustom:      customSubject != "" || strings.TrimSpace(customBody) != "",
	}
}

func (s *EmailService) ListEmailTemplates(ctx context.Context) ([]EmailTemplateDetail, error) {
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]EmailTemplateDetail, 0, len(emailTemplateSpecs))
	for _, spec := range emailTemplateSpecs {
		items = append(items, emailTemplateDetailFor(spec, overrides[spec.Key]))
	}
	return items, nil
}

func (s *EmailService) GetEmailTemplate(ctx context.Context, key string) (EmailTemplateDetail, error) {
	spec, ok := emailTemplateSpecFor(key)
	if !ok {
		return EmailTemplateDetail{}, fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, key)
	}
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return EmailTemplateDetail{}, err
	}
	return emailTemplateDetailFor(spec, overrides[spec.Key]), nil
}

func (s *EmailService) UpdateEmailTemplate(ctx context.Context, key, subject, body string) (EmailTemplateDetail, error) {
	spec, ok := emailTemplateSpecFor(key)
	if !ok {
		return EmailTemplateDetail{}, fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, key)
	}
	if err := validateEmailTemplateEntry(spec.Key, subject, body); err != nil {
		return EmailTemplateDetail{}, err
	}
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return EmailTemplateDetail{}, err
	}
	trimmedSubject := strings.TrimSpace(subject)
	if trimmedSubject == "" && strings.TrimSpace(body) == "" {
		delete(overrides, spec.Key)
	} else {
		overrides[spec.Key] = EmailTemplateOverride{Subject: trimmedSubject, Body: body}
	}
	if err := s.saveEmailTemplateOverrides(ctx, overrides); err != nil {
		return EmailTemplateDetail{}, err
	}
	return emailTemplateDetailFor(spec, overrides[spec.Key]), nil
}

func (s *EmailService) RestoreEmailTemplate(ctx context.Context, key string) (EmailTemplateDetail, error) {
	spec, ok := emailTemplateSpecFor(key)
	if !ok {
		return EmailTemplateDetail{}, fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, key)
	}
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return EmailTemplateDetail{}, err
	}
	delete(overrides, spec.Key)
	if err := s.saveEmailTemplateOverrides(ctx, overrides); err != nil {
		return EmailTemplateDetail{}, err
	}
	return emailTemplateDetailFor(spec, EmailTemplateOverride{}), nil
}

func (s *EmailService) PreviewEmailTemplate(ctx context.Context, input EmailTemplatePreviewInput) (EmailTemplatePreview, error) {
	spec, ok := emailTemplateSpecFor(input.Key)
	if !ok {
		return EmailTemplatePreview{}, fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, input.Key)
	}
	locale := normalizeEmailLocale(input.Locale)
	if err := validateTrustedHTMLEntries(spec.Key, input.TrustedHTML); err != nil {
		return EmailTemplatePreview{}, err
	}
	subject := strings.TrimSpace(input.Subject)
	body := input.Body
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return EmailTemplatePreview{}, err
	}
	effective := effectiveEmailTemplateContent(spec, locale, overrides)
	if subject == "" {
		subject = effective.Subject
	}
	if strings.TrimSpace(body) == "" {
		body = effective.Body
	}
	if err := validateEmailTemplateEntry(spec.Key, subject, body); err != nil {
		return EmailTemplatePreview{}, err
	}
	layout, err := s.previewEmailLayout(ctx, input.Brand, input.Footer)
	if err != nil {
		return EmailTemplatePreview{}, err
	}
	variables := emailTemplateSampleVariables(spec, locale, s.siteNameForEmail(ctx))
	for key, value := range input.Variables {
		variables[key] = value
	}
	trusted := map[string]string{}
	if spec.Key == EmailTemplateKeyUsage && input.TrustedHTML == nil {
		trusted[EmailVariableUsageTable] = sampleUsageTableHTML
	} else {
		for key, value := range input.TrustedHTML {
			trusted[key] = value
		}
	}
	rendered, err := renderEmailTemplate(spec, subject, body, locale, layout, s.siteNameForEmail(ctx), variables, trusted)
	if err != nil {
		return EmailTemplatePreview{}, err
	}
	return EmailTemplatePreview{Subject: rendered.Subject, HTML: rendered.HTML}, nil
}

func (s *EmailService) previewEmailLayout(ctx context.Context, brandOverride, footerOverride *string) (EmailLayout, error) {
	layout, err := s.GetEmailLayout(ctx)
	if err != nil {
		return EmailLayout{}, err
	}
	if brandOverride != nil {
		layout.Brand = strings.TrimSpace(*brandOverride)
	}
	if footerOverride != nil {
		layout.Footer = strings.TrimSpace(*footerOverride)
	}
	if brandOverride != nil || footerOverride != nil {
		if err := validateEmailLayout(layout); err != nil {
			return EmailLayout{}, err
		}
	}
	return layout, nil
}

func validateTrustedHTMLEntries(key string, trusted map[string]string) error {
	if trusted == nil {
		return nil
	}
	if strings.ToLower(strings.TrimSpace(key)) != EmailPurposeUsage {
		return fmt.Errorf("%w: trusted HTML is only allowed for the usage template", ErrInvalidEmailTemplate)
	}
	for name := range trusted {
		if name != EmailVariableUsageTable {
			return fmt.Errorf("%w: unsupported trusted HTML variable %q", ErrInvalidEmailTemplate, name)
		}
	}
	return nil
}

func validateEmailTemplateEntry(key, subject, body string) error {
	if _, ok := emailTemplateSpecFor(key); !ok {
		return fmt.Errorf("%w: unknown template key %q", ErrInvalidEmailTemplate, key)
	}
	if utf8.RuneCountInString(subject) > emailTemplateSubjectLimit {
		return fmt.Errorf("%w: subject for %s cannot exceed %d characters", ErrInvalidEmailTemplate, key, emailTemplateSubjectLimit)
	}
	if hasControlChar(subject, false) {
		return fmt.Errorf("%w: subject for %s must be a single line without control characters", ErrInvalidEmailTemplate, key)
	}
	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("%w: subject for %s must be a single line", ErrInvalidEmailTemplate, key)
	}
	if err := validateEmailTemplateText(body, emailTemplateBodyLimit); err != nil {
		return fmt.Errorf("%w: body for %s: %v", ErrInvalidEmailTemplate, key, err)
	}
	if _, err := texttemplate.New("subject").Option("missingkey=zero").Parse(subject); err != nil {
		return fmt.Errorf("%w: parse subject for %s: %v", ErrInvalidEmailTemplate, key, err)
	}
	if _, err := htmltemplate.New("body").Option("missingkey=zero").Parse(body); err != nil {
		return fmt.Errorf("%w: parse body for %s: %v", ErrInvalidEmailTemplate, key, err)
	}
	return nil
}

func validateEmailTemplateText(text string, limit int) error {
	if utf8.RuneCountInString(text) > limit {
		return fmt.Errorf("length cannot exceed %d characters", limit)
	}
	for _, r := range text {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return errors.New("contains control characters")
		}
	}
	return nil
}

func hasControlChar(value string, allowWhitespaceControls bool) bool {
	for _, r := range value {
		if !unicode.IsControl(r) {
			continue
		}
		if allowWhitespaceControls && (r == '\n' || r == '\t') {
			continue
		}
		return true
	}
	return false
}

func validateEmailTemplateSource(name, source string) error {
	if _, err := texttemplate.New(name).Option("missingkey=zero").Parse(source); err != nil {
		return fmt.Errorf("parse %s template: %v", name, err)
	}
	return nil
}

func emailTemplateSampleVariables(spec emailTemplateSpec, locale, siteName string) map[string]string {
	variables := map[string]string{
		"site_name":       siteName,
		"brand":           siteName,
		"recipient_email": "alex@example.com",
	}
	if locale == emailLocaleChinese {
		variables["recipient_name"] = "张明"
	} else {
		variables["recipient_name"] = "Alex"
	}
	for key, value := range spec.LocaleSamples[locale] {
		variables[key] = value
	}
	return variables
}

func (s *EmailService) renderEmailTemplateForSend(ctx context.Context, spec emailTemplateSpec, locale string, variables map[string]string, trusted map[string]string) (EmailTemplatePreview, error) {
	overrides, err := s.loadEmailTemplateOverrides(ctx)
	if err != nil {
		return EmailTemplatePreview{}, err
	}
	content := effectiveEmailTemplateContent(spec, locale, overrides)
	if err := validateEmailTemplateEntry(spec.Key, content.Subject, content.Body); err != nil {
		return EmailTemplatePreview{}, err
	}
	layout, err := s.GetEmailLayout(ctx)
	if err != nil {
		return EmailTemplatePreview{}, err
	}
	return renderEmailTemplate(spec, content.Subject, content.Body, locale, layout, s.siteNameForEmail(ctx), variables, trusted)
}

func effectiveEmailTemplateContent(spec emailTemplateSpec, locale string, overrides map[string]EmailTemplateOverride) EmailTemplateContent {
	content := spec.LocaleDefaults[locale]
	if override, ok := overrides[spec.Key]; ok {
		if strings.TrimSpace(override.Subject) != "" {
			content.Subject = override.Subject
		}
		if strings.TrimSpace(override.Body) != "" {
			content.Body = override.Body
		}
	}
	return content
}

func renderEmailTemplate(spec emailTemplateSpec, subjectSource, bodySource, locale string, layout EmailLayout, siteName string, variables, trusted map[string]string) (EmailTemplatePreview, error) {
	textVariables := make(map[string]string, len(variables)+4)
	for key, value := range variables {
		textVariables[key] = value
	}
	for _, name := range spec.Variables {
		if _, ok := textVariables[name]; !ok {
			textVariables[name] = ""
		}
	}
	if strings.TrimSpace(textVariables["site_name"]) == "" {
		textVariables["site_name"] = siteName
	}
	if strings.TrimSpace(textVariables["recipient_email"]) == "" {
		textVariables["recipient_email"] = ""
	}
	if strings.TrimSpace(textVariables["recipient_name"]) == "" {
		textVariables["recipient_name"] = emailRecipientName(textVariables["recipient_email"])
	}
	if strings.TrimSpace(textVariables["brand"]) == "" {
		textVariables["brand"] = siteName
	}
	brand := strings.TrimSpace(layout.Brand)
	if brand == "" {
		brand = siteName
	} else {
		renderedBrand, err := executeEmailTextTemplate("brand", brand, textVariables)
		if err != nil {
			return EmailTemplatePreview{}, fmt.Errorf("%w: %v", ErrInvalidEmailLayout, err)
		}
		brand = strings.TrimSpace(renderedBrand)
		if brand == "" {
			brand = siteName
		}
	}
	textVariables["brand"] = brand

	footerSource := strings.TrimSpace(layout.Footer)
	if footerSource == "" {
		if locale == emailLocaleChinese {
			footerSource = "此邮件由 {{.site_name}} 自动发送，请勿直接回复。"
		} else {
			footerSource = "This email was sent automatically by {{.site_name}}. Please do not reply."
		}
	}
	footer, err := executeEmailTextTemplate("footer", footerSource, textVariables)
	if err != nil {
		return EmailTemplatePreview{}, fmt.Errorf("%w: %v", ErrInvalidEmailLayout, err)
	}
	footer = strings.TrimSpace(footer)
	if footer == "" {
		footer = brand
	}

	subject, err := executeEmailTextTemplate("subject", subjectSource, textVariables)
	if err != nil {
		return EmailTemplatePreview{}, fmt.Errorf("%w: render subject for %s: %v", ErrInvalidEmailTemplate, spec.Key, err)
	}
	subject = sanitizeRenderedEmailSubject(subject)
	if subject == "" {
		return EmailTemplatePreview{}, fmt.Errorf("%w: rendered subject for %s is empty", ErrInvalidEmailTemplate, spec.Key)
	}

	bodyValues := make(map[string]any, len(textVariables)+len(trusted))
	for key, value := range textVariables {
		bodyValues[key] = value
	}
	for key, value := range trusted {
		bodyValues[key] = htmltemplate.HTML(value)
	}
	for _, name := range spec.HTMLVariables {
		if _, ok := trusted[name]; !ok {
			bodyValues[name] = htmltemplate.HTML("")
		}
	}
	bodyTemplate, err := htmltemplate.New("body").Option("missingkey=zero").Parse(bodySource)
	if err != nil {
		return EmailTemplatePreview{}, fmt.Errorf("%w: parse body for %s: %v", ErrInvalidEmailTemplate, spec.Key, err)
	}
	var renderedBody bytes.Buffer
	if err := bodyTemplate.Execute(&renderedBody, bodyValues); err != nil {
		return EmailTemplatePreview{}, fmt.Errorf("%w: render body for %s: %v", ErrInvalidEmailTemplate, spec.Key, err)
	}
	if strings.TrimSpace(renderedBody.String()) == "" {
		return EmailTemplatePreview{}, fmt.Errorf("%w: rendered body for %s is empty", ErrInvalidEmailTemplate, spec.Key)
	}
	html := renderEmailDocument(renderedBody.String(), brand, footer, locale)
	return EmailTemplatePreview{Subject: subject, HTML: html}, nil
}

func executeEmailTextTemplate(name, source string, values map[string]string) (string, error) {
	parsed, err := texttemplate.New(name).Option("missingkey=zero").Parse(source)
	if err != nil {
		return "", fmt.Errorf("parse %s template: %v", name, err)
	}
	var rendered bytes.Buffer
	if err := parsed.Execute(&rendered, values); err != nil {
		return "", fmt.Errorf("render %s template: %v", name, err)
	}
	return rendered.String(), nil
}

func sanitizeRenderedEmailSubject(value string) string {
	var builder strings.Builder
	for _, r := range value {
		if unicode.IsControl(r) {
			if unicode.IsSpace(r) {
				builder.WriteRune(' ')
			}
			continue
		}
		builder.WriteRune(r)
	}
	return strings.TrimSpace(builder.String())
}

func renderEmailDocument(content, brand, footer, locale string) string {
	lang := emailLocaleDefault
	if locale == emailLocaleChinese {
		lang = emailLocaleChinese
	}
	return `<!DOCTYPE html><html lang="` + lang + `"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>` +
		`body{margin:0;padding:24px 12px;background:#f1f5f9;color:#1e293b;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;}` +
		`.container{max-width:640px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:10px;overflow:hidden;}` +
		`.brand{padding:20px 28px;border-bottom:1px solid #e2e8f0;font-size:17px;font-weight:700;color:#0f172a;}` +
		`.content{padding:28px;font-size:14px;line-height:1.7;}` +
		`.footer{padding:16px 28px;border-top:1px solid #e2e8f0;background:#f8fafc;color:#64748b;font-size:12px;line-height:1.6;}` +
		`a{color:#0f766e;}` +
		`</style></head><body><div class="container"><div class="brand">` + stdhtml.EscapeString(brand) + `</div>` +
		`<div class="content">` + content + `</div>` +
		`<div class="footer">` + stdhtml.EscapeString(footer) + `</div></div></body></html>`
}
