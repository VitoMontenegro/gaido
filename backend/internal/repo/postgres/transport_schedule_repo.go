package postgres

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	ErrTransportStop       = errors.New("transport: stop does not belong to the listing or its order is repeated")
	ErrTransportChronology = errors.New("transport: stop times are out of order")
	ErrTransportFarePair   = errors.New("transport: fare for a pair without boarding or alighting")
	ErrTransportVehicle    = errors.New("transport: vehicle of another carrier")
)

// TransportChronologyError — перша зупинка (за порядком руху), час якої раніший за попередню.
type TransportChronologyError struct{ Stop int }

func (e *TransportChronologyError) Error() string { return ErrTransportChronology.Error() }
func (e *TransportChronologyError) Unwrap() error { return ErrTransportChronology }

// saveScheduleTx зберігає шаблон рейсу і переносить його на сьогоднішні та майбутні виїзди,
// крім скасованих і змінених окремо. Минулі виїзди не змінюються.
//
// Старі клієнти не надсилають подробиць зупинок, тарифів і умов: тоді наявні значення зберігаються,
// а depart_time, arrive_time_approx і price_* стосуються першої та останньої зупинки.
//
// strict — на рейс є бронювання, тому навіть у чернетці час має бути правильним.
func (r *TransportRepo) saveScheduleTx(ctx context.Context, tx pgx.Tx, id int64, l *domain.TransportListing, strict bool) error {
	legacy := !slices.ContainsFunc(l.Stops, func(s domain.TransportStop) bool { return s.TransportStopDetails != nil })

	if err := saveTermsTx(ctx, tx, id, l.Terms); err != nil {
		return err
	}
	stops, err := saveStopsTx(ctx, tx, id, l, legacy)
	if err != nil {
		return err
	}
	if err := replaceDeparturesTx(ctx, tx, id, l.Departures); err != nil {
		return err
	}
	if err := saveFaresTx(ctx, tx, id, stops, l.Fares); err != nil {
		return err
	}
	err = syncDeparturesTx(ctx, tx, id, legacy, l.ArriveTimeApprox, nil)
	if !strict && unfinished(l.Status) && errors.Is(err, ErrTransportChronology) {
		return nil
	}
	return err
}

// unfinished — рейс можна зберегти з помилкою в часі: хронологію перевіримо перед надсиланням.
func unfinished(status string) bool {
	return status == domain.TransportListingDraft || status == domain.TransportListingNeedsChanges
}

