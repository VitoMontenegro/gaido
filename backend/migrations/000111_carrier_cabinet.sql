-- +goose Up
-- Контакти перевізника живуть окремо від providers: ті спільні з послугами.
ALTER TABLE carrier_profiles
    ADD COLUMN experience_months SMALLINT NOT NULL DEFAULT 0 CHECK (experience_months BETWEEN 0 AND 11),
    ADD COLUMN phone VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN email VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN telegram VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN whatsapp VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN viber VARCHAR(255) NOT NULL DEFAULT '';

UPDATE carrier_profiles cp
SET phone = p.phone, email = p.email, telegram = p.telegram, whatsapp = p.whatsapp, viber = p.viber
FROM providers p
WHERE p.id = cp.provider_id;

ALTER TABLE carrier_vehicles ADD COLUMN archived_at TIMESTAMPTZ;

INSERT INTO carrier_vehicle_photos (vehicle_id, storage_key, sort_order, is_primary)
SELECT v.id, v.photo_url, 0, TRUE
FROM carrier_vehicles v
WHERE v.photo_url <> ''
  AND NOT EXISTS (SELECT 1 FROM carrier_vehicle_photos ph WHERE ph.vehicle_id = v.id);

-- +goose Down
ALTER TABLE carrier_vehicles DROP COLUMN archived_at;
ALTER TABLE carrier_profiles
    DROP COLUMN experience_months,
    DROP COLUMN phone,
    DROP COLUMN email,
    DROP COLUMN telegram,
    DROP COLUMN whatsapp,
    DROP COLUMN viber;
