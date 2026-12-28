-- Статуси рейсу: повернення на доопрацювання з причиною та скасування.
-- «Завершено» не зберігається: це опублікований рейс без майбутніх виїздів.

-- +goose Up
ALTER TABLE transport_listings
    ADD COLUMN reject_reason TEXT NOT NULL DEFAULT '',
    -- Зростає з кожним збереженням: модератор публікує саме ту версію, яку бачив.
    ADD COLUMN revision INT NOT NULL DEFAULT 1;

UPDATE transport_listings SET status = CASE WHEN status = 'rejected' THEN 'needs_changes' ELSE 'draft' END
WHERE status NOT IN ('draft', 'pending', 'published');

ALTER TABLE transport_listings ADD CONSTRAINT transport_listings_status_check
    CHECK (status IN ('draft', 'pending', 'needs_changes', 'published', 'cancelled'));

-- +goose Down
ALTER TABLE transport_listings DROP CONSTRAINT IF EXISTS transport_listings_status_check;
UPDATE transport_listings SET status = CASE WHEN status = 'needs_changes' THEN 'rejected' ELSE 'draft' END
WHERE status IN ('needs_changes', 'cancelled');
ALTER TABLE transport_listings
    DROP COLUMN IF EXISTS reject_reason,
    DROP COLUMN IF EXISTS revision;
