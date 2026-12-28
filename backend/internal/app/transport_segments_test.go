package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

type segmentPage struct {
	Items    []domain.TransportSearchItem `json:"items"`
	Total    int                          `json:"total"`
	Carriers []struct {
		ProviderID int64 `json:"provider_id"`
	} `json:"carriers"`
}

func (e *scheduleEnv) find(from, to int64, date, query string) segmentPage {
	e.t.Helper()
	res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/search?from_city_id=%d&to_city_id=%d&date=%s%s", from, to, date, query), nil, "")
	e.want(res, 200, "")
	for _, secret := range []string{"seats_left", "seats_available", "phone", "+380"} {
		if strings.Contains(string(res.body), secret) {
			e.t.Fatalf("search exposes %s: %s", secret, res.body)
		}
	}
	return decodeJSON[segmentPage](e.t, res.body)
}

func (e *scheduleEnv) count(want int, from, to int64, date, query string) segmentPage {
	e.t.Helper()
	p := e.find(from, to, date, query)
	if len(p.Items) != want || p.Total != want {
		e.t.Fatalf("found %d of %d, want %d: %+v", len(p.Items), p.Total, want, p.Items)
	}
	return p
}

func (e *scheduleEnv) bookSegment(ride int64, item domain.TransportSearchItem, seats int, token string) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{
		"listing_id": ride, "departure_id": item.DepartureID, "seats": seats, "passenger_name": "Олег", "passenger_phone": "+380501112233",
		"from_stop_id": item.Segment.FromStopID, "to_stop_id": item.Segment.ToStopID,
	}, token)
}

func (e *scheduleEnv) trip(id int64, query string) smokeResp {
	e.t.Helper()
	return e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides/%d%s", id, query), nil, "")
}

// Контрольний рейс із ТЗ: пошук за місцевою датою посадки, напрямок, тривалість і ціна ділянки.
func TestTransportSegmentSearchControlRide(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	id := e.create(body)

	item := e.count(1, e.lviv, e.budapest, e.date(1), "").Items[0]
	if item.RideID != id || item.From.DepartLocal != e.date(1)+"T07:00" || item.To.ArriveLocal != e.date(1)+"T17:00" ||
		item.Segment.DurationMinutes == nil || *item.Segment.DurationMinutes != 11*60 || item.Segment.BoardTimeUnknown ||
		item.Segment.Fare != nil || item.From.Place != "Стрийський автовокзал" ||
		item.FullRoute == nil || item.FullRoute.From.Name != "kyiv" || item.FullRoute.To.Name != "wien" {
		t.Fatalf("item = %+v", item)
	}
	e.count(1, e.lviv, e.budapest, e.date(4), "")
	e.count(0, e.lviv, e.budapest, e.date(0), "") // дата виїзду з Києва
	e.count(0, e.budapest, e.lviv, e.date(1), "")
	if whole := e.count(1, e.kyiv, e.at, e.date(0), "").Items[0]; whole.FullRoute != nil || whole.Segment.Fare == nil || whole.Segment.Fare.Amount != 2500 {
		t.Fatalf("whole route = %+v", whole)
	}

	// Тариф ділянки збігається в пошуку й деталях, інші пари не змінюються.
	body["fares"] = append(body["fares"].([]obj)[:2:2], obj{"from_order": 2, "to_order": 3, "amount": 1650, "currency": "UAH", "unit": "seat"})
	e.want(e.put(id, body), 200, "")
	item = e.count(1, e.lviv, e.budapest, e.date(1), "").Items[0]
	if item.Segment.Fare == nil || item.Segment.Fare.Amount != 1650 {
		t.Fatalf("fare = %+v", item.Segment.Fare)
	}
	query := fmt.Sprintf("?fromStop=%d&toStop=%d", item.Segment.FromStopID, item.Segment.ToStopID)
	res := e.trip(id, query)
	e.want(res, 200, "")
	trip := decodeJSON[struct {
		Trip domain.TransportTrip `json:"trip"`
	}](t, res.body).Trip
	if len(trip.Stops) != 4 || trip.Segment == nil || trip.Segment.Fare == nil || *trip.Segment.Fare != *item.Segment.Fare ||
		trip.FullFare == nil || trip.FullFare.Amount != 2500 ||
		*trip.Segment.DurationMinutes != 660 || trip.DriversCount == nil || *trip.DriversCount != 2 || trip.Vehicle.Seats != 49 {
		t.Fatalf("trip = %+v", trip)
	}
	if e.count(1, e.lviv, e.at, e.date(1), "").Items[0].Segment.Fare != nil {
		t.Fatal("fare leaked to another pair")
	}

	// Гість не отримує контактів перевізника разом зі сторінкою.
	for _, secret := range []string{`"phone":`, `"email":`, `"telegram":`, `"whatsapp":`, `"viber":`, "+380"} {
		if strings.Contains(string(res.body), secret) {
			t.Fatalf("ride page exposes %s: %s", secret, res.body)
		}
	}

	// Посадку у Львові заборонено: з пошуку зникає, на схемі лишається, старе посилання — 409.
	body["stops"].([]obj)[1]["boarding"] = false
	body["fares"] = body["fares"].([]obj)[:2]
	e.want(e.put(id, body), 200, "")
	e.count(0, e.lviv, e.budapest, e.date(1), "")
	e.want(e.trip(id, query), 409, "SEGMENT_UNAVAILABLE")
	e.want(e.trip(id, ""), 200, `"city_name":"lviv"`)

	// Чернетка й скасований виїзд не потрапляють у видачу.
	e.exec(`UPDATE transport_listing_departures SET status = 'cancelled' WHERE listing_id = $1 AND depart_on = $2::date`, id, e.date(0))
	e.count(0, e.kyiv, e.at, e.date(0), "")
	e.count(1, e.kyiv, e.at, e.date(3), "")
	e.exec(`UPDATE transport_listings SET status = 'draft' WHERE id = $1`, id)
	e.count(0, e.kyiv, e.at, e.date(3), "")
}

