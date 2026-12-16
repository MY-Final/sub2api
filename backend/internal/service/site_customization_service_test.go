package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestSiteCustomizationContactEntriesSaveAndPublicFilter(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil)
	updates := 0
	stack.settingSvc.SetOnUpdateCallback(func() { updates++ })

	qrImage := stack.imageRepo.seed(domain.SiteImage{Purpose: domain.SiteImagePurposeContactQR})
	seoImage := stack.imageRepo.seed(domain.SiteImage{Purpose: domain.SiteImagePurposeSEOOG})
	qrID := qrImage.ID
	seoID := seoImage.ID

	saved, err := stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "contact-disabled", Type: "text", Label: "QQ", Value: "123456", Enabled: false},
		{
			ID:        "contact-enabled",
			Type:      "link",
			Label:     "客服",
			Value:     "https://example.com/support",
			QRImageID: &qrID,
			SortOrder: 9,
			Enabled:   true,
		},
	})
	require.NoError(t, err)
	require.Len(t, saved, 2)
	require.Equal(t, 0, saved[0].SortOrder)
	require.Equal(t, 1, saved[1].SortOrder)
	require.Equal(t, 1, updates)

	raw, ok := stack.settingsRepo.value("site_contact_entries")
	require.True(t, ok)
	require.True(t, json.Valid([]byte(raw)))
	require.Contains(t, raw, `"qr_image_id":1`)

	adminItems, err := stack.customization.ListContactEntries(ctx)
	require.NoError(t, err)
	require.Len(t, adminItems, 2)

	publicItems, err := stack.customization.ListPublicContactEntries(ctx)
	require.NoError(t, err)
	require.Len(t, publicItems, 1)
	require.Equal(t, "contact-enabled", publicItems[0].ID)
	require.NotNil(t, publicItems[0].QRImageID)
	require.Equal(t, qrImage.ID, *publicItems[0].QRImageID)

	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "ok", Type: "text", Label: "ok", Value: "v", Enabled: true},
		{ID: "wrong-purpose", Type: "text", Label: "bad", Value: "v", QRImageID: &seoID, Enabled: true},
	})
	require.ErrorIs(t, err, domain.ErrSiteContactQRImageInvalid)
	appErr := infraerrors.FromError(err)
	require.Equal(t, "qr_image_id", appErr.Metadata["field"])
	require.Equal(t, "1", appErr.Metadata["index"])

	missingID := int64(999)
	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "missing", Type: "text", Label: "bad", Value: "v", QRImageID: &missingID, Enabled: true},
	})
	require.ErrorIs(t, err, domain.ErrSiteContactQRImageInvalid)

	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "bad-url", Type: "link", Label: "bad", Value: "javascript:alert(1)", Enabled: true},
	})
	require.ErrorIs(t, err, domain.ErrSiteContactEntryInvalid)

	afterFailure, err := stack.customization.ListContactEntries(ctx)
	require.NoError(t, err)
	require.Equal(t, adminItems, afterFailure)
	require.Equal(t, 1, updates)
}

