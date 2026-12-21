-- +goose Up
-- Каталог турів за ТЗ 20.12.2026: картинки видів, кілька країн маршруту,
-- відгуки до турів, кліки по контактах організатора.

ALTER TABLE tour_categories
    ADD COLUMN IF NOT EXISTS image_url VARCHAR(500) NOT NULL DEFAULT '';

-- «Різдвяні та новорічні» → «Святкові тури»; «Фото-тури» ховаємо з каталогу.
UPDATE tour_categories
SET slug = 'svyatkovi-tury',
    name = 'Святкові тури',
    sort_order = 80,
    updated_at = NOW()
WHERE slug = 'rizdvyani-novorichni';

UPDATE tour_categories SET is_active = FALSE, updated_at = NOW() WHERE slug = 'fototury';

UPDATE tour_categories SET sort_order = 10, updated_at = NOW() WHERE slug = 'ekskursiini';
UPDATE tour_categories SET sort_order = 20, updated_at = NOW() WHERE slug = 'divochi-yoha';
UPDATE tour_categories SET sort_order = 30, updated_at = NOW() WHERE slug = 'retryty-wellness';
UPDATE tour_categories SET sort_order = 40, updated_at = NOW() WHERE slug = 'hastronomichni';
UPDATE tour_categories SET sort_order = 50, updated_at = NOW() WHERE slug = 'pokhody-velo-sport';
UPDATE tour_categories SET sort_order = 60, updated_at = NOW() WHERE slug = 'dytyachi';
UPDATE tour_categories SET sort_order = 70, updated_at = NOW() WHERE slug = 'kamino-palomnytski';

UPDATE tour_categories SET image_url = '/images/tours/' || slug || '.jpg'
WHERE group_code = 'main' AND is_active AND image_url = ''
  AND slug IN (
    'ekskursiini', 'divochi-yoha', 'retryty-wellness', 'hastronomichni',
    'pokhody-velo-sport', 'dytyachi', 'kamino-palomnytski', 'svyatkovi-tury'
  );

CREATE TABLE IF NOT EXISTS tour_countries (
    tour_id BIGINT NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    country_id BIGINT NOT NULL REFERENCES countries(id) ON DELETE CASCADE,
    position INT NOT NULL CHECK (position >= 1),
    PRIMARY KEY (tour_id, country_id)
);
CREATE INDEX IF NOT EXISTS idx_tour_countries_country ON tour_countries (country_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tour_countries_position ON tour_countries (tour_id, position);

INSERT INTO tour_countries (tour_id, country_id, position)
SELECT t.id, t.country_id, 1
FROM tours t
WHERE t.country_id IS NOT NULL
ON CONFLICT DO NOTHING;

ALTER TABLE guide_reviews ALTER COLUMN excursion_id DROP NOT NULL;
ALTER TABLE guide_reviews ALTER COLUMN guide_id DROP NOT NULL;
ALTER TABLE guide_reviews
    ADD COLUMN IF NOT EXISTS tour_id BIGINT REFERENCES tours(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_guide_reviews_tour ON guide_reviews (tour_id) WHERE tour_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS guide_reviews_author_tour_unique
    ON guide_reviews (author_id, tour_id) WHERE tour_id IS NOT NULL;

ALTER TABLE guide_reviews DROP CONSTRAINT IF EXISTS guide_reviews_target_chk;
ALTER TABLE guide_reviews
    ADD CONSTRAINT guide_reviews_target_chk CHECK (
        (excursion_id IS NOT NULL AND tour_id IS NULL)
        OR (tour_id IS NOT NULL AND excursion_id IS NULL)
    );

CREATE TABLE IF NOT EXISTS tour_contact_events (
    id BIGSERIAL PRIMARY KEY,
    tour_id BIGINT REFERENCES tours(id) ON DELETE SET NULL,
    organizer_id BIGINT,
    channel VARCHAR(40) NOT NULL,
    session_key VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tour_contact_events_tour ON tour_contact_events (tour_id, created_at);
CREATE INDEX IF NOT EXISTS idx_tour_contact_events_channel ON tour_contact_events (channel, created_at);

-- +goose Down
DROP TABLE IF EXISTS tour_contact_events;
ALTER TABLE guide_reviews DROP CONSTRAINT IF EXISTS guide_reviews_target_chk;
DROP INDEX IF EXISTS guide_reviews_author_tour_unique;
DROP INDEX IF EXISTS idx_guide_reviews_tour;
ALTER TABLE guide_reviews DROP COLUMN IF EXISTS tour_id;
-- excursion_id / guide_id NOT NULL не повертаємо: можуть бути відгуки до турів.
DROP TABLE IF EXISTS tour_countries;
UPDATE tour_categories SET is_active = TRUE WHERE slug = 'fototury';
UPDATE tour_categories
SET slug = 'rizdvyani-novorichni', name = 'Різдвяні та новорічні тури', sort_order = 40
WHERE slug = 'svyatkovi-tury';
ALTER TABLE tour_categories DROP COLUMN IF EXISTS image_url;
