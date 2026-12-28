package postgres

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

// TransportConfirmError — зміна зачепить пасажирів: перевізник має її підтвердити.
type TransportConfirmError struct {
	Cancelled []domain.TransportDateBookings
	Changed   []domain.TransportDateBookings
}

func (e *TransportConfirmError) Error() string { return "transport: change affects active bookings" }

// transportChangeableSQL — виїзд d, який ще можна змінити або скасувати:
// не минулий, не скасований, і автобус із пасажирами ще не вирушив.
const transportChangeableSQL = `(d.status = 'scheduled' AND d.depart_on >= ` + transportTodaySQL + ` AND NOT ` + transportDepartedSQL + `)`

const transportDepartedSQL = `(EXISTS (SELECT 1 FROM transport_departure_stops z
		WHERE z.departure_id = d.id AND z.position = 1 AND z.depart_at <= NOW())
	AND EXISTS (SELECT 1 FROM transport_bookings zb WHERE zb.departure_id = d.id AND zb.status IN ('pending', 'confirmed')))`

// transportBooking — активне бронювання з поїздкою очима пасажира.
type transportBooking struct {
	ID        int64
	UserID    int64
	ListingID int64
	DepartOn  string // дата виїзду з першого міста
	Date      string // місцева дата посадки
	Scheduled bool   // виїзд не скасовано й не видалено
	Valid     bool   // ділянка існує і дозволена
	VehicleID *int64
	Route     string
	Carrier   string
	Trip      transportBookingTrip
}

type transportBookingTrip struct{ Board, Alight, FromPlace, ToPlace, Vehicle string }

func bookingsTx(ctx context.Context, tx pgx.Tx, where string, arg any) ([]transportBooking, error) {
	rows, err := tx.Query(ctx, `
		SELECT b.id, b.user_id, b.listing_id, COALESCE(d.depart_on, b.depart_on)::text,
			COALESCE(f.depart_local::date, f.arrive_local::date, b.depart_on, d.depart_on)::text,
			COALESCE(d.status = 'scheduled', FALSE),
			COALESCE(b.from_stop_id = f.id AND b.to_stop_id = t.id AND f.position < t.position AND f.boarding AND t.alighting, FALSE),
			d.vehicle_id, COALESCE(cf.name || ' → ' || ct.name, `+transportRouteSQL+`),
			COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name),
			COALESCE(to_char(COALESCE(f.depart_local, f.arrive_local), 'YYYY-MM-DD"T"HH24:MI'), ''),
			COALESCE(to_char(COALESCE(t.arrive_local, t.depart_local), 'YYYY-MM-DD"T"HH24:MI'), ''),
			COALESCE(concat_ws(', ', NULLIF(f.place, ''), NULLIF(f.place_details, '')), ''),
			COALESCE(concat_ws(', ', NULLIF(t.place, ''), NULLIF(t.place_details, '')), ''),
			COALESCE(btrim(v.brand || ' ' || v.model), l.vehicle_brand)
		FROM transport_bookings b
		JOIN transport_listings l ON l.id = b.listing_id
		JOIN providers p ON p.id = l.provider_id
		LEFT JOIN carrier_profiles cp ON cp.provider_id = l.provider_id
		LEFT JOIN transport_listing_departures d ON d.id = b.departure_id
		LEFT JOIN carrier_vehicles v ON v.id = d.vehicle_id
		-- Старе бронювання без зупинок — це весь маршрут.
		LEFT JOIN transport_departure_stops f ON f.departure_id = d.id AND f.id = COALESCE(b.from_stop_id,
			(SELECT id FROM transport_departure_stops WHERE departure_id = d.id ORDER BY position LIMIT 1))
		LEFT JOIN transport_departure_stops t ON t.departure_id = d.id AND t.id = COALESCE(b.to_stop_id,
			(SELECT id FROM transport_departure_stops WHERE departure_id = d.id ORDER BY position DESC LIMIT 1))
		LEFT JOIN cities cf ON cf.id = b.from_city_id
		LEFT JOIN cities ct ON ct.id = b.to_city_id
		WHERE b.status IN ('pending', 'confirmed') AND `+where+`
		ORDER BY d.depart_on, b.id`, arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (b transportBooking, err error) {
		err = row.Scan(&b.ID, &b.UserID, &b.ListingID, &b.DepartOn, &b.Date, &b.Scheduled, &b.Valid, &b.VehicleID, &b.Route, &b.Carrier,
			&b.Trip.Board, &b.Trip.Alight, &b.Trip.FromPlace, &b.Trip.ToPlace, &b.Trip.Vehicle)
		return b, err
	})
}

