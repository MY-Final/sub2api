package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

func seedTicketTestUsers(repo *ticketTestRepository) {
	repo.seedUser(domain.TicketUser{
		ID: 1, Username: "alice", Email: "alice@example.com",
		Role: domain.RoleUser, Status: domain.StatusActive,
	})
	repo.seedUser(domain.TicketUser{
		ID: 2, Username: "bob", Email: "bob@example.com",
		Role: domain.RoleUser, Status: domain.StatusActive,
	})
	repo.seedUser(domain.TicketUser{
		ID: 3, Username: "admin", Email: "admin@example.com",
		Role: domain.RoleAdmin, Status: domain.StatusActive,
	})
	repo.seedUser(domain.TicketUser{
		ID: 4, Username: "disabled-admin", Email: "disabled@example.com",
		Role: domain.RoleAdmin, Status: domain.StatusDisabled,
	})
}

func ticketTestStorageService(
	repo *ticketTestRepository,
	settings *ticketTestSettings,
	backend TicketStorageBackend,
) *TicketStorageService {
	return NewTicketStorageService(repo, settings, backend)
}

func TestTicketServiceCreateValidationLimitAndIdempotency(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newTicketTestRepository()
	seedTicketTestUsers(repo)
	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyEnabled: "false",
	})
	storageService := ticketTestStorageService(repo, settings, nil)
	service := NewTicketService(repo, storageService, nil)
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	user := domain.TicketActor{UserID: 1}

	baseInput := TicketCreateInput{
		Title:       "  API failure  ",
		Category:    domain.TicketCategoryAPI,
		Content:     "  request failed  ",
		RequestID:   "req-1",
		OrderNumber: "order-1",
		ModelName:   "gpt-5",
		OccurredAt:  1_700_000_000,
		RequestKey:  "create-1",
	}
	if _, err := service.CreateTicket(ctx, user, baseInput); !errors.Is(err, domain.ErrTicketDisabled) {
		t.Fatalf("disabled create error = %v", err)
	}
	settings.set(TicketSettingKeyEnabled, "true")

	invalidInputs := []TicketCreateInput{
		func() TicketCreateInput { input := baseInput; input.Title = " "; return input }(),
		func() TicketCreateInput { input := baseInput; input.Category = "unknown"; return input }(),
		func() TicketCreateInput {
			input := baseInput
			input.Content = strings.Repeat("a", domain.TicketMaxContentRunes+1)
			return input
		}(),
		func() TicketCreateInput {
			input := baseInput
			input.RequestID = strings.Repeat("a", domain.TicketMaxRelatedFieldRune+1)
			return input
		}(),
		func() TicketCreateInput { input := baseInput; input.OccurredAt = -1; return input }(),
		func() TicketCreateInput { input := baseInput; input.RequestKey = ""; return input }(),
		func() TicketCreateInput {
			input := baseInput
			input.Screenshots = make([]TicketScreenshotInput, domain.TicketMaxScreenshots+1)
			return input
		}(),
	}
	for i, input := range invalidInputs {
		if _, err := service.CreateTicket(ctx, user, input); !errors.Is(err, domain.ErrTicketInvalid) {
			t.Fatalf("invalid input %d error = %v", i, err)
		}
	}
	withImage := baseInput
	withImage.Screenshots = []TicketScreenshotInput{{Name: "screen.png", Data: "invalid"}}
	if _, err := service.CreateTicket(ctx, user, withImage); !errors.Is(err, domain.ErrTicketImagesDisabled) {
		t.Fatalf("disabled screenshot error = %v", err)
	}

	created, err := service.CreateTicket(ctx, user, baseInput)
	if err != nil {
		t.Fatalf("create ticket failed: %v", err)
	}
	if created.Status != domain.TicketStatusPending || created.Version != 1 ||
		created.Title != "API failure" || created.RequestHash == "" ||
		created.OccurredAt != baseInput.OccurredAt {
		t.Fatalf("unexpected created ticket: %+v", created)
	}
	if repo.ticketCount() != 1 || repo.messageCount(created.ID) != 1 {
		t.Fatalf("unexpected persisted counts")
	}
	unread, err := service.GetUnreadCount(ctx, user)
	if err != nil || unread != 0 {
		t.Fatalf("creator unread = %d, %v", unread, err)
	}

	replayed, err := service.CreateTicket(ctx, user, baseInput)
	if err != nil || replayed.ID != created.ID {
		t.Fatalf("idempotent replay = %+v, %v", replayed, err)
	}
	if repo.ticketCount() != 1 || repo.messageCount(created.ID) != 1 {
		t.Fatal("idempotent replay created duplicate ticket or message")
	}
	conflicting := baseInput
	conflicting.Content = "different content"
	if _, err := service.CreateTicket(ctx, user, conflicting); !errors.Is(err, domain.ErrTicketConflict) {
		t.Fatalf("idempotency conflict error = %v", err)
	}

	for index := 2; index <= domain.TicketMaxOpenCount; index++ {
		input := baseInput
		input.RequestKey = "create-" + string(rune('0'+index))
		if _, err := service.CreateTicket(ctx, user, input); err != nil {
			t.Fatalf("create ticket %d failed: %v", index, err)
		}
	}
	overLimit := baseInput
	overLimit.RequestKey = "create-over-limit"
	if _, err := service.CreateTicket(ctx, user, overLimit); !errors.Is(err, domain.ErrTicketLimitReached) {
		t.Fatalf("ticket limit error = %v", err)
	}
	if repo.ticketCount() != domain.TicketMaxOpenCount {
		t.Fatalf("ticket count after limit = %d", repo.ticketCount())
	}
	otherUser := domain.TicketActor{UserID: 2}
	if _, err := service.CreateTicket(ctx, otherUser, baseInput); err != nil {
		t.Fatalf("capacity leaked across users: %v", err)
	}
}

