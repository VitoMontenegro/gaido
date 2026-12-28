package postgres

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

// ErrTransportSegment — ділянку змінено, вона не належить рейсу або вже недоступна.
var ErrTransportSegment = errors.New("transport: segment is not available")

// Ділянка — пара зупинок одного виїзду. Аліаси в усіх фрагментах:
// l — рейс, d — виїзд, f — посадка, t — висадка.
const (
	transportSegmentsSQL = `transport_listings l
		JOIN transport_listing_departures d ON d.listing_id = l.id
		JOIN transport_departure_stops f ON f.departure_id = d.id
		JOIN transport_departure_stops t ON t.departure_id = d.id AND t.position > f.position`

	// На проміжній зупинці без стоянки вказано лише один момент: він і прибуття, і відправлення.
	transportBoardAtSQL  = `COALESCE(f.depart_at, f.arrive_at)`
	transportAlightAtSQL = `COALESCE(t.arrive_at, t.depart_at)`

	// Час зупинки невідомий (старі рейси) — береться дата виїзду рейсу з позначкою «час уточнюйте».
	transportBoardOnSQL = `COALESCE(f.depart_local::date, f.arrive_local::date, d.depart_on)`

	// Посадка ще попереду: рейс міг уже виїхати з першого міста.
	transportBoardingAheadSQL = `COALESCE(` + transportBoardAtSQL + ` > NOW(), d.depart_on >= ` + transportTodaySQL + `)`

	// Ділянка, на яку ще приймають пасажирів; вільні місця перевіряються окремо.
	transportSegmentOpenSQL = `d.status = 'scheduled' AND f.boarding AND t.alighting AND ` + transportBoardingAheadSQL

	// Уся поїздка: перша → остання зупинка.
	transportWholeRouteSQL = `f.position = (SELECT MIN(position) FROM transport_departure_stops WHERE departure_id = d.id)
		AND t.position = (SELECT MAX(position) FROM transport_departure_stops WHERE departure_id = d.id)`

	// Вільні місця на найзавантаженішому відрізку ділянки. Відрізок p — від зупинки p до наступної.
	// Бронювання, чию зупинку прибрали або переставили, займає весь маршрут.
	transportSegmentFreeSQL = `(COALESCE(d.seats_left, l.seats_total) - COALESCE((
		SELECT MAX(x.taken) FROM (
			SELECT SUM(b.seats) AS taken
			FROM transport_departure_stops p
			JOIN transport_bookings b ON b.departure_id = p.departure_id AND b.status <> 'cancelled'
			LEFT JOIN transport_departure_stops bf ON bf.id = b.from_stop_id
			LEFT JOIN transport_departure_stops bt ON bt.id = b.to_stop_id
			WHERE p.departure_id = d.id AND p.position >= f.position AND p.position < t.position
				AND ((bf.position < bt.position) IS NOT TRUE OR (bf.position <= p.position AND p.position < bt.position))
			GROUP BY p.id
		) x), 0))::int`
)

const transportSegmentColumnsSQL = `f.id, t.id, ` + transportBoardOnSQL + `::text, ` + transportBoardAtSQL + ` IS NULL,
	(EXTRACT(EPOCH FROM ` + transportAlightAtSQL + ` - ` + transportBoardAtSQL + `) / 60)::int,
	(SELECT COUNT(*) FROM transport_departure_stops m WHERE m.departure_id = d.id AND m.is_transfer
		AND m.position > f.position AND m.position < t.position),
	df.amount, COALESCE(df.currency, ''), COALESCE(df.unit, '')`

const transportSegmentFareJoinSQL = ` LEFT JOIN transport_departure_fares df ON df.from_stop_id = f.id AND df.to_stop_id = t.id`

type segmentRow struct {
	domain.TransportSegment
	amount         *float64
	currency, unit string
}

func (s *segmentRow) dest() []any {
	return []any{&s.FromStopID, &s.ToStopID, &s.BoardOn, &s.BoardTimeUnknown, &s.DurationMinutes, &s.Transfers,
		&s.amount, &s.currency, &s.unit}
}

