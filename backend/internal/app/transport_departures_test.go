package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

type departuresEnv struct {
	*scheduleEnv
	id        int64
	passenger string
	user2     int64
}

func newDeparturesEnv(t *testing.T) *departuresEnv {
	e := &departuresEnv{scheduleEnv: newScheduleEnv(t)}
	body := e.editorBody()
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(7)}}
	e.id = e.create(body)
	e.user2, e.passenger = e.author(5, "Олег", "Пасажир")
	return e
}

func (e *departuresEnv) path(tail string) string {
	return fmt.Sprintf("/api/v1/account/transport/rides/%d%s", e.id, tail)
}

func (e *departuresEnv) list() map[string]domain.TransportDepartureDetails {
	e.t.Helper()
	res := e.app(http.MethodGet, e.path("/departures"), nil, e.token)
	e.want(res, 200, "")
	out := map[string]domain.TransportDepartureDetails{}
	for _, d := range decodeJSON[struct {
		Items []domain.TransportDepartureDetails `json:"items"`
	}](e.t, res.body).Items {
		out[d.DepartOn] = d
	}
	return out
}

// change надсилає виїзд таким, як він є, з правками.
func (e *departuresEnv) change(date, scope string, confirmed bool, edit func(d domain.TransportDepartureDetails, body obj)) smokeResp {
	e.t.Helper()
	d := e.list()[date]
	body := obj{"scope": scope, "confirm_bookings": confirmed, "trip_type": d.TripType, "takes_parcels": d.TakesParcels, "extra_info": d.ExtraInfo,
		"drivers_count": d.DriversCount, "vehicle_id": d.VehicleID, "stops": d.Stops, "fares": d.Fares}
	edit(d, body)
	return e.app(http.MethodPut, e.path(fmt.Sprintf("/departures/%d", d.ID)), body, e.token)
}

func (e *departuresEnv) cancel(date, scope string, confirmed bool) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPost, e.path(fmt.Sprintf("/departures/%d/cancel", e.list()[date].ID)), obj{"scope": scope, "confirm_bookings": confirmed}, e.token)
}

func (e *departuresEnv) book(date string, seats int) int64 {
	e.t.Helper()
	d := e.list()[date]
	res := e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{"listing_id": e.id, "departure_id": d.ID, "seats": seats,
		"from_stop_id": d.Stops[1].ID, "to_stop_id": d.Stops[2].ID, "passenger_name": "Олег", "passenger_phone": "+380501112233"}, e.passenger)
	e.want(res, 201, "")
	return decodeJSON[struct {
		ID int64 `json:"id"`
	}](e.t, res.body).ID
}

// board — час посадки у Львові за датами виїзду, крім скасованих.
func (e *departuresEnv) board(want string) {
	e.t.Helper()
	e.one(want, `SELECT string_agg((d.depart_on - $2::date) || ':' || to_char(s.depart_local, 'HH24:MI'), ' ' ORDER BY d.depart_on)
		FROM transport_listing_departures d JOIN transport_departure_stops s ON s.departure_id = d.id AND s.position = 2
		WHERE d.listing_id = $1 AND d.status = 'scheduled'`, e.id, e.date(0))
}

func (e *departuresEnv) notices(user int64, kind string) int {
	e.t.Helper()
	return int(e.id2(`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = $2`, user, kind))
}

func (e *departuresEnv) id2(q string, args ...any) int64 { return e.reviewEnv.id(q, args...) }

