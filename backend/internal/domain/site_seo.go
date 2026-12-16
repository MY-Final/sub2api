package domain

import (
	"bytes"
	"encoding/xml"
	htmlpkg "html"
	"net/url"
	"strconv"
	"strings"
)

const (
	SiteRobotsContentType  = "text/plain; charset=utf-8"
	SiteSitemapContentType = "application/xml; charset=utf-8"
)

var siteRobotsDisallowedPaths = []string{
	"/admin",
	"/api/",
	"/auth/",
	"/login",
	"/register",
	"/forgot-password",
	"/email-verify",
	"/payment/",
}

func NormalizeSiteBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || containsControlChar(trimmed) {
		return ""
	}
	return strings.TrimRight(trimmed, "/")
}

func SiteImagePublicPath(imageID int64) string {
	if imageID <= 0 {
		return ""
	}
	return "/api/v1/site/images/" + strconv.FormatInt(imageID, 10)
}

func SiteImageAbsoluteURL(baseURL string, imageID int64) string {
	path := SiteImagePublicPath(imageID)
	if path == "" {
		return ""
	}
	base := NormalizeSiteBaseURL(baseURL)
	if base == "" {
		return ""
	}
	parsed, err := url.Parse(base)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.Hostname() == "" || parsed.User != nil {
		return ""
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return ""
	}
	return base + path
}

func RenderRobotsTxt(baseURL string) []byte {
	base := NormalizeSiteBaseURL(baseURL)
	var builder strings.Builder
	builder.WriteString("User-agent: *\n")
	for _, path := range siteRobotsDisallowedPaths {
		builder.WriteString("Disallow: ")
		builder.WriteString(path)
		builder.WriteByte('\n')
	}
	builder.WriteByte('\n')
	builder.WriteString("Sitemap: ")
	builder.WriteString(base)
	builder.WriteString("/sitemap.xml\n")
	return []byte(builder.String())
}

func RenderSitemapXML(baseURL string) []byte {
	base := NormalizeSiteBaseURL(baseURL)
	locations := []string{base + "/", base + "/model-plaza"}

	var builder strings.Builder
	builder.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	builder.WriteString("<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, location := range locations {
		builder.WriteString("  <url>\n    <loc>")
		_ = xml.EscapeText(&builder, []byte(location))
		builder.WriteString("</loc>\n  </url>\n")
	}
	builder.WriteString("</urlset>\n")
	return []byte(builder.String())
}

func ApplySiteSEOToHTML(html []byte, config SiteSEOConfig, siteName, baseURL string) []byte {
	if !config.Configured() {
		return html
	}

	result := html
	currentTitle := extractSiteHTMLTitle(result)
	if strings.TrimSpace(currentTitle) == "" && strings.TrimSpace(siteName) != "" {
		currentTitle = strings.TrimSpace(siteName) + " - AI API Gateway"
	}
	if config.Title != "" {
		result = replaceSiteHTMLTitle(result, config.Title)
		currentTitle = config.Title
	}

	var tags strings.Builder
	if config.Description != "" {
		writeSiteMetaTag(&tags, "name", "description", config.Description)
	}
	if config.Keywords != "" {
		writeSiteMetaTag(&tags, "name", "keywords", config.Keywords)
	}
	if strings.TrimSpace(currentTitle) != "" {
		writeSiteMetaTag(&tags, "property", "og:title", currentTitle)
	}
	if config.Description != "" {
		writeSiteMetaTag(&tags, "property", "og:description", config.Description)
	}
	if absoluteImageURL := SiteImageAbsoluteURL(baseURL, config.OGImageID); absoluteImageURL != "" {
		writeSiteMetaTag(&tags, "property", "og:image", absoluteImageURL)
	}
	if tags.Len() == 0 {
		return result
	}

	headClose := []byte("</head>")
	index := bytes.Index(result, headClose)
	if index < 0 {
		return result
	}
	injection := []byte(tags.String())
	out := make([]byte, 0, len(result)+len(injection))
	out = append(out, result[:index]...)
	out = append(out, injection...)
	out = append(out, result[index:]...)
	return out
}

func writeSiteMetaTag(builder *strings.Builder, attribute, key, content string) {
	builder.WriteString(`<meta `)
	builder.WriteString(attribute)
	builder.WriteString(`="`)
	builder.WriteString(htmlpkg.EscapeString(key))
	builder.WriteString(`" content="`)
	builder.WriteString(htmlpkg.EscapeString(content))
	builder.WriteString(`">`)
}

func extractSiteHTMLTitle(html []byte) string {
	titleStart := bytes.Index(html, []byte("<title>"))
	titleEnd := bytes.Index(html, []byte("</title>"))
	if titleStart < 0 || titleEnd < 0 || titleEnd <= titleStart {
		return ""
	}
	return strings.TrimSpace(string(html[titleStart+len("<title>") : titleEnd]))
}

func replaceSiteHTMLTitle(html []byte, title string) []byte {
	titleStart := bytes.Index(html, []byte("<title>"))
	titleEnd := bytes.Index(html, []byte("</title>"))
	if titleStart < 0 || titleEnd < 0 || titleEnd <= titleStart {
		return html
	}
	replacement := []byte("<title>" + htmlpkg.EscapeString(title) + "</title>")
	out := make([]byte, 0, len(html)-titleEnd+len(replacement))
	out = append(out, html[:titleStart]...)
	out = append(out, replacement...)
	out = append(out, html[titleEnd+len("</title>"):]...)
	return out
}
