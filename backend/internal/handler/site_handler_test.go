package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/stretchr/testify/require"

	"github.com/gin-gonic/gin"
)

func newPublicSiteTestRouter(stack *siteTestStack) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewSiteHandler(stack.customization, stack.imageSvc, stack.settingSvc)
	router := gin.New()
	router.GET("/api/v1/site/contact-entries", h.GetContactEntries)
	router.GET("/api/v1/site/header-links", h.GetHeaderLinks)
	router.GET("/api/v1/site/footer", h.GetFooter)
	router.GET("/api/v1/site/seo", h.GetSEO)
	router.GET("/api/v1/site/images/:id", h.GetImage)
	router.GET("/robots.txt", h.RobotsTxt)
	router.GET("/sitemap.xml", h.SitemapXML)
	return router
}

func siteTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestSitePublicConfigEndpoints(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil, "https://public.example.com")
	router := newPublicSiteTestRouter(stack)

	emptyFooter := httptest.NewRecorder()
	router.ServeHTTP(emptyFooter, httptest.NewRequest(http.MethodGet, "/api/v1/site/footer", nil))
	require.Equal(t, http.StatusOK, emptyFooter.Code)
	emptyFooterData := decodeSiteEnvelope(t, emptyFooter.Body.Bytes()).Data
	var footerDTO dto.SiteFooterConfig
	require.NoError(t, json.Unmarshal(emptyFooterData, &footerDTO))
	require.False(t, footerDTO.Configured)
	require.Empty(t, footerDTO.BrandLine)

	emptySEO := httptest.NewRecorder()
	router.ServeHTTP(emptySEO, httptest.NewRequest(http.MethodGet, "/api/v1/site/seo", nil))
	require.Equal(t, http.StatusOK, emptySEO.Code)
	var seoDTO dto.SiteSEOConfig
	require.NoError(t, json.Unmarshal(decodeSiteEnvelope(t, emptySEO.Body.Bytes()).Data, &seoDTO))
	require.False(t, seoDTO.Configured)
	require.Empty(t, seoDTO.OGImageURL)

	pngData := siteTestPNG(t, 2, 2)
	contactImage, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)
	disabledImage, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)
	seoImage, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeSEOOG, pngData)
	require.NoError(t, err)
	orphanImage, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)

	contactQR := contactImage.ID
	disabledQR := disabledImage.ID
	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "disabled", Type: "text", Label: "停用", Value: "hidden", QRImageID: &disabledQR, Enabled: false},
		{ID: "enabled", Type: "link", Label: "客服", Value: "https://example.com/support", QRImageID: &contactQR, Enabled: true},
	})
	require.NoError(t, err)
	_, err = stack.customization.SaveHeaderLinks(ctx, []domain.SiteHeaderNavLink{
		{ID: "disabled-public", Title: "停用", URL: "https://disabled.example.com", Enabled: false, PublicVisible: true},
		{ID: "second", Title: "文档", URL: "https://docs.example.com", Icon: "book", Enabled: true, PublicVisible: true},
		{ID: "first", Title: "博客", URL: "https://blog.example.com", Enabled: true, PublicVisible: true},
		{ID: "private", Title: "内部", URL: "https://private.example.com", Enabled: true, PublicVisible: false},
	})
	require.NoError(t, err)
	_, err = stack.customization.SaveFooter(ctx, domain.SiteFooterConfig{
		BrandLine:     "Sub2API",
		CopyrightLine: "© 2026",
		NoticeLine:    "说明",
	})
	require.NoError(t, err)
	_, err = stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{
		Title:       "Site Title",
		Description: "Site Description",
		OGImageID:   seoImage.ID,
	})
	require.NoError(t, err)

	contactResp := httptest.NewRecorder()
	router.ServeHTTP(contactResp, httptest.NewRequest(http.MethodGet, "/api/v1/site/contact-entries", nil))
	require.Equal(t, http.StatusOK, contactResp.Code)
	var contacts struct {
		Items []dto.SiteContactEntry `json:"items"`
	}
	require.NoError(t, json.Unmarshal(decodeSiteEnvelope(t, contactResp.Body.Bytes()).Data, &contacts))
	require.Len(t, contacts.Items, 1)
	require.Equal(t, "enabled", contacts.Items[0].ID)
	require.NotNil(t, contacts.Items[0].QRImageID)
	require.Equal(t, contactImage.ID, *contacts.Items[0].QRImageID)

	linksResp := httptest.NewRecorder()
	router.ServeHTTP(linksResp, httptest.NewRequest(http.MethodGet, "/api/v1/site/header-links", nil))
	require.Equal(t, http.StatusOK, linksResp.Code)
	var links struct {
		Items []dto.SiteHeaderNavLink `json:"items"`
	}
	require.NoError(t, json.Unmarshal(decodeSiteEnvelope(t, linksResp.Body.Bytes()).Data, &links))
	require.Len(t, links.Items, 2)
	require.Equal(t, "second", links.Items[0].ID)
	require.Equal(t, "first", links.Items[1].ID)

	footerResp := httptest.NewRecorder()
	router.ServeHTTP(footerResp, httptest.NewRequest(http.MethodGet, "/api/v1/site/footer", nil))
	var loadedFooter dto.SiteFooterConfig
	require.NoError(t, json.Unmarshal(decodeSiteEnvelope(t, footerResp.Body.Bytes()).Data, &loadedFooter))
	require.True(t, loadedFooter.Configured)
	require.Equal(t, "Sub2API", loadedFooter.BrandLine)

	seoResp := httptest.NewRecorder()
	router.ServeHTTP(seoResp, httptest.NewRequest(http.MethodGet, "/api/v1/site/seo", nil))
	var loadedSEO dto.SiteSEOConfig
	require.NoError(t, json.Unmarshal(decodeSiteEnvelope(t, seoResp.Body.Bytes()).Data, &loadedSEO))
	require.True(t, loadedSEO.Configured)
	require.Equal(t, seoImage.ID, loadedSEO.OGImageID)
	require.Equal(t, "/api/v1/site/images/"+strconv.FormatInt(seoImage.ID, 10), loadedSEO.OGImageURL)

	imageResp := httptest.NewRecorder()
	router.ServeHTTP(imageResp, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/site/images/"+strconv.FormatInt(contactImage.ID, 10),
		nil,
	))
	require.Equal(t, http.StatusOK, imageResp.Code)
	require.Equal(t, "private, no-store", imageResp.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", imageResp.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "image/png", imageResp.Header().Get("Content-Type"))
	require.Equal(t, pngData, imageResp.Body.Bytes())

	seoImageResp := httptest.NewRecorder()
	router.ServeHTTP(seoImageResp, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/site/images/"+strconv.FormatInt(seoImage.ID, 10),
		nil,
	))
	require.Equal(t, http.StatusOK, seoImageResp.Code)

	for _, deniedID := range []string{
		strconv.FormatInt(disabledImage.ID, 10),
		strconv.FormatInt(orphanImage.ID, 10),
		"999999",
		"abc",
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(
			http.MethodGet,
			"/api/v1/site/images/"+deniedID,
			nil,
		))
		require.Equal(t, http.StatusNotFound, recorder.Code)
		require.Equal(t, "private, no-store", recorder.Header().Get("Cache-Control"))
		require.Equal(t, "nosniff", recorder.Header().Get("X-Content-Type-Options"))
	}
}

