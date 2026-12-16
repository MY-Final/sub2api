package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/google/uuid"
)

type AnnouncementService struct {
	announcementRepo AnnouncementRepository
	readRepo         AnnouncementReadRepository
	imageRepo        AnnouncementImageRepository
	userRepo         UserRepository
	userSubRepo      UserSubscriptionRepository
	objectStorage    ObjectStorage
	consoleEvents    ConsoleEventPublisher
	now              func() time.Time
}

func NewAnnouncementService(
	announcementRepo AnnouncementRepository,
	readRepo AnnouncementReadRepository,
	userRepo UserRepository,
	userSubRepo UserSubscriptionRepository,
) *AnnouncementService {
	return &AnnouncementService{
		announcementRepo: announcementRepo,
		readRepo:         readRepo,
		imageRepo:        announcementImageRepositoryOrNil(announcementRepo),
		userRepo:         userRepo,
		userSubRepo:      userSubRepo,
		now:              time.Now,
	}
}

func announcementImageRepositoryOrNil(repo AnnouncementRepository) AnnouncementImageRepository {
	imageRepo, ok := repo.(AnnouncementImageRepository)
	if !ok {
		return nil
	}
	return imageRepo
}

func (s *AnnouncementService) SetObjectStorage(storage ObjectStorage) {
	if s == nil {
		return
	}
	s.objectStorage = storage
}

func (s *AnnouncementService) SetAnnouncementImageRepository(repo AnnouncementImageRepository) {
	if s == nil {
		return
	}
	s.imageRepo = repo
}

func (s *AnnouncementService) SetConsoleEventPublisher(publisher ConsoleEventPublisher) {
	if s == nil {
		return
	}
	s.consoleEvents = publisher
}

func (s *AnnouncementService) publishConsoleEvent(ctx context.Context) {
	if s == nil || s.consoleEvents == nil {
		return
	}
	s.consoleEvents.Publish(ctx, ConsoleTopicAnnouncements)
}

type CreateAnnouncementInput struct {
	Title      string
	Content    string
	Status     string
	NotifyMode string
	Targeting  AnnouncementTargeting
	StartsAt   *time.Time
	EndsAt     *time.Time
	ImageIDs   []int64
	ActorID    *int64 // 管理员用户ID
}

type UpdateAnnouncementInput struct {
	Title      *string
	Content    *string
	Status     *string
	NotifyMode *string
	Targeting  *AnnouncementTargeting
	StartsAt   **time.Time
	EndsAt     **time.Time
	ImageIDs   *[]int64
	ActorID    *int64 // 管理员用户ID
}

type UserAnnouncement struct {
	Announcement Announcement
	ReadAt       *time.Time
}

type AnnouncementUserReadStatus struct {
	UserID   int64      `json:"user_id"`
	Email    string     `json:"email"`
	Username string     `json:"username"`
	Balance  float64    `json:"balance"`
	Eligible bool       `json:"eligible"`
	ReadAt   *time.Time `json:"read_at,omitempty"`
}

