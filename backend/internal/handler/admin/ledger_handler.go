package admin

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

func (h *FinanceHandler) GetLedgerSummary(c *gin.Context) {
	filter, ok := parseLedgerFilter(c, nil)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	summary, err := h.financeService.GetLedgerSummary(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.LedgerSummaryFromDomain(summary))
}

func (h *FinanceHandler) ListLedgerDailyUsage(c *gin.Context) {
	filter, ok := parseLedgerFilter(c, nil)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	result, err := h.financeService.ListLedgerDailyUsage(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.LedgerDailyUsagePageFromDomain(result))
}

func (h *FinanceHandler) ListLedgerTransactions(c *gin.Context) {
	filter, ok := parseLedgerFilter(c, nil)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	result, err := h.financeService.ListLedgerTransactions(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.LedgerTransactionPageFromDomain(result))
}

func (h *FinanceHandler) GetMyLedger(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.ErrorFrom(c, infraerrors.Unauthorized("UNAUTHORIZED", "authentication required"))
		return
	}
	filter, ok := parseLedgerFilter(c, &subject.UserID)
	if !ok {
		return
	}
	if h == nil || h.financeService == nil {
		response.ErrorFrom(c, errFinanceHandlerUnavailable)
		return
	}
	result, err := h.financeService.GetUserLedger(c.Request.Context(), subject.UserID, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.UserLedgerFromDomain(result))
}

func parseLedgerFilter(c *gin.Context, forcedUserID *int64) (domain.LedgerFilter, bool) {
	filter := domain.LedgerFilter{
		Page:     domain.FinanceDefaultPage,
		PageSize: domain.FinanceDefaultPageSize,
	}
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			response.ErrorFrom(c, domain.ErrFinancePageInvalid)
			return domain.LedgerFilter{}, false
		}
		filter.Page = page
	}
	if raw := strings.TrimSpace(c.Query("page_size")); raw != "" {
		pageSize, err := strconv.Atoi(raw)
		if err != nil || pageSize < 1 || pageSize > domain.FinanceMaxPageSize {
			response.ErrorFrom(c, domain.ErrFinancePageSizeInvalid)
			return domain.LedgerFilter{}, false
		}
		filter.PageSize = pageSize
	}
	if maxPage := math.MaxInt / filter.PageSize; filter.Page > maxPage {
		filter.Page = maxPage
	}
	if forcedUserID != nil {
		value := *forcedUserID
		filter.UserID = &value
	} else {
		if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
			userID, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || userID <= 0 {
				response.ErrorFrom(c, domain.ErrFinanceUserIDInvalid)
				return domain.LedgerFilter{}, false
			}
			filter.UserID = &userID
		}
		if raw := strings.TrimSpace(c.Query("operator_id")); raw != "" {
			operatorID, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || operatorID <= 0 {
				response.ErrorFrom(c, domain.ErrFinanceOperatorIDInvalid)
				return domain.LedgerFilter{}, false
			}
			filter.OperatorID = &operatorID
		}
	}
	location, timezoneName, ok := parseLedgerLocation(c)
	if !ok {
		return domain.LedgerFilter{}, false
	}
	filter.Timezone = timezoneName
	startAt, err := parseFinanceQueryTime(c.Query("start_at"), location, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.LedgerFilter{}, false
	}
	endAt, err := parseFinanceQueryTime(c.Query("end_at"), location, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.LedgerFilter{}, false
	}
	filter.StartAt = startAt
	filter.EndAt = endAt
	filter.Operation = c.Query("operation")
	filter.Keyword = c.Query("keyword")

	normalized, err := domain.ValidateLedgerFilter(filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return domain.LedgerFilter{}, false
	}
	return normalized, true
}

func parseLedgerLocation(c *gin.Context) (*time.Location, string, bool) {
	if raw := strings.TrimSpace(c.Query("timezone")); raw != "" {
		location, err := time.LoadLocation(raw)
		if err != nil {
			response.ErrorFrom(c, domain.ErrFinanceTimezoneInvalid)
			return nil, "", false
		}
		return location, raw, true
	}
	location := timezone.Location()
	name := location.String()
	if name == "" || name == "Local" {
		return time.UTC, "UTC", true
	}
	return location, name, true
}