func TestSiteRobotsAndSitemapResponses(t *testing.T) {
	stack := newSiteTestStack(map[string]string{
		"frontend_url": "https://public.example.com/",
	}, "https://fallback.example.com")
	router := newPublicSiteTestRouter(stack)

	robotsReq := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	robotsReq.Host = "evil.example.com"
	robotsReq.Header.Set("X-Forwarded-Host", "evil2.example.com")
	robotsResp := httptest.NewRecorder()
	router.ServeHTTP(robotsResp, robotsReq)
	require.Equal(t, http.StatusOK, robotsResp.Code)
	require.Equal(t, domain.SiteRobotsContentType, robotsResp.Header().Get("Content-Type"))
	require.Equal(t, "public, max-age=300", robotsResp.Header().Get("Cache-Control"))
	etag := robotsResp.Header().Get("ETag")
	require.NotEmpty(t, etag)
	robotsBody := robotsResp.Body.String()
	require.Contains(t, robotsBody, "User-agent: *\n")
	for _, path := range []string{
		"/admin", "/api/", "/auth/", "/login", "/register",
		"/forgot-password", "/email-verify", "/payment/",
	} {
		require.Contains(t, robotsBody, "Disallow: "+path+"\n")
	}
	require.Contains(t, robotsBody, "Sitemap: https://public.example.com/sitemap.xml\n")
	require.NotContains(t, robotsBody, "evil")

	sitemapResp := httptest.NewRecorder()
	router.ServeHTTP(sitemapResp, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, sitemapResp.Code)
	require.Equal(t, domain.SiteSitemapContentType, sitemapResp.Header().Get("Content-Type"))
	require.Equal(t, "public, max-age=300", sitemapResp.Header().Get("Cache-Control"))
	require.NotEmpty(t, sitemapResp.Header().Get("ETag"))
	sitemapBody := sitemapResp.Body.String()
	require.Contains(t, sitemapBody, "<loc>https://public.example.com/</loc>")
	require.Contains(t, sitemapBody, "<loc>https://public.example.com/model-plaza</loc>")
	require.NotContains(t, sitemapBody, "evil")

	conditionalReq := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	conditionalReq.Header.Set("If-None-Match", etag)
	conditionalResp := httptest.NewRecorder()
	router.ServeHTTP(conditionalResp, conditionalReq)
	require.Equal(t, http.StatusNotModified, conditionalResp.Code)
	require.Equal(t, etag, conditionalResp.Header().Get("ETag"))
	require.Equal(t, "public, max-age=300", conditionalResp.Header().Get("Cache-Control"))

	fallbackStack := newSiteTestStack(nil, "https://fallback.example.com/")
	fallbackRouter := newPublicSiteTestRouter(fallbackStack)
	fallbackReq := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	fallbackReq.Host = "request-host.example.com"
	fallbackResp := httptest.NewRecorder()
	fallbackRouter.ServeHTTP(fallbackResp, fallbackReq)
	require.Contains(t, fallbackResp.Body.String(), "Sitemap: https://fallback.example.com/sitemap.xml\n")
	require.NotContains(t, fallbackResp.Body.String(), strings.ToLower("request-host"))
}
