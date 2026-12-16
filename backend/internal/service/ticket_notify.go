package service

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

const ticketNotificationTimeout = 30 * time.Second

type TicketNotifier struct {
	settings SettingRepository
	sender   EmailPurposeSender
	logger   *slog.Logger
	async    func(func())
}

func NewTicketNotifier(
	settings SettingRepository,
	sender EmailPurposeSender,
) *TicketNotifier {
	return &TicketNotifier{
		settings: settings,
		sender:   sender,
		logger:   slog.Default(),
		async: func(run func()) {
			go run()
		},
	}
}

func (n *TicketNotifier) NotifyCreated(
	ticket *domain.Ticket,
	username string,
	content string,
) {
	n.notify(ticket, username, content, "New ticket")
}

func (n *TicketNotifier) NotifyReplied(
	ticket *domain.Ticket,
	username string,
	content string,
) {
	n.notify(ticket, username, content, "New reply")
}

func (n *TicketNotifier) notify(
	ticket *domain.Ticket,
	username string,
	content string,
	kind string,
) {
	if n == nil || n.settings == nil || n.sender == nil || ticket == nil {
		return
	}
	ticketCopy := *ticket
	n.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), ticketNotificationTimeout)
		defer cancel()
		raw, err := n.settings.GetValue(ctx, TicketSettingKeyNotifyEmails)
		if err != nil {
			if !errors.Is(err, ErrSettingNotFound) {
				n.logger.Warn(
					"failed to read ticket notification recipients",
					"ticket_id", ticketCopy.ID,
					"err", err,
				)
			}
			return
		}
		recipients := domain.SplitTicketNotifyEmails(raw)
		if len(recipients) == 0 {
			return
		}
		baseVariables := map[string]string{
			"kind":      kind,
			"ticket_id": strconv.FormatInt(ticketCopy.ID, 10),
			"title":     ticketCopy.Title,
			"category":  ticketCopy.Category,
			"status":    ticketCopy.Status,
			"user":      username,
			"content":   domain.TicketNotifyExcerpt(content),
		}
		for _, recipient := range recipients {
			variables := make(map[string]string, len(baseVariables))
			for key, value := range baseVariables {
				variables[key] = value
			}
			err := n.sender.SendByPurpose(ctx, EmailPurposeSendInput{
				Purpose:   EmailPurposeTicket,
				Recipient: recipient,
				Locale:    "zh",
				Variables: variables,
			})
			if err != nil {
				n.logger.Warn(
					"failed to send ticket notification",
					"ticket_id", ticketCopy.ID,
					"err", err,
				)
			}
		}
	})
}
