package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

var _ service.SiteImageRepository = (*siteImageRepository)(nil)

const siteImageColumns = `
	id, purpose, object_key, content_type, size, width, height, created_at`

type siteImageRepository struct {
	client *dbent.Client
}

func NewSiteImageRepository(client *dbent.Client) service.SiteImageRepository {
	return &siteImageRepository{client: client}
}

func (r *siteImageRepository) CreateSiteImage(ctx context.Context, image *domain.SiteImage) error {
	if image == nil {
		return domain.ErrSiteImageInvalid
	}
	if image.CreatedAt.IsZero() {
		image.CreatedAt = time.Now().UTC()
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`INSERT INTO site_images
			(purpose, object_key, content_type, size, width, height, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		image.Purpose,
		image.ObjectKey,
		image.ContentType,
		image.Size,
		image.Width,
		image.Height,
		image.CreatedAt,
	)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return errors.New("create site image returned no row")
	}
	var createdAt time.Time
	if err := rows.Scan(&image.ID, &createdAt); err != nil {
		return err
	}
	image.CreatedAt = createdAt
	return rows.Err()
}

func (r *siteImageRepository) GetSiteImageByID(ctx context.Context, id int64) (*domain.SiteImage, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`SELECT `+siteImageColumns+` FROM site_images WHERE id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, translatePersistenceError(sql.ErrNoRows, domain.ErrSiteImageNotFound, nil)
	}
	image, err := scanSiteImage(rows)
	if err != nil {
		return nil, err
	}
	return image, rows.Err()
}

func (r *siteImageRepository) DeleteSiteImage(ctx context.Context, id int64) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(ctx, `DELETE FROM site_images WHERE id = $1`, id)
	return err
}

func (r *siteImageRepository) ListUnreferencedSiteImagesBefore(
	ctx context.Context,
	referencedIDs []int64,
	before time.Time,
	afterID int64,
	limit int,
) ([]domain.SiteImage, error) {
	if limit <= 0 {
		return []domain.SiteImage{}, nil
	}
	if referencedIDs == nil {
		referencedIDs = []int64{}
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`SELECT `+siteImageColumns+`
		 FROM site_images
		 WHERE created_at < $1
		   AND id > $2
		   AND NOT (id = ANY($3::bigint[]))
		 ORDER BY id
		 LIMIT $4`,
		before,
		afterID,
		pq.Array(referencedIDs),
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	images := make([]domain.SiteImage, 0, limit)
	for rows.Next() {
		image, scanErr := scanSiteImage(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		images = append(images, *image)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return images, nil
}

func scanSiteImage(scanner interface{ Scan(dest ...any) error }) (*domain.SiteImage, error) {
	var image domain.SiteImage
	err := scanner.Scan(
		&image.ID,
		&image.Purpose,
		&image.ObjectKey,
		&image.ContentType,
		&image.Size,
		&image.Width,
		&image.Height,
		&image.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &image, nil
}
