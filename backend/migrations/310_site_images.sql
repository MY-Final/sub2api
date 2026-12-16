CREATE TABLE IF NOT EXISTS site_images (
    id BIGSERIAL PRIMARY KEY,
    purpose VARCHAR(20) NOT NULL,
    object_key VARCHAR(512) NOT NULL,
    content_type VARCHAR(32) NOT NULL,
    size BIGINT NOT NULL,
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT site_images_purpose_check CHECK (purpose IN ('contact_qr', 'seo_og')),
    CONSTRAINT site_images_content_type_check CHECK (content_type IN ('image/png', 'image/jpeg')),
    CONSTRAINT site_images_size_check CHECK (size >= 1 AND size <= 5242880),
    CONSTRAINT site_images_width_check CHECK (width > 0),
    CONSTRAINT site_images_height_check CHECK (height > 0),
    CONSTRAINT site_images_pixels_check CHECK (width::BIGINT * height::BIGINT <= 40000000)
);

CREATE UNIQUE INDEX IF NOT EXISTS site_images_object_key_uniq
    ON site_images (object_key);
CREATE INDEX IF NOT EXISTS site_images_created_at_id_idx
    ON site_images (created_at, id);

COMMENT ON TABLE site_images IS '站点图片元数据（联系方式二维码与 SEO 分享图）';
COMMENT ON COLUMN site_images.purpose IS '用途：contact_qr 或 seo_og';
COMMENT ON COLUMN site_images.object_key IS '对象存储中的键';

INSERT INTO settings (key, value, updated_at)
VALUES
    ('site_contact_entries', '[]', NOW()),
    ('site_header_nav_links', '[]', NOW()),
    ('site_footer_config', '{"brand_line":"","copyright_line":"","notice_line":""}', NOW()),
    ('site_seo_config', '{"title":"","description":"","keywords":"","title_en":"","description_en":"","og_image_id":0}', NOW()),
    ('custom_page_max_items', '20', NOW())
ON CONFLICT (key) DO NOTHING;
