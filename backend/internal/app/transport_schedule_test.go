package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

type myRide struct {
	ID           int64                       `json:"id"`
	Kind         string                      `json:"kind"`
	PriceAmount  float64                     `json:"price_amount"`
	DepartTime   string                      `json:"depart_time"`
	ArriveTime   string                      `json:"arrive_time_approx"`
	TripType     *string                     `json:"trip_type"`
	TakesParcels *bool                       `json:"takes_parcels"`
	ExtraInfo    string                      `json:"extra_info"`
	DriversCount *int                        `json:"drivers_count"`
	Stops        []domain.TransportStop      `json:"stops"`
	Departures   []domain.TransportDeparture `json:"departures"`
	Fares        []domain.TransportFare      `json:"fares"`
}

type obj = map[string]any

type scheduleEnv struct {
	*reviewEnv
	token                    string
	car                      int64
	kyiv, lviv, budapest, at int64
	day                      time.Time
}

func newScheduleEnv(t *testing.T) *scheduleEnv {
	e := &scheduleEnv{reviewEnv: newReviewEnv(t)}
	uid, token := e.author(1, "Перевізник", "Тест")
	e.token = token
	e.exec(`UPDATE providers SET user_id = $2 WHERE id = $1`, e.provider, uid)
	city := func(n, zone string) int64 {
		return e.id(`INSERT INTO cities (country_id, region_id, slug, name, timezone)
			SELECT country_id, region_id, slug || $2, $2, $3 FROM cities WHERE id = $1 RETURNING id`, e.cityA, n, zone)
	}
	e.kyiv, e.lviv = city("kyiv", "Europe/Kyiv"), city("lviv", "Europe/Kyiv")
	e.budapest, e.at = city("budapest", "Europe/Budapest"), city("wien", "Europe/Vienna")
	e.car = e.id(`INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats)
		VALUES ($1, 'MAN', 'Test', 2021, 'bus', 49) RETURNING id`, e.provider)
	e.day, _ = time.Parse("2006-01-02", e.today)
	e.day = e.day.AddDate(0, 0, 20)
	return e
}

func (e *scheduleEnv) date(shift int) string { return e.day.AddDate(0, 0, shift).Format("2006-01-02") }

// control — контрольний рейс із ТЗ: Київ → Львів → Будапешт → Відень.
func (e *scheduleEnv) control() obj {
	return obj{
		"driver_names": "Тест", "vehicle_brand": "MAN", "phone": "+380501112233", "seats_total": 49, "status": "published",
		"trip_type": "occasional", "takes_parcels": false, "extra_info": " Багаж\nдо 20 кг ", "drivers_count": 2, "vehicle_id": e.car,
		"stops": []obj{
			{"city_id": e.kyiv, "sort_order": 1, "place": "Центральний автовокзал", "depart_day": 0, "depart_time": "21:30", "boarding": true},
			{"city_id": e.lviv, "sort_order": 2, "place": "Стрийський автовокзал", "depart_day": 1, "depart_time": "07:00", "boarding": true, "alighting": true},
			{"city_id": e.budapest, "sort_order": 3, "place": "Неплігет", "arrive_day": 1, "arrive_time": "17:00", "boarding": true, "alighting": true},
			{"city_id": e.at, "sort_order": 4, "place": "Ердберг", "arrive_day": 1, "arrive_time": "20:30", "alighting": true},
		},
		"fares": []obj{
			{"from_order": 1, "to_order": 4, "amount": 2500, "currency": "UAH", "unit": "seat"},
			{"from_order": 1, "to_order": 2, "amount": 700, "currency": "UAH", "unit": "seat"},
			{"from_order": 2, "to_order": 3, "amount": nil},
		},
		"departures": []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}},
	}
}

// create надсилає рейс і одразу схвалює його.
func (e *scheduleEnv) create(body obj) int64 {
	e.t.Helper()
	id := e.submit(body)
	e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, id)
	return id
}

func (e *scheduleEnv) submit(body obj) int64 {
	e.t.Helper()
	res := e.app(http.MethodPost, "/api/v1/account/transport/rides", body, e.token)
	e.want(res, 201, "")
	return decodeJSON[struct {
		ID int64 `json:"id"`
	}](e.t, res.body).ID
}

func (e *scheduleEnv) put(id int64, body obj) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/transport/rides/%d", id), body, e.token)
}

func (e *scheduleEnv) mine(id int64) myRide {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/account/transport/rides", nil, e.token)
	e.want(res, 200, "")
	for _, r := range decodeJSON[struct {
		Items []myRide `json:"items"`
	}](e.t, res.body).Items {
		if r.ID == id {
			return r
		}
	}
	e.t.Fatalf("ride %d not found: %s", id, res.body)
	return myRide{}
}

