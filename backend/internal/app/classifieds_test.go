package app_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vitomonte/experts-tourister/internal/config"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/expiry"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
)

type adItem struct {
	ID                   int64             `json:"id"`
	Slug                 string            `json:"slug"`
	Rubric               string            `json:"rubric"`
	Category             map[string]string `json:"category"`
	Title                string            `json:"title"`
	Price                *float64          `json:"price"`
	Currency             *string           `json:"currency"`
	CitySlug             string            `json:"city_slug"`
	Photos               []string          `json:"photos"`
	Status               string            `json:"status"`
	PublishedAt          *time.Time        `json:"published_at"`
	ExpiresAt            *time.Time        `json:"expires_at"`
	Author               map[string]any    `json:"author"`
	RecommendationsCount int               `json:"recommendations_count"`
	IsRecommended        bool              `json:"is_recommended"`
	IsOwn                bool              `json:"is_own"`
	ContactChannels      []string          `json:"contact_channels"`
	ContactText          string            `json:"contact_text"`
	IsVisible            bool              `json:"is_visible"`
	RejectReason         string            `json:"reject_reason"`
	Revision             int               `json:"revision"`
}

type adList struct {
	Items []adItem `json:"items"`
	Total int      `json:"total"`
}

const (
	ownAdsPath = "/api/v1/account/classifieds"
	modAdsPath = "/api/v1/moderator/classifieds"
)

func newAdEnv(t *testing.T, change func(*config.Config)) *bizEnv {
	e := newBizEnv(t, change)
	t.Cleanup(func() { // без цього журнал аудиту не дасть видалити тестових користувачів
		_, _ = e.db.Exec(context.Background(), `DELETE FROM audit_logs WHERE actor_id IN (SELECT id FROM users WHERE email LIKE $1 || '%')`, e.tag)
	})
	return e
}

func (e *bizEnv) call(token, method, path string, body any) smokeResp {
	e.t.Helper()
	return smokeRequest(e.t, e.a, method, path, body, token, nil)
}

func (e *bizEnv) user(name string) (id int64, token string) {
	e.t.Helper()
	token, _ = registerUser(e.t, e.a, e.tag+name, false)
	return e.id(`SELECT id FROM users WHERE email = $1 || '@test.local'`, e.tag+name), token
}

func (e *bizEnv) moderator(name, role string) string {
	e.t.Helper()
	_, token := e.user(name)
	grantRole(e.t, e.tag+name, role)
	return token
}

// addAd створює оголошення напряму в БД; expires — інтервал від поточного моменту.
func (e *bizEnv) addAd(userID int64, title, rubric, category string, city int64, status, expires string) int64 {
	e.t.Helper()
	return e.id(`INSERT INTO classifieds (user_id, rubric, category_slug, title, description, price, currency, city_id, status,
			contact_text, contact_url, published_at, expires_at)
		VALUES ($1, $2::text, $3, $4::text, 'Опис ' || $4::text, CASE WHEN $2::text = 'sell' THEN 10 END, CASE WHEN $2::text = 'sell' THEN 'EUR' END, $5, $6,
			'ad@secret.example', 'javascript:alert(1)', NOW(), NOW() + $7::text::interval) RETURNING id`,
		userID, rubric, category, title, city, status, expires)
}

func adBody(e *bizEnv, change map[string]any) map[string]any {
	body := map[string]any{
		"rubric": "sell", "category": "kids", "title": "Дитячий візок", "description": "Майже новий", "price": 120.5, "currency": "EUR",
		"city_id": e.cityA, "contact_text": "ad@secret.example",
	}
	for k, v := range change {
		body[k] = v
	}
	return body
}

func adPath(base string, id int64, tail string) string { return fmt.Sprintf("%s/%d%s", base, id, tail) }

func (e *bizEnv) want(res smokeResp, code int, contains string) {
	e.t.Helper()
	if res.code != code || !strings.Contains(string(res.body), contains) {
		e.t.Errorf("got %d %s, want %d %s", res.code, res.body, code, contains)
	}
}

func (e *bizEnv) ad(res smokeResp, code int) adItem {
	e.t.Helper()
	if res.code != code {
		e.t.Fatalf("got %d %s, want %d", res.code, res.body, code)
	}
	return decodeJSON[adItem](e.t, res.body)
}

