package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type announcementImageTestRepo struct {
	nextAnnouncementID int64
	nextImageID        int64
	announcements      map[int64]Announcement
	images             map[int64]AnnouncementImage
}

func newAnnouncementImageTestRepo() *announcementImageTestRepo {
	return &announcementImageTestRepo{
		announcements: map[int64]Announcement{},
		images:        map[int64]AnnouncementImage{},
	}
}

func (r *announcementImageTestRepo) Create(_ context.Context, a *Announcement) error {
	r.nextAnnouncementID++
	a.ID = r.nextAnnouncementID
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	a.CreatedAt = now
	a.UpdatedAt = now
	r.announcements[a.ID] = *a
	return nil
}

func (r *announcementImageTestRepo) GetByID(_ context.Context, id int64) (*Announcement, error) {
	a, ok := r.announcements[id]
	if !ok {
		return nil, ErrAnnouncementNotFound
	}
	return &a, nil
}

func (r *announcementImageTestRepo) Update(_ context.Context, a *Announcement) error {
	if _, ok := r.announcements[a.ID]; !ok {
		return ErrAnnouncementNotFound
	}
	a.UpdatedAt = a.UpdatedAt.Add(time.Second)
	r.announcements[a.ID] = *a
	return nil
}

func (r *announcementImageTestRepo) Delete(_ context.Context, id int64) error {
	delete(r.announcements, id)
	for imageID, image := range r.images {
		if image.AnnouncementID != nil && *image.AnnouncementID == id {
			image.AnnouncementID = nil
			image.Position = 0
			r.images[imageID] = image
		}
	}
	return nil
}

func (r *announcementImageTestRepo) List(
	_ context.Context,
	params pagination.PaginationParams,
	filters AnnouncementListFilters,
) ([]Announcement, *pagination.PaginationResult, error) {
	items := make([]Announcement, 0, len(r.announcements))
	for _, item := range r.announcements {
		if filters.Status != "" && item.Status != filters.Status {
			continue
		}
		if filters.Search != "" {
			search := strings.ToLower(filters.Search)
			if !strings.Contains(strings.ToLower(item.Title), search) &&
				!strings.Contains(strings.ToLower(item.Content), search) {
				continue
			}
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID > items[j].ID })
	total := int64(len(items))
	offset := params.Offset()
	limit := params.Limit()
	if offset >= len(items) {
		return []Announcement{}, announcementTestPagination(total, params), nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], announcementTestPagination(total, params), nil
}

func (r *announcementImageTestRepo) ListActive(_ context.Context, now time.Time) ([]Announcement, error) {
	items := make([]Announcement, 0, len(r.announcements))
	for _, item := range r.announcements {
		if item.IsActiveAt(now) {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID > items[j].ID })
	return items, nil
}

func (r *announcementImageTestRepo) CreateImage(_ context.Context, image *AnnouncementImage) error {
	r.nextImageID++
	image.ID = r.nextImageID
	r.images[image.ID] = *image
	return nil
}

func (r *announcementImageTestRepo) GetImageByID(_ context.Context, id int64) (*AnnouncementImage, error) {
	image, ok := r.images[id]
	if !ok {
		return nil, ErrAnnouncementImageNotFound
	}
	return &image, nil
}

func (r *announcementImageTestRepo) DeleteImage(_ context.Context, id int64) error {
	delete(r.images, id)
	return nil
}

func (r *announcementImageTestRepo) GetImagesByAnnouncementIDs(
	_ context.Context,
	announcementIDs []int64,
) (map[int64][]AnnouncementImage, error) {
	wanted := make(map[int64]struct{}, len(announcementIDs))
	for _, id := range announcementIDs {
		wanted[id] = struct{}{}
	}
	out := make(map[int64][]AnnouncementImage, len(announcementIDs))
	for _, image := range r.images {
		if image.AnnouncementID == nil {
			continue
		}
		if _, ok := wanted[*image.AnnouncementID]; !ok {
			continue
		}
		out[*image.AnnouncementID] = append(out[*image.AnnouncementID], image)
	}
	for id := range out {
		sort.Slice(out[id], func(i, j int) bool {
			if out[id][i].Position != out[id][j].Position {
				return out[id][i].Position < out[id][j].Position
			}
			return out[id][i].ID < out[id][j].ID
		})
	}
	return out, nil
}

