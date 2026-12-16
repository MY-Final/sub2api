package domain

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SiteContactEntryMaxItems      = 20
	SiteContactEntryIDMaxLen      = 64
	SiteContactEntryLabelMaxLen   = 50
	SiteContactEntryValueMaxLen   = 2048
	SiteHeaderNavLinkMaxItems     = 20
	SiteHeaderNavLinkTitleMaxLen  = 50
	SiteHeaderNavLinkURLMaxLen    = 2048
	SiteHeaderNavLinkIconMaxLen   = 32
	SiteFooterBrandMaxLen         = 100
	SiteFooterCopyrightMaxLen     = 200
	SiteFooterNoticeMaxLen        = 500
	SiteSEOTitleMaxLen            = 120
	SiteSEODescriptionMaxLen      = 500
	SiteSEOKeywordsMaxLen         = 500
	SiteSEOTitleENMaxLen          = 160
	SiteSEODescriptionENMaxLen    = 500
	SiteCustomPageDefaultMaxItems = 20
	SiteCustomPageMinMaxItems     = 1
	SiteCustomPageMaxMaxItems     = 100
	SiteImagePurposeContactQR     = "contact_qr"
	SiteImagePurposeSEOOG         = "seo_og"
	SiteImageCleanupGrace         = time.Hour
	SiteImageCleanupBatchSize     = 100
	SiteImageCleanupTimeout       = 5 * time.Minute
)

var (
	ErrSiteContactEntryLimitExceeded = infraerrors.BadRequest(
		"SITE_CONTACT_ENTRY_LIMIT_EXCEEDED",
		"at most 20 contact entries are allowed",
	)
	ErrSiteContactEntryInvalid = infraerrors.BadRequest(
		"SITE_CONTACT_ENTRY_INVALID",
		"contact entry is invalid",
	)
	ErrSiteContactQRImageInvalid = infraerrors.BadRequest(
		"SITE_CONTACT_QR_IMAGE_INVALID",
		"contact QR image is invalid",
	)
	ErrSiteHeaderNavLinkLimitExceeded = infraerrors.BadRequest(
		"SITE_HEADER_NAV_LINK_LIMIT_EXCEEDED",
		"at most 20 header navigation links are allowed",
	)
	ErrSiteHeaderNavLinkInvalid = infraerrors.BadRequest(
		"SITE_HEADER_NAV_LINK_INVALID",
		"header navigation link is invalid",
	)
	ErrSiteHeaderNavLinkURLInvalid = infraerrors.BadRequest(
		"SITE_HEADER_NAV_LINK_URL_INVALID",
		"header navigation link URL must be an absolute http(s) URL without credentials",
	)
	ErrSiteHeaderNavLinkURLDuplicate = infraerrors.BadRequest(
		"SITE_HEADER_NAV_LINK_URL_DUPLICATE",
		"header navigation link URL must be unique",
	)
	ErrSiteFooterInvalid = infraerrors.BadRequest(
		"SITE_FOOTER_INVALID",
		"footer configuration is invalid",
	)
	ErrSiteSEOInvalid = infraerrors.BadRequest(
		"SITE_SEO_INVALID",
		"SEO configuration is invalid",
	)
	ErrSiteSEOImageInvalid = infraerrors.BadRequest(
		"SITE_SEO_IMAGE_INVALID",
		"SEO share image is invalid",
	)
	ErrSiteImagePurposeInvalid = infraerrors.BadRequest(
		"SITE_IMAGE_PURPOSE_INVALID",
		"site image purpose must be contact_qr or seo_og",
	)
	ErrSiteImageInvalid = infraerrors.BadRequest(
		"SITE_IMAGE_INVALID",
		"choose a PNG or JPEG image up to 5 MB and 40 million pixels",
	)
	ErrSiteImageRequestTooLarge = infraerrors.New(
		http.StatusRequestEntityTooLarge,
		"SITE_IMAGE_REQUEST_TOO_LARGE",
		"site image upload request is too large",
	)
	ErrSiteImageNotFound = infraerrors.NotFound(
		"SITE_IMAGE_NOT_FOUND",
		"site image not found",
	)
	ErrSiteImageStorageUnavailable = infraerrors.ServiceUnavailable(
		"SITE_IMAGE_STORAGE_UNAVAILABLE",
		"site image storage is unavailable",
	)
	ErrCustomPageConfigInvalid = infraerrors.BadRequest(
		"CUSTOM_PAGE_CONFIG_INVALID",
		"custom page configuration is invalid",
	)
	ErrCustomPageLimitExceeded = infraerrors.BadRequest(
		"CUSTOM_PAGE_LIMIT_EXCEEDED",
		"custom page count exceeds the configured limit",
	)
	ErrCustomPageURLInvalid = infraerrors.BadRequest(
		"CUSTOM_PAGE_URL_INVALID",
		"custom page URL must be an absolute http(s) URL without credentials or md:<slug>",
	)
	ErrCustomPageURLDuplicate = infraerrors.BadRequest(
		"CUSTOM_PAGE_URL_DUPLICATE",
		"custom page URL must be unique",
	)
	ErrCustomPageSlugDuplicate = infraerrors.BadRequest(
		"CUSTOM_PAGE_SLUG_DUPLICATE",
		"custom page slug must be unique",
	)
	ErrCustomPageIconInvalid = infraerrors.BadRequest(
		"CUSTOM_PAGE_ICON_INVALID",
		"custom page icon is invalid",
	)
)

