package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type editorRide struct {
	ID           int64    `json:"id"`
	Status       string   `json:"status"`
	RejectReason string   `json:"reject_reason"`
	Revision     int      `json:"revision"`
	Upcoming     []string `json:"upcoming_dates"`
	DriverNames  string   `json:"driver_names"`
	Phone        string   `json:"phone"`
	VehicleBrand string   `json:"vehicle_brand"`
	SeatsTotal   int      `json:"seats_total"`
}

func (e *scheduleEnv) editor(id int64) editorRide {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/account/transport/rides", nil, e.token)
	e.want(res, 200, "")
	for _, r := range decodeJSON[struct {
		Items []editorRide `json:"items"`
	}](e.t, res.body).Items {
		if r.ID == id {
			return r
		}
	}
	e.t.Fatalf("ride %d not found", id)
	return editorRide{}
}

func (e *scheduleEnv) wantStatus(id int64, status string) editorRide {
	e.t.Helper()
	r := e.editor(id)
	if r.Status != status {
		e.t.Fatalf("status = %q, want %q (%+v)", r.Status, status, r)
	}
	return r
}

func (e *scheduleEnv) act(id int64, action string) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPost, fmt.Sprintf("/api/v1/account/transport/rides/%d/%s", id, action), nil, e.token)
}

func (e *scheduleEnv) moderate(id int64, action string, body obj) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPost, fmt.Sprintf("/api/v1/moderator/transport/rides/%d/%s", id, action), body, e.mod)
}

func (e *scheduleEnv) found() bool {
	e.t.Helper()
	res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/search?from_city_id=%d&to_city_id=%d&date=%s", e.lviv, e.budapest, e.date(1)), nil, "")
	e.want(res, 200, "")
	return !strings.Contains(string(res.body), `"total":0`)
}

// editorBody — те, що надсилає новий редактор: без контактів, марки й водіїв.
func (e *scheduleEnv) editorBody() obj {
	b := e.control()
	for _, k := range []string{"driver_names", "vehicle_brand", "phone", "status"} {
		delete(b, k)
	}
	return b
}