func (r *announcementImageTestRepo) ReplaceAnnouncementImages(
	_ context.Context,
	announcementID int64,
	imageIDs []int64,
) ([]AnnouncementImage, error) {
	if _, ok := r.announcements[announcementID]; !ok {
		return nil, ErrAnnouncementNotFound
	}
	for _, imageID := range imageIDs {
		image, ok := r.images[imageID]
		if !ok {
			return nil, ErrAnnouncementInvalidImages
		}
		if image.AnnouncementID != nil && *image.AnnouncementID != announcementID {
			return nil, ErrAnnouncementInvalidImages
		}
	}
	for imageID, image := range r.images {
		if image.AnnouncementID != nil && *image.AnnouncementID == announcementID {
			image.AnnouncementID = nil
			image.Position = 0
			r.images[imageID] = image
		}
	}
	for position, imageID := range imageIDs {
		image := r.images[imageID]
		ownerID := announcementID
		image.AnnouncementID = &ownerID
		image.Position = position
		r.images[imageID] = image
	}
	grouped, _ := r.GetImagesByAnnouncementIDs(context.Background(), []int64{announcementID})
	images := grouped[announcementID]
	if images == nil {
		images = []AnnouncementImage{}
	}
	return images, nil
}

func (r *announcementImageTestRepo) ListUnreferencedImagesBefore(
	_ context.Context,
	before time.Time,
	afterID int64,
	limit int,
) ([]AnnouncementImage, error) {
	images := make([]AnnouncementImage, 0, limit)
	for _, image := range r.images {
		if image.AnnouncementID != nil || !image.CreatedAt.Before(before) || image.ID <= afterID {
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

func (r *announcementImageTestRepo) seedUnreferencedImages(count int, createdAt time.Time) []int64 {
	ids := make([]int64, 0, count)
	for index := 0; index < count; index++ {
		r.nextImageID++
		id := r.nextImageID
		r.images[id] = AnnouncementImage{
			ID:          id,
			ObjectKey:   "announcements/test/" + strconv.FormatInt(id, 10),
			ContentType: "image/png",
			Size:        4,
			Width:       2,
			Height:      2,
			CreatedAt:   createdAt,
		}
		ids = append(ids, id)
	}
	return ids
}

func (r *announcementImageTestRepo) seedReferencedImage(
	announcementID int64,
	position int,
	createdAt time.Time,
) int64 {
	r.nextImageID++
	id := r.nextImageID
	ownerID := announcementID
	r.images[id] = AnnouncementImage{
		ID:             id,
		AnnouncementID: &ownerID,
		ObjectKey:      "announcements/test/" + strconv.FormatInt(id, 10),
		ContentType:    "image/png",
		Size:           4,
		Width:          2,
		Height:         2,
		Position:       position,
		CreatedAt:      createdAt,
	}
	return id
}

type announcementTestReadRepo struct {
	AnnouncementReadRepository
	reads map[int64]map[int64]time.Time
}

func newAnnouncementTestReadRepo() *announcementTestReadRepo {
	return &announcementTestReadRepo{reads: map[int64]map[int64]time.Time{}}
}

func (r *announcementTestReadRepo) MarkRead(
	_ context.Context,
	announcementID int64,
	userID int64,
	readAt time.Time,
) error {
	if r.reads[announcementID] == nil {
		r.reads[announcementID] = map[int64]time.Time{}
	}
	if _, exists := r.reads[announcementID][userID]; !exists {
		r.reads[announcementID][userID] = readAt
	}
	return nil
}

func (r *announcementTestReadRepo) GetReadMapByUser(
	_ context.Context,
	userID int64,
	announcementIDs []int64,
) (map[int64]time.Time, error) {
	out := map[int64]time.Time{}
	for _, announcementID := range announcementIDs {
		if readAt, ok := r.reads[announcementID][userID]; ok {
			out[announcementID] = readAt
		}
	}
	return out, nil
}

func (r *announcementTestReadRepo) GetReadMapByUsers(
	_ context.Context,
	announcementID int64,
	userIDs []int64,
) (map[int64]time.Time, error) {
	out := map[int64]time.Time{}
	for _, userID := range userIDs {
		if readAt, ok := r.reads[announcementID][userID]; ok {
			out[userID] = readAt
		}
	}
	return out, nil
}

func (r *announcementTestReadRepo) CountByAnnouncementID(_ context.Context, announcementID int64) (int64, error) {
	return int64(len(r.reads[announcementID])), nil
}

type announcementTestUserRepo struct {
	UserRepository
	users map[int64]User
}

func newAnnouncementTestUserRepo(users ...User) *announcementTestUserRepo {
	repo := &announcementTestUserRepo{users: map[int64]User{}}
	for _, user := range users {
		repo.users[user.ID] = user
	}
	return repo
}

func (r *announcementTestUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

func (r *announcementTestUserRepo) ListWithFilters(
	_ context.Context,
	params pagination.PaginationParams,
	filters UserListFilters,
) ([]User, *pagination.PaginationResult, error) {
	items := make([]User, 0, len(r.users))
	for _, user := range r.users {
		if filters.Status != "" && user.Status != filters.Status {
			continue
		}
		if filters.Search != "" {
			search := strings.ToLower(filters.Search)
			if !strings.Contains(strings.ToLower(user.Email), search) &&
				!strings.Contains(strings.ToLower(user.Username), search) {
				continue
			}
		}
		items = append(items, user)
	}
	sortBy := strings.ToLower(strings.TrimSpace(params.SortBy))
	order := params.NormalizedSortOrder(pagination.SortOrderDesc)
	sort.Slice(items, func(i, j int) bool {
		left, right := items[i], items[j]
		if sortBy == "balance" {
			if left.Balance == right.Balance {
				return left.ID < right.ID
			}
			if order == pagination.SortOrderDesc {
				return left.Balance > right.Balance
			}
			return left.Balance < right.Balance
		}
		if sortBy == "id" {
			if order == pagination.SortOrderDesc {
				return left.ID > right.ID
			}
			return left.ID < right.ID
		}
		var comparison int
		switch sortBy {
		case "username":
			comparison = strings.Compare(strings.ToLower(left.Username), strings.ToLower(right.Username))
		default:
			comparison = strings.Compare(strings.ToLower(left.Email), strings.ToLower(right.Email))
		}
		if comparison == 0 {
			return left.ID < right.ID
		}
		if order == pagination.SortOrderDesc {
			return comparison > 0
		}
		return comparison < 0
	})
	total := int64(len(items))
	offset := params.Offset()
	limit := params.Limit()
	if offset >= len(items) {
		return []User{}, announcementTestPagination(total, params), nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], announcementTestPagination(total, params), nil
}

type announcementTestSubRepo struct {
	UserSubscriptionRepository
	groupIDsByUser map[int64][]int64
}

func (r *announcementTestSubRepo) ListActiveByUserID(_ context.Context, userID int64) ([]UserSubscription, error) {
	groupIDs := r.groupIDsByUser[userID]
	subs := make([]UserSubscription, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		subs = append(subs, UserSubscription{UserID: userID, GroupID: groupID})
	}
	return subs, nil
}

type announcementTestObjectStorage struct {
	objects      map[string][]byte
	contentTypes map[string]string
	putErr       error
	getErr       error
	deleteErr    error
	deletedKeys  []string
}

func newAnnouncementTestObjectStorage() *announcementTestObjectStorage {
	return &announcementTestObjectStorage{
		objects:      map[string][]byte{},
		contentTypes: map[string]string{},
	}
}

func (s *announcementTestObjectStorage) Put(
	_ context.Context,
	key string,
	data []byte,
	contentType string,
) error {
	if s.putErr != nil {
		return s.putErr
	}
	s.objects[key] = append([]byte(nil), data...)
	s.contentTypes[key] = contentType
	return nil
}

func (s *announcementTestObjectStorage) Get(
	_ context.Context,
	key string,
) ([]byte, string, error) {
	if s.getErr != nil {
		return nil, "", s.getErr
	}
	data, ok := s.objects[key]
	if !ok {
		return nil, "", domain.ErrTicketObjectNotFound
	}
	return append([]byte(nil), data...), s.contentTypes[key], nil
}

func (s *announcementTestObjectStorage) Delete(_ context.Context, key string) error {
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

type announcementTestEventPublisher struct {
	topics []string
}

func (p *announcementTestEventPublisher) Publish(_ context.Context, topics ...string) {
	p.topics = append(p.topics, topics...)
}

func announcementTestPagination(total int64, params pagination.PaginationParams) *pagination.PaginationResult {
	limit := params.Limit()
	pages := 0
	if total > 0 {
		pages = int((total + int64(limit) - 1) / int64(limit))
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	return &pagination.PaginationResult{
		Total:    total,
		Page:     page,
		PageSize: limit,
		Pages:    pages,
	}
}

func announcementTestPNG(t *testing.T, width int, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func announcementTestPNGWithDimensions(t *testing.T, data []byte, width uint32, height uint32) []byte {
	t.Helper()
	result := append([]byte(nil), data...)
	require.GreaterOrEqual(t, len(result), 33)
	binary.BigEndian.PutUint32(result[16:20], width)
	binary.BigEndian.PutUint32(result[20:24], height)
	checksum := crc32.ChecksumIEEE(result[12:29])
	binary.BigEndian.PutUint32(result[29:33], checksum)
	return result
}

func announcementTestJPEG(t *testing.T, width int, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

func TestAnnouncementImageUploadValidatesAndStores(t *testing.T) {
	ctx := context.Background()
	repo := newAnnouncementImageTestRepo()
	storage := newAnnouncementTestObjectStorage()
	svc := NewAnnouncementService(repo, newAnnouncementTestReadRepo(), nil, nil)
	svc.SetObjectStorage(storage)
	fixedNow := time.Date(2026, 12, 16, 8, 30, 0, 0, time.UTC)
	svc.now = func() time.Time { return fixedNow }

	pngData := announcementTestPNG(t, 3, 2)
	uploaded, err := svc.UploadImage(ctx, pngData)
	require.NoError(t, err)
	require.Equal(t, "image/png", uploaded.ContentType)
	require.Equal(t, 3, uploaded.Width)
	require.Equal(t, 2, uploaded.Height)
	require.EqualValues(t, len(pngData), uploaded.Size)
	require.Contains(t, uploaded.ObjectKey, "announcements/2026/12/16/")
	require.True(t, strings.HasSuffix(uploaded.ObjectKey, ".png"))
	require.Equal(t, pngData, storage.objects[uploaded.ObjectKey])
	require.Equal(t, "image/png", storage.contentTypes[uploaded.ObjectKey])

	jpegData := announcementTestJPEG(t, 4, 3)
	jpegImage, err := svc.UploadImage(ctx, jpegData)
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", jpegImage.ContentType)
	require.True(t, strings.HasSuffix(jpegImage.ObjectKey, ".jpg"))

	for name, data := range map[string][]byte{
		"empty":      {},
		"plain-text": []byte("not an image"),
		"oversized":  bytes.Repeat([]byte{'x'}, domain.AnnouncementImageMaxBytes+1),
		"too-many-pixels": announcementTestPNGWithDimensions(
			t,
			pngData,
			40_001,
			1_000,
		),
	} {
		t.Run(name, func(t *testing.T) {
			_, uploadErr := svc.UploadImage(ctx, data)
			require.ErrorIs(t, uploadErr, ErrAnnouncementImageInvalid)
		})
	}

	countBefore := len(repo.images)
	storage.putErr = domain.ErrTicketStorageUnavailable
	_, err = svc.UploadImage(ctx, pngData)
	require.ErrorIs(t, err, ErrAnnouncementImageStorageUnavailable)
	require.Len(t, repo.images, countBefore)

	storage.putErr = errors.New("storage write failed")
	_, err = svc.UploadImage(ctx, pngData)
	require.Error(t, err)
	require.Len(t, repo.images, countBefore)
	require.Len(t, storage.objects, 2)

	storage.putErr = errors.New("storage write failed")
	storage.deleteErr = errors.New("storage delete failed")
	_, err = svc.UploadImage(ctx, pngData)
	require.Error(t, err)
	require.Len(t, repo.images, countBefore+1)

	storage.putErr = nil
	storage.deleteErr = nil
	require.NoError(t, svc.CleanupImagesAt(ctx, fixedNow.Add(2*time.Hour)))
	require.Empty(t, repo.images)
	require.Empty(t, storage.objects)
}

func TestAnnouncementImageLimitAndOrdering(t *testing.T) {
	ctx := context.Background()
	repo := newAnnouncementImageTestRepo()
	storage := newAnnouncementTestObjectStorage()
	readRepo := newAnnouncementTestReadRepo()
	publisher := &announcementTestEventPublisher{}
	svc := NewAnnouncementService(repo, readRepo, nil, nil)
	svc.SetObjectStorage(storage)
	svc.SetConsoleEventPublisher(publisher)

	ids := repo.seedUnreferencedImages(10, time.Now().UTC())
	tooMany := append([]int64(nil), ids[:domain.AnnouncementMaxImages+1]...)
	_, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
		ImageIDs:   tooMany,
	})
	require.ErrorIs(t, err, ErrAnnouncementImageLimitExceeded)
	require.Empty(t, repo.announcements)

	_, err = svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
		ImageIDs:   []int64{ids[0], ids[0]},
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidImages)

	selected := append([]int64(nil), ids[:domain.AnnouncementMaxImages]...)
	created, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
		ImageIDs:   selected,
	})
	require.NoError(t, err)
	require.Len(t, created.Images, domain.AnnouncementMaxImages)
	for position, image := range created.Images {
		require.Equal(t, position, image.Position)
		require.NotNil(t, image.AnnouncementID)
		require.Equal(t, created.ID, *image.AnnouncementID)
	}
	require.Equal(t, []string{ConsoleTopicAnnouncements}, publisher.topics)

	reversed := make([]int64, 0, len(selected))
	for index := len(selected) - 1; index >= 0; index-- {
		reversed = append(reversed, selected[index])
	}
	updated, err := svc.Update(ctx, created.ID, &UpdateAnnouncementInput{ImageIDs: &reversed})
	require.NoError(t, err)
	require.Equal(t, reversed, announcementTestImageIDs(updated.Images))
	for position, image := range updated.Images {
		require.Equal(t, position, image.Position)
	}

	loaded, err := svc.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, reversed, announcementTestImageIDs(loaded.Images))

	other, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "另一条公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
	})
	require.NoError(t, err)
	_, err = svc.Update(ctx, other.ID, &UpdateAnnouncementInput{
		ImageIDs: &[]int64{selected[0]},
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidImages)

	empty := []int64{}
	cleared, err := svc.Update(ctx, created.ID, &UpdateAnnouncementInput{ImageIDs: &empty})
	require.NoError(t, err)
	require.Empty(t, cleared.Images)
	for _, imageID := range selected {
		require.Nil(t, repo.images[imageID].AnnouncementID)
	}

	require.NoError(t, svc.Delete(ctx, other.ID))
	require.Equal(t, []string{
		ConsoleTopicAnnouncements,
		ConsoleTopicAnnouncements,
		ConsoleTopicAnnouncements,
		ConsoleTopicAnnouncements,
		ConsoleTopicAnnouncements,
	}, publisher.topics)
}

func announcementTestImageIDs(images []AnnouncementImage) []int64 {
	ids := make([]int64, 0, len(images))
	for _, image := range images {
		ids = append(ids, image.ID)
	}
	return ids
}

func TestAnnouncementImageReadAuthorization(t *testing.T) {
	ctx := context.Background()
	fixedNow := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	repo := newAnnouncementImageTestRepo()
	storage := newAnnouncementTestObjectStorage()
	readRepo := newAnnouncementTestReadRepo()
	users := newAnnouncementTestUserRepo(
		User{ID: 1, Email: "vip@example.com", Username: "vip", Balance: 100, Status: domain.StatusActive},
		User{ID: 2, Email: "basic@example.com", Username: "basic", Balance: 50, Status: domain.StatusActive},
	)
	subs := &announcementTestSubRepo{groupIDsByUser: map[int64][]int64{1: {10}}}
	svc := NewAnnouncementService(repo, readRepo, users, subs)
	svc.SetObjectStorage(storage)
	svc.now = func() time.Time { return fixedNow }

	allAnnouncement, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "全员公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
	})
	require.NoError(t, err)
	allImageID := repo.seedReferencedImage(allAnnouncement.ID, 0, fixedNow)
	require.NoError(t, storage.Put(ctx, repo.images[allImageID].ObjectKey, []byte("all"), "image/png"))

	publicContent, err := svc.GetPublicImage(ctx, allImageID)
	require.NoError(t, err)
	require.Equal(t, []byte("all"), publicContent.Data)
	require.Equal(t, "image/png", publicContent.ContentType)
	userContent, err := svc.GetUserImage(ctx, 2, allImageID)
	require.NoError(t, err)
	require.Equal(t, []byte("all"), userContent.Data)

	restrictedTarget := AnnouncementTargeting{
		AnyOf: []AnnouncementConditionGroup{{
			AllOf: []AnnouncementCondition{
				{Type: AnnouncementConditionTypeBalance, Operator: AnnouncementOperatorGTE, Value: 100},
				{Type: AnnouncementConditionTypeSubscription, Operator: AnnouncementOperatorIn, GroupIDs: []int64{10}},
			},
		}},
	}
	restricted, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "定向公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
		Targeting:  restrictedTarget,
	})
	require.NoError(t, err)
	restrictedImageID := repo.seedReferencedImage(restricted.ID, 0, fixedNow)
	require.NoError(t, storage.Put(ctx, repo.images[restrictedImageID].ObjectKey, []byte("restricted"), "image/png"))

	_, err = svc.GetPublicImage(ctx, restrictedImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)

	_, err = svc.GetUserImage(ctx, 2, restrictedImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)

	allowed, err := svc.GetUserImage(ctx, 1, restrictedImageID)
	require.NoError(t, err)
	require.Equal(t, []byte("restricted"), allowed.Data)

	draft, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "草稿",
		Content:    "内容",
		Status:     AnnouncementStatusDraft,
		NotifyMode: AnnouncementNotifyModeSilent,
	})
	require.NoError(t, err)
	draftImageID := repo.seedReferencedImage(draft.ID, 0, fixedNow)
	require.NoError(t, storage.Put(ctx, repo.images[draftImageID].ObjectKey, []byte("draft"), "image/png"))
	_, err = svc.GetUserImage(ctx, 1, draftImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)
	_, err = svc.GetPublicImage(ctx, draftImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)

	orphanID := repo.seedUnreferencedImages(1, fixedNow)[0]
	require.NoError(t, storage.Put(ctx, repo.images[orphanID].ObjectKey, []byte("orphan"), "image/png"))
	_, err = svc.GetPublicImage(ctx, orphanID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)
	_, err = svc.GetUserImage(ctx, 1, orphanID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)
	adminContent, err := svc.GetAdminImage(ctx, orphanID)
	require.NoError(t, err)
	require.Equal(t, []byte("orphan"), adminContent.Data)

	delete(storage.objects, repo.images[allImageID].ObjectKey)
	_, err = svc.GetPublicImage(ctx, allImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageNotFound)
	storage.putErr = nil
	storage.getErr = domain.ErrTicketStorageUnavailable
	_, err = svc.GetPublicImage(ctx, allImageID)
	require.ErrorIs(t, err, ErrAnnouncementImageStorageUnavailable)
}

