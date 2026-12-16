package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

var _ service.AnnouncementImageRepository = (*announcementRepository)(nil)
var _ service.AnnouncementTransactionRunner = (*announcementRepository)(nil)

const announcementImageColumns = `
	id, announcement_id, object_key, content_type, size, width, height, position, created_at`

func NewAnnouncementImageRepository(client *dbent.Client) service.AnnouncementImageRepository {
	return &announcementRepository{client: client}
}

func (r *announcementRepository) CreateImage(ctx context.Context, image *service.AnnouncementImage) error {
	if image == nil {
		return service.ErrAnnouncementInvalidImages
	}
	if image.CreatedAt.IsZero() {
		image.CreatedAt = time.Now().UTC()
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`INSERT INTO announcement_images
			(object_key, content_type, size, width, height, position, created_at)
		 VALUES ($1, $2, $3, $4, $5, 0, $6)
		 RETURNING id, created_at`,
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
		return errors.New("create announcement image returned no row")
	}
	var createdAt time.Time
	if err := rows.Scan(&image.ID, &createdAt); err != nil {
		return err
	}
	image.CreatedAt = createdAt
	return rows.Err()
}

func (r *announcementRepository) GetImageByID(ctx context.Context, id int64) (*service.AnnouncementImage, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`SELECT `+announcementImageColumns+` FROM announcement_images WHERE id = $1`,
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
		return nil, translatePersistenceError(sql.ErrNoRows, service.ErrAnnouncementImageNotFound, nil)
	}
	image, err := scanAnnouncementImage(rows)
	if err != nil {
		return nil, err
	}
	return image, rows.Err()
}

func (r *announcementRepository) DeleteImage(ctx context.Context, id int64) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(ctx, `DELETE FROM announcement_images WHERE id = $1`, id)
	return err
}

func (r *announcementRepository) GetImagesByAnnouncementIDs(
	ctx context.Context,
	announcementIDs []int64,
) (map[int64][]service.AnnouncementImage, error) {
	if len(announcementIDs) == 0 {
		return map[int64][]service.AnnouncementImage{}, nil
	}
	client := clientFromContext(ctx, r.client)
	return getAnnouncementImagesByAnnouncementIDsWithClient(ctx, client, announcementIDs)
}

