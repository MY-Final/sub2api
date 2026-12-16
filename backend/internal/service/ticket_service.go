package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type TicketStorageRepository interface {
	CountStoredObjects(ctx context.Context) (int64, error)
	CreateStoredObject(ctx context.Context, object *domain.TicketStoredObject) error
	ListDueStoredObjects(
		ctx context.Context,
		now time.Time,
		afterID int64,
		limit int,
	) ([]domain.TicketStoredObject, error)
	CompleteObjectDeletion(ctx context.Context, objectID int64, objectKey string) error
}

type TicketRepository interface {
	TicketStorageRepository
	Transaction(ctx context.Context, fn func(TicketStore) error) error
	FindTicketByKey(ctx context.Context, userID int64, key string) (*domain.Ticket, error)
	FindMessageByKey(
		ctx context.Context,
		actor domain.TicketActor,
		ticketID int64,
		senderID int64,
		key string,
	) (*domain.TicketMessage, error)
	GetTicket(ctx context.Context, actor domain.TicketActor, id int64) (*domain.Ticket, error)
	ListTickets(
		ctx context.Context,
		actor domain.TicketActor,
		filter domain.TicketListFilter,
	) ([]domain.Ticket, int64, error)
	TicketStats(ctx context.Context, actor domain.TicketActor) (domain.TicketStats, error)
	UnreadCount(ctx context.Context, actor domain.TicketActor) (int64, error)
	GetTicketDetail(
		ctx context.Context,
		actor domain.TicketActor,
		ticketID int64,
		beforeID int64,
		limit int,
	) (*domain.TicketDetail, error)
	GetTicketAttachment(
		ctx context.Context,
		actor domain.TicketActor,
		ticketID int64,
		attachmentID int64,
	) (*domain.TicketAttachment, error)
	DeleteClosedTickets(ctx context.Context, closedBeforeUnix int64, batchSize int) (int64, error)
	ListActiveAdmins(ctx context.Context) ([]domain.TicketUser, error)
}

type TicketStore interface {
	LockUser(ctx context.Context, userID int64) (*domain.TicketUser, error)
	GetTicketByKey(ctx context.Context, userID int64, key string) (*domain.Ticket, error)
	CountOpenTickets(ctx context.Context, userID int64) (int, error)
	InsertTicket(ctx context.Context, ticket *domain.Ticket) error
	InsertMessage(ctx context.Context, message *domain.TicketMessage) error
	InsertAttachment(ctx context.Context, attachment *domain.TicketAttachment) error
	UpsertReadVersion(ctx context.Context, ticketID int64, userID int64, version int64) error
	GetMessageByKey(
		ctx context.Context,
		ticketID int64,
		senderID int64,
		key string,
	) (*domain.TicketMessage, error)
	GetTicketForUpdate(
		ctx context.Context,
		actor domain.TicketActor,
		ticketID int64,
	) (*domain.Ticket, error)
	UpdateTicket(ctx context.Context, ticket *domain.Ticket, expectedVersion int64) error
	InsertEvent(ctx context.Context, event *domain.TicketEvent) error
}

type TicketScreenshotInput struct {
	Name string
	Data string
}

type TicketCreateInput struct {
	Title       string
	Category    string
	Content     string
	RequestID   string
	OrderNumber string
	ModelName   string
	OccurredAt  int64
	RequestKey  string
	Screenshots []TicketScreenshotInput
}

type TicketReplyInput struct {
	Content     string
	RequestKey  string
	Screenshots []TicketScreenshotInput
	Resolve     bool
}

type TicketChangeInput struct {
	Status     *string
	AssigneeID *int64
	Version    int64
}

type TicketReplyResult struct {
	Message *domain.TicketMessage
	Ticket  *domain.Ticket
	Created bool
}

type TicketService struct {
	repo     TicketRepository
	storage  *TicketStorageService
	notifier *TicketNotifier
	now      func() time.Time
}

