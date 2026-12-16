package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"

	"github.com/google/uuid"
)

const (
	TicketSettingKeyEnabled         = "ticket_enabled"
	TicketSettingKeyNotifyEmails    = "ticket_notify_emails"
	TicketSettingKeyStorageConfig   = "ticket_storage_config"
	ticketObjectKeyPrefix           = "tickets"
	ticketObjectCleanupBatchSize    = 100
	ticketObjectCleanupRequestLimit = 5 * time.Minute
)

type TicketStorageConfigUpdate struct {
	Enabled         *bool
	Endpoint        *string
	Bucket          *string
	Region          *string
	AccessKeyID     *string
	SecretAccessKey *string
	RetentionDays   *int
}

type TicketSettingsUpdate struct {
	TicketEnabled *bool
	NotifyEmails  *string
	Storage       *TicketStorageConfigUpdate
}

type TicketStorageSettingsView struct {
	TicketEnabled         bool
	NotifyEmails          string
	Enabled               bool
	Endpoint              string
	Bucket                string
	Region                string
	RetentionDays         int
	CredentialsConfigured bool
}

type TicketStorageService struct {
	repo      TicketStorageRepository
	settings  SettingRepository
	storage   TicketStorageBackend
	now       func() time.Time
	mu        sync.Mutex
	publisher ConsoleEventPublisher
}

func NewTicketStorageService(
	repo TicketStorageRepository,
	settings SettingRepository,
	storage TicketStorageBackend,
) *TicketStorageService {
	return &TicketStorageService{
		repo:     repo,
		settings: settings,
		storage:  storage,
		now:      time.Now,
	}
}

func (s *TicketStorageService) SetConsoleEventPublisher(publisher ConsoleEventPublisher) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.publisher = publisher
	s.mu.Unlock()
}

func (s *TicketStorageService) GetSettings(
	ctx context.Context,
) (TicketStorageSettingsView, error) {
	values, err := s.settings.GetMultiple(ctx, []string{
		TicketSettingKeyEnabled,
		TicketSettingKeyNotifyEmails,
		TicketSettingKeyStorageConfig,
	})
	if err != nil {
		return TicketStorageSettingsView{}, err
	}
	config := domain.DefaultTicketStorageConfig()
	if raw := values[TicketSettingKeyStorageConfig]; raw != "" {
		if parsed, parseErr := domain.ParseTicketStorageConfig(raw); parseErr == nil {
			config = parsed
		}
	}
	return TicketStorageSettingsView{
		TicketEnabled:         values[TicketSettingKeyEnabled] == "true",
		NotifyEmails:          values[TicketSettingKeyNotifyEmails],
		Enabled:               config.Enabled,
		Endpoint:              config.Endpoint,
		Bucket:                config.Bucket,
		Region:                config.Region,
		RetentionDays:         config.RetentionDays,
		CredentialsConfigured: config.CredentialsConfigured(),
	}, nil
}

func (s *TicketStorageService) UpdateSettings(
	ctx context.Context,
	input TicketSettingsUpdate,
) (TicketStorageSettingsView, error) {
	s.mu.Lock()
	updates := make(map[string]string, 3)
	previousTicketEnabled := false
	trackTicketEnabled := input.TicketEnabled != nil && s.publisher != nil
	if trackTicketEnabled {
		if raw, err := s.settings.GetValue(ctx, TicketSettingKeyEnabled); err == nil {
			previousTicketEnabled = strings.EqualFold(strings.TrimSpace(raw), "true")
		}
	}

	if input.TicketEnabled != nil {
		updates[TicketSettingKeyEnabled] = strconv.FormatBool(*input.TicketEnabled)
	}
	if input.NotifyEmails != nil {
		normalized, err := domain.NormalizeTicketNotifyEmails(*input.NotifyEmails)
		if err != nil {
			s.mu.Unlock()
			return TicketStorageSettingsView{}, err
		}
		updates[TicketSettingKeyNotifyEmails] = normalized
	}

	if input.Storage != nil {
		current, err := s.readExistingStorageConfig(ctx)
		if err != nil {
			s.mu.Unlock()
			return TicketStorageSettingsView{}, err
		}
		merged := applyTicketStorageUpdate(current, *input.Storage).Normalized()
		if err := merged.Validate(); err != nil {
			s.mu.Unlock()
			return TicketStorageSettingsView{}, err
		}
		if merged.Endpoint != current.Endpoint || merged.Bucket != current.Bucket {
			count, countErr := s.repo.CountStoredObjects(ctx)
			if countErr != nil {
				s.mu.Unlock()
				return TicketStorageSettingsView{}, countErr
			}
			if count > 0 {
				s.mu.Unlock()
				return TicketStorageSettingsView{}, domain.ErrTicketStorageLocked
			}
		}
		encoded, err := json.Marshal(merged)
		if err != nil {
			s.mu.Unlock()
			return TicketStorageSettingsView{}, err
		}
		updates[TicketSettingKeyStorageConfig] = string(encoded)
	}

	if len(updates) > 0 {
		if err := s.settings.SetMultiple(ctx, updates); err != nil {
			s.mu.Unlock()
			return TicketStorageSettingsView{}, err
		}
	}
	if trackTicketEnabled && (updates[TicketSettingKeyEnabled] == "true") != previousTicketEnabled {
		s.publisher.Publish(ctx, ConsoleTopicNotice)
	}
	if _, updated := updates[TicketSettingKeyStorageConfig]; updated {
		if s.storage != nil {
			s.storage.Invalidate()
		}
	}
	s.mu.Unlock()
	return s.GetSettings(ctx)
}

