package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

// rideEnv — власні міста й перевізник, тому наявні в БД рейси на результат не впливають.
type rideEnv struct {
	t                *testing.T
	db               *pgxpool.Pool
	rides            *postgres.TransportRepo
	bookings         *postgres.TransportBookingRepo
	user, provider   int64
	cityA, cityB     int64
	pairAB, pairBA   domain.TransportRoutePair
	today, yesterday string
	tomorrow         string
}

func newRideEnv(t *testing.T) *rideEnv {
	t.Helper()
	cfg := testConfig()
	newTestAppWithConfig(t, cfg) // пропускає тест, якщо БД недоступна
	ctx := context.Background()
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	repoDB := &postgres.DB{Pool: db}
	e := &rideEnv{t: t, db: db, rides: postgres.NewTransportRepo(repoDB), bookings: postgres.NewTransportBookingRepo(repoDB)}
	tag := fmt.Sprintf("ride%d", time.Now().UnixNano())

	var country int64
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM users WHERE id = $1`, e.user)
		_, _ = db.Exec(ctx, `DELETE FROM countries WHERE id = $1`, country)
		db.Close()
	})
	country = e.id(`INSERT INTO countries (slug, name) VALUES ($1, 'Тест') RETURNING id`, tag)
	region := e.id(`INSERT INTO regions (country_id, slug, name) VALUES ($1, $2, 'Тест') RETURNING id`, country, tag)
	// Пояс явно: без нього місто живе за UTC, і в перші години київської доби
	// «вчорашній» рейс о 23:59 ще не відправився.
	city := `INSERT INTO cities (country_id, region_id, slug, name, timezone) VALUES ($1, $2, $3, $4, 'Europe/Kyiv') RETURNING id`
	e.cityA = e.id(city, country, region, tag+"-a", "Місто А")
	e.cityB = e.id(city, country, region, tag+"-b", "Місто Б")
	e.pairAB = domain.TransportRoutePair{From: tag + "-a", To: tag + "-b"}
	e.pairBA = domain.TransportRoutePair{From: tag + "-b", To: tag + "-a"}
	e.user = e.id(`INSERT INTO users (login, email, password_hash) VALUES ($1, $2, 'x') RETURNING id`, tag, tag+"@example.com")
	e.provider = e.id(`INSERT INTO providers (user_id, website_slug, display_name) VALUES ($1, $2, 'Тест') RETURNING id`, e.user, tag)

	if err := db.QueryRow(ctx, `
		SELECT d::text, (d - 1)::text, (d + 1)::text
		FROM (SELECT (NOW() AT TIME ZONE 'Europe/Kyiv')::date AS d) x`).Scan(&e.today, &e.yesterday, &e.tomorrow); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *rideEnv) id(q string, args ...any) int64 {
	e.t.Helper()
	var id int64
	if err := e.db.QueryRow(context.Background(), q, args...).Scan(&id); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return id
}

// ride публікує рейс А → Б на 1 місце; change може змінити будь-що до збереження.
func (e *rideEnv) ride(price float64, change func(*domain.TransportListing)) *domain.TransportListing {
	e.t.Helper()
	l := &domain.TransportListing{
		ProviderID: e.provider, Kind: domain.TransportKindRegular, DriverNames: "Тест", VehicleBrand: "Тест",
		PriceAmount: price, PriceCurrency: "UAH", SeatsTotal: 1,
		DepartTime: "23:59", // сьогоднішня посадка ще попереду
		Status:     domain.TransportListingPublished,
		Stops:      []domain.TransportStop{{CityID: e.cityA, SortOrder: 1}, {CityID: e.cityB, SortOrder: 2}},
		Departures: []domain.TransportDeparture{{DepartOn: e.tomorrow}},
	}
	if change != nil {
		change(l)
	}
	id, err := e.rides.Create(context.Background(), l)
	if err != nil {
		e.t.Fatal(err)
	}
	return e.get(id)
}

func (e *rideEnv) get(id int64) *domain.TransportListing {
	e.t.Helper()
	l, err := e.rides.GetByID(context.Background(), id)
	if err != nil || l == nil {
		e.t.Fatalf("get ride %d: %v", id, err)
	}
	return l
}

func (e *rideEnv) book(l *domain.TransportListing, status string) int64 {
	e.t.Helper()
	id, err := e.bookings.Create(context.Background(), domain.TransportBooking{
		ListingID: l.ID, DepartureID: &l.Departures[0].ID, UserID: e.user, ProviderID: e.provider, Seats: 1, Status: status,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *rideEnv) popular(pairs ...domain.TransportRoutePair) []domain.TransportPopularRoute {
	e.t.Helper()
	items, err := e.rides.PopularRoutes(context.Background(), pairs)
	if err != nil {
		e.t.Fatal(err)
	}
	return items
}

func (e *rideEnv) wantPrices(want ...domain.TransportRoutePrice) {
	e.t.Helper()
	items := e.popular(e.pairAB)
	if len(items) != 1 {
		e.t.Fatalf("got %d routes, want 1", len(items))
	}
	if want == nil {
		want = []domain.TransportRoutePrice{}
	}
	if !reflect.DeepEqual(items[0].Prices, want) {
		e.t.Fatalf("prices = %+v, want %+v", items[0].Prices, want)
	}
}

func (e *rideEnv) search(p postgres.TransportSearchParams) []domain.TransportListing {
	e.t.Helper()
	p.FromCityID, p.ToCityID = e.cityA, e.cityB
	items, total, err := e.rides.Search(context.Background(), p)
	if err != nil {
		e.t.Fatal(err)
	}
	if total != len(items) {
		e.t.Fatalf("total = %d, items = %d", total, len(items))
	}
	return items
}

func uah(amount float64) domain.TransportRoutePrice {
	return domain.TransportRoutePrice{Amount: amount, Currency: "UAH", Unit: domain.TransportPriceUnitSeat}
}

// Сценарій приймання з ТЗ: 950 і 1200 грн → 950; після продажу останнього місця → 1200.
func TestTransportPopularRoutesMinPrice(t *testing.T) {
	e := newRideEnv(t)
	cheap := e.ride(950, nil)
	e.ride(1200, nil)
	e.wantPrices(uah(950))

	booking := e.book(cheap, domain.TransportBookingPending)
	e.wantPrices(uah(1200))
	if got := e.search(postgres.TransportSearchParams{}); len(got) != 1 || got[0].PriceAmount != 1200 {
		t.Fatalf("search shows a sold out ride: %+v", got)
	}

	// Редагування рейсу не повинно «звільнити» продане місце.
	cheap.PriceAmount = 900
	if err := e.rides.Update(context.Background(), cheap); err != nil {
		t.Fatal(err)
	}
	if after := e.get(cheap.ID); after.Departures[0].ID != cheap.Departures[0].ID {
		t.Fatal("departure id changed after update")
	}
	e.wantPrices(uah(1200))

	// Скасоване бронювання повертає рейс — уже з новою ціною.
	if err := e.bookings.SetStatus(context.Background(), booking, e.provider, domain.TransportBookingCancelled); err != nil {
		t.Fatal(err)
	}
	e.wantPrices(uah(900))
}

func TestTransportPopularRoutesAvailability(t *testing.T) {
	e := newRideEnv(t)
	zero := 0
	e.ride(100, func(l *domain.TransportListing) { l.Departures = []domain.TransportDeparture{{DepartOn: e.yesterday}} })
	e.ride(100, func(l *domain.TransportListing) { l.Departures = nil })
	e.ride(100, func(l *domain.TransportListing) { l.Departures[0].SeatsLeft = &zero })
	e.ride(100, func(l *domain.TransportListing) { l.Status = domain.TransportListingNeedsChanges })
	if got := e.popular(e.pairAB, e.pairBA); len(got) != 0 {
		t.Fatalf("unavailable rides are listed: %+v", got)
	}
	if got := e.search(postgres.TransportSearchParams{}); len(got) != 0 {
		t.Fatalf("search shows unavailable rides: %+v", got)
	}

	// Рейс без ціни: напрямок є, ціни немає.
	e.ride(0, func(l *domain.TransportListing) {
		l.Departures = []domain.TransportDeparture{{DepartOn: e.yesterday}, {DepartOn: e.today}, {DepartOn: e.tomorrow}}
	})
	e.wantPrices()

	// Зворотний напрямок окремий, порядок відповіді — порядок пар.
	e.ride(300, func(l *domain.TransportListing) {
		l.Stops = []domain.TransportStop{{CityID: e.cityB, SortOrder: 1}, {CityID: e.cityA, SortOrder: 2}}
	})
	got := e.popular(e.pairBA, e.pairAB)
	if len(got) != 2 || got[0].From.Slug != e.pairBA.From || got[1].From.Slug != e.pairAB.From || len(got[1].Prices) != 0 {
		t.Fatalf("directions are mixed: %+v", got)
	}

	// Пошук показує лише доступні дати, з урахуванням date_from.
	items := e.search(postgres.TransportSearchParams{})
	if len(items) != 1 || len(items[0].Departures) != 2 || items[0].Departures[0].DepartOn != e.today {
		t.Fatalf("search departures: %+v", items)
	}
	items = e.search(postgres.TransportSearchParams{DateFrom: e.tomorrow})
	if len(items) != 1 || len(items[0].Departures) != 1 || items[0].Departures[0].DepartOn != e.tomorrow {
		t.Fatalf("search departures with date_from: %+v", items)
	}
}

func TestTransportPopularRoutesCurrencyAndUnit(t *testing.T) {
	e := newRideEnv(t)
	e.ride(950, nil)
	e.ride(0, nil) // без ціни — на мінімум не впливає
	e.ride(30, func(l *domain.TransportListing) { l.PriceCurrency = "EUR" })
	van := e.ride(8000, func(l *domain.TransportListing) { l.PriceUnit = domain.TransportPriceUnitVehicle })
	e.wantPrices(
		domain.TransportRoutePrice{Amount: 30, Currency: "EUR", Unit: "seat"},
		uah(950),
		domain.TransportRoutePrice{Amount: 8000, Currency: "UAH", Unit: "vehicle"},
	)

	// Старий клієнт не надсилає price_unit: одиниця рейсу зберігається.
	van.PriceUnit = ""
	if err := e.rides.Update(context.Background(), van); err != nil {
		t.Fatal(err)
	}
	if got := e.get(van.ID).PriceUnit; got != domain.TransportPriceUnitVehicle {
		t.Fatalf("price_unit after update = %q", got)
	}
}

func TestTransportPopularRoutesEndpoint(t *testing.T) {
	a := newTestApp(t)
	resp := smokeRequest(t, a, http.MethodGet, "/api/v1/transport/popular-routes", nil, "", nil)
	if resp.code != http.StatusOK {
		t.Fatalf("status %d: %s", resp.code, resp.body)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(resp.body, &body); err != nil {
		t.Fatal(err)
	}
	var items []domain.TransportPopularRoute
	if err := json.Unmarshal(body["items"], &items); err != nil || items == nil || len(items) > 5 {
		t.Fatalf("items = %s, err = %v", body["items"], err)
	}
}
