package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type SiteImageRepository interface {
	CreateSiteImage(ctx context.Context, image *domain.SiteImage) error
	GetSiteImageByID(ctx context.Context, id int64) (*domain.SiteImage, error)
	DeleteSiteImage(ctx context.Context, id int64) error
	ListUnreferencedSiteImagesBefore(
		ctx context.Context,
		referencedIDs []int64,
		before time.Time,
		afterID int64,
		limit int,
	) ([]domain.SiteImage, error)
}
