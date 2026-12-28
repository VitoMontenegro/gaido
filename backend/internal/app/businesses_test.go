package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/config"
)

// bizEnv — застосунок, власні міста та прибирання за собою. Назви всіх бізнесів
// містять tag, тому наявні в БД дані на результат не впливають.
type bizEnv struct {
	t            *testing.T
	a            *app.App
	db           *pgxpool.Pool
	tag          string
	region       int64
	cityA, cityB int64
	slugA, slugB string
}

type bizItem struct {
	ID              int64             `json:"id"`
	Slug            string            `json:"slug"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	CoverURL        string            `json:"cover_url"`
	Category        map[string]string `json:"category"`
	CityName        string            `json:"city_name"`
	CitySlug        string            `json:"city_slug"`
	CountryName     string            `json:"country_name"`
	CountrySlug     string            `json:"country_slug"`
	IsVerified      bool              `json:"is_verified"`
	IsOnline        bool              `json:"is_online"`
	JobsCount       int               `json:"jobs_count"`
	DistanceKm      *float64          `json:"distance_km"`
	ContactChannels []string          `json:"contact_channels"`
}

type bizList struct {
	Items []bizItem `json:"items"`
	Total int       `json:"total"`
}

func newBizEnv(t *testing.T, change func(*config.Config)) *bizEnv {
	t.Helper()
	cfg := testConfig()
	cfg.MediaStoragePath = t.TempDir()
	cfg.TurnstileSecretKey = ""
	if change != nil {
		change(&cfg)
	}
	a := newTestAppWithConfig(t, cfg)
	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	e := &bizEnv{t: t, a: a, db: db, tag: fmt.Sprintf("biz%d", time.Now().UnixNano())}
	e.slugA, e.slugB = e.tag+"-a", e.tag+"-b"
	country := e.id(`INSERT INTO countries (slug, name) VALUES ($1, 'Тест') RETURNING id`, e.tag)
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = db.Exec(ctx, `DELETE FROM jobs WHERE company = $1`, e.tag)
		_, _ = db.Exec(ctx, `DELETE FROM profile_slug_aliases WHERE space = 'provider' AND profile_id IN (
			SELECT p.id FROM providers p JOIN users u ON u.id = p.user_id WHERE u.email LIKE $1 || '%')`, e.tag)
		_, _ = db.Exec(ctx, `DELETE FROM users WHERE email LIKE $1 || '%'`, e.tag)
		_, _ = db.Exec(ctx, `DELETE FROM countries WHERE id = $1`, country)
		db.Close()
	})
	e.region = e.id(`INSERT INTO regions (country_id, slug, name) VALUES ($1, $2, 'Тест') RETURNING id`, country, e.tag)
	city := `INSERT INTO cities (country_id, region_id, slug, name, latitude, longitude) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	// Середина океану: інших бізнесів поруч немає.
	e.cityA = e.id(city, country, e.region, e.slugA, "Місто А", -40.0, -120.0)
	e.cityB = e.id(city, country, e.region, e.slugB, "Місто Б", -41.0, -120.0) // ~111 км
	return e
}

