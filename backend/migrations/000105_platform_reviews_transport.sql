-- Відгуки писалися зі статусом 'published', а читалися зі статусом 'PUBLISHED' і тому не показувалися.
-- Таблиця спільна з послугами, тому статус виправляється для всіх типів відгуків.
-- listing_id — рейс, за яким відвідувач бачить маршрут відгуку; NULL, якщо рейс невідомий.

-- +goose Up
UPDATE platform_reviews SET status = 'PUBLISHED' WHERE status = 'published';

ALTER TABLE platform_reviews
    ADD COLUMN listing_id BIGINT REFERENCES transport_listings(id) ON DELETE SET NULL;

CREATE INDEX idx_platform_reviews_listing ON platform_reviews(listing_id) WHERE listing_id IS NOT NULL;

-- +goose Down
-- Статус назад не повертається: які записи мали нижній регістр, уже невідомо.
ALTER TABLE platform_reviews DROP COLUMN IF EXISTS listing_id;
