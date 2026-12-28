-- Одиниця тарифу рейсу: ціна за місце (seat) або за весь автомобіль (vehicle).
-- Для наявних рейсів ціна вважається ціною за місце.

-- +goose Up
ALTER TABLE transport_listings
    ADD COLUMN price_unit VARCHAR(10) NOT NULL DEFAULT 'seat'
        CONSTRAINT transport_listings_price_unit_check CHECK (price_unit IN ('seat', 'vehicle'));

-- Зайняті місця рахуються для кожної дати виїзду окремо.
CREATE INDEX idx_transport_bookings_departure ON transport_bookings(departure_id);

-- +goose Down
DROP INDEX IF EXISTS idx_transport_bookings_departure;
ALTER TABLE transport_listings DROP COLUMN IF EXISTS price_unit;
