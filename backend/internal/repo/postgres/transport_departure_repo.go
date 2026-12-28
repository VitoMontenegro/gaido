package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	// ErrTransportDeparture — виїзд уже відбувся, скасований або вирушив із пасажирами.
	ErrTransportDeparture = errors.New("transport: departure can no longer be changed")
	// ErrTransportSeriesRoute — у виїзду інші зупинки, ніж у серії: змінити наступні разом з ним не можна.
	ErrTransportSeriesRoute = errors.New("transport: departure route differs from the series")
)

// ListDepartureDetails — сьогоднішні й майбутні виїзди рейсу, включно зі скасованими.
func (r *TransportRepo) ListDepartureDetails(ctx context.Context, listingID int64) ([]domain.TransportDepartureDetails, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT d.id, d.listing_id, d.depart_on::text, d.status, d.customized, `+transportDepartedSQL+`,
			(SELECT COUNT(*) FROM transport_bookings b WHERE b.departure_id = d.id AND b.status IN ('pending', 'confirmed')),
			d.trip_type, d.takes_parcels, d.extra_info, d.drivers_count, d.vehicle_id
		FROM transport_listing_departures d
		WHERE d.listing_id = $1 AND d.depart_on >= `+transportTodaySQL+` ORDER BY d.depart_on`, listingID)
	if err != nil {
		return nil, err
	}
	out := []domain.TransportDepartureDetails{}
	index := map[int64]int{}
	ids := []int64{}
	var d domain.TransportDepartureDetails
	if _, err := pgx.ForEachRow(rows, []any{&d.ID, &d.ListingID, &d.DepartOn, &d.Status, &d.Customized, &d.Departed, &d.Bookings,
		&d.TripType.Value, &d.TakesParcels.Value, &d.ExtraInfo.Value, &d.DriversCount.Value, &d.VehicleID.Value}, func() error {
		index[d.ID] = len(out)
		ids = append(ids, d.ID)
		item := d
		item.Stops, item.Fares = []domain.TransportStop{}, []domain.TransportFare{}
		out = append(out, item)
		return nil
	}); err != nil {
		return nil, err
	}

	rows, err = r.db.Pool.Query(ctx, `
		SELECT s.departure_id, s.id, s.city_id, c.name, s.position, s.timezone, s.place, s.place_details,
			s.arrive_local::date - d.depart_on, COALESCE(to_char(s.arrive_local, 'HH24:MI'), ''),
			s.depart_local::date - d.depart_on, COALESCE(to_char(s.depart_local, 'HH24:MI'), ''),
			s.time_approx, s.boarding, s.alighting, s.is_transfer, s.transfer_note
		FROM transport_departure_stops s
		JOIN transport_listing_departures d ON d.id = s.departure_id
		JOIN cities c ON c.id = s.city_id
		WHERE s.departure_id = ANY($1) ORDER BY s.departure_id, s.position`, ids)
	if err != nil {
		return nil, err
	}
	var departureID int64
	var s domain.TransportStop
	var details domain.TransportStopDetails
	if _, err := pgx.ForEachRow(rows, append([]any{&departureID, &s.ID, &s.CityID, &s.CityName, &s.SortOrder, &details.Timezone},
		stopDetailsDest(&details)...), func() error {
		stop, copied := s, details
		stop.TransportStopDetails = &copied
		item := &out[index[departureID]]
		item.Stops = append(item.Stops, stop)
		return nil
	}); err != nil {
		return nil, err
	}

	rows, err = r.db.Pool.Query(ctx, `
		SELECT df.departure_id, f.position, t.position, f.id, t.id, df.amount, df.currency, df.unit
		FROM transport_departure_fares df
		JOIN transport_departure_stops f ON f.id = df.from_stop_id
		JOIN transport_departure_stops t ON t.id = df.to_stop_id
		WHERE df.departure_id = ANY($1) ORDER BY df.departure_id, f.position, t.position`, ids)
	if err != nil {
		return nil, err
	}
	var fare domain.TransportFare
	_, err = pgx.ForEachRow(rows, []any{&departureID, &fare.FromOrder, &fare.ToOrder, &fare.FromStopID, &fare.ToStopID,
		&fare.Amount, &fare.Currency, &fare.Unit}, func() error {
		item := &out[index[departureID]]
		item.Fares = append(item.Fares, fare)
		return nil
	})
	return out, err
}

// restoreDeparturesTx повертає скасовані виїзди: з умовами серії та без скасованих бронювань.
func restoreDeparturesTx(ctx context.Context, tx pgx.Tx, listingID int64, dates []string) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		UPDATE transport_listing_departures SET status = 'scheduled', customized = FALSE, seats_left = NULL
		WHERE listing_id = $1 AND status = 'cancelled' AND depart_on = ANY($2::text[]::date[]) AND depart_on >= `+transportTodaySQL+`
		RETURNING id`, listingID, dates)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// AddDepartures додає виїзди за шаблоном серії і повертає кількість нових. Наявні дати не змінюються.
