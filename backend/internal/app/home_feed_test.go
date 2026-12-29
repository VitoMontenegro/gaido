package app_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/homepage"
)

const homeFeed = "/api/v1/home/feed"

type feedCard struct {
	ID              int64               `json:"id"`
	URL             string              `json:"url"`
	Title           string              `json:"title"`
	Name            string              `json:"name"`
	Specialization  string              `json:"specialization"`
	ImageURL        string              `json:"image_url"`
	Place           string              `json:"place"`
	DurationDays    int                 `json:"duration_days"`
	DurationMinutes int                 `json:"duration_minutes"`
	Price           *homepage.FeedPrice `json:"price"`
	Carrier         string              `json:"carrier"`
	VehicleType     string              `json:"vehicle_type"`
	VehicleLabel    string              `json:"vehicle_label"`
}

type feedView struct {
	Collections []struct {
		ID     string     `json:"id"`
		Source string     `json:"source"`
		Failed bool       `json:"failed"`
		Items  []feedCard `json:"items"`
	} `json:"collections"`
	Reviews *struct {
		Failed bool                  `json:"failed"`
		Items  []homepage.FeedReview `json:"items"`
	} `json:"reviews"`
}

// feedEnv: власна країна в кожному тесті, тому підбірки з фільтром країни бачать лише його записи.
type feedEnv struct {
	*rideEnv
	home    *homeEnv
	country string
	users   int
}

func newFeedEnv(t *testing.T) *feedEnv {
	t.Helper()
	ride := newRideEnv(t)
	e := &feedEnv{rideEnv: ride, home: newHomeEnv(t), country: strings.TrimSuffix(ride.pairAB.From, "-a")}
	e.configure(func(homepage.Content) {})
	return e
}

func (e *feedEnv) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(e.t.Context(), q, args...); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
}

// configure публікує головну: підбірки з країною тесту плюс зміни change.
func (e *feedEnv) configure(change func(homepage.Content)) {
	e.t.Helper()
	c := homepage.Default()
	for _, b := range c.Blocks {
		if d, ok := b.Data.(*homepage.Collection); ok {
			d.Country = e.country
		}
	}
	change(c)
	e.home.publish(e.home.save(e.home.draft().Revision, c).Revision)
}

func (e *feedEnv) feed() (feedView, string) {
	e.t.Helper()
	res := smokeRequest(e.t, e.home.a, http.MethodGet, homeFeed, nil, "", nil)
	if res.code != 200 {
		e.t.Fatalf("feed: %d %s", res.code, res.body)
	}
	return decodeJSON[feedView](e.t, res.body), string(res.body)
}

func (e *feedEnv) cards(id string) []feedCard {
	e.t.Helper()
	view, _ := e.feed()
	for _, c := range view.Collections {
		if c.ID == id {
			if c.Failed || c.Items == nil {
				e.t.Fatalf("%s: failed=%v items=%v", id, c.Failed, c.Items)
			}
			return c.Items
		}
	}
	e.t.Fatalf("no collection %s", id)
	return nil
}

func (e *feedEnv) want(step, id string, want ...int64) {
	e.t.Helper()
	got := []int64{}
	for _, c := range e.cards(id) {
		got = append(got, c.ID)
	}
	if !slices.Equal(got, want) && len(got)+len(want) > 0 {
		e.t.Errorf("%s: %s = %v, want %v", step, id, got, want)
	}
}

// newUser створює акаунт з імʼям; пошта і логін містять секрет, якого не має бути у відповіді.
func (e *feedEnv) newUser(first, last string) int64 {
	e.t.Helper()
	e.users++
	login := fmt.Sprintf("%s_secret%d", e.country, e.users)
	id := e.id(`INSERT INTO users (login, email, password_hash, first_name, last_name) VALUES ($1, $2, 'x', $3, $4) RETURNING id`,
		login, login+"@secret.test", first, last)
	e.t.Cleanup(func() { smokeExec(e.t, `DELETE FROM users WHERE id = $1`, id) })
	return id
}

func (e *feedEnv) guide() int64 {
	e.t.Helper()
	uid := e.newUser("Гід", "")
	return e.id(`INSERT INTO guide_profiles (user_id, website_slug, display_name, phone, status)
		VALUES ($1, 'g' || $1::bigint, 'Гід', '+380671112233', 'ACTIVE') RETURNING id`, uid)
}