func TestTransportTripLinks(t *testing.T) {
	e := newScheduleEnv(t)
	id, other := e.create(e.control()), e.create(e.control())
	seg := func(ride int64) (int64, int64, int64) {
		for _, item := range e.find(e.lviv, e.budapest, e.date(1), "").Items {
			if item.RideID == ride {
				return item.Segment.FromStopID, item.Segment.ToStopID, item.DepartureID
			}
		}
		t.Fatal("segment not found")
		return 0, 0, 0
	}
	from, to, dep := seg(id)
	otherFrom, otherTo, otherDep := seg(other)
	for _, c := range []struct {
		query string
		code  int
	}{
		{fmt.Sprintf("?fromStop=%d&toStop=%d&departure_id=%d", from, to, dep), 200},
		{fmt.Sprintf("?fromStop=%d&toStop=%d", to, from), 409},
		{fmt.Sprintf("?fromStop=%d&toStop=%d", otherFrom, otherTo), 409},
		{fmt.Sprintf("?fromStop=%d&toStop=%d", from, otherTo), 409},
		{fmt.Sprintf("?fromStop=%d&toStop=%d&passengers=50", from, to), 409},
		{fmt.Sprintf("?departure_id=%d", otherDep), 409},
		{fmt.Sprintf("?fromStop=%d", from), 400},
		{"?fromStop=abc&toStop=1", 400},
	} {
		if res := e.trip(id, c.query); res.code != c.code {
			t.Fatalf("%s: %d %s, want %d", c.query, res.code, res.body, c.code)
		}
	}
	res := e.trip(id, "")
	e.want(res, 200, `"segment":null`)
	if strings.Contains(string(res.body), "+380501112233") {
		t.Fatal("ride exposes the phone")
	}
}

func TestTransportSegmentSearchValidation(t *testing.T) {
	e := newScheduleEnv(t)
	for _, c := range []struct{ query, field string }{
		{"?to_city_id=1&date=2030-01-01", "from_city_id"},
		{fmt.Sprintf("?from_city_id=%d&date=%s", e.kyiv, e.date(0)), "to_city_id"},
		{fmt.Sprintf("?from_city_id=%d&to_city_id=%d&date=%s", e.kyiv, e.kyiv, e.date(0)), "to_city_id"},
		{fmt.Sprintf("?from_city_id=%d&to_city_id=%d", e.kyiv, e.lviv), "date"},
		{fmt.Sprintf("?from_city_id=%d&to_city_id=%d&date=%s", e.kyiv, e.lviv, e.yesterday), "date"},
		{fmt.Sprintf("?from_city_id=%d&to_city_id=%d&date=%s&passengers=0", e.kyiv, e.lviv, e.date(0)), "passengers"},
		{fmt.Sprintf("?from_city_id=%d&to_city_id=%d&date=%s&depart_from=25:00", e.kyiv, e.lviv, e.date(0)), "depart_from"},
	} {
		e.want(e.app(http.MethodGet, "/api/v1/transport/search"+c.query, nil, ""), 400, `"field":"`+c.field+`"`)
	}
}