func (e *bizEnv) id(sql string, args ...any) int64 {
	e.t.Helper()
	var id int64
	if err := e.db.QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func (e *bizEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

type bizSpec struct {
	name, status, category string
	city                   int64
	online                 bool
}

// add створює бізнес напряму в БД.
func (e *bizEnv) add(s bizSpec) (providerID, offeringID int64) {
	e.t.Helper()
	n := e.id(`SELECT COUNT(*) FROM users WHERE email LIKE $1 || '%'`, e.tag)
	slug := fmt.Sprintf("%s_%d", e.tag, n)
	uid := e.id(`INSERT INTO users (email, login, password_hash) VALUES ($1 || '@test.local', $1, 'x') RETURNING id`, slug)
	providerID = e.id(`INSERT INTO providers (user_id, website_slug, display_name, status, primary_city_id, phone, telegram)
		VALUES ($1, $2, $3, $4, $5, '+4930111222', '@secretnick') RETURNING id`, uid, slug, e.tag+" "+s.name, s.status, s.city)
	offeringID = e.offering(providerID, s.category, "published", s.online)
	return providerID, offeringID
}

func (e *bizEnv) offering(providerID int64, category, status string, online bool) int64 {
	e.t.Helper()
	formats := []string{"on_site"}
	if online {
		formats = append(formats, "online")
	}
	return e.id(`INSERT INTO service_offerings (provider_id, category_id, title, slug, formats, status)
		SELECT $1, id, 'Послуга', 's' || (SELECT COUNT(*) FROM service_offerings WHERE provider_id = $1), $3, $4
		FROM service_categories WHERE slug = $2 RETURNING id`, providerID, category, formats, status)
}

func (e *bizEnv) list(query string) bizList {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, http.MethodGet, "/api/v1/businesses?q="+e.tag+"&"+query, nil, "", nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("list %s: %d %s", query, res.code, res.body)
	}
	for _, secret := range []string{"+4930111222", "secretnick"} {
		if bytes.Contains(res.body, []byte(secret)) {
			e.t.Fatalf("contacts leaked: %s", res.body)
		}
	}
	return decodeJSON[bizList](e.t, res.body)
}

func (e *bizEnv) names(query string) []string {
	e.t.Helper()
	l := e.list(query)
	out := []string{}
	for _, it := range l.Items {
		out = append(out, strings.TrimPrefix(it.Name, e.tag+" "))
	}
	if len(out) != l.Total {
		e.t.Fatalf("%s: total %d, items %v", query, l.Total, out)
	}
	return out
}

func (e *bizEnv) submit(token string, change map[string]any) smokeResp {
	e.t.Helper()
	body := map[string]any{
		"name": e.tag + " Салон", "category": "beauty", "city_id": e.cityA, "description": "Стрижки та манікюр",
		"phone": "+4930111222", "telegram": "@secretnick", "formats": []string{"on_site"},
	}
	for k, v := range change {
		body[k] = v
	}
	return smokeRequest(e.t, e.a, http.MethodPost, "/api/v1/account/provider/submit", body, token, nil)
}

func TestBusinesses_filtersAndSorting(t *testing.T) {
	e := newBizEnv(t, nil)
	p1, _ := e.add(bizSpec{"verified", "verified", "beauty", e.cityA, false})
	p2, _ := e.add(bizSpec{"online", "moderation", "health", e.cityB, true})
	p3, _ := e.add(bizSpec{"plain", "moderation", "beauty", e.cityB, false})
	for i, id := range []int64{p1, p2, p3} {
		e.exec(`UPDATE providers SET created_at = NOW() - make_interval(days => $2) WHERE id = $1`, id, 3-i)
	}
	// Друга послуга не дублює картку, а бізнес стає видимим і в її категорії.
	e.offering(p1, "health", "published", false)
	e.exec(`INSERT INTO jobs (provider_id, title, company, status) VALUES ($1, 'Майстер', $2, 'published'), ($1, 'Чернетка', $2, 'draft'), ($3, 'Архів', $2, 'archived')`, p1, e.tag, p2)
	e.exec(`UPDATE providers SET profession = '100%_ручна робота' WHERE id = $1`, p3)

	cases := []struct{ query, want string }{
		{"", "verified,plain,online"},
		{"sort=new", "plain,online,verified"},
		{"category=beauty", "verified,plain"},
		{"category=health", "verified,online"},
		{"category=nope", ""},
		{"city=" + e.slugA, "verified"},
		{"city=nope", ""},
		{fmt.Sprintf("city_id=%d", e.cityB), "plain,online"},
		{fmt.Sprintf("region_id=%d&sort=new", e.region), "plain,online,verified"},
		{"verified=1", "verified"},
		{"online=1", "online"},
		{"jobs=1", "verified"},
		{"category=beauty&city=" + e.slugB, "plain"},
		{"sort=nearest&lat=-41&lng=-120", "plain,online,verified"},
		{"sort=nearest&city=" + e.slugA, "verified"},
		{"lat=-40&lng=-120&radius_km=50", "verified"},
		{"lat=-40&lng=-120&radius_km=200&sort=new", "plain,online,verified"},
		{"city=" + e.slugA + "&radius_km=200&sort=new", "plain,online,verified"},
		{"city=" + e.slugA + "&radius_km=50", "verified"},
		{"lat=NaN&lng=x&radius_km=50&sort=new", "plain,online,verified"},
	}
	for _, tc := range cases {
		if got := strings.Join(e.names(tc.query), ","); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.query, got, tc.want)
		}
	}

	first := e.list("lat=-40&lng=-120&sort=nearest").Items[0]
	if first.DistanceKm == nil || *first.DistanceKm > 0.1 || first.JobsCount != 1 || !first.IsVerified || first.IsOnline ||
		first.CitySlug != e.slugA || first.Category["slug"] != "beauty" || first.Category["name"] == "" ||
		!slices.Equal(first.ContactChannels, []string{"phone", "telegram"}) {
		t.Errorf("card: %+v", first)
	}

	search := func(q string) int {
		res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/businesses?city="+e.slugB+"&q="+url.QueryEscape(q), nil, "", nil)
		return decodeJSON[bizList](t, res.body).Total
	}
	if search("100%_ручна") != 1 || search("100__ручна") != 0 || search("місто б") != 2 || search("'; DROP") != 0 {
		t.Error("search must match city names and escape wildcards")
	}
}

