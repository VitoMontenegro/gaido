package app_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

const (
	serviceReviewText    = "Дуже задоволені, радимо друзям"
	modServiceReviews    = "/api/v1/moderator/services/reviews"
	publicServiceReviews = "/api/v1/services/reviews"
)

type savedReview struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

type serviceReviewPage struct {
	Items []domain.ServiceReview `json:"items"`
	Total int                    `json:"total"`
}

func (e *bizEnv) review(token, targetType string, targetID int64, rating int, body string) smokeResp {
	e.t.Helper()
	return e.call(token, http.MethodPost, "/api/v1/platform-reviews", map[string]any{
		"target_type": targetType, "target_id": targetID, "rating": rating, "body": body,
	})
}

func (e *bizEnv) mustReview(token, targetType string, targetID int64, rating int) int64 {
	e.t.Helper()
	res := e.review(token, targetType, targetID, rating, serviceReviewText)
	if res.code != http.StatusCreated {
		e.t.Fatalf("review: %d %s", res.code, res.body)
	}
	return decodeJSON[savedReview](e.t, res.body).ID
}

func (e *bizEnv) publishReview(mod string, id int64, revision int) smokeResp {
	e.t.Helper()
	return e.call(mod, http.MethodPost, adPath(modServiceReviews, id, "/publish"), map[string]any{"revision": revision})
}

func (e *bizEnv) rejectReview(mod string, id int64, reason string) smokeResp {
	e.t.Helper()
	return e.call(mod, http.MethodPost, adPath(modServiceReviews, id, "/reject"), map[string]any{"reason": reason})
}

func (e *bizEnv) reviews(query string) (serviceReviewPage, string) {
	e.t.Helper()
	res := e.call("", http.MethodGet, publicServiceReviews+query, nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("reviews %s: %d %s", query, res.code, res.body)
	}
	return decodeJSON[serviceReviewPage](e.t, res.body), string(res.body)
}

// wantRating порівнює «середня/кількість» у таблиці providers або service_offerings.
func (e *bizEnv) wantRating(table string, id int64, want string) {
	e.t.Helper()
	var got string
	if err := e.db.QueryRow(e.t.Context(), `SELECT rating_avg || '/' || rating_count FROM `+table+` WHERE id = $1`, id).Scan(&got); err != nil {
		e.t.Fatal(err)
	}
	if got != want {
		e.t.Fatalf("%s rating = %s, want %s", table, got, want)
	}
}