func (s *TicketStorageService) readExistingStorageConfig(
	ctx context.Context,
) (domain.TicketStorageConfig, error) {
	raw, err := s.settings.GetValue(ctx, TicketSettingKeyStorageConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return domain.DefaultTicketStorageConfig(), nil
		}
		return domain.TicketStorageConfig{}, err
	}
	config := domain.DefaultTicketStorageConfig()
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &config)
	}
	return config.Normalized(), nil
}

func applyTicketStorageUpdate(
	current domain.TicketStorageConfig,
	update TicketStorageConfigUpdate,
) domain.TicketStorageConfig {
	next := current
	if update.Enabled != nil {
		next.Enabled = *update.Enabled
	}
	if update.Endpoint != nil {
		next.Endpoint = *update.Endpoint
	}
	if update.Bucket != nil {
		next.Bucket = *update.Bucket
	}
	if update.Region != nil {
		next.Region = *update.Region
	}
	if update.AccessKeyID != nil && strings.TrimSpace(*update.AccessKeyID) != "" {
		next.AccessKeyID = *update.AccessKeyID
	}
	if update.SecretAccessKey != nil && strings.TrimSpace(*update.SecretAccessKey) != "" {
		next.SecretAccessKey = *update.SecretAccessKey
	}
	if update.RetentionDays != nil {
		next.RetentionDays = *update.RetentionDays
	}
	return next
}

func (s *TicketStorageService) TicketSubmissionsEnabled(ctx context.Context) (bool, error) {
	raw, err := s.settings.GetValue(ctx, TicketSettingKeyEnabled)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return false, nil
		}
		return false, err
	}
	return raw == "true", nil
}

func (s *TicketStorageService) UploadEnabled(ctx context.Context) (bool, error) {
	if s.storage == nil {
		return false, nil
	}
	config, err := s.storage.LoadConfig(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrTicketStorageUnavailable) {
			return false, nil
		}
		return false, err
	}
	return config.UploadReady(), nil
}

func (s *TicketStorageService) PersistImages(
	ctx context.Context,
	images []domain.TicketImage,
) ([]domain.TicketAttachment, []domain.TicketStoredObject, error) {
	if len(images) == 0 {
		return []domain.TicketAttachment{}, []domain.TicketStoredObject{}, nil
	}
	if s.storage == nil {
		return nil, nil, domain.ErrTicketImagesDisabled
	}

	s.mu.Lock()
	config, err := s.storage.LoadConfig(ctx)
	if err != nil {
		s.mu.Unlock()
		if errors.Is(err, domain.ErrTicketStorageUnavailable) {
			return nil, nil, domain.ErrTicketImagesDisabled
		}
		return nil, nil, err
	}
	if !config.UploadReady() {
		s.mu.Unlock()
		return nil, nil, domain.ErrTicketImagesDisabled
	}

	now := s.now().UTC()
	objects := make([]domain.TicketStoredObject, 0, len(images))
	attachments := make([]domain.TicketAttachment, 0, len(images))
	for _, image := range images {
		key := fmt.Sprintf(
			"%s/%s/%s",
			ticketObjectKeyPrefix,
			now.Format("2006/01/02"),
			uuid.NewString(),
		)
		expiresAt := now.Add(time.Duration(config.RetentionDays) * 24 * time.Hour)
		object := domain.TicketStoredObject{
			ObjectKey: key,
			Endpoint:  config.Endpoint,
			Bucket:    config.Bucket,
			CreatedAt: now,
			ExpiresAt: expiresAt,
		}
		if err := s.repo.CreateStoredObject(ctx, &object); err != nil {
			s.mu.Unlock()
			_ = s.removeUnuploadedJournals(ctx, objects)
			return nil, nil, err
		}
		objects = append(objects, object)
		attachments = append(attachments, domain.TicketAttachment{
			Name:        image.Name,
			ContentType: image.ContentType,
			Size:        int64(len(image.Data)),
			ObjectKey:   object.ObjectKey,
			Endpoint:    object.Endpoint,
			Bucket:      object.Bucket,
			ExpiresAt:   object.ExpiresAt,
			CreatedAt:   object.CreatedAt,
		})
	}
	s.mu.Unlock()

	for i := range images {
		if err := s.storage.PutWithConfig(
			ctx,
			config,
			objects[i].ObjectKey,
			images[i].Data,
			images[i].ContentType,
		); err != nil {
			_ = s.DiscardObjects(ctx, objects)
			return nil, nil, err
		}
	}
	return attachments, objects, nil
}

