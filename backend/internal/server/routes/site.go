package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterSiteRoutes(r *gin.Engine, v1 *gin.RouterGroup, h *handler.Handlers) {
	site := v1.Group("/site")
	{
		site.GET("/contact-entries", h.Site.GetContactEntries)
		site.GET("/header-links", h.Site.GetHeaderLinks)
		site.GET("/footer", h.Site.GetFooter)
		site.GET("/seo", h.Site.GetSEO)
		site.GET("/images/:id", h.Site.GetImage)
	}
	r.GET("/robots.txt", h.Site.RobotsTxt)
	r.GET("/sitemap.xml", h.Site.SitemapXML)
}

func registerSiteAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	site := admin.Group("/site")
	{
		site.GET("/contact-entries", h.Admin.Site.GetContactEntries)
		site.PUT("/contact-entries", h.Admin.Site.UpdateContactEntries)
		site.GET("/header-links", h.Admin.Site.GetHeaderLinks)
		site.PUT("/header-links", h.Admin.Site.UpdateHeaderLinks)
		site.GET("/footer", h.Admin.Site.GetFooter)
		site.PUT("/footer", h.Admin.Site.UpdateFooter)
		site.GET("/seo", h.Admin.Site.GetSEO)
		site.PUT("/seo", h.Admin.Site.UpdateSEO)
		site.POST("/images", h.Admin.SiteImage.UploadImage)
		site.GET("/images/:id", h.Admin.SiteImage.GetImage)
	}
}
