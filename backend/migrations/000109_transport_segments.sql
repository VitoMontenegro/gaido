-- Рейс як серія виїздів із зупинками й тарифами за ділянками.
-- transport_listings — серія (шаблон), transport_listing_departures — окремий виїзд; їхні id не змінюються,
-- тому адреси рейсів, бронювання та відгуки лишаються чинними.
-- Старі колонки (kind, price_*, parcels_*, depart_time, arrive_time_approx, arrive_on) поки читає сайт.

-- +goose Up
ALTER TABLE transport_listings
    -- NULL — перевізник ще не відповів.
    ADD COLUMN trip_type VARCHAR(20)
        CONSTRAINT transport_listings_trip_type_check CHECK (trip_type IN ('regular', 'occasional')),
    ADD COLUMN takes_parcels BOOLEAN,
    ADD COLUMN extra_info TEXT NOT NULL DEFAULT '',
    ADD COLUMN drivers_count SMALLINT
        CONSTRAINT transport_listings_drivers_check CHECK (drivers_count > 0);

-- Місто може повторюватися на маршруті: зупинки розрізняються за id.
ALTER TABLE transport_listing_stops DROP CONSTRAINT transport_listing_stops_listing_id_city_id_key;
ALTER TABLE transport_listing_stops
    ADD COLUMN place VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN place_details VARCHAR(500) NOT NULL DEFAULT '',
    -- Місцевий час зупинки та зсув у календарних днях від дати старту.
    ADD COLUMN arrive_day SMALLINT CHECK (arrive_day BETWEEN 0 AND 30),
    ADD COLUMN arrive_time TIME,
    ADD COLUMN depart_day SMALLINT CHECK (depart_day BETWEEN 0 AND 30),
    ADD COLUMN depart_time TIME,
    ADD COLUMN time_approx BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN boarding BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN alighting BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN is_transfer BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN transfer_note VARCHAR(500) NOT NULL DEFAULT '',
    ADD CONSTRAINT transport_listing_stops_arrive_check CHECK ((arrive_day IS NULL) = (arrive_time IS NULL)),
    ADD CONSTRAINT transport_listing_stops_depart_check CHECK ((depart_day IS NULL) = (depart_time IS NULL)),
    ADD CONSTRAINT transport_listing_stops_owner_key UNIQUE (listing_id, id);

ALTER TABLE transport_listing_departures
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'scheduled'
        CONSTRAINT transport_departures_status_check CHECK (status IN ('scheduled', 'cancelled')),
    ADD COLUMN vehicle_id BIGINT REFERENCES carrier_vehicles(id) ON DELETE SET NULL,
    ADD COLUMN drivers_count SMALLINT
        CONSTRAINT transport_departures_drivers_check CHECK (drivers_count > 0),
    ADD COLUMN trip_type VARCHAR(20)
        CONSTRAINT transport_departures_trip_type_check CHECK (trip_type IN ('regular', 'occasional')),
    ADD COLUMN takes_parcels BOOLEAN,
    ADD COLUMN extra_info TEXT NOT NULL DEFAULT '',
    -- Виїзд змінено окремо від серії: збереження шаблону його не переписує.
    ADD COLUMN customized BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_transport_departures_vehicle ON transport_listing_departures(vehicle_id) WHERE vehicle_id IS NOT NULL;

CREATE TABLE transport_departure_stops (
    id BIGSERIAL PRIMARY KEY,
    departure_id BIGINT NOT NULL REFERENCES transport_listing_departures(id) ON DELETE CASCADE,
    template_stop_id BIGINT REFERENCES transport_listing_stops(id) ON DELETE SET NULL,
    position INT NOT NULL,
    city_id BIGINT NOT NULL REFERENCES cities(id) ON DELETE RESTRICT,
    place VARCHAR(255) NOT NULL DEFAULT '',
    place_details VARCHAR(500) NOT NULL DEFAULT '',
    timezone VARCHAR(64) NOT NULL,
    arrive_local TIMESTAMP,
    depart_local TIMESTAMP,
    arrive_at TIMESTAMPTZ GENERATED ALWAYS AS (arrive_local AT TIME ZONE timezone) STORED,
    depart_at TIMESTAMPTZ GENERATED ALWAYS AS (depart_local AT TIME ZONE timezone) STORED,
    time_approx BOOLEAN NOT NULL DEFAULT FALSE,
    boarding BOOLEAN NOT NULL DEFAULT TRUE,
    alighting BOOLEAN NOT NULL DEFAULT TRUE,
    is_transfer BOOLEAN NOT NULL DEFAULT FALSE,
    transfer_note VARCHAR(500) NOT NULL DEFAULT '',
    UNIQUE (departure_id, position),
    UNIQUE (departure_id, template_stop_id),
    UNIQUE (departure_id, id)
);

CREATE INDEX idx_transport_departure_stops_city ON transport_departure_stops(city_id, depart_local);
CREATE INDEX idx_transport_departure_stops_template ON transport_departure_stops(template_stop_id);