func TestTransportEditorLifecycle(t *testing.T) {
	e := newScheduleEnv(t)

	// Неповну чернетку збережено, надіслати її не можна.
	draft := obj{"status": "draft", "stops": []obj{{"city_id": e.kyiv, "sort_order": 1, "boarding": true}}, "departures": []obj{}}
	id := e.submit(draft)
	e.wantStatus(id, "draft")
	draft["status"] = "pending"
	res := e.put(id, draft)
	for _, field := range []string{"vehicle_id", "drivers_count", "trip_type", "takes_parcels", "stops", "stops.1.place", "stops.1.time", "departures"} {
		e.want(res, 400, `"field":"`+field+`"`)
	}
	e.wantStatus(id, "draft")

	// Чернетка з помилкою в часі зберігається, але на модерацію не йде: помилка вказує на зупинку.
	body := e.editorBody()
	stops := body["stops"].([]obj)
	stops[2]["arrive_time"] = "05:00"
	body["status"] = "draft"
	e.want(e.put(id, body), 200, "draft")
	body["status"] = "pending"
	e.want(e.put(id, body), 400, `"field":"stops.3.time"`)
	stops[2]["arrive_time"] = "17:00"
	e.want(e.put(id, body), 200, "pending")
	r := e.wantStatus(id, "pending")
	if r.VehicleBrand != "MAN Test" || len(r.Upcoming) != 2 {
		t.Fatalf("ride = %+v", r)
	}
	if e.found() {
		t.Fatal("pending ride is in search")
	}

	// Модератор повертає рейс лише з причиною; перевізник бачить її, доки не надішле рейс знову.
	e.want(e.moderate(id, "reject", obj{}), 400, "причину")
	e.want(e.moderate(id, "reject", obj{"reason": "Уточніть місце посадки"}), 200, "needs_changes")
	body["status"] = "draft"
	e.want(e.put(id, body), 200, "needs_changes")
	if r = e.wantStatus(id, "needs_changes"); r.RejectReason != "Уточніть місце посадки" {
		t.Fatalf("ride = %+v", r)
	}
	body["status"] = "pending"
	e.want(e.put(id, body), 200, "pending")
	if r = e.wantStatus(id, "pending"); r.RejectReason != "" {
		t.Fatalf("ride = %+v", r)
	}

	// Схвалюють лише ту версію, яку бачили.
	e.want(e.app(http.MethodGet, "/api/v1/moderator/transport/rides", nil, e.mod), 200, "Стрийський автовокзал")
	e.want(e.put(id, body), 200, "pending")
	e.want(e.moderate(id, "approve", obj{"revision": r.Revision}), 409, "RIDE_CHANGED")
	e.want(e.moderate(id, "approve", obj{"revision": r.Revision + 1}), 200, "published")
	e.want(e.moderate(id, "approve", obj{"revision": r.Revision + 1}), 409, "RIDE_STATUS")
	if !e.found() {
		t.Fatal("published ride is not in search")
	}

	// Тариф і час змінюються одразу, місце посадки — через модерацію.
	body["fares"] = []obj{{"from_order": 2, "to_order": 3, "amount": 900, "currency": "UAH", "unit": "seat"}}
	stops[1]["depart_time"] = "07:15"
	e.want(e.put(id, body), 200, "published")
	e.one("2-3:900.00", departureFaresSQL, id, e.date(0))
	body["status"] = "draft"
	e.want(e.put(id, body), 409, "RIDE_STATUS")
	body["status"] = "pending"
	stops[1]["place"] = "Головний вокзал"
	e.want(e.put(id, body), 200, "pending")
	if e.found() {
		t.Fatal("changed ride is in search")
	}

	e.want(e.act(id, "unpublish"), 200, "draft")
	e.want(e.act(id, "unpublish"), 409, "RIDE_STATUS")
	e.want(e.act(id, "cancel"), 200, "cancelled")
	e.want(e.act(id, "cancel"), 409, "RIDE_STATUS")
	e.want(e.moderate(id, "approve", obj{"revision": 1}), 409, "")

	// Чужий рейс недоступний.
	stranger, token := e.author(2, "Чужий", "Перевізник")
	e.id(`INSERT INTO providers (user_id, website_slug, display_name) VALUES ($1, $2, 'Інший') RETURNING id`, stranger, fmt.Sprintf("other%d", e.provider))
	for _, action := range []string{"unpublish", "cancel"} {
		e.want(e.app(http.MethodPost, fmt.Sprintf("/api/v1/account/transport/rides/%d/%s", id, action), nil, token), 404, "")
	}
	e.want(e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/transport/rides/%d", id), body, token), 404, "")
}

// Старий опублікований рейс: новий редактор не стирає полів, яких не показує, і не вимагає пʼяти контактів.
func TestTransportEditorOldRide(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())
	e.exec(`UPDATE transport_listings SET description = 'Опис' WHERE id = $1`, id)
	e.exec(`UPDATE carrier_profiles SET viber = '' WHERE provider_id = $1`, e.provider)

	body := e.editorBody()
	body["vehicle_id"] = nil
	e.want(e.put(id, body), 400, `"field":"vehicle_id"`)
	body["vehicle_id"] = e.car
	e.want(e.put(id, body), 200, "published")
	if r := e.editor(id); r.DriverNames != "Тест" || r.Phone != "+380501112233" || r.SeatsTotal != 49 {
		t.Fatalf("ride = %+v", r)
	}
	e.one("Опис", `SELECT description FROM transport_listings WHERE id = $1`, id)
	e.want(e.app(http.MethodPost, "/api/v1/account/transport/rides", body, e.token), 400, `"field":"contacts"`)
	body["status"] = "draft"
	e.wantStatus(e.submit(body), "draft")

	// Без модерації надісланий рейс публікується одразу.
	e.exec(`UPDATE carrier_profiles SET viber = '+380501112233' WHERE provider_id = $1`, e.provider)
	e.exec(`INSERT INTO site_settings (key, value) VALUES ('moderation_enabled', 'false') ON CONFLICT (key) DO UPDATE SET value = 'false'`)
	t.Cleanup(func() { e.exec(`UPDATE site_settings SET value = 'true' WHERE key = 'moderation_enabled'`) })
	body["status"] = "pending"
	e.wantStatus(e.submit(body), "published")
	body["extra_info"] = "Новий текст"
	e.want(e.put(id, body), 200, "published")
}