func (s *segmentRow) segment() domain.TransportSegment {
	if s.amount != nil {
		s.Fare = &domain.TransportRoutePrice{Amount: *s.amount, Currency: s.currency, Unit: s.unit}
	}
	return s.TransportSegment
}

// transportTripInfoSQL — рейс, перевізник і автомобіль; JOIN-и — transportTripInfoJoinSQL.
var transportTripInfoSQL = `l.id, d.id, d.depart_on::text, l.provider_id,
	COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name),
	COALESCE(NULLIF(cp.website_slug, ''), p.website_slug, ''), COALESCE(cp.carrier_type, ''), COALESCE(cp.experience_years, 0), COALESCE(cp.experience_months, 0),
	` + carrierDocumentsCompleteSQL + `,
	COALESCE(v.vehicle_type, ''), COALESCE(v.brand, l.vehicle_brand), COALESCE(v.model, ''), v.year, COALESCE(v.seats, l.seats_total),
	CASE WHEN v.id IS NULL THEN array_remove(ARRAY[l.vehicle_photo_url::text], '')
		ELSE array_remove(ARRAY[v.photo_url::text], '') || ARRAY(
			SELECT ph.storage_key::text FROM carrier_vehicle_photos ph
			WHERE ph.vehicle_id = v.id AND ph.storage_key NOT IN ('', v.photo_url)
			ORDER BY ph.is_primary DESC, ph.sort_order, ph.id) END,
	d.drivers_count, d.trip_type, d.takes_parcels, d.extra_info`

const transportTripInfoJoinSQL = `
	JOIN providers p ON p.id = l.provider_id
	LEFT JOIN carrier_profiles cp ON cp.provider_id = l.provider_id
	LEFT JOIN carrier_vehicles v ON v.id = d.vehicle_id`

func tripInfoDest(i *domain.TransportTripInfo) []any {
	return []any{&i.RideID, &i.DepartureID, &i.DepartOn, &i.Carrier.ProviderID, &i.Carrier.Name, &i.Carrier.Slug,
		&i.Carrier.CarrierType, &i.Carrier.ExperienceYears, &i.Carrier.ExperienceMonths, &i.Carrier.DocumentsComplete, &i.Vehicle.Type, &i.Vehicle.Brand, &i.Vehicle.Model,
		&i.Vehicle.Year, &i.Vehicle.Seats, &i.Vehicle.Photos, &i.DriversCount, &i.TripType, &i.TakesParcels, &i.ExtraInfo}
}

type TransportSegmentSearch struct {
	FromCityID int64
	ToCityID   int64
	Date       string // місцева дата посадки, YYYY-MM-DD
	Passengers int
}