func TestClassifieds_public(t *testing.T) {
	e := newAdEnv(t, nil)
	author, authorToken := e.user("a")
	_, viewer := e.user("v")
	e.exec(`UPDATE users SET first_name = 'Олена', last_name = 'Прихована' WHERE id = $1`, author)
	seek := e.addAd(author, "seek_1", "seek", "kids", e.cityA, "published", "10 days")
	e.addAd(author, "give1", "give", "home", e.cityB, "published", "10 days")
	sell := e.addAd(author, "sell1", "sell", "kids", e.cityB, "published", "10 days")
	hidden := []int64{
		e.addAd(author, "overdue", "seek", "kids", e.cityA, "published", "-1 minute"),
		e.addAd(author, "pending", "seek", "kids", e.cityA, "pending", "10 days"),
		e.addAd(author, "rejected", "seek", "kids", e.cityA, "rejected", "10 days"),
		e.addAd(author, "archived", "seek", "kids", e.cityA, "archived", "10 days"),
		1 << 50,
	}
	e.exec(`UPDATE classifieds SET published_at = NOW() + id * INTERVAL '1 millisecond' WHERE user_id = $1`, author)
	list := func(query, token string) smokeResp {
		return e.call(token, http.MethodGet, "/api/v1/classifieds?"+query, nil)
	}
	titles := func(query string) string {
		l := decodeJSON[adList](t, list(query, "").body)
		var out []string
		for _, it := range l.Items {
			out = append(out, it.Title)
		}
		return fmt.Sprintf("%s/%d", strings.Join(out, ","), l.Total)
	}
	a, b := "city="+e.slugA, "city="+e.slugB
	for query, want := range map[string]string{
		a: "seek_1/1", b: "sell1,give1/2", b + "&limit=1": "sell1/2", b + "&limit=1&offset=1": "give1/2", b + "&offset=9": "/2",
		b + "&rubric=give": "give1/1", b + "&rubric=nope": "/0", b + "&category=kids": "sell1/1", b + "&category=nope": "/0",
		b + "&q=SELL": "sell1/1", a + "&q=k_1": "seek_1/1", b + "&q=l_1": "/0", b + "&q=опис": "sell1,give1/2",
		fmt.Sprintf("city_id=%d", e.cityA): "seek_1/1", "city=nope": "/0", a + "&status=pending": "seek_1/1",
	} {
		if got := titles(query); got != want {
			t.Errorf("%s: got %q, want %q", query, got, want)
		}
	}

	get := func(id int64, token string) smokeResp {
		return e.call(token, http.MethodGet, adPath("/api/v1/classifieds", id, ""), nil)
	}
	reveal := func(id int64, token string) smokeResp {
		return e.call(token, http.MethodPost, "/api/v1/contacts/reveal", map[string]any{"type": "classified", "id": id})
	}
	it := e.ad(get(sell, ""), 200)
	if it.Slug != "sell1" || it.Category["slug"] != "kids" || it.Category["name"] != "Дитячі товари" || *it.Price != 10 || *it.Currency != "EUR" ||
		len(it.Author) != 1 || it.Author["name"] != "Олена П." || it.IsOwn || !slices.Equal(it.ContactChannels, []string{"email"}) || it.Photos == nil {
		t.Errorf("ad: %+v", it)
	}
	if !e.ad(get(sell, authorToken), 200).IsOwn || e.ad(get(sell, viewer), 200).IsOwn {
		t.Error("is_own must depend on the viewer")
	}
	for _, res := range []smokeResp{get(sell, ""), get(sell, viewer), get(sell, authorToken), list(b, ""), list(b, authorToken)} {
		for _, secret := range []string{"secret.example", "javascript", "contact_text", "contact_url", "Прихована", e.tag + "a", "user_id", "login", "reject_reason", "revision"} {
			if strings.Contains(string(res.body), secret) {
				t.Errorf("leaked %s: %s", secret, res.body)
			}
		}
	}
	for _, id := range hidden {
		if c, rc := get(id, authorToken).code, reveal(id, viewer).code; c != 404 || rc != 404 {
			t.Errorf("hidden %d: get %d, reveal %d", id, c, rc)
		}
	}
	e.want(get(0, ""), 404, "NOT_FOUND")

	// javascript: не віддається; власник бачить свої контакти й до публікації.
	contacts := func(res smokeResp) map[string]string { return decodeJSON[map[string]string](t, res.body) }
	if c := contacts(reveal(sell, "")); len(c) != 1 || c["email"] != "ad@secret.example" {
		t.Errorf("reveal: %v", c)
	}
	e.want(reveal(hidden[1], authorToken), 200, "ad@secret.example")
	e.exec(`UPDATE classifieds SET contact_text = '', contact_url = 'https://t.me/seller' WHERE id = $1`, sell)
	if c := contacts(reveal(sell, "")); len(c) != 1 || c["telegram"] != "https://t.me/seller" {
		t.Errorf("reveal link: %v", c)
	}

	// Рекомендації: один голос, своє не можна, невидиме — 404.
	vote := func(id int64, token, method string) smokeResp {
		return e.call(token, method, adPath("/api/v1/classifieds", id, "/recommendation"), nil)
	}
	e.want(vote(sell, "", http.MethodPut), 401, "")
	e.want(vote(sell, authorToken, http.MethodPut), 403, "OWN_CLASSIFIED")
	e.want(vote(hidden[1], viewer, http.MethodPut), 404, "")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { vote(sell, viewer, http.MethodPut) })
	}
	wg.Wait()
	e.want(vote(sell, viewer, http.MethodPut), 200, `"recommendations_count":1`)
	if v, g := e.ad(get(sell, viewer), 200), e.ad(get(sell, ""), 200); !v.IsRecommended || g.IsRecommended || g.RecommendationsCount != 1 {
		t.Errorf("recommended: %+v %+v", v, g)
	}
	e.want(vote(sell, viewer, http.MethodDelete), 200, `"recommendations_count":0`)
	e.want(vote(sell, viewer, http.MethodDelete), 200, `"is_recommended":false`)

	// Автор заблокований або видалений.
	for _, status := range []string{"BLOCKED", "DELETED"} {
		e.exec(`UPDATE users SET status = $2 WHERE id = $1`, author, status)
		if get(seek, "").code != 404 || reveal(seek, "").code != 404 || titles(a) != "/0" {
			t.Errorf("author %s: ad must be hidden", status)
		}
	}
	e.want(e.call(authorToken, http.MethodPost, ownAdsPath, adBody(e, nil)), 403, "ACCOUNT_BLOCKED")
	e.want(e.call(authorToken, http.MethodPost, adPath(ownAdsPath, seek, "/extend"), nil), 403, "ACCOUNT_BLOCKED")
	e.exec(`UPDATE users SET status = 'ACTIVE' WHERE id = $1`, author)
	e.want(get(seek, ""), 200, "seek_1")

	var cats struct{ Items []map[string]string }
	cats = decodeJSON[struct{ Items []map[string]string }](t, e.call("", http.MethodGet, "/api/v1/classifieds/categories", nil).body)
	if len(cats.Items) != 9 || cats.Items[0]["slug"] != "kids" || cats.Items[8]["name"] != "Інше" {
		t.Errorf("categories: %v", cats.Items)
	}
}