func NewTicketService(
	repo TicketRepository,
	storage *TicketStorageService,
	notifier *TicketNotifier,
) *TicketService {
	return &TicketService{
		repo:     repo,
		storage:  storage,
		notifier: notifier,
		now:      time.Now,
	}
}

func (s *TicketService) CreateTicket(
	ctx context.Context,
	actor domain.TicketActor,
	input TicketCreateInput,
) (*domain.Ticket, error) {
	enabled, err := s.storage.TicketSubmissionsEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, domain.ErrTicketDisabled
	}

	title := strings.TrimSpace(input.Title)
	content := strings.TrimSpace(input.Content)
	category := strings.TrimSpace(input.Category)
	requestID := strings.TrimSpace(input.RequestID)
	orderNumber := strings.TrimSpace(input.OrderNumber)
	modelName := strings.TrimSpace(input.ModelName)
	requestKey, err := normalizeTicketRequestKey(input.RequestKey)
	if err != nil {
		return nil, err
	}
	if !domain.ValidateTicketText(title, domain.TicketMaxTitleRunes, true) ||
		!domain.ValidateTicketText(content, domain.TicketMaxContentRunes, true) ||
		!domain.ContainsTicketCategory(category) ||
		!domain.ValidateTicketText(requestID, domain.TicketMaxRelatedFieldRune, false) ||
		!domain.ValidateTicketText(orderNumber, domain.TicketMaxRelatedFieldRune, false) ||
		!domain.ValidateTicketText(modelName, domain.TicketMaxRelatedFieldRune, false) ||
		input.OccurredAt < 0 {
		return nil, domain.ErrTicketInvalid
	}
	if len(input.Screenshots) > domain.TicketMaxScreenshots {
		return nil, domain.ErrTicketInvalid
	}

	images, err := s.decodeScreenshots(ctx, input.Screenshots)
	if err != nil {
		return nil, err
	}
	requestHash, err := ticketCreateRequestHash(
		requestKey,
		title,
		category,
		content,
		requestID,
		orderNumber,
		modelName,
		input.OccurredAt,
		images,
	)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.FindTicketByKey(ctx, actor.UserID, requestKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if existing.RequestHash != requestHash {
			return nil, domain.ErrTicketConflict
		}
		return existing, nil
	}

	attachments, objects, err := s.storage.PersistImages(ctx, images)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	ticket := &domain.Ticket{
		UserID:         actor.UserID,
		Title:          title,
		Category:       category,
		RequestID:      requestID,
		OrderNumber:    orderNumber,
		ModelName:      modelName,
		OccurredAt:     input.OccurredAt,
		Status:         domain.TicketStatusPending,
		Version:        1,
		IdempotencyKey: requestKey,
		RequestHash:    requestHash,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	message := &domain.TicketMessage{
		SenderID:       actor.UserID,
		SenderType:     domain.TicketSenderUser,
		Content:        content,
		IdempotencyKey: requestKey,
		RequestHash:    requestHash,
		CreatedAt:      now,
		Created:        true,
	}

	var replay *domain.Ticket
	var creatorUsername string
	err = s.repo.Transaction(ctx, func(store TicketStore) error {
		user, lockErr := store.LockUser(ctx, actor.UserID)
		if lockErr != nil {
			if errors.Is(lockErr, ErrUserNotFound) {
				return domain.ErrTicketForbidden
			}
			return lockErr
		}
		if user.Status != domain.StatusActive {
			return domain.ErrTicketForbidden
		}
		creatorUsername = user.Username

		existingInTx, findErr := store.GetTicketByKey(ctx, actor.UserID, requestKey)
		if findErr != nil {
			return findErr
		}
		if existingInTx != nil {
			if existingInTx.RequestHash != requestHash {
				return domain.ErrTicketConflict
			}
			replay = existingInTx
			return nil
		}
		openCount, countErr := store.CountOpenTickets(ctx, actor.UserID)
		if countErr != nil {
			return countErr
		}
		if openCount >= domain.TicketMaxOpenCount {
			return domain.ErrTicketLimitReached
		}

		if err := store.InsertTicket(ctx, ticket); err != nil {
			return err
		}
		message.TicketID = ticket.ID
		if err := store.InsertMessage(ctx, message); err != nil {
			return err
		}
		if err := insertTicketAttachments(ctx, store, ticket.ID, message.ID, attachments); err != nil {
			return err
		}
		return store.UpsertReadVersion(ctx, ticket.ID, actor.UserID, ticket.Version)
	})
	if err != nil || replay != nil {
		_ = s.storage.DiscardObjects(ctx, objects)
		if replay != nil {
			return replay, nil
		}
		return nil, err
	}

	if s.notifier != nil {
		s.notifier.NotifyCreated(ticket, creatorUsername, content)
	}
	return ticket, nil
}

