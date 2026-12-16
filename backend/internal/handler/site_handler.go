package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

type SiteHandler struct {
	customization  *service.SiteCustomizationService
	siteImage      *service.SiteImageService
	settingService *service.SettingService
}

func NewSiteHandler(
	customization *service.SiteCustomizationService,
	siteImage *service.SiteImageService,
	settingService *service.SettingService,
) *SiteHandler {
	return &SiteHandler{
		customization:  customization,
		siteImage:      siteImage,
		settingService: settingService,
	}
}

func (h *SiteHandler) GetContactEntries(c *gin.Context) {
	items, err := h.customization.ListPublicContactEntries(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteContactEntriesResponse{
		Items: dto.SiteContactEntriesFromDomain(items),
	})
}

func (h *SiteHandler) GetHeaderLinks(c *gin.Context) {
	items, err := h.customization.ListPublicHeaderLinks(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteHeaderNavLinksResponse{
		Items: dto.SiteHeaderNavLinksFromDomain(items),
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

func (h *SiteHandler) GetSEO(c *gin.Context) {
	config, err := h.customization.GetSEO(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteSEOConfigFromDomain(config))
}

func (h *SiteHandler) GetImage(c *gin.Context) {
	setPublicSiteImageHeaders(c)
	imageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || imageID <= 0 {
		response.ErrorFrom(c, domain.ErrSiteImageNotFound)
		return
	}
	content, err := h.siteImage.GetPublicImage(c.Request.Context(), imageID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Data(http.StatusOK, content.ContentType, content.Data)
}

func (h *SiteHandler) RobotsTxt(c *gin.Context) {
	baseURL := h.settingService.GetSiteBaseURL(c.Request.Context())
	writePublicSiteDocument(c, domain.SiteRobotsContentType, domain.RenderRobotsTxt(baseURL))
}

func (h *SiteHandler) SitemapXML(c *gin.Context) {
	baseURL := h.settingService.GetSiteBaseURL(c.Request.Context())
	writePublicSiteDocument(c, domain.SiteSitemapContentType, domain.RenderSitemapXML(baseURL))
}

func setPublicSiteImageHeaders(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
}

func writePublicSiteDocument(c *gin.Context, contentType string, body []byte) {
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("ETag", etag)
	if ifNoneMatchMatches(c.GetHeader("If-None-Match"), etag) {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, contentType, body)
}

func ifNoneMatchMatches(header string, etag string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" || candidate == etag || strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}