func TestBusinesses_pagination(t *testing.T) {
	e := newBizEnv(t, nil)
	for i := range 7 {
		e.add(bizSpec{fmt.Sprint(i), "moderation", "beauty", e.cityA, false})
	}
	// Однакова дата: порядок має лишатися стабільним.
	e.exec(`UPDATE providers SET created_at = '2026-01-01' WHERE display_name LIKE $1 || '%'`, e.tag)
	for _, sort := range []string{"recommended", "new", "nearest&lat=-40&lng=-120"} {
		seen := map[int64]bool{}
		for offset := 0; offset < 7; offset += 3 {
			page := e.list(fmt.Sprintf("limit=3&offset=%d&sort=%s", offset, sort))
			if want := min(3, 7-offset); page.Total != 7 || len(page.Items) != want {
				t.Fatalf("%s offset %d: total %d, items %d", sort, offset, page.Total, len(page.Items))
			}
			for _, it := range page.Items {
				if seen[it.ID] {
					t.Fatalf("%s: business %d repeated", sort, it.ID)
				}
				seen[it.ID] = true
			}
		}
	}
	if page := e.list("offset=100"); page.Total != 7 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("offset past the end: %+v", page)
	}
}

func TestBusinesses_visibility(t *testing.T) {
	e := newBizEnv(t, nil)
	p, o := e.add(bizSpec{"x", "moderation", "beauty", e.cityA, false})
	count := func() int {
		res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/categories", nil, "", nil)
		for _, c := range decodeJSON[struct {
			Items []struct {
				Slug  string `json:"slug"`
				Count *int   `json:"count"`
			} `json:"items"`
		}](t, res.body).Items {
			if c.Slug == "beauty" && c.Count != nil {
				return *c.Count
			}
		}
		t.Fatalf("no count for beauty: %s", res.body)
		return 0
	}
	base := count()
	for status, visible := range map[string]bool{"new": false, "need_info": false, "blocked": false, "moderation": true, "verified": true} {
		e.exec(`UPDATE providers SET status = $2 WHERE id = $1`, p, status)
		if got := e.list("").Total == 1; got != visible {
			t.Errorf("status %s: visible %v", status, got)
		}
		if got := count() == base; got != visible {
			t.Errorf("status %s: counted %v", status, got)
		}
	}
	e.exec(`UPDATE providers SET status = 'verified' WHERE id = $1`, p)
	for _, status := range []string{"draft", "rejected"} {
		e.exec(`UPDATE service_offerings SET status = $2 WHERE id = $1`, o, status)
		if e.list("").Total != 0 {
			t.Errorf("offering %s must hide the business", status)
		}
	}
	hidden := e.id(`INSERT INTO service_categories (slug, name, is_active) VALUES ($1, 'Тест', FALSE) RETURNING id`, e.tag)
	t.Cleanup(func() { // раніше за прибирання bizEnv, тому спершу послуга
		e.exec(`DELETE FROM service_offerings WHERE id = $1`, o)
		e.exec(`DELETE FROM service_categories WHERE id = $1`, hidden)
	})
	e.exec(`UPDATE service_offerings SET status = 'published', category_id = $2 WHERE id = $1`, o, hidden)
	if e.list("").Total != 0 {
		t.Error("inactive category must hide the business")
	}
}