func getAnnouncementImagesByAnnouncementIDsWithClient(
	ctx context.Context,
	client *dbent.Client,
	announcementIDs []int64,
) (map[int64][]service.AnnouncementImage, error) {
	rows, err := client.QueryContext(
		ctx,
		`SELECT `+announcementImageColumns+`
		 FROM announcement_images
		 WHERE announcement_id = ANY($1)
		 ORDER BY announcement_id, position, id`,
		pq.Array(announcementIDs),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[int64][]service.AnnouncementImage, len(announcementIDs))
	for rows.Next() {
		image, scanErr := scanAnnouncementImage(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		if image.AnnouncementID == nil {
			continue
		}
		out[*image.AnnouncementID] = append(out[*image.AnnouncementID], *image)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *announcementRepository) ReplaceAnnouncementImages(
	ctx context.Context,
	announcementID int64,
	imageIDs []int64,
) ([]service.AnnouncementImage, error) {
	if announcementID <= 0 {
		return nil, service.ErrAnnouncementNotFound
	}
	if len(imageIDs) > domain.AnnouncementMaxImages {
		return nil, service.ErrAnnouncementImageLimitExceeded
	}
	seen := make(map[int64]struct{}, len(imageIDs))
	for _, imageID := range imageIDs {
		if imageID <= 0 {
			return nil, service.ErrAnnouncementInvalidImages
		}
		if _, exists := seen[imageID]; exists {
			return nil, service.ErrAnnouncementInvalidImages
		}
		seen[imageID] = struct{}{}
	}

	client := clientFromContext(ctx, r.client)
	tx, err := client.Tx(ctx)
	if err != nil {
		if errors.Is(err, dbent.ErrTxStarted) {
			return replaceAnnouncementImagesWithClient(ctx, client, announcementID, imageIDs)
		}
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	images, err := replaceAnnouncementImagesWithClient(ctx, tx.Client(), announcementID, imageIDs)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return images, nil
}

func (r *announcementRepository) RunInTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	if dbent.TxFromContext(ctx) != nil {
		return fn(ctx)
	}
	client := clientFromContext(ctx, r.client)
	tx, err := client.Tx(ctx)
	if err != nil {
		if errors.Is(err, dbent.ErrTxStarted) {
			return fn(ctx)
		}
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(dbent.NewTxContext(ctx, tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceAnnouncementImagesWithClient(
	ctx context.Context,
	client *dbent.Client,
	announcementID int64,
	imageIDs []int64,
) ([]service.AnnouncementImage, error) {
	rows, err := client.QueryContext(
		ctx,
		`SELECT id FROM announcements WHERE id = $1 FOR UPDATE`,
		announcementID,
	)
	if err != nil {
		return nil, err
	}
	exists := rows.Next()
	rowErr := rows.Err()
	_ = rows.Close()
	if rowErr != nil {
		return nil, rowErr
	}
	if !exists {
		return nil, service.ErrAnnouncementNotFound
	}

	if len(imageIDs) > 0 {
		imageRows, queryErr := client.QueryContext(
			ctx,
			`SELECT id, announcement_id
			 FROM announcement_images
			 WHERE id = ANY($1)
			 ORDER BY id
			 FOR UPDATE`,
			pq.Array(imageIDs),
		)
		if queryErr != nil {
			return nil, queryErr
		}
		found := 0
		for imageRows.Next() {
			var imageID int64
			var ownerID sql.NullInt64
			if scanErr := imageRows.Scan(&imageID, &ownerID); scanErr != nil {
				_ = imageRows.Close()
				return nil, scanErr
			}
			if ownerID.Valid && ownerID.Int64 != announcementID {
				_ = imageRows.Close()
				return nil, service.ErrAnnouncementInvalidImages
			}
			found++
		}
		if rowErr := imageRows.Err(); rowErr != nil {
			_ = imageRows.Close()
			return nil, rowErr
		}
		_ = imageRows.Close()
		if found != len(imageIDs) {
			return nil, service.ErrAnnouncementInvalidImages
		}
	}

	if _, err = client.ExecContext(
		ctx,
		`UPDATE announcement_images
		 SET announcement_id = NULL, position = 0
		 WHERE announcement_id = $1`,
		announcementID,
	); err != nil {
		return nil, err
	}

	for position, imageID := range imageIDs {
		if _, err := client.ExecContext(
			ctx,
			`UPDATE announcement_images
			 SET announcement_id = $1, position = $2
			 WHERE id = $3`,
			announcementID,
			position,
			imageID,
		); err != nil {
			return nil, fmt.Errorf("attach announcement image %d: %w", imageID, err)
		}
	}

	imagesByAnnouncement, err := getAnnouncementImagesByAnnouncementIDsWithClient(
		ctx,
		client,
		[]int64{announcementID},
	)
	if err != nil {
		return nil, err
	}
	images := imagesByAnnouncement[announcementID]
	if images == nil {
		images = []service.AnnouncementImage{}
	}
	return images, nil
}

func (r *announcementRepository) ListUnreferencedImagesBefore(
	ctx context.Context,
	before time.Time,
	afterID int64,
	limit int,
) ([]service.AnnouncementImage, error) {
	if limit <= 0 {
		return []service.AnnouncementImage{}, nil
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(
		ctx,
		`SELECT `+announcementImageColumns+`
		 FROM announcement_images
		 WHERE announcement_id IS NULL AND created_at < $1 AND id > $2
		 ORDER BY id
		 LIMIT $3`,
		before,
		afterID,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	images := make([]service.AnnouncementImage, 0, limit)
	for rows.Next() {
		image, scanErr := scanAnnouncementImage(rows)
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

func scanAnnouncementImage(scanner interface{ Scan(dest ...any) error }) (*service.AnnouncementImage, error) {
	var image service.AnnouncementImage
	var announcementID sql.NullInt64
	err := scanner.Scan(
		&image.ID,
		&announcementID,
		&image.ObjectKey,
		&image.ContentType,
		&image.Size,
		&image.Width,
		&image.Height,
		&image.Position,
		&image.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if announcementID.Valid {
		value := announcementID.Int64
		image.AnnouncementID = &value
	}
	return &image, nil
}
