package domain

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestValidateTicketText(t *testing.T) {
	t.Parallel()

	if !ValidateTicketText("ok", 2, true) {
		t.Fatal("expected text within limit to be accepted")
	}
	if ValidateTicketText("   ", 10, true) {
		t.Fatal("expected blank required text to be rejected")
	}
	if !ValidateTicketText("   ", 10, false) {
		t.Fatal("expected blank optional text to be accepted")
	}
	if ValidateTicketText(strings.Repeat("界", 161), 160, true) {
		t.Fatal("expected rune count over limit to be rejected")
	}
	if ValidateTicketText(string([]byte{0xff}), 10, false) {
		t.Fatal("expected invalid UTF-8 to be rejected")
	}
}

func TestTicketStorageConfigValidation(t *testing.T) {
	t.Parallel()

	const validEndpoint = "https://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
	valid := TicketStorageConfig{
		Enabled:         true,
		Endpoint:        validEndpoint,
		Bucket:          "ticket-assets",
		Region:          "auto",
		AccessKeyID:     "access-key",
		SecretAccessKey: "secret-key",
		RetentionDays:   30,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if !valid.Normalized().Ready() || !valid.Normalized().UploadReady() {
		t.Fatal("expected ready upload config")
	}

	defaultConfig := DefaultTicketStorageConfig()
	if err := defaultConfig.Validate(); err != nil {
		t.Fatalf("default config rejected: %v", err)
	}
	if defaultConfig.Ready() || defaultConfig.UploadReady() {
		t.Fatal("default config must not be ready")
	}

	cases := []struct {
		name   string
		mutate func(*TicketStorageConfig)
	}{
		{"retention too small", func(c *TicketStorageConfig) { c.RetentionDays = 0 }},
		{"retention too large", func(c *TicketStorageConfig) { c.RetentionDays = 366 }},
		{"http endpoint", func(c *TicketStorageConfig) {
			c.Endpoint = "http://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
		}},
		{"non r2 host", func(c *TicketStorageConfig) {
			c.Endpoint = "https://0123456789abcdef0123456789abcdef.example.com"
		}},
		{"custom port", func(c *TicketStorageConfig) {
			c.Endpoint = validEndpoint + ":443"
		}},
		{"endpoint path", func(c *TicketStorageConfig) {
			c.Endpoint = validEndpoint + "/bucket"
		}},
		{"endpoint query", func(c *TicketStorageConfig) {
			c.Endpoint = validEndpoint + "?x=1"
		}},
		{"endpoint userinfo", func(c *TicketStorageConfig) {
			c.Endpoint = "https://user@0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
		}},
		{"invalid bucket", func(c *TicketStorageConfig) { c.Bucket = "AB" }},
		{"bucket with double dot", func(c *TicketStorageConfig) { c.Bucket = "ticket..assets" }},
		{"partial credentials", func(c *TicketStorageConfig) { c.SecretAccessKey = "" }},
		{"enabled without endpoint", func(c *TicketStorageConfig) { c.Endpoint = "" }},
		{"enabled without credentials", func(c *TicketStorageConfig) {
			c.AccessKeyID = ""
			c.SecretAccessKey = ""
		}},
		{"region with whitespace", func(c *TicketStorageConfig) { c.Region = "auto region" }},
		{"credential newline", func(c *TicketStorageConfig) { c.AccessKeyID = "access\nkey" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := valid
			tc.mutate(&config)
			if err := config.Normalized().Validate(); !errors.Is(err, ErrTicketStorageInvalid) {
				t.Fatalf("expected invalid storage error, got %v", err)
			}
		})
	}
}

func TestParseTicketStorageConfig(t *testing.T) {
	t.Parallel()

	parsed, err := ParseTicketStorageConfig("")
	if err != nil {
		t.Fatalf("empty config parse failed: %v", err)
	}
	if parsed.RetentionDays != TicketStorageDefaultRetentionDays || parsed.Region != "auto" {
		t.Fatalf("unexpected defaults: %+v", parsed)
	}

	raw := `{"enabled":false,"endpoint":"https://0123456789abcdef0123456789abcdef.eu.r2.cloudflarestorage.com/","bucket":"ticket-assets","region":"","retention_days":7}`
	parsed, err = ParseTicketStorageConfig(raw)
	if err != nil {
		t.Fatalf("valid config parse failed: %v", err)
	}
	if parsed.Region != "auto" ||
		parsed.RetentionDays != 7 ||
		parsed.Endpoint != "https://0123456789abcdef0123456789abcdef.eu.r2.cloudflarestorage.com" {
		t.Fatalf("unexpected parsed config: %+v", parsed)
	}
	if parsed.Ready() {
		t.Fatal("config without credentials must not be ready")
	}

	if _, err := ParseTicketStorageConfig("{bad"); !errors.Is(err, ErrTicketStorageInvalid) {
		t.Fatalf("expected invalid JSON error, got %v", err)
	}
	if _, err := ParseTicketStorageConfig(`{"retention_days":0}`); !errors.Is(err, ErrTicketStorageInvalid) {
		t.Fatalf("expected invalid retention error, got %v", err)
	}
}

func TestNormalizeTicketNotifyEmails(t *testing.T) {
	t.Parallel()

	normalized, err := NormalizeTicketNotifyEmails("alpha@example.com; beta@example.com")
	if err != nil {
		t.Fatalf("valid email list rejected: %v", err)
	}
	if normalized != "alpha@example.com;beta@example.com" {
		t.Fatalf("unexpected normalized email list: %q", normalized)
	}
	if got := SplitTicketNotifyEmails(normalized); len(got) != 2 {
		t.Fatalf("unexpected split email list: %#v", got)
	}

	empty, err := NormalizeTicketNotifyEmails("")
	if err != nil || empty != "" {
		t.Fatalf("expected empty list accepted, got %q, %v", empty, err)
	}

	for _, raw := range []string{
		"alpha@example.com;",
		";alpha@example.com",
		"alpha@example.com;;beta@example.com",
		"Display <alpha@example.com>",
		"alpha@example.com\n",
		" alpha@example.com",
		"not-an-email",
	} {
		if _, err := NormalizeTicketNotifyEmails(raw); !errors.Is(err, ErrTicketNotifyEmailsInvalid) {
			t.Fatalf("expected %q to be rejected, got %v", raw, err)
		}
	}
}

func TestDecodeTicketImage(t *testing.T) {
	t.Parallel()

	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10}
	image, err := DecodeTicketImage(
		"screen.jpg",
		"data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString(jpeg),
	)
	if err != nil {
		t.Fatalf("valid JPEG rejected: %v", err)
	}
	if image.ContentType != "image/jpeg" || !bytes.Equal(image.Data, jpeg) {
		t.Fatalf("unexpected decoded image: %+v", image)
	}

	png := append([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, []byte("data")...)
	image, err = DecodeTicketImage("screen.png", base64.StdEncoding.EncodeToString(png))
	if err != nil || image.ContentType != "image/png" {
		t.Fatalf("valid PNG not decoded: %+v, %v", image, err)
	}

	oversize := make([]byte, TicketMaxScreenshotBytes+1)
	copy(oversize, png[:8])
	oversizeEncoded := base64.StdEncoding.EncodeToString(oversize)
	for _, tc := range []struct {
		name string
		data string
	}{
		{"blank name", base64.StdEncoding.EncodeToString(png)},
		{"empty payload", ""},
		{"gif data url", "data:image/gif;base64," + base64.StdEncoding.EncodeToString(png)},
		{"bad magic", base64.StdEncoding.EncodeToString([]byte("not an image"))},
		{"bad base64", "%%%"},
		{"oversize", oversizeEncoded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "screen.png"
			if tc.name == "blank name" {
				name = " "
			}
			if _, err := DecodeTicketImage(name, tc.data); !errors.Is(err, ErrTicketInvalid) {
				t.Fatalf("expected invalid image error, got %v", err)
			}
		})
	}
}