func TestClassifieds_authorAndModeration(t *testing.T) {
	e := newAdEnv(t, nil)
	author, token := e.user("a")
	_, other := e.user("o")
	mod, admin := e.moderator("m", "ROLE_MODERATOR"), e.moderator("d", "ROLE_ADMIN")

	e.want(e.call("", http.MethodPost, ownAdsPath, adBody(e, nil)), 401, "")
	photo := func(mime string, data []byte) smokeResp {
		return uploadPhotoTo(t, e.a, ownAdsPath+"/media", token, mime, data)
	}
	e.want(photo("application/pdf", []byte("%PDF-1.4 test")), 400, "VALIDATION_ERROR")
	var keys []string
	for range 6 {
		res := photo("image/png", testPNG(t))
		if res.code != 201 {
			t.Fatalf("photo: %d %s", res.code, res.body)
		}
		keys = append(keys, decodeJSON[map[string]string](t, res.body)["public_key"])
	}
	for _, tc := range []struct {
		field string
		bad   map[string]any
	}{
		{"rubric", map[string]any{"rubric": "buy"}}, {"category", map[string]any{"category": "beauty"}}, {"category", map[string]any{"category": ""}},
		{"title", map[string]any{"title": " "}}, {"title", map[string]any{"title": strings.Repeat("я", 121)}}, {"description", map[string]any{"description": ""}},
		{"price", map[string]any{"price": nil}}, {"price", map[string]any{"price": 0}}, {"price", map[string]any{"price": -5}}, {"price", map[string]any{"price": 1e12}},
		{"currency", map[string]any{"currency": ""}}, {"currency", map[string]any{"currency": "BTC"}},
		{"city_id", map[string]any{"city_id": nil}}, {"city_id", map[string]any{"city_id": 1 << 40}},
		{"contact_text", map[string]any{"contact_text": ""}}, {"contact_text", map[string]any{"contact_text": "пишіть у чат"}},
		{"contact_url", map[string]any{"contact_url": "javascript:alert(1)"}},
		{"photos", map[string]any{"photos": keys}}, {"photos", map[string]any{"photos": []string{strings.Repeat("a", 32) + ".jpg"}}},
	} {
		e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, tc.bad)), 400, `"field":"`+tc.field+`"`)
	}
	if n := e.id(`SELECT COUNT(*) FROM classified_submissions WHERE user_id = $1`, author); n != 0 {
		t.Errorf("invalid forms must not use the daily limit: %d", n)
	}

	// Ціна поза «Продам» відкидається.
	give := e.ad(e.call(token, http.MethodPost, ownAdsPath, adBody(e, map[string]any{"rubric": "give"})), 201)
	if give.Price != nil || give.Currency != nil {
		t.Errorf("give: %+v", give)
	}
	ad := e.ad(e.call(token, http.MethodPost, ownAdsPath, adBody(e, map[string]any{"photos": []string{keys[1], keys[0], keys[1]}})), 201)
	if ad.Status != "pending" || ad.IsVisible || *ad.Price != 120.5 || *ad.Currency != "EUR" || ad.PublishedAt != nil || ad.ExpiresAt != nil ||
		!slices.Equal(ad.Photos, []string{keys[1], keys[0]}) || ad.ContactText != "ad@secret.example" {
		t.Fatalf("created: %+v", ad)
	}
	own := func(action string) smokeResp {
		return e.call(token, http.MethodPost, adPath(ownAdsPath, ad.ID, action), nil)
	}
	edit := func(change map[string]any) smokeResp {
		return e.call(token, http.MethodPut, adPath(ownAdsPath, ad.ID, ""), adBody(e, change))
	}
	public := func() int { return e.call("", http.MethodGet, adPath("/api/v1/classifieds", ad.ID, ""), nil).code }
	moderate := func(who, action string, body any) smokeResp {
		return e.call(who, http.MethodPost, adPath(modAdsPath, ad.ID, action), body)
	}
	revision := func() map[string]any {
		return map[string]any{"revision": e.ad(e.call(mod, http.MethodGet, adPath(modAdsPath, ad.ID, ""), nil), 200).Revision}
	}
	reason := map[string]any{"reason": "Заборонений товар"}

	// Непідтверджене не можна опублікувати в обхід модерації.
	e.want(own("/extend"), 409, "CLASSIFIED_STATUS")
	e.want(own("/withdraw"), 409, "CLASSIFIED_STATUS")

	// Чужий бачить 404, автор і гість не мають прав модератора.
	for _, c := range [][2]string{{http.MethodGet, ""}, {http.MethodPut, ""}, {http.MethodDelete, ""}, {http.MethodPost, "/extend"}, {http.MethodPost, "/withdraw"}} {
		e.want(e.call(other, c[0], adPath(ownAdsPath, ad.ID, c[1]), adBody(e, map[string]any{"title": "x"})), 404, "NOT_FOUND")
	}
	if l := decodeJSON[adList](t, e.call(other, http.MethodGet, ownAdsPath, nil).body); len(l.Items) != 0 {
		t.Errorf("foreign list: %+v", l)
	}
	for who, code := range map[string]int{"": 401, token: 403} {
		e.want(e.call(who, http.MethodGet, modAdsPath, nil), code, "")
		e.want(e.call(who, http.MethodGet, adPath(modAdsPath, ad.ID, ""), nil), code, "")
		for _, action := range []string{"/publish", "/reject", "/unpublish"} {
			e.want(moderate(who, action, map[string]any{"revision": 1, "reason": "test"}), code, "")
		}
	}

	queue := decodeJSON[adList](t, e.call(mod, http.MethodGet, modAdsPath+"?status=pending&city="+e.slugA, nil).body)
	if queue.Total != 2 || queue.Items[0].ID != give.ID || queue.Items[1].ContactText != "ad@secret.example" || queue.Items[1].Revision != 1 {
		t.Errorf("queue: %+v", queue)
	}
	e.want(e.call(mod, http.MethodGet, modAdsPath+"?status=nope", nil), 400, "")

	// Автор змінив текст після того, як модератор його прочитав.
	seen := revision()
	if e.ad(edit(map[string]any{"title": "Коляска"}), 200).Title != "Коляска" {
		t.Error("edit")
	}
	e.want(moderate(mod, "/publish", seen), 409, "REVISION_CONFLICT")
	e.want(moderate(mod, "/publish", map[string]any{}), 400, "")
	e.want(moderate(mod, "/unpublish", reason), 409, "CLASSIFIED_STATUS")
	e.want(moderate(mod, "/reject", map[string]any{"reason": " "}), 400, `"field":"reason"`)
	if public() != 404 {
		t.Error("pending must be hidden")
	}
	e.want(moderate(mod, "/reject", reason), 200, `"status":"rejected"`)
	if got := e.ad(e.call(token, http.MethodGet, adPath(ownAdsPath, ad.ID, ""), nil), 200); got.RejectReason != "Заборонений товар" {
		t.Errorf("reason: %+v", got)
	}
	e.want(own("/extend"), 409, "CLASSIFIED_STATUS")
	if got := e.ad(edit(nil), 200); got.Status != "pending" || got.RejectReason != "" {
		t.Errorf("edited rejected: %+v", got)
	}
	if got := e.ad(moderate(admin, "/publish", revision()), 200); got.Status != "published" || !near(*got.ExpiresAt, 30) || public() != 200 {
		t.Errorf("published: %+v", got)
	}
	e.want(moderate(mod, "/publish", revision()), 409, "CLASSIFIED_STATUS")

	// Правка ховає оголошення; повторне схвалення не продовжує термін.
	e.exec(`UPDATE classifieds SET published_at = NOW() - INTERVAL '20 days', expires_at = NOW() + INTERVAL '10 days' WHERE id = $1`, ad.ID)
	if got := e.ad(edit(nil), 200); got.Status != "pending" || public() != 404 {
		t.Errorf("edited published: %+v", got)
	}
	e.want(own("/extend"), 409, "CLASSIFIED_STATUS")
	if got := e.ad(moderate(mod, "/publish", revision()), 200); !near(*got.ExpiresAt, 10) || !near(*got.PublishedAt, -20) {
		t.Errorf("republished: %v %v", got.PublishedAt, got.ExpiresAt)
	}

	// Зняття й продовження автором: дата публікації не оновлюється до завершення терміну.
	if got := e.ad(own("/withdraw"), 200); got.Status != "archived" || public() != 404 {
		t.Errorf("withdraw: %+v", got)
	}
	if got := e.ad(own("/extend"), 200); got.Status != "published" || !near(*got.ExpiresAt, 30) || !near(*got.PublishedAt, -20) {
		t.Errorf("extend: %+v", got)
	}
	e.exec(`UPDATE classifieds SET expires_at = NOW() - INTERVAL '1 hour', reminded_at = NOW() WHERE id = $1`, ad.ID)
	if got := e.ad(e.call(token, http.MethodGet, adPath(ownAdsPath, ad.ID, ""), nil), 200); got.Status != "archived" || got.IsVisible {
		t.Errorf("overdue: %+v", got)
	}
	if got := e.ad(own("/extend"), 200); !near(*got.PublishedAt, 0) || public() != 200 ||
		e.id(`SELECT COUNT(*) FROM classifieds WHERE id = $1 AND reminded_at IS NULL`, ad.ID) != 1 {
		t.Errorf("extend overdue: %+v", got)
	}

	// Зняте модератором, зокрема з архіву, автор сам не поверне; правка архівного — на модерацію.
	own("/withdraw")
	e.want(moderate(mod, "/unpublish", reason), 200, `"status":"rejected"`)
	e.want(own("/extend"), 409, "CLASSIFIED_STATUS")
	edit(nil)
	moderate(mod, "/publish", revision())
	own("/withdraw")
	if e.ad(edit(nil), 200).Status != "pending" {
		t.Error("edited archived ad must be moderated")
	}

	count := func(sql string) int64 { return e.id(sql, ad.ID) }
	for event, want := range map[string]int64{"PUBLISHED": 3, "REJECTED": 1, "UNPUBLISHED": 1} {
		if n := count(`SELECT COUNT(*) FROM audit_logs WHERE entity_type = 'classified' AND entity_id = $1 AND action = 'CLASSIFIED_` + event + `'`); n != want {
			t.Errorf("audit %s: %d", event, n)
		}
		if n := e.id(`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = $2 AND payload->>'title' <> ''`, author, "CLASSIFIED_"+event); n != want {
			t.Errorf("notification %s: %d", event, n)
		}
	}
	if n := count(`SELECT COUNT(*) FROM audit_logs WHERE entity_id = $1 AND action = 'CLASSIFIED_REJECTED' AND new_value->>'reason' = 'Заборонений товар'`); n != 1 {
		t.Error("audit must keep the reason")
	}

	e.want(e.call(token, http.MethodDelete, adPath(ownAdsPath, ad.ID, ""), nil), 200, "deleted")
	if n := count(`SELECT COUNT(*) FROM classified_photos WHERE classified_id = $1`); n != 0 {
		t.Errorf("photos left: %d", n)
	}

	// Видалення акаунта: оголошення ховається, контакти стираються, голоси зникають.
	moderate2 := e.addAd(author, "left", "seek", "kids", e.cityA, "published", "9 days")
	otherAd := e.addAd(e.id(`SELECT id FROM users WHERE email = $1 || '@test.local'`, e.tag+"o"), "voted", "seek", "kids", e.cityA, "published", "9 days")
	e.want(e.call(token, http.MethodPut, adPath("/api/v1/classifieds", otherAd, "/recommendation"), nil), 200, `:1`)
	e.want(e.call(admin, http.MethodDelete, fmt.Sprintf("/api/v1/admin/users/%d", author), nil), 200, "deleted")
	if n := e.id(`SELECT COUNT(*) FROM classifieds WHERE id = $1 AND status = 'archived' AND contact_text = '' AND contact_url = ''`, moderate2); n != 1 {
		t.Error("deleted account: ad must be archived without contacts")
	}
	e.want(e.call("", http.MethodGet, adPath("/api/v1/classifieds", otherAd, ""), nil), 200, `"recommendations_count":0`)
	e.exec(`DELETE FROM users WHERE id = $1`, author)
}