func TestTransportSegmentFiltersAndSort(t *testing.T) {
	e := newScheduleEnv(t)
	add := func(time string, transfer bool, amount any, currency string) int64 {
		body := e.control()
		stops := body["stops"].([]obj)
		stops[0]["depart_time"] = time
		stops[1]["is_transfer"], stops[1]["transfer_note"] = transfer, "Інший автобус"
		body["fares"] = []obj{{"from_order": 1, "to_order": 3, "amount": amount, "currency": currency, "unit": "seat"}}
		return e.create(body)
	}
	late := add("22:00", false, 900, "UAH")
	early := add("06:00", true, 1200, "UAH")
	noPrice := add("12:00", false, nil, "UAH")
	euro := add("13:00", false, 20, "EUR")
	want := func(query string, ids ...int64) {
		t.Helper()
		p := e.count(len(ids), e.kyiv, e.budapest, e.date(0), query)
		for i, item := range p.Items {
			if item.RideID != ids[i] {
				t.Fatalf("%s: position %d is ride %d, want %v", query, i, item.RideID, ids)
			}
		}
		if len(p.Carriers) != 1 {
			t.Fatalf("carriers = %+v", p.Carriers)
		}
	}
	want("", early, noPrice, euro, late)
	want("&sort=duration", late, euro, noPrice, early)
	want("&sort=price", late, early, euro, noPrice)
	want("&transfers=direct", noPrice, euro, late)
	want("&transfers=transfer", early)
	want("&depart_from=12:00&depart_to=13:00", noPrice, euro)
	want(fmt.Sprintf("&provider_id=%d", e.provider), early, noPrice, euro, late)
	want("&provider_id=999999999")
	// Пересадка в самій точці посадки до ділянки не належить.
	if item := e.find(e.lviv, e.budapest, e.date(1), "").Items; len(item) != 4 || item[0].Segment.Transfers != 0 {
		t.Fatalf("transfers = %+v", item)
	}
}

// Повторний візит в одне місто: зупинки розрізняються за id і часом.
func TestTransportSegmentRepeatedCity(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	body["fares"] = []obj{}
	body["stops"] = []obj{
		{"city_id": e.lviv, "sort_order": 1, "place": "Вокзал", "depart_day": 0, "depart_time": "06:00"},
		{"city_id": e.kyiv, "sort_order": 2, "place": "Вокзал", "arrive_day": 0, "arrive_time": "14:00", "boarding": true, "alighting": true},
		{"city_id": e.lviv, "sort_order": 3, "place": "Аеропорт", "arrive_day": 0, "arrive_time": "22:00", "boarding": true, "alighting": true},
		{"city_id": e.budapest, "sort_order": 4, "place": "Вокзал", "arrive_day": 1, "arrive_time": "08:00"},
	}
	e.create(body)
	items := e.count(2, e.lviv, e.budapest, e.date(0), "").Items
	if items[0].From.Place != "Вокзал" || items[1].From.Place != "Аеропорт" || items[1].From.ArriveLocal != e.date(0)+"T22:00" {
		t.Fatalf("items = %+v", items)
	}
}

