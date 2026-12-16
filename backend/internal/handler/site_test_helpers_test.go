package handler

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type siteTestSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
}

func newSiteTestSettingRepo(values map[string]string) *siteTestSettingRepo {
	copied := make(map[string]string, len(values))
	for key, value := range values {
		copied[key] = value
	}
	return &siteTestSettingRepo{values: copied}
}

func (r *siteTestSettingRepo) Get(_ context.Context, key string) (*service.Setting, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: value}, nil
}

func (r *siteTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}

func (r *siteTestSettingRepo) Set(ctx context.Context, key, value string) error {
	return r.SetMultiple(ctx, map[string]string{key: value})
}

func (r *siteTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (r *siteTestSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *siteTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.values))
	for key, value := range r.values {
		out[key] = value
	}
	return out, nil
}

func (r *siteTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type siteTestImageRepo struct {
	mu     sync.Mutex
	nextID int64
	images map[int64]domain.SiteImage
}

func newSiteTestImageRepo() *siteTestImageRepo {
	return &siteTestImageRepo{images: map[int64]domain.SiteImage{}}
}

func (r *siteTestImageRepo) CreateSiteImage(_ context.Context, image *domain.SiteImage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	image.ID = r.nextID
	r.images[image.ID] = *image
	return nil
}

func (r *siteTestImageRepo) GetSiteImageByID(_ context.Context, id int64) (*domain.SiteImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	image, ok := r.images[id]
	if !ok {
		return nil, domain.ErrSiteImageNotFound
	}
	copied := image
	return &copied, nil
}

func (r *siteTestImageRepo) DeleteSiteImage(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.images, id)
	return nil
}

func (r *siteTestImageRepo) ListUnreferencedSiteImagesBefore(
	_ context.Context,
	referencedIDs []int64,
	before time.Time,
	afterID int64,
	limit int,
) ([]domain.SiteImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	referenced := make(map[int64]struct{}, len(referencedIDs))
	for _, id := range referencedIDs {
		referenced[id] = struct{}{}
	}
	images := make([]domain.SiteImage, 0, limit)
	for _, image := range r.images {
		if _, ok := referenced[image.ID]; ok {
			continue
		}
		if !image.CreatedAt.Before(before) || image.ID <= afterID {
			continue
		}
		images = append(images, image)
	}
	sort.Slice(images, func(i, j int) bool { return images[i].ID < images[j].ID })
	if limit > 0 && len(images) > limit {
		images = images[:limit]
	}
	return images, nil
}

type siteTestObjectStorage struct {
	mu           sync.Mutex
	objects      map[string][]byte
	contentTypes map[string]string
}

func newSiteTestObjectStorage() *siteTestObjectStorage {
	return &siteTestObjectStorage{
		objects:      map[string][]byte{},
		contentTypes: map[string]string{},
	}
}

func (s *siteTestObjectStorage) Put(
	_ context.Context,
	key string,
	data []byte,
	contentType string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	s.contentTypes[key] = contentType
	return nil
}

func (s *siteTestObjectStorage) Get(_ context.Context, key string) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, "", domain.ErrTicketObjectNotFound
	}
	return append([]byte(nil), data...), s.contentTypes[key], nil
}

func (s *siteTestObjectStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[key]; !ok {
		return domain.ErrTicketObjectNotFound
	}
	delete(s.objects, key)
	delete(s.contentTypes, key)
	return nil
}

type siteTestStack struct {
	settingRepo   *siteTestSettingRepo
	settingSvc    *service.SettingService
	imageRepo     *siteTestImageRepo
	customization *service.SiteCustomizationService
	imageSvc      *service.SiteImageService
	storage       *siteTestObjectStorage
}

func newSiteTestStack(settings map[string]string, frontendURL string) *siteTestStack {
	cfg := &config.Config{}
	cfg.Server.FrontendURL = frontendURL
	settingRepo := newSiteTestSettingRepo(settings)
	settingSvc := service.NewSettingService(settingRepo, cfg)
	imageRepo := newSiteTestImageRepo()
	storage := newSiteTestObjectStorage()
	imageSvc := service.NewSiteImageService(imageRepo, settingSvc)
	imageSvc.SetObjectStorage(storage)
	return &siteTestStack{
		settingRepo:   settingRepo,
		settingSvc:    settingSvc,
		imageRepo:     imageRepo,
		customization: service.NewSiteCustomizationService(settingSvc, imageRepo),
		imageSvc:      imageSvc,
		storage:       storage,
	}
}

type siteResponseEnvelope struct {
	Code     int               `json:"code"`
	Message  string            `json:"message"`
	Reason   string            `json:"reason"`
	Metadata map[string]string `json:"metadata"`
	Data     json.RawMessage   `json:"data"`
}

func decodeSiteEnvelope(t *testing.T, body []byte) siteResponseEnvelope {
	t.Helper()
	var envelope siteResponseEnvelope
	require.NoError(t, json.Unmarshal(body, &envelope))
	return envelope
}
