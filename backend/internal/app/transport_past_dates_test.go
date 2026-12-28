package app_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

type rideDates struct {
	ID         int64                       `json:"id"`
	Departures []domain.TransportDeparture `json:"departures"`
}

func (r rideDates) dates() []string {
	out := []string{}
	for _, d := range r.Departures {
		out = append(out, d.DepartOn)
	}
	return out
}

func TestTransportPastDates(t *testing.T) {
	e := newReviewEnv(t)
	dates := func(days ...string) func(*domain.TransportListing) {
		return func(l *domain.TransportListing) {
			l.Departures = nil
			for _, day := range days {
				l.Departures = append(l.Departures, domain.TransportDeparture{DepartOn: day})
			}
		}
	}
	ride := e.ride(950, dates(e.yesterday, e.today, e.tomorrow))
	e.exec(`UPDATE transport_listings SET seats_total = 3 WHERE id = $1`, ride.ID)
	past := e.ride(950, dates(e.yesterday))
	_, token := e.author(1, "Олег", "Петренко")
	book := func(l *domain.TransportListing, departure any) smokeResp {
		return e.app(http.MethodPost, "/api/v1/account/transport/bookings", map[string]any{
			"listing_id": l.ID, "departure_id": departure, "passenger_name": "Олег", "passenger_phone": "+380501112233",
		}, token)
	}

	// Дати впорядковані: вчора, сьогодні, завтра.
	e.want(book(ride, ride.Departures[0].ID), 400, "вже минула")
	e.want(book(ride, ride.Departures[1].ID), 201, "pending")
	e.want(book(ride, ride.Departures[2].ID), 201, "pending")
	e.want(book(past, past.Departures[0].ID), 400, "Немає доступних дат")
	e.want(book(past, nil), 400, "Немає доступних дат")
	e.want(book(ride, nil), 400, "Оберіть дату")
	e.want(book(ride, 0), 400, "Оберіть дату")

	public := func(id int64) []string {
		res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides/%d", id), nil, "")
		e.want(res, 200, "")
		return decodeJSON[rideDates](t, res.body).dates()
	}
	if got := public(ride.ID); !slices.Equal(got, []string{e.today, e.tomorrow}) {
		t.Fatalf("ride dates = %v", got)
	}
	if got := public(past.ID); len(got) != 0 {
		t.Fatalf("past ride dates = %v", got)
	}

	// Профіль: рейсу без майбутніх дат немає, у решти — лише актуальні дати.
	slug := fmt.Sprintf("past%d", e.provider)
	e.exec(`UPDATE carrier_profiles SET website_slug = $2 WHERE provider_id = $1`, e.provider, slug)
	res := e.app(http.MethodGet, "/api/v1/carriers/"+slug, nil, "")
	e.want(res, 200, "")
	profile := decodeJSON[struct {
		Rides []rideDates `json:"rides"`
	}](t, res.body)
	if len(profile.Rides) != 1 || profile.Rides[0].ID != ride.ID || !slices.Equal(profile.Rides[0].dates(), []string{e.today, e.tomorrow}) {
		t.Fatalf("profile rides = %+v", profile.Rides)
	}

	// Кабінет перевізника отримує рейси через ListByProvider: усі дати на місці.
	own, err := e.rides.ListByProvider(t.Context(), e.provider)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, l := range own {
		total += len(l.Departures)
	}
	if len(own) != 2 || total != 4 {
		t.Fatalf("own rides = %d, dates = %d", len(own), total)
	}
}

// Залишок місць рахується окремо для кожної дати; розпродана дата зникає.
func TestTransportSeatsPerDeparture(t *testing.T) {
	e := newReviewEnv(t)
	two := 2
	ride := e.ride(950, func(l *domain.TransportListing) {
		l.SeatsTotal = 3
		l.Departures = []domain.TransportDeparture{{DepartOn: e.today, SeatsLeft: &two}, {DepartOn: e.tomorrow}}
	})
	_, token := e.author(1, "Олег", "Петренко")
	book := func(departure int64, seats int) smokeResp {
		return e.app(http.MethodPost, "/api/v1/account/transport/bookings", map[string]any{
			"listing_id": ride.ID, "departure_id": departure, "seats": seats, "passenger_name": "Олег", "passenger_phone": "+380501112233",
		}, token)
	}
	want := func(dates ...string) {
		t.Helper()
		res := e.app(http.MethodGet, fmt.Sprintf("/api/v1/transport/rides/%d", ride.ID), nil, "")
		e.want(res, 200, "")
		for _, secret := range []string{"seats_left", "seats_available", "bookings_count"} {
			if strings.Contains(string(res.body), secret) {
				t.Fatalf("ride exposes %s: %s", secret, res.body)
			}
		}
		if got := decodeJSON[rideDates](t, res.body).dates(); !slices.Equal(got, dates) {
			t.Fatalf("dates = %v, want %v", got, dates)
		}
	}
	first, second := ride.Departures[0].ID, ride.Departures[1].ID
	want(e.today, e.tomorrow)
	e.want(book(second, 1), 201, "pending")
	want(e.today, e.tomorrow)
	e.want(book(first, 2), 201, "pending")
	want(e.tomorrow)
	e.want(book(first, 1), 400, "Недостатньо")
	e.want(book(second, 2), 201, "pending")
	want()
}
