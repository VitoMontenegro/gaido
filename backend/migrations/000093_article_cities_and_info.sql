-- +goose Up
CREATE TABLE IF NOT EXISTS article_cities (
    article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    city_id BIGINT NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    PRIMARY KEY (article_id, city_id)
);

CREATE INDEX IF NOT EXISTS idx_article_cities_city ON article_cities (city_id);

ALTER TABLE articles
    ADD COLUMN IF NOT EXISTS info_category VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS country_id BIGINT REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS source_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS source_name VARCHAR(200) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS verified_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS requires_official_check BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_articles_info_cat_country
    ON articles (kind, info_category, status, country_id);

ALTER TABLE news_feeds
    ADD COLUMN IF NOT EXISTS target_kind VARCHAR(20) NOT NULL DEFAULT 'news',
    ADD COLUMN IF NOT EXISTS default_info_category VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_draft BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
ALTER TABLE news_feeds
    DROP COLUMN IF EXISTS auto_draft,
    DROP COLUMN IF EXISTS default_info_category,
    DROP COLUMN IF EXISTS target_kind;
DROP INDEX IF EXISTS idx_articles_info_cat_country;
ALTER TABLE articles
    DROP COLUMN IF EXISTS requires_official_check,
    DROP COLUMN IF EXISTS verified_at,
    DROP COLUMN IF EXISTS source_name,
    DROP COLUMN IF EXISTS source_url,
    DROP COLUMN IF EXISTS country_id,
    DROP COLUMN IF EXISTS info_category;
DROP INDEX IF EXISTS idx_article_cities_city;
DROP TABLE IF EXISTS article_cities;