// changeableBookingsTx — бронювання на виїзди рейсу, які ще можна змінити.
func changeableBookingsTx(ctx context.Context, tx pgx.Tx, listingID int64) ([]transportBooking, error) {
	return bookingsTx(ctx, tx, `b.listing_id = $1 AND `+transportChangeableSQL, listingID)
}

// settleBookingsTx порівнює бронювання з їхнім станом до зміни: скасовує ті, чий виїзд зник,
// і сповіщає пасажирів. Прибрати заброньовану зупинку не можна взагалі.
func settleBookingsTx(ctx context.Context, tx pgx.Tx, before []transportBooking, confirmed bool) error {
	if len(before) == 0 {
		return nil
	}
	ids := make([]int64, len(before))
	for i, b := range before {
		ids[i] = b.ID
	}
	after, err := bookingsTx(ctx, tx, `b.id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	var blocked, cancelled []transportBooking
	var changed [][2]transportBooking
	for _, b := range before {
		i := slices.IndexFunc(after, func(a transportBooking) bool { return a.ID == b.ID })
		switch {
		case i < 0:
			continue
		case !after[i].Scheduled:
			cancelled = append(cancelled, b)
		case b.Valid && !after[i].Valid:
			blocked = append(blocked, b)
		case len(tripChanges(b, after[i])) > 0:
			changed = append(changed, [2]transportBooking{b, after[i]})
		}
	}
	if err := bookedDates(blocked); err != nil {
		return err
	}
	if !confirmed && len(cancelled)+len(changed) > 0 {
		old := make([]transportBooking, len(changed))
		for i, c := range changed {
			old[i] = c[0]
		}
		return &TransportConfirmError{Cancelled: countByDate(cancelled), Changed: countByDate(old)}
	}
	if err := cancelBookingsTx(ctx, tx, cancelled); err != nil {
		return err
	}
	for _, c := range changed {
		if _, err := tx.Exec(ctx, `
			UPDATE transport_bookings b SET updated_at = NOW(),
				depart_on = COALESCE(f.depart_local::date, f.arrive_local::date, d.depart_on),
				arrive_on = COALESCE(t.arrive_local::date, t.depart_local::date, d.arrive_on)
			FROM transport_listing_departures d, transport_departure_stops f, transport_departure_stops t
			WHERE b.id = $1 AND d.id = b.departure_id AND f.id = b.from_stop_id AND t.id = b.to_stop_id`, c[0].ID); err != nil {
			return err
		}
		n := bookingNotice(c[0])
		n.Changes = tripChanges(c[0], c[1])
		if err := notifyTransportTx(ctx, tx, c[0].UserID, domain.NoticeTransportBookingChanged, n, true); err != nil {
			return err
		}
	}
	return nil
}

func cancelBookingsTx(ctx context.Context, tx pgx.Tx, items []transportBooking) error {
	for _, b := range items {
		if _, err := tx.Exec(ctx, `UPDATE transport_bookings SET status = 'cancelled', updated_at = NOW() WHERE id = $1`, b.ID); err != nil {
			return err
		}
		if err := notifyTransportTx(ctx, tx, b.UserID, domain.NoticeTransportBookingCancelled, bookingNotice(b), true); err != nil {
			return err
		}
	}
	return nil
}

func bookingNotice(b transportBooking) domain.TransportNotice {
	return domain.TransportNotice{RideID: b.ListingID, Route: b.Route, Carrier: b.Carrier, Date: b.Date}
}

func tripChanges(old, now transportBooking) []domain.TransportNoticeChange {
	var out []domain.TransportNoticeChange
	add := func(field, a, b string) {
		if a != b {
			out = append(out, domain.TransportNoticeChange{Field: field, Old: a, New: b})
		}
	}
	add("board", old.Trip.Board, now.Trip.Board)
	add("alight", old.Trip.Alight, now.Trip.Alight)
	add("from_place", old.Trip.FromPlace, now.Trip.FromPlace)
	add("to_place", old.Trip.ToPlace, now.Trip.ToPlace)
	// Уперше вказане авто старого рейсу — це не заміна.
	if old.VehicleID != nil && now.VehicleID != nil && *old.VehicleID != *now.VehicleID {
		out = append(out, domain.TransportNoticeChange{Field: "vehicle", Old: old.Trip.Vehicle, New: now.Trip.Vehicle})
	}
	return out
}

func countByDate(items []transportBooking) []domain.TransportDateBookings {
	out := []domain.TransportDateBookings{}
	for _, b := range items { // items впорядковані за датою
		if n := len(out); n > 0 && out[n-1].Date == b.DepartOn {
			out[n-1].Bookings++
		} else {
			out = append(out, domain.TransportDateBookings{Date: b.DepartOn, Bookings: 1})
		}
	}
	return out
}