// SearchSegments повертає всі ділянки A → B, доступні на дату, за часом посадки.
func (r *TransportRepo) SearchSegments(ctx context.Context, p TransportSegmentSearch) ([]domain.TransportSearchItem, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT `+transportTripInfoSQL+`, `+transportSegmentColumnsSQL+`, `+transportWholeRouteSQL+`
		FROM `+transportSegmentsSQL+transportSegmentFareJoinSQL+transportTripInfoJoinSQL+`
		WHERE l.status = $1 AND f.city_id = $2 AND t.city_id = $3
			AND `+transportBoardOnSQL+` = $4::date
			AND `+transportSegmentOpenSQL+`
			AND `+transportSegmentFreeSQL+` >= $5
		ORDER BY `+transportBoardAtSQL+` NULLS LAST, d.id, f.position, t.position`,
		domain.TransportListingPublished, p.FromCityID, p.ToCityID, p.Date, p.Passengers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.TransportSearchItem{}
	var whole []bool
	for rows.Next() {
		var item domain.TransportSearchItem
		var seg segmentRow
		var full bool
		if err := rows.Scan(append(append(tripInfoDest(&item.TransportTripInfo), seg.dest()...), &full)...); err != nil {
			return nil, err
		}
		item.Segment = seg.segment()
		items = append(items, item)
		whole = append(whole, full)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].DepartureID
	}
	stops, err := r.departureStops(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		item := &items[i]
		list := stops[item.DepartureID]
		for _, s := range list {
			switch s.ID {
			case item.Segment.FromStopID:
				item.From = s
			case item.Segment.ToStopID:
				item.To = s
			}
		}
		if !whole[i] && len(list) > 0 {
			first, last := list[0], list[len(list)-1]
			item.FullRoute = &domain.TransportReviewRoute{
				From: domain.TransportRouteCity{Name: first.CityName, Slug: first.CitySlug},
				To:   domain.TransportRouteCity{Name: last.CityName, Slug: last.CitySlug},
			}
		}
	}
	return items, nil
}

// departureStops — зупинки виїздів у порядку руху.
func (r *TransportRepo) departureStops(ctx context.Context, departureIDs []int64) (map[int64][]domain.TransportTripStop, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT s.departure_id, s.id, s.city_id, c.name, c.slug, COALESCE(co.name, ''), s.place, s.place_details, s.timezone,
			COALESCE(to_char(s.arrive_local, 'YYYY-MM-DD"T"HH24:MI'), ''), COALESCE(to_char(s.depart_local, 'YYYY-MM-DD"T"HH24:MI'), ''),
			s.time_approx, s.boarding, s.alighting, s.is_transfer, s.transfer_note
		FROM transport_departure_stops s
		JOIN cities c ON c.id = s.city_id
		LEFT JOIN countries co ON co.id = c.country_id
		WHERE s.departure_id = ANY($1) ORDER BY s.departure_id, s.position`, departureIDs)
	if err != nil {
		return nil, err
	}
	out := map[int64][]domain.TransportTripStop{}
	var dep int64
	var s domain.TransportTripStop
	_, err = pgx.ForEachRow(rows, []any{&dep, &s.ID, &s.CityID, &s.CityName, &s.CitySlug, &s.CountryName, &s.Place, &s.PlaceDetails,
		&s.Timezone, &s.ArriveLocal, &s.DepartLocal, &s.TimeApprox, &s.Boarding, &s.Alighting, &s.IsTransfer, &s.TransferNote}, func() error {
		out[dep] = append(out[dep], s)
		return nil
	})
	return out, err
}

type TransportTripParams struct {
	RideID      int64
	DepartureID int64 // 0 — найближчий доступний виїзд або виїзд обраних зупинок
	FromStopID  int64
	ToStopID    int64
	Passengers  int
}