func (s *AnnouncementService) Create(ctx context.Context, input *CreateAnnouncementInput) (*Announcement, error) {
	if input == nil {
		return nil, ErrAnnouncementNilInput
	}
	imageIDs, err := normalizeAnnouncementImageIDs(input.ImageIDs)
	if err != nil {
		return nil, err
	}
	if len(imageIDs) > 0 && s.imageRepo == nil {
		return nil, ErrAnnouncementImageStorageUnavailable
	}

	if !isJSONTimeInRange(input.StartsAt) || !isJSONTimeInRange(input.EndsAt) {
		return nil, ErrAnnouncementInvalidSchedule
	}

	title := strings.TrimSpace(input.Title)
	content := strings.TrimSpace(input.Content)
	if title == "" || len(title) > 200 {
		return nil, ErrAnnouncementInvalidTitle
	}
	if content == "" {
		return nil, ErrAnnouncementContentRequired
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = AnnouncementStatusDraft
	}
	if !isValidAnnouncementStatus(status) {
		return nil, ErrAnnouncementInvalidStatus
	}

	targeting, err := domain.AnnouncementTargeting(input.Targeting).NormalizeAndValidate()
	if err != nil {
		return nil, err
	}

	notifyMode := strings.TrimSpace(input.NotifyMode)
	if notifyMode == "" {
		notifyMode = AnnouncementNotifyModeSilent
	}
	if !isValidAnnouncementNotifyMode(notifyMode) {
		return nil, ErrAnnouncementInvalidNotifyMode
	}

	if input.StartsAt != nil && input.EndsAt != nil {
		if !input.StartsAt.Before(*input.EndsAt) {
			return nil, ErrAnnouncementInvalidSchedule
		}
	}

	a := &Announcement{
		Title:      title,
		Content:    content,
		Status:     status,
		NotifyMode: notifyMode,
		Targeting:  targeting,
		StartsAt:   input.StartsAt,
		EndsAt:     input.EndsAt,
	}
	if input.ActorID != nil && *input.ActorID > 0 {
		a.CreatedBy = input.ActorID
		a.UpdatedBy = input.ActorID
	}

	err = s.runInTransaction(ctx, func(txCtx context.Context) error {
		if err := s.announcementRepo.Create(txCtx, a); err != nil {
			return fmt.Errorf("create announcement: %w", err)
		}
		if len(imageIDs) == 0 {
			return nil
		}
		images, err := s.imageRepo.ReplaceAnnouncementImages(txCtx, a.ID, imageIDs)
		if err != nil {
			return fmt.Errorf("attach announcement images: %w", err)
		}
		a.Images = images
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.publishConsoleEvent(ctx)
	return a, nil
}

func (s *AnnouncementService) Update(ctx context.Context, id int64, input *UpdateAnnouncementInput) (*Announcement, error) {
	if input == nil {
		return nil, ErrAnnouncementNilInput
	}
	var imageIDs []int64
	if input.ImageIDs != nil {
		normalized, err := normalizeAnnouncementImageIDs(*input.ImageIDs)
		if err != nil {
			return nil, err
		}
		imageIDs = normalized
		if s.imageRepo == nil {
			return nil, ErrAnnouncementImageStorageUnavailable
		}
	}

	if (input.StartsAt != nil && !isJSONTimeInRange(*input.StartsAt)) ||
		(input.EndsAt != nil && !isJSONTimeInRange(*input.EndsAt)) {
		return nil, ErrAnnouncementInvalidSchedule
	}

	a, err := s.announcementRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" || len(title) > 200 {
			return nil, ErrAnnouncementInvalidTitle
		}
		a.Title = title
	}
	if input.Content != nil {
		content := strings.TrimSpace(*input.Content)
		if content == "" {
			return nil, ErrAnnouncementContentRequired
		}
		a.Content = content
	}
	if input.Status != nil {
		status := strings.TrimSpace(*input.Status)
		if !isValidAnnouncementStatus(status) {
			return nil, ErrAnnouncementInvalidStatus
		}
		a.Status = status
	}

	if input.NotifyMode != nil {
		notifyMode := strings.TrimSpace(*input.NotifyMode)
		if !isValidAnnouncementNotifyMode(notifyMode) {
			return nil, ErrAnnouncementInvalidNotifyMode
		}
		a.NotifyMode = notifyMode
	}

	if input.Targeting != nil {
		targeting, err := domain.AnnouncementTargeting(*input.Targeting).NormalizeAndValidate()
		if err != nil {
			return nil, err
		}
		a.Targeting = targeting
	}

	if input.StartsAt != nil {
		a.StartsAt = *input.StartsAt
	}
	if input.EndsAt != nil {
		a.EndsAt = *input.EndsAt
	}

	if a.StartsAt != nil && a.EndsAt != nil {
		if !a.StartsAt.Before(*a.EndsAt) {
			return nil, ErrAnnouncementInvalidSchedule
		}
	}

	if input.ActorID != nil && *input.ActorID > 0 {
		a.UpdatedBy = input.ActorID
	}

	err = s.runInTransaction(ctx, func(txCtx context.Context) error {
		if err := s.announcementRepo.Update(txCtx, a); err != nil {
			return fmt.Errorf("update announcement: %w", err)
		}
		if input.ImageIDs != nil {
			images, err := s.imageRepo.ReplaceAnnouncementImages(txCtx, a.ID, imageIDs)
			if err != nil {
				return fmt.Errorf("update announcement images: %w", err)
			}
			a.Images = images
			return nil
		}
		return s.loadImagesForAnnouncement(txCtx, a)
	})
	if err != nil {
		return nil, err
	}
	s.publishConsoleEvent(ctx)
	return a, nil
}

