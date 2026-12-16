package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/google/uuid"
)

const siteImageObjectKeyPrefix = "site-images"

type SiteImageService struct {
	imageRepo     SiteImageRepository
	settings      *SettingService
	objectStorage ObjectStorage
	now           func() time.Time
}

func NewSiteImageService(
	imageRepo SiteImageRepository,
	settings *SettingService,
) *SiteImageService {
	return &SiteImageService{
		imageRepo: imageRepo,
		settings:  settings,
		now:       time.Now,
	}
}

func (s *SiteImageService) SetObjectStorage(storage ObjectStorage) {
	if s == nil {
		return
	}
	s.objectStorage = storage
}

func (s *SiteImageService) UploadImage(
	ctx context.Context,
	purpose string,
	data []byte,
) (*domain.SiteImage, error) {
	purpose = strings.TrimSpace(strings.ToLower(purpose))
	if !domain.IsValidSiteImagePurpose(purpose) {
		return nil, domain.ErrSiteImagePurposeInvalid
	}
	if s == nil || s.imageRepo == nil || s.objectStorage == nil {
		return nil, domain.ErrSiteImageStorageUnavailable
	}
	width, height, contentType, err := domain.ValidateAnnouncementImage(data)
	if err != nil {
		return nil, domain.ErrSiteImageInvalid
	}

	now := s.now().UTC()
	extension := ".png"
	if contentType == "image/jpeg" {
		extension = ".jpg"
	}
	objectKey := fmt.Sprintf(
		"%s/%s/%s%s",
		siteImageObjectKeyPrefix,
		now.Format("2006/01/02"),
		uuid.NewString(),
		extension,
	)
	image := &domain.SiteImage{
		Purpose:     purpose,
		ObjectKey:   objectKey,
		ContentType: contentType,
		Size:        int64(len(data)),
		Width:       width,
		Height:      height,
		CreatedAt:   now,
	}
	if err := s.imageRepo.CreateSiteImage(ctx, image); err != nil {
		return nil, fmt.Errorf("create site image: %w", err)
	}
	if err := s.objectStorage.Put(ctx, objectKey, data, contentType); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		deleteErr := s.objectStorage.Delete(cleanupCtx, objectKey)
		if deleteErr == nil || errors.Is(deleteErr, domain.ErrTicketObjectNotFound) {
			_ = s.imageRepo.DeleteSiteImage(cleanupCtx, image.ID)
		}
		cancel()
		return nil, siteImageStorageError("store site image", err)
	}
	return image, nil
}

func (s *SiteImageService) GetAdminImage(
	ctx context.Context,
	imageID int64,
) (*domain.SiteImageContent, error) {
	image, err := s.getImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}
	return s.readImageContent(ctx, image)
}

func (s *SiteImageService) GetPublicImage(
	ctx context.Context,
	imageID int64,
) (*domain.SiteImageContent, error) {
	image, err := s.getImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}
	public, err := s.isImagePublic(ctx, image)
	if err != nil {
		return nil, err
	}
	if !public {
		return nil, domain.ErrSiteImageNotFound
	}
	return s.readImageContent(ctx, image)
}

func (s *SiteImageService) CleanupImages(ctx context.Context) error {
	return s.CleanupImagesAt(ctx, s.now())
}

func (s *SiteImageService) CleanupImagesAt(ctx context.Context, now time.Time) error {
	if s == nil || s.imageRepo == nil || s.objectStorage == nil || s.settings == nil {
		return nil
	}
	cleanupCtx, cancel := context.WithTimeout(ctx, domain.SiteImageCleanupTimeout)
	defer cancel()
	cutoff := now.UTC().Add(-domain.SiteImageCleanupGrace)

	var failures []error
	var cursor int64
	for {
		if err := cleanupCtx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		referencedIDs, err := s.referencedImageIDs(cleanupCtx)
		if err != nil {
			failures = append(failures, err)
			break
		}
		images, err := s.imageRepo.ListUnreferencedSiteImagesBefore(
			cleanupCtx,
			referencedIDs,
			cutoff,
			cursor,
			domain.SiteImageCleanupBatchSize,
		)
		if err != nil {
			failures = append(failures, err)
			break
		}
		for i := range images {
			cursor = images[i].ID
			if err := s.objectStorage.Delete(cleanupCtx, images[i].ObjectKey); err != nil &&
				!errors.Is(err, domain.ErrTicketObjectNotFound) {
				failures = append(failures, err)
				continue
			}
			if err := s.imageRepo.DeleteSiteImage(cleanupCtx, images[i].ID); err != nil {
				failures = append(failures, err)
			}
		}
		if len(images) < domain.SiteImageCleanupBatchSize {
			break
		}
	}
	return errors.Join(failures...)
}