func TestTicketServiceReplyStateMachineAndNotes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newTicketTestRepository()
	seedTicketTestUsers(repo)
	settings := newTicketTestSettings(map[string]string{TicketSettingKeyEnabled: "true"})
	storageService := ticketTestStorageService(repo, settings, nil)
	service := NewTicketService(repo, storageService, nil)
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	user := domain.TicketActor{UserID: 1}
	admin := domain.TicketActor{UserID: 3, IsAdmin: true}

	created, err := service.CreateTicket(ctx, user, TicketCreateInput{
		Title:      "Need help",
		Category:   domain.TicketCategoryAPI,
		Content:    "initial message",
		RequestKey: "create-1",
	})
	if err != nil {
		t.Fatalf("create ticket failed: %v", err)
	}

	processing, err := service.ReplyTicket(ctx, admin, created.ID, TicketReplyInput{
		Content:    "working on it",
		RequestKey: "admin-reply-1",
	})
	if err != nil {
		t.Fatalf("admin reply failed: %v", err)
	}
	if processing.Ticket.Status != domain.TicketStatusProcessing || processing.Ticket.Version != 2 {
		t.Fatalf("unexpected processing result: %+v", processing.Ticket)
	}
	events := repo.eventsFor(created.ID)
	if len(events) != 1 || events[0].FromStatus != domain.TicketStatusPending ||
		events[0].ToStatus != domain.TicketStatusProcessing {
		t.Fatalf("unexpected processing events: %+v", events)
	}

	resolved, err := service.ReplyTicket(ctx, admin, created.ID, TicketReplyInput{
		Content:    "fixed",
		RequestKey: "admin-resolve-1",
		Resolve:    true,
	})
	if err != nil {
		t.Fatalf("admin resolve failed: %v", err)
	}
	if resolved.Ticket.Status != domain.TicketStatusResolved || resolved.Ticket.Version != 3 {
		t.Fatalf("unexpected resolved result: %+v", resolved.Ticket)
	}

	if _, err := service.ReplyTicket(ctx, user, created.ID, TicketReplyInput{
		Content:    "still broken",
		RequestKey: "user-resolve-attempt",
		Resolve:    true,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("user resolve error = %v", err)
	}
	if _, err := service.AddTicketNote(ctx, admin, created.ID, TicketReplyInput{
		Content:    "bad note",
		RequestKey: "bad-note",
		Resolve:    true,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("note resolve error = %v", err)
	}
	userActor := domain.TicketActor{UserID: 1}
	if _, err := service.AddTicketNote(ctx, userActor, created.ID, TicketReplyInput{
		Content:    "not allowed",
		RequestKey: "user-note",
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("user note error = %v", err)
	}

	reopened, err := service.ReplyTicket(ctx, user, created.ID, TicketReplyInput{
		Content:    "still broken",
		RequestKey: "user-reopen-1",
	})
	if err != nil {
		t.Fatalf("user reopen failed: %v", err)
	}
	if reopened.Ticket.Status != domain.TicketStatusPending || reopened.Ticket.Version != 4 {
		t.Fatalf("unexpected reopened result: %+v", reopened.Ticket)
	}
	messageCount := repo.messageCount(created.ID)
	replay, err := service.ReplyTicket(ctx, user, created.ID, TicketReplyInput{
		Content:    "still broken",
		RequestKey: "user-reopen-1",
	})
	if err != nil || replay.Created || replay.Ticket.Version != 4 {
		t.Fatalf("reply replay = %+v, %v", replay, err)
	}
	if repo.messageCount(created.ID) != messageCount {
		t.Fatal("reply replay created duplicate message")
	}
	if _, err := service.ReplyTicket(ctx, user, created.ID, TicketReplyInput{
		Content:    "different",
		RequestKey: "user-reopen-1",
	}); !errors.Is(err, domain.ErrTicketConflict) {
		t.Fatalf("reply conflict error = %v", err)
	}

	note, err := service.AddTicketNote(ctx, admin, created.ID, TicketReplyInput{
		Content:    "internal note",
		RequestKey: "note-1",
	})
	if err != nil {
		t.Fatalf("add note failed: %v", err)
	}
	if note.Ticket.Version != 4 || note.Ticket.Status != domain.TicketStatusPending {
		t.Fatalf("note changed ticket: %+v", note.Ticket)
	}
	if note.Message.SenderType != domain.TicketSenderNote {
		t.Fatalf("note sender type = %q", note.Message.SenderType)
	}
	detail, err := service.GetTicketDetail(ctx, user, created.ID, 0)
	if err != nil {
		t.Fatalf("get detail failed: %v", err)
	}
	for _, message := range detail.Messages {
		if message.SenderType == domain.TicketSenderNote {
			t.Fatal("user detail exposed internal note")
		}
	}

	capacityRepo := newTicketTestRepository()
	seedTicketTestUsers(capacityRepo)
	waiting := capacityRepo.seedTicket(domain.Ticket{
		UserID: 1, Status: domain.TicketStatusWaiting, Version: 1,
	})
	resolvedSeed := capacityRepo.seedTicket(domain.Ticket{
		UserID: 1, Status: domain.TicketStatusResolved, Version: 1,
	})
	for index := 0; index < domain.TicketMaxOpenCount-1; index++ {
		capacityRepo.seedTicket(domain.Ticket{
			UserID: 1, Status: domain.TicketStatusPending, Version: 1,
		})
	}
	capacityService := NewTicketService(
		capacityRepo,
		ticketTestStorageService(capacityRepo, settings, nil),
		nil,
	)
	waitingReply, err := capacityService.ReplyTicket(ctx, user, waiting.ID, TicketReplyInput{
		Content: "answer", RequestKey: "waiting-reply",
	})
	if err != nil || waitingReply.Ticket.Status != domain.TicketStatusPending {
		t.Fatalf("waiting reply = %+v, %v", waitingReply, err)
	}
	if _, err := capacityService.ReplyTicket(ctx, user, resolvedSeed.ID, TicketReplyInput{
		Content: "reopen", RequestKey: "capacity-reopen",
	}); !errors.Is(err, domain.ErrTicketLimitReached) {
		t.Fatalf("capacity reopen error = %v", err)
	}
	kept, _ := capacityRepo.ticketSnapshot(resolvedSeed.ID)
	if kept.Status != domain.TicketStatusResolved || kept.Version != 1 {
		t.Fatalf("rejected reopen modified ticket: %+v", kept)
	}

	closedRepo := newTicketTestRepository()
	seedTicketTestUsers(closedRepo)
	closed := closedRepo.seedTicket(domain.Ticket{
		UserID: 1, Status: domain.TicketStatusClosed, Version: 2, ClosedAt: 1234,
	})
	closedService := NewTicketService(
		closedRepo,
		ticketTestStorageService(closedRepo, settings, nil),
		nil,
	)
	closedReply, err := closedService.ReplyTicket(ctx, user, closed.ID, TicketReplyInput{
		Content: "open again", RequestKey: "closed-reply",
	})
	if err != nil || closedReply.Ticket.Status != domain.TicketStatusPending ||
		closedReply.Ticket.ClosedAt != 0 || closedReply.Ticket.Version != 3 {
		t.Fatalf("closed reply = %+v, %v", closedReply, err)
	}
}

func TestTicketServiceChangePermissionsOptimisticLockAndAssignee(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newTicketTestRepository()
	seedTicketTestUsers(repo)
	settings := newTicketTestSettings(map[string]string{TicketSettingKeyEnabled: "true"})
	service := NewTicketService(repo, ticketTestStorageService(repo, settings, nil), nil)
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	user := domain.TicketActor{UserID: 1}
	admin := domain.TicketActor{UserID: 3, IsAdmin: true}

	ticket := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "Change me", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusPending, Version: 3,
	})
	resolved := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "Resolved", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusResolved, Version: 5,
	})
	apiStatus := domain.TicketStatusProcessing
	closedStatus := domain.TicketStatusClosed
	pendingStatus := domain.TicketStatusPending
	waitingStatus := domain.TicketStatusWaiting
	assigneeID := int64(3)
	disabledAdminID := int64(4)
	regularUserID := int64(2)
	unassignID := int64(0)
	negativeID := int64(-1)
	badStatus := "bogus"

	if _, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		Status: &apiStatus, Version: 2,
	}); !errors.Is(err, domain.ErrTicketConflict) {
		t.Fatalf("version conflict error = %v", err)
	}
	if _, err := service.ChangeTicket(ctx, user, ticket.ID, TicketChangeInput{
		Status: &apiStatus, Version: 3,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("user arbitrary status error = %v", err)
	}
	if _, err := service.ChangeTicket(ctx, user, ticket.ID, TicketChangeInput{
		AssigneeID: &assigneeID, Version: 3,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("user assignee error = %v", err)
	}
	if _, err := service.ChangeTicket(ctx, user, ticket.ID, TicketChangeInput{
		Status: &pendingStatus, Version: 3,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("user reopen open ticket error = %v", err)
	}
	closed, err := service.ChangeTicket(ctx, user, ticket.ID, TicketChangeInput{
		Status: &closedStatus, Version: 3,
	})
	if err != nil || closed.Status != domain.TicketStatusClosed ||
		closed.Version != 4 || closed.ClosedAt == 0 {
		t.Fatalf("user close = %+v, %v", closed, err)
	}
	reopened, err := service.ChangeTicket(ctx, user, ticket.ID, TicketChangeInput{
		Status: &pendingStatus, Version: 4,
	})
	if err != nil || reopened.Status != domain.TicketStatusPending ||
		reopened.Version != 5 || reopened.ClosedAt != 0 {
		t.Fatalf("user reopen = %+v, %v", reopened, err)
	}

	for index := 0; index < domain.TicketMaxOpenCount-1; index++ {
		repo.seedTicket(domain.Ticket{UserID: 1, Status: domain.TicketStatusPending, Version: 1})
	}
	if _, err := service.ChangeTicket(ctx, user, resolved.ID, TicketChangeInput{
		Status: &pendingStatus, Version: 5,
	}); !errors.Is(err, domain.ErrTicketLimitReached) {
		t.Fatalf("user reopen capacity error = %v", err)
	}
	if _, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		Status: &badStatus, Version: 5,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("invalid status error = %v", err)
	}
	if _, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		AssigneeID: &negativeID, Version: 5,
	}); !errors.Is(err, domain.ErrTicketAssigneeInvalid) {
		t.Fatalf("negative assignee error = %v", err)
	}
	for _, invalidAssignee := range []int64{disabledAdminID, regularUserID, 999} {
		if _, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
			AssigneeID: &invalidAssignee, Version: 5,
		}); !errors.Is(err, domain.ErrTicketAssigneeInvalid) {
			t.Fatalf("assignee %d error = %v", invalidAssignee, err)
		}
	}
	updated, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		Status: &waitingStatus, AssigneeID: &assigneeID, Version: 5,
	})
	if err != nil {
		t.Fatalf("admin change failed: %v", err)
	}
	if updated.Status != domain.TicketStatusWaiting || updated.AssigneeID != assigneeID ||
		updated.Version != 6 {
		t.Fatalf("unexpected admin change: %+v", updated)
	}
	events := repo.eventsFor(ticket.ID)
	lastTwo := events[len(events)-2:]
	if lastTwo[0].Action != domain.TicketEventStatusChanged ||
		lastTwo[0].FromStatus != domain.TicketStatusPending ||
		lastTwo[0].ToStatus != domain.TicketStatusWaiting ||
		lastTwo[1].Action != domain.TicketEventAssigned ||
		lastTwo[1].AssigneeID != assigneeID {
		t.Fatalf("unexpected change events: %+v", lastTwo)
	}
	unassigned, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		AssigneeID: &unassignID, Version: 6,
	})
	if err != nil || unassigned.AssigneeID != 0 || unassigned.Version != 7 {
		t.Fatalf("unassign = %+v, %v", unassigned, err)
	}
	events = repo.eventsFor(ticket.ID)
	if events[len(events)-1].Action != domain.TicketEventAssigned ||
		events[len(events)-1].AssigneeID != 0 {
		t.Fatalf("unassign event missing: %+v", events[len(events)-1])
	}
	if _, err := service.ChangeTicket(ctx, admin, ticket.ID, TicketChangeInput{
		Version: 7,
	}); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("empty change error = %v", err)
	}

	if _, err := service.ListAssignees(ctx, user); !errors.Is(err, domain.ErrTicketForbidden) {
		t.Fatalf("user list assignees error = %v", err)
	}
	assignees, err := service.ListAssignees(ctx, admin)
	if err != nil || len(assignees) != 1 || assignees[0].ID != 3 {
		t.Fatalf("assignees = %+v, %v", assignees, err)
	}
}

