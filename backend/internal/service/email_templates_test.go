package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmailTemplatesCoverRequiredKeysAndLocales(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	items, err := fixture.service.ListEmailTemplates(ctx)
	require.NoError(t, err)
	require.Len(t, items, 7)

	expectedKeys := []string{
		EmailTemplateKeyVerify,
		EmailTemplateKeyReset,
		EmailTemplateKeyBinding,
		EmailTemplateKeyQuota,
		EmailTemplateKeySecurity,
		EmailTemplateKeyTicket,
		EmailTemplateKeyUsage,
	}
	for index, key := range expectedKeys {
		item := items[index]
		require.Equal(t, key, item.Key)
		require.NotEmpty(t, item.Label)
		require.NotEmpty(t, item.Description)
		require.Contains(t, item.Defaults, "zh")
		require.Contains(t, item.Defaults, "en")
		require.NotEmpty(t, item.Defaults["zh"].Subject)
		require.NotEmpty(t, item.Defaults["zh"].Body)
		require.NotEmpty(t, item.Defaults["en"].Subject)
		require.NotEmpty(t, item.Defaults["en"].Body)
		require.NotEmpty(t, item.Variables)
		require.False(t, item.IsCustom)
	}
	require.ElementsMatch(t, []string{"zh", "en"}, SupportedEmailLocales())
}

func TestEmailTemplateOverrideSaveRestoreAndUnknownKey(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	updated, err := fixture.service.UpdateEmailTemplate(
		ctx,
		EmailTemplateKeyVerify,
		"[{{.site_name}}] Custom code {{.verification_code}}",
		"<p>{{.recipient_name}} {{.verification_code}}</p>",
	)
	require.NoError(t, err)
	require.True(t, updated.IsCustom)
	require.Equal(t, "[{{.site_name}}] Custom code {{.verification_code}}", updated.CustomSubject)
	require.Equal(t, "<p>{{.recipient_name}} {{.verification_code}}</p>", updated.CustomBody)

	preview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyVerify,
		Locale: "en",
	})
	require.NoError(t, err)
	require.Contains(t, preview.Subject, "Custom code")
	require.Contains(t, preview.HTML, "Alex")

	restored, err := fixture.service.RestoreEmailTemplate(ctx, EmailTemplateKeyVerify)
	require.NoError(t, err)
	require.False(t, restored.IsCustom)
	require.Empty(t, restored.CustomSubject)
	require.Contains(t, restored.Defaults["en"].Subject, "Email verification code")

	_, err = fixture.service.GetEmailTemplate(ctx, "unknown")
	require.ErrorIs(t, err, ErrInvalidEmailTemplate)
	_, err = fixture.service.UpdateEmailTemplate(ctx, "unknown", "subject", "<p>body</p>")
	require.ErrorIs(t, err, ErrInvalidEmailTemplate)
	_, err = fixture.service.RestoreEmailTemplate(ctx, "unknown")
	require.ErrorIs(t, err, ErrInvalidEmailTemplate)
}

func TestEmailTemplateValidationLimitsAndControlChars(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	cases := []struct {
		name    string
		key     string
		subject string
		body    string
	}{
		{name: "subject too long", key: "verify", subject: strings.Repeat("a", 201), body: "<p>ok</p>"},
		{name: "subject multiline", key: "verify", subject: "line1\nline2", body: "<p>ok</p>"},
		{name: "subject control", key: "verify", subject: "bad\x00subject", body: "<p>ok</p>"},
		{name: "body too long", key: "verify", subject: "ok", body: strings.Repeat("a", 20001)},
		{name: "body control", key: "verify", subject: "ok", body: "<p>bad\x07body</p>"},
		{name: "subject parse error", key: "verify", subject: "{{.site_name", body: "<p>ok</p>"},
		{name: "body parse error", key: "verify", subject: "ok", body: "<p>{{.site_name</p>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture.service.UpdateEmailTemplate(ctx, tc.key, tc.subject, tc.body)
			require.Error(t, err)
			require.True(t, errors.Is(err, ErrInvalidEmailTemplate), "unexpected error: %v", err)
		})
	}
}

