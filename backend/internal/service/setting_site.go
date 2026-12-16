package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

func ParseSiteContactEntries(raw string) []domain.SiteContactEntry {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []domain.SiteContactEntry{}
	}
	var entries []domain.SiteContactEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return []domain.SiteContactEntry{}
	}
	if entries == nil {
		return []domain.SiteContactEntry{}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].SortOrder < entries[j].SortOrder
	})
	return entries
}

func ParseSiteHeaderNavLinks(raw string) []domain.SiteHeaderNavLink {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []domain.SiteHeaderNavLink{}
	}
	var links []domain.SiteHeaderNavLink
	if err := json.Unmarshal([]byte(raw), &links); err != nil {
		return []domain.SiteHeaderNavLink{}
	}
	if links == nil {
		return []domain.SiteHeaderNavLink{}
	}
	sort.SliceStable(links, func(i, j int) bool {
		return links[i].SortOrder < links[j].SortOrder
	})
	return links
}

func ParseSiteFooterConfig(raw string) domain.SiteFooterConfig {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return domain.SiteFooterConfig{}
	}
	var config domain.SiteFooterConfig
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return domain.SiteFooterConfig{}
	}
	return config
}

func ParseSiteSEOConfig(raw string) domain.SiteSEOConfig {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return domain.SiteSEOConfig{}
	}
	var config domain.SiteSEOConfig
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return domain.SiteSEOConfig{}
	}
	if config.OGImageID < 0 {
		config.OGImageID = 0
	}
	return config
}

func ParseCustomPageMaxItems(raw string) int {
	return domain.ParseCustomPageMaxItems(raw)
}

func (s *SettingService) GetSiteContactEntries(ctx context.Context) ([]domain.SiteContactEntry, error) {
	raw, ok, err := s.getSiteSettingValue(ctx, SettingKeySiteContactEntries)
	if err != nil {
		return nil, fmt.Errorf("get site contact entries: %w", err)
	}
	if !ok {
		return []domain.SiteContactEntry{}, nil
	}
	return ParseSiteContactEntries(raw), nil
}

func (s *SettingService) GetPublicSiteContactEntries(ctx context.Context) ([]domain.SiteContactEntry, error) {
	entries, err := s.GetSiteContactEntries(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SiteContactEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Enabled {
			out = append(out, entry)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SortOrder < out[j].SortOrder
	})
	return out, nil
}

func (s *SettingService) GetSiteHeaderNavLinks(ctx context.Context) ([]domain.SiteHeaderNavLink, error) {
	raw, ok, err := s.getSiteSettingValue(ctx, SettingKeySiteHeaderNavLinks)
	if err != nil {
		return nil, fmt.Errorf("get site header navigation links: %w", err)
	}
	if !ok {
		return []domain.SiteHeaderNavLink{}, nil
	}
	return ParseSiteHeaderNavLinks(raw), nil
}

func (s *SettingService) GetPublicSiteHeaderNavLinks(ctx context.Context) ([]domain.SiteHeaderNavLink, error) {
	links, err := s.GetSiteHeaderNavLinks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SiteHeaderNavLink, 0, len(links))
	for _, link := range links {
		if link.Enabled && link.PublicVisible {
			out = append(out, link)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SortOrder < out[j].SortOrder
	})
	return out, nil
}

func (s *SettingService) GetSiteFooterConfig(ctx context.Context) (domain.SiteFooterConfig, error) {
	raw, ok, err := s.getSiteSettingValue(ctx, SettingKeySiteFooterConfig)
	if err != nil {
		return domain.SiteFooterConfig{}, fmt.Errorf("get site footer config: %w", err)
	}
	if !ok {
		return domain.SiteFooterConfig{}, nil
	}
	return ParseSiteFooterConfig(raw), nil
}

func (s *SettingService) GetSiteSEOConfig(ctx context.Context) (domain.SiteSEOConfig, error) {
	raw, ok, err := s.getSiteSettingValue(ctx, SettingKeySiteSEOConfig)
	if err != nil {
		return domain.SiteSEOConfig{}, fmt.Errorf("get site SEO config: %w", err)
	}
	if !ok {
		return domain.SiteSEOConfig{}, nil
	}
	return ParseSiteSEOConfig(raw), nil
}

func (s *SettingService) GetCustomPageMaxItems(ctx context.Context) int {
	raw, ok, err := s.getSiteSettingValue(ctx, SettingKeyCustomPageMaxItems)
	if err != nil || !ok {
		return domain.SiteCustomPageDefaultMaxItems
	}
	return domain.ParseCustomPageMaxItems(raw)
}

func (s *SettingService) GetSiteBaseURL(ctx context.Context) string {
	if s == nil {
		return ""
	}
	if s.settingRepo != nil {
		raw, err := s.settingRepo.GetValue(ctx, SettingKeyFrontendURL)
		if err == nil && strings.TrimSpace(raw) != "" {
			return domain.NormalizeSiteBaseURL(raw)
		}
	}
	if s.cfg != nil {
		return domain.NormalizeSiteBaseURL(s.cfg.Server.FrontendURL)
	}
	return ""
}

func (s *SettingService) getSiteSettingValue(ctx context.Context, key string) (string, bool, error) {
	if s == nil || s.settingRepo == nil {
		return "", false, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, key)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	return raw, true, nil
}

func (s *SettingService) saveSiteContactEntries(ctx context.Context, entries []domain.SiteContactEntry) error {
	raw, err := marshalSiteSetting(entries)
	if err != nil {
		return fmt.Errorf("marshal site contact entries: %w", err)
	}
	return s.setSiteSetting(ctx, SettingKeySiteContactEntries, raw)
}

func (s *SettingService) saveSiteHeaderNavLinks(ctx context.Context, links []domain.SiteHeaderNavLink) error {
	raw, err := marshalSiteSetting(links)
	if err != nil {
		return fmt.Errorf("marshal site header navigation links: %w", err)
	}
	return s.setSiteSetting(ctx, SettingKeySiteHeaderNavLinks, raw)
}

func (s *SettingService) saveSiteFooterConfig(ctx context.Context, config domain.SiteFooterConfig) error {
	raw, err := marshalSiteSetting(config)
	if err != nil {
		return fmt.Errorf("marshal site footer config: %w", err)
	}
	return s.setSiteSetting(ctx, SettingKeySiteFooterConfig, raw)
}

func (s *SettingService) saveSiteSEOConfig(ctx context.Context, config domain.SiteSEOConfig) error {
	raw, err := marshalSiteSetting(config)
	if err != nil {
		return fmt.Errorf("marshal site SEO config: %w", err)
	}
	return s.setSiteSetting(ctx, SettingKeySiteSEOConfig, raw)
}

func (s *SettingService) setSiteSetting(ctx context.Context, key, value string) error {
	if s == nil || s.settingRepo == nil {
		return errors.New("setting repository is not configured")
	}
	if err := s.settingRepo.SetMultiple(ctx, map[string]string{key: value}); err != nil {
		return fmt.Errorf("save setting %s: %w", key, err)
	}
	if s.onUpdate != nil {
		s.onUpdate()
	}
	return nil
}

func marshalSiteSetting(value any) (string, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}
