package service

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type ticketTestReadKey struct {
	ticketID int64
	userID   int64
}

type ticketTestRepository struct {
	*ticketTestStorageRepo

	mu             sync.Mutex
	users          map[int64]domain.TicketUser
	tickets        map[int64]domain.Ticket
	messages       map[int64]domain.TicketMessage
	attachments    map[int64]domain.TicketAttachment
	events         []domain.TicketEvent
	reads          map[ticketTestReadKey]int64
	nextTicketID   int64
	nextMessageID  int64
	nextAttachment int64
	nextEventID    int64
}

func newTicketTestRepository() *ticketTestRepository {
	return &ticketTestRepository{
		ticketTestStorageRepo: newTicketTestStorageRepo(),
		users:                 make(map[int64]domain.TicketUser),
		tickets:               make(map[int64]domain.Ticket),
		messages:              make(map[int64]domain.TicketMessage),
		attachments:           make(map[int64]domain.TicketAttachment),
		reads:                 make(map[ticketTestReadKey]int64),
	}
}

func (r *ticketTestRepository) seedUser(user domain.TicketUser) {
	r.mu.Lock()
	r.users[user.ID] = user
	r.mu.Unlock()
}

func (r *ticketTestRepository) seedTicket(ticket domain.Ticket) domain.Ticket {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextTicketID++
	if ticket.ID == 0 {
		ticket.ID = r.nextTicketID
	} else if ticket.ID >= r.nextTicketID {
		r.nextTicketID = ticket.ID
	}
	if ticket.Status == "" {
		ticket.Status = domain.TicketStatusPending
	}
	if ticket.Version == 0 {
		ticket.Version = 1
	}
	if ticket.CreatedAt.IsZero() {
		ticket.CreatedAt = time.Unix(1_700_000_000, 0).UTC()
	}
	if ticket.UpdatedAt.IsZero() {
		ticket.UpdatedAt = ticket.CreatedAt
	}
	r.tickets[ticket.ID] = ticket
	return ticket
}

func (r *ticketTestRepository) seedMessage(
	ticketID int64,
	message domain.TicketMessage,
) domain.TicketMessage {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextMessageID++
	message.ID = r.nextMessageID
	message.TicketID = ticketID
	if message.CreatedAt.IsZero() {
		message.CreatedAt = time.Unix(1_700_000_000, 0).UTC()
	}
	message.Attachments = nil
	r.messages[message.ID] = message
	return message
}

func (r *ticketTestRepository) seedRead(ticketID, userID, version int64) {
	r.mu.Lock()
	r.reads[ticketTestReadKey{ticketID: ticketID, userID: userID}] = version
	r.mu.Unlock()
}

func (r *ticketTestRepository) ticketCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tickets)
}

func (r *ticketTestRepository) messageCount(ticketID int64) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, message := range r.messages {
		if message.TicketID == ticketID {
			count++
		}
	}
	return count
}

func (r *ticketTestRepository) ticketSnapshot(ticketID int64) (domain.Ticket, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.tickets[ticketID]
	return ticket, ok
}

func (r *ticketTestRepository) eventsFor(ticketID int64) []domain.TicketEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.TicketEvent, 0)
	for _, event := range r.events {
		if event.TicketID == ticketID {
			out = append(out, event)
		}
	}
	return out
}