func TestServiceReviewCreate(t *testing.T) {
	e := newAdEnv(t, nil)
	biz, off := e.add(bizSpec{name: "Салон", status: "verified", category: "beauty", city: e.cityA})
	blocked, blockedOff := e.add(bizSpec{name: "Закритий", status: "blocked", category: "beauty", city: e.cityA})
	draft := e.offering(biz, "beauty", "draft", false)
	noOffers, only := e.add(bizSpec{name: "Порожній", status: "verified", category: "beauty", city: e.cityA})
	e.exec(`UPDATE service_offerings SET status = 'draft' WHERE id = $1`, only)

	e.want(e.review("", "provider", biz, 5, serviceReviewText), 401, "")

	_, a := e.user("a")
	e.want(e.review(a, "carrier", biz, 5, serviceReviewText), 400, "")
	e.want(e.review(a, "provider", biz, 0, serviceReviewText), 400, "rating")
	e.want(e.review(a, "provider", biz, 6, serviceReviewText), 400, "rating")
	e.want(e.review(a, "provider", biz, 5, " <b>коротко</b> "), 400, "body")
	e.want(e.review(a, "provider", biz, 5, strings.Repeat("я", 2001)), 400, "body")

	// Ліміт частоти живе в маршрутизаторі, тому запити йдуть в один екземпляр.
	router, limited := e.a.Router(), 0
	for range 7 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/platform-reviews", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+a)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			limited++
		}
	}
	if limited != 2 {
		t.Fatalf("rate limited = %d, want 2", limited)
	}

	_, b := e.user("b")
	for typ, id := range map[string]int64{"provider": blocked, "offering": blockedOff} {
		e.want(e.review(b, typ, id, 5, serviceReviewText), 404, "")
	}
	e.want(e.review(b, "offering", draft, 5, serviceReviewText), 404, "")
	e.want(e.review(b, "provider", noOffers, 5, serviceReviewText), 404, "")
	e.want(e.review(b, "provider", 999999999, 5, serviceReviewText), 404, "")

	ownerID, owner := e.user("owner")
	e.exec(`UPDATE providers SET user_id = $2 WHERE id = $1`, biz, ownerID)
	e.want(e.review(owner, "provider", biz, 5, serviceReviewText), 403, "OWN_TARGET")
	e.want(e.review(owner, "offering", off, 5, serviceReviewText), 403, "OWN_TARGET")

	bannedID, banned := e.user("banned")
	e.exec(`UPDATE users SET status = 'BLOCKED' WHERE id = $1`, bannedID)
	if res := e.review(banned, "provider", biz, 5, serviceReviewText); res.code != 401 && res.code != 403 {
		t.Fatalf("blocked user: %d %s", res.code, res.body)
	}
	if n := e.id(`SELECT COUNT(*) FROM platform_reviews WHERE target_id = ANY($1)`, []int64{biz, off, draft, blocked, blockedOff, noOffers}); n != 0 {
		t.Fatalf("reviews saved = %d, want 0", n)
	}
}

