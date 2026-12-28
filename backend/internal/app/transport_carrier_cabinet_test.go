package app_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var browserUA = http.Header{"User-Agent": {"Mozilla/5.0 (Macintosh)"}}

type cabinetVehicle struct {
	ID          int64    `json:"id"`
	Seats       int      `json:"seats"`
	PhotoURL    string   `json:"photo_url"`
	FutureDates []string `json:"future_dates"`
	Photos      []struct {
		StorageKey string `json:"storage_key"`
		IsPrimary  bool   `json:"is_primary"`
	} `json:"photos"`
}

type cabinet struct {
	Missing []string `json:"missing"`
	Profile struct {
		Phone            string `json:"phone"`
		Telegram         string `json:"telegram"`
		About            string `json:"about"`
		ExperienceMonths int    `json:"experience_months"`
	} `json:"profile"`
	Vehicles []cabinetVehicle `json:"vehicles"`
}

func (e *scheduleEnv) cabinet() cabinet {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/account/carrier", nil, e.token)
	e.want(res, 200, "")
	return decodeJSON[cabinet](e.t, res.body)
}

func (e *scheduleEnv) profile(body obj) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPut, "/api/v1/account/carrier/profile", body, e.token)
}

func (e *scheduleEnv) vehicle(body obj) int64 {
	e.t.Helper()
	res := e.app(http.MethodPost, "/api/v1/account/carrier/vehicles", body, e.token)
	e.want(res, 201, "")
	return decodeJSON[struct {
		ID int64 `json:"id"`
	}](e.t, res.body).ID
}

func TestCarrierProfileContacts(t *testing.T) {
	e := newScheduleEnv(t)
	e.exec(`UPDATE providers SET phone = '+10000000000' WHERE id = $1`, e.provider)
	e.exec(`UPDATE carrier_profiles SET phone='', email='', telegram='', whatsapp='', viber='', about='Про нас' WHERE provider_id = $1`, e.provider)

	e.want(e.app(http.MethodPost, "/api/v1/account/transport/rides", e.control(), e.token), 400, `"field":"contacts"`)
	e.want(e.profile(obj{"display_name": "West Line", "phone": "050 111"}), 400, "міжнародному")
	e.want(e.profile(obj{"experience_months": 12}), 400, "від 0 до 11")
	// Неповний профіль зберігається.
	e.want(e.profile(obj{"display_name": "West Line", "phone": "+38 (050) 111-22-33", "experience_months": 7}), 200, `"missing":["email"`)
	got := e.cabinet()
	if got.Profile.Phone != "+380501112233" || got.Profile.About != "Про нас" || got.Profile.ExperienceMonths != 7 || len(got.Missing) != 4 {
		t.Fatalf("cabinet = %+v", got)
	}
	e.want(e.profile(obj{"email": "a@west.line", "telegram": "https://t.me/west_line", "whatsapp": "+380501112233", "viber": "+380501112233"}),
		200, `"missing":[]`)
	if got := e.cabinet(); got.Profile.Telegram != "@west_line" || got.Profile.Phone != "+380501112233" {
		t.Fatalf("cabinet = %+v", got)
	}
	// Контакти послуг не змінюються.
	e.one("+10000000000", `SELECT phone FROM providers WHERE id = $1`, e.provider)

	ride := e.control()
	ride["telegram"] = "@driver_only"
	ride["phone"] = "+380990000000"
	id := e.create(ride)

	reveal := func(kind string, target int64, token string) smokeResp {
		return smokeRequestHeader(t, e.a, http.MethodPost, "/api/v1/contacts/reveal", obj{"type": kind, "id": target}, token, nil, browserUA)
	}
	for kind, target := range map[string]int64{"carrier": e.provider, "ride": id, "provider": e.provider} {
		res := reveal(kind, target, "")
		e.want(res, 401, "")
		if strings.Contains(string(res.body), "380501112233") {
			t.Fatalf("guest got contacts: %s", res.body)
		}
	}
	_, passenger := e.author(2, "Олег", "Петренко")
	res := reveal("ride", id, passenger)
	e.want(res, 200, "+380501112233")
	e.want(res, 200, "a@west.line")
	if res.hdr.Get("Cache-Control") != "no-store" || strings.Contains(string(res.body), "+380990000000") {
		t.Fatalf("ride contacts: %s %s", res.hdr.Get("Cache-Control"), res.body)
	}
	for _, path := range []string{fmt.Sprintf("/api/v1/transport/rides/%d", id), "/api/v1/carriers"} {
		if res := e.app(http.MethodGet, path, nil, ""); strings.Contains(string(res.body), "a@west.line") {
			t.Fatalf("%s shows contacts: %s", path, res.body)
		}
	}
}

