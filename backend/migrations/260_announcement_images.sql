CREATE TABLE IF NOT EXISTS announcement_images (
    id BIGSERIAL PRIMARY KEY,
    announcement_id BIGINT NULL REFERENCES announcements(id) ON DELETE SET NULL,
    object_key VARCHAR(512) NOT NULL,
    content_type VARCHAR(32) NOT NULL,
    size BIGINT NOT NULL,
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    position SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT announcement_images_content_type_check CHECK (content_type IN ('image/png', 'image/jpeg')),
    CONSTRAINT announcement_images_size_check CHECK (size >= 1 AND size <= 5242880),
    CONSTRAINT announcement_images_width_check CHECK (width > 0),
    CONSTRAINT announcement_images_height_check CHECK (height > 0),
    CONSTRAINT announcement_images_pixels_check CHECK (width::BIGINT * height::BIGINT <= 40000000),
    CONSTRAINT announcement_images_position_check CHECK (position >= 0 AND position <= 8)
);

CREATE UNIQUE INDEX IF NOT EXISTS announcement_images_object_key_uniq
    ON announcement_images (object_key);
CREATE UNIQUE INDEX IF NOT EXISTS announcement_images_announcement_position_uniq
    ON announcement_images (announcement_id, position)
    WHERE announcement_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS announcement_images_unreferenced_created_idx
    ON announcement_images (created_at, id)
    WHERE announcement_id IS NULL;

COMMENT ON TABLE announcement_images IS '公告图片元数据；announcement_id 为空表示尚未被公告引用';
COMMENT ON COLUMN announcement_images.object_key IS '对象存储中的键';
COMMENT ON COLUMN announcement_images.position IS '公告内的图片顺序，范围 0-8';