type SiteContactEntry struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	QRImageID *int64 `json:"qr_image_id"`
	SortOrder int    `json:"sort_order"`
	Enabled   bool   `json:"enabled"`
}

type SiteHeaderNavLink struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	Icon          string `json:"icon"`
	OpenInNewTab  bool   `json:"open_in_new_tab"`
	PublicVisible bool   `json:"public_visible"`
	SortOrder     int    `json:"sort_order"`
	Enabled       bool   `json:"enabled"`
}

type SiteFooterConfig struct {
	BrandLine     string `json:"brand_line"`
	CopyrightLine string `json:"copyright_line"`
	NoticeLine    string `json:"notice_line"`
}

func (c SiteFooterConfig) Configured() bool {
	return c.BrandLine != "" || c.CopyrightLine != "" || c.NoticeLine != ""
}

type SiteSEOConfig struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	Keywords      string `json:"keywords"`
	TitleEN       string `json:"title_en"`
	DescriptionEN string `json:"description_en"`
	OGImageID     int64  `json:"og_image_id"`
}

func (c SiteSEOConfig) Configured() bool {
	return c.Title != "" || c.Description != "" || c.Keywords != "" ||
		c.TitleEN != "" || c.DescriptionEN != "" || c.OGImageID > 0
}

type SiteImage struct {
	ID          int64
	Purpose     string
	ObjectKey   string
	ContentType string
	Size        int64
	Width       int
	Height      int
	CreatedAt   time.Time
}

type SiteImageContent struct {
	Image       SiteImage
	Data        []byte
	ContentType string
}

type CustomPageItem struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	IconSVG        string `json:"icon_svg"`
	IconName       string `json:"icon_name,omitempty"`
	URL            string `json:"url"`
	PageSlug       string `json:"page_slug,omitempty"`
	Visibility     string `json:"visibility"`
	SortOrder      int    `json:"sort_order"`
	HideOpenButton bool   `json:"hide_open_button,omitempty"`
	ExternalEmbed  bool   `json:"external_embed"`
}

func ValidateSiteContactEntries(entries []SiteContactEntry) ([]SiteContactEntry, error) {
	if len(entries) > SiteContactEntryMaxItems {
		return nil, ErrSiteContactEntryLimitExceeded
	}
	normalized := make([]SiteContactEntry, 0, len(entries))
	seenIDs := make(map[string]struct{}, len(entries))
	for index, entry := range entries {
		if containsControlChar(entry.ID) {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "id", index)
		}
		if containsControlChar(entry.Type) {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "type", index)
		}
		if containsControlChar(entry.Label) {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "label", index)
		}
		if containsControlChar(entry.Value) {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "value", index)
		}
		entry.ID = strings.TrimSpace(entry.ID)
		if entry.ID == "" || utf8.RuneCountInString(entry.ID) > SiteContactEntryIDMaxLen {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "id", index)
		}
		if _, exists := seenIDs[entry.ID]; exists {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "id", index)
		}
		seenIDs[entry.ID] = struct{}{}

		entry.Type = strings.ToLower(strings.TrimSpace(entry.Type))
		if entry.Type != "link" && entry.Type != "text" {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "type", index)
		}
		entry.Label = strings.TrimSpace(entry.Label)
		if err := validateSingleLineText(entry.Label, 1, SiteContactEntryLabelMaxLen); err != nil {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "label", index)
		}

		rawValue := strings.TrimSpace(entry.Value)
		if err := validateSingleLineText(rawValue, 1, SiteContactEntryValueMaxLen); err != nil {
			return nil, siteInvalidField(ErrSiteContactEntryInvalid, "value", index)
		}
		if entry.Type == "link" {
			normalizedURL, err := normalizeSiteExternalURL(rawValue)
			if err != nil {
				return nil, siteInvalidField(ErrSiteContactEntryInvalid, "value", index)
			}
			entry.Value = normalizedURL
		} else {
			entry.Value = rawValue
		}

		if entry.QRImageID != nil {
			if *entry.QRImageID < 0 {
				return nil, siteInvalidField(ErrSiteContactEntryInvalid, "qr_image_id", index)
			}
			if *entry.QRImageID == 0 {
				entry.QRImageID = nil
			}
		}
		entry.SortOrder = index
		normalized = append(normalized, entry)
	}
	return normalized, nil
}

