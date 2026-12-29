-- Зміст головної сторінки: чернетка, опублікована версія та архів попередніх.
-- Без рядків діють тексти за замовчуванням: homepage.Default() у internal/homepage.
-- revision спільна для всієї таблиці й лише зростає: за нею API виявляє чужі правки.

-- +goose Up
CREATE TABLE home_page_versions (
    id BIGSERIAL PRIMARY KEY,
    status VARCHAR(20) NOT NULL CHECK (status IN ('draft', 'published', 'archived')),
    content JSONB NOT NULL,
    revision INT NOT NULL CHECK (revision > 0),
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    published_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,
    CHECK ((status = 'draft') = (published_at IS NULL))
);

-- Не більше однієї чернетки й однієї опублікованої версії.
CREATE UNIQUE INDEX uq_home_page_versions_live ON home_page_versions(status) WHERE status IN ('draft', 'published');
CREATE UNIQUE INDEX uq_home_page_versions_revision ON home_page_versions(revision);

-- +goose Down
DROP TABLE IF EXISTS home_page_versions;