func (e *feedEnv) excursion(guide int64, created string) int64 {
	e.t.Helper()
	e.users++
	return e.id(`INSERT INTO excursions (guide_id, city_id, title, slug, status, price_from, currency, duration_minutes, cover_image_url, created_at)
		VALUES ($1, $2, 'Екскурсія', $3, 'PUBLISHED', 200, 'EUR', 90, 'cover.jpg', $4::text::timestamptz) RETURNING id`,
		guide, e.cityA, fmt.Sprintf("%s-e%d", e.country, e.users), created)
}

func (e *feedEnv) organizer() int64 {
	e.t.Helper()
	return e.id(`INSERT INTO tour_organizers (user_id, name) VALUES ($1, 'Організатор') RETURNING id`, e.newUser("Організатор", ""))
}

func (e *feedEnv) tour(organizer int64, published string) int64 {
	e.t.Helper()
	e.users++
	id := e.id(`INSERT INTO tours (organizer_id, slug, status, title, duration_days, max_participants, cover_image_url, published_at)
		VALUES ($1, $2, 'PUBLISHED', 'Тур', 3, 10, 'tour.jpg', $3::text::timestamptz) RETURNING id`,
		organizer, fmt.Sprintf("%s-t%d", e.country, e.users), published)
	e.exec(`INSERT INTO tour_countries (tour_id, country_id, position) SELECT $1, id, 1 FROM countries WHERE slug = $2`, id, e.country)
	e.exec(`INSERT INTO tour_departures (tour_id, start_date, end_date, seats_available, status)
		VALUES ($1, CURRENT_DATE + 10, CURRENT_DATE + 13, 5, 'approved')`, id)
	return id
}

func (e *feedEnv) business(created string) int64 {
	e.t.Helper()
	id := e.id(`INSERT INTO providers (user_id, website_slug, display_name, status, primary_city_id, phone, email, avatar_url, created_at)
		VALUES ($1, 'b' || $1::bigint, 'Олена', 'verified', $2, '+4930111222', 'biz@secret.test', 'me.jpg', $3::text::timestamptz) RETURNING id`,
		e.newUser("Олена", ""), e.cityA, created)
	e.offering(id)
	return id
}

func (e *feedEnv) offering(provider int64) int64 {
	e.t.Helper()
	return e.id(`INSERT INTO service_offerings (provider_id, category_id, title, slug, status)
		SELECT $1, id, 'Послуга', 's' || (SELECT COUNT(*) FROM service_offerings), 'published' FROM service_categories WHERE is_active ORDER BY id LIMIT 1
		RETURNING id`, provider)
}

func (e *feedEnv) created(rideID int64, at string) {
	e.t.Helper()
	e.exec(`UPDATE transport_listings SET created_at = $2::text::timestamptz WHERE id = $1`, rideID, at)
}

const (
	day1 = "2025-01-01 10:00+00"
	day2 = "2025-01-02 10:00+00"
)

func TestHomeFeed_countsAndOrder(t *testing.T) {
	e := newFeedEnv(t)
	guide, organizer := e.guide(), e.organizer()
	for id, add := range map[string]func(string) int64{
		"excursions": func(at string) int64 { return e.excursion(guide, at) },
		"tours":      func(at string) int64 { return e.tour(organizer, at) },
		"routes": func(at string) int64 {
			ride := e.ride(10, nil).ID
			e.created(ride, at)
			return ride
		},
		"specialists": e.business,
	} {
		e.want("0 записів", id)
		first := add(day2)
		e.want("1 запис", id, first)
		second := add(day2)
		e.want("рівні дати — за id", id, second, first)
		older := add(day1)
		e.want("старіший додано останнім", id, second, first, older)
		add(day1)
		if got := len(e.cards(id)); got != 3 {
			t.Errorf("%s: %d cards, want limit 3", id, got)
		}
	}
	e.configure(func(c homepage.Content) {
		for _, b := range c.Blocks {
			if d, ok := b.Data.(*homepage.Collection); ok {
				d.Limit = 4
			}
		}
	})
	for _, id := range []string{"excursions", "tours", "routes", "specialists"} {
		if got := len(e.cards(id)); got != 4 {
			t.Errorf("%s: %d cards, want limit 4", id, got)
		}
	}
	e.configure(func(c homepage.Content) {
		for _, b := range c.Blocks {
			if d, ok := b.Data.(*homepage.Collection); ok {
				d.Country = "no-such-country"
			}
		}
	})
	for _, id := range []string{"excursions", "tours", "routes", "specialists"} {
		e.want("інша країна", id)
	}
}

