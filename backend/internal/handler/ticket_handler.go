package handler

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	maxTicketJSONBodyBytes    = 25 << 20
	maxTicketSmallBodyBytes   = 64 << 10
	defaultTicketListPageSize = 20
	maxTicketListPageSize     = 100
)

type TicketHandler struct {
	ticketService *service.TicketService
}

func NewTicketHandler(ticketService *service.TicketService) *TicketHandler {
	return &TicketHandler{ticketService: ticketService}
}

func (h *TicketHandler) List(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	page, pageSize := parseTicketPagination(c)
	filter := domain.TicketListFilter{
		Status:     strings.TrimSpace(c.Query("status")),
		Category:   strings.TrimSpace(c.Query("category")),
		Keyword:    strings.TrimSpace(c.Query("keyword")),
		UnreadOnly: parseTicketBool(c.Query("unread")) || parseTicketBool(c.Query("unread_only")),
		Page:       page,
		PageSize:   pageSize,
	}
	items, total, err := h.ticketService.ListTickets(c.Request.Context(), actor, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, dto.TicketsFromDomain(items), total, page, pageSize)
}

func (h *TicketHandler) Stats(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	stats, err := h.ticketService.GetTicketStats(c.Request.Context(), actor)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.TicketStatsFromDomain(stats))
}

func (h *TicketHandler) Unread(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	count, err := h.ticketService.GetUnreadCount(c.Request.Context(), actor)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"count": count})
}

func (h *TicketHandler) Create(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	var request dto.CreateTicketRequest
	if !bindTicketJSON(c, &request, maxTicketJSONBodyBytes) {
		return
	}
	if strings.TrimSpace(request.RequestKey) == "" {
		request.RequestKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	}
	ticket, err := h.ticketService.CreateTicket(
		c.Request.Context(),
		actor,
		dto.TicketCreateInputFromDTO(request),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"id": ticket.ID})
}

func (h *TicketHandler) Get(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseTicketIDParam(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	beforeID, ok := parseTicketBeforeQuery(c)
	if !ok {
		return
	}
	detail, err := h.ticketService.GetTicketDetail(
		c.Request.Context(),
		actor,
		ticketID,
		beforeID,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.TicketDetailFromDomain(detail))
}

func (h *TicketHandler) GetAttachment(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseTicketIDParam(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	attachmentParam := c.Param("attachment_id")
	if attachmentParam == "" {
		attachmentParam = c.Param("attachment")
	}
	attachmentID, err := strconv.ParseInt(attachmentParam, 10, 64)
	if err != nil || attachmentID <= 0 {
		response.ErrorFrom(c, domain.ErrTicketNotFound)
		return
	}
	writeTicketAttachment(c, h.ticketService, actor, ticketID, attachmentID)
}

func (h *TicketHandler) Reply(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseTicketIDParam(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.ReplyTicketRequest
	if !bindTicketJSON(c, &request, maxTicketJSONBodyBytes) {
		return
	}
	if strings.TrimSpace(request.RequestKey) == "" {
		request.RequestKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	}
	result, err := h.ticketService.ReplyTicket(
		c.Request.Context(),
		actor,
		ticketID,
		dto.TicketReplyInputFromDTO(request),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, ticketReplyResponse(result))
}

func (h *TicketHandler) MarkRead(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseTicketIDParam(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.MarkTicketReadRequest
	if !bindTicketJSON(c, &request, maxTicketSmallBodyBytes) {
		return
	}
	if err := h.ticketService.MarkRead(
		c.Request.Context(),
		actor,
		ticketID,
		request.Version,
	); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}

func (h *TicketHandler) Change(c *gin.Context) {
	actor, ok := ticketUserActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseTicketIDParam(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.ChangeTicketRequest
	if !bindTicketJSON(c, &request, maxTicketSmallBodyBytes) {
		return
	}
	updated, err := h.ticketService.ChangeTicket(
		c.Request.Context(),
		actor,
		ticketID,
		service.TicketChangeInput{
			Status:     request.Status,
			AssigneeID: request.AssigneeID,
			Version:    request.Version,
		},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.TicketFromDomain(updated))
}

func ticketUserActor(c *gin.Context) (domain.TicketActor, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not found in context")
		return domain.TicketActor{}, false
	}
	return domain.TicketActor{UserID: subject.UserID}, true
}

func parseTicketIDParam(
	c *gin.Context,
	name string,
	notFound error,
) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		response.ErrorFrom(c, notFound)
		return 0, false
	}
	return value, true
}

func parseTicketBeforeQuery(c *gin.Context) (int64, bool) {
	raw := strings.TrimSpace(c.Query("before"))
	if raw == "" {
		return 0, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		response.ErrorFrom(c, domain.ErrTicketInvalid)
		return 0, false
	}
	return value, true
}

func parseTicketBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

func parseTicketPagination(c *gin.Context) (int, int) {
	page := 1
	rawPage := strings.TrimSpace(c.Query("page"))
	if rawPage == "" {
		rawPage = strings.TrimSpace(c.Query("p"))
	}
	if parsed, err := strconv.Atoi(rawPage); err == nil && parsed > 0 {
		page = parsed
	}
	pageSize := defaultTicketListPageSize
	rawSize := strings.TrimSpace(c.Query("page_size"))
	if rawSize == "" {
		rawSize = strings.TrimSpace(c.Query("limit"))
	}
	if parsed, err := strconv.Atoi(rawSize); err == nil && parsed > 0 {
		pageSize = parsed
	}
	if pageSize > maxTicketListPageSize {
		pageSize = maxTicketListPageSize
	}
	return page, pageSize
}

func bindTicketJSON(c *gin.Context, target any, maxBytes int64) bool {
	if c.Request == nil || c.Request.Body == nil {
		response.ErrorFrom(c, domain.ErrTicketInvalid)
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(target); err != nil {
		response.ErrorFrom(c, domain.ErrTicketInvalid)
		return false
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		response.ErrorFrom(c, domain.ErrTicketInvalid)
		return false
	}
	return true
}

func ticketReplyResponse(result *service.TicketReplyResult) gin.H {
	data := gin.H{}
	if result == nil {
		return data
	}
	if result.Message != nil {
		data["id"] = result.Message.ID
	}
	if result.Ticket != nil {
		data["ticket_version"] = result.Ticket.Version
		data["ticket_status"] = result.Ticket.Status
	}
	return data
}

func writeTicketAttachment(
	c *gin.Context,
	ticketService *service.TicketService,
	actor domain.TicketActor,
	ticketID int64,
	attachmentID int64,
) {
	attachment, data, err := ticketService.ReadAttachment(
		c.Request.Context(),
		actor,
		ticketID,
		attachmentID,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": attachment.Name},
	)
	if disposition == "" {
		disposition = "attachment"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", disposition)
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, contentType, data)
}