func TestEmailTemplatePreviewEscapesVariablesAndRendersSubject(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()
	brand := `Brand <b>x</b>`
	footer := `Footer & <i>y</i>`

	preview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:     EmailTemplateKeyVerify,
		Locale:  "en",
		Subject: "Code for {{.recipient_name}}",
		Body:    "<p>{{.recipient_name}}</p><p>{{.verification_code}}</p>",
		Brand:   &brand,
		Footer:  &footer,
		Variables: map[string]string{
			"recipient_name":    `<script>alert("x")</script>`,
			"verification_code": `<b>123456</b>`,
		},
	})
	require.NoError(t, err)
	require.Contains(t, preview.Subject, `<script>alert("x")</script>`)
	require.NotContains(t, preview.HTML, `<script>alert("x")</script>`)
	require.Contains(t, preview.HTML, `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`)
	require.Contains(t, preview.HTML, `&lt;b&gt;123456&lt;/b&gt;`)
	require.NotContains(t, preview.HTML, `Brand <b>x</b>`)
	require.Contains(t, preview.HTML, `Brand &lt;b&gt;x&lt;/b&gt;`)
	require.Contains(t, preview.HTML, `Footer &amp; &lt;i&gt;y&lt;/i&gt;`)
}

func TestEmailTemplateUsageTrustedHTMLRules(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	_, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:         EmailTemplateKeyVerify,
		TrustedHTML: map[string]string{},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailTemplate), "unexpected error: %v", err)

	_, err = fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:         EmailTemplateKeyUsage,
		TrustedHTML: map[string]string{"other": "<b>x</b>"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailTemplate), "unexpected error: %v", err)

	preview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyUsage,
		Locale: "en",
		Variables: map[string]string{
			"greeting": "<b>escaped</b>",
		},
		TrustedHTML: map[string]string{
			EmailVariableUsageTable: `<table id="trusted-usage"><tr><td>1</td></tr></table>`,
		},
	})
	require.NoError(t, err)
	require.Contains(t, preview.HTML, `<table id="trusted-usage">`)
	require.NotContains(t, preview.HTML, `<b>escaped</b>`)
	require.Contains(t, preview.HTML, `&lt;b&gt;escaped&lt;/b&gt;`)

	samplePreview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyUsage,
		Locale: "en",
	})
	require.NoError(t, err)
	require.Contains(t, samplePreview.HTML, `<table role="presentation"`)
}

func TestEmailTemplateLocaleFallback(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	enPreview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyVerify,
		Locale: "en-US,en;q=0.9",
	})
	require.NoError(t, err)
	require.Contains(t, enPreview.HTML, "Hello")

	zhPreview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyVerify,
		Locale: "zh-CN,zh;q=0.9",
	})
	require.NoError(t, err)
	require.Contains(t, zhPreview.HTML, "您好")

	fallbackPreview, err := fixture.service.PreviewEmailTemplate(ctx, EmailTemplatePreviewInput{
		Key:    EmailTemplateKeyVerify,
		Locale: "fr-FR",
	})
	require.NoError(t, err)
	require.Equal(t, enPreview.Subject, fallbackPreview.Subject)
	require.Contains(t, fallbackPreview.HTML, "Hello")
}

func TestEmailLayoutValidationAndPersistence(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	layout, err := fixture.service.UpdateEmailLayout(ctx, EmailLayout{Brand: "  Sub2API cloud  ", Footer: "Line 1\nLine 2"})
	require.NoError(t, err)
	require.Equal(t, "Sub2API cloud", layout.Brand)
	require.Equal(t, "Line 1\nLine 2", layout.Footer)

	loaded, err := fixture.service.GetEmailLayout(ctx)
	require.NoError(t, err)
	require.Equal(t, layout, loaded)

	invalidLand := []EmailLayout{
		{Brand: strings.Repeat("a", 61)},
		{Brand: "bad\tbrand"},
		{Brand: "bad\nbrand"},
		{Footer: strings.Repeat("a", 301)},
		{Footer: "bad\x00footer"},
		{Brand: "{{.broken"},
		{Footer: "{{.broken"},
	}
	for _, candidate := range invalidLand {
		_, err := fixture.service.UpdateEmailLayout(ctx, candidate)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrInvalidEmailLayout), "unexpected error: %v", err)
	}
}