func (r *TransportRepo) AddDepartures(ctx context.Context, providerID, listingID int64, dates []string) (added int, err error) {
	err = r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, status string) error {
		if status == domain.TransportListingCancelled {
			return ErrTransportStatus
		}
		ids, err := restoreDeparturesTx(ctx, tx, listingID, dates)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO transport_listing_departures (listing_id, depart_on)
			SELECT $1, x::date FROM unnest($2::text[]) x WHERE x::date >= `+transportTodaySQL+`
			ON CONFLICT (listing_id, depart_on) DO NOTHING RETURNING id`, listingID, dates)
		if err != nil {
			return err
		}
		created, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return err
		}
		ids = append(ids, created...)
		if added = len(ids); added == 0 {
			return nil
		}
		err = syncDeparturesTx(ctx, tx, listingID, false, "", ids)
		if err != nil && !(unfinished(status) && errors.Is(err, ErrTransportChronology)) {
			return err
		}
		return touchListingTx(ctx, tx, listingID)
	})
	return added, err
}

// CancelDepartures скасовує виїзд, а з following — і всі наступні, разом із бронюваннями.
func (r *TransportRepo) CancelDepartures(ctx context.Context, providerID, listingID, departureID int64, following, confirmed bool) (dates []string, err error) {
	err = r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, status string) error {
		departOn, err := changeableDepartureTx(ctx, tx, listingID, departureID)
		if err != nil {
			return err
		}
		before, err := changeableBookingsTx(ctx, tx, listingID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			UPDATE transport_listing_departures d SET status = 'cancelled'
			WHERE d.listing_id = $1 AND (d.id = $2 OR ($3 AND d.depart_on > $4::text::date)) AND `+transportChangeableSQL+`
			RETURNING d.depart_on::text`, listingID, departureID, following, departOn)
		if err != nil {
			return err
		}
		if dates, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		slices.Sort(dates)
		if err := settleBookingsTx(ctx, tx, before, confirmed); err != nil {
			return err
		}
		if err := touchListingTx(ctx, tx, listingID); err != nil {
			return err
		}
		booked := 0
		for _, b := range before {
			if slices.Contains(dates, b.DepartOn) {
				booked++
			}
		}
		if status != domain.TransportListingPublished && booked == 0 {
			return nil
		}
		return notifyCarrierTx(ctx, tx, listingID, domain.NoticeTransportDeparturesCancelled, domain.TransportNotice{Dates: dates, Bookings: booked})
	})
	return dates, err
}

// UpdateDeparture змінює один виїзд або, з c.Following, — його й наступні разом із шаблоном серії.
// Повертає статус рейсу: новий текст опублікованого рейсу йде на модерацію.
func (r *TransportRepo) UpdateDeparture(ctx context.Context, providerID, listingID int64, c domain.TransportDepartureChange) (string, error) {
	var out string
	err := r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, status string) error {
		out = status
		departOn, err := changeableDepartureTx(ctx, tx, listingID, c.DepartureID)
		if err != nil {
			return err
		}
		content, err := moderatedContentTx(ctx, tx, listingID)
		if err != nil {
			return err
		}
		bookings, err := changeableBookingsTx(ctx, tx, listingID)
		if err != nil {
			return err
		}
		overbooked, err := overbookedDatesTx(ctx, tx, listingID)
		if err != nil {
			return err
		}

		if c.Following {
			err = r.changeSeriesTx(ctx, tx, listingID, departOn, c)
		} else {
			err = changeDepartureTx(ctx, tx, listingID, c)
		}
		if err != nil {
			return err
		}

		if err := newOverbookedTx(ctx, tx, listingID, overbooked); err != nil {
			return err
		}
		if err := settleBookingsTx(ctx, tx, bookings, c.Confirmed); err != nil {
			return err
		}
		if status == domain.TransportListingPublished && c.Moderated {
			again, err := remoderateTx(ctx, tx, listingID, content)
			if err != nil {
				return err
			}
			if again {
				out = domain.TransportListingPending
			}
		}
		return touchListingTx(ctx, tx, listingID)
	})
	return out, err
}

