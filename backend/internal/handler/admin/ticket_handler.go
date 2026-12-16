package admin

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	adminTicketMaxJSONBodyBytes    = 25 << 20
	adminTicketMaxSmallBodyBytes   = 64 << 10
	adminTicketDefaultListPageSize = 20
	adminTicketMaxListPageSize     = 100
)

var errAdminTicketRequired = infraerrors.Forbidden(
	"ADMIN_ACCESS_REQUIRED",
	"admin access required",
)

type TicketHandler struct {
	ticketService  *service.TicketService
	storageService *service.TicketStorageService
}

func NewTicketHandler(
	ticketService *service.TicketService,
	storageService *service.TicketStorageService,
) *TicketHandler {
	return &TicketHandler{
		ticketService:  ticketService,
		storageService: storageService,
	}
}

func (h *TicketHandler) List(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	page, pageSize := parseAdminTicketPagination(c)
	filter := domain.TicketListFilter{
		Status:     strings.TrimSpace(c.Query("status")),
		Category:   strings.TrimSpace(c.Query("category")),
		Keyword:    strings.TrimSpace(c.Query("keyword")),
		UnreadOnly: parseAdminTicketBool(c.Query("unread")) || parseAdminTicketBool(c.Query("unread_only")),
		Page:       page,
		PageSize:   pageSize,
	}
	if rawUserID := strings.TrimSpace(c.Query("user_id")); rawUserID != "" {
		userID, err := strconv.ParseInt(rawUserID, 10, 64)
		if err != nil || userID <= 0 {
			response.ErrorFrom(c, domain.ErrTicketInvalid)
			return
		}
		filter.UserID = userID
	}
	items, total, err := h.ticketService.ListTickets(c.Request.Context(), actor, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, dto.TicketsFromDomain(items), total, page, pageSize)
}

func (h *TicketHandler) Stats(c *gin.Context) {
	actor, ok := adminTicketActor(c)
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
	actor, ok := adminTicketActor(c)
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

func (h *TicketHandler) Get(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	beforeID, ok := parseAdminTicketBefore(c)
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
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	attachmentID, ok := parseAdminTicketAttachmentID(c)
	if !ok {
		return
	}
	attach, data, err := h.ticketService.ReadAttachment(
		c.Request.Context(),
		actor,
		ticketID,
		attachmentID,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	contentType := attach.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": attach.Name})
	if disposition == "" {
		disposition = "attachment"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", disposition)
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, contentType, data)
}

func (h *TicketHandler) Reply(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.ReplyTicketRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxJSONBodyBytes) {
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
	response.Success(c, adminTicketReplyResponse(result))
}

func (h *TicketHandler) AddNote(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.ReplyTicketRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxJSONBodyBytes) {
		return
	}
	if strings.TrimSpace(request.RequestKey) == "" {
		request.RequestKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	}
	result, err := h.ticketService.AddTicketNote(
		c.Request.Context(),
		actor,
		ticketID,
		dto.TicketReplyInputFromDTO(request),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, adminTicketReplyResponse(result))
}

func (h *TicketHandler) MarkRead(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.MarkTicketReadRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxSmallBodyBytes) {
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
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	ticketID, ok := parseAdminTicketID(c, "id", domain.ErrTicketNotFound)
	if !ok {
		return
	}
	var request dto.ChangeTicketRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxSmallBodyBytes) {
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

func (h *TicketHandler) ListAssignees(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	items, err := h.ticketService.ListAssignees(c.Request.Context(), actor)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.TicketAssignee, 0, len(items))
	for i := range items {
		out = append(out, dto.TicketAssigneeFromDomain(items[i]))
	}
	response.Success(c, out)
}

func (h *TicketHandler) Cleanup(c *gin.Context) {
	actor, ok := adminTicketActor(c)
	if !ok {
		return
	}
	var request dto.TicketCleanupRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxSmallBodyBytes) {
		return
	}
	deleted, err := h.ticketService.CleanupClosedTickets(
		c.Request.Context(),
		actor,
		request.Days,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": deleted})
}

func (h *TicketHandler) GetStorage(c *gin.Context) {
	if _, ok := adminTicketActor(c); !ok {
		return
	}
	view, err := h.storageService.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.TicketStorageSettingsFromService(view))
}

func (h *TicketHandler) UpdateStorage(c *gin.Context) {
	if _, ok := adminTicketActor(c); !ok {
		return
	}
	var request dto.UpdateTicketStorageRequest
	if !adminBindTicketJSON(c, &request, adminTicketMaxSmallBodyBytes) {
		return
	}
	view, err := h.storageService.UpdateSettings(
		c.Request.Context(),
		dto.TicketStorageUpdateFromDTO(request),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.TicketStorageSettingsFromService(view))
}

func adminTicketActor(c *gin.Context) (domain.TicketActor, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not found in context")
		return domain.TicketActor{}, false
	}
	role, ok := middleware2.GetUserRoleFromContext(c)
	if !ok || role != domain.RoleAdmin {
		response.ErrorFrom(c, errAdminTicketRequired)
		return domain.TicketActor{}, false
	}
	return domain.TicketActor{UserID: subject.UserID, IsAdmin: true}, true
}

func parseAdminTicketID(c *gin.Context, name string, notFound error) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		response.ErrorFrom(c, notFound)
		return 0, false
	}
	return value, true
}

func parseAdminTicketAttachmentID(c *gin.Context) (int64, bool) {
	raw := c.Param("attachment_id")
	if raw == "" {
		raw = c.Param("attachment")
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		response.ErrorFrom(c, domain.ErrTicketNotFound)
		return 0, false
	}
	return value, true
}

func parseAdminTicketBefore(c *gin.Context) (int64, bool) {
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

func parseAdminTicketPagination(c *gin.Context) (int, int) {
	page := 1
	rawPage := strings.TrimSpace(c.Query("page"))
	if rawPage == "" {
		rawPage = strings.TrimSpace(c.Query("p"))
	}
	if parsed, err := strconv.Atoi(rawPage); err == nil && parsed > 0 {
		page = parsed
	}
	pageSize := adminTicketDefaultListPageSize
	rawSize := strings.TrimSpace(c.Query("page_size"))
	if rawSize == "" {
		rawSize = strings.TrimSpace(c.Query("limit"))
	}
	if parsed, err := strconv.Atoi(rawSize); err == nil && parsed > 0 {
		pageSize = parsed
	}
	if pageSize > adminTicketMaxListPageSize {
		pageSize = adminTicketMaxListPageSize
	}
	return page, pageSize
}

func parseAdminTicketBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func adminBindTicketJSON(c *gin.Context, target any, maxBytes int64) bool {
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
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		response.ErrorFrom(c, domain.ErrTicketInvalid)
		return false
	}
	return true
}

func adminTicketReplyResponse(result *service.TicketReplyResult) gin.H {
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