func TestTransportDeparturesDates(t *testing.T) {
	e := newDeparturesEnv(t)
	add := func(dates ...string) smokeResp {
		return e.app(http.MethodPost, e.path("/departures"), obj{"dates": dates}, e.token)
	}
	// Повторне додавання не створює дублів; нова дата отримує весь розклад і тарифи.
	e.want(add(e.date(0), e.date(3), e.date(3)), 200, `"added":0`)
	e.want(add(e.date(3), e.date(10), e.date(10)), 200, `"added":1`)
	e.board("0:07:00 3:07:00 7:07:00 10:07:00")
	e.one("1-2:700.00 1-4:2500.00 2-3:?", departureFaresSQL, e.id, e.date(10))
	e.want(add("2027-02-31"), 400, "формат")
	e.want(add(e.day.AddDate(2, 0, 0).Format("2006-01-02")), 400, "рік")
	e.want(add(), 400, "")

	// Скасування однієї дати не зачіпає інших; пошук її більше не показує.
	if !e.found() {
		t.Fatal("ride is not in search")
	}
	e.want(e.cancel(e.date(0), "", false), 200, e.date(0))
	if e.found() {
		t.Fatal("cancelled departure is in search")
	}
	e.want(e.cancel(e.date(0), "", false), 409, "DEPARTURE_CLOSED")
	e.board("3:07:00 7:07:00 10:07:00")

	// Збереження рейсу не повертає скасовану дату, доки перевізник не обере її знову.
	body := e.editorBody()
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(7)}, {"depart_on": e.date(10)}}
	e.want(e.put(e.id, body), 200, "published")
	e.board("3:07:00 7:07:00 10:07:00")
	e.want(add(e.date(0)), 200, `"added":1`)
	e.board("0:07:00 3:07:00 7:07:00 10:07:00")
	e.want(e.cancel(e.date(7), "following", false), 200, e.date(10))
	e.board("0:07:00 3:07:00")
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(7), "restore": true}}
	e.want(e.put(e.id, body), 200, "published")
	e.board("0:07:00 3:07:00 7:07:00")

	// Минулий виїзд не змінюється.
	e.exec(`UPDATE transport_listing_departures SET depart_on = depart_on - 60 WHERE listing_id = $1 AND depart_on = $2::date`, e.id, e.date(0))
	past := e.id2(`SELECT id FROM transport_listing_departures WHERE listing_id = $1 ORDER BY depart_on LIMIT 1`, e.id)
	e.want(e.app(http.MethodPost, e.path(fmt.Sprintf("/departures/%d/cancel", past)), obj{}, e.token), 409, "DEPARTURE_CLOSED")

	// Чужий рейс недоступний.
	for _, c := range [][2]string{{http.MethodGet, "/departures"}, {http.MethodPost, "/departures"}, {http.MethodPost, fmt.Sprintf("/departures/%d/cancel", past)}} {
		e.want(e.app(c[0], e.path(c[1]), obj{"dates": []string{e.date(20)}}, e.passenger), 404, "")
	}
	e.want(e.act(e.id, "cancel"), 200, "")
	e.want(add(e.date(20)), 409, "RIDE_STATUS")
}

