package admin

import (
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type RefundCenterHandler struct {
	refundService *service.RefundCenterService
}

func NewRefundCenterHandler(refundService *service.RefundCenterService) *RefundCenterHandler {
	return &RefundCenterHandler{refundService: refundService}
}

func (h *RefundCenterHandler) ListRefundQueue(c *gin.Context) {
	filter, ok := parseRefundQueueFilter(c)
	if !ok {
		return
	}
	if h == nil || h.refundService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	page, err := h.refundService.ListQueue(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.RefundQueueListFromDomain(page))
}

func parseRefundQueueFilter(c *gin.Context) (domain.RefundQueueFilter, bool) {
	filter := domain.RefundQueueFilter{
		Page:     domain.RefundDefaultPage,
		PageSize: domain.RefundDefaultPageSize,
	}
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			response.ErrorFrom(c, domain.ErrRefundPageInvalid)
			return domain.RefundQueueFilter{}, false
		}
		filter.Page = page
	}
	if raw := strings.TrimSpace(c.Query("page_size")); raw != "" {
		pageSize, err := strconv.Atoi(raw)
		if err != nil || pageSize < 1 || pageSize > domain.RefundMaxPageSize {
			response.ErrorFrom(c, domain.ErrRefundPageSizeInvalid)
			return domain.RefundQueueFilter{}, false
		}
		filter.PageSize = pageSize
	}
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		userID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || userID <= 0 {
			response.ErrorFrom(c, domain.ErrRefundUserIDInvalid)
			return domain.RefundQueueFilter{}, false
		}
		filter.UserID = &userID
	}
	filter.SourceType = strings.TrimSpace(c.Query("source_type"))
	filter.Status = strings.TrimSpace(c.Query("status"))
	filter.Keyword = c.Query("keyword")

	location := timezone.Location()
	if raw := strings.TrimSpace(c.Query("timezone")); raw != "" {
		parsed, err := time.LoadLocation(raw)
		if err != nil {
			response.ErrorFrom(c, domain.ErrFinanceTimezoneInvalid)
			return domain.RefundQueueFilter{}, false
		}
		location = parsed
	}
	startAt, err := parseFinanceQueryTime(c.Query("start_at"), location, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.RefundQueueFilter{}, false
	}
	endAt, err := parseFinanceQueryTime(c.Query("end_at"), location, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.RefundQueueFilter{}, false
	}
	filter.StartAt = startAt
	filter.EndAt = endAt
	normalized, err := domain.ValidateRefundQueueFilter(filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.RefundQueueFilter{}, false
	}
	return normalized, true
}
