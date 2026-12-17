package admin

import (
	"context"
	"encoding/json"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	financeIdempotencyScopeCreate        = "admin.finance.manual_credits.create"
	financeIdempotencyScopeReverse       = "admin.finance.manual_credits.reverse"
	financeIdempotencyWaitLimit          = 5 * time.Second
	financeIdempotencyPollInterval       = 25 * time.Millisecond
	financeAuditActionCreate             = "admin.finance.manual_credits.create"
	financeAuditActionReverse            = "admin.finance.manual_credits.reverse"
	financeAuditActionExport             = "admin.finance.manual_credits.export"
	financeCreditIDInvalidReason         = "FINANCE_CREDIT_ID_INVALID"
	financeRequestBodyInvalidReason      = "FINANCE_REQUEST_INVALID"
	financeServiceUnavailableReason      = "FINANCE_SERVICE_UNAVAILABLE"
	financeServiceUnavailableMessage     = "finance service unavailable"
	financeRequestBodyInvalidMessageBase = "invalid request body"
)

var errFinanceHandlerUnavailable = infraerrors.InternalServer(
	financeServiceUnavailableReason,
	financeServiceUnavailableMessage,
)

type CreateManualCreditRequest struct {
	UserID      int64  `json:"user_id"`
	PaidAmount  string `json:"paid_amount"`
	BonusAmount string `json:"bonus_amount"`
	Reason      string `json:"reason"`
	Reference   string `json:"reference"`
	Remark      string `json:"remark"`
}

type ReverseManualCreditRequest struct {
	Reason string `json:"reason"`
}

type financeIdempotencyCreatePayload struct {
	UserID      int64  `json:"user_id"`
	PaidAmount  string `json:"paid_amount"`
	BonusAmount string `json:"bonus_amount"`
	Reason      string `json:"reason"`
	Reference   string `json:"reference"`
	Remark      string `json:"remark"`
}

type financeIdempotencyReversePayload struct {
	ManualCreditID int64  `json:"manual_credit_id"`
	Reason         string `json:"reason"`
}

type FinanceHandler struct {
	financeService *service.FinanceService
}

func NewFinanceHandler(financeService *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{financeService: financeService}
}

func (h *FinanceHandler) CreateManualCredit(c *gin.Context) {
	middleware.SetAuditAction(c, financeAuditActionCreate)

	key, ok := requireFinanceIdempotencyKey(c)
	if !ok {
		return
	}
	var request CreateManualCreditRequest
	if !bindFinanceJSON(c, &request) {
		return
	}
	domainRequest := domain.ManualCreditRequest{
		UserID:      request.UserID,
		PaidAmount:  request.PaidAmount,
		BonusAmount: request.BonusAmount,
		Reason:      request.Reason,
		Reference:   request.Reference,
		Remark:      request.Remark,
	}
	input, err := domain.ParseManualCreditRequest(domainRequest)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	operatorID := getAdminIDFromContext(c)
	if operatorID <= 0 {
		response.ErrorFrom(c, unauthorizedFinanceAdmin())
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}

	payload := financeIdempotencyCreatePayload{
		UserID:      input.UserID,
		PaidAmount:  domain.FormatFinanceAmount(input.PaidAmount),
		BonusAmount: domain.FormatFinanceAmount(input.BonusAmount),
		Reason:      input.Reason,
		Reference:   input.Reference,
		Remark:      input.Remark,
	}
	executeFinanceIdempotentJSON[dto.ManualCredit](
		c,
		financeIdempotencyScopeCreate,
		payload,
		func(ctx context.Context) (any, error) {
			record, createErr := h.financeService.CreateManualCredit(ctx, operatorID, key, domainRequest)
			if createErr != nil {
				return nil, createErr
			}
			return dto.ManualCreditFromDomain(record), nil
		},
	)
}

func (h *FinanceHandler) ListManualCredits(c *gin.Context) {
	filter, ok := parseFinanceListFilter(c, true)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	result, err := h.financeService.ListManualCredits(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.ManualCreditListFromDomain(result))
}

func (h *FinanceHandler) GetManualCredit(c *gin.Context) {
	creditID, ok := parseFinanceCreditID(c)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	detail, err := h.financeService.GetManualCreditDetail(c.Request.Context(), creditID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.ManualCreditDetailFromDomain(detail))
}