func TestHomeFeed_cards(t *testing.T) {
	e := newFeedEnv(t)
	exc, tourID, biz := e.excursion(e.guide(), day1), e.tour(e.organizer(), day1), e.business(day1)
	vehicle := e.id(`INSERT INTO carrier_vehicles (provider_id, vehicle_type) VALUES ($1, 'minibus') RETURNING id`, e.provider)
	ride := e.ride(10, nil).ID
	e.exec(`UPDATE transport_listing_departures SET vehicle_id = $2 WHERE listing_id = $1`, ride, vehicle)
	slug := func(table string, id int64) (s string) {
		if err := e.db.QueryRow(t.Context(), `SELECT slug FROM `+table+` WHERE id = $1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	if c := e.cards("excursions")[0]; c.URL != "/svit/excursion/"+slug("excursions", exc) || c.Title != "Екскурсія" || c.ImageURL != "cover.jpg" ||
		c.Place != "Місто А, Тест" || c.DurationMinutes != 90 || c.Price == nil || *c.Price != (homepage.FeedPrice{Amount: 200, Currency: "EUR"}) {
		t.Errorf("excursion: %+v", c)
	}
	if c := e.cards("tours")[0]; c.URL != "/svit/tour/"+slug("tours", tourID) || c.Place != "Тест" || c.DurationDays != 3 || c.ImageURL != "tour.jpg" || c.Price != nil {
		t.Errorf("tour: %+v", c)
	}
	if c := e.cards("routes")[0]; c.URL != fmt.Sprintf("/vezu/rides/%d", ride) || c.Title != "Місто А → Місто Б" || c.Carrier != "Тест" ||
		c.VehicleType != "minibus" || c.VehicleLabel != "Мікроавтобус" {
		t.Errorf("route: %+v", c)
	}
	if c := e.cards("specialists")[0]; c.ID != biz || !strings.HasPrefix(c.URL, "/servis/provider/b") || c.Name != "Олена" ||
		c.Specialization == "" || c.Place != "Місто А, Тест" || c.ImageURL != "me.jpg" {
		t.Errorf("specialist: %+v", c)
	}
	if _, body := e.feed(); strings.Contains(body, "secret") || strings.Contains(body, "4930111222") || strings.Contains(body, "380671112233") {
		t.Errorf("contacts leaked: %s", body)
	}
}

// Кожен рядок ховає єдиний запис і повертає його назад.
func TestHomeFeed_hiddenRecords(t *testing.T) {
	e := newFeedEnv(t)
	guide, organizer := e.guide(), e.organizer()
	exc, tourID, biz, ride := e.excursion(guide, day1), e.tour(organizer, day1), e.business(day1), e.ride(10, nil).ID
	e.exec(`INSERT INTO carrier_profiles (provider_id, status) VALUES ($1, 'published')`, e.provider)
	const userGone = `UPDATE users SET deleted_at = NOW() WHERE id = (SELECT user_id FROM %s WHERE id = $1)`
	const userBack = `UPDATE users SET deleted_at = NULL WHERE id = (SELECT user_id FROM %s WHERE id = $1)`
	for _, c := range []struct {
		name, id   string
		record     int64
		hide, show string
		target     int64
	}{
		{"чернетка", "excursions", exc, `UPDATE excursions SET status = 'DRAFT' WHERE id = $1`, `UPDATE excursions SET status = 'PUBLISHED' WHERE id = $1`, exc},
		{"стала туром", "excursions", exc, `UPDATE excursions SET status = 'MOVED_TO_TOUR' WHERE id = $1`, `UPDATE excursions SET status = 'PUBLISHED' WHERE id = $1`, exc},
		{"гіда заблоковано", "excursions", exc, `UPDATE guide_profiles SET status = 'BLOCKED' WHERE id = $1`, `UPDATE guide_profiles SET status = 'ACTIVE' WHERE id = $1`, guide},
		{"на перевірці", "tours", tourID, `UPDATE tours SET status = 'PENDING' WHERE id = $1`, `UPDATE tours SET status = 'PUBLISHED' WHERE id = $1`, tourID},
		{"заїзди минули", "tours", tourID, `UPDATE tour_departures SET start_date = start_date - 100, end_date = end_date - 100 WHERE tour_id = $1`,
			`UPDATE tour_departures SET start_date = start_date + 100, end_date = end_date + 100 WHERE tour_id = $1`, tourID},
		{"організатора заблоковано", "tours", tourID, `UPDATE tour_organizers SET status = 'blocked' WHERE id = $1`, `UPDATE tour_organizers SET status = 'active' WHERE id = $1`, organizer},
		{"організатора видалено", "tours", tourID, fmt.Sprintf(userGone, "tour_organizers"), fmt.Sprintf(userBack, "tour_organizers"), organizer},
		{"чернетка", "routes", ride, `UPDATE transport_listings SET status = 'draft' WHERE id = $1`, `UPDATE transport_listings SET status = 'published' WHERE id = $1`, ride},
		{"виїзд скасовано", "routes", ride, `UPDATE transport_listing_departures SET status = 'cancelled' WHERE listing_id = $1`,
			`UPDATE transport_listing_departures SET status = 'scheduled' WHERE listing_id = $1`, ride},
		{"немає місць", "routes", ride, `UPDATE transport_listing_departures SET seats_left = 0 WHERE listing_id = $1`,
			`UPDATE transport_listing_departures SET seats_left = NULL WHERE listing_id = $1`, ride},
		{"перевізника призупинено", "routes", ride, `UPDATE carrier_profiles SET status = 'suspended' WHERE provider_id = $1`,
			`UPDATE carrier_profiles SET status = 'published' WHERE provider_id = $1`, e.provider},
		{"перевізника видалено", "routes", ride, fmt.Sprintf(userGone, "providers"), fmt.Sprintf(userBack, "providers"), e.provider},
		{"заблоковано", "specialists", biz, `UPDATE providers SET status = 'blocked' WHERE id = $1`, `UPDATE providers SET status = 'verified' WHERE id = $1`, biz},
		{"послугу приховано", "specialists", biz, `UPDATE service_offerings SET status = 'draft' WHERE provider_id = $1`,
			`UPDATE service_offerings SET status = 'published' WHERE provider_id = $1`, biz},
		{"акаунт видалено", "specialists", biz, fmt.Sprintf(userGone, "providers"), fmt.Sprintf(userBack, "providers"), biz},
	} {
		e.want("до: "+c.name, c.id, c.record)
		e.exec(c.hide, c.target)
		e.want(c.name, c.id)
		e.exec(c.show, c.target)
	}

	past := e.ride(10, func(l *domain.TransportListing) { l.Departures[0].DepartOn = e.yesterday })
	e.want("минулий рейс", "routes", ride)
	e.exec(`DELETE FROM transport_listings WHERE id = $1`, past.ID)
}

func TestHomeFeed_reviews(t *testing.T) {
	e := newFeedEnv(t)
	exc, tourID := e.excursion(e.guide(), day1), e.tour(e.organizer(), day1)
	biz := e.business(day1)
	offering := e.offering(biz)
	e.exec(`INSERT INTO carrier_profiles (provider_id, status) VALUES ($1, 'published')`, e.provider)
	setLimit := func(n int) {
		e.configure(func(c homepage.Content) {
			for _, b := range c.Blocks {
				if d, ok := b.Data.(*homepage.Reviews); ok {
					d.Limit = n
				}
			}
		})
	}
	// Дати в майбутньому: відгуки тесту завжди свіжіші за наявні в БД.
	at := func(day int) time.Time { return time.Date(2090, 1, day, 12, 0, 0, 0, time.UTC) }
	guideReview := func(column string, target, author int64, text, status string, day int) {
		e.exec(`INSERT INTO guide_reviews (`+column+`, author_id, rating, text, status, created_at) VALUES ($1, $2, 5, $3, $4, $5)`, target, author, text, status, at(day))
	}
	platformReview := func(kind string, target, author int64, text, status string, day int) {
		e.exec(`INSERT INTO platform_reviews (target_type, target_id, author_id, rating, body, status, created_at) VALUES ($1, $2, $3, 4, $4, $5, $6)`,
			kind, target, author, text, status, at(day))
	}
	oleh, nameless, contact := e.newUser("Олег", "Петренко"), e.newUser("", ""), e.newUser("Ірина +380501112233", "ira@secret.test")
	guideReview("excursion_id", exc, nameless, "екскурсія", "PUBLISHED", 1)
	guideReview("tour_id", tourID, oleh, "тур", "PUBLISHED", 3)
	platformReview("carrier", e.provider, contact, "перевезення", "PUBLISHED", 4)
	platformReview("provider", biz, oleh, "той самий  текст", "PUBLISHED", 2)
	platformReview("offering", offering, oleh, "той самий текст", "PUBLISHED", 5)
	guideReview("excursion_id", exc, oleh, "на перевірці", "PENDING", 9)
	platformReview("carrier", e.provider, oleh, "відхилено", "REJECTED", 9)
	platformReview("provider", biz, contact, "у черзі", "PENDING", 9)

	texts := func() string {
		view, _ := e.feed()
		var out []string
		for _, r := range view.Reviews.Items {
			if r.CreatedAt.Year() == 2090 {
				out = append(out, r.Text)
			}
		}
		return strings.Join(out, ", ")
	}
	view, body := e.feed()
	var got []string
	for _, r := range view.Reviews.Items {
		got = append(got, fmt.Sprintf("%s|%s|%s|%d|%s", r.Section, r.SectionLabel, r.AuthorName, r.Rating, r.Text))
	}
	if want := []string{
		"services|Сервіси за кордоном|Олег П.|4|той самий текст",
		"transport|Перевезення|Ірина|4|перевезення",
		"guides|Тури|Олег П.|5|тур",
	}; !slices.Equal(got, want) {
		t.Errorf("reviews:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, secret := range []string{"secret", "380501112233", "Петренко"} {
		if strings.Contains(body, secret) {
			t.Errorf("%q leaked", secret)
		}
	}
	setLimit(12)
	if got := texts(); got != "той самий текст, перевезення, тур, екскурсія" {
		t.Errorf("limit 12: %s", got)
	}
	if _, body := e.feed(); !strings.Contains(body, `"author_name":"Мандрівник"`) {
		t.Error("nameless author has no fallback name")
	}

	// Відгуки про сховані обʼєкти зникають.
	e.exec(`UPDATE excursions SET status = 'DRAFT' WHERE id = $1`, exc)
	e.exec(`UPDATE tours SET status = 'DRAFT' WHERE id = $1`, tourID)
	e.exec(`UPDATE carrier_profiles SET status = 'suspended' WHERE provider_id = $1`, e.provider)
	if got := texts(); got != "той самий текст" {
		t.Errorf("hidden targets: %s", got)
	}
	e.exec(`UPDATE providers SET status = 'blocked' WHERE id = $1`, biz)
	if got := texts(); got != "" {
		t.Errorf("all targets hidden: %s", got)
	}
}

// Стрічка для передперегляду рахується за чернеткою, публічна — за опублікованою версією.
func TestHomeFeed_draftForAdmin(t *testing.T) {
	e := newFeedEnv(t)
	guide := e.guide()
	e.excursion(guide, day1)
	newest := e.excursion(guide, day2)
	c := e.home.draft().Content
	for _, b := range c.Blocks {
		if d, ok := b.Data.(*homepage.Collection); ok && b.ID == "excursions" {
			d.Limit = 1
		}
	}
	e.home.save(e.home.draft().Revision, c)

	res := e.home.call(http.MethodGet, homeDraftFeed, nil, 200)
	if got := res.hdr.Get("Cache-Control"); got != "no-store" {
		t.Errorf("cache: %q", got)
	}
	found := false
	for _, col := range decodeJSON[feedView](t, res.body).Collections {
		if col.ID == "excursions" {
			found = len(col.Items) == 1 && col.Items[0].ID == newest
		}
	}
	if !found {
		t.Errorf("draft feed: %s", res.body)
	}
	if got := len(e.cards("excursions")); got != 2 {
		t.Errorf("public feed follows the draft: %d cards", got)
	}
}