func (s *TicketService) ReplyTicket(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	input TicketReplyInput,
) (*TicketReplyResult, error) {
	if input.Resolve && !actor.IsAdmin {
		return nil, domain.ErrTicketInvalid
	}
	senderType := domain.TicketSenderUser
	if actor.IsAdmin {
		senderType = domain.TicketSenderAdmin
	}
	return s.replyTicket(ctx, actor, ticketID, input, senderType)
}

func (s *TicketService) AddTicketNote(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	input TicketReplyInput,
) (*TicketReplyResult, error) {
	if !actor.IsAdmin || input.Resolve {
		return nil, domain.ErrTicketInvalid
	}
	return s.replyTicket(ctx, actor, ticketID, input, domain.TicketSenderNote)
}

func (s *TicketService) replyTicket(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	input TicketReplyInput,
	senderType string,
) (*TicketReplyResult, error) {
	content := strings.TrimSpace(input.Content)
	requestKey, err := normalizeTicketRequestKey(input.RequestKey)
	if err != nil {
		return nil, err
	}
	if !domain.ValidateTicketText(content, domain.TicketMaxContentRunes, true) ||
		len(input.Screenshots) > domain.TicketMaxScreenshots {
		return nil, domain.ErrTicketInvalid
	}

	current, err := s.repo.GetTicket(ctx, actor, ticketID)
	if err != nil {
		return nil, err
	}
	images, err := s.decodeScreenshots(ctx, input.Screenshots)
	if err != nil {
		return nil, err
	}
	requestHash, err := ticketReplyRequestHash(
		requestKey,
		content,
		input.Resolve,
		senderType,
		images,
	)
	if err != nil {
		return nil, err
	}

	existingMessage, err := s.repo.FindMessageByKey(
		ctx,
		actor,
		ticketID,
		actor.UserID,
		requestKey,
	)
	if err != nil {
		return nil, err
	}
	if existingMessage != nil {
		if existingMessage.RequestHash != requestHash ||
			existingMessage.SenderType != senderType {
			return nil, domain.ErrTicketConflict
		}
		return &TicketReplyResult{
			Message: existingMessage,
			Ticket:  current,
			Created: false,
		}, nil
	}

	attachments, objects, err := s.storage.PersistImages(ctx, images)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	message := &domain.TicketMessage{
		TicketID:       ticketID,
		SenderID:       actor.UserID,
		SenderType:     senderType,
		Content:        content,
		IdempotencyKey: requestKey,
		RequestHash:    requestHash,
		CreatedAt:      now,
		Created:        true,
	}
	var resultMessage *domain.TicketMessage
	var resultTicket *domain.Ticket
	var ownerUsername string
	var replay *domain.TicketMessage

	err = s.repo.Transaction(ctx, func(store TicketStore) error {
		ticket, lockErr := store.GetTicketForUpdate(ctx, actor, ticketID)
		if lockErr != nil {
			return lockErr
		}
		owner, ownerErr := store.LockUser(ctx, ticket.UserID)
		if ownerErr != nil {
			if errors.Is(ownerErr, ErrUserNotFound) {
				return domain.ErrTicketForbidden
			}
			return ownerErr
		}
		ownerUsername = owner.Username

		existingInTx, findErr := store.GetMessageByKey(
			ctx,
			ticketID,
			actor.UserID,
			requestKey,
		)
		if findErr != nil {
			return findErr
		}
		if existingInTx != nil {
			if existingInTx.RequestHash != requestHash ||
				existingInTx.SenderType != senderType {
				return domain.ErrTicketConflict
			}
			replay = existingInTx
			resultTicket = ticket
			return nil
		}

		if senderType != domain.TicketSenderNote {
			nextStatus := ticket.Status
			if !actor.IsAdmin &&
				(ticket.Status == domain.TicketStatusWaiting ||
					domain.IsTerminalTicketStatus(ticket.Status)) {
				nextStatus = domain.TicketStatusPending
			}
			if actor.IsAdmin && ticket.Status == domain.TicketStatusPending {
				nextStatus = domain.TicketStatusProcessing
			}
			if input.Resolve {
				nextStatus = domain.TicketStatusResolved
			}
			if !actor.IsAdmin && domain.IsTerminalTicketStatus(ticket.Status) &&
				nextStatus == domain.TicketStatusPending {
				openCount, countErr := store.CountOpenTickets(ctx, ticket.UserID)
				if countErr != nil {
					return countErr
				}
				if openCount >= domain.TicketMaxOpenCount {
					return domain.ErrTicketLimitReached
				}
			}

			if err := store.InsertMessage(ctx, message); err != nil {
				return err
			}
			if err := insertTicketAttachments(
				ctx,
				store,
				ticket.ID,
				message.ID,
				attachments,
			); err != nil {
				return err
			}

			expectedVersion := ticket.Version
			previousStatus := ticket.Status
			ticket.Status = nextStatus
			ticket.Version = expectedVersion + 1
			ticket.UpdatedAt = now
			if nextStatus != domain.TicketStatusClosed {
				ticket.ClosedAt = 0
			}
			if err := store.UpdateTicket(ctx, ticket, expectedVersion); err != nil {
				return err
			}
			if nextStatus != previousStatus {
				if err := store.InsertEvent(ctx, &domain.TicketEvent{
					TicketID:   ticket.ID,
					ActorID:    actor.UserID,
					Action:     domain.TicketEventStatusChanged,
					FromStatus: previousStatus,
					ToStatus:   nextStatus,
					CreatedAt:  now,
				}); err != nil {
					return err
				}
			}
			resultTicket = ticket
			resultMessage = message
			return nil
		}

		if err := store.InsertMessage(ctx, message); err != nil {
			return err
		}
		if err := insertTicketAttachments(
			ctx,
			store,
			ticket.ID,
			message.ID,
			attachments,
		); err != nil {
			return err
		}
		resultMessage = message
		resultTicket = ticket
		return nil
	})
	if err != nil || replay != nil {
		_ = s.storage.DiscardObjects(ctx, objects)
		if replay != nil {
			return &TicketReplyResult{
				Message: replay,
				Ticket:  resultTicket,
				Created: false,
			}, nil
		}
		return nil, err
	}

	if senderType == domain.TicketSenderUser && s.notifier != nil && resultMessage != nil &&
		resultMessage.Created {
		s.notifier.NotifyReplied(resultTicket, ownerUsername, content)
	}
	return &TicketReplyResult{
		Message: resultMessage,
		Ticket:  resultTicket,
		Created: true,
	}, nil
}

