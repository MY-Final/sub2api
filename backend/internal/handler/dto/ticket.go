package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type Ticket struct {
	ID                int64  `json:"id"`
	UserID            int64  `json:"user_id"`
	Title             string `json:"title"`
	Category          string `json:"category"`
	RequestID         string `json:"request_id"`
	OrderNumber       string `json:"order_number"`
	ModelName         string `json:"model_name"`
	OccurredAt        int64  `json:"occurred_at"`
	Status            string `json:"status"`
	AssigneeID        int64  `json:"assignee_id"`
	Version           int64  `json:"version"`
	ClosedAt          int64  `json:"closed_at"`
	CreatedAt         int64  `json:"created_at"`
	UpdatedAt         int64  `json:"updated_at"`
	Unread            bool   `json:"unread"`
	UserName          string `json:"user_name,omitempty"`
	AssigneeName      string `json:"assignee_name,omitempty"`
	Preview           string `json:"preview,omitempty"`
	PreviewSenderType string `json:"preview_sender_type,omitempty"`
}

type TicketStats struct {
	Pending    int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Waiting    int64 `json:"waiting"`
	Resolved   int64 `json:"resolved"`
	Closed     int64 `json:"closed"`
	All        int64 `json:"all"`
	Unread     int64 `json:"unread"`
}

type TicketAttachment struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	ExpiresAt   int64  `json:"expires_at"`
}

type TicketMessage struct {
	ID          int64              `json:"id"`
	SenderID    int64              `json:"sender_id"`
	SenderType  string             `json:"sender_type"`
	SenderName  string             `json:"sender_name,omitempty"`
	Content     string             `json:"content"`
	Attachments []TicketAttachment `json:"attachments"`
	CreatedAt   int64              `json:"created_at"`
}