func TestSiteCustomizationHeaderLinksSaveAndPublicFilter(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil)
	updates := 0
	stack.settingSvc.SetOnUpdateCallback(func() { updates++ })

	saved, err := stack.customization.SaveHeaderLinks(ctx, []domain.SiteHeaderNavLink{
		{ID: "public", Title: "文档", URL: "https://docs.example.com", Icon: "book", Enabled: true, PublicVisible: true},
		{ID: "internal", Title: "内部", URL: "https://internal.example.com", Enabled: true, PublicVisible: false},
		{ID: "disabled", Title: "停用", URL: "https://disabled.example.com", Enabled: false, PublicVisible: true},
		{ID: "hidden", Title: "隐藏", URL: "https://hidden.example.com", Enabled: false, PublicVisible: false},
	})
	require.NoError(t, err)
	require.Len(t, saved, 4)
	for i := range saved {
		require.Equal(t, i, saved[i].SortOrder)
	}
	require.Equal(t, 1, updates)

	publicItems, err := stack.customization.ListPublicHeaderLinks(ctx)
	require.NoError(t, err)
	require.Len(t, publicItems, 1)
	require.Equal(t, "public", publicItems[0].ID)

	stored, err := json.Marshal([]domain.SiteHeaderNavLink{
		{ID: "later", Title: "Later", URL: "https://later.example.com", SortOrder: 5, Enabled: true, PublicVisible: true},
		{ID: "earlier", Title: "Earlier", URL: "https://earlier.example.com", SortOrder: 1, Enabled: true, PublicVisible: true},
	})
	require.NoError(t, err)
	stack.settingsRepo.setValue("site_header_nav_links", string(stored))
	publicItems, err = stack.customization.ListPublicHeaderLinks(ctx)
	require.NoError(t, err)
	require.Len(t, publicItems, 2)
	require.Equal(t, "earlier", publicItems[0].ID)
	require.Equal(t, "later", publicItems[1].ID)

	_, err = stack.customization.SaveHeaderLinks(ctx, []domain.SiteHeaderNavLink{
		{ID: "a", Title: "A", URL: "https://docs.example.com"},
		{ID: "b", Title: "B", URL: "HTTPS://DOCS.EXAMPLE.COM"},
	})
	require.ErrorIs(t, err, domain.ErrSiteHeaderNavLinkURLDuplicate)

	tooMany := make([]domain.SiteHeaderNavLink, domain.SiteHeaderNavLinkMaxItems+1)
	for i := range tooMany {
		tooMany[i] = domain.SiteHeaderNavLink{
			ID:    "link-" + strings.Repeat("x", i),
			Title: "Link",
			URL:   "https://example.com/" + strings.Repeat("x", i),
		}
	}
	_, err = stack.customization.SaveHeaderLinks(ctx, tooMany)
	require.ErrorIs(t, err, domain.ErrSiteHeaderNavLinkLimitExceeded)
}

func TestSiteCustomizationFooterAndSEO(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil)
	updates := 0
	stack.settingSvc.SetOnUpdateCallback(func() { updates++ })

	footer, err := stack.customization.GetFooter(ctx)
	require.NoError(t, err)
	require.False(t, footer.Configured())

	savedFooter, err := stack.customization.SaveFooter(ctx, domain.SiteFooterConfig{
		BrandLine:     "Sub2API",
		CopyrightLine: "© 2026 Example",
		NoticeLine:    "仅供测试",
	})
	require.NoError(t, err)
	require.True(t, savedFooter.Configured())
	require.Equal(t, 1, updates)

	loadedFooter, err := stack.customization.GetFooter(ctx)
	require.NoError(t, err)
	require.Equal(t, savedFooter, loadedFooter)
	rawFooter, ok := stack.settingsRepo.value("site_footer_config")
	require.True(t, ok)
	require.NotContains(t, rawFooter, "configured")

	_, err = stack.customization.SaveFooter(ctx, domain.SiteFooterConfig{NoticeLine: "line\n"})
	require.ErrorIs(t, err, domain.ErrSiteFooterInvalid)
	require.Equal(t, 1, updates)

	seoDefault, err := stack.customization.GetSEO(ctx)
	require.NoError(t, err)
	require.False(t, seoDefault.Configured())

	seoImage := stack.imageRepo.seed(domain.SiteImage{Purpose: domain.SiteImagePurposeSEOOG})
	contactImage := stack.imageRepo.seed(domain.SiteImage{Purpose: domain.SiteImagePurposeContactQR})
	savedSEO, err := stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{
		Title:       "Example",
		Description: "Description",
		Keywords:    "api,gateway",
		OGImageID:   seoImage.ID,
	})
	require.NoError(t, err)
	require.True(t, savedSEO.Configured())
	require.Equal(t, 2, updates)

	loadedSEO, err := stack.customization.GetSEO(ctx)
	require.NoError(t, err)
	require.Equal(t, savedSEO, loadedSEO)

	_, err = stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{OGImageID: contactImage.ID})
	require.ErrorIs(t, err, domain.ErrSiteSEOImageInvalid)
	require.Equal(t, "og_image_id", infraerrors.FromError(err).Metadata["field"])

	missingSEO := domain.SiteSEOConfig{OGImageID: 999}
	_, err = stack.customization.SaveSEO(ctx, missingSEO)
	require.ErrorIs(t, err, domain.ErrSiteSEOImageInvalid)

	stillSavedSEO, err := stack.customization.GetSEO(ctx)
	require.NoError(t, err)
	require.Equal(t, savedSEO, stillSavedSEO)
	require.Equal(t, 2, updates)

	_, err = stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{Title: strings.Repeat("a", domain.SiteSEOTitleMaxLen+1)})
	require.ErrorIs(t, err, domain.ErrSiteSEOInvalid)

	stack.settingsRepo.setErr = errors.New("database unavailable")
	_, err = stack.customization.SaveFooter(ctx, domain.SiteFooterConfig{BrandLine: "x"})
	require.Error(t, err)
	require.Equal(t, 2, updates)
}