// checkVehicleTx: авто належить перевізнику рейсу; архівне можна лише залишити там, де воно вже є.
func checkVehicleTx(ctx context.Context, tx pgx.Tx, listingID int64, vehicleID *int64) error {
	if vehicleID == nil {
		return nil
	}
	var own bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM carrier_vehicles v JOIN transport_listings l ON l.provider_id = v.provider_id
			WHERE v.id = $1 AND l.id = $2 AND (v.archived_at IS NULL OR v.id = l.vehicle_id))`, *vehicleID, listingID).Scan(&own)
	if err == nil && !own {
		err = ErrTransportVehicle
	}
	return err
}

// saveTermsTx викликається після запису старих колонок рейсу.
func saveTermsTx(ctx context.Context, tx pgx.Tx, id int64, t domain.TransportTerms) error {
	if err := checkVehicleTx(ctx, tx, id, t.VehicleID.Value); err != nil {
		return err
	}
	// Стара форма не відрізняє «Ні» від «не вказано», тому false лише скасовує попереднє «Так».
	_, err := tx.Exec(ctx, `
		UPDATE transport_listings SET
			trip_type = CASE WHEN $2 THEN $3 ELSE trip_type END,
			kind = CASE WHEN $2 THEN COALESCE($3, kind) ELSE kind END,
			takes_parcels = CASE WHEN $4 THEN $5::boolean
				WHEN parcels_accepted THEN TRUE
				WHEN takes_parcels THEN NULL
				ELSE takes_parcels END,
			parcels_accepted = CASE WHEN $4 THEN COALESCE($5::boolean, FALSE) ELSE parcels_accepted END,
			extra_info = CASE WHEN $6 THEN COALESCE($7, '') ELSE extra_info END,
			drivers_count = CASE WHEN $8 THEN $9::smallint ELSE drivers_count END,
			vehicle_id = CASE WHEN $10 THEN $11::bigint ELSE vehicle_id END
		WHERE id = $1`, id,
		t.TripType.Set, t.TripType.Value, t.TakesParcels.Set, t.TakesParcels.Value,
		t.ExtraInfo.Set, t.ExtraInfo.Value, t.DriversCount.Set, t.DriversCount.Value,
		t.VehicleID.Set, t.VehicleID.Value)
	if err != nil || t.VehicleID.Value == nil {
		return err
	}
	// Старі колонки авто поки читають список і картка рейсу; місць у продажу не більше, ніж в авто.
	_, err = tx.Exec(ctx, `
		UPDATE transport_listings l SET vehicle_brand = btrim(v.brand || ' ' || v.model), vehicle_photo_url = v.photo_url,
			seats_total = LEAST(l.seats_total, v.seats)
		FROM carrier_vehicles v WHERE l.id = $1 AND v.id = l.vehicle_id`, id)
	return err
}

const transportStopDetailsSQL = `s.place, s.place_details, s.arrive_day, COALESCE(to_char(s.arrive_time, 'HH24:MI'), ''),
	s.depart_day, COALESCE(to_char(s.depart_time, 'HH24:MI'), ''), s.time_approx, s.boarding, s.alighting,
	s.is_transfer, s.transfer_note`

func stopDetailsDest(d *domain.TransportStopDetails) []any {
	return []any{&d.Place, &d.PlaceDetails, &d.ArriveDay, &d.ArriveTime, &d.DepartDay, &d.DepartTime,
		&d.TimeApprox, &d.Boarding, &d.Alighting, &d.IsTransfer, &d.TransferNote}
}

// saveStopsTx зберігає id незмінених зупинок: на них посилаються тарифи й виїзди.
// Зупинка впізнається за id, а без нього — за містом у порядку руху.
func saveStopsTx(ctx context.Context, tx pgx.Tx, listingID int64, l *domain.TransportListing, legacy bool) ([]domain.TransportStop, error) {
	rows, err := tx.Query(ctx, `SELECT s.id, s.city_id, s.sort_order, `+transportStopDetailsSQL+`
		FROM transport_listing_stops s WHERE s.listing_id = $1 ORDER BY s.sort_order`, listingID)
	if err != nil {
		return nil, err
	}
	old, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.TransportStop, error) {
		s := domain.TransportStop{TransportStopDetails: &domain.TransportStopDetails{}}
		err := row.Scan(append([]any{&s.ID, &s.CityID, &s.SortOrder}, stopDetailsDest(s.TransportStopDetails)...)...)
		return s, err
	})
	if err != nil {
		return nil, err
	}

	stops := slices.DeleteFunc(slices.Clone(l.Stops), func(s domain.TransportStop) bool { return s.CityID == 0 })
	slices.SortStableFunc(stops, func(a, b domain.TransportStop) int { return a.SortOrder - b.SortOrder })

	const unmatched = -1
	match := make([]int, len(stops)) // індекс у old
	used := make([]bool, len(old))
	for i, s := range stops {
		match[i] = unmatched
		if i > 0 && stops[i-1].SortOrder == s.SortOrder {
			return nil, ErrTransportStop
		}
		if s.ID == 0 {
			continue
		}
		j := slices.IndexFunc(old, func(o domain.TransportStop) bool { return o.ID == s.ID })
		if j < 0 || used[j] {
			return nil, ErrTransportStop
		}
		// Інше місто — це вже нова зупинка: ціни старої до неї не стосуються.
		if old[j].CityID == s.CityID {
			match[i], used[j] = j, true
		}
	}
	for i, s := range stops {
		if match[i] != unmatched || s.ID != 0 {
			continue
		}
		for j, o := range old {
			if !used[j] && o.CityID == s.CityID {
				match[i], used[j] = j, true
				break
			}
		}
	}

	for i := range stops {
		s, first, last := &stops[i], i == 0, i == len(stops)-1 && i > 0
		d := domain.TransportStopDetails{Boarding: true, Alighting: true}
		var prev *domain.TransportStopDetails
		wasLast := false
		s.ID = 0
		if j := match[i]; j != unmatched {
			s.ID, prev = old[j].ID, old[j].TransportStopDetails
			wasLast = j == len(old)-1 && j > 0
			d = *prev
			// Кінцева зупинка стала проміжною: її обмеження і час стосувалися старого маршруту.
			if j == 0 && !first {
				d.Alighting, d.DepartDay, d.DepartTime = true, nil, ""
			}
			if wasLast && !last {
				d.Boarding, d.ArriveDay, d.ArriveTime = true, nil, ""
			}
		}
		if s.TransportStopDetails != nil {
			d = *s.TransportStopDetails
		}
		if first {
			d.Boarding, d.Alighting, d.ArriveDay, d.ArriveTime = true, false, nil, ""
			if legacy {
				day := 0
				d.DepartDay, d.DepartTime = &day, l.DepartTime
			}
		}
		if last {
			d.Boarding, d.Alighting, d.DepartDay, d.DepartTime = false, true, nil, ""
			if legacy {
				// День і час прибуття визначить syncDeparturesTx за датами виїздів.
				same := prev != nil && wasLast && l.ArriveTimeApprox != "" && strings.HasPrefix(l.ArriveTimeApprox, prev.ArriveTime) && prev.ArriveTime != ""
				if !same {
					d.TimeApprox = l.ArriveTimeApprox != ""
				}
				d.ArriveDay, d.ArriveTime = nil, ""
			}
		}
		s.TransportStopDetails = &d
	}

	var removed []int64
	for j, o := range old {
		if !used[j] {
			removed = append(removed, o.ID)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transport_listing_stops WHERE id = ANY($1)`, removed); err != nil {
		return nil, err
	}
	// Тимчасовий порядок, щоб перестановка не порушила UNIQUE (listing_id, sort_order).
	if _, err := tx.Exec(ctx, `UPDATE transport_listing_stops SET sort_order = -id WHERE listing_id = $1`, listingID); err != nil {
		return nil, err
	}
	for i := range stops {
		s := &stops[i]
		args := []any{listingID, s.CityID, s.SortOrder, s.Place, s.PlaceDetails, s.ArriveDay, s.ArriveTime,
			s.DepartDay, s.DepartTime, s.TimeApprox, s.Boarding, s.Alighting, s.IsTransfer, s.TransferNote}
		if s.ID > 0 {
			_, err = tx.Exec(ctx, `
				UPDATE transport_listing_stops SET city_id=$2, sort_order=$3, place=$4, place_details=$5,
					arrive_day=$6, arrive_time=NULLIF($7, '')::time, depart_day=$8, depart_time=NULLIF($9, '')::time,
					time_approx=$10, boarding=$11, alighting=$12, is_transfer=$13, transfer_note=$14
				WHERE listing_id=$1 AND id=$15`, append(args, s.ID)...)
		} else {
			err = tx.QueryRow(ctx, `
				INSERT INTO transport_listing_stops (listing_id, city_id, sort_order, place, place_details, arrive_day,
					arrive_time, depart_day, depart_time, time_approx, boarding, alighting, is_transfer, transfer_note)
				VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7, '')::time,$8,NULLIF($9, '')::time,$10,$11,$12,$13,$14)
				RETURNING id`, args...).Scan(&s.ID)
		}
		if err != nil {
			return nil, err
		}
	}
	return stops, nil
}