type TicketEvent struct {
	ID         int64  `json:"id"`
	ActorID    int64  `json:"actor_id"`
	Action     string `json:"action"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	AssigneeID int64  `json:"assignee_id"`
	CreatedAt  int64  `json:"created_at"`
}

type TicketRequester struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type TicketAssignee struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type TicketDetail struct {
	Ticket    Ticket           `json:"ticket"`
	Requester *TicketRequester `json:"requester,omitempty"`
	Messages  []TicketMessage  `json:"messages"`
	Events    []TicketEvent    `json:"events"`
	HasMore   bool             `json:"has_more"`
}

type TicketStorageSettings struct {
	TicketEnabled         bool   `json:"ticket_enabled"`
	NotifyEmails          string `json:"notify_emails"`
	Enabled               bool   `json:"enabled"`
	Endpoint              string `json:"endpoint"`
	Bucket                string `json:"bucket"`
	Region                string `json:"region"`
	RetentionDays         int    `json:"retention_days"`
	CredentialsConfigured bool   `json:"credentials_configured"`
}

type TicketScreenshotRequest struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

type CreateTicketRequest struct {
	Title       string                    `json:"title"`
	Category    string                    `json:"category"`
	Content     string                    `json:"content"`
	RequestID   string                    `json:"request_id"`
	OrderNumber string                    `json:"order_number"`
	ModelName   string                    `json:"model_name"`
	OccurredAt  int64                     `json:"occurred_at"`
	RequestKey  string                    `json:"request_key"`
	Screenshots []TicketScreenshotRequest `json:"screenshots"`
}

type ReplyTicketRequest struct {
	Content     string                    `json:"content"`
	RequestKey  string                    `json:"request_key"`
	Screenshots []TicketScreenshotRequest `json:"screenshots"`
	Resolve     bool                      `json:"resolve"`
}

type ChangeTicketRequest struct {
	Status     *string `json:"status"`
	AssigneeID *int64  `json:"assignee_id"`
	Version    int64   `json:"version"`
}

type MarkTicketReadRequest struct {
	Version int64 `json:"version"`
}

type TicketCleanupRequest struct {
	Days int `json:"days"`
}

type UpdateTicketStorageRequest struct {
	TicketEnabled   *bool   `json:"ticket_enabled"`
	NotifyEmails    *string `json:"notify_emails"`
	Enabled         *bool   `json:"enabled"`
	Endpoint        *string `json:"endpoint"`
	Bucket          *string `json:"bucket"`
	Region          *string `json:"region"`
	AccessKeyID     *string `json:"access_key_id"`
	SecretAccessKey *string `json:"secret_access_key"`
	RetentionDays   *int    `json:"retention_days"`
}

func TicketFromDomain(ticket *domain.Ticket) *Ticket {
	if ticket == nil {
		return nil
	}
	return &Ticket{
		ID:                ticket.ID,
		UserID:            ticket.UserID,
		Title:             ticket.Title,
		Category:          ticket.Category,
		RequestID:         ticket.RequestID,
		OrderNumber:       ticket.OrderNumber,
		ModelName:         ticket.ModelName,
		OccurredAt:        ticket.OccurredAt,
		Status:            ticket.Status,
		AssigneeID:        ticket.AssigneeID,
		Version:           ticket.Version,
		ClosedAt:          ticket.ClosedAt,
		CreatedAt:         unixOrZero(ticket.CreatedAt),
		UpdatedAt:         unixOrZero(ticket.UpdatedAt),
		Unread:            ticket.Unread,
		UserName:          ticket.UserName,
		AssigneeName:      ticket.AssigneeName,
		Preview:           ticket.Preview,
		PreviewSenderType: ticket.PreviewSenderType,
	}
}

func TicketsFromDomain(items []domain.Ticket) []Ticket {
	out := make([]Ticket, 0, len(items))
	for i := range items {
		out = append(out, *TicketFromDomain(&items[i]))
	}
	return out
}

func TicketStatsFromDomain(stats domain.TicketStats) TicketStats {
	return TicketStats{
		Pending:    stats.Pending,
		Processing: stats.Processing,
		Waiting:    stats.Waiting,
		Resolved:   stats.Resolved,
		Closed:     stats.Closed,
		All:        stats.All,
		Unread:     stats.Unread,
	}
}

func TicketAttachmentFromDomain(attachment *domain.TicketAttachment) TicketAttachment {
	if attachment == nil {
		return TicketAttachment{}
	}
	return TicketAttachment{
		ID:          attachment.ID,
		Name:        attachment.Name,
		ContentType: attachment.ContentType,
		Size:        attachment.Size,
		ExpiresAt:   unixOrZero(attachment.ExpiresAt),
	}
}

func TicketMessageFromDomain(message *domain.TicketMessage) TicketMessage {
	if message == nil {
		return TicketMessage{}
	}
	attachments := make([]TicketAttachment, 0, len(message.Attachments))
	for i := range message.Attachments {
		attachments = append(
			attachments,
			TicketAttachmentFromDomain(&message.Attachments[i]),
		)
	}
	return TicketMessage{
		ID:          message.ID,
		SenderID:    message.SenderID,
		SenderType:  message.SenderType,
		SenderName:  message.SenderName,
		Content:     message.Content,
		Attachments: attachments,
		CreatedAt:   unixOrZero(message.CreatedAt),
	}
}

func TicketEventFromDomain(event domain.TicketEvent) TicketEvent {
	return TicketEvent{
		ID:         event.ID,
		ActorID:    event.ActorID,
		Action:     event.Action,
		FromStatus: event.FromStatus,
		ToStatus:   event.ToStatus,
		AssigneeID: event.AssigneeID,
		CreatedAt:  unixOrZero(event.CreatedAt),
	}
}

func TicketDetailFromDomain(detail *domain.TicketDetail) *TicketDetail {
	if detail == nil {
		return nil
	}
	out := &TicketDetail{
		Ticket:   *TicketFromDomain(&detail.Ticket),
		Messages: make([]TicketMessage, 0, len(detail.Messages)),
		Events:   make([]TicketEvent, 0, len(detail.Events)),
		HasMore:  detail.HasMore,
	}
	if detail.Requester != nil {
		out.Requester = &TicketRequester{
			ID:       detail.Requester.ID,
			Username: detail.Requester.Username,
			Email:    detail.Requester.Email,
		}
	}
	for i := range detail.Messages {
		out.Messages = append(out.Messages, TicketMessageFromDomain(&detail.Messages[i]))
	}
	for i := range detail.Events {
		out.Events = append(out.Events, TicketEventFromDomain(detail.Events[i]))
	}
	return out
}

func TicketAssigneeFromDomain(assignee domain.TicketAssignee) TicketAssignee {
	return TicketAssignee{ID: assignee.ID, Username: assignee.Username}
}

func TicketStorageSettingsFromService(
	view service.TicketStorageSettingsView,
) TicketStorageSettings {
	return TicketStorageSettings{
		TicketEnabled:         view.TicketEnabled,
		NotifyEmails:          view.NotifyEmails,
		Enabled:               view.Enabled,
		Endpoint:              view.Endpoint,
		Bucket:                view.Bucket,
		Region:                view.Region,
		RetentionDays:         view.RetentionDays,
		CredentialsConfigured: view.CredentialsConfigured,
	}
}

func TicketStorageUpdateFromDTO(
	request UpdateTicketStorageRequest,
) service.TicketSettingsUpdate {
	var storageUpdate *service.TicketStorageConfigUpdate
	if request.Enabled != nil ||
		request.Endpoint != nil ||
		request.Bucket != nil ||
		request.Region != nil ||
		request.AccessKeyID != nil ||
		request.SecretAccessKey != nil ||
		request.RetentionDays != nil {
		storageUpdate = &service.TicketStorageConfigUpdate{
			Enabled:         request.Enabled,
			Endpoint:        request.Endpoint,
			Bucket:          request.Bucket,
			Region:          request.Region,
			AccessKeyID:     request.AccessKeyID,
			SecretAccessKey: request.SecretAccessKey,
			RetentionDays:   request.RetentionDays,
		}
	}
	return service.TicketSettingsUpdate{
		TicketEnabled: request.TicketEnabled,
		NotifyEmails:  request.NotifyEmails,
		Storage:       storageUpdate,
	}
}

func TicketCreateInputFromDTO(request CreateTicketRequest) service.TicketCreateInput {
	return service.TicketCreateInput{
		Title:       request.Title,
		Category:    request.Category,
		Content:     request.Content,
		RequestID:   request.RequestID,
		OrderNumber: request.OrderNumber,
		ModelName:   request.ModelName,
		OccurredAt:  request.OccurredAt,
		RequestKey:  request.RequestKey,
		Screenshots: ticketScreenshotsFromDTO(request.Screenshots),
	}
}

func TicketReplyInputFromDTO(request ReplyTicketRequest) service.TicketReplyInput {
	return service.TicketReplyInput{
		Content:     request.Content,
		RequestKey:  request.RequestKey,
		Screenshots: ticketScreenshotsFromDTO(request.Screenshots),
		Resolve:     request.Resolve,
	}
}

func ticketScreenshotsFromDTO(items []TicketScreenshotRequest) []service.TicketScreenshotInput {
	out := make([]service.TicketScreenshotInput, 0, len(items))
	for i := range items {
		out = append(out, service.TicketScreenshotInput{
			Name: items[i].Name,
			Data: items[i].Data,
		})
	}
	return out
}

func unixOrZero(value time.Time) int64 {
	if value.IsZero() {
		return 0
	}
	return value.Unix()
}
