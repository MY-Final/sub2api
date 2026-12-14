package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func (h *UserHandler) GetCheckinStatus(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	status, err := h.userService.GetCheckinStatus(c.Request.Context(), subject.UserID, c.Query("month"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

func (h *UserHandler) Checkin(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		TurnstileToken        string `json:"turnstile_token"`
		TencentCaptchaTicket  string `json:"tencent_captcha_ticket"`
		TencentCaptchaRandstr string `json:"tencent_captcha_randstr"`
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid check-in request")
		return
	}
	ctx := c.Request.Context()
	record, err := h.userService.Checkin(ctx, subject.UserID, func() error {
		proof := captchaProof(req.TurnstileToken, req.TencentCaptchaTicket, req.TencentCaptchaRandstr)
		return h.authService.VerifyCaptcha(ctx, proof, ip.GetClientIP(c))
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, record)
}
