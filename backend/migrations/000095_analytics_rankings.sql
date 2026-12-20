-- +goose Up
ALTER TABLE guide_funnel_events
    ADD COLUMN IF NOT EXISTS contact_type VARCHAR(32) NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS catalog_click_events (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(32) NOT NULL,
    country_id BIGINT REFERENCES countries(id) ON DELETE SET NULL,
    city_id BIGINT REFERENCES cities(id) ON DELETE SET NULL,
    guide_id BIGINT REFERENCES guide_profiles(id) ON DELETE SET NULL,
    session_key VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_catalog_click_events_time ON catalog_click_events (created_at, event_type);
CREATE INDEX IF NOT EXISTS idx_catalog_click_events_country ON catalog_click_events (country_id, created_at) WHERE country_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_catalog_click_events_city ON catalog_click_events (city_id, created_at) WHERE city_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_catalog_click_events_city;
DROP INDEX IF EXISTS idx_catalog_click_events_country;
DROP INDEX IF EXISTS idx_catalog_click_events_time;
DROP TABLE IF EXISTS catalog_click_events;
ALTER TABLE guide_funnel_events DROP COLUMN IF EXISTS contact_type;