func (r *ticketTestRepository) messagesFor(ticketID int64) []domain.TicketMessage {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.TicketMessage, 0)
	for _, message := range r.messages {
		if message.TicketID == ticketID {
			out = append(out, message)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *ticketTestRepository) CompleteObjectDeletion(
	ctx context.Context,
	objectID int64,
	objectKey string,
) error {
	r.mu.Lock()
	for id, attachment := range r.attachments {
		if attachment.ObjectKey == objectKey {
			attachment.ObjectKey = ""
			r.attachments[id] = attachment
		}
	}
	r.mu.Unlock()
	return r.ticketTestStorageRepo.CompleteObjectDeletion(ctx, objectID, objectKey)
}

func (r *ticketTestRepository) Transaction(
	ctx context.Context,
	fn func(TicketStore) error,
) error {
	r.mu.Lock()
	backup := r.snapshotLocked()
	store := &ticketTestStore{repo: r, ctx: ctx}
	err := fn(store)
	if err != nil {
		r.restoreLocked(backup)
	}
	r.mu.Unlock()
	return err
}

type ticketTestSnapshot struct {
	tickets        map[int64]domain.Ticket
	messages       map[int64]domain.TicketMessage
	attachments    map[int64]domain.TicketAttachment
	events         []domain.TicketEvent
	reads          map[ticketTestReadKey]int64
	nextTicketID   int64
	nextMessageID  int64
	nextAttachment int64
	nextEventID    int64
}

func (r *ticketTestRepository) snapshotLocked() ticketTestSnapshot {
	snapshot := ticketTestSnapshot{
		tickets:        make(map[int64]domain.Ticket, len(r.tickets)),
		messages:       make(map[int64]domain.TicketMessage, len(r.messages)),
		attachments:    make(map[int64]domain.TicketAttachment, len(r.attachments)),
		events:         append([]domain.TicketEvent(nil), r.events...),
		reads:          make(map[ticketTestReadKey]int64, len(r.reads)),
		nextTicketID:   r.nextTicketID,
		nextMessageID:  r.nextMessageID,
		nextAttachment: r.nextAttachment,
		nextEventID:    r.nextEventID,
	}
	for id, ticket := range r.tickets {
		snapshot.tickets[id] = ticket
	}
	for id, message := range r.messages {
		message.Attachments = append([]domain.TicketAttachment(nil), message.Attachments...)
		snapshot.messages[id] = message
	}
	for id, attachment := range r.attachments {
		snapshot.attachments[id] = attachment
	}
	for key, version := range r.reads {
		snapshot.reads[key] = version
	}
	return snapshot
}

func (r *ticketTestRepository) restoreLocked(snapshot ticketTestSnapshot) {
	r.tickets = snapshot.tickets
	r.messages = snapshot.messages
	r.attachments = snapshot.attachments
	r.events = snapshot.events
	r.reads = snapshot.reads
	r.nextTicketID = snapshot.nextTicketID
	r.nextMessageID = snapshot.nextMessageID
	r.nextAttachment = snapshot.nextAttachment
	r.nextEventID = snapshot.nextEventID
}

func (r *ticketTestRepository) FindTicketByKey(
	_ context.Context,
	userID int64,
	key string,
) (*domain.Ticket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.findTicketByKeyLocked(userID, key)
	if !ok {
		return nil, nil
	}
	copyTicket := ticket
	return &copyTicket, nil
}

func (r *ticketTestRepository) FindMessageByKey(
	_ context.Context,
	actor domain.TicketActor,
	ticketID int64,
	senderID int64,
	key string,
) (*domain.TicketMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.tickets[ticketID]
	if !ok || (!actor.IsAdmin && ticket.UserID != actor.UserID) {
		return nil, nil
	}
	message, ok := r.findMessageByKeyLocked(ticketID, senderID, key)
	if !ok {
		return nil, nil
	}
	copyMessage := message
	return &copyMessage, nil
}

func (r *ticketTestRepository) GetTicket(
	_ context.Context,
	actor domain.TicketActor,
	id int64,
) (*domain.Ticket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.tickets[id]
	if !ok || (!actor.IsAdmin && ticket.UserID != actor.UserID) {
		return nil, domain.ErrTicketNotFound
	}
	r.decorateTicketLocked(&ticket, actor)
	return &ticket, nil
}

func (r *ticketTestRepository) ListTickets(
	_ context.Context,
	actor domain.TicketActor,
	filter domain.TicketListFilter,
) ([]domain.Ticket, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]domain.Ticket, 0)
	for _, ticket := range r.tickets {
		if !actor.IsAdmin && ticket.UserID != actor.UserID {
			continue
		}
		if actor.IsAdmin && filter.UserID > 0 && ticket.UserID != filter.UserID {
			continue
		}
		if filter.Status != "" && ticket.Status != filter.Status {
			continue
		}
		if filter.Category != "" && ticket.Category != filter.Category {
			continue
		}
		if !r.matchesTicketKeywordLocked(ticket, actor, filter.Keyword) {
			continue
		}
		r.decorateTicketLocked(&ticket, actor)
		if filter.UnreadOnly && !ticket.Unread {
			continue
		}
		items = append(items, ticket)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].UpdatedAt.After(items[j].UpdatedAt)
		}
		return items[i].ID > items[j].ID
	})
	total := int64(len(items))
	offset := (filter.Page - 1) * filter.PageSize
	if offset >= len(items) {
		return []domain.Ticket{}, total, nil
	}
	end := offset + filter.PageSize
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], total, nil
}