func touchListingTx(ctx context.Context, tx pgx.Tx, listingID int64) error {
	_, err := tx.Exec(ctx, `UPDATE transport_listings SET revision = revision + 1, updated_at = NOW() WHERE id = $1`, listingID)
	return err
}

func changeableDepartureTx(ctx context.Context, tx pgx.Tx, listingID, departureID int64) (departOn string, err error) {
	var changeable bool
	err = tx.QueryRow(ctx, `SELECT d.depart_on::text, `+transportChangeableSQL+` FROM transport_listing_departures d
		WHERE d.id = $1 AND d.listing_id = $2`, departureID, listingID).Scan(&departOn, &changeable)
	if err == nil && !changeable {
		err = ErrTransportDeparture
	}
	return departOn, err
}

// departureStopsTx звіряє зупинки зі збереженими (склад і порядок виїзду змінити не можна)
// і повертає їх упорядкованими, з правилами кінцевих зупинок.
func departureStopsTx(ctx context.Context, tx pgx.Tx, departureID int64, stops []domain.TransportStop) ([]domain.TransportStop, []*int64, error) {
	rows, err := tx.Query(ctx, `SELECT id, city_id, template_stop_id FROM transport_departure_stops
		WHERE departure_id = $1 ORDER BY position`, departureID)
	if err != nil {
		return nil, nil, err
	}
	type row struct {
		ID, CityID int64
		Template   *int64
	}
	saved, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return nil, nil, err
	}
	stops = slices.Clone(stops)
	slices.SortStableFunc(stops, func(a, b domain.TransportStop) int { return a.SortOrder - b.SortOrder })
	if len(stops) != len(saved) {
		return nil, nil, ErrTransportStop
	}
	templates := make([]*int64, len(saved))
	for i, s := range saved {
		if stops[i].ID != s.ID || stops[i].TransportStopDetails == nil {
			return nil, nil, ErrTransportStop
		}
		d := *stops[i].TransportStopDetails
		if i == 0 {
			d.Boarding, d.Alighting, d.ArriveDay, d.ArriveTime = true, false, nil, ""
		}
		if i == len(saved)-1 {
			d.Boarding, d.Alighting, d.DepartDay, d.DepartTime = false, true, nil, ""
		}
		stops[i].CityID, stops[i].SortOrder, stops[i].TransportStopDetails = s.CityID, i+1, &d
		templates[i] = s.Template
	}
	return stops, templates, nil
}