func ValidateSiteHeaderNavLinks(links []SiteHeaderNavLink) ([]SiteHeaderNavLink, error) {
	if len(links) > SiteHeaderNavLinkMaxItems {
		return nil, ErrSiteHeaderNavLinkLimitExceeded
	}
	normalized := make([]SiteHeaderNavLink, 0, len(links))
	seenIDs := make(map[string]struct{}, len(links))
	seenURLs := make(map[string]struct{}, len(links))
	for index, link := range links {
		if containsControlChar(link.ID) {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "id", index)
		}
		if containsControlChar(link.Title) {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "title", index)
		}
		if containsControlChar(link.URL) {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkURLInvalid, "url", index)
		}
		if containsControlChar(link.Icon) {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "icon", index)
		}
		link.ID = strings.TrimSpace(link.ID)
		if link.ID == "" || utf8.RuneCountInString(link.ID) > SiteContactEntryIDMaxLen {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "id", index)
		}
		if _, exists := seenIDs[link.ID]; exists {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "id", index)
		}
		seenIDs[link.ID] = struct{}{}

		link.Title = strings.TrimSpace(link.Title)
		if err := validateSingleLineText(link.Title, 1, SiteHeaderNavLinkTitleMaxLen); err != nil {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "title", index)
		}
		rawURL := strings.TrimSpace(link.URL)
		if utf8.RuneCountInString(rawURL) > SiteHeaderNavLinkURLMaxLen {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkURLInvalid, "url", index)
		}
		normalizedURL, err := normalizeSiteExternalURL(rawURL)
		if err != nil {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkURLInvalid, "url", index)
		}
		if _, exists := seenURLs[normalizedURL]; exists {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkURLDuplicate, "url", index)
		}
		seenURLs[normalizedURL] = struct{}{}
		link.URL = normalizedURL

		link.Icon = strings.TrimSpace(link.Icon)
		if link.Icon != "" && !IsAllowedSiteIconName(link.Icon) {
			return nil, siteInvalidField(ErrSiteHeaderNavLinkInvalid, "icon", index)
		}
		link.SortOrder = index
		normalized = append(normalized, link)
	}
	return normalized, nil
}

func ValidateSiteFooterConfig(config SiteFooterConfig) (SiteFooterConfig, error) {
	var ok bool
	if config.BrandLine, ok = normalizeOptionalSingleLineText(config.BrandLine, SiteFooterBrandMaxLen); !ok {
		return SiteFooterConfig{}, fieldError(ErrSiteFooterInvalid, "brand_line")
	}
	if config.CopyrightLine, ok = normalizeOptionalSingleLineText(config.CopyrightLine, SiteFooterCopyrightMaxLen); !ok {
		return SiteFooterConfig{}, fieldError(ErrSiteFooterInvalid, "copyright_line")
	}
	if config.NoticeLine, ok = normalizeOptionalSingleLineText(config.NoticeLine, SiteFooterNoticeMaxLen); !ok {
		return SiteFooterConfig{}, fieldError(ErrSiteFooterInvalid, "notice_line")
	}
	return config, nil
}