func TestTransportDeparturesChange(t *testing.T) {
	e := newDeparturesEnv(t)
	at := func(s string) func(domain.TransportDepartureDetails, obj) {
		return func(d domain.TransportDepartureDetails, _ obj) { d.Stops[1].DepartTime = s }
	}
	small := e.id2(`INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats)
		VALUES ($1, 'VW', 'Caddy', 2020, 'car', 4) RETURNING id`, e.provider)

	// Лише цей виїзд: інші й шаблон лишаються; подальше збереження рейсу його не переписує.
	e.want(e.change(e.date(3), "", false, func(d domain.TransportDepartureDetails, b obj) {
		at("07:30")(d, b)
		b["vehicle_id"] = small
		b["fares"] = []obj{{"from_order": 2, "to_order": 3, "amount": 800, "currency": "UAH", "unit": "seat"}}
	}), 200, "published")
	e.board("0:07:00 3:07:30 7:07:00")
	e.one("2-3:800.00", departureFaresSQL, e.id, e.date(3))
	e.one("4", `SELECT seats_left::text FROM transport_listing_departures WHERE listing_id = $1 AND customized`, e.id)
	body := e.editorBody()
	body["departures"] = []obj{{"depart_on": e.date(0)}, {"depart_on": e.date(3)}, {"depart_on": e.date(7)}}
	body["stops"].([]obj)[1]["depart_time"] = "07:05"
	e.want(e.put(e.id, body), 200, "published")
	e.board("0:07:05 3:07:30 7:07:05")

	// Цей і наступні: раніший виїзд зберігає свої умови, нові дати отримують нові.
	e.want(e.change(e.date(3), "following", false, at("08:00")), 200, "published")
	e.board("0:07:05 3:08:00 7:08:00")
	e.want(e.app(http.MethodPost, e.path("/departures"), obj{"dates": []string{e.date(9)}}, e.token), 200, "")
	e.board("0:07:05 3:08:00 7:08:00 9:08:00")
	e.one("49 4 4 4", `SELECT string_agg(COALESCE(d.seats_left, l.seats_total)::text, ' ' ORDER BY d.depart_on)
		FROM transport_listing_departures d JOIN transport_listings l ON l.id = d.listing_id WHERE l.id = $1`, e.id)
	e.one("2-3:800.00", departureFaresSQL, e.id, e.date(9))
	e.one("1-2:700.00 1-4:2500.00 2-3:?", departureFaresSQL, e.id, e.date(0))

	// Перевірки: час, неповні дані, чужа зупинка й авто.
	e.want(e.change(e.date(3), "", false, at("23:00")), 400, `"field":"stops.3.time"`)
	e.want(e.change(e.date(3), "following", false, at("23:00")), 400, `"field":"stops.3.time"`)
	e.want(e.change(e.date(3), "", false, func(d domain.TransportDepartureDetails, _ obj) { d.Stops[0].Place = "" }), 400, `"field":"stops.1.place"`)
	e.want(e.change(e.date(3), "", false, func(d domain.TransportDepartureDetails, b obj) {
		b["stops"] = append(d.Stops[:1:1], d.Stops[2:]...)
		b["fares"] = []obj{}
	}), 400, "зупинки")
	e.want(e.change(e.date(3), "", false, func(_ domain.TransportDepartureDetails, b obj) { b["vehicle_id"] = 999999999 }), 400, "автомобіль")
	e.want(e.change(e.date(3), "all", false, at("08:00")), 400, "")

	// Серія без Будапешта: виїзд зі старим маршрутом можна змінити лише окремо.
	body["fares"] = []obj{}
	body["vehicle_id"] = small
	body["stops"] = append(body["stops"].([]obj)[:2:2], body["stops"].([]obj)[3])
	e.want(e.put(e.id, body), 200, "pending")
	e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, e.id)
	e.want(e.change(e.date(0), "following", false, at("07:20")), 409, "DEPARTURE_ROUTE")
	e.want(e.change(e.date(0), "", false, at("07:20")), 200, "published")

	// Новий текст одного виїзду йде на модерацію, і модератор його бачить.
	e.want(e.change(e.date(0), "", false, func(_ domain.TransportDepartureDetails, b obj) { b["extra_info"] = "Особливі умови" }), 200, "pending")
	e.want(e.app(http.MethodGet, "/api/v1/moderator/transport/rides", nil, e.mod), 200, "Особливі умови")
}

