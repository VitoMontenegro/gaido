package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

type TransportBookingRepo struct{ db *DB }

func NewTransportBookingRepo(db *DB) *TransportBookingRepo { return &TransportBookingRepo{db: db} }

var (
	ErrBookingDeparture = errors.New("booking: departure does not belong to the listing or is cancelled")
	ErrBookingPast      = errors.New("booking: boarding has already passed")
	ErrBookingSeats     = errors.New("booking: not enough free seats")
)

// lockDepartureTx блокує виїзд до кінця транзакції: перевірка місць і запис бронювання йдуть по черзі,
// тому дві заявки не займуть одне місце.
func lockDepartureTx(ctx context.Context, tx pgx.Tx, departureID int64) (listingID int64, status string, err error) {
	err = tx.QueryRow(ctx, `
		SELECT listing_id, status FROM transport_listing_departures WHERE id = $1 FOR UPDATE`, departureID).Scan(&listingID, &status)
	return listingID, status, err
}

// Create бронює ділянку FromStopID → ToStopID, а без зупинок — весь маршрут.
// Зупинки, місцеві дати посадки й висадки та ціна зберігаються на момент бронювання.
func (r *TransportBookingRepo) Create(ctx context.Context, b domain.TransportBooking) (int64, error) {
	if b.DepartureID == nil {
		return 0, ErrBookingDeparture
	}
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	listingID, status, err := lockDepartureTx(ctx, tx, *b.DepartureID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if err != nil || listingID != b.ListingID || status != domain.TransportDepartureScheduled {
		return 0, ErrBookingDeparture
	}
	// Рейс могли зняти з публікації, поки ця заявка чекала на блокування.
	var published bool
	if err := tx.QueryRow(ctx, `SELECT status = $2 FROM transport_listings WHERE id = $1`,
		listingID, domain.TransportListingPublished).Scan(&published); err != nil {
		return 0, err
	}
	if !published {
		return 0, ErrBookingDeparture
	}

	var from, to int64
	var allowed, ahead bool
	var free int
	var departOn string
	var arriveOn *string
	chosen := b.FromStopID != nil || b.ToStopID != nil
	err = tx.QueryRow(ctx, `
		SELECT f.id, t.id, f.boarding AND t.alighting, `+transportBoardingAheadSQL+`, `+transportSegmentFreeSQL+`,
			`+transportBoardOnSQL+`::text,
			COALESCE(t.arrive_local::date, t.depart_local::date, d.arrive_on)::text
		FROM `+transportSegmentsSQL+`
		WHERE d.id = $1 AND CASE WHEN $2 THEN f.id = $3 AND t.id = $4 ELSE `+transportWholeRouteSQL+` END`,
		*b.DepartureID, chosen, b.FromStopID, b.ToStopID,
	).Scan(&from, &to, &allowed, &ahead, &free, &departOn, &arriveOn)
	switch {
	case errors.Is(err, pgx.ErrNoRows) || (err == nil && !allowed):
		return 0, ErrTransportSegment
	case err != nil:
		return 0, err
	case !ahead:
		return 0, ErrBookingPast
	case free < b.Seats:
		return 0, ErrBookingSeats
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO transport_bookings (
			listing_id, departure_id, user_id, provider_id, seats,
			passenger_name, passenger_phone, passenger_email, comment, status, depart_on, arrive_on,
			from_stop_id, to_stop_id, from_city_id, to_city_id, fare_amount, fare_currency, fare_unit
		)
		SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11::text::date,$12::text::date,
			f.id, t.id, f.city_id, t.city_id, df.amount,
			CASE WHEN df.amount IS NOT NULL THEN df.currency END, CASE WHEN df.amount IS NOT NULL THEN df.unit END
		FROM transport_departure_stops f
		JOIN transport_departure_stops t ON t.id = $14`+transportSegmentFareJoinSQL+`
		WHERE f.id = $13
		RETURNING id`,
		b.ListingID, b.DepartureID, b.UserID, b.ProviderID, b.Seats,
		b.PassengerName, b.PassengerPhone, b.PassengerEmail, b.Comment, b.Status, departOn, arriveOn, from, to,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func (r *TransportBookingRepo) GetByID(ctx context.Context, id int64) (*domain.TransportBooking, error) {
	return r.scanBooking(r.db.Pool.QueryRow(ctx, bookingSelectSQL+` WHERE b.id=$1`, id))
}

const bookingSelectSQL = `
	SELECT b.id, b.listing_id, b.departure_id, b.user_id, b.provider_id, b.seats,
		b.passenger_name, b.passenger_phone, b.passenger_email, b.comment, b.status,
		b.created_at, b.updated_at,
		COALESCE(COALESCE(b.depart_on, d.depart_on)::text, ''),
		COALESCE(NULLIF(l.company_name, ''), NULLIF(l.driver_names, ''), p.display_name),
		COALESCE(b.fare_amount, 0), COALESCE(b.fare_currency, ''), COALESCE(b.fare_unit, ''),
		COALESCE(cf.name || ' → ' || ct.name, ''), b.from_stop_id, b.to_stop_id,
		COALESCE(sf.place, ''), COALESCE(st.place, ''),
		COALESCE(to_char(COALESCE(sf.depart_local, sf.arrive_local), 'YYYY-MM-DD"T"HH24:MI'), ''),
		COALESCE(to_char(COALESCE(st.arrive_local, st.depart_local), 'YYYY-MM-DD"T"HH24:MI'), ''),
		p.display_name, p.website_slug
	FROM transport_bookings b
	JOIN transport_listings l ON l.id = b.listing_id
	JOIN providers p ON p.id = b.provider_id
	LEFT JOIN transport_listing_departures d ON d.id = b.departure_id
	LEFT JOIN cities cf ON cf.id = b.from_city_id
	LEFT JOIN cities ct ON ct.id = b.to_city_id
	LEFT JOIN transport_departure_stops sf ON sf.id = b.from_stop_id
	LEFT JOIN transport_departure_stops st ON st.id = b.to_stop_id`

func (r *TransportBookingRepo) scanBooking(row pgx.Row) (*domain.TransportBooking, error) {
	var b domain.TransportBooking
	var depID *int64
	err := row.Scan(
		&b.ID, &b.ListingID, &depID, &b.UserID, &b.ProviderID, &b.Seats,
		&b.PassengerName, &b.PassengerPhone, &b.PassengerEmail, &b.Comment, &b.Status,
		&b.CreatedAt, &b.UpdatedAt, &b.DepartOn, &b.ListingTitle,
		&b.PriceAmount, &b.PriceCurrency, &b.PriceUnit, &b.RouteLabel, &b.FromStopID, &b.ToStopID,
		&b.FromPlace, &b.ToPlace, &b.BoardLocal, &b.AlightLocal, &b.ProviderName, &b.ProviderSlug,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b.DepartureID = depID
	return &b, nil
}

func (r *TransportBookingRepo) ListByUser(ctx context.Context, userID int64) ([]domain.TransportBooking, error) {
	rows, err := r.db.Pool.Query(ctx, bookingSelectSQL+`
		WHERE b.user_id=$1 ORDER BY b.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanBookings(rows)
}

func (r *TransportBookingRepo) ListByProviderID(ctx context.Context, providerID int64) ([]domain.TransportBooking, error) {
	rows, err := r.db.Pool.Query(ctx, bookingSelectSQL+`
		WHERE b.provider_id=$1 ORDER BY b.created_at DESC`, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanBookings(rows)
}

func (r *TransportBookingRepo) scanBookings(rows pgx.Rows) ([]domain.TransportBooking, error) {
	var items []domain.TransportBooking
	for rows.Next() {
		var b domain.TransportBooking
		var depID *int64
		if err := rows.Scan(
			&b.ID, &b.ListingID, &depID, &b.UserID, &b.ProviderID, &b.Seats,
			&b.PassengerName, &b.PassengerPhone, &b.PassengerEmail, &b.Comment, &b.Status,
			&b.CreatedAt, &b.UpdatedAt, &b.DepartOn, &b.ListingTitle,
			&b.PriceAmount, &b.PriceCurrency, &b.PriceUnit, &b.RouteLabel, &b.FromStopID, &b.ToStopID,
			&b.FromPlace, &b.ToPlace, &b.BoardLocal, &b.AlightLocal, &b.ProviderName, &b.ProviderSlug,
		); err != nil {
			return nil, err
		}
		b.DepartureID = depID
		items = append(items, b)
	}
	return items, rows.Err()
}

// ErrBookingTripStarted — підтверджене бронювання не можна скасувати, коли поїздка вже почалася:
// інакше перевізник міг би заднім числом позбавити пасажира права на відгук.
var ErrBookingTripStarted = errors.New("booking: trip has already started")

// SetStatus змінює статус. Скасоване бронювання вже звільнило місця, тому повернути його можна,
// лише якщо їх досі вистачає (інакше ErrBookingSeats).
func (r *TransportBookingRepo) SetStatus(ctx context.Context, id, providerID int64, status string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Спершу виїзд, потім бронювання — той самий порядок блокувань, що й під час збереження рейсу.
	var departureID *int64
	if err := tx.QueryRow(ctx, `SELECT departure_id FROM transport_bookings WHERE id=$1 AND provider_id=$2`,
		id, providerID).Scan(&departureID); err != nil {
		return err
	}
	if departureID != nil {
		if _, _, err := lockDepartureTx(ctx, tx, *departureID); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	var current string
	var started bool
	if err := tx.QueryRow(ctx, `
		SELECT status, COALESCE(depart_on <= `+transportTodaySQL+`, FALSE)
		FROM transport_bookings WHERE id=$1 AND provider_id=$2 FOR UPDATE`, id, providerID).Scan(&current, &started); err != nil {
		return err
	}
	if status == domain.TransportBookingCancelled && started &&
		(current == domain.TransportBookingConfirmed || current == domain.TransportBookingCompleted) {
		return ErrBookingTripStarted
	}
	if current == domain.TransportBookingCancelled && status != domain.TransportBookingCancelled {
		// Скасований виїзд або рейс не повертає пасажирів разом із бронюванням.
		var off bool
		if err := tx.QueryRow(ctx, `
			SELECT l.status = 'cancelled' OR COALESCE(d.status = 'cancelled', FALSE)
			FROM transport_bookings b JOIN transport_listings l ON l.id = b.listing_id
			LEFT JOIN transport_listing_departures d ON d.id = b.departure_id WHERE b.id = $1`, id).Scan(&off); err != nil {
			return err
		}
		if off {
			return ErrBookingDeparture
		}
		var enough bool
		// Без виїзду перевіряти нічого; якщо зупинку прибрали, бронювання займає весь маршрут.
		err := tx.QueryRow(ctx, `
			SELECT `+transportSegmentFreeSQL+` >= b.seats
			FROM `+transportSegmentsSQL+`
			JOIN transport_bookings b ON b.departure_id = d.id AND b.id = $1
			WHERE (f.id = b.from_stop_id AND t.id = b.to_stop_id) OR (`+transportWholeRouteSQL+`)
			ORDER BY (f.id = b.from_stop_id AND t.id = b.to_stop_id) IS TRUE DESC LIMIT 1`, id).Scan(&enough)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && !enough {
			return ErrBookingSeats
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE transport_bookings SET status=$2, updated_at=NOW() WHERE id=$1`, id, status); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TransportBookingRepo) ListCompanions(ctx context.Context, listingID int64, departureID *int64, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 10
	}
	args := []any{listingID, domain.TransportBookingCancelled}
	q := `
		SELECT b.seats, b.passenger_name, b.status
		FROM transport_bookings b
		WHERE b.listing_id=$1 AND b.status <> $2`
	argN := 3
	if departureID != nil && *departureID > 0 {
		q += fmt.Sprintf(` AND b.departure_id=$%d`, argN)
		args = append(args, *departureID)
		argN++
	}
	q += fmt.Sprintf(` ORDER BY b.created_at DESC LIMIT $%d`, argN)
	args = append(args, limit)

	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var seats int
		var name, status string
		if err := rows.Scan(&seats, &name, &status); err != nil {
			return nil, err
		}
		initials := "?"
		if name != "" {
			runes := []rune(name)
			if len(runes) > 0 {
				initials = string(runes[0]) + "."
			}
		}
		out = append(out, map[string]any{
			"seats": seats, "name": initials, "status": status,
		})
	}
	return out, rows.Err()
}
