package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type InviteCodeHandler struct {
	inviteCodeService *service.InviteCodeService
}

func NewInviteCodeHandler(inviteCodeService *service.InviteCodeService) *InviteCodeHandler {
	return &InviteCodeHandler{
		inviteCodeService: inviteCodeService,
	}
}

func (h *InviteCodeHandler) GetPublic(c *gin.Context) {
	var info *domain.PublicInviteCodeInfo
	if h == nil || h.inviteCodeService == nil {
		info = domain.UnavailablePublicInviteCode(false)
	} else {
		info = h.inviteCodeService.GetPublicInfo(c.Request.Context(), c.Param("code"))
	}
	response.Success(c, dto.PublicInviteCodeFromDomain(info))
}