func TestTransportDeparturesNotifyPassengers(t *testing.T) {
	e := newDeparturesEnv(t)
	owner := e.id2(`SELECT user_id FROM providers WHERE id = $1`, e.provider)
	first, second := e.book(e.date(0), 2), e.book(e.date(3), 5)
	status := func(id int64, want string) {
		t.Helper()
		e.one(want, `SELECT status FROM transport_bookings WHERE id = $1`, id)
	}
	later := func(d domain.TransportDepartureDetails, _ obj) { d.Stops[1].DepartTime = "07:45" }

	// Без підтвердження нічого не змінюється.
	e.want(e.change(e.date(0), "", false, later), 409, `"changed":[{"date":"`+e.date(0)+`","bookings":1}]`)
	e.board("0:07:00 3:07:00 7:07:00")
	e.want(e.change(e.date(0), "", true, later), 200, "published")
	status(first, "pending")
	if n := e.notices(e.user2, domain.NoticeTransportBookingChanged); n != 1 {
		t.Fatalf("changed notices = %d", n)
	}
	e.one(e.date(1)+"T07:00 "+e.date(1)+"T07:45", `SELECT payload#>>'{changes,0,old}' || ' ' || (payload#>>'{changes,0,new}')
		FROM notifications WHERE user_id = $1 AND type = 'TRANSPORT_BOOKING_CHANGED'`, e.user2)

	// Зміна, що не стосується ділянки пасажира, його не турбує.
	e.want(e.change(e.date(3), "", false, func(d domain.TransportDepartureDetails, b obj) {
		d.Stops[3].ArriveTime = "21:00"
		b["fares"] = []obj{{"from_order": 2, "to_order": 3, "amount": 5000, "currency": "UAH", "unit": "seat"}}
	}), 200, "published")
	// Зупинку пасажира прибрати не можна навіть із підтвердженням.
	e.want(e.change(e.date(3), "", true, func(d domain.TransportDepartureDetails, b obj) { d.Stops[1].Boarding = false; b["fares"] = []obj{} }), 409, "RIDE_HAS_BOOKINGS")
	small := e.id2(`INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats)
		VALUES ($1, 'VW', 'Caddy', 2020, 'car', 4) RETURNING id`, e.provider)
	e.want(e.change(e.date(3), "", true, func(_ domain.TransportDepartureDetails, b obj) { b["vehicle_id"] = small }), 409, "VEHICLE_CAPACITY")

	// Знятий рейс зберігає бронювання.
	e.want(e.act(e.id, "unpublish"), 200, "draft")
	status(first, "pending")
	e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, e.id)

	e.want(e.cancel(e.date(3), "", false), 409, `"cancelled":[{"date":"`+e.date(3)+`","bookings":1}]`)
	e.want(e.cancel(e.date(3), "", true), 200, e.date(3))
	status(first, "pending")
	status(second, "cancelled")
	if e.notices(e.user2, domain.NoticeTransportBookingCancelled) != 1 || e.notices(owner, domain.NoticeTransportDeparturesCancelled) != 1 {
		t.Fatal("no cancellation notices")
	}
	e.want(e.app(http.MethodPatch, fmt.Sprintf("/api/v1/account/transport/bookings/%d/status", second), obj{"status": "confirmed"}, e.token), 409, "BOOKING_DEPARTURE_CANCELLED")

	// Заміна авто під час архівування теж стосується пасажира.
	bus := e.id2(`INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats)
		VALUES ($1, 'Setra', 'S', 2022, 'bus', 50) RETURNING id`, e.provider)
	e.want(e.app(http.MethodPost, fmt.Sprintf("/api/v1/account/carrier/vehicles/%d/archive", e.car), obj{"replacement_id": bus}, e.token), 200, "")
	e.one("MAN Test → Setra S", `SELECT payload#>>'{changes,0,old}' || ' → ' || (payload#>>'{changes,0,new}')
		FROM notifications WHERE user_id = $1 AND type = 'TRANSPORT_BOOKING_CHANGED' ORDER BY id DESC LIMIT 1`, e.user2)

	// Автобус із пасажиром уже в дорозі: виїзд і бронювання більше не змінюються.
	e.exec(`UPDATE transport_listing_departures SET depart_on = $2::date WHERE listing_id = $1 AND depart_on = $3::date`, e.id, e.today, e.date(0))
	e.exec(`UPDATE transport_departure_stops SET depart_local = NOW() AT TIME ZONE timezone - INTERVAL '1 minute' WHERE position = 1
		AND departure_id = (SELECT departure_id FROM transport_bookings WHERE id = $1)`, first)
	if d := e.list()[e.today]; !d.Departed {
		t.Fatalf("departure = %+v", d)
	}
	e.want(e.cancel(e.today, "following", true), 409, "DEPARTURE_CLOSED")

	// Увесь рейс.
	third := e.book(e.date(7), 1)
	res := e.app(http.MethodPost, e.path("/cancel"), obj{"confirm_bookings": true}, e.token)
	e.want(res, 200, "cancelled")
	status(first, "pending")
	status(third, "cancelled")
	e.one("1", `SELECT payload->>'bookings' FROM notifications WHERE user_id = $1 AND type = 'TRANSPORT_RIDE_CANCELLED'`, owner)
}