func TestCarrierVehicles(t *testing.T) {
	media := t.TempDir()
	t.Setenv("MEDIA_STORAGE_PATH", media)
	e := newScheduleEnv(t)
	e.exec(`DELETE FROM carrier_vehicles WHERE id = $1`, e.car)
	first, second := strings.Repeat("a", 32)+".jpg", strings.Repeat("b", 32)+".jpg"
	if err := os.MkdirAll(filepath.Join(media, "public"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{first, second} {
		if err := os.WriteFile(filepath.Join(media, "public", key), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	car := func(model string, seats int) obj {
		return obj{"brand": "MAN", "model": model, "year": 2021, "seats": seats, "vehicle_type": "bus"}
	}
	for field, value := range map[string]any{"year": time.Now().Year() + 1, "seats": 0, "model": "", "vehicle_type": "boat",
		"photos": []string{strings.Repeat("c", 32) + ".jpg"}} {
		body := car("Coach", 49)
		body[field] = value
		e.want(e.app(http.MethodPost, "/api/v1/account/carrier/vehicles", body, e.token), 400, `"field":"`+field)
	}

	body := car("Coach", 49)
	body["photos"], body["cover"] = []string{first, second}, second
	old := e.vehicle(body)
	got := e.cabinet().Vehicles
	if len(got) != 1 || got[0].PhotoURL != second || len(got[0].Photos) != 2 || got[0].Photos[0].StorageKey != first || !got[0].Photos[1].IsPrimary {
		t.Fatalf("vehicles = %+v", got)
	}
	// Без поля photos галерея не змінюється.
	e.want(e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/carrier/vehicles/%d", old), car("Coach", 49), e.token), 200, "")
	if got := e.cabinet().Vehicles[0]; got.PhotoURL != second || len(got.Photos) != 2 {
		t.Fatalf("vehicle = %+v", got)
	}

	ride := e.control()
	ride["vehicle_id"] = old
	id := e.create(ride)
	// Минулий виїзд лишається зі старим авто.
	e.exec(`INSERT INTO transport_listing_departures (listing_id, depart_on, vehicle_id) VALUES ($1, $2, $3)`, id, e.yesterday, old)
	_, passenger := e.author(2, "Олег", "Петренко")
	departure := e.id(`SELECT id FROM transport_listing_departures WHERE listing_id = $1 AND depart_on = $2`, id, e.date(0))
	e.want(e.app(http.MethodPost, "/api/v1/account/transport/bookings", obj{
		"listing_id": id, "departure_id": departure, "seats": 5, "passenger_name": "Олег", "passenger_phone": "+380501112233",
	}, passenger), 201, "")
	if got := e.cabinet().Vehicles[0].FutureDates; len(got) != 2 {
		t.Fatalf("future dates = %v", got)
	}

	archive := func(vehicle, replacement int64) smokeResp {
		return e.app(http.MethodPost, fmt.Sprintf("/api/v1/account/carrier/vehicles/%d/archive", vehicle), obj{"replacement_id": replacement}, e.token)
	}
	small, big := e.vehicle(car("Small", 4)), e.vehicle(car("Big", 20))
	e.want(archive(old, 0), 409, "VEHICLE_IN_USE")
	e.want(e.app(http.MethodDelete, fmt.Sprintf("/api/v1/account/carrier/vehicles/%d", old), nil, e.token), 409, "VEHICLE_IN_USE")
	e.want(archive(old, small), 409, e.date(0))
	e.want(e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/carrier/vehicles/%d", old), car("Coach", 4), e.token), 409, "VEHICLE_CAPACITY")
	e.want(archive(old, old), 400, "заміни")
	e.want(archive(old, big), 200, "")
	e.one("20 MAN Big", `SELECT seats_total || ' ' || vehicle_brand FROM transport_listings WHERE id = $1`, id)
	e.one(fmt.Sprintf("%d:%d,%d,%d", big, old, big, big), `SELECT MAX(l.vehicle_id) || ':' || string_agg(d.vehicle_id::text, ',' ORDER BY d.depart_on)
		FROM transport_listing_departures d JOIN transport_listings l ON l.id = d.listing_id WHERE l.id = $1`, id)
	e.want(e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides/%d", id), nil, ""), 200, `"model":"Big"`)
	if got := e.cabinet().Vehicles; len(got) != 2 {
		t.Fatalf("vehicles = %+v", got)
	}
	e.want(archive(old, 0), 404, "")
	e.want(archive(small, 0), 200, "")

	// Чуже авто недоступне.
	stranger, _ := e.author(3, "Інший", "Перевізник") // провайдер видаляється разом з користувачем
	other := e.id(`INSERT INTO providers (user_id, website_slug, display_name) VALUES ($1, $2, 'Інший') RETURNING id`,
		stranger, fmt.Sprintf("other%d", e.provider))
	foreign := e.id(`INSERT INTO carrier_vehicles (provider_id, brand) VALUES ($1, 'VW') RETURNING id`, other)
	e.want(archive(foreign, 0), 404, "")
	e.want(archive(big, foreign), 400, "")
}