func (r *ticketTestRepository) TicketStats(
	_ context.Context,
	actor domain.TicketActor,
) (domain.TicketStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var stats domain.TicketStats
	for _, ticket := range r.tickets {
		if !actor.IsAdmin && ticket.UserID != actor.UserID {
			continue
		}
		stats.All++
		switch ticket.Status {
		case domain.TicketStatusPending:
			stats.Pending++
		case domain.TicketStatusProcessing:
			stats.Processing++
		case domain.TicketStatusWaiting:
			stats.Waiting++
		case domain.TicketStatusResolved:
			stats.Resolved++
		case domain.TicketStatusClosed:
			stats.Closed++
		}
		if ticket.Version > r.readVersionLocked(ticket.ID, actor.UserID) {
			stats.Unread++
		}
	}
	return stats, nil
}

func (r *ticketTestRepository) UnreadCount(
	_ context.Context,
	actor domain.TicketActor,
) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var count int64
	for _, ticket := range r.tickets {
		if !actor.IsAdmin && ticket.UserID != actor.UserID {
			continue
		}
		if ticket.Version > r.readVersionLocked(ticket.ID, actor.UserID) {
			count++
		}
	}
	return count, nil
}

func (r *ticketTestRepository) GetTicketDetail(
	_ context.Context,
	actor domain.TicketActor,
	ticketID int64,
	beforeID int64,
	limit int,
) (*domain.TicketDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.tickets[ticketID]
	if !ok || (!actor.IsAdmin && ticket.UserID != actor.UserID) {
		return nil, domain.ErrTicketNotFound
	}
	r.decorateTicketLocked(&ticket, actor)
	detail := &domain.TicketDetail{
		Ticket:   ticket,
		Messages: make([]domain.TicketMessage, 0),
		Events:   make([]domain.TicketEvent, 0),
	}
	if actor.IsAdmin {
		if user, ok := r.users[ticket.UserID]; ok {
			detail.Requester = &domain.TicketRequester{
				ID:       user.ID,
				Username: user.Username,
				Email:    user.Email,
			}
		}
	}
	allMessages := make([]domain.TicketMessage, 0)
	for _, message := range r.messages {
		if message.TicketID != ticketID {
			continue
		}
		if !actor.IsAdmin && message.SenderType == domain.TicketSenderNote {
			continue
		}
		if beforeID > 0 && message.ID >= beforeID {
			continue
		}
		allMessages = append(allMessages, message)
	}
	sort.Slice(allMessages, func(i, j int) bool { return allMessages[i].ID < allMessages[j].ID })
	if len(allMessages) > limit {
		detail.HasMore = true
		allMessages = allMessages[len(allMessages)-limit:]
	}
	for i := range allMessages {
		allMessages[i].Attachments = make([]domain.TicketAttachment, 0)
		if actor.IsAdmin {
			if user, ok := r.users[allMessages[i].SenderID]; ok {
				allMessages[i].SenderName = user.Username
			}
		} else {
			allMessages[i].SenderName = ""
		}
	}
	messageIDs := make(map[int64]bool, len(allMessages))
	for _, message := range allMessages {
		messageIDs[message.ID] = true
	}
	attachments := make([]domain.TicketAttachment, 0)
	for _, attachment := range r.attachments {
		if attachment.TicketID == ticketID && messageIDs[attachment.MessageID] {
			attachments = append(attachments, attachment)
		}
	}
	sort.Slice(attachments, func(i, j int) bool { return attachments[i].ID < attachments[j].ID })
	byMessage := make(map[int64][]domain.TicketAttachment)
	for _, attachment := range attachments {
		byMessage[attachment.MessageID] = append(byMessage[attachment.MessageID], attachment)
	}
	for i := range allMessages {
		if items, ok := byMessage[allMessages[i].ID]; ok {
			allMessages[i].Attachments = items
		}
	}
	detail.Messages = allMessages

	events := make([]domain.TicketEvent, 0)
	for _, event := range r.events {
		if event.TicketID != ticketID {
			continue
		}
		if !actor.IsAdmin && event.Action != domain.TicketEventStatusChanged {
			continue
		}
		events = append(events, event)
	}
	sort.Slice(events, func(i, j int) bool { return events[i].ID < events[j].ID })
	if len(events) > domain.TicketEventPageSize {
		events = events[len(events)-domain.TicketEventPageSize:]
	}
	detail.Events = events
	return detail, nil
}