func changeDepartureTx(ctx context.Context, tx pgx.Tx, listingID int64, c domain.TransportDepartureChange) error {
	stops, _, err := departureStopsTx(ctx, tx, c.DepartureID, c.Stops)
	if err != nil {
		return err
	}
	pairs, err := farePairs(stops, c.Fares)
	if err != nil {
		return err
	}
	var vehicleID *int64
	if err := tx.QueryRow(ctx, `SELECT vehicle_id FROM transport_listing_departures WHERE id = $1`, c.DepartureID).Scan(&vehicleID); err != nil {
		return err
	}
	if vehicleID == nil || c.Terms.VehicleID.Value == nil || *vehicleID != *c.Terms.VehicleID.Value {
		if err := checkVehicleTx(ctx, tx, listingID, c.Terms.VehicleID.Value); err != nil {
			return err
		}
	}
	// Місця фіксуємо у виїзді: подальша зміна авто серії його вже не стосується.
	if _, err := tx.Exec(ctx, `
		UPDATE transport_listing_departures d SET customized = TRUE, vehicle_id = $2, drivers_count = $3, trip_type = $4,
			takes_parcels = $5, extra_info = COALESCE($6, d.extra_info), arrive_on = d.depart_on + $7::int,
			seats_left = CASE WHEN d.vehicle_id IS DISTINCT FROM $2::bigint
				THEN COALESCE((SELECT seats FROM carrier_vehicles WHERE id = $2), l.seats_total)
				ELSE COALESCE(d.seats_left, l.seats_total) END
		FROM transport_listings l WHERE d.id = $1 AND l.id = d.listing_id`,
		c.DepartureID, c.Terms.VehicleID.Value, c.Terms.DriversCount.Value, c.Terms.TripType.Value, c.Terms.TakesParcels.Value,
		c.Terms.ExtraInfo.Value, stops[len(stops)-1].ArriveDay); err != nil {
		return err
	}
	for _, s := range stops {
		if _, err := tx.Exec(ctx, `
			UPDATE transport_departure_stops s SET place = $2, place_details = $3,
				arrive_local = d.depart_on + $4::int + NULLIF($5, '')::time, depart_local = d.depart_on + $6::int + NULLIF($7, '')::time,
				time_approx = $8, boarding = $9, alighting = $10, is_transfer = $11, transfer_note = $12
			FROM transport_listing_departures d WHERE s.id = $1 AND d.id = s.departure_id`,
			s.ID, s.Place, s.PlaceDetails, s.ArriveDay, s.ArriveTime, s.DepartDay, s.DepartTime,
			s.TimeApprox, s.Boarding, s.Alighting, s.IsTransfer, s.TransferNote); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transport_departure_fares WHERE departure_id = $1`, c.DepartureID); err != nil {
		return err
	}
	for i, f := range c.Fares {
		if _, err := tx.Exec(ctx, `
			INSERT INTO transport_departure_fares (departure_id, from_stop_id, to_stop_id, amount, currency, unit)
			VALUES ($1, $2, $3, $4, $5, $6)`, c.DepartureID, pairs[i][0].ID, pairs[i][1].ID, f.Amount, f.Currency, f.Unit); err != nil {
			return err
		}
	}
	return checkDeparturesTx(ctx, tx, []int64{c.DepartureID})
}

// changeSeriesTx змінює шаблон і виїзди з дати departOn. Раніші виїзди лишаються з попередніми умовами.
func (r *TransportRepo) changeSeriesTx(ctx context.Context, tx pgx.Tx, listingID int64, departOn string, c domain.TransportDepartureChange) error {
	stops, templates, err := departureStopsTx(ctx, tx, c.DepartureID, c.Stops)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id FROM transport_listing_stops WHERE listing_id = $1 ORDER BY sort_order`, listingID)
	if err != nil {
		return err
	}
	series, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	if !slices.EqualFunc(series, templates, func(id int64, t *int64) bool { return t != nil && *t == id }) {
		return ErrTransportSeriesRoute
	}
	for i := range stops {
		stops[i].ID = series[i]
	}

	if _, err := tx.Exec(ctx, `
		UPDATE transport_listing_departures d SET customized = TRUE, seats_left = COALESCE(d.seats_left, l.seats_total)
		FROM transport_listings l
		WHERE l.id = d.listing_id AND l.id = $1 AND d.depart_on < $2::text::date AND d.depart_on >= `+transportTodaySQL+`
			AND d.status = 'scheduled' AND NOT d.customized`, listingID, departOn); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE transport_listing_departures d SET customized = FALSE,
			seats_left = CASE WHEN d.customized OR d.vehicle_id IS DISTINCT FROM $3::bigint THEN NULL ELSE d.seats_left END
		WHERE d.listing_id = $1 AND d.depart_on >= $2::text::date AND `+transportChangeableSQL,
		listingID, departOn, c.Terms.VehicleID.Value); err != nil {
		return err
	}
	// Нове авто серії — нова кількість місць.
	if _, err := tx.Exec(ctx, `
		UPDATE transport_listings l SET seats_total = v.seats FROM carrier_vehicles v
		WHERE l.id = $1 AND v.id = $2 AND l.vehicle_id IS DISTINCT FROM v.id`, listingID, c.Terms.VehicleID.Value); err != nil {
		return err
	}
	if err := saveTermsTx(ctx, tx, listingID, c.Terms); err != nil {
		return err
	}
	stops, err = saveStopsTx(ctx, tx, listingID, &domain.TransportListing{Stops: stops}, false)
	if err != nil {
		return err
	}
	fares := c.Fares
	if fares == nil {
		fares = []domain.TransportFare{}
	}
	if err := saveFaresTx(ctx, tx, listingID, stops, fares); err != nil {
		return err
	}
	return syncDeparturesTx(ctx, tx, listingID, false, "", nil)
}