func TestClassifieds_dailyLimit(t *testing.T) {
	e := newAdEnv(t, nil)
	author, token := e.user("a")
	var mu sync.Mutex
	codes := map[int]int{}
	var ids []int64
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			res := e.call(token, http.MethodPost, ownAdsPath, adBody(e, nil))
			mu.Lock()
			defer mu.Unlock()
			codes[res.code]++
			if res.code == 201 {
				ids = append(ids, decodeJSON[adItem](t, res.body).ID)
			}
		})
	}
	wg.Wait()
	if codes[201] != 3 || codes[429] != 7 {
		t.Fatalf("parallel: %v", codes)
	}
	// Видалення спробу не повертає.
	for _, id := range ids {
		e.want(e.call(token, http.MethodDelete, adPath(ownAdsPath, id, ""), nil), 200, "")
	}
	res := e.call(token, http.MethodPost, ownAdsPath, adBody(e, nil))
	e.want(res, 429, "CLASSIFIED_DAILY_LIMIT")
	if !strings.Contains(string(res.body), "retry_at") || res.hdr.Get("Retry-After") == "" {
		t.Errorf("limit answer: %s %v", res.body, res.hdr)
	}
	// Через добу після найдавнішої спроби звільняється рівно одне місце.
	e.exec(`UPDATE classified_submissions SET created_at = NOW() - INTERVAL '25 hours'
		WHERE id = (SELECT MIN(id) FROM classified_submissions WHERE user_id = $1)`, author)
	e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, nil)), 201, "")
	e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, nil)), 429, "")
	_, other := e.user("o")
	e.want(e.call(other, http.MethodPost, ownAdsPath, adBody(e, nil)), 201, "")
}

