package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

type SiteHandler struct {
	customization *service.SiteCustomizationService
}

func NewSiteHandler(customization *service.SiteCustomizationService) *SiteHandler {
	return &SiteHandler{customization: customization}
}

type siteContactEntriesRequest struct {
	Items *[]dto.SiteContactEntry `json:"items"`
}

type siteHeaderNavLinksRequest struct {
	Items *[]dto.SiteHeaderNavLink `json:"items"`
}

func (h *SiteHandler) GetContactEntries(c *gin.Context) {
	items, err := h.customization.ListContactEntries(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteContactEntriesResponse{
		Items: dto.SiteContactEntriesFromDomain(items),
	})
}

func (h *SiteHandler) UpdateContactEntries(c *gin.Context) {
	var req siteContactEntriesRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Items == nil {
		response.ErrorFrom(c, domain.ErrSiteContactEntryInvalid.WithMetadata(map[string]string{"field": "body"}))
		return
	}
	saved, err := h.customization.SaveContactEntries(
		c.Request.Context(),
		dto.SiteContactEntriesToDomain(*req.Items),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteContactEntriesResponse{
		Items: dto.SiteContactEntriesFromDomain(saved),
	})
}

func (h *SiteHandler) GetHeaderLinks(c *gin.Context) {
	items, err := h.customization.ListHeaderLinks(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteHeaderNavLinksResponse{
		Items: dto.SiteHeaderNavLinksFromDomain(items),
	})
}

func (h *SiteHandler) UpdateHeaderLinks(c *gin.Context) {
	var req siteHeaderNavLinksRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Items == nil {
		response.ErrorFrom(c, domain.ErrSiteHeaderNavLinkInvalid.WithMetadata(map[string]string{"field": "body"}))
		return
	}
	saved, err := h.customization.SaveHeaderLinks(
		c.Request.Context(),
		dto.SiteHeaderNavLinksToDomain(*req.Items),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteHeaderNavLinksResponse{
		Items: dto.SiteHeaderNavLinksFromDomain(saved),
	})
}

func (h *SiteHandler) GetFooter(c *gin.Context) {
	config, err := h.customization.GetFooter(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteFooterConfigFromDomain(config))
}

func (h *SiteHandler) UpdateFooter(c *gin.Context) {
	var req dto.SiteFooterConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorFrom(c, domain.ErrSiteFooterInvalid.WithMetadata(map[string]string{"field": "body"}))
		return
	}
	saved, err := h.customization.SaveFooter(c.Request.Context(), dto.SiteFooterConfigToDomain(req))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteFooterConfigFromDomain(saved))
}

func (h *SiteHandler) GetSEO(c *gin.Context) {
	config, err := h.customization.GetSEO(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteSEOConfigFromDomain(config))
}

func (h *SiteHandler) UpdateSEO(c *gin.Context) {
	var req dto.SiteSEOConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorFrom(c, domain.ErrSiteSEOInvalid.WithMetadata(map[string]string{"field": "body"}))
		return
	}
	saved, err := h.customization.SaveSEO(c.Request.Context(), dto.SiteSEOConfigToDomain(req))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteSEOConfigFromDomain(saved))
}
