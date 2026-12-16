package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const (
	resendDefaultEndpoint  = "https://api.resend.com/emails"
	resendRequestTimeout   = 20 * time.Second
	resendMaxResponseBytes = 4096
)

type EmailSMTPMailer interface {
	Send(ctx context.Context, config *SMTPConfig, to, subject, body string) error
}

type defaultEmailSMTPMailer struct{}

func (defaultEmailSMTPMailer) Send(ctx context.Context, config *SMTPConfig, to, subject, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendSMTPWithConfig(config, to, subject, body)
}

type ResendClient interface {
	Send(ctx context.Context, config ResendConfig, to, subject, htmlBody string) error
}

type HTTPResendClient struct {
	client   *http.Client
	endpoint string
}

func NewHTTPResendClient(client *http.Client) *HTTPResendClient {
	if client == nil {
		client = &http.Client{
			Timeout: resendRequestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &HTTPResendClient{
		client:   client,
		endpoint: resendDefaultEndpoint,
	}
}

func newHTTPResendClientWithEndpoint(client *http.Client, endpoint string) *HTTPResendClient {
	resendClient := NewHTTPResendClient(client)
	resendClient.endpoint = strings.TrimSpace(endpoint)
	return resendClient
}

type resendSendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	ReplyTo string   `json:"reply_to,omitempty"`
}

type resendErrorResponse struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (c *HTTPResendClient) Send(ctx context.Context, config ResendConfig, to, subject, htmlBody string) error {
	apiKey := strings.TrimSpace(config.APIKey)
	from := strings.TrimSpace(config.From)
	if apiKey == "" || from == "" {
		return ErrEmailResendNotConfigured
	}
	if err := validateResendAPIKey(apiKey); err != nil {
		return err
	}
	sender, err := parseSMTPAddress(from, "from")
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, err)
	}
	recipient, err := parseSMTPAddress(to, "recipient")
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEmailRecipient, err)
	}
	replyTo := strings.TrimSpace(config.ReplyTo)
	if replyTo != "" {
		parsedReplyTo, replyErr := parseSMTPAddress(replyTo, "reply_to")
		if replyErr != nil {
			return fmt.Errorf("%w: %v", ErrInvalidEmailResendCfg, replyErr)
		}
		replyTo = parsedReplyTo.Address
	}

	payload, err := json.Marshal(resendSendRequest{
		From:    sender.String(),
		To:      []string{recipient.Address},
		Subject: subject,
		HTML:    htmlBody,
		ReplyTo: replyTo,
	})
	if err != nil {
		return fmt.Errorf("encode Resend request: %w", err)
	}

	client := c.client
	if client == nil {
		client = NewHTTPResendClient(nil).client
	}
	endpoint := strings.TrimSpace(c.endpoint)
	if endpoint == "" {
		endpoint = resendDefaultEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build Resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send Resend request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, resendMaxResponseBytes))
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		if readErr != nil && len(body) == 0 {
			return nil
		}
		return nil
	}

	detail := ""
	var failure resendErrorResponse
	if json.Unmarshal(body, &failure) == nil {
		detail = resendFailureDetail(failure.Name, failure.Message)
	}
	if detail != "" {
		return fmt.Errorf("Resend email delivery failed (HTTP %d): %s", resp.StatusCode, detail)
	}
	return fmt.Errorf("Resend email delivery failed (HTTP %d)", resp.StatusCode)
}

func resendFailureDetail(name, message string) string {
	parts := make([]string, 0, 2)
	for _, value := range []string{name, message} {
		cleaned := sanitizeEmailTransportText(value)
		if cleaned == "" {
			continue
		}
		parts = append(parts, cleaned)
	}
	detail := strings.Join(parts, ": ")
	if len(detail) > 200 {
		detail = detail[:200]
	}
	return detail
}

func sanitizeEmailTransportText(value string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if unicode.IsControl(r) {
			builder.WriteRune(' ')
			continue
		}
		builder.WriteRune(r)
	}
	return strings.TrimSpace(builder.String())
}
