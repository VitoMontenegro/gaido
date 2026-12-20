-- +goose Up
ALTER TABLE tour_inquiries
    ADD COLUMN IF NOT EXISTS telegram VARCHAR(100) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE tour_inquiries
    DROP COLUMN IF EXISTS telegram;
