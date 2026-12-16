package handler

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type UserNotificationHandler struct {
	service *service.UserNotificationService
}

func NewUserNotificationHandler(service *service.UserNotificationService) *UserNotificationHandler {
	return &UserNotificationHandler{service: service}
}

func (h *UserNotificationHandler) GetPreferences(c *gin.Context) {
	userID, ok := notificationUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	prompt, err := h.service.GetEmailBindingPrompt(ctx, userID, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	preferences, err := h.service.GetPreferences(ctx, userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.UserNotificationPreferencesFromService(preferences, prompt))
}

func (h *UserNotificationHandler) UpdateUsageReport(c *gin.Context) {
	userID, ok := notificationUserID(c)
	if !ok {
		return
	}
	var req dto.UpdateUsageReportPreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}
	var enabled bool
	switch {
	case req.Enabled != nil:
		enabled = *req.Enabled
	case req.UsageReportDisabled != nil:
		enabled = !*req.UsageReportDisabled
	default:
		response.BadRequest(c, "enabled or usage_report_disabled is required")
		return
	}
	ctx := c.Request.Context()
	preferences, err := h.service.SetUsageReportEnabled(ctx, userID, enabled, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	prompt, err := h.service.GetEmailBindingPrompt(ctx, userID, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if prompt.Policy != preferences.EmailReminderPolicy || prompt.Until != preferences.EmailReminderUntil {
		preferences, err = h.service.GetPreferences(ctx, userID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}
	response.Success(c, dto.UserNotificationPreferencesFromService(preferences, prompt))
}

func (h *UserNotificationHandler) GetEmailBindingPrompt(c *gin.Context) {
	userID, ok := notificationUserID(c)
	if !ok {
		return
	}
	state, err := h.service.GetEmailBindingPrompt(c.Request.Context(), userID, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.EmailBindingPromptStateFromService(state))
}

func (h *UserNotificationHandler) UpdateEmailBindingPrompt(c *gin.Context) {
	userID, ok := notificationUserID(c)
	if !ok {
		return
	}
	var req dto.UpdateEmailBindingPromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}
	state, err := h.service.ApplyEmailReminderAction(c.Request.Context(), userID, req.Action, time.Now())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.EmailBindingPromptStateFromService(state))
}

func notificationUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "user not found in context")
		return 0, false
	}
	return subject.UserID, true
}