func (r *ticketTestRepository) GetTicketAttachment(
	_ context.Context,
	actor domain.TicketActor,
	ticketID int64,
	attachmentID int64,
) (*domain.TicketAttachment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ticket, ok := r.tickets[ticketID]
	if !ok || (!actor.IsAdmin && ticket.UserID != actor.UserID) {
		return nil, domain.ErrTicketNotFound
	}
	attachment, ok := r.attachments[attachmentID]
	if !ok || attachment.TicketID != ticketID {
		return nil, domain.ErrTicketNotFound
	}
	if !actor.IsAdmin {
		message, ok := r.messages[attachment.MessageID]
		if !ok || message.SenderType == domain.TicketSenderNote {
			return nil, domain.ErrTicketNotFound
		}
	}
	return &attachment, nil
}

func (r *ticketTestRepository) DeleteClosedTickets(
	_ context.Context,
	closedBeforeUnix int64,
	_ int,
) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var deleted int64
	for id, ticket := range r.tickets {
		if ticket.Status != domain.TicketStatusClosed ||
			ticket.ClosedAt <= 0 ||
			ticket.ClosedAt >= closedBeforeUnix {
			continue
		}
		delete(r.tickets, id)
		for messageID, message := range r.messages {
			if message.TicketID == id {
				delete(r.messages, messageID)
			}
		}
		for attachmentID, attachment := range r.attachments {
			if attachment.TicketID == id {
				delete(r.attachments, attachmentID)
			}
		}
		kept := r.events[:0]
		for _, event := range r.events {
			if event.TicketID != id {
				kept = append(kept, event)
			}
		}
		r.events = kept
		for key := range r.reads {
			if key.ticketID == id {
				delete(r.reads, key)
			}
		}
		deleted++
	}
	return deleted, nil
}

func (r *ticketTestRepository) ListActiveAdmins(
	context.Context,
) ([]domain.TicketUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	admins := make([]domain.TicketUser, 0)
	for _, user := range r.users {
		if user.Role == domain.RoleAdmin && user.Status == domain.StatusActive {
			admins = append(admins, user)
		}
	}
	sort.Slice(admins, func(i, j int) bool {
		left := admins[i].Username
		if left == "" {
			left = admins[i].Email
		}
		right := admins[j].Username
		if right == "" {
			right = admins[j].Email
		}
		if left != right {
			return left < right
		}
		return admins[i].ID < admins[j].ID
	})
	return admins, nil
}

func (r *ticketTestRepository) findTicketByKeyLocked(
	userID int64,
	key string,
) (domain.Ticket, bool) {
	for _, ticket := range r.tickets {
		if ticket.UserID == userID && ticket.IdempotencyKey == key {
			return ticket, true
		}
	}
	return domain.Ticket{}, false
}

func (r *ticketTestRepository) findMessageByKeyLocked(
	ticketID int64,
	senderID int64,
	key string,
) (domain.TicketMessage, bool) {
	for _, message := range r.messages {
		if message.TicketID == ticketID &&
			message.SenderID == senderID &&
			message.IdempotencyKey == key {
			return message, true
		}
	}
	return domain.TicketMessage{}, false
}

func (r *ticketTestRepository) readVersionLocked(ticketID, userID int64) int64 {
	return r.reads[ticketTestReadKey{ticketID: ticketID, userID: userID}]
}

func (r *ticketTestRepository) decorateTicketLocked(
	ticket *domain.Ticket,
	actor domain.TicketActor,
) {
	ticket.Unread = ticket.Version > r.readVersionLocked(ticket.ID, actor.UserID)
	if !actor.IsAdmin {
		ticket.UserName = ""
		ticket.AssigneeName = ""
		ticket.Preview = ""
		ticket.PreviewSenderType = ""
		return
	}
	if user, ok := r.users[ticket.UserID]; ok {
		ticket.UserName = user.Username
	}
	if ticket.AssigneeID > 0 {
		if assignee, ok := r.users[ticket.AssigneeID]; ok {
			ticket.AssigneeName = assignee.Username
		}
	}
	var latest *domain.TicketMessage
	for _, message := range r.messages {
		if message.TicketID != ticket.ID {
			continue
		}
		copyMessage := message
		if latest == nil || copyMessage.ID > latest.ID {
			latest = &copyMessage
		}
	}
	if latest != nil {
		ticket.Preview = domain.TicketPreviewExcerpt(latest.Content)
		ticket.PreviewSenderType = latest.SenderType
	}
}