func TestTransportNoticeSettings(t *testing.T) {
	e := newDeparturesEnv(t)
	owner := e.id2(`SELECT user_id FROM providers WHERE id = $1`, e.provider)
	const path = "/api/v1/account/transport/notification-settings"
	mails := func(kind string) int64 {
		return e.id2(`SELECT COUNT(m.*) FROM notifications n LEFT JOIN transport_notification_mails m ON m.notification_id = n.id
			WHERE n.user_id = $1 AND n.type = $2`, owner, kind)
	}
	e.want(e.app(http.MethodGet, path, nil, e.token), 200, `"moderation_email":true`)
	e.want(e.moderate(e.id, "reject", obj{"reason": "Уточніть місце"}), 200, "needs_changes")
	if mails(domain.NoticeTransportRideNeedsChanges) != 1 {
		t.Fatal("moderation mail is not queued")
	}
	e.want(e.app(http.MethodPut, path, obj{"moderation_email": false}, e.token), 400, "")
	e.want(e.app(http.MethodPut, path, obj{"moderation_email": false, "cancellation_email": true}, e.token), 200, `"moderation_email":false`)
	e.exec(`UPDATE transport_listings SET status = 'pending' WHERE id = $1`, e.id)
	r := e.editor(e.id)
	e.want(e.moderate(e.id, "approve", obj{"revision": r.Revision}), 200, "published")
	if e.notices(owner, domain.NoticeTransportRidePublished) != 1 || mails(domain.NoticeTransportRidePublished) != 0 {
		t.Fatal("published notice must be on the site only")
	}
	e.want(e.app(http.MethodGet, "/api/v1/notifications", nil, e.token), 200, "Уточніть місце")

}

// Публічні списки беруть ціну, час і умови з найближчого виїзду, а не з шаблону рейсу.
func TestTransportListsUseNearestDeparture(t *testing.T) {
	e := newDeparturesEnv(t)
	slug := fmt.Sprintf("nearest%d", e.provider)
	e.exec(`UPDATE carrier_profiles SET website_slug = $2 WHERE provider_id = $1`, e.provider, slug)

	type card struct {
		ID           int64   `json:"id"`
		Price        float64 `json:"price_amount"`
		DepartTime   string  `json:"depart_time"`
		Next         int64   `json:"next_departure_id"`
		TripType     *string `json:"trip_type"`
		TakesParcels *bool   `json:"takes_parcels"`
	}
	check := func(price float64, depart, tripType string, parcels bool, next int64) {
		t.Helper()
		for _, path := range []string{
			"/api/v1/carriers/" + slug,
			fmt.Sprintf("/api/v1/transport/rides?from_city_id=%d", e.lviv),
			fmt.Sprintf("/api/v1/transport/rides?to_city_id=%d", e.budapest),
			fmt.Sprintf("/api/v1/transport/rides?from_city_id=%d&to_city_id=%d", e.kyiv, e.at),
		} {
			res := e.app(http.MethodGet, path, nil, "")
			e.want(res, 200, "")
			body := decodeJSON[struct {
				Rides []card `json:"rides"`
				Items []card `json:"items"`
			}](t, res.body)
			cards := append(body.Rides, body.Items...)
			if len(cards) != 1 || cards[0].ID != e.id {
				t.Fatalf("%s: cards = %+v", path, cards)
			}
			c := cards[0]
			if c.Price != price || !strings.HasPrefix(c.DepartTime, depart) || c.Next != next ||
				c.TripType == nil || *c.TripType != tripType || c.TakesParcels == nil || *c.TakesParcels != parcels {
				t.Fatalf("%s: card = %+v", path, c)
			}
		}
	}
	first, second := e.list()[e.date(0)].ID, e.list()[e.date(3)].ID
	check(2500, "21:30", "occasional", false, first)

	set := func(amount any) {
		t.Helper()
		e.want(e.change(e.date(0), "", false, func(d domain.TransportDepartureDetails, body obj) {
			d.Stops[0].DepartTime = "22:15"
			body["trip_type"], body["takes_parcels"] = "regular", true
			body["fares"] = []obj{{"from_order": 1, "to_order": 4, "amount": amount, "currency": "UAH", "unit": "seat"}}
		}), 200, "")
	}
	set(2100)
	check(2100, "22:15", "regular", true, first)
	set(nil) // «Уточнити ціну у перевізника», а не ціна шаблону
	check(0, "22:15", "regular", true, first)

	// Після скасування картка переходить на наступний виїзд.
	e.want(e.cancel(e.date(0), "", false), 200, "")
	check(2500, "21:30", "occasional", false, second)

	// Кабінет і далі показує шаблон.
	if r := e.mine(e.id); r.PriceAmount != 2500 {
		t.Fatalf("own ride = %+v", r)
	}
}