func TestSettingServiceSiteParsersAndBaseURL(t *testing.T) {
	ctx := context.Background()

	require.Empty(t, ParseSiteContactEntries(""))
	require.Empty(t, ParseSiteContactEntries("not-json"))
	require.Empty(t, ParseSiteContactEntries("null"))
	require.Equal(t, "a", ParseSiteContactEntries(
		`[{"id":"b","sort_order":2},{"id":"a","sort_order":1}]`,
	)[0].ID)
	require.Empty(t, ParseSiteHeaderNavLinks("{"))
	require.Equal(t, domain.SiteFooterConfig{}, ParseSiteFooterConfig(""))
	require.Equal(t, domain.SiteSEOConfig{}, ParseSiteSEOConfig(""))
	require.Equal(t, int64(0), ParseSiteSEOConfig(`{"og_image_id":-9}`).OGImageID)

	cfg := &config.Config{}
	cfg.Server.FrontendURL = " https://cfg.example.com/ "
	repo := newSiteTestSettingRepo(nil)
	svc := NewSettingService(repo, cfg)
	require.Equal(t, "https://cfg.example.com", svc.GetSiteBaseURL(ctx))

	repo.setValue("frontend_url", " https://db.example.com/prefix/ ")
	require.Equal(t, "https://db.example.com/prefix", svc.GetSiteBaseURL(ctx))
	repo.setValue("frontend_url", "   ")
	require.Equal(t, "https://cfg.example.com", svc.GetSiteBaseURL(ctx))

	require.Equal(t, 20, svc.GetCustomPageMaxItems(ctx))
	repo.setValue("custom_page_max_items", "35")
	require.Equal(t, 35, svc.GetCustomPageMaxItems(ctx))
	repo.setValue("custom_page_max_items", "0")
	require.Equal(t, 20, svc.GetCustomPageMaxItems(ctx))
	repo.setValue("custom_page_max_items", "not-a-number")
	require.Equal(t, 20, svc.GetCustomPageMaxItems(ctx))

	entries, err := svc.GetSiteContactEntries(ctx)
	require.NoError(t, err)
	require.Empty(t, entries)
	links, err := svc.GetSiteHeaderNavLinks(ctx)
	require.NoError(t, err)
	require.Empty(t, links)
}

func TestSettingServiceApplySiteSEOToHTML(t *testing.T) {
	ctx := context.Background()
	repo := newSiteTestSettingRepo(map[string]string{
		"site_name":             "MySite",
		"site_seo_config":       `{"title":"SEO Title","description":"SEO Description","keywords":"k1,k2","og_image_id":9}`,
		"frontend_url":          "https://public.example.com/",
		"site_contact_entries":  `[]`,
		"site_header_nav_links": `[]`,
	})
	svc := NewSettingService(repo, &config.Config{})

	baseHTML := []byte(`<html><head><title>MySite - AI API Gateway</title></head><body></body></html>`)
	out, err := svc.ApplySiteSEOToHTML(ctx, baseHTML)
	require.NoError(t, err)
	text := string(out)
	require.Contains(t, text, "<title>SEO Title</title>")
	require.Contains(t, text, `<meta name="description" content="SEO Description">`)
	require.Contains(t, text, `<meta property="og:image" content="https://public.example.com/api/v1/site/images/9">`)

	repo.setValue("site_seo_config", `{"title":"","description":"","keywords":"","title_en":"","description_en":"","og_image_id":0}`)
	unchanged, err := svc.ApplySiteSEOToHTML(ctx, baseHTML)
	require.NoError(t, err)
	require.Equal(t, string(baseHTML), string(unchanged))

	injection, err := svc.GetSiteSEOInjection(ctx)
	require.NoError(t, err)
	require.False(t, injection.Config.Configured())
	require.Equal(t, "MySite", injection.SiteName)
	require.Equal(t, "https://public.example.com", injection.BaseURL)
}