// Рейс уже виїхав із першого міста: далі за маршрутом посадка ще відкрита, позаду — ні.
func TestTransportSegmentAfterStart(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())
	// Зсуваємо виїзд так, щоб Київ був 12 годин тому, а решта зупинок — попереду.
	e.exec(`DELETE FROM transport_listing_departures WHERE listing_id = $1 AND depart_on <> $2::date`, id, e.date(0))
	e.exec(`UPDATE transport_departure_stops s SET
			depart_local = CASE s.position WHEN 1 THEN x.now - INTERVAL '30 hours' WHEN 2 THEN x.now + INTERVAL '2 hours' END,
			arrive_local = CASE s.position WHEN 3 THEN x.now + INTERVAL '12 hours' WHEN 4 THEN x.now + INTERVAL '15 hours' END
		FROM (SELECT d.id, NOW() AT TIME ZONE 'Europe/Kyiv' AS now FROM transport_listing_departures d WHERE d.listing_id = $1) x
		WHERE s.departure_id = x.id`, id)
	e.exec(`UPDATE transport_listing_departures SET depart_on = ((NOW() AT TIME ZONE 'Europe/Kyiv') - INTERVAL '30 hours')::date WHERE listing_id = $1`, id)
	var board string
	if err := e.db.QueryRow(t.Context(), `SELECT ((NOW() AT TIME ZONE 'Europe/Kyiv') + INTERVAL '2 hours')::date::text`).Scan(&board); err != nil {
		t.Fatal(err)
	}
	item := e.count(1, e.lviv, e.budapest, board, "").Items[0]
	_, token := e.author(2, "Олег", "Петренко")
	res := e.bookSegment(id, item, 1, token)
	e.want(res, 201, "pending")
	booking := decodeJSON[struct {
		ID int64 `json:"id"`
	}](t, res.body).ID
	e.one(board, `SELECT depart_on::text FROM transport_bookings WHERE id = $1`, booking)
	// Весь маршрут забронювати вже не можна: посадка в Києві минула.
	e.want(e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{"listing_id": id, "departure_id": item.DepartureID,
		"passenger_name": "Олег", "passenger_phone": "+380501112233"}, token), 400, "Немає доступних дат")
}

// Старий рейс: проміжна зупинка без часу шукається за датою виїзду з позначкою.
func TestTransportSegmentUnknownTime(t *testing.T) {
	e := newScheduleEnv(t)
	ride := e.ride(950, func(l *domain.TransportListing) {
		l.Stops = []domain.TransportStop{{CityID: e.kyiv, SortOrder: 1}, {CityID: e.lviv, SortOrder: 2}, {CityID: e.at, SortOrder: 3}}
		l.Departures = []domain.TransportDeparture{{DepartOn: e.date(0), ArriveOn: e.date(1)}}
	})
	item := e.count(1, e.lviv, e.at, e.date(0), "").Items[0]
	if !item.Segment.BoardTimeUnknown || item.Segment.BoardOn != e.date(0) || item.Segment.DurationMinutes != nil || item.Segment.Fare != nil {
		t.Fatalf("item = %+v", item)
	}
	e.count(0, e.lviv, e.at, e.date(1), "")
	e.count(0, e.lviv, e.at, e.date(0), "&depart_from=00:00")
	if first := e.count(1, e.kyiv, e.at, e.date(0), "").Items[0]; first.Segment.BoardTimeUnknown || first.Segment.Fare == nil {
		t.Fatalf("first stop = %+v", first)
	}
	_, token := e.author(2, "Олег", "Петренко")
	e.want(e.bookSegment(ride.ID, item, 1, token), 201, "pending")
}