func ValidateSiteSEOConfig(config SiteSEOConfig) (SiteSEOConfig, error) {
	for _, field := range []struct {
		name  string
		value *string
		max   int
	}{
		{"title", &config.Title, SiteSEOTitleMaxLen},
		{"description", &config.Description, SiteSEODescriptionMaxLen},
		{"keywords", &config.Keywords, SiteSEOKeywordsMaxLen},
		{"title_en", &config.TitleEN, SiteSEOTitleENMaxLen},
		{"description_en", &config.DescriptionEN, SiteSEODescriptionENMaxLen},
	} {
		normalized, ok := normalizeOptionalSingleLineText(*field.value, field.max)
		if !ok {
			return SiteSEOConfig{}, fieldError(ErrSiteSEOInvalid, field.name)
		}
		*field.value = normalized
	}
	if config.OGImageID < 0 {
		return SiteSEOConfig{}, fieldError(ErrSiteSEOInvalid, "og_image_id")
	}
	return config, nil
}

func ValidateCustomPageMaxItems(value int) (int, error) {
	if value < SiteCustomPageMinMaxItems || value > SiteCustomPageMaxMaxItems {
		return 0, fieldError(ErrCustomPageConfigInvalid, "custom_page_max_items")
	}
	return value, nil
}

func ParseCustomPageMaxItems(raw string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return SiteCustomPageDefaultMaxItems
	}
	normalized, err := ValidateCustomPageMaxItems(parsed)
	if err != nil {
		return SiteCustomPageDefaultMaxItems
	}
	return normalized
}

func ValidateCustomPageItems(items []CustomPageItem, maxItems int) ([]CustomPageItem, error) {
	limit, err := ValidateCustomPageMaxItems(maxItems)
	if err != nil {
		return nil, err
	}
	if len(items) > limit {
		return nil, ErrCustomPageLimitExceeded.WithMetadata(map[string]string{
			"max_items": strconv.Itoa(limit),
		})
	}

	normalized := make([]CustomPageItem, 0, len(items))
	seenIDs := make(map[string]struct{}, len(items))
	seenURLs := make(map[string]struct{}, len(items))
	seenSlugs := make(map[string]struct{}, len(items))
	for index, item := range items {
		if containsControlChar(item.ID) {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "id", index)
		}
		if containsControlChar(item.Label) {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "label", index)
		}
		if containsControlChar(item.IconName) {
			return nil, siteInvalidField(ErrCustomPageIconInvalid, "icon_name", index)
		}
		if containsControlChar(item.URL) {
			return nil, siteInvalidField(ErrCustomPageURLInvalid, "url", index)
		}
		if containsControlChar(item.PageSlug) {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "page_slug", index)
		}
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" || len(item.ID) > 32 || !isCustomPageID(item.ID) {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "id", index)
		}
		if _, exists := seenIDs[item.ID]; exists {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "id", index)
		}
		seenIDs[item.ID] = struct{}{}

		item.Label = strings.TrimSpace(item.Label)
		if err := validateSingleLineText(item.Label, 1, 50); err != nil {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "label", index)
		}
		if len(item.IconSVG) > 10*1024 {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "icon_svg", index)
		}
		item.IconName = strings.TrimSpace(item.IconName)
		if item.IconName != "" && !IsAllowedSiteIconName(item.IconName) {
			return nil, siteInvalidField(ErrCustomPageIconInvalid, "icon_name", index)
		}
		if item.Visibility != "user" && item.Visibility != "admin" {
			return nil, siteInvalidField(ErrCustomPageConfigInvalid, "visibility", index)
		}

		rawURL := strings.TrimSpace(item.URL)
		if rawURL == "" || utf8.RuneCountInString(rawURL) > 2048 || containsControlChar(rawURL) {
			return nil, siteInvalidField(ErrCustomPageURLInvalid, "url", index)
		}
		var normalizedURL, duplicateKey string
		if strings.HasPrefix(rawURL, "md:") {
			slug := strings.TrimSpace(strings.TrimPrefix(rawURL, "md:"))
			if slug == "" || containsControlChar(slug) {
				return nil, siteInvalidField(ErrCustomPageURLInvalid, "url", index)
			}
			normalizedURL = "md:" + slug
			duplicateKey = "md:" + strings.ToLower(slug)
		} else {
			parsedURL, normalizeErr := normalizeSiteExternalURL(rawURL)
			if normalizeErr != nil {
				return nil, siteInvalidField(ErrCustomPageURLInvalid, "url", index)
			}
			normalizedURL = parsedURL
			duplicateKey = parsedURL
		}
		if _, exists := seenURLs[duplicateKey]; exists {
			return nil, siteInvalidField(ErrCustomPageURLDuplicate, "url", index)
		}
		seenURLs[duplicateKey] = struct{}{}
		item.URL = normalizedURL

		item.PageSlug = strings.TrimSpace(item.PageSlug)
		if item.PageSlug != "" {
			if utf8.RuneCountInString(item.PageSlug) > 128 || containsControlChar(item.PageSlug) {
				return nil, siteInvalidField(ErrCustomPageConfigInvalid, "page_slug", index)
			}
			slugKey := strings.ToLower(item.PageSlug)
			if _, exists := seenSlugs[slugKey]; exists {
				return nil, siteInvalidField(ErrCustomPageSlugDuplicate, "page_slug", index)
			}
			seenSlugs[slugKey] = struct{}{}
		}
		item.SortOrder = index
		normalized = append(normalized, item)
	}
	return normalized, nil
}