// replaceDeparturesTx зберігає id дат, що лишилися: на них посилаються бронювання,
// і без цього після редагування рейсу продані місця знову стали б вільними.
// Прибраний виїзд з бронюваннями стає скасованим, без них — видаляється.
// Минулі виїзди не видаляються і не змінюються, а скасований повертає лише Restore.
func replaceDeparturesTx(ctx context.Context, tx pgx.Tx, listingID int64, deps []domain.TransportDeparture) error {
	dates := make([]string, 0, len(deps))
	restore := []string{}
	for _, d := range deps {
		if d.DepartOn != "" {
			dates = append(dates, d.DepartOn)
			if d.Restore {
				restore = append(restore, d.DepartOn)
			}
		}
	}
	if _, err := restoreDeparturesTx(ctx, tx, listingID, restore); err != nil {
		return err
	}
	const removed = ` d.listing_id = $1 AND ` + transportChangeableSQL + ` AND d.depart_on <> ALL($2::text[]::date[])`
	if _, err := tx.Exec(ctx, `UPDATE transport_listing_departures d SET status = 'cancelled'
		WHERE`+removed+` AND EXISTS (SELECT 1 FROM transport_bookings WHERE departure_id = d.id)`, listingID, dates); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transport_listing_departures d WHERE`+removed, listingID, dates); err != nil {
		return err
	}
	for _, d := range deps {
		if d.DepartOn == "" {
			continue
		}
		var arriveOn *string
		if d.ArriveOn != "" {
			arriveOn = &d.ArriveOn
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO transport_listing_departures AS d (listing_id, depart_on, arrive_on, seats_left)
			VALUES ($1, $2::date, $3::date, CASE WHEN $4::int IS NOT NULL THEN
				LEAST($4::int, (SELECT seats_total FROM transport_listings WHERE id = $1)) END)
			ON CONFLICT (listing_id, depart_on)
			DO UPDATE SET arrive_on = EXCLUDED.arrive_on, seats_left = EXCLUDED.seats_left
			WHERE `+transportChangeableSQL+` AND NOT d.customized`,
			listingID, d.DepartOn, arriveOn, d.SeatsLeft); err != nil {
			return err
		}
	}
	return nil
}