func (s *AnnouncementService) Delete(ctx context.Context, id int64) error {
	if err := s.announcementRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete announcement: %w", err)
	}
	s.publishConsoleEvent(ctx)
	return nil
}

func (s *AnnouncementService) GetByID(ctx context.Context, id int64) (*Announcement, error) {
	a, err := s.announcementRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.loadImagesForAnnouncement(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *AnnouncementService) List(ctx context.Context, params pagination.PaginationParams, filters AnnouncementListFilters) ([]Announcement, *pagination.PaginationResult, error) {
	items, result, err := s.announcementRepo.List(ctx, params, filters)
	if err != nil {
		return nil, nil, err
	}
	items, err = s.attachImages(ctx, items)
	if err != nil {
		return nil, nil, err
	}
	return items, result, nil
}

func (s *AnnouncementService) ListForUser(ctx context.Context, userID int64, unreadOnly bool) ([]UserAnnouncement, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	activeSubs, err := s.userSubRepo.ListActiveByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list active subscriptions: %w", err)
	}
	activeGroupIDs := make(map[int64]struct{}, len(activeSubs))
	for i := range activeSubs {
		activeGroupIDs[activeSubs[i].GroupID] = struct{}{}
	}

	now := time.Now()
	anns, err := s.announcementRepo.ListActive(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("list active announcements: %w", err)
	}

	visible := make([]Announcement, 0, len(anns))
	ids := make([]int64, 0, len(anns))
	for i := range anns {
		a := anns[i]
		if !a.IsActiveAt(now) {
			continue
		}
		if !a.Targeting.Matches(user.Balance, activeGroupIDs) {
			continue
		}
		visible = append(visible, a)
		ids = append(ids, a.ID)
	}

	if len(visible) == 0 {
		return []UserAnnouncement{}, nil
	}
	visible, err = s.attachImages(ctx, visible)
	if err != nil {
		return nil, err
	}

	readMap, err := s.readRepo.GetReadMapByUser(ctx, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("get read map: %w", err)
	}

	out := make([]UserAnnouncement, 0, len(visible))
	for i := range visible {
		a := visible[i]
		readAt, ok := readMap[a.ID]
		if unreadOnly && ok {
			continue
		}
		var ptr *time.Time
		if ok {
			t := readAt
			ptr = &t
		}
		out = append(out, UserAnnouncement{
			Announcement: a,
			ReadAt:       ptr,
		})
	}

	// 未读优先、同状态按创建时间倒序
	sort.Slice(out, func(i, j int) bool {
		ai, aj := out[i], out[j]
		if (ai.ReadAt == nil) != (aj.ReadAt == nil) {
			return ai.ReadAt == nil
		}
		return ai.Announcement.ID > aj.Announcement.ID
	})

	return out, nil
}

func (s *AnnouncementService) MarkRead(ctx context.Context, userID, announcementID int64) error {
	// 安全：仅允许标记当前用户“可见”的公告
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	a, err := s.announcementRepo.GetByID(ctx, announcementID)
	if err != nil {
		return err
	}

	now := time.Now()
	if !a.IsActiveAt(now) {
		return ErrAnnouncementNotFound
	}

	activeSubs, err := s.userSubRepo.ListActiveByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("list active subscriptions: %w", err)
	}
	activeGroupIDs := make(map[int64]struct{}, len(activeSubs))
	for i := range activeSubs {
		activeGroupIDs[activeSubs[i].GroupID] = struct{}{}
	}

	if !a.Targeting.Matches(user.Balance, activeGroupIDs) {
		return ErrAnnouncementNotFound
	}

	if err := s.readRepo.MarkRead(ctx, announcementID, userID, now); err != nil {
		return fmt.Errorf("mark read: %w", err)
	}
	return nil
}

