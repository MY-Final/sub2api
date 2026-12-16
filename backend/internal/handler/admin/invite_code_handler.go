package admin

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const adminInviteCodeMaxBodyBytes = 1 << 20

type InviteCodeHandler struct {
	inviteCodeService *service.InviteCodeService
}

func NewInviteCodeHandler(inviteCodeService *service.InviteCodeService) *InviteCodeHandler {
	return &InviteCodeHandler{
		inviteCodeService: inviteCodeService,
	}
}

func (h *InviteCodeHandler) List(c *gin.Context) {
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	page, pageSize := response.ParsePagination(c)
	filter, ok := parseAdminInviteCodeListFilter(c)
	if !ok {
		return
	}
	items, result, summary, err := h.inviteCodeService.List(
		c.Request.Context(),
		filter,
		pagination.PaginationParams{Page: page, PageSize: pageSize},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	total := int64(0)
	pages := 1
	if result != nil {
		total = result.Total
		pages = result.Pages
	}
	response.Success(c, dto.InviteCodeList{
		Items:    dto.InviteCodesFromDomain(items),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
		Summary:  dto.InviteCodeSummaryFromDomain(summary),
	})
}

func (h *InviteCodeHandler) Create(c *gin.Context) {
	middleware2.SetAuditAction(c, "admin.invite_codes.create")
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not found in context")
		return
	}
	req, fields, ok := bindAdminInviteCodeJSON[dto.CreateInviteCodeRequest](c)
	if !ok {
		return
	}
	if _, exists := fields["claimed_count"]; exists {
		response.ErrorFrom(c, domain.ErrInviteCodeClaimedCountReadOnly)
		return
	}
	input, err := req.ToDomainInput()
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	created, err := h.inviteCodeService.Create(c.Request.Context(), input, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware2.SetAuditExtra(c, map[string]any{
		"invite_code_id": created.ID,
		"enabled":        created.Enabled,
		"changed_fields": "created",
	})
	response.Success(c, dto.InviteCodeFromDomain(created))
}

func (h *InviteCodeHandler) GetByID(c *gin.Context) {
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	id, ok := parseAdminInviteCodeID(c)
	if !ok {
		return
	}
	item, err := h.inviteCodeService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.InviteCodeFromDomain(item))
}

