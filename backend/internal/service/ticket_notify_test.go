package service

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type ticketTestEmailSender struct {
	mu            sync.Mutex
	inputs        []EmailPurposeSendInput
	failRecipient map[string]error
	onSend        func(EmailPurposeSendInput)
}

func (s *ticketTestEmailSender) SendByPurpose(
	_ context.Context,
	input EmailPurposeSendInput,
) error {
	copied := input
	copied.Variables = make(map[string]string, len(input.Variables))
	for key, value := range input.Variables {
		copied.Variables[key] = value
	}
	copied.TrustedHTML = nil
	s.mu.Lock()
	s.inputs = append(s.inputs, copied)
	failure := s.failRecipient[input.Recipient]
	onSend := s.onSend
	s.mu.Unlock()
	if onSend != nil {
		onSend(copied)
	}
	return failure
}

func (s *ticketTestEmailSender) snapshot() []EmailPurposeSendInput {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]EmailPurposeSendInput(nil), s.inputs...)
}

func TestTicketNotifierSendsByPurposeAsynchronously(t *testing.T) {
	t.Parallel()

	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyNotifyEmails: "alpha@example.com;beta@example.com",
	})
	sender := &ticketTestEmailSender{}
	started := make(chan struct{})
	release := make(chan struct{})
	var startedOnce sync.Once
	sender.onSend = func(EmailPurposeSendInput) {
		startedOnce.Do(func() { close(started) })
		<-release
	}
	notifier := NewTicketNotifier(settings, sender)
	notifier.logger = slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	ticket := &domain.Ticket{
		ID:       42,
		Title:    "API failure",
		Category: domain.TicketCategoryAPI,
		Status:   domain.TicketStatusPending,
	}
	content := strings.Repeat("a", 990) + "\n" + strings.Repeat("b", 300)
	returned := make(chan struct{})
	go func() {
		notifier.NotifyCreated(ticket, "alice", content)
		close(returned)
	}()

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("NotifyCreated blocked request flow")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("ticket notification was not sent")
	}
	close(release)

	deadline := time.Now().Add(time.Second)
	for len(sender.snapshot()) < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	inputs := sender.snapshot()
	if len(inputs) != 2 {
		t.Fatalf("notification count = %d", len(inputs))
	}
	if inputs[0].Recipient != "alpha@example.com" || inputs[1].Recipient != "beta@example.com" {
		t.Fatalf("recipients = %q, %q", inputs[0].Recipient, inputs[1].Recipient)
	}
	for _, input := range inputs {
		if input.Purpose != EmailPurposeTicket || input.Locale != "zh" {
			t.Fatalf("unexpected purpose/locale: %+v", input)
		}
		if input.TrustedHTML != nil {
			t.Fatal("ticket notification should not supply trusted HTML")
		}
		if input.Variables["kind"] != "New ticket" ||
			input.Variables["ticket_id"] != "42" ||
			input.Variables["title"] != "API failure" ||
			input.Variables["category"] != domain.TicketCategoryAPI ||
			input.Variables["status"] != domain.TicketStatusPending ||
			input.Variables["user"] != "alice" {
			t.Fatalf("unexpected variables: %#v", input.Variables)
		}
		excerpt := input.Variables["content"]
		if utf8.RuneCountInString(excerpt) != domain.TicketNotifyExcerptRunes {
			t.Fatalf("excerpt rune length = %d", utf8.RuneCountInString(excerpt))
		}
		if !strings.Contains(excerpt, "\n") || !strings.HasSuffix(excerpt, "...") {
			t.Fatalf("unexpected excerpt: %q", excerpt)
		}
	}
}