func TestBusinesses_mapPoints(t *testing.T) {
	e := newBizEnv(t, nil)
	p, _ := e.add(bizSpec{"map", "verified", "beauty", e.cityA, false})
	e.add(bizSpec{"nopoint", "moderation", "health", e.cityB, false})
	for _, v := range []string{"exact", "district", "hidden"} {
		e.exec(`INSERT INTO service_points (provider_id, label, address_text, address_visibility, latitude, longitude, city_id)
			VALUES ($1, 'Street 5 ' || $2::text, 'Street 5', $2, -40.05, -120.05, $3)`, p, v, e.cityA)
	}
	get := func(query string) (map[string]map[string]any, string) {
		res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/businesses/map-points?q="+e.tag+"&"+query, nil, "", nil)
		if res.code != http.StatusOK {
			t.Fatalf("map points: %d %s", res.code, res.body)
		}
		out := map[string]map[string]any{}
		for _, it := range decodeJSON[struct {
			Items []map[string]any `json:"items"`
		}](t, res.body).Items {
			key, _ := it["precision"].(string)
			if it["point_id"].(float64) == 0 {
				key = "nopoint"
			}
			out[key] = it
		}
		return out, string(res.body)
	}
	pts, raw := get("")
	if len(pts) != 4 || pts["exact"]["lat"] != -40.05 || pts["approximate"]["lat"] == -40.05 ||
		pts["city"]["lat"] != -40.0 || pts["nopoint"]["lat"] != -41.0 {
		t.Fatalf("points: %s", raw)
	}
	if strings.Contains(raw, "Street 5 district") || strings.Contains(raw, "Street 5 hidden") {
		t.Fatalf("address leaked: %s", raw)
	}
	if pts, raw = get("category=health"); len(pts) != 1 || pts["nopoint"] == nil {
		t.Fatalf("filters must apply to the map: %s", raw)
	}
	// Відстань теж не видає приховану адресу.
	e.exec(`UPDATE service_points SET is_active = (address_visibility = 'hidden') WHERE provider_id = $1`, p)
	if d := e.list("category=beauty&lat=-40.05&lng=-120.05").Items[0].DistanceKm; d == nil || *d < 5 {
		t.Fatalf("distance reveals a hidden address: %v", d)
	}
}

