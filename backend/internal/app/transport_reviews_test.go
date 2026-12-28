package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

type reviewEnv struct {
	*rideEnv
	a    *app.App
	app  func(method, path string, body any, token string) smokeResp
	exec func(q string, args ...any)
	// author реєструє пасажира й повертає його id і токен.
	author func(n int, first, last string) (int64, string)
	mod    string
}

func newReviewEnv(t *testing.T) *reviewEnv {
	t.Helper()
	e := &reviewEnv{rideEnv: newRideEnv(t)}
	a := newTestApp(t)
	e.a = a
	e.app = func(method, path string, body any, token string) smokeResp {
		t.Helper()
		return smokeRequest(t, a, method, path, body, token, nil)
	}
	e.exec = func(q string, args ...any) {
		t.Helper()
		if _, err := e.db.Exec(context.Background(), q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	e.author = func(n int, first, last string) (int64, string) {
		t.Helper()
		login := fmt.Sprintf("rv%d_%d", n, e.provider)
		token, _ := registerUser(t, a, login, false)
		id := e.id(`UPDATE users SET first_name = $2, last_name = $3 WHERE email = $1 RETURNING id`, login+"@test.local", first, last)
		t.Cleanup(func() {
			// Аудит посилається на користувача без CASCADE: інакше в БД лишився б тестовий модератор.
			_, _ = e.db.Exec(context.Background(), `DELETE FROM audit_logs WHERE actor_id = $1`, id)
			_, _ = e.db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id)
		})
		return id, token
	}
	e.exec(`INSERT INTO carrier_profiles (provider_id, status, phone, email, telegram, whatsapp, viber)
		VALUES ($1, 'published', '+380501112233', 'c@test.local', '@carrier_test', '+380501112233', '+380501112233')`, e.provider)

	// Роль читається з БД, тому токен, отриманий під час реєстрації, вже має права модератора.
	modID, token := e.author(99, "Мод", "Ератор")
	e.exec(`UPDATE users SET roles = '{ROLE_MODERATOR}' WHERE id = $1`, modID)
	e.mod = token
	return e
}

// trip — бронювання пасажира; dayShift зсуває дату виїзду відносно сьогодні.
func (e *reviewEnv) trip(l *domain.TransportListing, userID int64, status string, dayShift int) int64 {
	e.t.Helper()
	e.exec(`UPDATE transport_listings SET seats_total = 50 WHERE id = $1`, l.ID)
	id, err := e.bookings.Create(context.Background(), domain.TransportBooking{
		ListingID: l.ID, DepartureID: &l.Departures[0].ID, UserID: userID, ProviderID: e.provider, Seats: 1, Status: status,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	e.exec(`UPDATE transport_bookings SET depart_on = $2::date + $3::int, created_at = NOW() - INTERVAL '30 days' WHERE id = $1`, id, e.today, dayShift)
	return id
}

func (e *reviewEnv) save(token string, booking int64, rating int, body string) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPut, fmt.Sprintf("/api/v1/account/transport/bookings/%d/review", booking), map[string]any{"rating": rating, "body": body}, token)
}

func (e *reviewEnv) mustSave(token string, booking int64, body string) domain.TransportBookingReview {
	e.t.Helper()
	res := e.save(token, booking, 5, body)
	if res.code != http.StatusOK {
		e.t.Fatalf("save review: %d %s", res.code, res.body)
	}
	return decodeJSON[domain.TransportBookingReview](e.t, res.body)
}

func (e *reviewEnv) moderate(id int64, action string, body map[string]any) smokeResp {
	e.t.Helper()
	return e.app(http.MethodPost, fmt.Sprintf("/api/v1/moderator/transport/reviews/%d/%s", id, action), body, e.mod)
}

func (e *reviewEnv) want(res smokeResp, code int, errCode string) {
	e.t.Helper()
	if res.code != code || !strings.Contains(string(res.body), errCode) {
		e.t.Fatalf("got %d %s, want %d %s", res.code, res.body, code, errCode)
	}
}

type reviewPage struct {
	Items []domain.TransportReview `json:"items"`
	Total int                      `json:"total"`
}

func (e *reviewEnv) public(query string) (reviewPage, string) {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/transport/reviews"+query, nil, "")
	var p reviewPage
	if err := json.Unmarshal(res.body, &p); res.code != http.StatusOK || err != nil || p.Items == nil {
		e.t.Fatalf("status %d, body %s: %v", res.code, res.body, err)
	}
	return p, string(res.body)
}

func (e *reviewEnv) myBooking(token string, id int64) domain.TransportBooking {
	e.t.Helper()
	res := e.app(http.MethodGet, "/api/v1/account/transport/bookings", nil, token)
	for _, b := range decodeJSON[struct {
		Items []domain.TransportBooking `json:"items"`
	}](e.t, res.body).Items {
		if b.ID == id {
			return b
		}
	}
	e.t.Fatalf("booking %d not found: %s", id, res.body)
	return domain.TransportBooking{}
}

const reviewText = "Добре доїхали, водій приємний"

func TestTransportReviewsPublic(t *testing.T) {
	e := newReviewEnv(t)
	ride := e.ride(950, nil)
	before, _ := e.public("?limit=1")

	var ids []int64
	for i, name := range [][2]string{{"Олег", "Петренко"}, {"Коваленко Ірина", ""}} {
		user, token := e.author(i, name[0], name[1])
		rv := e.mustSave(token, e.trip(ride, user, domain.TransportBookingConfirmed, -1), reviewText)
		if p, _ := e.public("?limit=1"); p.Total != before.Total+i {
			t.Fatalf("pending review is public: %+v", p)
		}
		e.want(e.moderate(rv.ID, "publish", map[string]any{"revision": 1}), 200, "PUBLISHED")
		ids = append(ids, rv.ID)
	}

	got, raw := e.public("?limit=2")
	if got.Total != before.Total+2 || len(got.Items) != 2 {
		t.Fatalf("total = %d (was %d), items = %d", got.Total, before.Total, len(got.Items))
	}
	newest, older := got.Items[0], got.Items[1]
	if newest.ID != ids[1] || newest.AuthorName != "Ірина К." || newest.Initials != "ІК" {
		t.Fatalf("newest = %+v", newest)
	}
	if older.AuthorName != "Олег П." || older.Initials != "ОП" || older.Rating == nil || *older.Rating != 5 ||
		older.Route == nil || older.Route.From.Slug != e.pairAB.From || older.Route.To.Slug != e.pairAB.To {
		t.Fatalf("older = %+v", older)
	}
	if strings.Contains(raw, "Петренко") || strings.Contains(raw, "Коваленко") {
		t.Fatalf("surname leaked: %s", raw)
	}
	if next, _ := e.public("?limit=1&offset=1"); len(next.Items) != 1 || next.Items[0].ID != older.ID {
		t.Fatalf("offset: %+v", next)
	}

	own := fmt.Sprintf("?provider_id=%d", e.provider)
	if p, _ := e.public(own); p.Total != 2 || len(p.Items) != 2 || p.Items[0].ID != ids[1] {
		t.Fatalf("carrier filter: %+v", p)
	}
	if p, _ := e.public(own + "&limit=1&offset=1"); p.Total != 2 || len(p.Items) != 1 || p.Items[0].ID != older.ID {
		t.Fatalf("carrier filter page: %+v", p)
	}
	if p, _ := e.public("?provider_id=999999999"); p.Total != 0 || len(p.Items) != 0 {
		t.Fatalf("unknown carrier: %+v", p)
	}
	for _, bad := range []string{"abc", "0", "-1"} {
		e.want(e.app(http.MethodGet, "/api/v1/transport/reviews?provider_id="+bad, nil, ""), 400, "")
	}

	// Профіль перевізника показує ті самі відгуки й так само без прізвищ.
	slug := fmt.Sprintf("carrier-%d", e.provider)
	e.exec(`UPDATE carrier_profiles SET website_slug = $2 WHERE provider_id = $1`, e.provider, slug)
	prof := e.app(http.MethodGet, "/api/v1/carriers/"+slug, nil, "")
	if prof.code != http.StatusOK || !strings.Contains(string(prof.body), "Олег П.") || strings.Contains(string(prof.body), "Петренко") {
		t.Fatalf("carrier profile %d: %s", prof.code, prof.body)
	}

	// Рейс видалено разом із бронюванням: відгук лишається, але без маршруту.
	e.exec(`DELETE FROM transport_listings WHERE id = $1`, ride.ID)
	if p, _ := e.public("?limit=1"); p.Total != before.Total+2 || p.Items[0].Route != nil {
		t.Fatalf("after ride deletion: %+v", p)
	}

	meta := e.app(http.MethodGet, "/api/v1/seo/page-meta?path=/vezu/reviews", nil, "")
	if meta.code != http.StatusOK || !strings.Contains(string(meta.body), "/vezu/reviews") ||
		!strings.Contains(string(meta.body), "Олег П.") || strings.Contains(string(meta.body), "Петренко") {
		t.Fatalf("reviews page meta %d: %s", meta.code, meta.body)
	}

	e.exec(`UPDATE carrier_profiles SET status = 'suspended' WHERE provider_id = $1`, e.provider)
	if p, _ := e.public(""); p.Total != before.Total {
		t.Fatalf("suspended carrier is listed: %+v", p)
	}
}

func TestTransportReviewEligibility(t *testing.T) {
	e := newReviewEnv(t)
	ride := e.ride(950, nil)
	user, token := e.author(1, "Олег", "Петренко")
	other, otherToken := e.author(2, "Ірина", "Коваль")

	for name, booking := range map[string]int64{
		"pending":   e.trip(ride, user, domain.TransportBookingPending, -1),
		"cancelled": e.trip(ride, user, domain.TransportBookingCancelled, -1),
		"future":    e.trip(ride, user, domain.TransportBookingConfirmed, 1),
	} {
		if e.myBooking(token, booking).CanReview {
			t.Fatalf("%s: can_review", name)
		}
		e.want(e.save(token, booking, 5, reviewText), 409, "TRIP_NOT_FINISHED")
	}

	onRoad := e.trip(ride, user, domain.TransportBookingConfirmed, -1)
	e.exec(`UPDATE transport_bookings SET arrive_on = $2::date WHERE id = $1`, onRoad, e.tomorrow)
	e.want(e.save(token, onRoad, 5, reviewText), 409, "TRIP_NOT_FINISHED")

	late := e.trip(ride, user, domain.TransportBookingConfirmed, -1)
	e.exec(`UPDATE transport_bookings SET created_at = NOW() WHERE id = $1`, late)
	e.want(e.save(token, late, 5, reviewText), 409, "TRIP_NOT_FINISHED")

	noDate := e.trip(ride, user, domain.TransportBookingConfirmed, -1)
	e.exec(`UPDATE transport_bookings SET depart_on = NULL WHERE id = $1`, noDate)
	e.want(e.save(token, noDate, 5, reviewText), 409, "TRIP_NOT_FINISHED")

	done := e.trip(ride, user, domain.TransportBookingCompleted, 0)
	e.want(e.save("", done, 5, reviewText), 401, "")
	e.want(e.save(otherToken, done, 5, reviewText), 404, "NOT_FOUND")
	e.want(e.save(token, done, 6, reviewText), 400, "rating")
	e.want(e.save(token, done, 5, " коротко "), 400, "body")
	if !e.myBooking(token, done).CanReview {
		t.Fatal("finished trip: can_review is false")
	}

	// Перевізник не оцінює сам себе.
	own := e.trip(ride, other, domain.TransportBookingConfirmed, -1)
	e.exec(`UPDATE providers SET user_id = $2 WHERE id = $1`, e.provider, other)
	if e.myBooking(otherToken, own).CanReview {
		t.Fatal("own carrier: can_review")
	}
	e.want(e.save(otherToken, own, 5, reviewText), 403, "OWN_TARGET")

	// Пасажирські поля відгуку перевізник у заявках не бачить.
	e.mustSave(token, done, reviewText)
	incoming := e.app(http.MethodGet, "/api/v1/account/transport/bookings/incoming", nil, otherToken)
	if incoming.code != 200 || strings.Contains(string(incoming.body), reviewText) || strings.Contains(string(incoming.body), "can_review") {
		t.Fatalf("incoming: %d %s", incoming.code, incoming.body)
	}

	// Після початку поїздки підтверджене бронювання не скасувати, а майбутнє — можна.
	cancel := func(id int64) smokeResp {
		return e.app(http.MethodPatch, fmt.Sprintf("/api/v1/account/transport/bookings/%d/status", id), map[string]any{"status": "cancelled"}, otherToken)
	}
	e.want(cancel(done), 409, "BOOKING_TRIP_STARTED")
	e.want(cancel(e.trip(ride, user, domain.TransportBookingConfirmed, 1)), 200, "cancelled")
	e.want(cancel(e.trip(ride, user, domain.TransportBookingPending, -1)), 200, "cancelled")
}

func TestTransportReviewModeration(t *testing.T) {
	e := newReviewEnv(t)
	ride := e.ride(950, nil)
	user, token := e.author(1, "Олег", "Петренко")
	first := e.trip(ride, user, domain.TransportBookingConfirmed, -2)
	second := e.trip(ride, user, domain.TransportBookingConfirmed, -1)

	rv := e.mustSave(token, first, reviewText)
	if rv.Status != domain.PlatformReviewPending {
		t.Fatalf("status = %s", rv.Status)
	}
	if e.myBooking(token, second).CanReview {
		t.Fatal("second booking of the same carrier: can_review")
	}
	e.want(e.save(token, second, 5, reviewText), 409, "TRANSPORT_REVIEW_EXISTS")

	// Черга доступна лише модератору.
	list := "/api/v1/moderator/transport/reviews?status=PENDING&limit=100"
	e.want(e.app(http.MethodGet, list, nil, token), 403, "")
	e.want(e.app(http.MethodPost, fmt.Sprintf("/api/v1/moderator/transport/reviews/%d/publish", rv.ID), map[string]any{"revision": 1}, token), 403, "")
	e.want(e.app(http.MethodGet, "/api/v1/moderator/transport/reviews?status=nope", nil, e.mod), 400, "")
	var queued *domain.ModeratedTransportReview
	page := decodeJSON[struct {
		Items []domain.ModeratedTransportReview `json:"items"`
	}](t, e.app(http.MethodGet, list, nil, e.mod).body)
	for i := range page.Items {
		if page.Items[i].ID == rv.ID {
			queued = &page.Items[i]
		}
	}
	if queued == nil || queued.AuthorName != "Олег Петренко" || queued.Booking == nil || queued.Booking.ID != first || queued.Route == nil {
		t.Fatalf("queue item = %+v", queued)
	}

	// Автор змінив текст: стару версію опублікувати не можна.
	e.mustSave(token, first, reviewText+" і вчасно")
	e.want(e.moderate(rv.ID, "publish", map[string]any{"revision": queued.Revision}), 409, "REVISION_CONFLICT")
	e.want(e.moderate(rv.ID, "reject", map[string]any{"reason": ""}), 400, "reason")
	e.want(e.moderate(rv.ID, "reject", map[string]any{"reason": "Забагато реклами"}), 200, "REJECTED")
	e.want(e.moderate(rv.ID, "reject", map[string]any{"reason": "Забагато реклами"}), 409, "REVIEW_STATUS")
	if b := e.myBooking(token, first); !b.CanReview || b.Review == nil || b.Review.RejectReason != "Забагато реклами" {
		t.Fatalf("rejected booking = %+v", b)
	}

	// Виправлений відгук повертається в чергу; опублікований автор уже не змінює.
	if again := e.mustSave(token, first, reviewText); again.ID != rv.ID || again.Status != domain.PlatformReviewPending {
		t.Fatalf("resubmitted = %+v", again)
	}
	e.want(e.moderate(rv.ID, "publish", map[string]any{"revision": 3}), 200, "PUBLISHED")
	e.want(e.save(token, first, 1, reviewText), 409, "TRANSPORT_REVIEW_EXISTS")
	if e.myBooking(token, first).CanReview {
		t.Fatal("published: can_review")
	}
	e.want(e.moderate(rv.ID, "reject", map[string]any{"reason": "Скарга"}), 200, "REJECTED")
	e.want(e.moderate(rv.ID+1000000, "publish", map[string]any{"revision": 1}), 404, "")

	if n := e.id(`SELECT COUNT(*) FROM audit_logs WHERE entity_type = 'transport_review' AND entity_id = $1`, rv.ID); n != 3 {
		t.Fatalf("audit records = %d, want 3", n)
	}
}

// Загальний POST /platform-reviews лишається для послуг і в перевезення не потрапляє.
func TestPlatformReviewDoesNotReachTransport(t *testing.T) {
	e := newReviewEnv(t)
	ride := e.ride(950, nil)
	user, token := e.author(1, "Олег", "Петренко")
	before, _ := e.public("?limit=1")

	post := func(target string) smokeResp {
		return e.app(http.MethodPost, "/api/v1/platform-reviews", map[string]any{
			"target_type": target, "target_id": e.provider, "rating": 5, "body": reviewText, "listing_id": ride.ID,
		}, token)
	}
	e.want(post("carrier"), 400, "")
	// Відгук про послуги можливий лише для бізнесу, який видно в каталозі.
	e.want(post("provider"), 404, "")
	e.exec(`UPDATE providers SET status = 'verified' WHERE id = $1`, e.provider)
	e.exec(`INSERT INTO service_offerings (provider_id, category_id, title, slug, status)
		SELECT $1, id, 'Послуга', 'service', 'published' FROM service_categories WHERE slug = 'beauty'`, e.provider)
	e.want(post("provider"), 201, "PENDING")
	if p, _ := e.public("?limit=1"); p.Total != before.Total {
		t.Fatal("review without a trip is public")
	}
	if s := e.id(`SELECT COUNT(*) FROM platform_reviews WHERE author_id = $1 AND target_type = 'provider' AND status = 'PENDING'`, user); s != 1 {
		t.Fatalf("service reviews = %d, want 1", s)
	}
	// Відгук про послуги не заважає оцінити поїздку з тим самим провайдером.
	e.mustSave(token, e.trip(ride, user, domain.TransportBookingConfirmed, -1), reviewText)
}

func TestTransportBookingForeignDeparture(t *testing.T) {
	e := newReviewEnv(t)
	ride, foreign := e.ride(950, nil), e.ride(1200, nil)
	_, token := e.author(1, "Олег", "Петренко")
	book := func(departure int64) smokeResp {
		return e.app(http.MethodPost, "/api/v1/account/transport/bookings", map[string]any{
			"listing_id": ride.ID, "departure_id": departure, "passenger_name": "Олег", "passenger_phone": "+380501112233",
		}, token)
	}
	e.want(book(foreign.Departures[0].ID), 400, "VALIDATION")
	res := book(ride.Departures[0].ID)
	e.want(res, 201, "pending")

	// Перевізник прибрав дату з рейсу: бронювання пам’ятає, коли була поїздка.
	id := decodeJSON[struct {
		ID int64 `json:"id"`
	}](t, res.body).ID
	e.exec(`DELETE FROM transport_listing_departures WHERE listing_id = $1`, ride.ID)
	if b := e.myBooking(token, id); b.DepartOn != e.tomorrow || b.DepartureID != nil {
		t.Fatalf("booking = %+v", b)
	}
}