func (h *InviteCodeHandler) Update(c *gin.Context) {
	middleware2.SetAuditAction(c, "admin.invite_codes.update")
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	id, ok := parseAdminInviteCodeID(c)
	if !ok {
		return
	}
	req, fields, ok := bindAdminInviteCodeJSON[dto.UpdateInviteCodeRequest](c)
	if !ok {
		return
	}
	_, claimedCountProvided := fields["claimed_count"]
	_, codeProvided := fields["code"]
	if claimedCountProvided {
		response.ErrorFrom(c, domain.ErrInviteCodeClaimedCountReadOnly)
		return
	}
	input, err := req.ToDomainInput(codeProvided, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	before, err := h.inviteCodeService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	updated, err := h.inviteCodeService.Update(c.Request.Context(), id, input)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	changed := changedInviteCodeFields(before, updated)
	if changed == "" {
		changed = "none"
	}
	middleware2.SetAuditExtra(c, map[string]any{
		"invite_code_id": updated.ID,
		"enabled":        updated.Enabled,
		"changed_fields": changed,
	})
	response.Success(c, dto.InviteCodeFromDomain(updated))
}

func (h *InviteCodeHandler) Delete(c *gin.Context) {
	middleware2.SetAuditAction(c, "admin.invite_codes.delete")
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	id, ok := parseAdminInviteCodeID(c)
	if !ok {
		return
	}
	if err := h.inviteCodeService.Delete(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware2.SetAuditExtra(c, map[string]any{
		"invite_code_id": id,
		"changed_fields": "deleted",
	})
	response.Success(c, gin.H{"id": id})
}

func (h *InviteCodeHandler) ListClaims(c *gin.Context) {
	if h == nil || h.inviteCodeService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	id, ok := parseAdminInviteCodeID(c)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, result, err := h.inviteCodeService.ListClaims(
		c.Request.Context(),
		id,
		pagination.PaginationParams{Page: page, PageSize: pageSize},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	total := int64(0)
	if result != nil {
		total = result.Total
	}
	response.Paginated(c, dto.InviteCodeClaimsFromDomain(items), total, page, pageSize)
}

func parseAdminInviteCodeID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return 0, false
	}
	return id, true
}

func bindAdminInviteCodeJSON[T any](c *gin.Context) (T, map[string]json.RawMessage, bool) {
	var zero T
	if c.Request == nil || c.Request.Body == nil {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return zero, nil, false
	}
	body := http.MaxBytesReader(c.Writer, c.Request.Body, adminInviteCodeMaxBodyBytes)
	raw, err := io.ReadAll(body)
	if err != nil {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return zero, nil, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return zero, nil, false
	}
	var request T
	if err := json.Unmarshal(raw, &request); err != nil {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return zero, nil, false
	}
	return request, fields, true
}

func parseAdminInviteCodeListFilter(c *gin.Context) (domain.InviteCodeListFilter, bool) {
	filter := domain.InviteCodeListFilter{
		Keyword:     strings.TrimSpace(c.Query("keyword")),
		CampaignTag: strings.TrimSpace(c.Query("campaign_tag")),
	}
	if raw := strings.TrimSpace(c.Query("enabled")); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
			return domain.InviteCodeListFilter{}, false
		}
		filter.Enabled = &value
	}
	location := timezone.Location()
	if rawLocation := strings.TrimSpace(c.Query("timezone")); rawLocation != "" {
		parsed, err := time.LoadLocation(rawLocation)
		if err != nil {
			response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
			return domain.InviteCodeListFilter{}, false
		}
		location = parsed
	}
	from, err := parseAdminInviteCodeQueryTime(c.Query("start_at"), location, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.InviteCodeListFilter{}, false
	}
	to, err := parseAdminInviteCodeQueryTime(c.Query("end_at"), location, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.InviteCodeListFilter{}, false
	}
	if from != nil && to != nil && from.After(*to) {
		response.ErrorFrom(c, domain.ErrInviteCodeInvalid)
		return domain.InviteCodeListFilter{}, false
	}
	filter.CreatedFrom = from
	filter.CreatedTo = to
	return filter, true
}

func parseAdminInviteCodeQueryTime(
	raw string,
	location *time.Location,
	endOfDay bool,
) (*time.Time, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if parsed, err := time.Parse(layout, text); err == nil {
			value := parsed.UTC()
			return &value, nil
		}
	}
	if parsed, err := time.ParseInLocation("2006-01-02", text, location); err == nil {
		if endOfDay {
			parsed = parsed.AddDate(0, 0, 1).Add(-time.Nanosecond)
		}
		value := parsed.UTC()
		return &value, nil
	}
	return nil, domain.ErrInviteCodeInvalid
}

func changedInviteCodeFields(before, after *domain.InviteCode) string {
	if before == nil || after == nil {
		return ""
	}
	fields := make([]string, 0, 10)
	if before.Name != after.Name {
		fields = append(fields, "name")
	}
	if before.CampaignTag != after.CampaignTag {
		fields = append(fields, "campaign_tag")
	}
	if before.Remark != after.Remark {
		fields = append(fields, "remark")
	}
	if before.Enabled != after.Enabled {
		fields = append(fields, "enabled")
	}
	if before.MaxClaims != after.MaxClaims {
		fields = append(fields, "max_claims")
	}
	if !inviteCodeTimeEqual(before.StartsAt, after.StartsAt) {
		fields = append(fields, "starts_at")
	}
	if !inviteCodeTimeEqual(before.EndsAt, after.EndsAt) {
		fields = append(fields, "ends_at")
	}
	if !before.InviteeBonusReward.Equal(after.InviteeBonusReward) {
		fields = append(fields, "invitee_bonus_reward")
	}
	if !before.InviterBonusReward.Equal(after.InviterBonusReward) {
		fields = append(fields, "inviter_bonus_reward")
	}
	if !inviteCodeInt64PointerEqual(before.InviterUserID, after.InviterUserID) {
		fields = append(fields, "inviter_user_id")
	}
	return strings.Join(fields, ",")
}

func inviteCodeTimeEqual(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func inviteCodeInt64PointerEqual(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
