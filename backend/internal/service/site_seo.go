package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type SiteSEOInjection struct {
	Config   domain.SiteSEOConfig
	SiteName string
	BaseURL  string
}

func (s *SettingService) GetSiteSEOInjection(ctx context.Context) (*SiteSEOInjection, error) {
	if s == nil || s.settingRepo == nil {
		return &SiteSEOInjection{}, nil
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeySiteSEOConfig,
		SettingKeySiteName,
		SettingKeyFrontendURL,
	})
	if err != nil {
		return nil, fmt.Errorf("get site SEO injection settings: %w", err)
	}
	baseURL := strings.TrimSpace(values[SettingKeyFrontendURL])
	if baseURL == "" && s.cfg != nil {
		baseURL = s.cfg.Server.FrontendURL
	}
	return &SiteSEOInjection{
		Config:   ParseSiteSEOConfig(values[SettingKeySiteSEOConfig]),
		SiteName: strings.TrimSpace(values[SettingKeySiteName]),
		BaseURL:  domain.NormalizeSiteBaseURL(baseURL),
	}, nil
}

func (s *SettingService) ApplySiteSEOToHTML(ctx context.Context, html []byte) ([]byte, error) {
	injection, err := s.GetSiteSEOInjection(ctx)
	if err != nil {
		return html, err
	}
	if !injection.Config.Configured() {
		return html, nil
	}
	return domain.ApplySiteSEOToHTML(html, injection.Config, injection.SiteName, injection.BaseURL), nil
}
