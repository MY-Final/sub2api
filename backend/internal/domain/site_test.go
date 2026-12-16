package domain

import (
	"encoding/xml"
	"strings"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestValidateSiteContactEntriesNormalizesAndValidates(t *testing.T) {
	qrID := int64(5)
	zero := int64(0)
	entries, err := ValidateSiteContactEntries([]SiteContactEntry{
		{
			ID:        " contact-1 ",
			Type:      " LINK ",
			Label:     " 客服邮箱 ",
			Value:     " HTTPS://Example.COM/Support?x=1#top ",
			QRImageID: &qrID,
			SortOrder: 8,
			Enabled:   true,
		},
		{
			ID:        "contact-2",
			Type:      "text",
			Label:     "QQ",
			Value:     "123456",
			QRImageID: &zero,
			Enabled:   false,
		},
	})
	require.NoError(t, err)
	require.Len(t, entries, 2)
	require.Equal(t, "contact-1", entries[0].ID)
	require.Equal(t, "link", entries[0].Type)
	require.Equal(t, "客服邮箱", entries[0].Label)
	require.Equal(t, "https://example.com/Support?x=1#top", entries[0].Value)
	require.NotNil(t, entries[0].QRImageID)
	require.Equal(t, int64(5), *entries[0].QRImageID)
	require.Equal(t, 0, entries[0].SortOrder)
	require.Nil(t, entries[1].QRImageID)
	require.Equal(t, 1, entries[1].SortOrder)

	cases := []struct {
		name    string
		entries []SiteContactEntry
		reason  string
	}{
		{
			name: "rejects javascript link",
			entries: []SiteContactEntry{
				{ID: "a", Type: "link", Label: "x", Value: "javascript:alert(1)"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects data link",
			entries: []SiteContactEntry{
				{ID: "a", Type: "link", Label: "x", Value: "data:text/html,hi"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects credentials",
			entries: []SiteContactEntry{
				{ID: "a", Type: "link", Label: "x", Value: "https://user:pass@example.com"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects control chars in text",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: "x", Value: "line1\nline2"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects relative link",
			entries: []SiteContactEntry{
				{ID: "a", Type: "link", Label: "x", Value: "/support"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects unknown type",
			entries: []SiteContactEntry{
				{ID: "a", Type: "email", Label: "x", Value: "a@example.com"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects empty label",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: "  ", Value: "v"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects oversized label",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: strings.Repeat("a", 51), Value: "v"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects oversized value",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: "x", Value: strings.Repeat("v", 2049)},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects duplicate id",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: "x", Value: "1"},
				{ID: "a", Type: "text", Label: "y", Value: "2"},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
		{
			name: "rejects negative qr image id",
			entries: []SiteContactEntry{
				{ID: "a", Type: "text", Label: "x", Value: "1", QRImageID: int64Pointer(-1)},
			},
			reason: ErrSiteContactEntryInvalid.Reason,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateSiteContactEntries(tc.entries)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}

	tooMany := make([]SiteContactEntry, SiteContactEntryMaxItems+1)
	for i := range tooMany {
		tooMany[i] = SiteContactEntry{ID: "id", Type: "text", Label: "x", Value: "v"}
		tooMany[i].ID += string(rune('a' + i%26))
		if i >= 26 {
			tooMany[i].ID = "id-" + tooMany[i].ID
		}
	}
	_, err = ValidateSiteContactEntries(tooMany)
	require.ErrorIs(t, err, ErrSiteContactEntryLimitExceeded)
}

func TestValidateSiteHeaderNavLinks(t *testing.T) {
	links, err := ValidateSiteHeaderNavLinks([]SiteHeaderNavLink{
		{
			ID:            " docs ",
			Title:         " 文档 ",
			URL:           " HTTPS://Docs.Example.COM/guide?tab=1#intro ",
			Icon:          " book ",
			OpenInNewTab:  true,
			PublicVisible: true,
			SortOrder:     9,
			Enabled:       true,
		},
		{
			ID:    "status",
			Title: "状态",
			URL:   "https://status.example.com/",
			Icon:  "",
		},
	})
	require.NoError(t, err)
	require.Len(t, links, 2)
	require.Equal(t, "docs", links[0].ID)
	require.Equal(t, "文档", links[0].Title)
	require.Equal(t, "https://docs.example.com/guide?tab=1#intro", links[0].URL)
	require.Equal(t, "book", links[0].Icon)
	require.Equal(t, 0, links[0].SortOrder)
	require.Equal(t, 1, links[1].SortOrder)

	cases := []struct {
		name   string
		links  []SiteHeaderNavLink
		reason string
	}{
		{
			name: "duplicate url after normalization",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: "A", URL: "https://docs.example.com/x"},
				{ID: "b", Title: "B", URL: "HTTPS://DOCS.EXAMPLE.COM/x"},
			},
			reason: ErrSiteHeaderNavLinkURLDuplicate.Reason,
		},
		{
			name: "invalid protocol",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: "A", URL: "ftp://example.com"},
			},
			reason: ErrSiteHeaderNavLinkURLInvalid.Reason,
		},
		{
			name: "credentials rejected",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: "A", URL: "https://user:pass@example.com"},
			},
			reason: ErrSiteHeaderNavLinkURLInvalid.Reason,
		},
		{
			name: "newline rejected",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: "A", URL: "https://example.com/a\n"},
			},
			reason: ErrSiteHeaderNavLinkURLInvalid.Reason,
		},
		{
			name: "unknown icon rejected",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: "A", URL: "https://example.com", Icon: "not-a-real-icon"},
			},
			reason: ErrSiteHeaderNavLinkInvalid.Reason,
		},
		{
			name: "empty title rejected",
			links: []SiteHeaderNavLink{
				{ID: "a", Title: " ", URL: "https://example.com"},
			},
			reason: ErrSiteHeaderNavLinkInvalid.Reason,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateSiteHeaderNavLinks(tc.links)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}

	tooMany := make([]SiteHeaderNavLink, SiteHeaderNavLinkMaxItems+1)
	for i := range tooMany {
		tooMany[i] = SiteHeaderNavLink{
			ID:    "link-" + string(rune('a'+i%26)) + strings.Repeat("x", i/26),
			Title: "Link",
			URL:   "https://example.com/" + string(rune('a'+i%26)) + strings.Repeat("x", i/26),
		}
	}
	_, err = ValidateSiteHeaderNavLinks(tooMany)
	require.ErrorIs(t, err, ErrSiteHeaderNavLinkLimitExceeded)
}

func TestValidateSiteFooterAndSEOConfig(t *testing.T) {
	footer, err := ValidateSiteFooterConfig(SiteFooterConfig{
		BrandLine:     " Sub2API ",
		CopyrightLine: " © 2026 ",
		NoticeLine:    " 说明 ",
	})
	require.NoError(t, err)
	require.Equal(t, "Sub2API", footer.BrandLine)
	require.Equal(t, "© 2026", footer.CopyrightLine)
	require.Equal(t, "说明", footer.NoticeLine)
	require.True(t, footer.Configured())
	require.False(t, (SiteFooterConfig{}).Configured())

	_, err = ValidateSiteFooterConfig(SiteFooterConfig{BrandLine: strings.Repeat("a", SiteFooterBrandMaxLen+1)})
	require.Equal(t, ErrSiteFooterInvalid.Reason, infraerrors.Reason(err))
	_, err = ValidateSiteFooterConfig(SiteFooterConfig{NoticeLine: "line1\nline2"})
	require.Equal(t, ErrSiteFooterInvalid.Reason, infraerrors.Reason(err))
	_, err = ValidateSiteFooterConfig(SiteFooterConfig{CopyrightLine: strings.Repeat("a", SiteFooterCopyrightMaxLen+1)})
	require.Equal(t, ErrSiteFooterInvalid.Reason, infraerrors.Reason(err))

	seo, err := ValidateSiteSEOConfig(SiteSEOConfig{
		Title:         " Title ",
		Description:   " Desc ",
		Keywords:      " a,b ",
		TitleEN:       " Title EN ",
		DescriptionEN: " Desc EN ",
		OGImageID:     3,
	})
	require.NoError(t, err)
	require.Equal(t, "Title", seo.Title)
	require.Equal(t, "Desc", seo.Description)
	require.Equal(t, "a,b", seo.Keywords)
	require.Equal(t, "Title EN", seo.TitleEN)
	require.Equal(t, "Desc EN", seo.DescriptionEN)
	require.True(t, seo.Configured())
	require.False(t, (SiteSEOConfig{}).Configured())

	_, err = ValidateSiteSEOConfig(SiteSEOConfig{Title: strings.Repeat("a", SiteSEOTitleMaxLen+1)})
	require.Equal(t, ErrSiteSEOInvalid.Reason, infraerrors.Reason(err))
	_, err = ValidateSiteSEOConfig(SiteSEOConfig{DescriptionEN: "a\tb"})
	require.Equal(t, ErrSiteSEOInvalid.Reason, infraerrors.Reason(err))
	_, err = ValidateSiteSEOConfig(SiteSEOConfig{OGImageID: -1})
	require.Equal(t, ErrSiteSEOInvalid.Reason, infraerrors.Reason(err))
}

func TestValidateCustomPageItems(t *testing.T) {
	items, err := ValidateCustomPageItems([]CustomPageItem{
		{
			ID:             "docs",
			Label:          " 文档 ",
			IconName:       " book ",
			URL:            " HTTPS://Example.COM/docs?tab=1#intro ",
			PageSlug:       " docs ",
			Visibility:     "user",
			SortOrder:      5,
			HideOpenButton: true,
			ExternalEmbed:  true,
		},
		{
			ID:         "guide",
			Label:      "指南",
			IconSVG:    "<svg></svg>",
			URL:        "md:Getting-Started",
			PageSlug:   "guide",
			Visibility: "admin",
		},
	}, 20)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, "https://example.com/docs?tab=1#intro", items[0].URL)
	require.Equal(t, "book", items[0].IconName)
	require.Equal(t, 0, items[0].SortOrder)
	require.True(t, items[0].ExternalEmbed)
	require.Equal(t, "md:Getting-Started", items[1].URL)
	require.Equal(t, 1, items[1].SortOrder)
	require.False(t, items[1].ExternalEmbed)

	validFragment := []CustomPageItem{
		{ID: "a", Label: "A", URL: "https://example.com/a#one", Visibility: "user"},
		{ID: "b", Label: "B", URL: "https://example.com/a#two", Visibility: "user"},
	}
	_, err = ValidateCustomPageItems(validFragment, 20)
	require.NoError(t, err)

	cases := []struct {
		name   string
		items  []CustomPageItem
		limit  int
		reason string
	}{
		{
			name: "rejects credentials",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "https://user:pass@example.com", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLInvalid.Reason,
		},
		{
			name: "rejects javascript",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "javascript:alert(1)", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLInvalid.Reason,
		},
		{
			name: "rejects ftp",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "ftp://example.com", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLInvalid.Reason,
		},
		{
			name: "rejects duplicate normalized url",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "https://Example.com/page?q=1", Visibility: "user"},
				{ID: "b", Label: "B", URL: "https://example.com/page?q=1", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLDuplicate.Reason,
		},
		{
			name: "rejects duplicate normalized url with fragment",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "HTTPS://Example.com/page?q=1#section", Visibility: "user"},
				{ID: "b", Label: "B", URL: "https://example.com/page?q=1#section", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLDuplicate.Reason,
		},
		{
			name: "rejects duplicate markdown slug ignoring case",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "md:Terms", Visibility: "user"},
				{ID: "b", Label: "B", URL: "md:terms", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageURLDuplicate.Reason,
		},
		{
			name: "rejects duplicate page slug ignoring case",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "https://example.com/a", PageSlug: "Terms", Visibility: "user"},
				{ID: "b", Label: "B", URL: "https://example.com/b", PageSlug: "terms", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageSlugDuplicate.Reason,
		},
		{
			name: "rejects unknown icon",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "https://example.com", IconName: "unknown", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageIconInvalid.Reason,
		},
		{
			name: "rejects invalid id",
			items: []CustomPageItem{
				{ID: "bad id", Label: "A", URL: "https://example.com", Visibility: "user"},
			},
			limit:  20,
			reason: ErrCustomPageConfigInvalid.Reason,
		},
		{
			name: "enforces configured limit",
			items: []CustomPageItem{
				{ID: "a", Label: "A", URL: "https://example.com/a", Visibility: "user"},
				{ID: "b", Label: "B", URL: "https://example.com/b", Visibility: "user"},
			},
			limit:  1,
			reason: ErrCustomPageLimitExceeded.Reason,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateCustomPageItems(tc.items, tc.limit)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}

	_, err = ValidateCustomPageItems([]CustomPageItem{
		{ID: "a", Label: "A", URL: "https://example.com/a", Visibility: "user"},
	}, 0)
	require.ErrorIs(t, err, ErrCustomPageConfigInvalid)

	require.Equal(t, 20, ParseCustomPageMaxItems(""))
	require.Equal(t, 20, ParseCustomPageMaxItems("abc"))
	require.Equal(t, 20, ParseCustomPageMaxItems("0"))
	require.Equal(t, 20, ParseCustomPageMaxItems("101"))
	require.Equal(t, 35, ParseCustomPageMaxItems(" 35 "))
}

func TestSiteRobotsSitemapAndSEOInjection(t *testing.T) {
	robots := string(RenderRobotsTxt("https://example.com/"))
	require.Contains(t, robots, "User-agent: *\n")
	for _, path := range []string{
		"/admin", "/api/", "/auth/", "/login", "/register",
		"/forgot-password", "/email-verify", "/payment/",
	} {
		require.Contains(t, robots, "Disallow: "+path+"\n")
	}
	require.Contains(t, robots, "Sitemap: https://example.com/sitemap.xml\n")

	sitemap := RenderSitemapXML("https://example.com/")
	var parsed struct {
		Locations []string `xml:"url>loc"`
	}
	require.NoError(t, xml.Unmarshal(sitemap, &parsed))
	require.Equal(t, []string{"https://example.com/", "https://example.com/model-plaza"}, parsed.Locations)

	escaped := string(RenderSitemapXML("https://example.com/?a=1&b=2"))
	require.Contains(t, escaped, "https://example.com/?a=1&amp;b=2/model-plaza")

	require.Equal(t, "https://example.com/api/v1/site/images/7", SiteImageAbsoluteURL("https://example.com/", 7))
	require.Empty(t, SiteImageAbsoluteURL("", 7))
	require.Empty(t, SiteImageAbsoluteURL("javascript:alert(1)", 7))
	require.Empty(t, SiteImageAbsoluteURL("https://example.com", 0))

	baseHTML := []byte(`<html><head><title>Old Title</title></head><body></body></html>`)
	unchanged := ApplySiteSEOToHTML(baseHTML, SiteSEOConfig{}, "Site", "https://example.com")
	require.Equal(t, string(baseHTML), string(unchanged))

	configured := SiteSEOConfig{
		Title:       `New <Title>`,
		Description: `Desc "quoted"`,
		Keywords:    "api,gateway",
		OGImageID:   42,
	}
	out := string(ApplySiteSEOToHTML(baseHTML, configured, "Site", "https://example.com/"))
	require.Contains(t, out, `<title>New &lt;Title&gt;</title>`)
	require.NotContains(t, out, "Old Title")
	require.Contains(t, out, `<meta name="description" content="Desc &#34;quoted&#34;">`)
	require.Contains(t, out, `<meta name="keywords" content="api,gateway">`)
	require.Contains(t, out, `<meta property="og:title" content="New &lt;Title&gt;">`)
	require.Contains(t, out, `<meta property="og:description" content="Desc &#34;quoted&#34;">`)
	require.Contains(t, out, `<meta property="og:image" content="https://example.com/api/v1/site/images/42">`)
	require.Less(t, strings.Index(out, `<meta name="description"`), strings.Index(out, "</head>"))

	fallbackTitle := []byte(`<html><head><title>Site - AI API Gateway</title></head><body></body></html>`)
	out = string(ApplySiteSEOToHTML(fallbackTitle, SiteSEOConfig{Description: "Only description"}, "Site", ""))
	require.Contains(t, out, `<title>Site - AI API Gateway</title>`)
	require.Contains(t, out, `<meta property="og:title" content="Site - AI API Gateway">`)
	require.NotContains(t, out, "og:image")
}

func int64Pointer(value int64) *int64 {
	return &value
}