func TestTicketNotifierVariablesRenderTicketTemplate(t *testing.T) {
	t.Parallel()

	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyNotifyEmails: "ops@example.com",
	})
	sender := &ticketTestEmailSender{}
	notifier := NewTicketNotifier(settings, sender)
	notifier.async = func(run func()) { run() }

	ticket := &domain.Ticket{
		ID:       12,
		Title:    "API <failure>",
		Category: domain.TicketCategoryAPI,
		Status:   domain.TicketStatusPending,
	}
	notifier.NotifyCreated(ticket, "alice", "<script>alert(1)</script>")

	inputs := sender.snapshot()
	if len(inputs) != 1 {
		t.Fatalf("notification count = %d", len(inputs))
	}
	templateSource := `<p>{{.kind}} #{{.ticket_id}}</p>` +
		`<p>{{.title}}</p><p>{{.category}}/{{.status}}/{{.user}}</p>` +
		`<p>{{.content}}</p>`
	renderedTemplate, err := template.New("ticket").Parse(templateSource)
	if err != nil {
		t.Fatalf("parse ticket template failed: %v", err)
	}
	var rendered bytes.Buffer
	if err := renderedTemplate.Execute(&rendered, inputs[0].Variables); err != nil {
		t.Fatalf("render ticket template failed: %v", err)
	}
	output := rendered.String()
	for _, expected := range []string{
		"New ticket #12",
		"API &lt;failure&gt;",
		"api/pending/alice",
		"&lt;script&gt;alert(1)&lt;/script&gt;",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("rendered ticket template missing %q: %s", expected, output)
		}
	}
	if strings.Contains(output, "<script>") || strings.Contains(output, "API <failure>") {
		t.Fatalf("rendered ticket template did not escape variables: %s", output)
	}
}

func TestTicketNotifierLogsFailuresAndContinues(t *testing.T) {
	t.Parallel()

	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyNotifyEmails: "fail@example.com;ok@example.com",
	})
	sender := &ticketTestEmailSender{
		failRecipient: map[string]error{
			"fail@example.com": errors.New("smtp unavailable"),
		},
	}
	var logs bytes.Buffer
	notifier := NewTicketNotifier(settings, sender)
	notifier.logger = slog.New(slog.NewTextHandler(&logs, nil))
	notifier.async = func(run func()) { run() }

	ticket := &domain.Ticket{
		ID:       7,
		Title:    "Payment issue",
		Category: domain.TicketCategoryPayment,
		Status:   domain.TicketStatusProcessing,
	}
	notifier.NotifyReplied(ticket, "bob", "still waiting")

	inputs := sender.snapshot()
	if len(inputs) != 2 {
		t.Fatalf("expected both recipients attempted, got %d", len(inputs))
	}
	if inputs[0].Variables["kind"] != "New reply" ||
		inputs[1].Variables["kind"] != "New reply" {
		t.Fatalf("unexpected notification kinds: %#v", inputs)
	}
	logOutput := logs.String()
	if !strings.Contains(logOutput, "failed to send ticket notification") ||
		!strings.Contains(logOutput, "ticket_id=7") {
		t.Fatalf("failure log missing: %q", logOutput)
	}
}

func TestTicketNotifierHandlesMissingAndInvalidRecipients(t *testing.T) {
	t.Parallel()

	ticket := &domain.Ticket{ID: 9, Title: "Test"}
	for _, tc := range []struct {
		name     string
		settings map[string]string
	}{
		{"missing setting", map[string]string{}},
		{"blank setting", map[string]string{TicketSettingKeyNotifyEmails: ""}},
		{"invalid setting", map[string]string{TicketSettingKeyNotifyEmails: "invalid"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sender := &ticketTestEmailSender{}
			notifier := NewTicketNotifier(newTicketTestSettings(tc.settings), sender)
			notifier.async = func(run func()) { run() }
			notifier.NotifyCreated(ticket, "alice", "body")
			if inputs := sender.snapshot(); len(inputs) != 0 {
				t.Fatalf("unexpected notification sent: %#v", inputs)
			}
		})
	}

	notifier := NewTicketNotifier(nil, nil)
	notifier.async = func(run func()) { run() }
	notifier.NotifyCreated(nil, "", "")
	notifier.NotifyReplied(ticket, "", "")
}