func TestServiceReviewModeration(t *testing.T) {
	e := newAdEnv(t, nil)
	biz, off := e.add(bizSpec{name: "Салон", status: "verified", category: "beauty", city: e.cityA})
	// Рейтинг, проставлений демо-сидом.
	e.exec(`UPDATE providers SET rating_avg = 4.6, rating_count = 12 WHERE id = $1`, biz)
	e.exec(`INSERT INTO carrier_profiles (provider_id, status, website_slug, rating_avg, rating_count) VALUES ($1, 'published', $2, 3.5, 4)`, biz, e.tag+"-carrier")
	userID, a := e.user("a")
	_, b := e.user("b")
	mod, admin := e.moderator("mod", "ROLE_MODERATOR"), e.moderator("adm", "ROLE_ADMIN")
	own := func(token string) []domain.OwnServiceReview {
		t.Helper()
		res := e.call(token, http.MethodGet, fmt.Sprintf("/api/v1/account/services/reviews?provider_id=%d", biz), nil)
		e.want(res, 200, "")
		return decodeJSON[struct {
			Items []domain.OwnServiceReview `json:"items"`
		}](t, res.body).Items
	}
	filter := fmt.Sprintf("?provider_id=%d", biz)

	id := e.mustReview(a, "provider", biz, 5)
	if p, _ := e.reviews(filter); p.Total != 0 || p.Items == nil {
		t.Fatalf("pending review is public: %+v", p)
	}
	e.wantRating("providers", biz, "4.60/12")

	// Права.
	e.want(e.call("", http.MethodGet, modServiceReviews, nil), 401, "")
	e.want(e.call(a, http.MethodGet, modServiceReviews, nil), 403, "")
	e.want(e.publishReview(a, id, 1), 403, "")
	e.want(e.rejectReview(a, id, "Реклама"), 403, "")
	e.want(e.call("", http.MethodGet, "/api/v1/account/services/reviews", nil), 401, "")
	e.want(e.call(mod, http.MethodGet, modServiceReviews+"?status=nope", nil), 400, "")
	e.want(e.call(admin, http.MethodGet, modServiceReviews+"?status=PENDING&limit=100", nil), 200, fmt.Sprintf(`"id":%d,`, id))

	// Відхилення з черги рейтинг не змінює; автор бачить причину й може виправити відгук.
	e.want(e.rejectReview(mod, id, ""), 400, "reason")
	e.want(e.rejectReview(mod, id, "Забагато реклами"), 200, "REJECTED")
	e.want(e.rejectReview(mod, id, "Забагато реклами"), 409, "REVIEW_STATUS")
	e.wantRating("providers", biz, "4.60/12")
	if mine := own(a); len(mine) != 1 || mine[0].Status != "REJECTED" || mine[0].RejectReason != "Забагато реклами" {
		t.Fatalf("own = %+v", mine)
	}
	if other := own(b); len(other) != 0 {
		t.Fatalf("foreign reviews: %+v", other)
	}
	res := e.review(a, "provider", biz, 4, serviceReviewText)
	e.want(res, 200, "PENDING")
	if again := decodeJSON[savedReview](t, res.body); again.ID != id {
		t.Fatalf("resubmitted id = %d, want %d", again.ID, id)
	}
	if mine := own(a); mine[0].RejectReason != "" || mine[0].Rating != 4 {
		t.Fatalf("resubmitted = %+v", mine)
	}

	// Публікується лише та версія, яку бачив модератор; рейтинг рахується заново за відгуками.
	e.want(e.publishReview(mod, id, 1), 409, "REVISION_CONFLICT")
	e.want(e.publishReview(mod, id, 0), 400, "")
	e.want(e.publishReview(mod, id, 2), 200, "PUBLISHED")
	e.want(e.publishReview(mod, id, 2), 409, "REVIEW_STATUS")
	e.wantRating("providers", biz, "4.00/1")
	e.want(e.review(a, "provider", biz, 1, serviceReviewText), 409, "SERVICE_REVIEW_EXISTS")

	// Відгук про послугу входить і в рейтинг послуги, і в рейтинг бізнесу; carrier — ні в який.
	e.exec(`INSERT INTO platform_reviews (author_id, target_type, target_id, rating, body, status) VALUES ($1, 'carrier', $2, 1, 'Поїздка', 'PUBLISHED')`, userID, biz)
	offReview := e.mustReview(b, "offering", off, 5)
	e.want(e.publishReview(admin, offReview, 1), 200, "PUBLISHED")
	e.wantRating("providers", biz, "4.50/2")
	e.wantRating("service_offerings", off, "5.00/1")

	// Зняття опублікованого перераховує рейтинг.
	e.want(e.rejectReview(mod, id, "Скарга"), 200, "REJECTED")
	e.wantRating("providers", biz, "5.00/1")
	e.want(e.rejectReview(mod, offReview, "Скарга"), 200, "REJECTED")
	e.wantRating("providers", biz, "0.00/0")
	e.wantRating("service_offerings", off, "0.00/0")

	// Перевезення: свій рейтинг не змінився, відгук carrier через модерацію послуг недоступний.
	e.want(e.call("", http.MethodGet, "/api/v1/carriers/"+e.tag+"-carrier", nil), 200, `"rating_avg":3.5,"rating_count":4`)
	carrierReview := e.id(`SELECT id FROM platform_reviews WHERE target_type = 'carrier' AND target_id = $1`, biz)
	e.want(e.rejectReview(mod, carrierReview, "Скарга"), 404, "")
	e.want(e.publishReview(mod, carrierReview, 1), 404, "")
	e.want(e.call(mod, http.MethodPost, fmt.Sprintf("/api/v1/moderator/transport/reviews/%d/publish", offReview), map[string]any{"revision": 1}), 404, "")

	if n := e.id(`SELECT COUNT(*) FROM audit_logs WHERE entity_type = 'service_review' AND entity_id = ANY($1)`, []int64{id, offReview}); n != 5 {
		t.Fatalf("audit records = %d, want 5", n)
	}
}