func (s *AnnouncementService) ListUserReadStatus(
	ctx context.Context,
	announcementID int64,
	params pagination.PaginationParams,
	search string,
) ([]AnnouncementUserReadStatus, *pagination.PaginationResult, error) {
	ann, err := s.announcementRepo.GetByID(ctx, announcementID)
	if err != nil {
		return nil, nil, err
	}

	filters := UserListFilters{
		Search: strings.TrimSpace(search),
	}

	users, page, err := s.userRepo.ListWithFilters(ctx, params, filters)
	if err != nil {
		return nil, nil, fmt.Errorf("list users: %w", err)
	}

	userIDs := make([]int64, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID)
	}

	readMap, err := s.readRepo.GetReadMapByUsers(ctx, announcementID, userIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("get read map: %w", err)
	}

	out := make([]AnnouncementUserReadStatus, 0, len(users))
	for i := range users {
		u := users[i]
		subs, err := s.userSubRepo.ListActiveByUserID(ctx, u.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("list active subscriptions: %w", err)
		}
		activeGroupIDs := make(map[int64]struct{}, len(subs))
		for j := range subs {
			activeGroupIDs[subs[j].GroupID] = struct{}{}
		}

		readAt, ok := readMap[u.ID]
		var ptr *time.Time
		if ok {
			t := readAt
			ptr = &t
		}

		out = append(out, AnnouncementUserReadStatus{
			UserID:   u.ID,
			Email:    u.Email,
			Username: u.Username,
			Balance:  u.Balance,
			Eligible: domain.AnnouncementTargeting(ann.Targeting).Matches(u.Balance, activeGroupIDs),
			ReadAt:   ptr,
		})
	}

	return out, page, nil
}

func (s *AnnouncementService) ListReaders(
	ctx context.Context,
	announcementID int64,
	params pagination.PaginationParams,
	search string,
	filter string,
) (*AnnouncementReadersResult, error) {
	if s.userRepo == nil {
		return nil, errors.New("announcement reader user repository is not configured")
	}
	ann, err := s.announcementRepo.GetByID(ctx, announcementID)
	if err != nil {
		return nil, err
	}
	normalizedFilter, err := normalizeAnnouncementReaderFilter(filter)
	if err != nil {
		return nil, err
	}
	if params.Page < 1 {
		params.Page = 1
	}
	params.PageSize = params.Limit()
	if strings.TrimSpace(params.SortBy) == "" {
		params.SortBy = "email"
		params.SortOrder = pagination.SortOrderAsc
	}

	offset := params.Offset()
	limit := params.Limit()
	trimmedSearch := strings.TrimSpace(search)
	var audienceTotal int64
	var readTotal int64
	var filteredTotal int64
	var items []AnnouncementReader
	if trimmedSearch == "" {
		audienceTotal, readTotal, filteredTotal, items, err = s.scanAnnouncementReaders(
			ctx, ann, params, "", normalizedFilter, offset, limit,
		)
	} else {
		audienceTotal, readTotal, _, _, err = s.scanAnnouncementReaders(
			ctx, ann, params, "", "all", 0, 0,
		)
		if err == nil {
			_, _, filteredTotal, items, err = s.scanAnnouncementReaders(
				ctx, ann, params, trimmedSearch, normalizedFilter, offset, limit,
			)
		}
	}
	if err != nil {
		return nil, err
	}

	pages := 0
	if filteredTotal > 0 {
		pages = int((filteredTotal + int64(limit) - 1) / int64(limit))
	}
	return &AnnouncementReadersResult{
		Items:         items,
		Read:          readTotal,
		AudienceTotal: audienceTotal,
		FilteredTotal: filteredTotal,
		Page:          params.Page,
		PageSize:      limit,
		Pages:         pages,
	}, nil
}