// saveFaresTx: fares=nil — старий клієнт, тоді ціна рейсу стає тарифом «перша → остання зупинка»,
// а інші тарифи лишаються, якщо їхня пара ще дозволена.
func saveFaresTx(ctx context.Context, tx pgx.Tx, listingID int64, stops []domain.TransportStop, fares []domain.TransportFare) error {
	if fares == nil {
		if _, err := tx.Exec(ctx, `
			DELETE FROM transport_listing_fares lf USING transport_listing_stops f, transport_listing_stops t
			WHERE lf.listing_id = $1 AND f.id = lf.from_stop_id AND t.id = lf.to_stop_id
				AND NOT (f.sort_order < t.sort_order AND f.boarding AND t.alighting)`, listingID); err != nil {
			return err
		}
		if len(stops) < 2 {
			return nil
		}
		from, to := stops[0].ID, stops[len(stops)-1].ID
		if _, err := tx.Exec(ctx, `
			DELETE FROM transport_listing_fares
			WHERE from_stop_id = $1 AND to_stop_id = $2 AND amount IS NOT NULL`, from, to); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO transport_listing_fares (listing_id, from_stop_id, to_stop_id, amount, currency, unit)
			SELECT id, $2, $3, price_amount, price_currency, price_unit FROM transport_listings
			WHERE id = $1 AND price_amount > 0
			ON CONFLICT (from_stop_id, to_stop_id) DO UPDATE SET
				amount = EXCLUDED.amount, currency = EXCLUDED.currency, unit = EXCLUDED.unit`, listingID, from, to)
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM transport_listing_fares WHERE listing_id = $1`, listingID); err != nil {
		return err
	}
	pairs, err := farePairs(stops, fares)
	if err != nil {
		return err
	}
	var full *domain.TransportFare
	for i, fare := range fares {
		from, to := pairs[i][0], pairs[i][1]
		if from.ID == stops[0].ID && to.ID == stops[len(stops)-1].ID {
			full = &fare
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO transport_listing_fares (listing_id, from_stop_id, to_stop_id, amount, currency, unit)
			VALUES ($1,$2,$3,$4,$5,$6)`, listingID, from.ID, to.ID, fare.Amount, fare.Currency, fare.Unit); err != nil {
			return err
		}
	}
	// Ціну рейсу поки показує сайт.
	if full == nil || full.Amount == nil {
		_, err := tx.Exec(ctx, `UPDATE transport_listings SET price_amount = 0 WHERE id = $1`, listingID)
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE transport_listings SET price_amount = $2, price_currency = $3, price_unit = $4 WHERE id = $1`,
		listingID, *full.Amount, full.Currency, full.Unit)
	return err
}

// farePairs повертає зупинки кожного тарифу; ErrTransportFarePair — пару повторено або на ній немає посадки чи висадки.
func farePairs(stops []domain.TransportStop, fares []domain.TransportFare) ([][2]domain.TransportStop, error) {
	byOrder := make(map[int]domain.TransportStop, len(stops))
	for _, s := range stops {
		byOrder[s.SortOrder] = s
	}
	seen := map[[2]int]bool{}
	out := make([][2]domain.TransportStop, len(fares))
	for i, fare := range fares {
		pair := [2]int{fare.FromOrder, fare.ToOrder}
		from, okFrom := byOrder[fare.FromOrder]
		to, okTo := byOrder[fare.ToOrder]
		if !okFrom || !okTo || fare.FromOrder >= fare.ToOrder || !from.Boarding || !to.Alighting || seen[pair] {
			return nil, ErrTransportFarePair
		}
		seen[pair] = true
		out[i] = [2]domain.TransportStop{from, to}
	}
	return out, nil
}

// transportEventsSQL — відомі моменти маршруту в UTC; $1 — виїзди.
const transportEventsSQL = `
	SELECT departure_id, position, 0 AS kind, arrive_at AS at FROM transport_departure_stops
	WHERE departure_id = ANY($1) AND arrive_at IS NOT NULL
	UNION ALL
	SELECT departure_id, position, 1, depart_at FROM transport_departure_stops
	WHERE departure_id = ANY($1) AND depart_at IS NOT NULL`

// syncDeparturesTx переносить шаблон на виїзди й перевіряє хронологію кожного з них у UTC.
// only != nil — лише на ці виїзди.
func syncDeparturesTx(ctx context.Context, tx pgx.Tx, listingID int64, legacy bool, arriveTime string, only []int64) error {
	const lastStop = `(SELECT id FROM transport_listing_stops WHERE listing_id = $1 AND NOT boarding
		ORDER BY sort_order DESC LIMIT 1)`
	if legacy && arriveTime != "" {
		// Стара форма задає дату прибуття окремо для кожного виїзду; для шаблону — найближчий.
		if _, err := tx.Exec(ctx, `
			UPDATE transport_listing_stops s SET arrive_day = x.days, arrive_time = $2::text::time
			FROM (
				SELECT arrive_on - depart_on AS days FROM transport_listing_departures
				WHERE listing_id = $1 AND arrive_on - depart_on BETWEEN 0 AND $3
				ORDER BY depart_on < `+transportTodaySQL+`, ABS(depart_on - `+transportTodaySQL+`) LIMIT 1
			) x
			WHERE s.id = `+lastStop, listingID, arriveTime, domain.TransportMaxDay); err != nil {
			return err
		}
	}
	if !legacy {
		// Старі колонки часу поки читає сайт.
		if _, err := tx.Exec(ctx, `
			UPDATE transport_listings l SET
				depart_time = COALESCE((SELECT depart_time FROM transport_listing_stops
					WHERE listing_id = l.id ORDER BY sort_order LIMIT 1), l.depart_time),
				arrive_time_approx = (SELECT arrive_time FROM transport_listing_stops WHERE id = `+lastStop+`)
			WHERE l.id = $1`, listingID); err != nil {
			return err
		}
	}

	rows, err := tx.Query(ctx, `
		SELECT d.id FROM transport_listing_departures d
		WHERE d.listing_id = $1 AND (
			(`+transportChangeableSQL+` AND NOT d.customized)
			OR NOT EXISTS (SELECT 1 FROM transport_departure_stops WHERE departure_id = d.id))
			AND ($2::bigint[] IS NULL OR d.id = ANY($2))`, listingID, only)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return checkTemplateTx(ctx, tx, listingID, legacy)
	}

	type step struct {
		sql  string
		args []any
	}
	steps := []step{
		{`UPDATE transport_listing_departures d SET vehicle_id = l.vehicle_id, drivers_count = l.drivers_count,
				trip_type = l.trip_type, takes_parcels = l.takes_parcels, extra_info = l.extra_info
			FROM transport_listings l WHERE d.id = ANY($1) AND l.id = d.listing_id`, []any{ids}},
		{`DELETE FROM transport_departure_stops WHERE departure_id = ANY($1) AND template_stop_id IS NULL`, []any{ids}},
		{`UPDATE transport_departure_stops SET position = -id WHERE departure_id = ANY($1)`, []any{ids}},
	}
	if !legacy {
		steps = append(steps, step{`UPDATE transport_listing_departures d SET arrive_on = d.depart_on +
			(SELECT arrive_day FROM transport_listing_stops WHERE id = ` + lastStop + `)
			WHERE d.id = ANY($2)`, []any{listingID, ids}})
	}
	steps = append(steps,
		step{`INSERT INTO transport_departure_stops (departure_id, template_stop_id, position, city_id, place, place_details,
				timezone, arrive_local, depart_local, time_approx, boarding, alighting, is_transfer, transfer_note)
			SELECT d.id, s.id, ROW_NUMBER() OVER (PARTITION BY d.id ORDER BY s.sort_order), s.city_id, s.place, s.place_details,
				c.timezone,
				CASE WHEN s.id <> COALESCE(` + lastStop + `, 0) THEN d.depart_on + s.arrive_day + s.arrive_time
					WHEN d.arrive_on - d.depart_on BETWEEN 0 AND $3 THEN d.arrive_on + s.arrive_time END,
				d.depart_on + s.depart_day + s.depart_time,
				s.time_approx, s.boarding, s.alighting, s.is_transfer, s.transfer_note
			FROM transport_listing_departures d
			JOIN transport_listing_stops s ON s.listing_id = d.listing_id
			JOIN cities c ON c.id = s.city_id
			WHERE d.listing_id = $1 AND d.id = ANY($2)
			ON CONFLICT (departure_id, template_stop_id) DO UPDATE SET
				position = EXCLUDED.position, city_id = EXCLUDED.city_id,
				place = EXCLUDED.place, place_details = EXCLUDED.place_details, timezone = EXCLUDED.timezone,
				arrive_local = EXCLUDED.arrive_local, depart_local = EXCLUDED.depart_local,
				time_approx = EXCLUDED.time_approx, boarding = EXCLUDED.boarding, alighting = EXCLUDED.alighting,
				is_transfer = EXCLUDED.is_transfer, transfer_note = EXCLUDED.transfer_note`,
			[]any{listingID, ids, domain.TransportMaxDay}},
		step{`DELETE FROM transport_departure_fares WHERE departure_id = ANY($1)`, []any{ids}},
		step{`INSERT INTO transport_departure_fares (departure_id, from_stop_id, to_stop_id, amount, currency, unit)
			SELECT f.departure_id, f.id, t.id, lf.amount, lf.currency, lf.unit
			FROM transport_listing_fares lf
			JOIN transport_departure_stops f ON f.template_stop_id = lf.from_stop_id
			JOIN transport_departure_stops t ON t.template_stop_id = lf.to_stop_id AND t.departure_id = f.departure_id
			WHERE lf.listing_id = $1 AND f.departure_id = ANY($2)`, []any{listingID, ids}},
	)
	if legacy {
		// Стара форма хронології не перевіряла: помилкове прибуття вважаємо невідомим, а не відхиляємо рейс.
		steps = append(steps, step{`
			UPDATE transport_departure_stops s SET arrive_local = NULL
			FROM (SELECT departure_id, MAX(position) AS position FROM transport_departure_stops
				WHERE departure_id = ANY($1) GROUP BY departure_id) z
			WHERE s.departure_id = z.departure_id AND s.position = z.position
				AND s.arrive_at <= (SELECT MAX(e.at) FROM (` + transportEventsSQL + `) e
					WHERE e.departure_id = s.departure_id AND e.position < s.position)`, []any{ids}})
	}
	for _, s := range steps {
		if _, err := tx.Exec(ctx, s.sql, s.args...); err != nil {
			return err
		}
	}

	return checkDeparturesTx(ctx, tx, ids)
}