func (h *FinanceHandler) ReverseManualCredit(c *gin.Context) {
	middleware.SetAuditAction(c, financeAuditActionReverse)

	creditID, ok := parseFinanceCreditID(c)
	if !ok {
		return
	}
	if _, ok := requireFinanceIdempotencyKey(c); !ok {
		return
	}
	var request ReverseManualCreditRequest
	if !bindFinanceJSON(c, &request) {
		return
	}
	reason, err := domain.ParseFinanceReversalReason(request.Reason)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	operatorID := getAdminIDFromContext(c)
	if operatorID <= 0 {
		response.ErrorFrom(c, unauthorizedFinanceAdmin())
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}

	payload := financeIdempotencyReversePayload{
		ManualCreditID: creditID,
		Reason:         reason,
	}
	executeFinanceIdempotentJSON[dto.ManualCreditDetail](
		c,
		financeIdempotencyScopeReverse,
		payload,
		func(ctx context.Context) (any, error) {
			detail, reverseErr := h.financeService.ReverseManualCredit(ctx, operatorID, creditID, reason)
			if reverseErr != nil {
				return nil, reverseErr
			}
			return dto.ManualCreditDetailFromDomain(detail), nil
		},
	)
}

func (h *FinanceHandler) ExportManualCredits(c *gin.Context) {
	middleware.SetAuditAction(c, financeAuditActionExport)

	filter, ok := parseFinanceListFilter(c, false)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	records, err := h.financeService.ExportManualCredits(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	data, err := domain.BuildManualCreditCSV(records)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware.SetAuditExtra(c, map[string]any{
		"matched_count": len(records),
		"result":        "success",
	})
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename="+domain.ManualCreditExportFilename(time.Now()))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}

func requireFinanceIdempotencyKey(c *gin.Context) (string, bool) {
	key, err := service.NormalizeIdempotencyKey(c.GetHeader("Idempotency-Key"))
	if err != nil {
		response.ErrorFrom(c, err)
		return "", false
	}
	if key == "" {
		response.ErrorFrom(c, service.ErrIdempotencyKeyRequired)
		return "", false
	}
	c.Request.Header.Set("Idempotency-Key", key)
	return key, true
}

func bindFinanceJSON(c *gin.Context, target any) bool {
	if contentType := strings.TrimSpace(c.GetHeader("Content-Type")); contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil || !strings.EqualFold(mediaType, "application/json") {
			response.ErrorFrom(
				c,
				infraerrors.BadRequest(financeRequestBodyInvalidReason, financeRequestBodyInvalidMessageBase+": Content-Type must be application/json"),
			)
			return false
		}
	}
	if err := c.ShouldBindJSON(target); err != nil {
		response.ErrorFrom(
			c,
			infraerrors.BadRequest(financeRequestBodyInvalidReason, financeRequestBodyInvalidMessageBase+": "+err.Error()),
		)
		return false
	}
	return true
}

func executeFinanceIdempotentJSON[T any](
	c *gin.Context,
	scope string,
	payload any,
	execute func(context.Context) (any, error),
) {
	deadline := time.Now().Add(financeIdempotencyWaitLimit)
	for {
		result, err := executeAdminIdempotentWithTimeout(
			c,
			scope,
			payload,
			service.DefaultWriteIdempotencyTTL(),
			0,
			execute,
		)
		if err == nil {
			if result != nil && result.Replayed {
				c.Header("X-Idempotency-Replayed", "true")
			}
			var data any
			if result != nil {
				data = result.Data
			}
			middleware.SetAuditExtra(c, map[string]any{"result": "success"})
			response.Success(c, decodeFinanceIdempotentData[T](data))
			return
		}
		if !isFinanceIdempotencyInProgress(err) {
			writeFinanceIdempotencyError(c, err)
			return
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			writeFinanceIdempotencyError(c, err)
			return
		}
		wait := financeIdempotencyPollInterval
		if remaining < wait {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-c.Request.Context().Done():
			timer.Stop()
			response.ErrorFrom(c, c.Request.Context().Err())
			return
		case <-timer.C:
		}
	}
}

func decodeFinanceIdempotentData[T any](raw any) any {
	if raw == nil {
		return nil
	}
	if value, ok := raw.(*T); ok {
		return value
	}
	if value, ok := raw.(T); ok {
		return value
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return raw
	}
	var value T
	if err := json.Unmarshal(encoded, &value); err != nil {
		return raw
	}
	return &value
}

func isFinanceIdempotencyInProgress(err error) bool {
	return infraerrors.Reason(err) == service.ErrIdempotencyInProgress.Reason
}

func writeFinanceIdempotencyError(c *gin.Context, err error) {
	if retryAfter := service.RetryAfterSecondsFromError(err); retryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(retryAfter))
	}
	response.ErrorFrom(c, err)
}