func (s *AnnouncementService) scanAnnouncementReaders(
	ctx context.Context,
	ann *Announcement,
	params pagination.PaginationParams,
	search string,
	filter string,
	offset int,
	limit int,
) (int64, int64, int64, []AnnouncementReader, error) {
	items := make([]AnnouncementReader, 0)
	collect := limit > 0
	if collect {
		items = make([]AnnouncementReader, 0, limit)
	}
	var audienceTotal int64
	var readTotal int64
	var filteredTotal int64
	const batchSize = 500

	for pageIndex := 1; ; pageIndex++ {
		if err := ctx.Err(); err != nil {
			return 0, 0, 0, nil, err
		}
		users, result, err := s.userRepo.ListWithFilters(
			ctx,
			pagination.PaginationParams{
				Page:      pageIndex,
				PageSize:  batchSize,
				SortBy:    params.SortBy,
				SortOrder: params.SortOrder,
			},
			UserListFilters{
				Search: search,
				Status: domain.StatusActive,
			},
		)
		if err != nil {
			return 0, 0, 0, nil, fmt.Errorf("list announcement readers: %w", err)
		}
		if len(users) == 0 {
			break
		}

		userIDs := make([]int64, 0, len(users))
		for i := range users {
			userIDs = append(userIDs, users[i].ID)
		}
		readMap := map[int64]time.Time{}
		if s.readRepo != nil {
			readMap, err = s.readRepo.GetReadMapByUsers(ctx, ann.ID, userIDs)
			if err != nil {
				return 0, 0, 0, nil, fmt.Errorf("get announcement read map: %w", err)
			}
		}

		for i := range users {
			u := users[i]
			activeGroupIDs := map[int64]struct{}{}
			if s.userSubRepo != nil {
				subs, subErr := s.userSubRepo.ListActiveByUserID(ctx, u.ID)
				if subErr != nil {
					return 0, 0, 0, nil, fmt.Errorf("list active subscriptions: %w", subErr)
				}
				for j := range subs {
					activeGroupIDs[subs[j].GroupID] = struct{}{}
				}
			}
			if !ann.Targeting.Matches(u.Balance, activeGroupIDs) {
				continue
			}
			audienceTotal++
			readAt, read := readMap[u.ID]
			if read {
				readTotal++
			}
			if filter == "read" && !read {
				continue
			}
			if filter == "unread" && read {
				continue
			}
			if collect && filteredTotal >= int64(offset) && filteredTotal < int64(offset+limit) {
				var readAtPointer *time.Time
				if read {
					t := readAt
					readAtPointer = &t
				}
				items = append(items, AnnouncementReader{
					ID:       u.ID,
					UserID:   u.ID,
					Email:    u.Email,
					Username: u.Username,
					Balance:  u.Balance,
					ReadAt:   readAtPointer,
				})
			}
			filteredTotal++
		}

		if result != nil && int64(pageIndex*batchSize) >= result.Total {
			break
		}
		if len(users) < batchSize {
			break
		}
	}
	return audienceTotal, readTotal, filteredTotal, items, nil
}

func (s *AnnouncementService) ListAnnouncementReaders(
	ctx context.Context,
	announcementID int64,
	params pagination.PaginationParams,
	search string,
	filter string,
) (*AnnouncementReadersResult, error) {
	return s.ListReaders(ctx, announcementID, params, search, filter)
}

func (s *AnnouncementService) UploadImage(ctx context.Context, data []byte) (*AnnouncementImage, error) {
	if s.imageRepo == nil || s.objectStorage == nil {
		return nil, ErrAnnouncementImageStorageUnavailable
	}
	width, height, contentType, err := domain.ValidateAnnouncementImage(data)
	if err != nil {
		return nil, ErrAnnouncementImageInvalid
	}
	now := s.now().UTC()
	extension := ".png"
	if contentType == "image/jpeg" {
		extension = ".jpg"
	}
	objectKey := fmt.Sprintf("announcements/%s/%s%s", now.Format("2006/01/02"), uuid.NewString(), extension)
	image := &AnnouncementImage{
		ObjectKey:   objectKey,
		ContentType: contentType,
		Size:        int64(len(data)),
		Width:       width,
		Height:      height,
		CreatedAt:   now,
	}
	if err := s.imageRepo.CreateImage(ctx, image); err != nil {
		return nil, fmt.Errorf("create announcement image: %w", err)
	}
	if err := s.objectStorage.Put(ctx, objectKey, data, contentType); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		deleteErr := s.objectStorage.Delete(cleanupCtx, objectKey)
		if deleteErr == nil || errors.Is(deleteErr, domain.ErrTicketObjectNotFound) {
			_ = s.imageRepo.DeleteImage(cleanupCtx, image.ID)
		}
		cancel()
		return nil, announcementImageStorageError("store announcement image", err)
	}
	return image, nil
}

