package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type SiteCustomizationService struct {
	settings  *SettingService
	imageRepo SiteImageRepository
}

func NewSiteCustomizationService(
	settings *SettingService,
	imageRepo SiteImageRepository,
) *SiteCustomizationService {
	return &SiteCustomizationService{
		settings:  settings,
		imageRepo: imageRepo,
	}
}

func (s *SiteCustomizationService) ListContactEntries(ctx context.Context) ([]domain.SiteContactEntry, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	return s.settings.GetSiteContactEntries(ctx)
}

func (s *SiteCustomizationService) ListPublicContactEntries(ctx context.Context) ([]domain.SiteContactEntry, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	return s.settings.GetPublicSiteContactEntries(ctx)
}

func (s *SiteCustomizationService) SaveContactEntries(
	ctx context.Context,
	entries []domain.SiteContactEntry,
) ([]domain.SiteContactEntry, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	normalized, err := domain.ValidateSiteContactEntries(entries)
	if err != nil {
		return nil, err
	}
	for index := range normalized {
		imageID := normalized[index].QRImageID
		if imageID == nil {
			continue
		}
		valid, validateErr := s.siteImageHasPurpose(ctx, *imageID, domain.SiteImagePurposeContactQR)
		if validateErr != nil {
			return nil, fmt.Errorf("validate contact QR image %d: %w", *imageID, validateErr)
		}
		if !valid {
			return nil, domain.ErrSiteContactQRImageInvalid.WithMetadata(map[string]string{
				"field": "qr_image_id",
				"index": strconv.Itoa(index),
			})
		}
	}
	if err := s.settings.saveSiteContactEntries(ctx, normalized); err != nil {
		return nil, err
	}
	return normalized, nil
}

func (s *SiteCustomizationService) ListHeaderLinks(ctx context.Context) ([]domain.SiteHeaderNavLink, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	return s.settings.GetSiteHeaderNavLinks(ctx)
}

func (s *SiteCustomizationService) ListPublicHeaderLinks(ctx context.Context) ([]domain.SiteHeaderNavLink, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	return s.settings.GetPublicSiteHeaderNavLinks(ctx)
}

func (s *SiteCustomizationService) SaveHeaderLinks(
	ctx context.Context,
	links []domain.SiteHeaderNavLink,
) ([]domain.SiteHeaderNavLink, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	normalized, err := domain.ValidateSiteHeaderNavLinks(links)
	if err != nil {
		return nil, err
	}
	if err := s.settings.saveSiteHeaderNavLinks(ctx, normalized); err != nil {
		return nil, err
	}
	return normalized, nil
}

func (s *SiteCustomizationService) GetFooter(ctx context.Context) (domain.SiteFooterConfig, error) {
	if s == nil || s.settings == nil {
		return domain.SiteFooterConfig{}, errors.New("site settings service is not configured")
	}
	return s.settings.GetSiteFooterConfig(ctx)
}

func (s *SiteCustomizationService) SaveFooter(
	ctx context.Context,
	config domain.SiteFooterConfig,
) (domain.SiteFooterConfig, error) {
	if s == nil || s.settings == nil {
		return domain.SiteFooterConfig{}, errors.New("site settings service is not configured")
	}
	normalized, err := domain.ValidateSiteFooterConfig(config)
	if err != nil {
		return domain.SiteFooterConfig{}, err
	}
	if err := s.settings.saveSiteFooterConfig(ctx, normalized); err != nil {
		return domain.SiteFooterConfig{}, err
	}
	return normalized, nil
}

func (s *SiteCustomizationService) GetSEO(ctx context.Context) (domain.SiteSEOConfig, error) {
	if s == nil || s.settings == nil {
		return domain.SiteSEOConfig{}, errors.New("site settings service is not configured")
	}
	return s.settings.GetSiteSEOConfig(ctx)
}

func (s *SiteCustomizationService) SaveSEO(
	ctx context.Context,
	config domain.SiteSEOConfig,
) (domain.SiteSEOConfig, error) {
	if s == nil || s.settings == nil {
		return domain.SiteSEOConfig{}, errors.New("site settings service is not configured")
	}
	normalized, err := domain.ValidateSiteSEOConfig(config)
	if err != nil {
		return domain.SiteSEOConfig{}, err
	}
	if normalized.OGImageID > 0 {
		valid, validateErr := s.siteImageHasPurpose(ctx, normalized.OGImageID, domain.SiteImagePurposeSEOOG)
		if validateErr != nil {
			return domain.SiteSEOConfig{}, fmt.Errorf("validate SEO image %d: %w", normalized.OGImageID, validateErr)
		}
		if !valid {
			return domain.SiteSEOConfig{}, domain.ErrSiteSEOImageInvalid.WithMetadata(map[string]string{
				"field": "og_image_id",
			})
		}
	}
	if err := s.settings.saveSiteSEOConfig(ctx, normalized); err != nil {
		return domain.SiteSEOConfig{}, err
	}
	return normalized, nil
}

func (s *SiteCustomizationService) siteImageHasPurpose(
	ctx context.Context,
	imageID int64,
	purpose string,
) (bool, error) {
	if imageID <= 0 {
		return true, nil
	}
	if s == nil || s.imageRepo == nil {
		return false, nil
	}
	image, err := s.imageRepo.GetSiteImageByID(ctx, imageID)
	if err != nil {
		if errors.Is(err, domain.ErrSiteImageNotFound) {
			return false, nil
		}
		return false, err
	}
	if image == nil {
		return false, nil
	}
	return image.Purpose == purpose, nil
}
