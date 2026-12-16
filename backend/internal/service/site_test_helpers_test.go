package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

type siteTestSettingRepo struct {
	mu        sync.Mutex
	values    map[string]string
	getErr    error
	setErr    error
	setCalls  int
	deleteErr error
}

func newSiteTestSettingRepo(values map[string]string) *siteTestSettingRepo {
	copied := make(map[string]string, len(values))
	for key, value := range values {
		copied[key] = value
	}
	return &siteTestSettingRepo{values: copied}
}

func (r *siteTestSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return nil, r.getErr
	}
	value, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (r *siteTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return "", r.getErr
	}
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (r *siteTestSettingRepo) Set(ctx context.Context, key, value string) error {
	return r.SetMultiple(ctx, map[string]string{key: value})
}

func (r *siteTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return nil, r.getErr
	}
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
	if r.setErr != nil {
		return r.setErr
	}
	for key, value := range settings {
		r.values[key] = value
	}
	r.setCalls++
	return nil
}

func (r *siteTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return nil, r.getErr
	}
	out := make(map[string]string, len(r.values))
	for key, value := range r.values {
		out[key] = value
	}
	return out, nil
}

func (r *siteTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleteErr != nil {
		return r.deleteErr
	}
	delete(r.values, key)
	return nil
}

func (r *siteTestSettingRepo) value(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	return value, ok
}

func (r *siteTestSettingRepo) setValue(key, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
}

type siteTestImageRepo struct {
	mu        sync.Mutex
	nextID    int64
	images    map[int64]domain.SiteImage
	createErr error
	getErr    error
	deleteErr error
	listErr   error
	listCalls int
}

func newSiteTestImageRepo() *siteTestImageRepo {
	return &siteTestImageRepo{images: map[int64]domain.SiteImage{}}
}

func (r *siteTestImageRepo) CreateSiteImage(_ context.Context, image *domain.SiteImage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.createErr != nil {
		return r.createErr
	}
	r.nextID++
	image.ID = r.nextID
	r.images[image.ID] = *image
	return nil
}

func (r *siteTestImageRepo) GetSiteImageByID(_ context.Context, id int64) (*domain.SiteImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return nil, r.getErr
	}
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
	if r.deleteErr != nil {
		return r.deleteErr
	}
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
	if r.listErr != nil {
		return nil, r.listErr
	}
	r.listCalls++
	if limit <= 0 {
		return []domain.SiteImage{}, nil
	}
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
	if len(images) > limit {
		images = images[:limit]
	}
	return images, nil
}

func (r *siteTestImageRepo) seed(image domain.SiteImage) domain.SiteImage {
	r.mu.Lock()
	defer r.mu.Unlock()
	if image.ID == 0 {
		r.nextID++
		image.ID = r.nextID
	} else if image.ID > r.nextID {
		r.nextID = image.ID
	}
	if image.Purpose == "" {
		image.Purpose = domain.SiteImagePurposeContactQR
	}
	if image.ObjectKey == "" {
		image.ObjectKey = "site-images/test/" + strconv.FormatInt(image.ID, 10)
	}
	if image.ContentType == "" {
		image.ContentType = "image/png"
	}
	if image.Size == 0 {
		image.Size = 4
	}
	if image.Width == 0 {
		image.Width = 2
	}
	if image.Height == 0 {
		image.Height = 2
	}
	r.images[image.ID] = image
	return image
}

func (r *siteTestImageRepo) contains(id int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.images[id]
	return ok
}

func (r *siteTestImageRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.images)
}

type siteTestObjectStorage struct {
	mu           sync.Mutex
	objects      map[string][]byte
	contentTypes map[string]string
	putErr       error
	getErr       error
	deleteErr    error
	deletedKeys  []string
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
	if s.putErr != nil {
		return s.putErr
	}
	s.objects[key] = append([]byte(nil), data...)
	s.contentTypes[key] = contentType
	return nil
}

func (s *siteTestObjectStorage) Get(_ context.Context, key string) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, "", s.getErr
	}
	data, ok := s.objects[key]
	if !ok {
		return nil, "", domain.ErrTicketObjectNotFound
	}
	return append([]byte(nil), data...), s.contentTypes[key], nil
}

func (s *siteTestObjectStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deletedKeys = append(s.deletedKeys, key)
	if s.deleteErr != nil {
		return s.deleteErr
	}
	if _, ok := s.objects[key]; !ok {
		return domain.ErrTicketObjectNotFound
	}
	delete(s.objects, key)
	delete(s.contentTypes, key)
	return nil
}

func (s *siteTestObjectStorage) has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok
}

func (s *siteTestObjectStorage) putDirect(key string, data []byte, contentType string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	s.contentTypes[key] = contentType
}

func siteTestPNG(t *testing.T, width int, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func siteTestPNGWithDimensions(t *testing.T, data []byte, width uint32, height uint32) []byte {
	t.Helper()
	result := append([]byte(nil), data...)
	require.GreaterOrEqual(t, len(result), 33)
	binary.BigEndian.PutUint32(result[16:20], width)
	binary.BigEndian.PutUint32(result[20:24], height)
	checksum := crc32.ChecksumIEEE(result[12:29])
	binary.BigEndian.PutUint32(result[29:33], checksum)
	return result
}

func siteTestJPEG(t *testing.T, width int, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

type siteTestStack struct {
	settingsRepo  *siteTestSettingRepo
	settingSvc    *SettingService
	imageRepo     *siteTestImageRepo
	customization *SiteCustomizationService
	imageSvc      *SiteImageService
	storage       *siteTestObjectStorage
}

func newSiteTestStack(values map[string]string) *siteTestStack {
	settingsRepo := newSiteTestSettingRepo(values)
	settingSvc := NewSettingService(settingsRepo, &config.Config{})
	imageRepo := newSiteTestImageRepo()
	storage := newSiteTestObjectStorage()
	imageSvc := NewSiteImageService(imageRepo, settingSvc)
	imageSvc.SetObjectStorage(storage)
	return &siteTestStack{
		settingsRepo:  settingsRepo,
		settingSvc:    settingSvc,
		imageRepo:     imageRepo,
		customization: NewSiteCustomizationService(settingSvc, imageRepo),
		imageSvc:      imageSvc,
		storage:       storage,
	}
}