func (s *AnnouncementService) GetAdminImage(ctx context.Context, imageID int64) (*AnnouncementImageContent, error) {
	image, err := s.getImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}
	return s.readImageContent(ctx, image)
}

func (s *AnnouncementService) GetPublicImage(ctx context.Context, imageID int64) (*AnnouncementImageContent, error) {
	image, err := s.getImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}
	announcement, err := s.imageAnnouncement(ctx, image)
	if err != nil {
		return nil, err
	}
	if !announcement.IsActiveAt(s.now()) || len(announcement.Targeting.AnyOf) != 0 {
		return nil, ErrAnnouncementImageNotFound
	}
	return s.readImageContent(ctx, image)
}

func (s *AnnouncementService) GetUserImage(
	ctx context.Context,
	userID int64,
	imageID int64,
) (*AnnouncementImageContent, error) {
	image, err := s.getImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}
	announcement, err := s.imageAnnouncement(ctx, image)
	if err != nil {
		return nil, err
	}
	if !announcement.IsActiveAt(s.now()) {
		return nil, ErrAnnouncementImageNotFound
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	activeGroupIDs := map[int64]struct{}{}
	if s.userSubRepo != nil {
		subs, subErr := s.userSubRepo.ListActiveByUserID(ctx, userID)
		if subErr != nil {
			return nil, fmt.Errorf("list active subscriptions: %w", subErr)
		}
		for i := range subs {
			activeGroupIDs[subs[i].GroupID] = struct{}{}
		}
	}
	if !announcement.Targeting.Matches(user.Balance, activeGroupIDs) {
		return nil, ErrAnnouncementImageNotFound
	}
	return s.readImageContent(ctx, image)
}

func (s *AnnouncementService) CleanupImages(ctx context.Context) error {
	return s.CleanupImagesAt(ctx, s.now())
}

func (s *AnnouncementService) CleanupImagesAt(ctx context.Context, now time.Time) error {
	if s.imageRepo == nil || s.objectStorage == nil {
		return nil
	}
	cleanupCtx, cancel := context.WithTimeout(ctx, domain.AnnouncementImageCleanupTimeout)
	defer cancel()
	cutoff := now.UTC().Add(-domain.AnnouncementImageCleanupGrace)
	var failures []error
	var cursor int64
	for {
		if err := cleanupCtx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		images, err := s.imageRepo.ListUnreferencedImagesBefore(
			cleanupCtx,
			cutoff,
			cursor,
			domain.AnnouncementImageCleanupBatchSize,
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
			if err := s.imageRepo.DeleteImage(cleanupCtx, images[i].ID); err != nil {
				failures = append(failures, err)
			}
		}
		if len(images) < domain.AnnouncementImageCleanupBatchSize {
			break
		}
	}
	return errors.Join(failures...)
}

func (s *AnnouncementService) loadImagesForAnnouncement(ctx context.Context, a *Announcement) error {
	if a == nil || s.imageRepo == nil {
		return nil
	}
	imagesByAnnouncement, err := s.imageRepo.GetImagesByAnnouncementIDs(ctx, []int64{a.ID})
	if err != nil {
		return fmt.Errorf("get announcement images: %w", err)
	}
	a.Images = imagesByAnnouncement[a.ID]
	return nil
}

func (s *AnnouncementService) runInTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	runner, ok := s.announcementRepo.(AnnouncementTransactionRunner)
	if !ok {
		return fn(ctx)
	}
	return runner.RunInTransaction(ctx, fn)
}