func (s *TicketStorageService) removeUnuploadedJournals(
	ctx context.Context,
	objects []domain.TicketStoredObject,
) error {
	var failures []error
	for i := range objects {
		if err := s.repo.CompleteObjectDeletion(ctx, objects[i].ID, objects[i].ObjectKey); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (s *TicketStorageService) DiscardObjects(
	ctx context.Context,
	objects []domain.TicketStoredObject,
) error {
	if len(objects) == 0 {
		return nil
	}
	if s.storage == nil {
		return domain.ErrTicketStorageUnavailable
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()

	config, err := s.storage.LoadConfig(cleanupCtx)
	if err != nil {
		return err
	}
	var failures []error
	for i := range objects {
		target := config
		target.Endpoint = objects[i].Endpoint
		target.Bucket = objects[i].Bucket
		if err := s.storage.DeleteWithConfig(cleanupCtx, target, objects[i].ObjectKey); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := s.repo.CompleteObjectDeletion(
			cleanupCtx,
			objects[i].ID,
			objects[i].ObjectKey,
		); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (s *TicketStorageService) ReadAttachment(
	ctx context.Context,
	attachment *domain.TicketAttachment,
) ([]byte, error) {
	if attachment == nil {
		return nil, domain.ErrTicketNotFound
	}
	if !s.now().Before(attachment.ExpiresAt) || attachment.ObjectKey == "" {
		return nil, domain.ErrTicketImageExpired
	}
	if s.storage == nil {
		return nil, domain.ErrTicketStorageUnavailable
	}
	config, err := s.storage.LoadConfig(ctx)
	if err != nil {
		return nil, err
	}
	config.Endpoint = attachment.Endpoint
	config.Bucket = attachment.Bucket
	data, _, err := s.storage.GetWithConfig(ctx, config, attachment.ObjectKey)
	if err != nil {
		if errors.Is(err, domain.ErrTicketObjectNotFound) {
			return nil, domain.ErrTicketImageExpired
		}
		return nil, err
	}
	if attachment.Size <= 0 || int64(len(data)) != attachment.Size {
		return nil, fmt.Errorf("ticket attachment size mismatch")
	}
	if !s.now().Before(attachment.ExpiresAt) {
		return nil, domain.ErrTicketImageExpired
	}
	return data, nil
}

func (s *TicketStorageService) CleanupObjects(ctx context.Context) error {
	cleanupCtx, cancel := context.WithTimeout(ctx, ticketObjectCleanupRequestLimit)
	defer cancel()

	if s.storage == nil {
		return nil
	}
	pending, countErr := s.repo.CountStoredObjects(cleanupCtx)
	if countErr != nil {
		return countErr
	}
	if pending == 0 {
		return nil
	}
	config, configErr := s.storage.LoadConfig(cleanupCtx)
	if configErr != nil {
		return configErr
	}
	now := s.now().UTC()
	var failures []error
	var cursor int64
	for {
		if err := cleanupCtx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		objects, err := s.repo.ListDueStoredObjects(
			cleanupCtx,
			now,
			cursor,
			ticketObjectCleanupBatchSize,
		)
		if err != nil {
			failures = append(failures, err)
			break
		}
		for i := range objects {
			target := config
			target.Endpoint = objects[i].Endpoint
			target.Bucket = objects[i].Bucket
			err := s.storage.DeleteWithConfig(cleanupCtx, target, objects[i].ObjectKey)
			if err != nil && !errors.Is(err, domain.ErrTicketObjectNotFound) {
				failures = append(failures, err)
				cursor = objects[i].ID
				continue
			}
			if err := s.repo.CompleteObjectDeletion(
				cleanupCtx,
				objects[i].ID,
				objects[i].ObjectKey,
			); err != nil {
				failures = append(failures, err)
			}
			cursor = objects[i].ID
		}
		if len(objects) < ticketObjectCleanupBatchSize {
			break
		}
	}
	return errors.Join(failures...)
}