func IsAllowedSiteIconName(name string) bool {
	_, ok := allowedSiteIconNames[name]
	return ok
}

func IsValidSiteImagePurpose(purpose string) bool {
	return purpose == SiteImagePurposeContactQR || purpose == SiteImagePurposeSEOOG
}

func siteInvalidField(base *infraerrors.ApplicationError, field string, index int) error {
	return base.WithMetadata(map[string]string{
		"field": field,
		"index": strconv.Itoa(index),
	})
}

func fieldError(base *infraerrors.ApplicationError, field string) error {
	return base.WithMetadata(map[string]string{"field": field})
}

func validateSingleLineText(value string, minRunes, maxRunes int) error {
	if containsControlChar(value) {
		return ErrSiteContactEntryInvalid
	}
	count := utf8.RuneCountInString(value)
	if count < minRunes || count > maxRunes {
		return ErrSiteContactEntryInvalid
	}
	return nil
}

func normalizeOptionalSingleLineText(raw string, maxRunes int) (string, bool) {
	if containsControlChar(raw) {
		return "", false
	}
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxRunes {
		return "", false
	}
	return trimmed, true
}

func containsControlChar(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func normalizeSiteExternalURL(raw string) (string, error) {
	if raw == "" || containsControlChar(raw) {
		return "", ErrSiteHeaderNavLinkURLInvalid
	}
	parsed, err := url.Parse(raw)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.Hostname() == "" || parsed.User != nil {
		return "", ErrSiteHeaderNavLinkURLInvalid
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", ErrSiteHeaderNavLinkURLInvalid
	}
	parsed.Scheme = scheme
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String(), nil
}

func isCustomPageID(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

var allowedSiteIconNames = map[string]struct{}{
	"play":                {},
	"refresh":             {},
	"edit":                {},
	"trash":               {},
	"plus":                {},
	"search":              {},
	"more":                {},
	"chart":               {},
	"clock":               {},
	"link":                {},
	"sync":                {},
	"chevronDown":         {},
	"chevronRight":        {},
	"chevronLeft":         {},
	"check":               {},
	"x":                   {},
	"eye":                 {},
	"eyeOff":              {},
	"cog":                 {},
	"grid":                {},
	"chat":                {},
	"lightbulb":           {},
	"arrowRight":          {},
	"arrowLeft":           {},
	"arrowUp":             {},
	"arrowDown":           {},
	"arrowsUpDown":        {},
	"chevronUp":           {},
	"externalLink":        {},
	"checkCircle":         {},
	"xCircle":             {},
	"exclamationCircle":   {},
	"exclamationTriangle": {},
	"trophy":              {},
	"infoCircle":          {},
	"questionCircle":      {},
	"user":                {},
	"userCircle":          {},
	"userPlus":            {},
	"users":               {},
	"document":            {},
	"clipboard":           {},
	"copy":                {},
	"inbox":               {},
	"download":            {},
	"upload":              {},
	"filter":              {},
	"globe":               {},
	"sort":                {},
	"key":                 {},
	"lock":                {},
	"shield":              {},
	"menu":                {},
	"calendar":            {},
	"home":                {},
	"terminal":            {},
	"gift":                {},
	"creditCard":          {},
	"mail":                {},
	"chartBar":            {},
	"trendingUp":          {},
	"database":            {},
	"cube":                {},
	"bell":                {},
	"bolt":                {},
	"sparkles":            {},
	"cloud":               {},
	"server":              {},
	"sun":                 {},
	"moon":                {},
	"book":                {},
	"dollar":              {},
	"ban":                 {},
	"login":               {},
	"swap":                {},
	"beaker":              {},
	"cpu":                 {},
	"chatBubble":          {},
	"calculator":          {},
	"fire":                {},
	"badge":               {},
	"brain":               {},
	"bird":                {},
	"activity":            {},
	"mcp":                 {},
}
