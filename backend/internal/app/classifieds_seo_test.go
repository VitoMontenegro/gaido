package app_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/config"
)

func newForumSEOEnv(t *testing.T) *bizEnv {
	return newAdEnv(t, func(c *config.Config) {
		c.PublicBaseURL = "https://seo.test"
		c.SiteIndexable = true
	})
}

func (e *bizEnv) sitemap() string {
	return string(smokeRequest(e.t, e.a, http.MethodGet, "/sitemap.xml", nil, "", nil).body)
}

func TestServicesSEO_forum(t *testing.T) {
	e := newForumSEOEnv(t)
	author, _ := e.user("a")
	e.exec(`UPDATE users SET first_name = 'Секретна', last_name = 'Прихована' WHERE id = $1`, author)
	ad := e.addAd(author, "Velosyped", "sell", "kids", e.cityA, "published", "10 days")
	e.exec(`UPDATE classifieds SET description = 'Перший <b>рядок</b>' || E'\n' || 'другий', price = 120.5 WHERE id = $1`, ad)
	e.exec(`INSERT INTO classified_photos (classified_id, sort_order, storage_key) VALUES ($1, 0, 'abc.jpg')`, ad)
	e.addAd(author, "Knyha", "give", "other", e.cityA, "published", "10 days")
	e.addAd(author, "Kimnata", "seek", "housing", e.cityA, "published", "10 days")
	ref := fmt.Sprintf("/forum/ogoloshennia/velosyped-%d", ad)

	// Тексти унікальні, крихти є, іншої розмітки немає.
	seen := map[string]string{}
	for _, path := range []string{"/forum", "/forum/shukaiu", "/forum/daruiu", "/forum/prodam", "/forum/pravyla", ref} {
		p, raw := e.page("/servis" + path)
		ld := jsonLD(t, p)
		if !p.Found || p.NoIndex || p.Canonical != seoBase+path || len(p.CrawlBody.Paragraphs) == 0 || ld["BreadcrumbList"] == nil || len(ld) != 1 {
			t.Fatalf("%s: %s", path, raw)
		}
		if n := len([]rune(p.Description)); n == 0 || n > 160 {
			t.Errorf("%s: description %d runes", path, n)
		}
		for _, v := range []string{p.Title, p.Description, p.CrawlBody.H1, strings.Join(p.CrawlBody.Paragraphs, " ")} {
			if prev, ok := seen[v]; ok {
				t.Errorf("%s repeats text of %s: %q", path, prev, v)
			}
			seen[v] = path
		}
		if strings.ContainsAny(p.Title+p.Description+p.CrawlBody.H1, "'’`") {
			t.Errorf("%s: apostrophe must be ʼ", path)
		}
		for _, secret := range []string{"secret.example", "Секретна", "Прихована", "javascript:"} {
			if strings.Contains(raw, secret) {
				t.Errorf("%s leaked %s: %s", path, secret, raw)
			}
		}
		if listed := strings.Contains(raw, ref); listed != (path == "/forum" || path == "/forum/prodam" || path == ref) {
			t.Errorf("%s: link to the ad = %v", path, listed)
		}
	}

	page, raw := e.page("/servis" + ref)
	if !strings.HasPrefix(page.Title, "Продам: Velosyped, Місто А") || !strings.Contains(page.Description, "120.5 EUR") ||
		page.CrawlBody.H1 != "Velosyped" || !strings.Contains(raw, "https://seo.test/api/v1/media/public/abc.jpg") {
		t.Errorf("ad: %s", raw)
	}
	for _, other := range []string{fmt.Sprint(ad), fmt.Sprintf("old-name-%d", ad)} {
		if wrong, _ := e.page("/servis/forum/ogoloshennia/" + other); wrong.Canonical != page.Canonical {
			t.Errorf("%s: canonical %q", other, wrong.Canonical)
		}
	}
	e.exec(`UPDATE classifieds SET title = 'Продам Velosyped' WHERE id = $1`, ad)
	if p, _ := e.page(fmt.Sprintf("/servis/forum/ogoloshennia/%d", ad)); !strings.HasPrefix(p.Title, "Продам Velosyped, ") {
		t.Errorf("rubric is repeated: %q", p.Title)
	}
	e.exec(`UPDATE classifieds SET title = 'Velosyped' WHERE id = $1`, ad)

	for _, path := range []string{"/servis/forum/nope", "/servis/forum/ogoloshennia", "/servis/forum/ogoloshennia/x",
		"/servis/forum/ogoloshennia/x-999999999999", ("/servis" + ref) + "/x", "/servis/forum/prodam/x"} {
		if p, raw := e.page(path); p.Found || !p.NoIndex {
			t.Errorf("%s must be unknown: %s", path, raw)
		}
	}
	if p, _ := e.page("/servis/account/ogoloshennia"); !p.NoIndex {
		t.Error("the cabinet must not be indexed")
	}

	xml := e.sitemap()
	for _, loc := range []string{"/forum<", "/forum/shukaiu<", "/forum/daruiu<", "/forum/prodam<", "/forum/pravyla<", ref + "<"} {
		if !strings.Contains(xml, seoBase+loc) {
			t.Errorf("sitemap misses %s", loc)
		}
	}
	if strings.Contains(xml, "/servis/account<") || strings.Contains(xml, "/account/") {
		t.Error("sitemap must not list the cabinet")
	}

	// Відповідь не кешується: щойно оголошення сховане, сторінки немає, і вона нічого не розкриває.
	hide := func(name, change, restore string, id int64) {
		t.Helper()
		e.exec(change, id)
		p, raw := e.page("/servis" + ref)
		if p.Found || !p.NoIndex || len(p.JsonLd) != 0 || p.Canonical != "" ||
			strings.Contains(raw, "Velosyped") || strings.Contains(raw, "Перший") || strings.Contains(raw, "secret") {
			t.Errorf("%s: %s", name, raw)
		}
		if strings.Contains(e.sitemap(), ref+"<") {
			t.Errorf("%s: still in sitemap", name)
		}
		if _, raw := e.page("/servis/forum"); strings.Contains(raw, "Velosyped") {
			t.Errorf("%s: still in the list", name)
		}
		e.exec(restore, id)
		if p, raw := e.page("/servis" + ref); !p.Found {
			t.Errorf("%s restored: %s", name, raw)
		}
	}
	back := `UPDATE classifieds SET status = 'published' WHERE id = $1`
	hide("expired", `UPDATE classifieds SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`,
		`UPDATE classifieds SET expires_at = NOW() + INTERVAL '1 day' WHERE id = $1`, ad)
	for _, status := range []string{"pending", "rejected", "archived"} {
		hide(status, `UPDATE classifieds SET status = '`+status+`' WHERE id = $1`, back, ad)
	}
	hide("blocked author", `UPDATE users SET status = 'BLOCKED' WHERE id = $1`, `UPDATE users SET status = 'ACTIVE' WHERE id = $1`, author)
	hide("deleted author", `UPDATE users SET deleted_at = NOW() WHERE id = $1`, `UPDATE users SET deleted_at = NULL WHERE id = $1`, author)

	res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/seo/page-meta?host=gaido-ua.com&path=%2Fservis%2Fforum%2Fprodam", nil, "", nil)
	if got := res.hdr.Get("Cache-Control"); got != "no-store" {
		t.Errorf("cache-control %q", got)
	}
}