func (s *TicketService) ChangeTicket(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	input TicketChangeInput,
) (*domain.Ticket, error) {
	if input.Status == nil && input.AssigneeID == nil {
		return nil, domain.ErrTicketInvalid
	}
	if input.Status != nil && !domain.ContainsTicketStatus(*input.Status) {
		return nil, domain.ErrTicketInvalid
	}
	if !actor.IsAdmin {
		if input.AssigneeID != nil || input.Status == nil {
			return nil, domain.ErrTicketInvalid
		}
		if *input.Status != domain.TicketStatusClosed &&
			*input.Status != domain.TicketStatusPending {
			return nil, domain.ErrTicketInvalid
		}
	}
	if input.AssigneeID != nil && *input.AssigneeID < 0 {
		return nil, domain.ErrTicketAssigneeInvalid
	}

	now := s.now().UTC()
	var updated *domain.Ticket
	err := s.repo.Transaction(ctx, func(store TicketStore) error {
		ticket, lockErr := store.GetTicketForUpdate(ctx, actor, ticketID)
		if lockErr != nil {
			return lockErr
		}
		if input.Version != ticket.Version {
			return domain.ErrTicketConflict
		}
		if _, ownerErr := store.LockUser(ctx, ticket.UserID); ownerErr != nil {
			return ownerErr
		}
		if !actor.IsAdmin &&
			input.Status != nil &&
			*input.Status == domain.TicketStatusPending &&
			!domain.IsTerminalTicketStatus(ticket.Status) {
			return domain.ErrTicketInvalid
		}
		if input.AssigneeID != nil && *input.AssigneeID > 0 {
			assignee, assigneeErr := store.LockUser(ctx, *input.AssigneeID)
			if assigneeErr != nil {
				if errors.Is(assigneeErr, ErrUserNotFound) {
					return domain.ErrTicketAssigneeInvalid
				}
				return assigneeErr
			}
			if assignee.Role != domain.RoleAdmin || assignee.Status != domain.StatusActive {
				return domain.ErrTicketAssigneeInvalid
			}
		}

		nextStatus := ticket.Status
		if input.Status != nil {
			nextStatus = *input.Status
		}
		if domain.IsTerminalTicketStatus(ticket.Status) &&
			domain.IsOpenTicketStatus(nextStatus) {
			openCount, countErr := store.CountOpenTickets(ctx, ticket.UserID)
			if countErr != nil {
				return countErr
			}
			if openCount >= domain.TicketMaxOpenCount {
				return domain.ErrTicketLimitReached
			}
		}

		expectedVersion := ticket.Version
		previousStatus := ticket.Status
		previousAssignee := ticket.AssigneeID
		if input.Status != nil {
			ticket.Status = nextStatus
			if nextStatus == domain.TicketStatusClosed {
				ticket.ClosedAt = now.Unix()
			} else {
				ticket.ClosedAt = 0
			}
		}
		if input.AssigneeID != nil {
			ticket.AssigneeID = *input.AssigneeID
		}
		ticket.Version = expectedVersion + 1
		ticket.UpdatedAt = now
		if err := store.UpdateTicket(ctx, ticket, expectedVersion); err != nil {
			return err
		}
		if input.Status != nil && ticket.Status != previousStatus {
			if err := store.InsertEvent(ctx, &domain.TicketEvent{
				TicketID:   ticket.ID,
				ActorID:    actor.UserID,
				Action:     domain.TicketEventStatusChanged,
				FromStatus: previousStatus,
				ToStatus:   ticket.Status,
				CreatedAt:  now,
			}); err != nil {
				return err
			}
		}
		if input.AssigneeID != nil && ticket.AssigneeID != previousAssignee {
			if err := store.InsertEvent(ctx, &domain.TicketEvent{
				TicketID:   ticket.ID,
				ActorID:    actor.UserID,
				Action:     domain.TicketEventAssigned,
				AssigneeID: ticket.AssigneeID,
				CreatedAt:  now,
			}); err != nil {
				return err
			}
		}
		updated = ticket
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *TicketService) MarkRead(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	version int64,
) error {
	if version < 1 {
		return domain.ErrTicketInvalid
	}
	return s.repo.Transaction(ctx, func(store TicketStore) error {
		ticket, err := store.GetTicketForUpdate(ctx, actor, ticketID)
		if err != nil {
			return err
		}
		if version > ticket.Version {
			return domain.ErrTicketInvalid
		}
		return store.UpsertReadVersion(ctx, ticketID, actor.UserID, version)
	})
}

func (s *TicketService) ListTickets(
	ctx context.Context,
	actor domain.TicketActor,
	filter domain.TicketListFilter,
) ([]domain.Ticket, int64, error) {
	filter.Status = strings.TrimSpace(filter.Status)
	filter.Category = strings.TrimSpace(filter.Category)
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	if (filter.Status != "" && !domain.ContainsTicketStatus(filter.Status)) ||
		(filter.Category != "" && !domain.ContainsTicketCategory(filter.Category)) ||
		!domain.ValidateTicketText(filter.Keyword, domain.TicketMaxKeywordRunes, false) ||
		filter.UserID < 0 ||
		filter.Page < 1 ||
		filter.PageSize < 1 ||
		filter.PageSize > 100 {
		return nil, 0, domain.ErrTicketInvalid
	}
	return s.repo.ListTickets(ctx, actor, filter)
}

func (s *TicketService) GetTicketStats(
	ctx context.Context,
	actor domain.TicketActor,
) (domain.TicketStats, error) {
	return s.repo.TicketStats(ctx, actor)
}

func (s *TicketService) GetUnreadCount(
	ctx context.Context,
	actor domain.TicketActor,
) (int64, error) {
	return s.repo.UnreadCount(ctx, actor)
}

func (s *TicketService) GetTicketDetail(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	beforeID int64,
) (*domain.TicketDetail, error) {
	if beforeID < 0 {
		return nil, domain.ErrTicketInvalid
	}
	return s.repo.GetTicketDetail(
		ctx,
		actor,
		ticketID,
		beforeID,
		domain.TicketDetailPageSize,
	)
}

func (s *TicketService) GetTicket(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
) (*domain.Ticket, error) {
	return s.repo.GetTicket(ctx, actor, ticketID)
}

func (s *TicketService) GetTicketAttachment(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	attachmentID int64,
) (*domain.TicketAttachment, error) {
	return s.repo.GetTicketAttachment(ctx, actor, ticketID, attachmentID)
}

func (s *TicketService) ReadAttachment(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	attachmentID int64,
) (*domain.TicketAttachment, []byte, error) {
	attachment, err := s.GetTicketAttachment(ctx, actor, ticketID, attachmentID)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.storage.ReadAttachment(ctx, attachment)
	if err != nil {
		return nil, nil, err
	}
	return attachment, data, nil
}

func (s *TicketService) ListAssignees(
	ctx context.Context,
	actor domain.TicketActor,
) ([]domain.TicketAssignee, error) {
	if !actor.IsAdmin {
		return nil, domain.ErrTicketForbidden
	}
	admins, err := s.repo.ListActiveAdmins(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.TicketAssignee, 0, len(admins))
	for i := range admins {
		out = append(out, domain.TicketAssignee{
			ID:       admins[i].ID,
			Username: admins[i].Username,
		})
	}
	return out, nil
}

func (s *TicketService) CleanupClosedTickets(
	ctx context.Context,
	actor domain.TicketActor,
	days int,
) (int64, error) {
	if !actor.IsAdmin {
		return 0, domain.ErrTicketForbidden
	}
	if days < domain.TicketCleanupMinArchiveDays || days > domain.TicketCleanupMaxArchiveDays {
		return 0, domain.ErrTicketCleanupDaysInvalid
	}
	cutoff := s.now().UTC().Add(-time.Duration(days) * 24 * time.Hour).Unix()
	return s.repo.DeleteClosedTickets(ctx, cutoff, 100)
}

func (s *TicketService) decodeScreenshots(
	ctx context.Context,
	screenshots []TicketScreenshotInput,
) ([]domain.TicketImage, error) {
	if len(screenshots) == 0 {
		return []domain.TicketImage{}, nil
	}
	if len(screenshots) > domain.TicketMaxScreenshots {
		return nil, domain.ErrTicketInvalid
	}
	enabled, err := s.storage.UploadEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, domain.ErrTicketImagesDisabled
	}
	images := make([]domain.TicketImage, 0, len(screenshots))
	for i := range screenshots {
		image, decodeErr := domain.DecodeTicketImage(
			screenshots[i].Name,
			screenshots[i].Data,
		)
		if decodeErr != nil {
			return nil, decodeErr
		}
		images = append(images, image)
	}
	return images, nil
}

func normalizeTicketRequestKey(raw string) (string, error) {
	key := strings.TrimSpace(raw)
	if !domain.ValidateTicketText(key, domain.TicketMaxIdempotencyRunes, true) {
		return "", domain.ErrTicketInvalid
	}
	return key, nil
}

func insertTicketAttachments(
	ctx context.Context,
	store TicketStore,
	ticketID int64,
	messageID int64,
	attachments []domain.TicketAttachment,
) error {
	for i := range attachments {
		attachments[i].TicketID = ticketID
		attachments[i].MessageID = messageID
		if err := store.InsertAttachment(ctx, &attachments[i]); err != nil {
			return err
		}
	}
	return nil
}

type ticketScreenshotDigest struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	SHA256      string `json:"sha256"`
}

