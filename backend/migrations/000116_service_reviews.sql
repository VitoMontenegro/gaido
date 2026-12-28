-- Рейтинг послуг тепер рахується за відгуками й зберігається в providers.
-- Перевізники досі читали ті самі поля, тому отримують власні: оцінки послуг не потрапляють у /vezu.
-- Відгуки не змінюються: уже опубліковані лишаються опублікованими.

-- +goose Up
ALTER TABLE carrier_profiles
    ADD COLUMN rating_avg NUMERIC(3,2) NOT NULL DEFAULT 0,
    ADD COLUMN rating_count INT NOT NULL DEFAULT 0;

UPDATE carrier_profiles cp
SET rating_avg = p.rating_avg, rating_count = p.rating_count
FROM providers p
WHERE p.id = cp.provider_id AND (p.rating_avg <> 0 OR p.rating_count <> 0);

CREATE INDEX idx_platform_reviews_service_status ON platform_reviews(status, created_at DESC)
    WHERE target_type IN ('provider', 'offering');

-- +goose Down
DROP INDEX IF EXISTS idx_platform_reviews_service_status;
ALTER TABLE carrier_profiles
    DROP COLUMN IF EXISTS rating_avg,
    DROP COLUMN IF EXISTS rating_count;
