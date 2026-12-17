package admin

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	refundIdempotencyScopeCashPaymentOrder = "admin.finance.refunds.cash.payment_order"
	refundIdempotencyScopeCashManualCredit = "admin.finance.refunds.cash.manual_credit"
	refundAuditActionCashPaymentOrder      = "admin.finance.refunds.cash.payment_order"
	refundAuditActionCashManualCredit      = "admin.finance.refunds.cash.manual_credit"
)

type RefundCenterHandler struct {
	refundService *service.RefundCenterService
}

type CashRefundRequest struct {
	Reason                  string `json:"reason"`
	ExternalRefundCompleted bool   `json:"external_refund_completed"`
}

type refundIdempotencyPayload struct {
	SourceType              string `json:"source_type"`
	SourceID                int64  `json:"source_id"`
	Reason                  string `json:"reason"`
	ExternalRefundCompleted bool   `json:"external_refund_completed"`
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

func (h *RefundCenterHandler) GetRefundSource(c *gin.Context) {
	sourceType, ok := parseRefundSourceType(c)
	if !ok {
		return
	}
	sourceID, ok := parseRefundSourceID(c, "source_id")
	if !ok {
		return
	}
	if h == nil || h.refundService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	source, err := h.refundService.GetSource(c.Request.Context(), sourceType, sourceID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.RefundSourceDetailFromDomain(source))
}

func (h *RefundCenterHandler) CashRefundPaymentOrder(c *gin.Context) {
	middleware.SetAuditAction(c, refundAuditActionCashPaymentOrder)
	h.cashRefundPaymentOrder(c)
}

func (h *RefundCenterHandler) cashRefundPaymentOrder(c *gin.Context) {
	orderID, ok := parseRefundSourceID(c, "id")
	if !ok {
		return
	}
	if _, ok := requireFinanceIdempotencyKey(c); !ok {
		return
	}
	request, input, ok := bindCashRefundRequest(c)
	if !ok {
		return
	}
	operatorID := getAdminIDFromContext(c)
	if operatorID <= 0 {
		response.ErrorFrom(c, unauthorizedFinanceAdmin())
		return
	}
	if h == nil || h.refundService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	payload := refundIdempotencyPayload{
		SourceType:              domain.RefundSourceTypePaymentOrder,
		SourceID:                orderID,
		Reason:                  input.Reason,
		ExternalRefundCompleted: request.ExternalRefundCompleted,
	}
	executeFinanceIdempotentJSON[dto.RefundRecord](
		c,
		refundIdempotencyScopeCashPaymentOrder,
		payload,
		func(ctx context.Context) (any, error) {
			record, err := h.refundService.CashRefundPaymentOrder(ctx, operatorID, orderID, request)
			if err != nil {
				return nil, err
			}
			return dto.RefundRecordFromDomain(record), nil
		},
	)
}

func (h *RefundCenterHandler) CashRefundManualCredit(c *gin.Context) {
	middleware.SetAuditAction(c, refundAuditActionCashManualCredit)
	creditID, ok := parseRefundSourceID(c, "id")
	if !ok {
		return
	}
	if _, ok := requireFinanceIdempotencyKey(c); !ok {
		return
	}
	request, input, ok := bindCashRefundRequest(c)
	if !ok {
		return
	}
	operatorID := getAdminIDFromContext(c)
	if operatorID <= 0 {
		response.ErrorFrom(c, unauthorizedFinanceAdmin())
		return
	}
	if h == nil || h.refundService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	payload := refundIdempotencyPayload{
		SourceType:              domain.RefundSourceTypeManualCredit,
		SourceID:                creditID,
		Reason:                  input.Reason,
		ExternalRefundCompleted: request.ExternalRefundCompleted,
	}
	executeFinanceIdempotentJSON[dto.RefundRecord](
		c,
		refundIdempotencyScopeCashManualCredit,
		payload,
		func(ctx context.Context) (any, error) {
			record, err := h.refundService.CashRefundManualCredit(ctx, operatorID, creditID, request)
			if err != nil {
				return nil, err
			}
			return dto.RefundRecordFromDomain(record), nil
		},
	)
}

func bindCashRefundRequest(c *gin.Context) (domain.CashRefundRequest, domain.CashRefundInput, bool) {
	var request CashRefundRequest
	if !bindFinanceJSON(c, &request) {
		return domain.CashRefundRequest{}, domain.CashRefundInput{}, false
	}
	domainRequest := domain.CashRefundRequest{
		Reason:                  request.Reason,
		ExternalRefundCompleted: request.ExternalRefundCompleted,
	}
	input, err := domain.ParseCashRefundRequest(domainRequest)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.CashRefundRequest{}, domain.CashRefundInput{}, false
	}
	domainRequest.Reason = input.Reason
	return domainRequest, input, true
}

func parseRefundSourceType(c *gin.Context) (string, bool) {
	sourceType := strings.TrimSpace(c.Param("source_type"))
	if err := domain.ValidateRefundSourceType(sourceType); err != nil {
		response.ErrorFrom(c, err)
		return "", false
	}
	return sourceType, true
}

func parseRefundSourceID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param(param)), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, domain.ErrRefundSourceIDInvalid)
		return 0, false
	}
	return id, true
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