func (s *AnnouncementService) attachImages(ctx context.Context, items []Announcement) ([]Announcement, error) {
	if len(items) == 0 || s.imageRepo == nil {
		return items, nil
	}
	ids := make([]int64, 0, len(items))
	for i := range items {
		ids = append(ids, items[i].ID)
	}
	imagesByAnnouncement, err := s.imageRepo.GetImagesByAnnouncementIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("get announcement images: %w", err)
	}
	for i := range items {
		items[i].Images = imagesByAnnouncement[items[i].ID]
	}
	return items, nil
}

func (s *AnnouncementService) getImageByID(ctx context.Context, imageID int64) (*AnnouncementImage, error) {
	if imageID <= 0 {
		return nil, ErrAnnouncementImageNotFound
	}
	if s.imageRepo == nil {
		return nil, ErrAnnouncementImageStorageUnavailable
	}
	image, err := s.imageRepo.GetImageByID(ctx, imageID)
	if err != nil {
		if errors.Is(err, ErrAnnouncementImageNotFound) {
			return nil, ErrAnnouncementImageNotFound
		}
		return nil, fmt.Errorf("get announcement image: %w", err)
	}
	if image == nil {
		return nil, ErrAnnouncementImageNotFound
	}
	return image, nil
}

func (s *AnnouncementService) imageAnnouncement(ctx context.Context, image *AnnouncementImage) (*Announcement, error) {
	if image == nil || image.AnnouncementID == nil || *image.AnnouncementID <= 0 {
		return nil, ErrAnnouncementImageNotFound
	}
	announcement, err := s.announcementRepo.GetByID(ctx, *image.AnnouncementID)
	if err != nil {
		if errors.Is(err, ErrAnnouncementNotFound) {
			return nil, ErrAnnouncementImageNotFound
		}
		return nil, fmt.Errorf("get announcement for image: %w", err)
	}
	if announcement == nil {
		return nil, ErrAnnouncementImageNotFound
	}
	return announcement, nil
}

func (s *AnnouncementService) readImageContent(ctx context.Context, image *AnnouncementImage) (*AnnouncementImageContent, error) {
	if s.objectStorage == nil {
		return nil, ErrAnnouncementImageStorageUnavailable
	}
	data, storedContentType, err := s.objectStorage.Get(ctx, image.ObjectKey)
	if err != nil {
		if errors.Is(err, domain.ErrTicketObjectNotFound) {
			return nil, ErrAnnouncementImageNotFound
		}
		return nil, announcementImageStorageError("read announcement image", err)
	}
	if len(data) == 0 || len(data) > domain.AnnouncementImageMaxBytes {
		return nil, fmt.Errorf("read announcement image: invalid object size %d", len(data))
	}
	contentType := image.ContentType
	if contentType == "" {
		contentType = storedContentType
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &AnnouncementImageContent{
		Image:       *image,
		Data:        data,
		ContentType: contentType,
	}, nil
}

func announcementImageStorageError(operation string, err error) error {
	if errors.Is(err, domain.ErrTicketStorageUnavailable) || errors.Is(err, domain.ErrTicketImagesDisabled) {
		return ErrAnnouncementImageStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func normalizeAnnouncementImageIDs(ids []int64) ([]int64, error) {
	if len(ids) > domain.AnnouncementMaxImages {
		return nil, ErrAnnouncementImageLimitExceeded
	}
	normalized := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, ErrAnnouncementInvalidImages
		}
		if _, exists := seen[id]; exists {
			return nil, ErrAnnouncementInvalidImages
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized, nil
}

func normalizeAnnouncementReaderFilter(filter string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "", "all":
		return "all", nil
	case "read":
		return "read", nil
	case "unread":
		return "unread", nil
	default:
		return "", ErrAnnouncementReaderFilterInvalid
	}
}

func isValidAnnouncementStatus(status string) bool {
	switch status {
	case AnnouncementStatusDraft, AnnouncementStatusActive, AnnouncementStatusArchived:
		return true
	default:
		return false
	}
}

func isValidAnnouncementNotifyMode(mode string) bool {
	switch mode {
	case AnnouncementNotifyModeSilent, AnnouncementNotifyModePopup:
		return true
	default:
		return false
	}
}