// GetTrip повертає маршрут виїзду опублікованого рейсу. Обрана ділянка перевіряється повністю:
// якщо вона недоступна — ErrTransportSegment. Без ділянки й доступних виїздів — nil.
func (r *TransportRepo) GetTrip(ctx context.Context, p TransportTripParams) (*domain.TransportTrip, error) {
	var trip domain.TransportTrip
	var seg segmentRow
	chosen := p.FromStopID > 0 || p.ToStopID > 0
	err := r.db.Pool.QueryRow(ctx, `
		SELECT `+transportTripInfoSQL+`, `+transportSegmentColumnsSQL+`
		FROM `+transportSegmentsSQL+transportSegmentFareJoinSQL+transportTripInfoJoinSQL+`
		WHERE l.status = $1 AND l.id = $2 AND ($3::bigint = 0 OR d.id = $3)
			AND (NOT $4 OR (f.id = $5 AND t.id = $6))
			AND `+transportSegmentOpenSQL+`
			-- Обраний за посиланням виїзд показуємо, навіть коли місць уже немає.
			AND ((NOT $4 AND $3::bigint > 0) OR `+transportSegmentFreeSQL+` >= $7)
		ORDER BY d.depart_on, d.id, f.position, t.position LIMIT 1`,
		domain.TransportListingPublished, p.RideID, p.DepartureID, chosen, p.FromStopID, p.ToStopID, p.Passengers,
	).Scan(append(tripInfoDest(&trip.TransportTripInfo), seg.dest()...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		if chosen || p.DepartureID > 0 {
			return nil, ErrTransportSegment
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if chosen {
		s := seg.segment()
		trip.Segment = &s
	}
	stops, err := r.departureStops(ctx, []int64{trip.DepartureID})
	if err != nil {
		return nil, err
	}
	trip.Stops = stops[trip.DepartureID]
	if len(trip.Stops) > 1 {
		var fare domain.TransportRoutePrice
		err := r.db.Pool.QueryRow(ctx, `
			SELECT amount, currency, unit FROM transport_departure_fares
			WHERE from_stop_id = $1 AND to_stop_id = $2 AND amount IS NOT NULL`,
			trip.Stops[0].ID, trip.Stops[len(trip.Stops)-1].ID,
		).Scan(&fare.Amount, &fare.Currency, &fare.Unit)
		if err == nil {
			trip.FullFare = &fare
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	return &trip, nil
}

// CityToday — сьогоднішня дата за місцевим часом міста; pgx.ErrNoRows, якщо міста немає.
func (r *TransportRepo) CityToday(ctx context.Context, cityID int64) (string, error) {
	var day string
	err := r.db.Pool.QueryRow(ctx, `SELECT (NOW() AT TIME ZONE timezone)::date::text FROM cities WHERE id = $1`, cityID).Scan(&day)
	return day, err
}

// CatalogTrips — умови опублікованих рейсів перевізників, у яких посадка ще попереду; спершу найближчі.
// Виїзди одного рейсу з тим самим маршрутом і умовами зведені в найближчий. Заповненість не враховується.
func (r *TransportRepo) CatalogTrips(ctx context.Context, providerIDs []int64) (map[int64][]domain.TransportCatalogTrip, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT l.provider_id, l.id, d.id, d.depart_on::text, cf.name, cf.slug, ct.name, ct.slug,
			d.trip_type, d.takes_parcels, d.extra_info
		FROM transport_listings l
		JOIN transport_listing_departures d ON d.listing_id = l.id
		JOIN LATERAL (SELECT city_id, COALESCE(depart_at, arrive_at) AS at FROM transport_departure_stops
			WHERE departure_id = d.id ORDER BY position LIMIT 1) a ON TRUE
		JOIN LATERAL (SELECT city_id FROM transport_departure_stops
			WHERE departure_id = d.id ORDER BY position DESC LIMIT 1) z ON TRUE
		JOIN cities cf ON cf.id = a.city_id
		JOIN cities ct ON ct.id = z.city_id
		WHERE l.status = $1 AND l.provider_id = ANY($2) AND EXISTS (
			SELECT 1 FROM transport_departure_stops f
			JOIN transport_departure_stops t ON t.departure_id = f.departure_id AND t.position > f.position
			WHERE f.departure_id = d.id AND `+transportSegmentOpenSQL+`)
		ORDER BY d.depart_on, a.at NULLS LAST, d.id`, domain.TransportListingPublished, providerIDs)
	if err != nil {
		return nil, err
	}

	type conditions struct {
		ride                               int64
		from, to, tripType, parcels, extra string
	}
	seen := map[conditions]bool{}
	out := map[int64][]domain.TransportCatalogTrip{}
	var providerID int64
	var trip domain.TransportCatalogTrip
	_, err = pgx.ForEachRow(rows, []any{&providerID, &trip.RideID, &trip.DepartureID, &trip.DepartOn,
		&trip.From.Name, &trip.From.Slug, &trip.To.Name, &trip.To.Slug, &trip.TripType, &trip.TakesParcels, &trip.ExtraInfo}, func() error {
		key := conditions{ride: trip.RideID, from: trip.From.Slug, to: trip.To.Slug, extra: trip.ExtraInfo}
		if trip.TripType != nil {
			key.tripType = *trip.TripType
		}
		if trip.TakesParcels != nil {
			key.parcels = strconv.FormatBool(*trip.TakesParcels)
		}
		if !seen[key] {
			seen[key] = true
			out[providerID] = append(out[providerID], trip)
		}
		return nil
	})
	return out, err
}