func TestTransportEditorProtectsBookings(t *testing.T) {
	e := newScheduleEnv(t)
	id := e.create(e.control())
	_, passenger := e.author(3, "Олег", "Пасажир")
	stop := func(city int64) int64 {
		return e.id(`SELECT s.id FROM transport_departure_stops s JOIN transport_listing_departures d ON d.id = s.departure_id
			WHERE d.listing_id = $1 AND d.depart_on = $2::date AND s.city_id = $3`, id, e.date(0), city)
	}
	departure := e.id(`SELECT id FROM transport_listing_departures WHERE listing_id = $1 AND depart_on = $2::date`, id, e.date(0))
	e.want(e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{"listing_id": id, "departure_id": departure, "seats": 5,
		"from_stop_id": stop(e.lviv), "to_stop_id": stop(e.budapest), "passenger_name": "Олег", "passenger_phone": "+380501112233"}, passenger), 201, "")
	small := e.id(`INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats)
		VALUES ($1, 'VW', 'Caddy', 2020, 'car', 4) RETURNING id`, e.provider)

	for name, change := range map[string]func(obj){
		"boarding": func(b obj) { b["fares"] = []obj{}; b["stops"].([]obj)[1]["boarding"] = false },
		"stop": func(b obj) {
			b["fares"] = []obj{}
			b["stops"] = append(b["stops"].([]obj)[:1], b["stops"].([]obj)[2:]...)
		},
	} {
		body := e.editorBody()
		change(body)
		if res := e.put(id, body); res.code != 409 || !strings.Contains(string(res.body), "RIDE_HAS_BOOKINGS") || !strings.Contains(string(res.body), e.date(0)) {
			t.Errorf("%s: %d %s", name, res.code, res.body)
		}
	}
	body := e.editorBody()
	body["vehicle_id"] = small
	e.want(e.put(id, body), 409, "VEHICLE_CAPACITY")
	// Прибрати заброньовану дату чи скасувати рейс можна лише з підтвердженням.
	body = e.editorBody()
	body["departures"] = []obj{{"depart_on": e.date(3)}}
	e.want(e.put(id, body), 409, `"cancelled":[{"date":"`+e.date(0)+`","bookings":1}]`)
	e.want(e.act(id, "cancel"), 409, "RIDE_BOOKINGS_CONFIRM")
	path := fmt.Sprintf("/api/v1/account/transport/rides/%d", id)
	e.want(e.app(http.MethodDelete, path, nil, e.token), 409, "RIDE_HAS_BOOKINGS")

	// Незаброньовану дату прибрати можна; правка без втрати бронювання теж проходить.
	body = e.editorBody()
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(5)}}
	e.want(e.put(id, body), 200, "published")
	e.one("1", `SELECT COUNT(*)::text FROM transport_bookings WHERE listing_id = $1 AND departure_id = $2 AND from_stop_id IS NOT NULL`, id, departure)

	e.exec(`UPDATE transport_bookings SET status = 'cancelled' WHERE listing_id = $1`, id)
	e.want(e.act(id, "cancel"), 200, "cancelled")
	e.want(e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{"listing_id": id, "departure_id": departure,
		"passenger_name": "Олег", "passenger_phone": "+380501112233"}, passenger), 404, "")
	e.want(e.app(http.MethodDelete, path, nil, e.token), 200, "deleted")
}