-- Тариф ділянки. Немає рядка або amount IS NULL — «Уточнити ціну у перевізника»
-- (рядок без суми означає, що перевізник обрав це сам).
CREATE TABLE transport_listing_fares (
    listing_id BIGINT NOT NULL,
    from_stop_id BIGINT NOT NULL,
    to_stop_id BIGINT NOT NULL,
    amount NUMERIC(12,2) CHECK (amount > 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    unit VARCHAR(10) NOT NULL DEFAULT 'seat' CHECK (unit IN ('seat', 'vehicle')),
    PRIMARY KEY (from_stop_id, to_stop_id),
    CHECK (from_stop_id <> to_stop_id),
    FOREIGN KEY (listing_id, from_stop_id) REFERENCES transport_listing_stops(listing_id, id) ON DELETE CASCADE,
    FOREIGN KEY (listing_id, to_stop_id) REFERENCES transport_listing_stops(listing_id, id) ON DELETE CASCADE
);

CREATE INDEX idx_transport_listing_fares_from ON transport_listing_fares(listing_id, from_stop_id);
CREATE INDEX idx_transport_listing_fares_to ON transport_listing_fares(listing_id, to_stop_id);

CREATE TABLE transport_departure_fares (
    departure_id BIGINT NOT NULL,
    from_stop_id BIGINT NOT NULL,
    to_stop_id BIGINT NOT NULL,
    amount NUMERIC(12,2) CHECK (amount > 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    unit VARCHAR(10) NOT NULL DEFAULT 'seat' CHECK (unit IN ('seat', 'vehicle')),
    PRIMARY KEY (from_stop_id, to_stop_id),
    CHECK (from_stop_id <> to_stop_id),
    FOREIGN KEY (departure_id, from_stop_id) REFERENCES transport_departure_stops(departure_id, id) ON DELETE CASCADE,
    FOREIGN KEY (departure_id, to_stop_id) REFERENCES transport_departure_stops(departure_id, id) ON DELETE CASCADE
);

CREATE INDEX idx_transport_departure_fares_from ON transport_departure_fares(departure_id, from_stop_id);
CREATE INDEX idx_transport_departure_fares_to ON transport_departure_fares(departure_id, to_stop_id);

-- Ділянка пасажира. Без зупинок бронювання вважається таким, що займає весь маршрут.
-- Міста й ціна — знімок на момент бронювання: зупинку або тариф можуть змінити.
ALTER TABLE transport_bookings
    ADD COLUMN from_stop_id BIGINT REFERENCES transport_departure_stops(id) ON DELETE SET NULL,
    ADD COLUMN to_stop_id BIGINT REFERENCES transport_departure_stops(id) ON DELETE SET NULL,
    ADD COLUMN from_city_id BIGINT REFERENCES cities(id) ON DELETE SET NULL,
    ADD COLUMN to_city_id BIGINT REFERENCES cities(id) ON DELETE SET NULL,
    ADD COLUMN fare_amount NUMERIC(12,2),
    ADD COLUMN fare_currency VARCHAR(3),
    ADD COLUMN fare_unit VARCHAR(10);

CREATE INDEX idx_transport_bookings_from_stop ON transport_bookings(from_stop_id) WHERE from_stop_id IS NOT NULL;
CREATE INDEX idx_transport_bookings_to_stop ON transport_bookings(to_stop_id) WHERE to_stop_id IS NOT NULL;

-- +goose Down
ALTER TABLE transport_bookings
    DROP COLUMN IF EXISTS from_stop_id,
    DROP COLUMN IF EXISTS to_stop_id,
    DROP COLUMN IF EXISTS from_city_id,
    DROP COLUMN IF EXISTS to_city_id,
    DROP COLUMN IF EXISTS fare_amount,
    DROP COLUMN IF EXISTS fare_currency,
    DROP COLUMN IF EXISTS fare_unit;

DROP TABLE IF EXISTS transport_departure_fares;
DROP TABLE IF EXISTS transport_listing_fares;
DROP TABLE IF EXISTS transport_departure_stops;

DROP INDEX IF EXISTS idx_transport_departures_vehicle;
ALTER TABLE transport_listing_departures
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS vehicle_id,
    DROP COLUMN IF EXISTS drivers_count,
    DROP COLUMN IF EXISTS trip_type,
    DROP COLUMN IF EXISTS takes_parcels,
    DROP COLUMN IF EXISTS extra_info,
    DROP COLUMN IF EXISTS customized;

ALTER TABLE transport_listing_stops
    DROP CONSTRAINT IF EXISTS transport_listing_stops_owner_key,
    DROP CONSTRAINT IF EXISTS transport_listing_stops_arrive_check,
    DROP CONSTRAINT IF EXISTS transport_listing_stops_depart_check,
    DROP COLUMN IF EXISTS place,
    DROP COLUMN IF EXISTS place_details,
    DROP COLUMN IF EXISTS arrive_day,
    DROP COLUMN IF EXISTS arrive_time,
    DROP COLUMN IF EXISTS depart_day,
    DROP COLUMN IF EXISTS depart_time,
    DROP COLUMN IF EXISTS time_approx,
    DROP COLUMN IF EXISTS boarding,
    DROP COLUMN IF EXISTS alighting,
    DROP COLUMN IF EXISTS is_transfer,
    DROP COLUMN IF EXISTS transfer_note;

-- Стара схема не допускає повторів міста: лишається перша зупинка.
DELETE FROM transport_listing_stops s
USING transport_listing_stops first
WHERE first.listing_id = s.listing_id AND first.city_id = s.city_id AND first.sort_order < s.sort_order;
ALTER TABLE transport_listing_stops
    ADD CONSTRAINT transport_listing_stops_listing_id_city_id_key UNIQUE (listing_id, city_id);

ALTER TABLE transport_listings
    DROP COLUMN IF EXISTS trip_type,
    DROP COLUMN IF EXISTS takes_parcels,
    DROP COLUMN IF EXISTS extra_info,
    DROP COLUMN IF EXISTS drivers_count;
