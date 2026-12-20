-- +goose Up
ALTER TABLE excursions
    ADD COLUMN IF NOT EXISTS migrated_to_tour_id BIGINT REFERENCES tours(id) ON DELETE SET NULL;

ALTER TABLE tours
    ADD COLUMN IF NOT EXISTS awaiting_payment BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS excursion_tour_migrations (
    id BIGSERIAL PRIMARY KEY,
    excursion_id BIGINT NOT NULL REFERENCES excursions(id) ON DELETE CASCADE,
    tour_id BIGINT NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    prev_excursion_status VARCHAR(30) NOT NULL DEFAULT 'PUBLISHED',
    migrated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'migrated' CHECK (status IN ('migrated', 'rolled_back')),
    duration_minutes INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    rolled_back_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_excursion_tour_migrations_active
    ON excursion_tour_migrations (excursion_id)
    WHERE status = 'migrated';

-- +goose Down
DROP INDEX IF EXISTS uq_excursion_tour_migrations_active;
DROP TABLE IF EXISTS excursion_tour_migrations;
ALTER TABLE tours DROP COLUMN IF EXISTS awaiting_payment;
ALTER TABLE excursions DROP COLUMN IF EXISTS migrated_to_tour_id;
