package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

type TransportRepo struct{ db *DB }

func NewTransportRepo(db *DB) *TransportRepo { return &TransportRepo{db: db} }

type TransportSearchParams struct {
	FromCityID        int64
	ToCityID          int64
	DateFrom          string // YYYY-MM-DD
	Kind              string
	CarrierType       string
	VerifiedUkrainian bool
	Limit             int
	Offset            int
}

// transportTodaySQL — «сьогодні» за київським часом, як у каталозі турів.
const transportTodaySQL = `(NOW() AT TIME ZONE 'Europe/Kyiv')::date`

// Search повертає опубліковані рейси, що мають хоча б один доступний виїзд на ділянку між заданими містами
// (без міст — на будь-яку). У Departures потрапляють лише доступні дати, а для пари міст ціна
// рейсу замінюється тарифом цієї ділянки: 0 — «Уточнити ціну».
func (r *TransportRepo) Search(ctx context.Context, p TransportSearchParams) ([]domain.TransportListing, int, error) {
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}

	args := []any{domain.TransportListingPublished}
	where := []string{"l.status = $1"}
	argN := 2

	if p.Kind != "" {
		where = append(where, fmt.Sprintf("l.kind = $%d", argN))
		args = append(args, p.Kind)
		argN++
	}

	joinCarrier := " LEFT JOIN carrier_profiles cp ON cp.provider_id = l.provider_id"
	if p.CarrierType != "" || p.VerifiedUkrainian {
		joinCarrier = " JOIN carrier_profiles cp ON cp.provider_id = l.provider_id AND cp.status = 'published'"
	}
	if p.CarrierType != "" {
		where = append(where, fmt.Sprintf("cp.carrier_type = $%d", argN))
		args = append(args, p.CarrierType)
		argN++
	}
	if p.VerifiedUkrainian {
		where = append(where, "cp.ukrainian_status = 'verified'")
	}

	where = append(where, fmt.Sprintf(`l.id IN (SELECT l.id FROM %s WHERE %s)`, transportSegmentsSQL, legacySegmentWhereSQL(argN)))
	args = append(args, p.FromCityID, p.ToCityID, p.DateFrom)
	argN += 3

	whereSQL := strings.Join(where, " AND ")
	countQ := fmt.Sprintf(`
		SELECT COUNT(*) FROM transport_listings l%s WHERE %s`, joinCarrier, whereSQL)
	var total int
	if err := r.db.Pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := fmt.Sprintf(`
		SELECT l.id, l.provider_id, l.kind, l.company_name, l.driver_names, l.vehicle_brand,
			l.vehicle_photo_url, l.price_amount, l.price_currency, l.price_unit, l.seats_total,
			l.parcels_accepted, l.parcels_terms, l.depart_time::text, l.arrive_time_approx::text,
			l.status, l.created_at, l.updated_at,
			COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name) AS provider_name,
			COALESCE(NULLIF(cp.website_slug, ''), p.website_slug)
		FROM transport_listings l
		JOIN providers p ON p.id = l.provider_id%s
		WHERE %s
		ORDER BY l.updated_at DESC
		LIMIT $%d OFFSET $%d`, joinCarrier, whereSQL, argN, argN+1)
	args = append(args, p.Limit, p.Offset)

	rows, err := r.db.Pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.TransportListing
	for rows.Next() {
		var item domain.TransportListing
		var arriveTime *string
		if err := rows.Scan(
			&item.ID, &item.ProviderID, &item.Kind, &item.CompanyName, &item.DriverNames,
			&item.VehicleBrand, &item.VehiclePhotoURL, &item.PriceAmount, &item.PriceCurrency, &item.PriceUnit,
			&item.SeatsTotal, &item.ParcelsAccepted, &item.ParcelsTerms, &item.DepartTime, &arriveTime,
			&item.Status, &item.CreatedAt, &item.UpdatedAt, &item.ProviderName, &item.ProviderSlug,
		); err != nil {
			return nil, 0, err
		}
		if arriveTime != nil {
			item.ArriveTimeApprox = *arriveTime
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	for i := range items {
		stops, err := r.ListStops(ctx, items[i].ID)
		if err != nil {
			return nil, 0, err
		}
		items[i].Stops = stops
		deps, err := r.listAvailableDepartures(ctx, items[i].ID, p, false)
		if err != nil {
			return nil, 0, err
		}
		items[i].Departures = deps
		if p.FromCityID > 0 && p.ToCityID > 0 {
			if err := r.applySegmentPrice(ctx, &items[i], p); err != nil {
				return nil, 0, err
			}
		}
	}
	if err := r.ApplyNearestDeparture(ctx, items); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ApplyNearestDeparture замінює умови шаблону умовами найближчого майбутнього виїзду з Departures: виїзд
// може мати власні тарифи й розклад. Ціна — за весь маршрут, крім списку за парою міст, де її вже
// визначив applySegmentPrice. Невідомий час виїзду лишає час рейсу.
func (r *TransportRepo) ApplyNearestDeparture(ctx context.Context, items []domain.TransportListing) error {
	index := make(map[int64]int, len(items))
	listed, chosen := []int64{}, []int64{}
	for i := range items {
		index[items[i].ID] = i
		if items[i].NextDepartureID > 0 {
			chosen = append(chosen, items[i].NextDepartureID)
			continue
		}
		for _, d := range items[i].Departures {
			listed = append(listed, d.ID)
		}
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT DISTINCT ON (d.listing_id) d.listing_id, d.id, d.trip_type, d.takes_parcels,
			f.depart_local::time::text, COALESCE(t.arrive_local, t.depart_local)::time::text,
			df.amount, df.currency, df.unit
		FROM `+transportSegmentsSQL+transportSegmentFareJoinSQL+`
		WHERE `+transportWholeRouteSQL+` AND (d.id = ANY($1)
			OR d.id = ANY($2) AND d.status = 'scheduled' AND d.depart_on >= `+transportTodaySQL+`)
		ORDER BY d.listing_id, d.depart_on, d.id`, chosen, listed)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var listingID, departureID int64
		var tripType, departTime, arriveTime, currency, unit *string
		var parcels *bool
		var amount *float64
		if err := rows.Scan(&listingID, &departureID, &tripType, &parcels, &departTime, &arriveTime, &amount, &currency, &unit); err != nil {
			return err
		}
		item := &items[index[listingID]]
		item.NextDepartureID, item.TripType, item.TakesParcels = departureID, tripType, parcels
		if parcels != nil {
			item.ParcelsAccepted = *parcels
		}
		if departTime != nil {
			item.DepartTime = *departTime
		}
		if arriveTime != nil {
			item.ArriveTimeApprox = *arriveTime
		}
		if item.SegmentStops != nil {
			continue
		}
		item.PriceAmount = 0
		if amount != nil {
			item.PriceAmount, item.PriceCurrency, item.PriceUnit = *amount, *currency, *unit
		}
	}
	return rows.Err()
}

// legacySegmentWhereSQL — доступна ділянка для параметрів $n (з міста), $n+1 (до міста), $n+2 (дата від).
func legacySegmentWhereSQL(n int) string {
	return fmt.Sprintf(`($%[1]d::bigint = 0 OR f.city_id = $%[1]d) AND ($%[2]d::bigint = 0 OR t.city_id = $%[2]d)
		AND ($%[3]d::text = '' OR %[4]s >= NULLIF($%[3]d::text, '')::date)
		AND %[5]s AND %[6]s > 0`, n, n+1, n+2, transportBoardOnSQL, transportSegmentOpenSQL, transportSegmentFreeSQL)
}

// applySegmentPrice замінює ціну рейсу тарифом ділянки на найближчому доступному виїзді.
func (r *TransportRepo) applySegmentPrice(ctx context.Context, item *domain.TransportListing, p TransportSearchParams) error {
	var amount *float64
	var currency, unit *string
	var whole bool
	var route domain.TransportReviewRoute
	var stops domain.TransportSegmentStops
	var departureID int64
	err := r.db.Pool.QueryRow(ctx, `
		SELECT d.id, f.id, t.id, df.amount, df.currency, df.unit, `+transportWholeRouteSQL+`, cf.name, cf.slug, ct.name, ct.slug
		FROM `+transportSegmentsSQL+transportSegmentFareJoinSQL+`
		JOIN cities cf ON cf.id = f.city_id
		JOIN cities ct ON ct.id = t.city_id
		WHERE l.id = $4 AND `+legacySegmentWhereSQL(1)+`
		ORDER BY `+transportBoardOnSQL+`, `+transportBoardAtSQL+` NULLS LAST, f.position, t.position LIMIT 1`,
		p.FromCityID, p.ToCityID, p.DateFrom, item.ID,
	).Scan(&departureID, &stops.FromStopID, &stops.ToStopID, &amount, &currency, &unit, &whole, &route.From.Name, &route.From.Slug, &route.To.Name, &route.To.Slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // останнє місце щойно продали
	}
	if err != nil {
		return err
	}
	item.SegmentStops = &stops
	item.NextDepartureID = departureID
	item.PriceAmount = 0
	if amount != nil {
		item.PriceAmount, item.PriceCurrency, item.PriceUnit = *amount, *currency, *unit
	}
	if !whole {
		item.Segment = &route
	}
	return nil
}

// PopularRoutes повертає мінімальні тарифи доступних ділянок для заданих пар міст у тому самому
// порядку. Пари без доступних рейсів пропускаються; ділянки без тарифу дають порожній Prices.
func (r *TransportRepo) PopularRoutes(ctx context.Context, pairs []domain.TransportRoutePair) ([]domain.TransportPopularRoute, error) {
	from := make([]string, len(pairs))
	to := make([]string, len(pairs))
	for i, p := range pairs {
		from[i], to[i] = p.From, p.To
	}
	rows, err := r.db.Pool.Query(ctx, `
		WITH routes AS (
			SELECT p.ord, f.id AS from_id, f.name AS from_name, f.slug AS from_slug, f.country_slug,
				t.id AS to_id, t.name AS to_name, t.slug AS to_slug
			FROM unnest($1::text[], $2::text[]) WITH ORDINALITY AS p(from_slug, to_slug, ord)
			JOIN LATERAL (
				SELECT c.id, c.name, c.slug, co.slug AS country_slug
				FROM cities c JOIN countries co ON co.id = c.country_id
				WHERE c.slug = p.from_slug AND c.is_active ORDER BY c.id LIMIT 1
			) f ON TRUE
			JOIN LATERAL (
				SELECT c.id, c.name, c.slug FROM cities c
				WHERE c.slug = p.to_slug AND c.is_active ORDER BY c.id LIMIT 1
			) t ON TRUE
		), offers AS (
			SELECT r.*, df.amount, df.currency, df.unit
			FROM routes r
			JOIN transport_departure_stops f ON f.city_id = r.from_id
			JOIN transport_departure_stops t ON t.city_id = r.to_id
				AND t.departure_id = f.departure_id AND t.position > f.position
			JOIN transport_listing_departures d ON d.id = f.departure_id
			JOIN transport_listings l ON l.id = d.listing_id AND l.status = $3`+transportSegmentFareJoinSQL+`
			WHERE `+transportSegmentOpenSQL+` AND `+transportSegmentFreeSQL+` > 0
		)
		SELECT ord, from_name, from_slug, country_slug, to_name, to_slug,
			COALESCE(currency, ''), COALESCE(unit, ''), MIN(amount)
		FROM offers
		GROUP BY ord, from_name, from_slug, country_slug, to_name, to_slug, currency, unit
		ORDER BY ord, unit, currency`, from, to, domain.TransportListingPublished)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.TransportPopularRoute{}
	var lastOrd int64
	for rows.Next() {
		var ord int64
		var route domain.TransportPopularRoute
		var countrySlug, currency, unit string
		var amount *float64
		if err := rows.Scan(&ord, &route.From.Name, &route.From.Slug, &countrySlug,
			&route.To.Name, &route.To.Slug, &currency, &unit, &amount); err != nil {
			return nil, err
		}
		if ord != lastOrd {
			lastOrd = ord
			route.From.CountryCode = domain.CountryCodeFromSlug(countrySlug)
			route.Prices = []domain.TransportRoutePrice{}
			out = append(out, route)
		}
		if amount != nil {
			last := &out[len(out)-1]
			last.Prices = append(last.Prices, domain.TransportRoutePrice{Amount: *amount, Currency: currency, Unit: unit})
		}
	}
	return out, rows.Err()
}

func (r *TransportRepo) GetByID(ctx context.Context, id int64) (*domain.TransportListing, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT l.id, l.provider_id, l.kind, l.company_name, l.driver_names, l.vehicle_brand,
			l.vehicle_photo_url, l.phone, l.email, l.telegram, l.whatsapp, l.viber,
			l.price_amount, l.price_currency, l.price_unit, l.seats_total, l.parcels_accepted, l.parcels_terms,
			l.depart_time::text, l.arrive_time_approx::text, l.status, l.description, l.created_at, l.updated_at,
			COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name),
			COALESCE(NULLIF(cp.website_slug, ''), p.website_slug)
		FROM transport_listings l
		JOIN providers p ON p.id = l.provider_id
		LEFT JOIN carrier_profiles cp ON cp.provider_id = p.id
		WHERE l.id = $1`, id)
	var item domain.TransportListing
	var arriveTime *string
	err := row.Scan(
		&item.ID, &item.ProviderID, &item.Kind, &item.CompanyName, &item.DriverNames,
		&item.VehicleBrand, &item.VehiclePhotoURL, &item.Phone, &item.Email, &item.Telegram,
		&item.Whatsapp, &item.Viber, &item.PriceAmount, &item.PriceCurrency, &item.PriceUnit, &item.SeatsTotal,
		&item.ParcelsAccepted, &item.ParcelsTerms, &item.DepartTime, &arriveTime,
		&item.Status, &item.Description, &item.CreatedAt, &item.UpdatedAt, &item.ProviderName, &item.ProviderSlug,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if arriveTime != nil {
		item.ArriveTimeApprox = *arriveTime
	}
	stops, err := r.ListStops(ctx, id)
	if err != nil {
		return nil, err
	}
	item.Stops = stops
	deps, err := r.ListDepartures(ctx, id)
	if err != nil {
		return nil, err
	}
	item.Departures = deps
	return &item, nil
}

func (r *TransportRepo) ListByProvider(ctx context.Context, providerID int64) ([]domain.TransportListing, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, provider_id, kind, company_name, driver_names, vehicle_brand, vehicle_photo_url,
			phone, email, telegram, whatsapp, viber, price_amount, price_currency, price_unit, seats_total,
			parcels_accepted, parcels_terms, depart_time::text, arrive_time_approx::text,
			status, created_at, updated_at
		FROM transport_listings WHERE provider_id = $1 ORDER BY updated_at DESC`, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.TransportListing
	for rows.Next() {
		var item domain.TransportListing
		var arriveTime *string
		if err := rows.Scan(
			&item.ID, &item.ProviderID, &item.Kind, &item.CompanyName, &item.DriverNames,
			&item.VehicleBrand, &item.VehiclePhotoURL, &item.Phone, &item.Email, &item.Telegram,
			&item.Whatsapp, &item.Viber, &item.PriceAmount, &item.PriceCurrency, &item.PriceUnit, &item.SeatsTotal,
			&item.ParcelsAccepted, &item.ParcelsTerms, &item.DepartTime, &arriveTime,
			&item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if arriveTime != nil {
			item.ArriveTimeApprox = *arriveTime
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range items {
		stops, err := r.ListStops(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		items[i].Stops = stops
		deps, err := r.ListDepartures(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		items[i].Departures = deps
	}
	return items, nil
}

func (r *TransportRepo) ListStops(ctx context.Context, listingID int64) ([]domain.TransportStop, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT s.id, s.listing_id, s.city_id, c.name, c.slug, co.name, s.sort_order
		FROM transport_listing_stops s
		JOIN cities c ON c.id = s.city_id
		LEFT JOIN countries co ON co.id = c.country_id
		WHERE s.listing_id = $1 ORDER BY s.sort_order`, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TransportStop
	for rows.Next() {
		var s domain.TransportStop
		var countryName *string
		if err := rows.Scan(&s.ID, &s.ListingID, &s.CityID, &s.CityName, &s.CitySlug, &countryName, &s.SortOrder); err != nil {
			return nil, err
		}
		if countryName != nil {
			s.CountryName = *countryName
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *TransportRepo) ListDepartures(ctx context.Context, listingID int64) ([]domain.TransportDeparture, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, listing_id, depart_on::text, arrive_on::text, seats_left, status
		FROM transport_listing_departures
		WHERE listing_id = $1 ORDER BY depart_on`, listingID)
	if err != nil {
		return nil, err
	}
	return scanTransportDepartures(rows)
}

// ListAvailableDepartures — виїзди, на які можна забронювати весь маршрут; SeatsLeft — справжній залишок.
func (r *TransportRepo) ListAvailableDepartures(ctx context.Context, listingID int64) ([]domain.TransportDeparture, error) {
	return r.listAvailableDepartures(ctx, listingID, TransportSearchParams{}, true)
}

// ListOpenDepartures — виїзди, де доступна хоча б одна ділянка.
func (r *TransportRepo) ListOpenDepartures(ctx context.Context, listingID int64) ([]domain.TransportDeparture, error) {
	return r.listAvailableDepartures(ctx, listingID, TransportSearchParams{}, false)
}

// listAvailableDepartures — виїзди, де доступна ділянка між містами p; SeatsLeft — залишок на ній.
func (r *TransportRepo) listAvailableDepartures(ctx context.Context, listingID int64, p TransportSearchParams, wholeRoute bool) ([]domain.TransportDeparture, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT d.id, d.listing_id, d.depart_on::text, d.arrive_on::text, MAX(`+transportSegmentFreeSQL+`), d.status
		FROM `+transportSegmentsSQL+`
		WHERE l.id = $4 AND `+legacySegmentWhereSQL(1)+` AND (NOT $5 OR (`+transportWholeRouteSQL+`))
		GROUP BY d.id
		ORDER BY d.depart_on`, p.FromCityID, p.ToCityID, p.DateFrom, listingID, wholeRoute)
	if err != nil {
		return nil, err
	}
	return scanTransportDepartures(rows)
}

func scanTransportDepartures(rows pgx.Rows) ([]domain.TransportDeparture, error) {
	defer rows.Close()
	var out []domain.TransportDeparture
	for rows.Next() {
		var d domain.TransportDeparture
		var arriveOn *string
		if err := rows.Scan(&d.ID, &d.ListingID, &d.DepartOn, &arriveOn, &d.SeatsLeft, &d.Status); err != nil {
			return nil, err
		}
		if arriveOn != nil {
			d.ArriveOn = *arriveOn
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *TransportRepo) Create(ctx context.Context, listing *domain.TransportListing) (int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	var arriveTime *string
	if listing.ArriveTimeApprox != "" {
		arriveTime = &listing.ArriveTimeApprox
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO transport_listings (
			provider_id, kind, company_name, driver_names, vehicle_brand, vehicle_photo_url,
			phone, email, telegram, whatsapp, viber, price_amount, price_currency, price_unit, seats_total,
			parcels_accepted, parcels_terms, depart_time, arrive_time_approx, status, description, extra_info
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,COALESCE(NULLIF($21, ''), 'seat'),$14,$15,$16,$17::time,$18::time,$19,$20,
			CASE WHEN $15 THEN $16 ELSE '' END)
		RETURNING id`,
		listing.ProviderID, listing.Kind, listing.CompanyName, listing.DriverNames,
		listing.VehicleBrand, listing.VehiclePhotoURL, listing.Phone, listing.Email,
		listing.Telegram, listing.Whatsapp, listing.Viber, listing.PriceAmount, listing.PriceCurrency,
		listing.SeatsTotal, listing.ParcelsAccepted, listing.ParcelsTerms, listing.DepartTime,
		arriveTime, listing.Status, listing.Description, listing.PriceUnit,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := r.saveScheduleTx(ctx, tx, id, listing, false); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// Update зберігає рейс. listing.Status — намір перевізника: draft — чернетка, інакше — надіслати;
// після збереження в ньому справжній статус. Опублікований рейс лишається на сайті,
// якщо не змінилися міста й тексти або модерацію вимкнено. Дату з бронюваннями буде скасовано, а пасажирів
// сповіщено, але лише з listing.Confirmed; без нього — TransportConfirmError.
func (r *TransportRepo) Update(ctx context.Context, listing *domain.TransportListing) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	current, err := lockListingTx(ctx, tx, listing.ID, listing.ProviderID)
	if err != nil {
		return err
	}
	published := current == domain.TransportListingPublished
	switch {
	case published && listing.Status == domain.TransportListingDraft:
		return ErrTransportStatus // спершу зняти з публікації
	case published:
		listing.Status = current
	case listing.Status != domain.TransportListingDraft:
		listing.Status = domain.TransportListingPending
		if !listing.Moderated {
			listing.Status = domain.TransportListingPublished
		}
	case current == domain.TransportListingNeedsChanges:
		listing.Status = current // причина лишається на екрані, доки рейс не надіслано знову
	}
	content, err := moderatedContentTx(ctx, tx, listing.ID)
	if err != nil {
		return err
	}
	bookings, err := changeableBookingsTx(ctx, tx, listing.ID)
	if err != nil {
		return err
	}
	overbooked, err := overbookedDatesTx(ctx, tx, listing.ID)
	if err != nil {
		return err
	}

	var arriveTime *string
	if listing.ArriveTimeApprox != "" {
		arriveTime = &listing.ArriveTimeApprox
	}
	tag, err := tx.Exec(ctx, `
		UPDATE transport_listings SET
			kind=$2, company_name=$3, driver_names=$4, vehicle_brand=$5, vehicle_photo_url=$6,
			phone=$7, email=$8, telegram=$9, whatsapp=$10, viber=$11,
			price_amount=$12, price_currency=$13, seats_total=$14,
			parcels_accepted=$15, parcels_terms=$16, depart_time=$17::time,
			arrive_time_approx=$18::time, status=$19::text, description=$20,
			price_unit=COALESCE(NULLIF($22, ''), price_unit), updated_at=NOW(), revision=revision+1,
			reject_reason=CASE WHEN $19::text = 'needs_changes' THEN reject_reason ELSE '' END,
			-- Умови посилок зі старої форми, доки перевізник не написав окремий текст (праворуч — старі значення).
			extra_info=CASE WHEN extra_info = CASE WHEN parcels_accepted THEN parcels_terms ELSE '' END
				THEN CASE WHEN $15 THEN $16 ELSE '' END ELSE extra_info END
		WHERE id=$1 AND provider_id=$21`,
		listing.ID, listing.Kind, listing.CompanyName, listing.DriverNames, listing.VehicleBrand,
		listing.VehiclePhotoURL, listing.Phone, listing.Email, listing.Telegram, listing.Whatsapp,
		listing.Viber, listing.PriceAmount, listing.PriceCurrency, listing.SeatsTotal,
		listing.ParcelsAccepted, listing.ParcelsTerms, listing.DepartTime, arriveTime,
		listing.Status, listing.Description, listing.ProviderID, listing.PriceUnit,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if err := r.saveScheduleTx(ctx, tx, listing.ID, listing, len(bookings) > 0); err != nil {
		return err
	}

	if err := newOverbookedTx(ctx, tx, listing.ID, overbooked); err != nil {
		return err
	}
	if err := settleBookingsTx(ctx, tx, bookings, listing.Confirmed); err != nil {
		return err
	}
	if published && listing.Moderated {
		again, err := remoderateTx(ctx, tx, listing.ID, content)
		if err != nil {
			return err
		}
		if again {
			listing.Status = domain.TransportListingPending
		}
	}
	return tx.Commit(ctx)
}

// ListForModeration — рейси зі статусом (порожній — усі) з маршрутом, умовами й тарифами.
func (r *TransportRepo) ListForModeration(ctx context.Context, status string) ([]domain.TransportListing, error) {
	items, err := r.ListAdmin(ctx, status, 200)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Stops, err = r.ListStops(ctx, items[i].ID); err != nil {
			return nil, err
		}
		if items[i].Departures, err = r.ListDepartures(ctx, items[i].ID); err != nil {
			return nil, err
		}
	}
	if err := r.AttachSchedule(ctx, items); err != nil {
		return nil, err
	}
	for i := range items {
		deps, err := r.ListDepartureDetails(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		for _, d := range deps {
			if d.Customized && d.Status == domain.TransportDepartureScheduled {
				items[i].Customized = append(items[i].Customized, d)
			}
		}
	}
	return items, nil
}

func (r *TransportRepo) ListAdmin(ctx context.Context, status string, limit int) ([]domain.TransportListing, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `
		SELECT l.id, l.provider_id, l.kind, l.company_name, l.driver_names, l.vehicle_brand,
			l.vehicle_photo_url, l.price_amount, l.price_currency, l.price_unit, l.seats_total,
			l.parcels_accepted, l.parcels_terms, l.depart_time::text, l.arrive_time_approx::text,
			l.status, l.created_at, l.updated_at,
			COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name),
			COALESCE(NULLIF(cp.website_slug, ''), p.website_slug)
		FROM transport_listings l
		JOIN providers p ON p.id = l.provider_id
		LEFT JOIN carrier_profiles cp ON cp.provider_id = p.id`
	args := []any{}
	if status != "" {
		q += ` WHERE l.status = $1`
		args = append(args, status)
	}
	q += fmt.Sprintf(` ORDER BY l.created_at DESC LIMIT %d`, limit)
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.TransportListing
	for rows.Next() {
		var item domain.TransportListing
		var arriveTime *string
		if err := rows.Scan(
			&item.ID, &item.ProviderID, &item.Kind, &item.CompanyName, &item.DriverNames,
			&item.VehicleBrand, &item.VehiclePhotoURL, &item.PriceAmount, &item.PriceCurrency, &item.PriceUnit,
			&item.SeatsTotal, &item.ParcelsAccepted, &item.ParcelsTerms, &item.DepartTime, &arriveTime,
			&item.Status, &item.CreatedAt, &item.UpdatedAt, &item.ProviderName, &item.ProviderSlug,
		); err != nil {
			return nil, err
		}
		if arriveTime != nil {
			item.ArriveTimeApprox = *arriveTime
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ParseTransportDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}
