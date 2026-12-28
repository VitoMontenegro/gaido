-- Перенесення наявних рейсів, дат і бронювань у модель виїздів та ділянок (000109).
-- Невідоме лишається порожнім: тип поїздки, час і місце проміжних зупинок, ціни інших ділянок.

-- +goose Up
-- kind і parcels_accepted=false раніше були значеннями за замовчуванням, а не відповіддю перевізника.
UPDATE transport_listings SET
    takes_parcels = CASE WHEN parcels_accepted THEN TRUE END,
    extra_info = CASE WHEN parcels_accepted THEN parcels_terms ELSE '' END;

UPDATE transport_listing_departures d SET
    vehicle_id = l.vehicle_id, takes_parcels = l.takes_parcels, extra_info = l.extra_info
FROM transport_listings l WHERE l.id = d.listing_id;

-- На початку лише посадка, у кінці лише висадка.
UPDATE transport_listing_stops s SET
    alighting = FALSE, depart_day = 0, depart_time = l.depart_time
FROM transport_listings l
WHERE l.id = s.listing_id
    AND s.sort_order = (SELECT MIN(sort_order) FROM transport_listing_stops WHERE listing_id = s.listing_id);

UPDATE transport_listing_stops s SET boarding = FALSE
WHERE s.sort_order = (SELECT MAX(sort_order) FROM transport_listing_stops WHERE listing_id = s.listing_id)
    AND s.sort_order > (SELECT MIN(sort_order) FROM transport_listing_stops WHERE listing_id = s.listing_id);

INSERT INTO transport_departure_stops (departure_id, template_stop_id, position, city_id, timezone,
    arrive_local, depart_local, time_approx, boarding, alighting)
SELECT d.id, s.id, ROW_NUMBER() OVER (PARTITION BY d.id ORDER BY s.sort_order), s.city_id, c.timezone,
    CASE WHEN NOT s.boarding AND d.arrive_on BETWEEN d.depart_on AND d.depart_on + 30
        THEN d.arrive_on + l.arrive_time_approx END,
    d.depart_on + s.depart_time,
    NOT s.boarding AND l.arrive_time_approx IS NOT NULL,
    s.boarding, s.alighting
FROM transport_listing_departures d
JOIN transport_listings l ON l.id = d.listing_id
JOIN transport_listing_stops s ON s.listing_id = d.listing_id
JOIN cities c ON c.id = s.city_id;

-- Прибуття не пізніше за відправлення — помилка у старих даних: час прибуття невідомий.
UPDATE transport_departure_stops t SET arrive_local = NULL
FROM transport_departure_stops f
WHERE f.departure_id = t.departure_id AND f.position = 1 AND t.position > 1 AND t.arrive_at <= f.depart_at;
UPDATE transport_departure_stops SET time_approx = FALSE
WHERE time_approx AND arrive_local IS NULL AND depart_local IS NULL;

-- Час прибуття шаблону — за найближчим виїздом, де він відомий, інакше за останнім минулим.
UPDATE transport_listing_stops s SET
    arrive_day = x.arrive_day, arrive_time = x.arrive_time, time_approx = TRUE
FROM (
    SELECT DISTINCT ON (d.listing_id) ds.template_stop_id,
        ds.arrive_local::date - d.depart_on AS arrive_day, ds.arrive_local::time AS arrive_time
    FROM transport_departure_stops ds
    JOIN transport_listing_departures d ON d.id = ds.departure_id
    WHERE ds.arrive_local IS NOT NULL
    ORDER BY d.listing_id, d.depart_on < (NOW() AT TIME ZONE 'Europe/Kyiv')::date,
        ABS(d.depart_on - (NOW() AT TIME ZONE 'Europe/Kyiv')::date)
) x
WHERE x.template_stop_id = s.id;

-- Ціна рейсу — це тариф «перша → остання зупинка». 0 означало «не вказано».
INSERT INTO transport_listing_fares (listing_id, from_stop_id, to_stop_id, amount, currency, unit)
SELECT l.id, f.id, t.id, l.price_amount, l.price_currency, l.price_unit
FROM transport_listings l
JOIN transport_listing_stops f ON f.listing_id = l.id
    AND f.sort_order = (SELECT MIN(sort_order) FROM transport_listing_stops WHERE listing_id = l.id)
JOIN transport_listing_stops t ON t.listing_id = l.id
    AND t.sort_order = (SELECT MAX(sort_order) FROM transport_listing_stops WHERE listing_id = l.id)
WHERE l.price_amount > 0 AND f.id <> t.id;

INSERT INTO transport_departure_fares (departure_id, from_stop_id, to_stop_id, amount, currency, unit)
SELECT f.departure_id, f.id, t.id, lf.amount, lf.currency, lf.unit
FROM transport_listing_fares lf
JOIN transport_departure_stops f ON f.template_stop_id = lf.from_stop_id
JOIN transport_departure_stops t ON t.template_stop_id = lf.to_stop_id AND t.departure_id = f.departure_id;

-- Досі бронювали весь маршрут. Ціни на момент бронювання не зберігалися, тому береться поточна.
-- Бронювання без виїзду лишаються без зупинок.
UPDATE transport_bookings b SET
    from_stop_id = f.id, to_stop_id = t.id, from_city_id = f.city_id, to_city_id = t.city_id,
    fare_amount = df.amount, fare_currency = df.currency, fare_unit = df.unit
FROM transport_listing_departures d
JOIN transport_departure_stops f ON f.departure_id = d.id AND f.position = 1
JOIN transport_departure_stops t ON t.departure_id = d.id
    AND t.position = (SELECT MAX(position) FROM transport_departure_stops WHERE departure_id = d.id)
LEFT JOIN transport_departure_fares df ON df.from_stop_id = f.id AND df.to_stop_id = t.id
WHERE d.id = b.departure_id AND d.listing_id = b.listing_id AND f.id <> t.id;

-- +goose Down
-- Дані видаляє відкат 000109 разом із таблицями й колонками; тут очищення дозволяє застосувати міграцію знову.
UPDATE transport_bookings SET from_stop_id = NULL, to_stop_id = NULL, from_city_id = NULL, to_city_id = NULL,
    fare_amount = NULL, fare_currency = NULL, fare_unit = NULL;
DELETE FROM transport_departure_stops;
DELETE FROM transport_listing_fares;
UPDATE transport_listing_stops SET arrive_day = NULL, arrive_time = NULL, depart_day = NULL, depart_time = NULL,
    time_approx = FALSE, boarding = TRUE, alighting = TRUE;
