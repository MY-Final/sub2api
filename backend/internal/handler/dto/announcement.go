package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type Announcement struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Status     string `json:"status"`
	NotifyMode string `json:"notify_mode"`

	Targeting service.AnnouncementTargeting `json:"targeting"`

	StartsAt *time.Time `json:"starts_at,omitempty"`
	EndsAt   *time.Time `json:"ends_at,omitempty"`

	CreatedBy *int64 `json:"created_by,omitempty"`
	UpdatedBy *int64 `json:"updated_by,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Images   []AnnouncementImage `json:"images"`
	ImageIDs []int64             `json:"image_ids"`
}

type UserAnnouncement struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	NotifyMode string `json:"notify_mode"`

	StartsAt *time.Time `json:"starts_at,omitempty"`
	EndsAt   *time.Time `json:"ends_at,omitempty"`

	ReadAt *time.Time `json:"read_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Images []AnnouncementImage `json:"images"`
}

type AnnouncementImage struct {
	ID          int64     `json:"id"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	CreatedAt   time.Time `json:"created_at"`
}

type AnnouncementReader struct {
	ID       int64      `json:"id"`
	UserID   int64      `json:"user_id"`
	Email    string     `json:"email"`
	Username string     `json:"username"`
	Balance  float64    `json:"balance"`
	ReadAt   *time.Time `json:"read_at,omitempty"`
}

type AnnouncementReadersResponse struct {
	Items         []AnnouncementReader `json:"items"`
	Read          int64                `json:"read"`
	ReadCount     int64                `json:"read_count"`
	UnreadCount   int64                `json:"unread_count"`
	Total         int64                `json:"total"`
	AudienceTotal int64                `json:"audience_total"`
	FilteredTotal int64                `json:"filtered_total"`
	Page          int                  `json:"page"`
	PageSize      int                  `json:"page_size"`
	Pages         int                  `json:"pages"`
}

func AnnouncementFromService(a *service.Announcement) *Announcement {
	if a == nil {
		return nil
	}
	return &Announcement{
		ID:         a.ID,
		Title:      a.Title,
		Content:    a.Content,
		Status:     a.Status,
		NotifyMode: a.NotifyMode,
		Targeting:  a.Targeting,
		StartsAt:   a.StartsAt,
		EndsAt:     a.EndsAt,
		CreatedBy:  a.CreatedBy,
		UpdatedBy:  a.UpdatedBy,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
		Images:     AnnouncementImagesFromService(a.Images),
		ImageIDs:   announcementImageIDs(a.Images),
	}
}

func UserAnnouncementFromService(a *service.UserAnnouncement) *UserAnnouncement {
	if a == nil {
		return nil
	}
	return &UserAnnouncement{
		ID:         a.Announcement.ID,
		Title:      a.Announcement.Title,
		Content:    a.Announcement.Content,
		NotifyMode: a.Announcement.NotifyMode,
		StartsAt:   a.Announcement.StartsAt,
		EndsAt:     a.Announcement.EndsAt,
		ReadAt:     a.ReadAt,
		CreatedAt:  a.Announcement.CreatedAt,
		UpdatedAt:  a.Announcement.UpdatedAt,
		Images:     AnnouncementImagesFromService(a.Announcement.Images),
	}
}

func AnnouncementImagesFromService(images []service.AnnouncementImage) []AnnouncementImage {
	out := make([]AnnouncementImage, 0, len(images))
	for i := range images {
		out = append(out, *AnnouncementImageFromService(&images[i]))
	}
	return out
}

func AnnouncementImageFromService(image *service.AnnouncementImage) *AnnouncementImage {
	if image == nil {
		return nil
	}
	return &AnnouncementImage{
		ID:          image.ID,
		ContentType: image.ContentType,
		Size:        image.Size,
		Width:       image.Width,
		Height:      image.Height,
		CreatedAt:   image.CreatedAt,
	}
}

func AnnouncementReadersFromService(items []service.AnnouncementReader) []AnnouncementReader {
	out := make([]AnnouncementReader, 0, len(items))
	for i := range items {
		out = append(out, AnnouncementReader{
			ID:       items[i].ID,
			UserID:   items[i].UserID,
			Email:    items[i].Email,
			Username: items[i].Username,
			Balance:  items[i].Balance,
			ReadAt:   items[i].ReadAt,
		})
	}
	return out
}

func announcementImageIDs(images []service.AnnouncementImage) []int64 {
	ids := make([]int64, 0, len(images))
	for i := range images {
		ids = append(ids, images[i].ID)
	}
	return ids
}