type ticketCreateHashPayload struct {
	RequestKey  string                   `json:"request_key"`
	Title       string                   `json:"title"`
	Category    string                   `json:"category"`
	Content     string                   `json:"content"`
	RequestID   string                   `json:"request_id"`
	OrderNumber string                   `json:"order_number"`
	ModelName   string                   `json:"model_name"`
	OccurredAt  int64                    `json:"occurred_at"`
	Screenshots []ticketScreenshotDigest `json:"screenshots"`
}

type ticketReplyHashPayload struct {
	RequestKey  string                   `json:"request_key"`
	Content     string                   `json:"content"`
	Resolve     bool                     `json:"resolve"`
	SenderType  string                   `json:"sender_type"`
	Screenshots []ticketScreenshotDigest `json:"screenshots"`
}

func ticketCreateRequestHash(
	requestKey string,
	title string,
	category string,
	content string,
	requestID string,
	orderNumber string,
	modelName string,
	occurredAt int64,
	images []domain.TicketImage,
) (string, error) {
	return hashTicketPayload(ticketCreateHashPayload{
		RequestKey:  requestKey,
		Title:       title,
		Category:    category,
		Content:     content,
		RequestID:   requestID,
		OrderNumber: orderNumber,
		ModelName:   modelName,
		OccurredAt:  occurredAt,
		Screenshots: digestTicketImages(images),
	})
}

func ticketReplyRequestHash(
	requestKey string,
	content string,
	resolve bool,
	senderType string,
	images []domain.TicketImage,
) (string, error) {
	return hashTicketPayload(ticketReplyHashPayload{
		RequestKey:  requestKey,
		Content:     content,
		Resolve:     resolve,
		SenderType:  senderType,
		Screenshots: digestTicketImages(images),
	})
}

func hashTicketPayload(payload any) (string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func digestTicketImages(images []domain.TicketImage) []ticketScreenshotDigest {
	digests := make([]ticketScreenshotDigest, 0, len(images))
	for i := range images {
		sum := sha256.Sum256(images[i].Data)
		digests = append(digests, ticketScreenshotDigest{
			Name:        images[i].Name,
			ContentType: images[i].ContentType,
			SHA256:      hex.EncodeToString(sum[:]),
		})
	}
	return digests
}
