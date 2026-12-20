-- +goose Up
CREATE TABLE IF NOT EXISTS media_variants (
    public_key TEXT PRIMARY KEY,
    original_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS media_variants;