// Місця рахуються на відрізках ділянки; бронювання зберігає зупинки, дати й ціну.
func TestTransportSegmentOccupancy(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	body["seats_total"] = 2
	id := e.create(body)
	_, token := e.author(2, "Олег", "Петренко")
	first := e.find(e.kyiv, e.lviv, e.date(0), "").Items[0]
	res := e.bookSegment(id, first, 2, token)
	e.want(res, 201, "pending")
	booking := decodeJSON[struct {
		ID int64 `json:"id"`
	}](t, res.body).ID

	e.count(0, e.kyiv, e.lviv, e.date(0), "")
	e.count(0, e.kyiv, e.at, e.date(0), "")
	middle := e.count(1, e.lviv, e.budapest, e.date(1), "&passengers=2").Items[0]
	e.count(0, e.lviv, e.budapest, e.date(1), "&passengers=3")
	e.want(e.bookSegment(id, first, 1, token), 400, "Недостатньо")
	e.want(e.bookSegment(id, middle, 2, token), 201, "pending")
	e.count(0, e.lviv, e.at, e.date(1), "")
	e.count(1, e.budapest, e.at, e.date(1), "")

	// Ціна в бронюванні не змінюється разом із тарифом.
	body["fares"].([]obj)[1]["amount"] = 999
	e.want(e.put(id, body), 200, "")
	res = e.app(http.MethodGet, fmt.Sprintf("/api/v1/account/transport/bookings/%d", booking), nil, token)
	b := decodeJSON[domain.TransportBooking](t, res.body)
	if b.PriceAmount != 700 || b.RouteLabel != "kyiv → lviv" || b.DepartOn != e.date(0) || b.BoardLocal != e.date(0)+"T21:30" ||
		b.AlightLocal != e.date(1)+"T07:00" || b.ToPlace != "Стрийський автовокзал" {
		t.Fatalf("booking = %s", res.body)
	}

	// Скасоване звільняє місця; повернути його можна, лише поки вони вільні.
	status := func(value string) smokeResp {
		return e.app(http.MethodPatch, fmt.Sprintf("/api/v1/account/transport/bookings/%d/status", booking), obj{"status": value}, e.token)
	}
	e.want(status("cancelled"), 200, "")
	e.want(status("confirmed"), 200, "")
	e.want(status("cancelled"), 200, "")
	e.want(e.bookSegment(id, first, 1, token), 201, "pending")
	e.want(status("confirmed"), 409, "BOOKING_SEATS")

	// Бронювання, чиєї зупинки вже немає (так могло статися до захисту бронювань у редакторі), займає весь маршрут.
	e.exec(`DELETE FROM transport_departure_stops s USING transport_listing_departures d
		WHERE d.id = s.departure_id AND d.listing_id = $1 AND s.city_id = $2`, id, e.lviv)
	e.count(0, e.budapest, e.at, e.date(1), "&passengers=2")
}

// Одночасні заявки не продають останнє місце двічі.
func TestTransportBookingLastSeatRace(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	body["seats_total"] = 1
	id := e.create(body)
	item := e.find(e.lviv, e.budapest, e.date(1), "").Items[0]
	user, _ := e.author(2, "Олег", "Петренко")
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = e.bookings.Create(t.Context(), domain.TransportBooking{
				ListingID: id, DepartureID: &item.DepartureID, UserID: user, ProviderID: e.provider, Seats: 1,
				Status: domain.TransportBookingPending, FromStopID: &item.Segment.FromStopID, ToStopID: &item.Segment.ToStopID,
			})
		})
	}
	wg.Wait()
	sold := 0
	for _, err := range errs {
		if err == nil {
			sold++
		} else if !strings.Contains(err.Error(), "free seats") {
			t.Fatal(err)
		}
	}
	if sold != 1 {
		t.Fatalf("sold %d times", sold)
	}
}

// Популярні напрямки й старий список беруть тариф ділянки, а не ціну всього рейсу.
func TestTransportSegmentPrices(t *testing.T) {
	e := newScheduleEnv(t)
	body := e.control()
	e.create(body)
	slug := func(id int64) string {
		var s string
		if err := e.db.QueryRow(t.Context(), `SELECT slug FROM cities WHERE id = $1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	pair := func(a, b int64) domain.TransportRoutePair {
		return domain.TransportRoutePair{From: slug(a), To: slug(b)}
	}
	got := e.popular(pair(e.kyiv, e.lviv), pair(e.lviv, e.budapest), pair(e.budapest, e.lviv))
	if len(got) != 2 || len(got[0].Prices) != 1 || got[0].Prices[0].Amount != 700 || len(got[1].Prices) != 0 {
		t.Fatalf("popular = %+v", got)
	}
	list := func(from, to int64) map[string]json.RawMessage {
		res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides?from_city_id=%d&to_city_id=%d", from, to), nil, "")
		items := decodeJSON[struct {
			Items []map[string]json.RawMessage `json:"items"`
		}](t, res.body).Items
		if len(items) != 1 {
			t.Fatalf("list = %s", res.body)
		}
		return items[0]
	}
	if r := list(e.lviv, e.budapest); string(r["price_amount"]) != "0" || r["segment"] == nil {
		t.Fatalf("segment price = %s, segment = %s", r["price_amount"], r["segment"])
	}
	if r := list(e.kyiv, e.at); string(r["price_amount"]) != "2500" || r["segment"] != nil {
		t.Fatalf("whole price = %s, segment = %s", r["price_amount"], r["segment"])
	}
}