func TestTicketServiceReadListStatsDetailAndCleanup(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newTicketTestRepository()
	seedTicketTestUsers(repo)
	settings := newTicketTestSettings(map[string]string{TicketSettingKeyEnabled: "true"})
	service := NewTicketService(repo, ticketTestStorageService(repo, settings, nil), nil)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	user := domain.TicketActor{UserID: 1}
	admin := domain.TicketActor{UserID: 3, IsAdmin: true}

	t1 := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "API outage", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusPending, Version: 3,
		UpdatedAt: now.Add(-2 * time.Hour),
	})
	t2 := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "Billing question", Category: domain.TicketCategoryPayment,
		Status: domain.TicketStatusProcessing, Version: 1,
		UpdatedAt: now.Add(-3 * time.Hour),
	})
	t3 := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "Other API question", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusWaiting, Version: 2,
		UpdatedAt: now.Add(-time.Hour),
	})
	t4 := repo.seedTicket(domain.Ticket{
		UserID: 2, Title: "Bob API issue", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusResolved, Version: 2, AssigneeID: 3,
		UpdatedAt: now.Add(-4 * time.Hour),
	})
	t5 := repo.seedTicket(domain.Ticket{
		UserID: 2, Title: "Bob closed issue", Category: domain.TicketCategoryAccount,
		Status: domain.TicketStatusClosed, Version: 1,
		ClosedAt:  now.Add(-31 * 24 * time.Hour).Unix(),
		UpdatedAt: now.Add(-5 * time.Hour),
	})
	repo.seedRead(t1.ID, 1, 1)
	repo.seedRead(t2.ID, 1, 1)
	repo.seedRead(t3.ID, 1, 2)
	repo.seedMessage(t1.ID, domain.TicketMessage{
		SenderID: 1, SenderType: domain.TicketSenderUser,
		Content: strings.Repeat("x", 200), IdempotencyKey: "seed-1",
	})
	repo.seedMessage(t4.ID, domain.TicketMessage{
		SenderID: 2, SenderType: domain.TicketSenderUser,
		Content: "latest from bob", IdempotencyKey: "seed-4",
	})

	unreadItems, total, err := service.ListTickets(ctx, user, domain.TicketListFilter{
		UnreadOnly: true, Page: 1, PageSize: 20,
	})
	if err != nil || total != 1 || len(unreadItems) != 1 || unreadItems[0].ID != t1.ID {
		t.Fatalf("unread list = %+v, total=%d, err=%v", unreadItems, total, err)
	}
	apiItems, total, err := service.ListTickets(ctx, user, domain.TicketListFilter{
		Status: domain.TicketStatusPending, Category: domain.TicketCategoryAPI,
		Keyword: "outage", Page: 1, PageSize: 20,
	})
	if err != nil || total != 1 || len(apiItems) != 1 || apiItems[0].ID != t1.ID {
		t.Fatalf("filtered list = %+v, total=%d, err=%v", apiItems, total, err)
	}
	if apiItems[0].UserName != "" || apiItems[0].Preview != "" {
		t.Fatalf("user list leaked admin fields: %+v", apiItems[0])
	}
	pageItems, total, err := service.ListTickets(ctx, user, domain.TicketListFilter{
		Page: 1, PageSize: 1,
	})
	if err != nil || total != 3 || len(pageItems) != 1 || pageItems[0].ID != t3.ID {
		t.Fatalf("paged list = %+v, total=%d, err=%v", pageItems, total, err)
	}
	adminItems, total, err := service.ListTickets(ctx, admin, domain.TicketListFilter{
		UserID: 2, Page: 1, PageSize: 20,
	})
	if err != nil || total != 2 || len(adminItems) != 2 {
		t.Fatalf("admin user filter = %+v, total=%d, err=%v", adminItems, total, err)
	}
	if adminItems[0].UserName != "bob" || adminItems[0].AssigneeName != "admin" {
		t.Fatalf("admin list missing names: %+v", adminItems[0])
	}
	adminSearch, total, err := service.ListTickets(ctx, admin, domain.TicketListFilter{
		Keyword: "#" + formatTicketID(t1.ID), Page: 1, PageSize: 20,
	})
	if err != nil || total != 1 || len(adminSearch) != 1 || adminSearch[0].ID != t1.ID {
		t.Fatalf("admin id search = %+v, total=%d, err=%v", adminSearch, total, err)
	}
	if utf8.RuneCountInString(adminSearch[0].Preview) != domain.TicketPreviewRunes ||
		adminSearch[0].PreviewSenderType != domain.TicketSenderUser {
		t.Fatalf("admin preview = %q (%d, %q)", adminSearch[0].Preview,
			utf8.RuneCountInString(adminSearch[0].Preview), adminSearch[0].PreviewSenderType)
	}
	adminSearchByUsername, total, err := service.ListTickets(ctx, admin, domain.TicketListFilter{
		Keyword: "bob", Page: 1, PageSize: 20,
	})
	if err != nil || total != 2 || len(adminSearchByUsername) != 2 {
		t.Fatalf("admin username search = %+v, total=%d, err=%v",
			adminSearchByUsername, total, err)
	}

	statsBefore, err := service.GetTicketStats(ctx, user)
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	if statsBefore.Pending != 1 || statsBefore.Processing != 1 || statsBefore.Waiting != 1 ||
		statsBefore.All != 3 || statsBefore.Unread != 1 {
		t.Fatalf("unexpected user stats: %+v", statsBefore)
	}
	adminStats, err := service.GetTicketStats(ctx, admin)
	if err != nil || adminStats.All != 5 || adminStats.Unread != 5 ||
		adminStats.Resolved != 1 || adminStats.Closed != 1 {
		t.Fatalf("admin stats = %+v, %v", adminStats, err)
	}

	if err := service.MarkRead(ctx, user, t1.ID, 2); err != nil {
		t.Fatalf("mark read version 2 failed: %v", err)
	}
	if err := service.MarkRead(ctx, user, t1.ID, 1); err != nil {
		t.Fatalf("mark read monotonic failed: %v", err)
	}
	afterRead, err := service.GetTicket(ctx, user, t1.ID)
	if err != nil || !afterRead.Unread {
		t.Fatalf("read version regressed: %+v, %v", afterRead, err)
	}
	if err := service.MarkRead(ctx, user, t1.ID, 4); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("mark read ahead error = %v", err)
	}
	if err := service.MarkRead(ctx, user, t4.ID, 1); !errors.Is(err, domain.ErrTicketNotFound) {
		t.Fatalf("mark read other user's ticket error = %v", err)
	}
	if err := service.MarkRead(ctx, user, t1.ID, 3); err != nil {
		t.Fatalf("mark read version 3 failed: %v", err)
	}
	afterRead, _ = service.GetTicket(ctx, user, t1.ID)
	if afterRead.Unread {
		t.Fatal("ticket still unread after reading current version")
	}

	detailTicket := repo.seedTicket(domain.Ticket{
		UserID: 1, Title: "Paging", Category: domain.TicketCategoryAPI,
		Status: domain.TicketStatusProcessing, Version: 60,
		UpdatedAt: now,
	})
	messageIDs := make([]int64, 0, 56)
	for index := 0; index < 55; index++ {
		message := repo.seedMessage(detailTicket.ID, domain.TicketMessage{
			SenderID: 1, SenderType: domain.TicketSenderUser,
			Content:        "message " + formatTicketID(int64(index+1)),
			IdempotencyKey: "detail-" + formatTicketID(int64(index+1)),
		})
		messageIDs = append(messageIDs, message.ID)
	}
	note := repo.seedMessage(detailTicket.ID, domain.TicketMessage{
		SenderID: 3, SenderType: domain.TicketSenderNote,
		Content: "secret note", IdempotencyKey: "detail-note",
	})
	repo.attachments[99] = domain.TicketAttachment{
		ID: 99, TicketID: detailTicket.ID, MessageID: note.ID,
		Name: "note.png", ContentType: "image/png", Size: 10,
		ObjectKey: "tickets/note", ExpiresAt: now.Add(time.Hour),
	}
	repo.events = append(repo.events,
		domain.TicketEvent{ID: 1, TicketID: detailTicket.ID, Action: domain.TicketEventAssigned, AssigneeID: 3},
		domain.TicketEvent{ID: 2, TicketID: detailTicket.ID, Action: domain.TicketEventStatusChanged,
			FromStatus: domain.TicketStatusPending, ToStatus: domain.TicketStatusProcessing},
	)
	firstPage, err := service.GetTicketDetail(ctx, user, detailTicket.ID, 0)
	if err != nil {
		t.Fatalf("detail first page failed: %v", err)
	}
	if !firstPage.HasMore || len(firstPage.Messages) != domain.TicketDetailPageSize ||
		firstPage.Messages[0].ID != messageIDs[5] ||
		firstPage.Messages[len(firstPage.Messages)-1].ID != messageIDs[54] {
		t.Fatalf("unexpected first page: hasMore=%v len=%d",
			firstPage.HasMore, len(firstPage.Messages))
	}
	if len(firstPage.Events) != 1 || firstPage.Events[0].Action != domain.TicketEventStatusChanged {
		t.Fatalf("user events = %+v", firstPage.Events)
	}
	secondPage, err := service.GetTicketDetail(ctx, user, detailTicket.ID, messageIDs[5])
	if err != nil || secondPage.HasMore || len(secondPage.Messages) != 5 ||
		secondPage.Messages[0].ID != messageIDs[0] {
		t.Fatalf("unexpected second page: %+v, %v", secondPage, err)
	}
	adminDetail, err := service.GetTicketDetail(ctx, admin, detailTicket.ID, 0)
	if err != nil {
		t.Fatalf("admin detail failed: %v", err)
	}
	if adminDetail.Requester == nil || adminDetail.Requester.ID != 1 ||
		adminDetail.Requester.Email != "alice@example.com" {
		t.Fatalf("admin requester = %+v", adminDetail.Requester)
	}
	foundNote := false
	for _, message := range adminDetail.Messages {
		if message.SenderType == domain.TicketSenderNote {
			foundNote = true
			if len(message.Attachments) != 1 {
				t.Fatalf("admin note attachments = %+v", message.Attachments)
			}
		}
		if message.SenderName != "alice" && message.SenderType == domain.TicketSenderUser {
			t.Fatalf("admin sender name = %q", message.SenderName)
		}
	}
	if !foundNote || len(adminDetail.Events) != 2 {
		t.Fatalf("admin detail missing note/events: %+v", adminDetail)
	}
	if _, _, err := service.ReadAttachment(ctx, user, detailTicket.ID, 99); !errors.Is(err, domain.ErrTicketNotFound) {
		t.Fatalf("user read note attachment error = %v", err)
	}

	if _, err := service.CleanupClosedTickets(ctx, user, 30); !errors.Is(err, domain.ErrTicketForbidden) {
		t.Fatalf("user cleanup error = %v", err)
	}
	if _, err := service.CleanupClosedTickets(ctx, admin, 29); !errors.Is(err, domain.ErrTicketCleanupDaysInvalid) {
		t.Fatalf("cleanup min days error = %v", err)
	}
	if _, err := service.CleanupClosedTickets(ctx, admin, 3651); !errors.Is(err, domain.ErrTicketCleanupDaysInvalid) {
		t.Fatalf("cleanup max days error = %v", err)
	}
	deleted, err := service.CleanupClosedTickets(ctx, admin, 30)
	if err != nil || deleted != 1 {
		t.Fatalf("cleanup closed = %d, %v", deleted, err)
	}
	if _, ok := repo.ticketSnapshot(t5.ID); ok {
		t.Fatal("old closed ticket was not deleted")
	}
	if _, ok := repo.ticketSnapshot(t4.ID); !ok {
		t.Fatal("resolved ticket was deleted")
	}
}