func TestAnnouncementImageCleanupRemovesOnlyExpiredUnreferencedImages(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	repo := newAnnouncementImageTestRepo()
	storage := newAnnouncementTestObjectStorage()
	svc := NewAnnouncementService(repo, newAnnouncementTestReadRepo(), nil, nil)
	svc.SetObjectStorage(storage)
	svc.now = func() time.Time { return now }

	announcement, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
	})
	require.NoError(t, err)
	referencedID := repo.seedReferencedImage(announcement.ID, 0, now.Add(-3*time.Hour))
	oldIDs := repo.seedUnreferencedImages(105, now.Add(-2*time.Hour))
	expiredUnusedID := oldIDs[0]
	freshID := repo.seedUnreferencedImages(1, now.Add(-30*time.Minute))[0]
	boundaryID := repo.seedUnreferencedImages(1, now.Add(-domain.AnnouncementImageCleanupGrace))[0]
	for _, imageID := range append(append([]int64{referencedID, freshID, boundaryID}, oldIDs...), expiredUnusedID) {
		image := repo.images[imageID]
		require.NoError(t, storage.Put(ctx, image.ObjectKey, []byte("data"), image.ContentType))
	}

	require.NoError(t, svc.CleanupImagesAt(ctx, now))

	for _, imageID := range oldIDs {
		image, err := repo.GetImageByID(ctx, imageID)
		require.ErrorIs(t, err, ErrAnnouncementImageNotFound)
		require.Nil(t, image)
		_, exists := storage.objects["announcements/test/"+strconv.FormatInt(imageID, 10)]
		require.False(t, exists)
	}
	require.Contains(t, repo.images, referencedID)
	require.Contains(t, repo.images, freshID)
	require.Contains(t, repo.images, boundaryID)
	require.Contains(t, storage.objects, repo.images[referencedID].ObjectKey)
	require.Contains(t, storage.objects, repo.images[freshID].ObjectKey)
	require.Contains(t, storage.objects, repo.images[boundaryID].ObjectKey)

	failedOldID := repo.seedUnreferencedImages(1, now.Add(-2*time.Hour))[0]
	require.NoError(t, storage.Put(ctx, repo.images[failedOldID].ObjectKey, []byte("data"), "image/png"))
	storage.deleteErr = errors.New("delete failed")
	err = svc.CleanupImagesAt(ctx, now)
	require.Error(t, err)
	require.Contains(t, repo.images, failedOldID)
	require.Contains(t, storage.objects, repo.images[failedOldID].ObjectKey)

	storage.deleteErr = nil
	failedOldKey := repo.images[failedOldID].ObjectKey
	require.NoError(t, svc.CleanupImagesAt(ctx, now))
	require.NotContains(t, repo.images, failedOldID)
	require.NotContains(t, storage.objects, failedOldKey)
}