func (s *SiteImageService) isImagePublic(ctx context.Context, image *domain.SiteImage) (bool, error) {
	if image == nil || s.settings == nil {
		return false, nil
	}
	switch image.Purpose {
	case domain.SiteImagePurposeContactQR:
		entries, err := s.settings.GetSiteContactEntries(ctx)
		if err != nil {
			return false, err
		}
		for i := range entries {
			if !entries[i].Enabled || entries[i].QRImageID == nil {
				continue
			}
			if *entries[i].QRImageID == image.ID {
				return true, nil
			}
		}
		return false, nil
	case domain.SiteImagePurposeSEOOG:
		config, err := s.settings.GetSiteSEOConfig(ctx)
		if err != nil {
			return false, err
		}
		return config.OGImageID == image.ID, nil
	default:
		return false, nil
	}
}

func (s *SiteImageService) referencedImageIDs(ctx context.Context) ([]int64, error) {
	if s.settings == nil {
		return nil, errors.New("site settings service is not configured")
	}
	entries, err := s.settings.GetSiteContactEntries(ctx)
	if err != nil {
		return nil, err
	}
	seo, err := s.settings.GetSiteSEOConfig(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(entries)+1)
	ids := make([]int64, 0, len(entries)+1)
	for i := range entries {
		id := entries[i].QRImageID
		if id == nil || *id <= 0 {
			continue
		}
		if _, exists := seen[*id]; exists {
			continue
		}
		seen[*id] = struct{}{}
		ids = append(ids, *id)
	}
	if seo.OGImageID > 0 {
		if _, exists := seen[seo.OGImageID]; !exists {
			ids = append(ids, seo.OGImageID)
		}
	}
	return ids, nil
}

func (s *SiteImageService) getImageByID(ctx context.Context, imageID int64) (*domain.SiteImage, error) {
	if imageID <= 0 {
		return nil, domain.ErrSiteImageNotFound
	}
	if s == nil || s.imageRepo == nil {
		return nil, domain.ErrSiteImageStorageUnavailable
	}
	image, err := s.imageRepo.GetSiteImageByID(ctx, imageID)
	if err != nil {
		if errors.Is(err, domain.ErrSiteImageNotFound) {
			return nil, domain.ErrSiteImageNotFound
		}
		return nil, fmt.Errorf("get site image: %w", err)
	}
	if image == nil {
		return nil, domain.ErrSiteImageNotFound
	}
	return image, nil
}

func (s *SiteImageService) readImageContent(
	ctx context.Context,
	image *domain.SiteImage,
) (*domain.SiteImageContent, error) {
	if s == nil || s.objectStorage == nil {
		return nil, domain.ErrSiteImageStorageUnavailable
	}
	data, storedContentType, err := s.objectStorage.Get(ctx, image.ObjectKey)
	if err != nil {
		if errors.Is(err, domain.ErrTicketObjectNotFound) {
			return nil, domain.ErrSiteImageNotFound
		}
		return nil, siteImageStorageError("read site image", err)
	}
	if len(data) == 0 || len(data) > domain.AnnouncementImageMaxBytes {
		return nil, fmt.Errorf("read site image: invalid object size %d", len(data))
	}
	contentType := image.ContentType
	if contentType == "" {
		contentType = storedContentType
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &domain.SiteImageContent{
		Image:       *image,
		Data:        data,
		ContentType: contentType,
	}, nil
}

func siteImageStorageError(operation string, err error) error {
	if errors.Is(err, domain.ErrTicketStorageUnavailable) || errors.Is(err, domain.ErrTicketImagesDisabled) {
		return domain.ErrSiteImageStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}