func parseFinanceCreditID(c *gin.Context) (int64, bool) {
	raw := strings.TrimSpace(c.Param("id"))
	creditID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || creditID <= 0 {
		response.ErrorFrom(
			c,
			infraerrors.BadRequest(financeCreditIDInvalidReason, "credit id must be a positive integer"),
		)
		return 0, false
	}
	return creditID, true
}

func parseFinanceListFilter(c *gin.Context, includePagination bool) (domain.FinanceListFilter, bool) {
	filter := domain.FinanceListFilter{
		Page:     domain.FinanceDefaultPage,
		PageSize: domain.FinanceDefaultPageSize,
	}
	if includePagination {
		if raw := strings.TrimSpace(c.Query("page")); raw != "" {
			page, err := strconv.Atoi(raw)
			if err != nil || page < 1 {
				response.ErrorFrom(c, domain.ErrFinancePageInvalid)
				return domain.FinanceListFilter{}, false
			}
			filter.Page = page
		}
		if raw := strings.TrimSpace(c.Query("page_size")); raw != "" {
			pageSize, err := strconv.Atoi(raw)
			if err != nil || pageSize < 1 || pageSize > domain.FinanceMaxPageSize {
				response.ErrorFrom(c, domain.ErrFinancePageSizeInvalid)
				return domain.FinanceListFilter{}, false
			}
			filter.PageSize = pageSize
		}
		if maxPage := math.MaxInt / filter.PageSize; filter.Page > maxPage {
			filter.Page = maxPage
		}
	}
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		userID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || userID <= 0 {
			response.ErrorFrom(c, domain.ErrFinanceUserIDInvalid)
			return domain.FinanceListFilter{}, false
		}
		filter.UserID = &userID
	}
	if raw := strings.TrimSpace(c.Query("operator_id")); raw != "" {
		operatorID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || operatorID <= 0 {
			response.ErrorFrom(c, domain.ErrFinanceOperatorIDInvalid)
			return domain.FinanceListFilter{}, false
		}
		filter.OperatorID = &operatorID
	}
	location := timezone.Location()
	if raw := strings.TrimSpace(c.Query("timezone")); raw != "" {
		parsed, err := time.LoadLocation(raw)
		if err != nil {
			response.ErrorFrom(c, domain.ErrFinanceTimezoneInvalid)
			return domain.FinanceListFilter{}, false
		}
		location = parsed
	}
	startAt, err := parseFinanceQueryTime(c.Query("start_at"), location, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.FinanceListFilter{}, false
	}
	endAt, err := parseFinanceQueryTime(c.Query("end_at"), location, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.FinanceListFilter{}, false
	}
	filter.StartAt = startAt
	filter.EndAt = endAt
	filter.Keyword = c.Query("keyword")
	filter.Status = c.Query("status")

	normalized, err := domain.ValidateFinanceListFilter(filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.FinanceListFilter{}, false
	}
	return normalized, true
}

func parseFinanceQueryTime(raw string, location *time.Location, endOfDay bool) (*time.Time, error) {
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
	parsed, err := time.ParseInLocation("2006-01-02", text, location)
	if err != nil {
		return nil, domain.ErrFinanceTimeInvalid
	}
	if endOfDay {
		parsed = parsed.AddDate(0, 0, 1).Add(-time.Microsecond)
	}
	value := parsed.UTC()
	return &value, nil
}

func unauthorizedFinanceAdmin() error {
	return infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
}