func TestBusinesses_submit(t *testing.T) {
	e := newBizEnv(t, nil)
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	owner := func() map[string]any {
		res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/account/provider", nil, token, nil)
		return decodeJSON[map[string]any](t, res.body)
	}

	if res := e.submit("", nil); res.code != http.StatusUnauthorized {
		t.Fatalf("guest: %d", res.code)
	}
	photo := uploadBusinessPhoto(t, e.a, token, "image/png", testPNG(t))
	if photo.code != http.StatusCreated {
		t.Fatalf("upload before role: %d %s", photo.code, photo.body)
	}
	key := decodeJSON[map[string]string](t, photo.body)["public_key"]
	if res := uploadBusinessPhoto(t, e.a, token, "application/pdf", []byte("%PDF-1.4 test")); res.code != http.StatusBadRequest {
		t.Fatalf("pdf upload: %d", res.code)
	}
	for _, bad := range []map[string]any{{"category": "tech"}, {"city_id": 1 << 40}, {"website": "javascript:alert(1)"}} {
		if res := e.submit(token, bad); res.code != http.StatusBadRequest {
			t.Fatalf("%v: %d %s", bad, res.code, res.body)
		}
	}
	if owner()["profile"] != nil {
		t.Fatal("rejected form must not create a profile")
	}

	res := e.submit(token, map[string]any{"photos": []string{key}, "website": "example.com"})
	if res.code != http.StatusCreated {
		t.Fatalf("submit: %d %s", res.code, res.body)
	}
	created := decodeJSON[map[string]any](t, res.body)
	if created["status"] != "moderation" || created["is_visible"] != true {
		t.Fatalf("submit: %s", res.body)
	}
	item := e.list("").Items[0]
	if item.CoverURL != key || item.IsVerified || item.Slug != created["slug"] || item.Description != "Стрижки та манікюр" {
		t.Fatalf("card: %+v", item)
	}
	slug := item.Slug
	res = smokeRequest(t, e.a, http.MethodGet, "/api/v1/providers/"+slug, nil, "", nil)
	pub := decodeJSON[map[string]any](t, res.body)
	if res.code != 200 || len(pub["photos"].([]any)) != 1 || pub["city_slug"] != e.slugA || pub["category"].(map[string]any)["slug"] != "beauty" ||
		strings.Contains(string(res.body), "secretnick") {
		t.Fatalf("public profile: %d %s", res.code, res.body)
	}
	acc := owner()
	if acc["profile"] == nil || acc["is_visible"] != true || len(acc["photos"].([]any)) != 1 {
		t.Fatalf("account: %v", acc)
	}

	// Порожні поля очищають значення; «Перевірено» й адреса зберігаються, послуга не дублюється.
	e.exec(`UPDATE providers SET status = 'verified' WHERE website_slug = $1`, slug)
	res = e.submit(token, map[string]any{"name": e.tag + " Нова назва", "description": "", "telegram": "", "category": "health"})
	if res.code != http.StatusOK || decodeJSON[map[string]any](t, res.body)["status"] != "verified" {
		t.Fatalf("resubmit: %d %s", res.code, res.body)
	}
	l := e.list("")
	item = l.Items[0]
	if l.Total != 1 || item.Slug != slug || item.Name != e.tag+" Нова назва" || item.Description != "" || item.CoverURL != "" ||
		item.Category["slug"] != "health" || !slices.Equal(item.ContactChannels, []string{"phone"}) {
		t.Fatalf("after resubmit: %+v", l)
	}
	if n := e.id(`SELECT COUNT(*) FROM service_offerings WHERE provider_id = $1`, item.ID); n != 1 {
		t.Fatalf("offerings = %d", n)
	}
	if n := e.id(`SELECT COUNT(*) FROM profile_slug_aliases WHERE space = 'provider' AND profile_id = $1 AND is_current`, item.ID); n != 1 {
		t.Fatalf("current aliases = %d", n)
	}

	// Відхилену модератором послугу повторна відправка не публікує.
	e.exec(`UPDATE service_offerings SET status = 'rejected' WHERE provider_id = $1`, item.ID)
	if res = e.submit(token, nil); res.code != http.StatusOK || decodeJSON[map[string]any](t, res.body)["is_visible"] != false || e.list("").Total != 0 {
		t.Fatalf("rejected offering: %d %s", res.code, res.body)
	}
	e.exec(`UPDATE service_offerings SET status = 'published' WHERE provider_id = $1`, item.ID)

	// blocked не знімається повторною відправкою, дані не змінюються.
	e.exec(`UPDATE providers SET status = 'blocked' WHERE id = $1`, item.ID)
	res = e.submit(token, map[string]any{"name": e.tag + " обхід"})
	if res.code != http.StatusForbidden || !bytes.Contains(res.body, []byte("PROVIDER_BLOCKED")) {
		t.Fatalf("blocked: %d %s", res.code, res.body)
	}
	if n := e.id(`SELECT COUNT(*) FROM providers WHERE id = $1 AND status = 'blocked' AND display_name NOT LIKE '%обхід'`, item.ID); n != 1 {
		t.Fatal("blocked profile was changed")
	}
	if res := uploadBusinessPhoto(t, e.a, token, "image/png", testPNG(t)); res.code != http.StatusForbidden {
		t.Fatalf("blocked upload: %d", res.code)
	}

	// Зняту адміністратором роль відправка не повертає.
	e.exec(`UPDATE providers SET status = 'moderation' WHERE id = $1`, item.ID)
	e.exec(`UPDATE users SET roles = array_remove(roles, 'ROLE_PROVIDER'), revoked_roles = '{ROLE_PROVIDER}' WHERE id = (SELECT user_id FROM providers WHERE id = $1)`, item.ID)
	if res = e.submit(token, nil); res.code != http.StatusForbidden || !bytes.Contains(res.body, []byte("ROLE_REVOKED")) {
		t.Fatalf("revoked role: %d %s", res.code, res.body)
	}
}