func TestTicketServiceScreenshotsNotesAndNotifications(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newTicketTestRepository()
	seedTicketTestUsers(repo)
	now := time.Date(2026, 12, 16, 13, 0, 0, 0, time.UTC)
	config := ticketTestReadyConfig()
	backend := newTicketTestStorageBackend()
	backend.config = config
	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyEnabled:       "true",
		TicketSettingKeyNotifyEmails:  "ops@example.com;second@example.com",
		TicketSettingKeyStorageConfig: ticketTestConfigJSON(t, config),
	})
	storageService := NewTicketStorageService(repo, settings, backend)
	storageService.now = func() time.Time { return now }
	emailSender := &ticketTestEmailSender{}
	notifier := NewTicketNotifier(settings, emailSender)
	notifier.async = func(run func()) { run() }
	service := NewTicketService(repo, storageService, notifier)
	service.now = func() time.Time { return now }
	user := domain.TicketActor{UserID: 1}
	admin := domain.TicketActor{UserID: 3, IsAdmin: true}

	png := append([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, []byte("png-body")...)
	input := TicketCreateInput{
		Title:      "Image ticket",
		Category:   domain.TicketCategoryOther,
		Content:    "attached screenshot",
		RequestKey: "image-create",
		Screenshots: []TicketScreenshotInput{{
			Name: "screen.png",
			Data: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		}},
	}
	created, err := service.CreateTicket(ctx, user, input)
	if err != nil {
		t.Fatalf("create ticket with screenshot failed: %v", err)
	}
	if repo.objectCount() != 1 {
		t.Fatalf("journal count = %d", repo.objectCount())
	}
	detail, err := service.GetTicketDetail(ctx, user, created.ID, 0)
	if err != nil || len(detail.Messages) != 1 || len(detail.Messages[0].Attachments) != 1 {
		t.Fatalf("detail attachments = %+v, %v", detail, err)
	}
	attachment := detail.Messages[0].Attachments[0]
	if attachment.Size != int64(len(png)) || attachment.ObjectKey == "" {
		t.Fatalf("unexpected attachment: %+v", attachment)
	}
	if _, ok := backend.objects[attachment.ObjectKey]; !ok {
		t.Fatal("screenshot bytes were not uploaded")
	}
	_, data, err := service.ReadAttachment(ctx, user, created.ID, attachment.ID)
	if err != nil || string(data) != string(png) {
		t.Fatalf("read attachment = %d bytes, %v", len(data), err)
	}
	inputs := emailSender.snapshot()
	if len(inputs) != 2 || inputs[0].Variables["kind"] != "New ticket" {
		t.Fatalf("create notifications = %+v", inputs)
	}

	if _, err := service.CreateTicket(ctx, user, input); err != nil {
		t.Fatalf("idempotent image replay failed: %v", err)
	}
	if repo.objectCount() != 1 || len(emailSender.snapshot()) != 2 {
		t.Fatal("idempotent replay duplicated upload or notification")
	}

	noteResult, err := service.AddTicketNote(ctx, admin, created.ID, TicketReplyInput{
		Content:    "internal screenshot",
		RequestKey: "image-note",
		Screenshots: []TicketScreenshotInput{{
			Name: "internal.png",
			Data: base64.StdEncoding.EncodeToString(png),
		}},
	})
	if err != nil {
		t.Fatalf("add note with screenshot failed: %v", err)
	}
	if noteResult.Ticket.Version != created.Version || repo.objectCount() != 2 {
		t.Fatalf("note changed version or missing journal: %+v", noteResult.Ticket)
	}
	adminDetail, err := service.GetTicketDetail(ctx, admin, created.ID, 0)
	if err != nil {
		t.Fatalf("admin detail failed: %v", err)
	}
	var noteAttachmentID int64
	for _, message := range adminDetail.Messages {
		if message.SenderType == domain.TicketSenderNote && len(message.Attachments) == 1 {
			noteAttachmentID = message.Attachments[0].ID
		}
	}
	if noteAttachmentID == 0 {
		t.Fatal("admin note attachment not stored")
	}
	if _, err := service.GetTicketAttachment(ctx, user, created.ID, noteAttachmentID); !errors.Is(err, domain.ErrTicketNotFound) {
		t.Fatalf("user accessed note attachment: %v", err)
	}
	if _, _, err := service.ReadAttachment(ctx, admin, created.ID, noteAttachmentID); err != nil {
		t.Fatalf("admin note attachment read failed: %v", err)
	}

	replyResult, err := service.ReplyTicket(ctx, user, created.ID, TicketReplyInput{
		Content: "user follow up", RequestKey: "user-follow-up",
	})
	if err != nil || replyResult.Ticket.Version != 2 {
		t.Fatalf("user reply failed: %+v, %v", replyResult, err)
	}
	if got := len(emailSender.snapshot()); got != 4 {
		t.Fatalf("user reply notification count = %d", got)
	}
	if _, err := service.ReplyTicket(ctx, admin, created.ID, TicketReplyInput{
		Content: "admin follow up", RequestKey: "admin-follow-up",
	}); err != nil {
		t.Fatalf("admin reply failed: %v", err)
	}
	if got := len(emailSender.snapshot()); got != 4 {
		t.Fatalf("admin reply sent user notification, count = %d", got)
	}

	storageService.now = func() time.Time { return now.Add(time.Duration(config.RetentionDays+1) * 24 * time.Hour) }
	if _, _, err := service.ReadAttachment(ctx, user, created.ID, attachment.ID); !errors.Is(err, domain.ErrTicketImageExpired) {
		t.Fatalf("expired attachment error = %v", err)
	}
}

func formatTicketID(id int64) string {
	if id == 0 {
		return "0"
	}
	digits := make([]byte, 0, 20)
	for id > 0 {
		digits = append(digits, byte('0'+id%10))
		id /= 10
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}