// checkDeparturesTx перевіряє, що час зупинок кожного виїзду зростає в UTC.
func checkDeparturesTx(ctx context.Context, tx pgx.Tx, ids []int64) error {
	var broken *int
	if err := tx.QueryRow(ctx, `
		SELECT MIN(position) FROM (
			SELECT at, position, LAG(at) OVER w AS prev_at, LAG(position) OVER w AS prev_position
			FROM (`+transportEventsSQL+`) e
			WINDOW w AS (PARTITION BY departure_id ORDER BY position, kind)
		) x WHERE at < prev_at OR (at = prev_at AND position <> prev_position)`, ids).Scan(&broken); err != nil {
		return err
	}
	if broken != nil {
		return &TransportChronologyError{Stop: *broken}
	}
	return nil
}

// checkTemplateTx перевіряє хронологію шаблону без дат на сьогоднішньому дні.
// Стара форма могла надіслати будь-який час, тому для неї перевірки немає.
func checkTemplateTx(ctx context.Context, tx pgx.Tx, listingID int64, legacy bool) error {
	if legacy {
		return nil
	}
	var broken *int
	if err := tx.QueryRow(ctx, `
		WITH s AS (
			SELECT s.*, c.timezone, ROW_NUMBER() OVER (ORDER BY s.sort_order) AS position FROM transport_listing_stops s JOIN cities c ON c.id = s.city_id WHERE s.listing_id = $1
		), e AS (
			SELECT position, 0 AS kind, (`+transportTodaySQL+` + arrive_day + arrive_time) AT TIME ZONE timezone AS at
			FROM s WHERE arrive_time IS NOT NULL
			UNION ALL
			SELECT position, 1, (`+transportTodaySQL+` + depart_day + depart_time) AT TIME ZONE timezone
			FROM s WHERE depart_time IS NOT NULL
		)
		SELECT MIN(position)::int FROM (
			SELECT at, position, LAG(at) OVER w AS prev_at, LAG(position) OVER w AS prev_position
			FROM e WINDOW w AS (ORDER BY position, kind)
		) x WHERE at < prev_at OR (at = prev_at AND position <> prev_position)`, listingID).Scan(&broken); err != nil {
		return err
	}
	if broken != nil {
		return &TransportChronologyError{Stop: *broken}
	}
	return nil
}