// Рядок providers без ролі автора (так виглядає перевізник): кабінет віддає чернетку,
// щоб форма бізнесу відкрилася заповненою й не стерла спільні контакти.
func TestProviderAccount_draftWithoutRole(t *testing.T) {
	e := newBizEnv(t, nil)
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	e.exec(`INSERT INTO providers (user_id, website_slug, display_name, status, phone, primary_city_id)
		SELECT id, $1::text, $1::text, 'new', '+4930999888', $2 FROM users WHERE email LIKE $1::text || '%'`, e.tag+"u", e.cityA)
	res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/account/provider", nil, token, nil)
	acc := decodeJSON[map[string]any](t, res.body)
	draft, _ := acc["draft"].(map[string]any)
	if res.code != 200 || acc["profile"] != nil || draft == nil {
		t.Fatalf("account: %d %s", res.code, res.body)
	}
	profile := draft["profile"].(map[string]any)
	if profile["phone"] != "+4930999888" || draft["city_slug"] != e.slugA {
		t.Fatalf("draft: %s", res.body)
	}
}

func TestBusinesses_submitParallel(t *testing.T) {
	e := newBizEnv(t, nil)
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	codes := make(chan int, 4)
	for range cap(codes) {
		go func() { codes <- e.submit(token, nil).code }()
	}
	created := 0
	for range cap(codes) {
		switch code := <-codes; code {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Errorf("parallel submit: %d", code)
		}
	}
	if created != 1 || e.list("").Total != 1 {
		t.Fatalf("created %d times", created)
	}
}

func TestBusinesses_turnstile(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.FormValue("response") {
		case "good":
			_, _ = w.Write([]byte(`{"success":true}`))
		case "down":
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
		}
	}))
	defer cf.Close()
	e := newBizEnv(t, func(c *config.Config) {
		c.TurnstileSecretKey, c.TurnstileVerifyURL = "test-secret", cf.URL
	})
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	for _, tc := range []struct {
		token, code string
		status      int
	}{{"", "TURNSTILE_FAILED", 400}, {"bad", "TURNSTILE_FAILED", 400}, {"down", "TURNSTILE_UNAVAILABLE", 503}} {
		res := e.submit(token, map[string]any{"turnstile_token": tc.token})
		if res.code != tc.status || !bytes.Contains(res.body, []byte(tc.code)) {
			t.Fatalf("token %q: %d %s", tc.token, res.code, res.body)
		}
	}
	if e.list("").Total != 0 {
		t.Fatal("rejected captcha must not create a business")
	}
	if res := e.submit(token, map[string]any{"turnstile_token": "good"}); res.code != http.StatusCreated {
		t.Fatalf("valid token: %d %s", res.code, res.body)
	}
}

