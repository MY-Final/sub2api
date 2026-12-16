package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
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

type SiteContactEntriesResponse struct {
	Items []SiteContactEntry `json:"items"`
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

type SiteHeaderNavLinksResponse struct {
	Items []SiteHeaderNavLink `json:"items"`
}

type SiteFooterConfig struct {
	Configured    bool   `json:"configured"`
	BrandLine     string `json:"brand_line"`
	CopyrightLine string `json:"copyright_line"`
	NoticeLine    string `json:"notice_line"`
}

type SiteSEOConfig struct {
	Configured    bool   `json:"configured"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Keywords      string `json:"keywords"`
	TitleEN       string `json:"title_en"`
	DescriptionEN string `json:"description_en"`
	OGImageID     int64  `json:"og_image_id"`
	OGImageURL    string `json:"og_image_url"`
}

type SiteImage struct {
	ID          int64     `json:"id"`
	Purpose     string    `json:"purpose"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	CreatedAt   time.Time `json:"created_at"`
}

func SiteContactEntriesFromDomain(items []domain.SiteContactEntry) []SiteContactEntry {
	out := make([]SiteContactEntry, 0, len(items))
	for i := range items {
		out = append(out, SiteContactEntry{
			ID:        items[i].ID,
			Type:      items[i].Type,
			Label:     items[i].Label,
			Value:     items[i].Value,
			QRImageID: items[i].QRImageID,
			SortOrder: items[i].SortOrder,
			Enabled:   items[i].Enabled,
		})
	}
	return out
}

func SiteContactEntriesToDomain(items []SiteContactEntry) []domain.SiteContactEntry {
	out := make([]domain.SiteContactEntry, 0, len(items))
	for i := range items {
		out = append(out, domain.SiteContactEntry{
			ID:        items[i].ID,
			Type:      items[i].Type,
			Label:     items[i].Label,
			Value:     items[i].Value,
			QRImageID: items[i].QRImageID,
			SortOrder: items[i].SortOrder,
			Enabled:   items[i].Enabled,
		})
	}
	return out
}

func SiteHeaderNavLinksFromDomain(items []domain.SiteHeaderNavLink) []SiteHeaderNavLink {
	out := make([]SiteHeaderNavLink, 0, len(items))
	for i := range items {
		out = append(out, SiteHeaderNavLink{
			ID:            items[i].ID,
			Title:         items[i].Title,
			URL:           items[i].URL,
			Icon:          items[i].Icon,
			OpenInNewTab:  items[i].OpenInNewTab,
			PublicVisible: items[i].PublicVisible,
			SortOrder:     items[i].SortOrder,
			Enabled:       items[i].Enabled,
		})
	}
	return out
}

func SiteHeaderNavLinksToDomain(items []SiteHeaderNavLink) []domain.SiteHeaderNavLink {
	out := make([]domain.SiteHeaderNavLink, 0, len(items))
	for i := range items {
		out = append(out, domain.SiteHeaderNavLink{
			ID:            items[i].ID,
			Title:         items[i].Title,
			URL:           items[i].URL,
			Icon:          items[i].Icon,
			OpenInNewTab:  items[i].OpenInNewTab,
			PublicVisible: items[i].PublicVisible,
			SortOrder:     items[i].SortOrder,
			Enabled:       items[i].Enabled,
		})
	}
	return out
}

func SiteFooterConfigFromDomain(config domain.SiteFooterConfig) SiteFooterConfig {
	return SiteFooterConfig{
		Configured:    config.Configured(),
		BrandLine:     config.BrandLine,
		CopyrightLine: config.CopyrightLine,
		NoticeLine:    config.NoticeLine,
	}
}

func SiteFooterConfigToDomain(config SiteFooterConfig) domain.SiteFooterConfig {
	return domain.SiteFooterConfig{
		BrandLine:     config.BrandLine,
		CopyrightLine: config.CopyrightLine,
		NoticeLine:    config.NoticeLine,
	}
}

func SiteSEOConfigFromDomain(config domain.SiteSEOConfig) SiteSEOConfig {
	return SiteSEOConfig{
		Configured:    config.Configured(),
		Title:         config.Title,
		Description:   config.Description,
		Keywords:      config.Keywords,
		TitleEN:       config.TitleEN,
		DescriptionEN: config.DescriptionEN,
		OGImageID:     config.OGImageID,
		OGImageURL:    domain.SiteImagePublicPath(config.OGImageID),
	}
}

func SiteSEOConfigToDomain(config SiteSEOConfig) domain.SiteSEOConfig {
	return domain.SiteSEOConfig{
		Title:         config.Title,
		Description:   config.Description,
		Keywords:      config.Keywords,
		TitleEN:       config.TitleEN,
		DescriptionEN: config.DescriptionEN,
		OGImageID:     config.OGImageID,
	}
}

func SiteImageFromDomain(image *domain.SiteImage) *SiteImage {
	if image == nil {
		return nil
	}
	return &SiteImage{
		ID:          image.ID,
		Purpose:     image.Purpose,
		ContentType: image.ContentType,
		Size:        image.Size,
		Width:       image.Width,
		Height:      image.Height,
		CreatedAt:   image.CreatedAt,
	}
}