func TestAnnouncementImageCleanupSchedulerRunsAndStops(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	repo := newAnnouncementImageTestRepo()
	storage := newAnnouncementTestObjectStorage()
	svc := NewAnnouncementService(repo, newAnnouncementTestReadRepo(), nil, nil)
	svc.SetObjectStorage(storage)
	svc.now = func() time.Time { return now }

	expiredID := repo.seedUnreferencedImages(1, now.Add(-2*time.Hour))[0]
	freshID := repo.seedUnreferencedImages(1, now.Add(-30*time.Minute))[0]
	for _, imageID := range []int64{expiredID, freshID} {
		image := repo.images[imageID]
		require.NoError(t, storage.Put(ctx, image.ObjectKey, []byte("data"), image.ContentType))
	}

	scheduler := NewAnnouncementImageCleanupScheduler(svc)
	stop := scheduler.Start(ctx)
	require.Eventually(t, func() bool {
		_, err := repo.GetImageByID(ctx, expiredID)
		return errors.Is(err, ErrAnnouncementImageNotFound)
	}, 2*time.Second, 10*time.Millisecond)
	stop()
	require.Contains(t, repo.images, freshID)
	require.Contains(t, storage.objects, repo.images[freshID].ObjectKey)
}

func TestAnnouncementListReadersFiltersAndPagination(t *testing.T) {
	ctx := context.Background()
	repo := newAnnouncementImageTestRepo()
	readRepo := newAnnouncementTestReadRepo()
	users := newAnnouncementTestUserRepo(
		User{ID: 1, Email: "a@example.com", Username: "alpha", Balance: 100, Status: domain.StatusActive},
		User{ID: 2, Email: "b@example.com", Username: "beta", Balance: 50, Status: domain.StatusActive},
		User{ID: 3, Email: "c@example.com", Username: "gamma", Balance: 150, Status: domain.StatusActive},
		User{ID: 4, Email: "d@example.com", Username: "delta", Balance: 200, Status: domain.StatusActive},
	)
	subs := &announcementTestSubRepo{groupIDsByUser: map[int64][]int64{1: {10}, 3: {10}, 4: {20}}}
	svc := NewAnnouncementService(repo, readRepo, users, subs)

	target := AnnouncementTargeting{
		AnyOf: []AnnouncementConditionGroup{{
			AllOf: []AnnouncementCondition{
				{Type: AnnouncementConditionTypeBalance, Operator: AnnouncementOperatorGTE, Value: 100},
				{Type: AnnouncementConditionTypeSubscription, Operator: AnnouncementOperatorIn, GroupIDs: []int64{10}},
			},
		}},
	}
	announcement, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:      "定向公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModeSilent,
		Targeting:  target,
	})
	require.NoError(t, err)
	firstReadAt := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	require.NoError(t, readRepo.MarkRead(ctx, announcement.ID, 1, firstReadAt))
	require.NoError(t, readRepo.MarkRead(ctx, announcement.ID, 2, firstReadAt))

	baseParams := pagination.PaginationParams{
		Page:      1,
		PageSize:  1,
		SortBy:    "email",
		SortOrder: pagination.SortOrderAsc,
	}

	firstPage, err := svc.ListReaders(ctx, announcement.ID, baseParams, "", "")
	require.NoError(t, err)
	require.EqualValues(t, 1, firstPage.Read)
	require.EqualValues(t, 2, firstPage.AudienceTotal)
	require.EqualValues(t, 2, firstPage.FilteredTotal)
	require.Equal(t, 2, firstPage.Pages)
	require.Len(t, firstPage.Items, 1)
	require.Equal(t, int64(1), firstPage.Items[0].UserID)
	require.NotNil(t, firstPage.Items[0].ReadAt)
	require.Equal(t, firstReadAt, *firstPage.Items[0].ReadAt)

	secondParams := baseParams
	secondParams.Page = 2
	secondPage, err := svc.ListReaders(ctx, announcement.ID, secondParams, "", "")
	require.NoError(t, err)
	require.Len(t, secondPage.Items, 1)
	require.Equal(t, int64(3), secondPage.Items[0].UserID)
	require.Nil(t, secondPage.Items[0].ReadAt)

	readPage, err := svc.ListReaders(ctx, announcement.ID, baseParams, "", "read")
	require.NoError(t, err)
	require.EqualValues(t, 1, readPage.Read)
	require.EqualValues(t, 2, readPage.AudienceTotal)
	require.EqualValues(t, 1, readPage.FilteredTotal)
	require.Equal(t, 1, readPage.Pages)
	require.Len(t, readPage.Items, 1)
	require.Equal(t, int64(1), readPage.Items[0].UserID)

	unreadPage, err := svc.ListReaders(ctx, announcement.ID, baseParams, "", "unread")
	require.NoError(t, err)
	require.EqualValues(t, 1, unreadPage.Read)
	require.EqualValues(t, 2, unreadPage.AudienceTotal)
	require.EqualValues(t, 1, unreadPage.FilteredTotal)
	require.Equal(t, 1, unreadPage.Pages)
	require.Len(t, unreadPage.Items, 1)
	require.Equal(t, int64(3), unreadPage.Items[0].UserID)
	require.Nil(t, unreadPage.Items[0].ReadAt)

	searchPage, err := svc.ListReaders(ctx, announcement.ID, baseParams, "gamma", "")
	require.NoError(t, err)
	require.EqualValues(t, 1, searchPage.Read)
	require.EqualValues(t, 2, searchPage.AudienceTotal)
	require.EqualValues(t, 1, searchPage.FilteredTotal)
	require.Len(t, searchPage.Items, 1)
	require.Equal(t, int64(3), searchPage.Items[0].UserID)

	_, err = svc.ListReaders(ctx, announcement.ID, baseParams, "", "unknown")
	require.ErrorIs(t, err, ErrAnnouncementReaderFilterInvalid)

	_, err = svc.ListReaders(ctx, 999999, baseParams, "", "")
	require.ErrorIs(t, err, ErrAnnouncementNotFound)
}