func TestProviderAccount_foreignOwner(t *testing.T) {
	e := newBizEnv(t, nil)
	victim, victimOffering := e.add(bizSpec{"victim", "verified", "beauty", e.cityA, false})
	point := `INSERT INTO service_points (provider_id, label, latitude, longitude) VALUES ($1, 'p', -40, -120) RETURNING id`
	victimPoint := e.id(point, victim)
	victimZone := e.id(`INSERT INTO service_zones (provider_id, offering_id, zone_type, label) VALUES ($1, $2, 'city', 'своя') RETURNING id`, victim, victimOffering)

	token, _ := registerUser(t, e.a, e.tag+"u", false)
	mine := decodeJSON[struct {
		ID         int64 `json:"id"`
		OfferingID int64 `json:"offering_id"`
	}](t, e.submit(token, nil).body)
	myPoint := e.id(point, mine.ID)

	post := func(path string, body map[string]any) int {
		return smokeRequest(t, e.a, http.MethodPost, "/api/v1/account/provider/"+path, body, token, nil).code
	}
	for _, body := range []map[string]any{
		{"offering_id": victimOffering, "point_id": myPoint},
		{"offering_id": mine.OfferingID, "point_id": victimPoint},
		{"offering_id": victimOffering, "point_id": victimPoint},
	} {
		if code := post("offering-points", body); code != http.StatusNotFound {
			t.Errorf("link %v: %d", body, code)
		}
	}
	if n := e.id(`SELECT COUNT(*) FROM offering_points WHERE offering_id = $1 OR point_id = $2`, victimOffering, victimPoint); n != 0 {
		t.Fatalf("foreign links created: %d", n)
	}
	own := map[string]any{"offering_id": mine.OfferingID, "point_id": myPoint}
	if post("offering-points", own) != http.StatusOK || post("offering-points", own) != http.StatusOK {
		t.Error("owner must be able to link, repeatedly")
	}

	if code := post("zones", map[string]any{"id": victimZone, "zone_type": "city", "label": "чужа"}); code != http.StatusNotFound {
		t.Errorf("foreign zone update: %d", code)
	}
	if code := post("zones", map[string]any{"offering_id": victimOffering, "zone_type": "city"}); code != http.StatusNotFound {
		t.Errorf("zone on a foreign offering: %d", code)
	}
	if n := e.id(`SELECT COUNT(*) FROM service_zones WHERE offering_id = $1 AND label = 'своя'`, victimOffering); n != 1 {
		t.Fatal("foreign zone was changed")
	}
	if post("zones", map[string]any{"offering_id": mine.OfferingID, "zone_type": "city", "label": "a"}) != http.StatusOK {
		t.Error("owner must be able to create a zone")
	}
	myZone := e.id(`SELECT id FROM service_zones WHERE provider_id = $1`, mine.ID)
	if post("zones", map[string]any{"id": myZone, "zone_type": "city", "label": "b"}) != http.StatusOK {
		t.Error("owner must be able to update a zone")
	}
}