// one повертає єдине текстове значення запиту.
func (e *scheduleEnv) one(want, q string, args ...any) {
	e.t.Helper()
	var got string
	if err := e.db.QueryRow(e.t.Context(), q, args...).Scan(&got); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	if got != want {
		e.t.Fatalf("%s\n got %q\nwant %q", q, got, want)
	}
}

const departureFaresSQL = `
	SELECT COALESCE(string_agg(f.position || '-' || t.position || ':' || COALESCE(df.amount::text, '?'), ' ' ORDER BY f.position, t.position), '')
	FROM transport_listing_departures d
	JOIN transport_departure_fares df ON df.departure_id = d.id
	JOIN transport_departure_stops f ON f.id = df.from_stop_id
	JOIN transport_departure_stops t ON t.id = df.to_stop_id
	WHERE d.listing_id = $1 AND d.depart_on = $2::date`

func TestTransportScheduleControlRide(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())

	r := e.mine(id)
	if r.TripType == nil || *r.TripType != "occasional" || r.TakesParcels == nil || *r.TakesParcels ||
		r.ExtraInfo != "Багаж\nдо 20 кг" || r.DriversCount == nil || *r.DriversCount != 2 {
		t.Fatalf("terms = %+v", r)
	}
	if r.Kind != "occasional" || r.PriceAmount != 2500 || !strings.HasPrefix(r.DepartTime, "21:30") || !strings.HasPrefix(r.ArriveTime, "20:30") {
		t.Fatalf("legacy fields = %+v", r)
	}
	if len(r.Stops) != 4 || r.Stops[1].Place != "Стрийський автовокзал" || r.Stops[2].Timezone != "Europe/Budapest" ||
		r.Stops[0].Alighting || r.Stops[3].Boarding || len(r.Fares) != 3 || r.Departures[0].ArriveOn != e.date(1) {
		t.Fatalf("schedule = %+v", r)
	}

	// Київ 15-го → Львів 16-го о 07:00; Львів → Будапешт — 11 годин з урахуванням поясів; шість дозволених пар.
	for _, shift := range []int{0, 3} {
		e.one(e.date(shift+1)+" 07:00:00 11:00:00", `
			SELECT f.depart_local::text || ' ' || (t.arrive_at - f.depart_at)::text
			FROM transport_listing_departures d
			JOIN transport_departure_stops f ON f.departure_id = d.id AND f.city_id = $3
			JOIN transport_departure_stops t ON t.departure_id = d.id AND t.city_id = $4
			WHERE d.listing_id = $1 AND d.depart_on = $2::date`, id, e.date(shift), e.lviv, e.budapest)
		e.one("1-2:700.00 1-4:2500.00 2-3:?", departureFaresSQL, id, e.date(shift))
	}
	e.one("6", `SELECT (COUNT(*) / 2)::text FROM transport_departure_stops f
		JOIN transport_departure_stops t ON t.departure_id = f.departure_id AND t.position > f.position
		JOIN transport_listing_departures d ON d.id = f.departure_id
		WHERE d.listing_id = $1 AND f.boarding AND t.alighting`, id)

	// Публічний список не віддає розклад зупинок і тарифи: вони є в пошуку за ділянкою і в trip.
	res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides?from_city_id=%d", e.kyiv), nil, "")
	e.want(res, 200, fmt.Sprintf(`"id":%d`, id))
	for _, field := range []string{"fares", "boarding", "extra_info", "place"} {
		if strings.Contains(string(res.body), `"`+field+`"`) {
			t.Fatalf("public ride exposes %s: %s", field, res.body)
		}
	}
}