func TestTicketExcerpts(t *testing.T) {
	t.Parallel()

	preview := TicketPreviewExcerpt("  first\nline\t second  ")
	if preview != "first line second" {
		t.Fatalf("unexpected preview: %q", preview)
	}

	longPreview := TicketPreviewExcerpt(strings.Repeat("界", TicketPreviewRunes+10))
	if utf8.RuneCountInString(longPreview) != TicketPreviewRunes {
		t.Fatalf("preview rune length = %d", utf8.RuneCountInString(longPreview))
	}
	if !strings.HasSuffix(longPreview, "...") {
		t.Fatalf("preview missing suffix: %q", longPreview)
	}

	notify := TicketNotifyExcerpt("  first\nline  ")
	if notify != "first\nline" {
		t.Fatalf("notification excerpt changed internal whitespace: %q", notify)
	}

	longNotify := TicketNotifyExcerpt(strings.Repeat("界", TicketNotifyExcerptRunes+10))
	if utf8.RuneCountInString(longNotify) != TicketNotifyExcerptRunes {
		t.Fatalf("notification excerpt rune length = %d", utf8.RuneCountInString(longNotify))
	}
	if !strings.HasSuffix(longNotify, "...") {
		t.Fatalf("notification excerpt missing suffix")
	}
}