func TestEmailPurposeRoutingDefaultsAndValidation(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	routing, err := fixture.service.GetEmailPurposeRouting(ctx)
	require.NoError(t, err)
	require.Equal(t, EmailProviderSMTP, routing.Global)
	require.Len(t, routing.Purposes, 8)
	for _, purpose := range SupportedEmailPurposes() {
		require.Empty(t, routing.Purposes[purpose])
	}

	updated, err := fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderResend,
		Purposes: map[string]string{
			EmailPurposeVerify:       EmailProviderSMTP,
			EmailPurposeNotification: EmailProviderResend,
			EmailPurposeReset:        "",
		},
	})
	require.NoError(t, err)
	require.Equal(t, EmailProviderResend, updated.Global)
	require.Equal(t, EmailProviderSMTP, updated.Purposes[EmailPurposeVerify])
	require.Equal(t, EmailProviderResend, updated.Purposes[EmailPurposeNotification])
	require.Empty(t, updated.Purposes[EmailPurposeReset])
	require.Empty(t, updated.Purposes[EmailPurposeUsage])

	_, err = fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: "postmark",
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailRouting), "unexpected error: %v", err)

	_, err = fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderSMTP,
		Purposes: map[string]string{
			"unknown": EmailProviderResend,
		},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailRouting), "unexpected error: %v", err)

	_, err = fixture.service.UpdateEmailPurposeRouting(ctx, EmailPurposeRouting{
		Global: EmailProviderSMTP,
		Purposes: map[string]string{
			EmailPurposeVerify: "sendgrid",
		},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailRouting), "unexpected error: %v", err)
}

func TestResendConfigMaskingAndQuota(t *testing.T) {
	fixture := newEmailTestFixture(nil)
	ctx := context.Background()

	view, err := fixture.service.GetResendConfigView(ctx)
	require.NoError(t, err)
	require.False(t, view.APIKeyConfigured)
	require.Empty(t, view.From)

	updated, err := fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		APIKey:  "re_secret_value",
		From:    "Sub2API <noreply@mail.example.com>",
		ReplyTo: "support@mail.example.com",
	})
	require.NoError(t, err)
	require.True(t, updated.APIKeyConfigured)
	require.Equal(t, "Sub2API <noreply@mail.example.com>", updated.From)
	require.Equal(t, "support@mail.example.com", updated.ReplyTo)

	payload, err := json.Marshal(updated)
	require.NoError(t, err)
	require.NotContains(t, string(payload), "re_secret_value")

	preserved, err := fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		From:    "new@mail.example.com",
		ReplyTo: "",
	})
	require.NoError(t, err)
	require.True(t, preserved.APIKeyConfigured)
	rawConfig, err := fixture.service.loadResendConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, "re_secret_value", rawConfig.APIKey)

	cleared, err := fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		From:        "new@mail.example.com",
		ClearAPIKey: true,
	})
	require.NoError(t, err)
	require.False(t, cleared.APIKeyConfigured)

	_, err = fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		APIKey:      "re_another",
		ClearAPIKey: true,
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailResendCfg), "unexpected error: %v", err)

	_, err = fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		APIKey: "re_has space",
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailResendCfg), "unexpected error: %v", err)

	_, err = fixture.service.UpdateResendConfig(ctx, ResendConfigUpdateInput{
		From: "not-an-email",
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailResendCfg), "unexpected error: %v", err)

	quota, err := fixture.service.GetResendQuota(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(100), quota.Daily)
	require.Equal(t, int64(3000), quota.Monthly)

	quota, err = fixture.service.UpdateResendQuota(ctx, ResendQuota{Daily: 250, Monthly: 6000})
	require.NoError(t, err)
	require.Equal(t, int64(250), quota.Daily)
	require.Equal(t, int64(6000), quota.Monthly)

	_, err = fixture.service.UpdateResendQuota(ctx, ResendQuota{Daily: -1, Monthly: 1})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailResendQuota), "unexpected error: %v", err)

	require.NoError(t, fixture.settings.Set(ctx, SettingKeyEmailResendQuota, `{"daily": 50}`))
	partial, err := fixture.service.GetResendQuota(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(50), partial.Daily)
	require.Equal(t, int64(3000), partial.Monthly)
}