func TestTransportScheduleValidation(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())
	stop := func(b obj, i int) obj { return b["stops"].([]obj)[i] }
	foreign := e.id(`INSERT INTO providers (user_id, website_slug, display_name) VALUES ($1, $2, 'Інший') RETURNING id`,
		e.user, fmt.Sprintf("other%d", e.provider))
	vehicle := e.id(`INSERT INTO carrier_vehicles (provider_id) VALUES ($1) RETURNING id`, foreign)
	for name, c := range map[string]struct {
		change func(obj)
		msg    string
	}{
		// 07:59 у Будапешті — це 08:59 у Львові, тобто раніше за 09:00.
		"chronology":     {func(b obj) { stop(b, 1)["depart_time"] = "09:00"; stop(b, 2)["arrive_time"] = "07:59" }, "часових поясів"},
		"no dates":       {func(b obj) { b["departures"] = []obj{}; stop(b, 3)["arrive_time"] = "16:00" }, "часових поясів"},
		"half time":      {func(b obj) { delete(stop(b, 1), "depart_day") }, "разом"},
		"bad time":       {func(b obj) { stop(b, 1)["depart_time"] = "25:00" }, "ГГ:ХХ"},
		"closed stop":    {func(b obj) { stop(b, 1)["boarding"] = false }, "Тариф"},
		"backward fare":  {func(b obj) { b["fares"] = []obj{{"from_order": 3, "to_order": 2, "amount": 5}} }, "Тариф"},
		"zero fare":      {func(b obj) { b["fares"] = []obj{{"from_order": 1, "to_order": 2, "amount": 0}} }, "Уточнити"},
		"trip type":      {func(b obj) { b["trip_type"] = "bus" }, "тип поїздки"},
		"foreign car":    {func(b obj) { b["vehicle_id"] = vehicle }, "свого списку"},
		"foreign stop":   {func(b obj) { stop(b, 1)["id"] = 1 << 40 }, "зупинка"},
		"repeated order": {func(b obj) { stop(b, 1)["sort_order"] = 1 }, "зупинка"},
	} {
		body := e.control()
		c.change(body)
		if res := e.put(id, body); res.code != 400 || !strings.Contains(string(res.body), c.msg) {
			t.Errorf("%s: %d %s", name, res.code, res.body)
		}
	}
	// Відхилені запити нічого не змінили.
	e.one("1-2:700.00 1-4:2500.00 2-3:?", departureFaresSQL, id, e.date(0))

	_, stranger := e.author(2, "Чужий", "Перевізник")
	res := e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/transport/rides/%d", id), e.control(), stranger)
	e.want(res, 404, "")
}

// Стара форма надсилає лише міста, одну ціну й час: подробиці, тарифи й id зберігаються.
func TestTransportScheduleLegacyForm(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())
	before := e.mine(id)
	legacy := func(cities ...int64) obj {
		stops := []obj{}
		for i, c := range cities {
			stops = append(stops, obj{"city_id": c, "sort_order": i + 1})
		}
		return obj{
			"kind": "regular", "driver_names": "Тест", "vehicle_brand": "MAN", "seats_total": 49, "status": "published",
			"price_amount": 2600, "price_currency": "UAH", "price_unit": "seat", "parcels_accepted": false,
			"depart_time": "21:30:00", "arrive_time_approx": "20:30:00", "stops": stops,
			"departures": []obj{{"depart_on": e.date(0), "arrive_on": e.date(1)}, {"depart_on": e.date(3), "arrive_on": e.date(4)}},
		}
	}

	e.want(e.put(id, legacy(e.kyiv, e.lviv, e.budapest, e.at)), 200, "published")
	after := e.mine(id)
	for i := range before.Stops {
		if before.Stops[i].ID != after.Stops[i].ID || before.Stops[i].Place != after.Stops[i].Place ||
			before.Stops[i].ArriveTime != after.Stops[i].ArriveTime || before.Stops[i].DepartTime != after.Stops[i].DepartTime {
			t.Fatalf("stop %d changed: %+v → %+v", i, before.Stops[i], after.Stops[i])
		}
	}
	if *after.TripType != "occasional" || *after.TakesParcels || after.ExtraInfo != before.ExtraInfo || after.Stops[3].TimeApprox {
		t.Fatalf("terms changed: %+v", after)
	}
	e.one("1-2:700.00 1-4:2600.00 2-3:?", departureFaresSQL, id, e.date(0))

	// Бронювання бере весь маршрут і знімок ціни; прибрана зупинка не губить бронювання.
	_, passenger := e.author(3, "Олег", "Пасажир")
	res := e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{
		"listing_id": id, "departure_id": after.Departures[0].ID, "passenger_name": "Олег", "passenger_phone": "+380501112233"}, passenger)
	e.want(res, 201, "pending")
	const booking = `SELECT COALESCE((from_stop_id IS NOT NULL)::text, '') || ' ' || (to_stop_id IS NOT NULL)::text || ' ' ||
		(from_city_id = $2)::text || ' ' || (to_city_id = $3)::text || ' ' || fare_amount || fare_currency || fare_unit
		FROM transport_bookings WHERE listing_id = $1`
	e.one("true true true true 2600.00UAHseat", booking, id, e.kyiv, e.at)

	// Відень прибрано: Будапешт стає кінцевим, старі ціни на нову пару не переходять, крім ціни рейсу.
	body := legacy(e.kyiv, e.lviv, e.budapest)
	body["arrive_time_approx"], body["price_amount"], body["parcels_accepted"] = "17:00", 0, true
	body["parcels_terms"] = "до 5 кг"
	e.want(e.put(id, body), 409, "RIDE_HAS_BOOKINGS")
	e.exec(`UPDATE transport_bookings SET status = 'cancelled' WHERE listing_id = $1`, id)
	// Змінилися міста: рейс знову на модерації.
	e.want(e.put(id, body), 200, "pending")
	e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, id)
	e.one("1-2:700.00 2-3:?", departureFaresSQL, id, e.date(3))
	e.one("true false true true 2600.00UAHseat", booking, id, e.kyiv, e.at)
	r := e.mine(id)
	if r.TakesParcels == nil || !*r.TakesParcels || r.ExtraInfo != before.ExtraInfo || r.Stops[2].Boarding || r.Stops[2].ArriveTime != "17:00" {
		t.Fatalf("after removing the last stop: %+v", r)
	}

	// Помилкове прибуття зі старої форми не заважає зберегти рейс, але часу прибуття немає.
	body["arrive_time_approx"] = "06:00"
	e.want(e.put(id, body), 200, "published")
	e.one("true", `SELECT bool_and(s.arrive_local IS NULL)::text FROM transport_departure_stops s
		JOIN transport_listing_departures d ON d.id = s.departure_id WHERE d.listing_id = $1 AND s.position = 3`, id)
}

