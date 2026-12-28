-- Відгуки про перевезення отримують власний target_type='carrier': унікальний ключ
-- (author_id, target_type, target_id) більше не змішує їх із відгуками про послуги того самого провайдера.
-- target_id — providers.id. Відгук спирається на бронювання (booking_id) і публікується лише модератором.

-- +goose Up
ALTER TABLE platform_reviews
    ADD COLUMN booking_id BIGINT REFERENCES transport_bookings(id) ON DELETE SET NULL,
    ADD COLUMN reject_reason TEXT NOT NULL DEFAULT '',
    -- Зростає з кожною правкою: модератор публікує саме ту версію, яку бачив.
    ADD COLUMN revision INT NOT NULL DEFAULT 1;

-- Наявні відгуки про перевізників ніхто не перевіряв: вони йдуть у чергу модерації.
-- Якщо провайдер має ще й послуги, відгук без рейсу лишається відгуком про послуги.
UPDATE platform_reviews pr
SET target_type = 'carrier',
    status = CASE WHEN pr.status = 'PUBLISHED' THEN 'PENDING' ELSE 'REJECTED' END
WHERE pr.target_type = 'provider'
    AND EXISTS (SELECT 1 FROM carrier_profiles cp WHERE cp.provider_id = pr.target_id)
    AND (pr.listing_id IS NOT NULL
        OR NOT EXISTS (SELECT 1 FROM service_offerings o WHERE o.provider_id = pr.target_id));

ALTER TABLE platform_reviews ADD CONSTRAINT platform_reviews_carrier_status_check
    CHECK (target_type <> 'carrier' OR status IN ('PENDING', 'PUBLISHED', 'REJECTED'));

CREATE INDEX idx_platform_reviews_booking ON platform_reviews(booking_id) WHERE booking_id IS NOT NULL;
CREATE INDEX idx_platform_reviews_carrier_status ON platform_reviews(status, created_at DESC) WHERE target_type = 'carrier';

-- Дати поїздки на момент бронювання: перевізник може прибрати дату з рейсу, і departure_id стане NULL.
ALTER TABLE transport_bookings
    ADD COLUMN depart_on DATE,
    ADD COLUMN arrive_on DATE;

UPDATE transport_bookings b
SET depart_on = d.depart_on, arrive_on = d.arrive_on
FROM transport_listing_departures d
WHERE d.id = b.departure_id AND d.listing_id = b.listing_id;

-- +goose Down
ALTER TABLE transport_bookings
    DROP COLUMN IF EXISTS depart_on,
    DROP COLUMN IF EXISTS arrive_on;

DROP INDEX IF EXISTS idx_platform_reviews_carrier_status;
ALTER TABLE platform_reviews DROP CONSTRAINT IF EXISTS platform_reviews_carrier_status_check;

-- Неопубліковані відгуки після відкату не повинні стати публічними.
UPDATE platform_reviews SET status = 'HIDDEN' WHERE target_type = 'carrier' AND status <> 'PUBLISHED';

-- Автор міг окремо оцінити послуги цього провайдера: два відгуки в старий унікальний ключ не вміщаються.
DELETE FROM platform_reviews c
USING platform_reviews p
WHERE c.target_type = 'carrier' AND p.target_type = 'provider'
    AND p.author_id = c.author_id AND p.target_id = c.target_id;
UPDATE platform_reviews SET target_type = 'provider' WHERE target_type = 'carrier';

ALTER TABLE platform_reviews
    DROP COLUMN IF EXISTS booking_id,
    DROP COLUMN IF EXISTS reject_reason,
    DROP COLUMN IF EXISTS revision;