func TestClassifieds_turnstile(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"success":%t}`, r.FormValue("response") == "good")
	}))
	defer cf.Close()
	e := newAdEnv(t, func(c *config.Config) { c.TurnstileSecretKey, c.TurnstileVerifyURL = "test-secret", cf.URL })
	author, token := e.user("a")
	e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, nil)), 400, "TURNSTILE_FAILED")
	e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, map[string]any{"turnstile_token": "bad"})), 400, "TURNSTILE_FAILED")
	if n := e.id(`SELECT COUNT(*) FROM classifieds WHERE user_id = $1`, author); n != 0 {
		t.Errorf("created without captcha: %d", n)
	}
	e.want(e.call(token, http.MethodPost, ownAdsPath, adBody(e, map[string]any{"turnstile_token": "good"})), 201, "")
}

func TestComplaints(t *testing.T) {
	e := newAdEnv(t, nil)
	author, authorToken := e.user("a")
	reporter, token := e.user("r")
	mod := e.moderator("m", "ROLE_MODERATOR")
	ad := e.addAd(author, "скарга", "seek", "kids", e.cityA, "published", "9 days")
	pending := e.addAd(author, "pending", "seek", "kids", e.cityA, "pending", "9 days")
	provider, _ := e.add(bizSpec{"p", "verified", "beauty", e.cityA, false})
	job := e.addJob(provider, "job", "beauty", e.cityA, "published", "9 days")
	send := func(who, kind string, id int64, reason string) smokeResp {
		return e.call(who, http.MethodPost, "/api/v1/complaints", map[string]any{"target_type": kind, "target_id": id, "reason": reason})
	}
	e.want(send("", "classified", ad, "Шахрайство"), 401, "")
	e.want(send(token, "user", ad, "Шахрайство"), 400, `"field":"target_type"`)
	e.want(send(token, "classified", ad, " "), 400, `"field":"reason"`)
	e.want(send(token, "classified", pending, "Шахрайство"), 404, "")
	e.want(send(token, "classified", 1<<50, "Шахрайство"), 404, "")
	e.want(send(token, "provider", 1<<50, "Шахрайство"), 404, "")
	e.want(send(authorToken, "classified", ad, "Шахрайство"), 403, "OWN_TARGET")

	var mu sync.Mutex
	codes := map[int]int{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			res := send(token, "classified", ad, "Шахрайство")
			mu.Lock()
			codes[res.code]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if codes[201] != 1 || codes[409] != 7 {
		t.Fatalf("parallel duplicates: %v", codes)
	}
	e.want(send(token, "classified", ad, "Ще раз"), 409, "COMPLAINT_EXISTS")
	e.want(send(token, "provider", provider, "Не відповідає"), 201, `"status":"open"`)
	e.want(send(token, "job", job, "Не відповідає"), 201, "")

	// Наявна адмінка: формат той самий, для оголошення додано target.
	type complaint struct {
		ID         int64             `json:"id"`
		ReporterID int64             `json:"reporter_id"`
		TargetType string            `json:"target_type"`
		TargetID   int64             `json:"target_id"`
		Status     string            `json:"status"`
		Target     map[string]string `json:"target"`
	}
	list := func() map[string]complaint {
		out := map[string]complaint{}
		for _, c := range decodeJSON[struct{ Items []complaint }](t, e.call(mod, http.MethodGet, "/api/v1/moderator/complaints", nil).body).Items {
			if c.ReporterID == reporter {
				out[c.TargetType] = c
			}
		}
		return out
	}
	got := list()
	if c := got["classified"]; len(got) != 3 || c.TargetID != ad || c.Target["title"] != "скарга" || c.Target["status"] != "published" || c.Target["slug"] == "" {
		t.Fatalf("complaints: %+v", got)
	}
	if got["job"].Target != nil {
		t.Error("target is only for classifieds")
	}
	// Після розгляду можна поскаржитися знову.
	path := fmt.Sprintf("/api/v1/moderator/complaints/%d", got["classified"].ID)
	e.want(e.call(mod, http.MethodPost, path, map[string]any{"status": "dismissed"}), 200, "dismissed")
	e.want(send(token, "classified", ad, "Знову"), 201, "")
	// Видалене оголошення не ламає списку скарг.
	e.want(e.call(authorToken, http.MethodDelete, adPath(ownAdsPath, ad, ""), nil), 200, "")
	if c, ok := list()["classified"]; !ok || c.Target != nil {
		t.Errorf("deleted target: %+v", c)
	}

	// Ліміт частоти живе в маршрутизаторі, тому запити йдуть в один екземпляр.
	router := e.a.Router()
	limited := 0
	for range 7 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/complaints", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code == 429 {
			limited++
		}
	}
	if limited != 2 {
		t.Errorf("rate limit: %d", limited)
	}
}

func TestClassifieds_expiry(t *testing.T) {
	e := newAdEnv(t, nil)
	author, _ := e.user("a")
	blocked, _ := e.user("b")
	e.exec(`UPDATE users SET status = 'BLOCKED' WHERE id = $1`, blocked)
	soon := e.addAd(author, "soon", "seek", "kids", e.cityA, "published", "71 hours")
	e.addAd(author, "later", "seek", "kids", e.cityA, "published", "73 hours")
	e.addAd(author, "pending", "seek", "kids", e.cityA, "pending", "1 day")
	e.addAd(blocked, "blocked", "seek", "kids", e.cityA, "published", "1 day")
	overdue := e.addAd(author, "overdue", "seek", "kids", e.cityA, "published", "-1 hour")

	db, err := postgres.Connect(context.Background(), testConfig().DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	ads := postgres.NewClassifiedRepo(db)
	var mu sync.Mutex
	mails := map[string]int{}
	var mailErr error
	run := func() {
		(&expiry.Service{
			Log: slog.New(slog.DiscardHandler),
			Kinds: []expiry.Kind{{Name: "classifieds", Claim: ads.ClaimExpiryReminder, Archive: ads.ArchiveExpired,
				Letter: func(m domain.ExpiryReminder) mailsvc.Letter {
					return mailsvc.ClassifiedExpiringLetter("", m.FirstName, m.Title, m.ExpiresAt)
				}}},
			Notified: func(context.Context, int64) {},
			SendMail: func(_ context.Context, to string, l mailsvc.Letter) error {
				mu.Lock()
				defer mu.Unlock()
				if strings.HasPrefix(to, e.tag) {
					mails[l.Subject]++
				}
				return mailErr
			},
		}).Run(context.Background())
	}
	notes := func(title string) int64 {
		return e.id(`SELECT COUNT(*) FROM notifications WHERE user_id IN ($1, $2) AND type = 'CLASSIFIED_EXPIRING' AND payload->>'title' = $3`, author, blocked, title)
	}
	// Збій пошти не дає другого нагадування, паралельні проходи — теж.
	mailErr = errors.New("smtp is down")
	run()
	mailErr = nil
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(run)
	}
	wg.Wait()
	const subject = "Термін оголошення «soon» спливає"
	if notes("soon") != 1 || mails[subject] != 1 || len(mails) != 1 || notes("later")+notes("pending")+notes("blocked")+notes("overdue") != 0 {
		t.Errorf("reminders: %d, %v", notes("soon"), mails)
	}
	if e.id(`SELECT COUNT(*) FROM classifieds WHERE id = $1 AND status = 'archived'`, overdue) != 1 ||
		e.id(`SELECT COUNT(*) FROM classifieds WHERE user_id = $1 AND status = 'published'`, author) != 2 {
		t.Error("only the overdue ad must be archived")
	}
	// Новий термін — нове нагадування.
	if err := ads.Extend(context.Background(), author, soon); err != nil {
		t.Fatal(err)
	}
	run()
	if notes("soon") != 1 {
		t.Error("extended ad must not be reminded yet")
	}
	e.exec(`UPDATE classifieds SET expires_at = NOW() + INTERVAL '1 day' WHERE id = $1`, soon)
	run()
	run()
	if notes("soon") != 2 || mails[subject] != 2 {
		t.Errorf("new term: %d, %v", notes("soon"), mails)
	}
}