func TestTransportScheduleProtectedDepartures(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(5)}, {"depart_on": e.date(7)}}
	id := e.create(body)
	set := func(shift int, q string) {
		e.exec(`UPDATE transport_listing_departures SET `+q+` WHERE listing_id = $1 AND depart_on = $2::date`, id, e.date(shift))
	}
	set(3, `customized = TRUE`)
	set(5, `status = 'cancelled'`)
	set(7, `depart_on = '2026-01-10'`) // минулий виїзд

	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(5)}, {"depart_on": e.date(0)}}
	body["fares"] = []obj{{"from_order": 1, "to_order": 4, "amount": 100, "currency": "eur", "unit": "vehicle"}}
	body["trip_type"] = "regular"
	e.want(e.put(id, body), 200, "published")
	e.one("1-4:100.00", departureFaresSQL, id, e.date(0))
	for _, day := range []string{e.date(3), e.date(5), "2026-01-10"} {
		e.one("1-2:700.00 1-4:2500.00 2-3:?", departureFaresSQL, id, day)
	}
	e.one("regular occasional occasional occasional", `
		SELECT string_agg(trip_type, ' ' ORDER BY (depart_on = $2::date) DESC) FROM transport_listing_departures WHERE listing_id = $1`, id, e.date(0))

	// Скасований виїзд не бронюється і не показується.
	var cancelled int64
	if err := e.db.QueryRow(t.Context(), `SELECT id FROM transport_listing_departures WHERE listing_id = $1 AND status = 'cancelled'`, id).Scan(&cancelled); err != nil {
		t.Fatal(err)
	}
	res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides/%d", id), nil, "")
	if strings.Contains(string(res.body), e.date(5)) {
		t.Fatalf("cancelled departure is public: %s", res.body)
	}
	_, passenger := e.author(3, "Олег", "Пасажир")
	res = e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{
		"listing_id": id, "departure_id": cancelled, "passenger_name": "Олег", "passenger_phone": "+380501112233"}, passenger)
	e.want(res, 400, "")
}

// Місто може повторюватися; зупинки розрізняються за id, перестановка зберігає ціни пар.
func TestTransportScheduleRepeatedCity(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	stops := body["stops"].([]obj)
	stops = append(stops, obj{"city_id": e.lviv, "sort_order": 5, "place": "Вокзал", "arrive_day": 2, "arrive_time": "12:00", "alighting": true})
	stops[3]["boarding"] = true
	body["stops"] = stops
	body["fares"] = []obj{{"from_order": 1, "to_order": 2, "amount": 700}, {"from_order": 1, "to_order": 5, "amount": 900}}
	id := e.create(body)
	e.one("1-2:700.00 1-5:900.00", departureFaresSQL, id, e.date(0))

	// Без Будапешта, з id зупинок і без fares: ціни пар лишаються.
	r := e.mine(id)
	next := []obj{}
	for i, s := range []int{0, 1, 3, 4} {
		next = append(next, stops[s])
		next[i]["id"], next[i]["sort_order"] = r.Stops[s].ID, i+1
	}
	body["stops"], body["price_amount"], body["price_currency"] = next, 900, "EUR"
	delete(body, "fares")
	e.want(e.put(id, body), 200, "pending") // змінився маршрут
	e.one("1-2:700.00 1-4:900.00", departureFaresSQL, id, e.date(0))
	if got := e.mine(id); len(got.Stops) != 4 || got.Stops[3].ID != r.Stops[4].ID {
		t.Fatalf("stops = %+v", got.Stops)
	}
}
