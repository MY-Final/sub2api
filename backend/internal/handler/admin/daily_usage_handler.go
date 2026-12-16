package admin

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DailyUsageAdminHandler struct {
	service *service.DailyUsageReportService
}

func NewDailyUsageAdminHandler(service *service.DailyUsageReportService) *DailyUsageAdminHandler {
	return &DailyUsageAdminHandler{service: service}
}

func (h *DailyUsageAdminHandler) SendDailyUsageReport(c *gin.Context) {
	var req dto.SendDailyUsageReportRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}
	userID := req.UserID
	for _, paramName := range []string{"id", "user_id"} {
		rawID := strings.TrimSpace(c.Param(paramName))
		if rawID == "" {
			continue
		}
		parsed, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || parsed <= 0 {
			response.BadRequest(c, "invalid user id")
			return
		}
		userID = parsed
		break
	}
	if userID <= 0 {
		if rawID := strings.TrimSpace(c.Query("user_id")); rawID != "" {
			parsed, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil || parsed <= 0 {
				response.BadRequest(c, "invalid user id")
				return
			}
			userID = parsed
		}
	}
	if userID <= 0 {
		response.BadRequest(c, "user_id is required")
		return
	}
	start, err := resolveDailyUsageTime(req.StartAt, firstNonEmptyDailyUsage(req.Start, c.Query("start")), false)
	if err != nil {
		response.BadRequest(c, "invalid start: "+err.Error())
		return
	}
	end, err := resolveDailyUsageTime(req.EndAt, firstNonEmptyDailyUsage(req.End, c.Query("end")), true)
	if err != nil {
		response.BadRequest(c, "invalid end: "+err.Error())
		return
	}
	if start.IsZero() || end.IsZero() {
		response.BadRequest(c, "start and end are required")
		return
	}
	result, err := h.service.SendManualReport(c.Request.Context(), service.DailyUsageReportSendInput{
		UserID: userID,
		Start:  start,
		End:    end,
	}, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.DailyUsageReportSendResultFromService(result))
}

func firstNonEmptyDailyUsage(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func resolveDailyUsageTime(unixSeconds *int64, raw string, endOfDate bool) (time.Time, error) {
	if unixSeconds != nil && *unixSeconds > 0 {
		return time.Unix(*unixSeconds, 0).In(service.DailyUsageNow(time.Now()).Location()), nil
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	loc := service.DailyUsageNow(time.Now()).Location()
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return parsed.In(loc), nil
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
	} {
		if parsed, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return parsed, nil
		}
	}
	day, err := time.ParseInLocation("2006-01-02", raw, loc)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDate {
		return day.AddDate(0, 0, 1), nil
	}
	return day, nil
}