// AttachSchedule додає до рейсів умови, подробиці зупинок і тарифи шаблону — для кабінету перевізника.
func (r *TransportRepo) AttachSchedule(ctx context.Context, items []domain.TransportListing) error {
	if len(items) == 0 {
		return nil
	}
	byID := make(map[int64]*domain.TransportListing, len(items))
	ids := make([]int64, len(items))
	stopAt := map[int64]*domain.TransportStop{}
	for i := range items {
		ids[i] = items[i].ID
		byID[items[i].ID] = &items[i]
		items[i].Fares = []domain.TransportFare{}
		for j := range items[i].Stops {
			stopAt[items[i].Stops[j].ID] = &items[i].Stops[j]
		}
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, trip_type, takes_parcels, extra_info, drivers_count, vehicle_id, reject_reason, revision
		FROM transport_listings WHERE id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	var id int64
	var terms domain.TransportTerms
	var reason string
	var revision int
	if _, err := pgx.ForEachRow(rows, []any{&id, &terms.TripType.Value, &terms.TakesParcels.Value,
		&terms.ExtraInfo.Value, &terms.DriversCount.Value, &terms.VehicleID.Value, &reason, &revision}, func() error {
		byID[id].Terms, byID[id].RejectReason, byID[id].Revision = terms, reason, revision
		return nil
	}); err != nil {
		return err
	}

	rows, err = r.db.Pool.Query(ctx, `
		SELECT s.id, c.timezone, `+transportStopDetailsSQL+`
		FROM transport_listing_stops s JOIN cities c ON c.id = s.city_id WHERE s.listing_id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	var d domain.TransportStopDetails
	if _, err := pgx.ForEachRow(rows, append([]any{&id, &d.Timezone}, stopDetailsDest(&d)...), func() error {
		if s := stopAt[id]; s != nil {
			details := d
			s.TransportStopDetails = &details
		}
		return nil
	}); err != nil {
		return err
	}

	rows, err = r.db.Pool.Query(ctx, `
		SELECT lf.listing_id, f.sort_order, t.sort_order, f.id, t.id, lf.amount, lf.currency, lf.unit
		FROM transport_listing_fares lf
		JOIN transport_listing_stops f ON f.id = lf.from_stop_id
		JOIN transport_listing_stops t ON t.id = lf.to_stop_id
		WHERE lf.listing_id = ANY($1) ORDER BY lf.listing_id, f.sort_order, t.sort_order`, ids)
	if err != nil {
		return err
	}
	var fare domain.TransportFare
	_, err = pgx.ForEachRow(rows, []any{&id, &fare.FromOrder, &fare.ToOrder, &fare.FromStopID, &fare.ToStopID,
		&fare.Amount, &fare.Currency, &fare.Unit}, func() error {
		byID[id].Fares = append(byID[id].Fares, fare)
		return nil
	})
	return err
}