func (r *ticketTestRepository) matchesTicketKeywordLocked(
	ticket domain.Ticket,
	actor domain.TicketActor,
	keyword string,
) bool {
	if keyword == "" {
		return true
	}
	lower := strings.ToLower(keyword)
	if strings.Contains(strings.ToLower(ticket.Title), lower) {
		return true
	}
	idText := strings.TrimPrefix(keyword, "#")
	if id, err := strconv.ParseInt(idText, 10, 64); err == nil && id == ticket.ID {
		return true
	}
	if actor.IsAdmin {
		if user, ok := r.users[ticket.UserID]; ok &&
			strings.Contains(strings.ToLower(user.Username), lower) {
			return true
		}
	}
	return false
}

type ticketTestStore struct {
	repo *ticketTestRepository
	ctx  context.Context
}

func (s *ticketTestStore) LockUser(
	_ context.Context,
	userID int64,
) (*domain.TicketUser, error) {
	user, ok := s.repo.users[userID]
	if !ok {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

func (s *ticketTestStore) GetTicketByKey(
	_ context.Context,
	userID int64,
	key string,
) (*domain.Ticket, error) {
	ticket, ok := s.repo.findTicketByKeyLocked(userID, key)
	if !ok {
		return nil, nil
	}
	return &ticket, nil
}

func (s *ticketTestStore) CountOpenTickets(_ context.Context, userID int64) (int, error) {
	count := 0
	for _, ticket := range s.repo.tickets {
		if ticket.UserID == userID && domain.IsOpenTicketStatus(ticket.Status) {
			count++
		}
	}
	return count, nil
}

func (s *ticketTestStore) InsertTicket(_ context.Context, ticket *domain.Ticket) error {
	if _, exists := s.repo.findTicketByKeyLocked(ticket.UserID, ticket.IdempotencyKey); exists {
		return domain.ErrTicketConflict
	}
	s.repo.nextTicketID++
	ticket.ID = s.repo.nextTicketID
	s.repo.tickets[ticket.ID] = *ticket
	return nil
}

func (s *ticketTestStore) InsertMessage(
	_ context.Context,
	message *domain.TicketMessage,
) error {
	if _, exists := s.repo.findMessageByKeyLocked(
		message.TicketID,
		message.SenderID,
		message.IdempotencyKey,
	); exists {
		return domain.ErrTicketConflict
	}
	s.repo.nextMessageID++
	message.ID = s.repo.nextMessageID
	message.Attachments = nil
	s.repo.messages[message.ID] = *message
	return nil
}

func (s *ticketTestStore) InsertAttachment(
	_ context.Context,
	attachment *domain.TicketAttachment,
) error {
	s.repo.nextAttachment++
	attachment.ID = s.repo.nextAttachment
	s.repo.attachments[attachment.ID] = *attachment
	return nil
}

func (s *ticketTestStore) UpsertReadVersion(
	_ context.Context,
	ticketID int64,
	userID int64,
	version int64,
) error {
	key := ticketTestReadKey{ticketID: ticketID, userID: userID}
	if version > s.repo.reads[key] {
		s.repo.reads[key] = version
	}
	return nil
}

func (s *ticketTestStore) GetMessageByKey(
	_ context.Context,
	ticketID int64,
	senderID int64,
	key string,
) (*domain.TicketMessage, error) {
	message, ok := s.repo.findMessageByKeyLocked(ticketID, senderID, key)
	if !ok {
		return nil, nil
	}
	return &message, nil
}

func (s *ticketTestStore) GetTicketForUpdate(
	_ context.Context,
	actor domain.TicketActor,
	ticketID int64,
) (*domain.Ticket, error) {
	ticket, ok := s.repo.tickets[ticketID]
	if !ok || (!actor.IsAdmin && ticket.UserID != actor.UserID) {
		return nil, domain.ErrTicketNotFound
	}
	return &ticket, nil
}

func (s *ticketTestStore) UpdateTicket(
	_ context.Context,
	ticket *domain.Ticket,
	expectedVersion int64,
) error {
	current, ok := s.repo.tickets[ticket.ID]
	if !ok || current.Version != expectedVersion {
		return domain.ErrTicketConflict
	}
	current.Status = ticket.Status
	current.AssigneeID = ticket.AssigneeID
	current.Version = ticket.Version
	current.ClosedAt = ticket.ClosedAt
	current.UpdatedAt = ticket.UpdatedAt
	s.repo.tickets[ticket.ID] = current
	return nil
}

func (s *ticketTestStore) InsertEvent(
	_ context.Context,
	event *domain.TicketEvent,
) error {
	s.repo.nextEventID++
	event.ID = s.repo.nextEventID
	s.repo.events = append(s.repo.events, *event)
	return nil
}
