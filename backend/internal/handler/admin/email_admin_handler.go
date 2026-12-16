package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

type EmailAdminHandler struct {
	emailService *service.EmailService
}

func NewEmailAdminHandler(emailService *service.EmailService) *EmailAdminHandler {
	return &EmailAdminHandler{emailService: emailService}
}

func requireEmailAdminRole(c *gin.Context) bool {
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok || role != service.RoleAdmin {
		response.Forbidden(c, "Admin access required")
		return false
	}
	return true
}

func (h *EmailAdminHandler) ensureEmailService(c *gin.Context) bool {
	if h == nil || h.emailService == nil {
		response.Error(c, 503, "Email service is not configured")
		return false
	}
	return true
}

func (h *EmailAdminHandler) ListTemplates(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	items, err := h.emailService.ListEmailTemplates(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.EmailCenterTemplateListResponse{
		Items:   items,
		Locales: service.SupportedEmailLocales(),
	})
}

func (h *EmailAdminHandler) GetTemplate(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	item, err := h.emailService.GetEmailTemplate(c.Request.Context(), c.Param("key"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

func (h *EmailAdminHandler) UpdateTemplate(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterTemplateUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.emailService.UpdateEmailTemplate(c.Request.Context(), c.Param("key"), req.Subject, req.Body)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

func (h *EmailAdminHandler) RestoreTemplate(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	item, err := h.emailService.RestoreEmailTemplate(c.Request.Context(), c.Param("key"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

func (h *EmailAdminHandler) PreviewTemplate(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterTemplatePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	key := strings.TrimSpace(c.Param("key"))
	if key == "" {
		key = strings.TrimSpace(req.Key)
	}
	preview, err := h.emailService.PreviewEmailTemplate(c.Request.Context(), service.EmailTemplatePreviewInput{
		Key:         key,
		Locale:      req.Locale,
		Subject:     req.Subject,
		Body:        req.Body,
		Brand:       req.Brand,
		Footer:      req.Footer,
		Variables:   req.Variables,
		TrustedHTML: req.TrustedHTML,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preview)
}

func (h *EmailAdminHandler) GetLayout(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	layout, err := h.emailService.GetEmailLayout(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, layout)
}

func (h *EmailAdminHandler) UpdateLayout(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterLayoutUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	layout, err := h.emailService.UpdateEmailLayout(c.Request.Context(), service.EmailLayout{
		Brand:  req.Brand,
		Footer: req.Footer,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, layout)
}

func (h *EmailAdminHandler) GetRouting(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	routing, err := h.emailService.GetEmailPurposeRouting(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, routing)
}

func (h *EmailAdminHandler) UpdateRouting(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterPurposeRoutingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	routing, err := h.emailService.UpdateEmailPurposeRouting(c.Request.Context(), req.ToService())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, routing)
}

func (h *EmailAdminHandler) GetResendConfig(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	cfg, err := h.emailService.GetResendConfigView(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *EmailAdminHandler) UpdateResendConfig(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterResendConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.emailService.UpdateResendConfig(c.Request.Context(), req.ToService())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *EmailAdminHandler) GetResendQuota(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	quota, err := h.emailService.GetResendQuota(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quota)
}

func (h *EmailAdminHandler) UpdateResendQuota(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	var req dto.EmailCenterResendQuotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.Daily == nil || req.Monthly == nil {
		response.BadRequest(c, "daily and monthly are required")
		return
	}
	quota, err := h.emailService.UpdateResendQuota(c.Request.Context(), service.ResendQuota{
		Daily:   *req.Daily,
		Monthly: *req.Monthly,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quota)
}

func (h *EmailAdminHandler) GetStatistics(c *gin.Context) {
	if !requireEmailAdminRole(c) || !h.ensureEmailService(c) {
		return
	}
	days := service.EmailStatisticsDefaultDays
	if raw := strings.TrimSpace(c.Query("days")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			response.BadRequest(c, "Invalid days parameter")
			return
		}
		if parsed > service.EmailStatisticsMaxDays {
			parsed = service.EmailStatisticsMaxDays
		}
		days = parsed
	}
	stats, err := h.emailService.GetEmailStatistics(c.Request.Context(), days)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, stats)
}
