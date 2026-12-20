-- +goose Up
ALTER TABLE catalog_click_events
    ADD COLUMN IF NOT EXISTS visitor_country VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS visitor_city VARCHAR(96) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS visitor_ip VARCHAR(64) NOT NULL DEFAULT '';

ALTER TABLE guide_funnel_events
    ADD COLUMN IF NOT EXISTS visitor_country VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS visitor_city VARCHAR(96) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS visitor_ip VARCHAR(64) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE guide_funnel_events
    DROP COLUMN IF EXISTS visitor_ip,
    DROP COLUMN IF EXISTS visitor_city,
    DROP COLUMN IF EXISTS visitor_country;

ALTER TABLE catalog_click_events
    DROP COLUMN IF EXISTS visitor_ip,
    DROP COLUMN IF EXISTS visitor_city,
    DROP COLUMN IF EXISTS visitor_country;