// Старі /discover* мають віддавати рівно ті самі поля.
func TestDiscover_formatUnchanged(t *testing.T) {
	e := newBizEnv(t, nil)
	p, o := e.add(bizSpec{"old", "verified", "beauty", e.cityA, false})
	pt := e.id(`INSERT INTO service_points (provider_id, label, latitude, longitude) VALUES ($1, 'p', -40, -120) RETURNING id`, p)
	e.exec(`INSERT INTO offering_points (offering_id, point_id) VALUES ($1, $2)`, o, pt)
	for path, want := range map[string]string{
		"/api/v1/discover":            "category_name,category_slug,city_name,contacts_unlocked,description,distance_km,formats,has_availability,has_verified_docs,id,languages,point_district,point_label,provider,rating_avg,rating_count,service_name,slug,title",
		"/api/v1/discover/map-points": "category,category_name,city_name,label,lat,lng,offering_id,point_id,provider_id,provider_name,provider_slug,title",
	} {
		res := smokeRequest(t, e.a, http.MethodGet, path+"?q="+e.tag, nil, "", nil)
		items := decodeJSON[struct {
			Items []map[string]json.RawMessage `json:"items"`
		}](t, res.body).Items
		if len(items) != 1 {
			t.Fatalf("%s: %s", path, res.body)
		}
		keys := []string{}
		for k := range items[0] {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if got := strings.Join(keys, ","); got != want {
			t.Errorf("%s:\n got %s\nwant %s", path, got, want)
		}
	}
}

// Приховані адреси не потрапляють у відкриті відповіді; власник бачить свої точки повністю.
func TestPublicPoints_hideAddress(t *testing.T) {
	e := newBizEnv(t, nil)
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	mine := decodeJSON[struct {
		ID         int64  `json:"id"`
		OfferingID int64  `json:"offering_id"`
		Slug       string `json:"slug"`
	}](t, e.submit(token, nil).body)
	pt := e.id(`INSERT INTO service_points (provider_id, label, address_text, district, latitude, longitude, city_id)
		VALUES ($1, 'Street 5', 'Street 5', 'Center', -40.05, -120.05, $2) RETURNING id`, mine.ID, e.cityA)
	e.exec(`INSERT INTO offering_points (offering_id, point_id) VALUES ($1, $2)`, mine.OfferingID, pt)
	near := "&lat=-40.05&lng=-120.05&radius_km="
	paths := []string{
		"/api/v1/providers/" + mine.Slug,
		"/api/v1/discover?q=" + e.tag,
		"/api/v1/discover?q=" + e.tag + near + "50",
		"/api/v1/discover/map-points?q=" + e.tag,
		"/api/v1/businesses/map-points?q=" + e.tag,
	}
	for _, tc := range []struct {
		visibility, coord string
		exact             bool
	}{{"exact", "-40.05,", true}, {"district", "-40.047", false}, {"hidden", "-40,", false}} {
		e.exec(`UPDATE service_points SET address_visibility = $2 WHERE id = $1`, pt, tc.visibility)
		for _, path := range paths {
			body := string(smokeRequest(t, e.a, http.MethodGet, path, nil, "", nil).body)
			if !strings.Contains(body, e.tag) {
				t.Fatalf("%s %s: business missing: %s", tc.visibility, path, body)
			}
			if got := strings.Contains(body, "Street 5"); got != tc.exact {
				t.Errorf("%s %s: address shown = %v: %s", tc.visibility, path, got, body)
			}
			if tc.visibility == "hidden" && strings.Contains(body, "Center") {
				t.Errorf("%s: district of a hidden point leaked", path)
			}
			if !strings.Contains(path, "/discover?") && !strings.Contains(body, tc.coord) {
				t.Errorf("%s %s: want %s in %s", tc.visibility, path, tc.coord, body)
			}
		}
	}
	// Точка прихована: ні радіус, ні відстань не видають її місця.
	found := func(radius string) []map[string]any {
		res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/discover?q="+e.tag+near+radius, nil, "", nil)
		return decodeJSON[struct {
			Items []map[string]any `json:"items"`
		}](t, res.body).Items
	}
	if len(found("2")) != 0 {
		t.Error("radius search reveals a hidden address")
	}
	if items := found("50"); len(items) != 1 || items[0]["distance_km"].(float64) < 5 {
		t.Errorf("distance reveals a hidden address: %v", items)
	}
	for _, path := range []string{"/api/v1/providers/" + mine.Slug, "/api/v1/account/provider"} {
		if res := smokeRequest(t, e.a, http.MethodGet, path, nil, token, nil); !bytes.Contains(res.body, []byte("Street 5")) {
			t.Errorf("owner must see the full address: %s", res.body)
		}
	}
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func uploadBusinessPhoto(t *testing.T, a *app.App, token, mime string, data []byte) smokeResp {
	t.Helper()
	return uploadPhotoTo(t, a, "/api/v1/account/provider/media", token, mime, data)
}

func uploadPhotoTo(t *testing.T, a *app.App, path, token, mime string, data []byte) smokeResp {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="file"; filename="photo"`}, "Content-Type": {mime},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, req)
	return smokeResp{code: rec.Code, body: rec.Body.Bytes(), hdr: rec.Header()}
}