// Порожні форум і рубрика не індексуються й не потрапляють у sitemap; правила — лишаються.
// Порожня таблиця в окремій схемі заступає справжню, тому наявні оголошення не чіпаємо.
func TestServicesSEO_emptyForum(t *testing.T) {
	schema := fmt.Sprintf("forum_test_%d", time.Now().UnixNano())
	e := newAdEnv(t, func(c *config.Config) {
		c.PublicBaseURL = "https://seo.test"
		c.SiteIndexable = true
		c.DatabaseURL += "&search_path=" + schema + ",public"
	})
	e.exec(`CREATE SCHEMA ` + schema)
	defer e.exec(`DROP SCHEMA ` + schema + ` CASCADE`)
	e.exec(`CREATE TABLE ` + schema + `.classifieds (LIKE public.classifieds INCLUDING DEFAULTS)`)

	paths := []string{"/forum", "/forum/shukaiu", "/forum/daruiu", "/forum/prodam"}
	xml := e.sitemap()
	for _, path := range paths {
		if p, raw := e.page("/servis" + path); !p.Found || !p.NoIndex {
			t.Errorf("empty %s: %s", path, raw)
		}
		if strings.Contains(xml, seoBase+path+"<") {
			t.Errorf("empty %s is in sitemap", path)
		}
	}
	if !strings.Contains(xml, seoBase+"/forum/pravyla<") {
		t.Error("sitemap misses the rules")
	}

	author, _ := e.user("a")
	e.addAd(author, "Knyha", "give", "other", e.cityA, "published", "10 days")
	xml = e.sitemap()
	for _, path := range paths {
		filled := path == "/forum" || path == "/forum/daruiu"
		if p, raw := e.page("/servis" + path); p.NoIndex == filled {
			t.Errorf("%s: %s", path, raw)
		}
		if strings.Contains(xml, seoBase+path+"<") != filled {
			t.Errorf("%s in sitemap: want %v", path, filled)
		}
	}
}

// Запит, який скасував відвідувач, — не збій сервера.
func TestCanceledRequest_isNotServerError(t *testing.T) {
	var log bytes.Buffer
	a, err := app.New(context.Background(), testConfig(), slog.New(slog.NewTextHandler(&log, nil)))
	if err != nil {
		t.Skipf("db/redis unavailable: %v", err)
	}
	defer a.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, path := range []string{"classifieds", "classifieds/1", "classifieds/categories", "jobs", "jobs/1", "businesses", "businesses/map-points"} {
		log.Reset()
		w := httptest.NewRecorder()
		a.Router().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/"+path, nil).WithContext(ctx))
		if w.Code != 499 || strings.Contains(log.String(), "level=ERROR") {
			t.Errorf("%s: %d %s", path, w.Code, log.String())
		}
	}
}
