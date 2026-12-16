package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"

	"github.com/gin-gonic/gin"
)

type adminSiteTestSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
}

func newAdminSiteTestSettingRepo(values map[string]string) *adminSiteTestSettingRepo {
	copied := make(map[string]string, len(values))
	for key, value := range values {
		copied[key] = value
	}
	return &adminSiteTestSettingRepo{values: copied}
}

func (r *adminSiteTestSettingRepo) Get(_ context.Context, key string) (*service.Setting, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: value}, nil
}

func (r *adminSiteTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}

func (r *adminSiteTestSettingRepo) Set(ctx context.Context, key, value string) error {
	return r.SetMultiple(ctx, map[string]string{key: value})
}

func (r *adminSiteTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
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

func (r *adminSiteTestSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *adminSiteTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.values))
	for key, value := range r.values {
		out[key] = value
	}
	return out, nil
}

func (r *adminSiteTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type adminSiteTestImageRepo struct {
	mu     sync.Mutex
	nextID int64
	images map[int64]domain.SiteImage
}

func newAdminSiteTestImageRepo() *adminSiteTestImageRepo {
	return &adminSiteTestImageRepo{images: map[int64]domain.SiteImage{}}
}

func (r *adminSiteTestImageRepo) CreateSiteImage(_ context.Context, image *domain.SiteImage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	image.ID = r.nextID
	r.images[image.ID] = *image
	return nil
}

func (r *adminSiteTestImageRepo) GetSiteImageByID(_ context.Context, id int64) (*domain.SiteImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	image, ok := r.images[id]
	if !ok {
		return nil, domain.ErrSiteImageNotFound
	}
	copied := image
	return &copied, nil
}

func (r *adminSiteTestImageRepo) DeleteSiteImage(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.images, id)
	return nil
}

func (r *adminSiteTestImageRepo) ListUnreferencedSiteImagesBefore(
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

type adminSiteTestStorage struct {
	mu           sync.Mutex
	objects      map[string][]byte
	contentTypes map[string]string
}

func newAdminSiteTestStorage() *adminSiteTestStorage {
	return &adminSiteTestStorage{
		objects:      map[string][]byte{},
		contentTypes: map[string]string{},
	}
}

func (s *adminSiteTestStorage) Put(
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

func (s *adminSiteTestStorage) Get(_ context.Context, key string) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, "", domain.ErrTicketObjectNotFound
	}
	return append([]byte(nil), data...), s.contentTypes[key], nil
}

func (s *adminSiteTestStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[key]; !ok {
		return domain.ErrTicketObjectNotFound
	}
	delete(s.objects, key)
	delete(s.contentTypes, key)
	return nil
}

type adminSiteTestStack struct {
	settingSvc    *service.SettingService
	customization *service.SiteCustomizationService
	imageSvc      *service.SiteImageService
}

func newAdminSiteTestStack() *adminSiteTestStack {
	settingSvc := service.NewSettingService(newAdminSiteTestSettingRepo(nil), &config.Config{})
	imageRepo := newAdminSiteTestImageRepo()
	storage := newAdminSiteTestStorage()
	imageSvc := service.NewSiteImageService(imageRepo, settingSvc)
	imageSvc.SetObjectStorage(storage)
	return &adminSiteTestStack{
		settingSvc:    settingSvc,
		customization: service.NewSiteCustomizationService(settingSvc, imageRepo),
		imageSvc:      imageSvc,
	}
}

func newAdminSiteTestRouter(stack *adminSiteTestStack) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewSiteHandler(stack.customization)
	imageHandler := NewSiteImageHandler(stack.imageSvc)
	router := gin.New()
	router.GET("/api/v1/admin/site/contact-entries", h.GetContactEntries)
	router.PUT("/api/v1/admin/site/contact-entries", h.UpdateContactEntries)
	router.GET("/api/v1/admin/site/header-links", h.GetHeaderLinks)
	router.PUT("/api/v1/admin/site/header-links", h.UpdateHeaderLinks)
	router.GET("/api/v1/admin/site/footer", h.GetFooter)
	router.PUT("/api/v1/admin/site/footer", h.UpdateFooter)
	router.GET("/api/v1/admin/site/seo", h.GetSEO)
	router.PUT("/api/v1/admin/site/seo", h.UpdateSEO)
	router.POST("/api/v1/admin/site/images", imageHandler.UploadImage)
	router.GET("/api/v1/admin/site/images/:id", imageHandler.GetImage)
	return router
}

type adminSiteResponseEnvelope struct {
	Code     int               `json:"code"`
	Message  string            `json:"message"`
	Reason   string            `json:"reason"`
	Metadata map[string]string `json:"metadata"`
	Data     json.RawMessage   `json:"data"`
}

func decodeAdminSiteEnvelope(t *testing.T, body []byte) adminSiteResponseEnvelope {
	t.Helper()
	var envelope adminSiteResponseEnvelope
	require.NoError(t, json.Unmarshal(body, &envelope))
	return envelope
}

func adminSiteTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 20, G: 40, B: 60, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func adminSiteMultipartBody(
	t *testing.T,
	purpose string,
	includePurpose bool,
	fileData []byte,
	includeFile bool,
) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if includePurpose {
		require.NoError(t, writer.WriteField("purpose", purpose))
	}
	if includeFile {
		part, err := writer.CreateFormFile("file", "image.png")
		require.NoError(t, err)
		_, err = part.Write(fileData)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return &body, writer.FormDataContentType()
}

func adminSiteRequest(
	t *testing.T,
	router *gin.Engine,
	method, path, contentType string,
	body []byte,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}
