package app_test

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

// catalog повертає умови рейсів тестового перевізника з каталогу.
func (e *departuresEnv) catalog() []domain.TransportCatalogTrip {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/carriers?limit=100", nil, "")
	e.want(res, 200, "")
	for _, secret := range []string{"seats_left", "seats_available", "+380"} {
		if strings.Contains(string(res.body), secret) {
			e.t.Fatalf("catalog exposes %s: %s", secret, res.body)
		}
	}
	for _, c := range decodeJSON[struct {
		Items []struct {
			ProviderID int64                         `json:"provider_id"`
			Trips      []domain.TransportCatalogTrip `json:"trips"`
		} `json:"items"`
	}](e.t, res.body).Items {
		if c.ProviderID == e.provider {
			return c.Trips
		}
	}
	e.t.Fatalf("carrier is not in catalog: %s", res.body)
	return nil
}

// summary — «день:тип:посилки:текст» кожного набору умов.
func (e *departuresEnv) summary(trips []domain.TransportCatalogTrip) []string {
	out := []string{}
	for _, t := range trips {
		day := slices.IndexFunc([]int{0, 1, 2, 3, 4, 5, 6, 7, 8}, func(n int) bool { return e.date(n) == t.DepartOn })
		kind, parcels := "?", "?"
		if t.TripType != nil {
			kind = *t.TripType
		}
		if t.TakesParcels != nil {
			parcels = strconv.FormatBool(*t.TakesParcels)
		}
		out = append(out, fmt.Sprintf("%d:%s:%s:%s", day, kind, parcels, t.ExtraInfo))
	}
	return out
}

func TestTransportCarrierCatalogConditions(t *testing.T) {
	e := newDeparturesEnv(t)
	want := func(expected ...string) {
		t.Helper()
		if got := e.summary(e.catalog()); !slices.Equal(got, expected) {
			t.Fatalf("trips = %q, want %q", got, expected)
		}
	}
	set := func(day int, tripType string, parcels bool, info string) {
		t.Helper()
		e.want(e.change(e.date(day), "", false, func(_ domain.TransportDepartureDetails, b obj) {
			b["trip_type"], b["takes_parcels"], b["extra_info"] = tripType, parcels, info
		}), 200, "")
		// Новий текст повертає рейс на модерацію; схвалюємо.
		e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, e.id)
	}

	// Однакові умови трьох дат — один рядок із найближчою датою.
	want("0:occasional:false:Багаж\nдо 20 кг")
	first := e.catalog()[0]
	if first.RideID != e.id || first.From.Name != "kyiv" || first.To.Name != "wien" {
		t.Fatalf("trip = %+v", first)
	}

	// Зміна одного виїзду не чіпає інших; усі чотири сочетання видно окремо, за датою.
	e.want(e.app(http.MethodPost, e.path("/departures"), obj{"dates": []string{e.date(8)}}, e.token), 200, `"added":1`)
	set(3, "occasional", true, "Посилки")
	set(7, "regular", false, "")
	set(8, "regular", true, "")
	want("0:occasional:false:Багаж\nдо 20 кг", "3:occasional:true:Посилки", "7:regular:false:", "8:regular:true:")

	// Старий рейс без відповідей: значення лишаються невизначеними.
	e.exec(`UPDATE transport_listing_departures SET trip_type = NULL, takes_parcels = NULL, extra_info = '' WHERE listing_id = $1 AND depart_on = $2::date`, e.id, e.date(8))
	want("0:occasional:false:Багаж\nдо 20 кг", "3:occasional:true:Посилки", "7:regular:false:", "8:?:?:")

	// Заповнений виїзд лишається в каталозі, скасований — ні.
	e.exec(`UPDATE transport_listing_departures SET seats_left = 0 WHERE listing_id = $1 AND depart_on = $2::date`, e.id, e.date(0))
	e.want(e.cancel(e.date(3), "", false), 200, "")
	want("0:occasional:false:Багаж\nдо 20 кг", "7:regular:false:", "8:?:?:")

	// Посилання з каталогу відкриває саме цей виїзд, навіть без вільних місць.
	trip := e.catalog()[0]
	res := e.trip(e.id, fmt.Sprintf("?departure_id=%d", trip.DepartureID))
	e.want(res, 200, `"depart_on":"`+trip.DepartOn+`"`)

	// Чернетка, модерація й минулі виїзди в каталог не потрапляють.
	for _, status := range []string{domain.TransportListingDraft, domain.TransportListingPending} {
		e.exec(`UPDATE transport_listings SET status = $2 WHERE id = $1`, e.id, status)
		want()
	}
	e.exec(`UPDATE transport_listings SET status = 'published' WHERE id = $1`, e.id)
	past := e.create(e.editorBody())
	e.exec(`UPDATE transport_listing_departures SET depart_on = depart_on - 400 WHERE listing_id = $1`, past)
	e.exec(`UPDATE transport_departure_stops s SET depart_local = depart_local - INTERVAL '400 days', arrive_local = arrive_local - INTERVAL '400 days'
		FROM transport_listing_departures d WHERE d.id = s.departure_id AND d.listing_id = $1`, past)
	for _, t2 := range e.catalog() {
		if t2.RideID == past {
			t.Fatalf("past ride in catalog: %+v", t2)
		}
	}
}