func TestServiceReviewsPublic(t *testing.T) {
	e := newAdEnv(t, nil)
	biz, off := e.add(bizSpec{name: "Салон", status: "moderation", category: "beauty", city: e.cityA})
	mod := e.moderator("mod", "ROLE_MODERATOR")
	var ids []int64
	for i, target := range []struct {
		typ string
		id  int64
	}{{"provider", biz}, {"offering", off}} {
		userID, token := e.user(fmt.Sprintf("a%d", i))
		e.exec(`UPDATE users SET first_name = 'Олег', last_name = 'Петренко', avatar_url = '/media/a.jpg' WHERE id = $1`, userID)
		id := e.mustReview(token, target.typ, target.id, 5)
		e.want(e.publishReview(mod, id, 1), 200, "PUBLISHED")
		ids = append(ids, id)
	}
	filter := fmt.Sprintf("?provider_id=%d", biz)

	p, raw := e.reviews(filter)
	if p.Total != 2 || len(p.Items) != 2 || p.Items[0].ID != ids[1] {
		t.Fatalf("page = %+v", p)
	}
	rv := p.Items[0]
	if rv.AuthorName != "Олег П." || rv.Initials != "ОП" || rv.AvatarURL != "/media/a.jpg" || rv.Rating != 5 || rv.Body != serviceReviewText ||
		rv.ProviderID != biz || rv.ServiceName != e.tag+" Салон" || rv.ServiceSlug == "" || rv.OfferingTitle != "Послуга" ||
		rv.CityName != "Місто А" || rv.CitySlug != e.slugA {
		t.Fatalf("review = %+v", rv)
	}
	if p.Items[1].OfferingTitle != "" {
		t.Fatalf("business review = %+v", p.Items[1])
	}
	for _, secret := range []string{"Петренко", "@test.local", "+4930111222", "secretnick", "author_login", "email", "phone"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("%q leaked: %s", secret, raw)
		}
	}
	if next, _ := e.reviews(filter + "&limit=1&offset=1"); next.Total != 2 || len(next.Items) != 1 || next.Items[0].ID != ids[0] {
		t.Fatalf("offset = %+v", next)
	}
	if all, _ := e.reviews("?limit=1"); all.Total < 2 || len(all.Items) != 1 {
		t.Fatalf("all = %+v", all)
	}
	for _, bad := range []string{"abc", "0", "-1"} {
		e.want(e.call("", http.MethodGet, publicServiceReviews+"?provider_id="+bad, nil), 400, "")
	}

	// Відгуки зникають разом із бізнесом.
	e.exec(`UPDATE providers SET status = 'blocked' WHERE id = $1`, biz)
	if p, _ := e.reviews(filter); p.Total != 0 || len(p.Items) != 0 {
		t.Fatalf("blocked business: %+v", p)
	}
	e.exec(`UPDATE providers SET status = 'verified' WHERE id = $1`, biz)
	e.exec(`UPDATE service_offerings SET status = 'draft' WHERE provider_id = $1`, biz)
	if p, _ := e.reviews(filter); p.Total != 0 {
		t.Fatalf("business without services: %+v", p)
	}
}

// Одночасні публікації не гублять відгуків у рейтингу.
func TestServiceReviewConcurrentPublish(t *testing.T) {
	e := newAdEnv(t, nil)
	biz, _ := e.add(bizSpec{name: "Салон", status: "verified", category: "beauty", city: e.cityA})
	mod := e.moderator("mod", "ROLE_MODERATOR")
	const n = 8
	var ids []int64
	for i := range n {
		uid := e.id(`INSERT INTO users (email, login, password_hash) VALUES ($1 || '@test.local', $1, 'x') RETURNING id`, fmt.Sprintf("%s_c%d", e.tag, i))
		ids = append(ids, e.id(`INSERT INTO platform_reviews (author_id, target_type, target_id, rating, body, status)
			VALUES ($1, 'provider', $2, 5, 'Відгук', 'PENDING') RETURNING id`, uid, biz))
	}
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() { e.want(e.publishReview(mod, id, 1), 200, "PUBLISHED") })
	}
	wg.Wait()
	e.wantRating("providers", biz, fmt.Sprintf("5.00/%d", n))
}
