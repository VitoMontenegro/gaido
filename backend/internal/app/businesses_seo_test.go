package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/config"
)

type seoPage struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Canonical   string   `json:"canonical"`
	NoIndex     bool     `json:"no_index"`
	Found       bool     `json:"found"`
	JsonLd      []string `json:"json_ld"`
	CrawlBody   struct {
		H1         string   `json:"h1"`
		Paragraphs []string `json:"paragraphs"`
		Sections   []struct {
			Title string `json:"title"`
			Links []struct {
				Label string `json:"label"`
				Href  string `json:"href"`
			} `json:"links"`
		} `json:"sections"`
		FAQ []struct {
			Question string `json:"question"`
			Answer   string `json:"answer"`
		} `json:"faq"`
	} `json:"crawl_body"`
}

const seoBase = "https://seo.test/servis"

func newSEOEnv(t *testing.T) *bizEnv {
	return newBizEnv(t, func(c *config.Config) {
		c.PublicBaseURL = "https://seo.test"
		c.SiteIndexable = true
	})
}

func (e *bizEnv) page(path string) (seoPage, string) {
	e.t.Helper()
	return e.hostPage("gaido-ua.com", path)
}

func (e *bizEnv) hostPage(host, path string) (seoPage, string) {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, http.MethodGet, "/api/v1/seo/page-meta?host="+host+"&path="+url.QueryEscape(path), nil, "", nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("%s: %d %s", path, res.code, res.body)
	}
	return decodeJSON[seoPage](e.t, res.body), string(res.body)
}

// jsonLD повертає блоки розмітки за @type.
func jsonLD(t *testing.T, p seoPage) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, raw := range p.JsonLd {
		var block map[string]any
		if err := json.Unmarshal([]byte(raw), &block); err != nil {
			t.Fatalf("json-ld %q: %v", raw, err)
		}
		out[block["@type"].(string)] = block
	}
	return out
}

func TestServicesSEO_catalogPages(t *testing.T) {
	e := newSEOEnv(t)
	e.add(bizSpec{"Салон", "moderation", "beauty", e.cityA, false})

	root, _ := e.page("/servis")
	ld := jsonLD(t, root)
	if root.CrawlBody.H1 != "Українські бізнеси та послуги" || root.Canonical != seoBase+"/" ||
		ld["BreadcrumbList"] == nil || ld["ItemList"] == nil || ld["FAQPage"] == nil || len(root.CrawlBody.FAQ) != 4 {
		t.Fatalf("root: %+v", root)
	}
	if !strings.Contains(strings.Join(root.JsonLd, ""), "Як розмістити вакансію?") {
		t.Error("root FAQ must explain how to post a vacancy")
	}

	var categories []string
	for _, s := range root.CrawlBody.Sections {
		if s.Title == "Категорії" {
			for _, l := range s.Links {
				categories = append(categories, l.Href)
			}
		}
	}
	if len(categories) < 28 {
		t.Fatalf("categories: %v", categories)
	}
	seen := map[string]string{}
	for _, href := range append(categories, seoBase+"/beauty/"+e.slugA) {
		path := strings.TrimPrefix(href, "https://seo.test")
		p, _ := e.page(path)
		if !p.Found || p.Canonical != href || len(p.CrawlBody.Paragraphs) == 0 || jsonLD(t, p)["BreadcrumbList"] == nil {
			t.Fatalf("%s: %+v", path, p)
		}
		if n := len([]rune(p.Description)); n > 160 {
			t.Errorf("%s: description %d runes", path, n)
		}
		for _, v := range []string{p.Title, p.Description, p.CrawlBody.H1, strings.Join(p.CrawlBody.Paragraphs, " ")} {
			if prev, ok := seen[v]; ok {
				t.Errorf("%s repeats text of %s: %q", path, prev, v)
			}
			seen[v] = path
		}
	}

	pair, raw := e.page("/servis/beauty/" + e.slugA)
	list := jsonLD(t, pair)["ItemList"]
	if pair.NoIndex || !strings.Contains(pair.CrawlBody.H1, " у ") || list == nil || list["numberOfItems"] != float64(1) {
		t.Fatalf("pair: %s", raw)
	}
	if empty, _ := e.page("/servis/beauty/" + e.slugB); !empty.Found || !empty.NoIndex {
		t.Fatalf("empty pair: %+v", empty)
	}
	for _, path := range []string{"/servis/nope", "/servis/tech", "/servis/jobs", "/servis/beauty/nope",
		"/servis/nope/" + e.slugA, "/servis/beauty/" + e.slugA + "/x", "/servis/vakansii/x", "/servis/vakansii/x-999999999999", "/servis/vakansii/x/y"} {
		if p, _ := e.page(path); p.Found {
			t.Errorf("%s must be unknown: %+v", path, p)
		}
	}
	// «legal» — і категорія, і розділ документів.
	if p, _ := e.page("/servis/legal"); p.Canonical != seoBase+"/legal" {
		t.Errorf("legal category: %+v", p)
	}
	if p, _ := e.page("/servis/legal/privacy"); p.Canonical != seoBase+"/legal/privacy" {
		t.Errorf("legal document: %+v", p)
	}
	if p, _ := e.page("/servis/legal/" + e.slugA); p.Canonical != seoBase+"/legal/"+e.slugA {
		t.Errorf("legal category in city: %+v", p)
	}
}

func TestServicesSEO_businessAndSitemap(t *testing.T) {
	e := newSEOEnv(t)
	shown, _ := e.add(bizSpec{"Відкритий", "moderation", "beauty", e.cityA, false})
	hidden, _ := e.add(bizSpec{"Заблокований", "blocked", "health", e.cityB, false})
	slug := e.tag + "_0"
	e.exec(`INSERT INTO service_points (provider_id, label, address_text, address_visibility, latitude, longitude, city_id)
		VALUES ($1, 'Таємна 7', 'Таємна вулиця 7', 'hidden', -40.001, -120.001, $2)`, shown, e.cityA)

	noLeak := func(body string) {
		t.Helper()
		for _, secret := range []string{"+4930111222", "secretnick", "Таємна"} {
			if strings.Contains(body, secret) {
				t.Fatalf("leaked %q: %s", secret, body)
			}
		}
	}

	p, raw := e.page("/servis/provider/" + slug)
	noLeak(raw)
	business := jsonLD(t, p)["LocalBusiness"]
	if p.NoIndex || business == nil || business["aggregateRating"] != nil || business["geo"] != nil || business["telephone"] != nil {
		t.Fatalf("business: %s", raw)
	}

	e.exec(`UPDATE providers SET rating_avg = 4.6, rating_count = 3 WHERE id = $1`, shown)
	e.exec(`UPDATE service_points SET address_visibility = 'exact', address_text = 'Головна 1' WHERE provider_id = $1`, shown)
	// Інший host — щоб не отримати попередню відповідь із кешу.
	p, raw = e.hostPage("localhost", "/servis/provider/"+slug)
	business = jsonLD(t, p)["LocalBusiness"]
	rating, _ := business["aggregateRating"].(map[string]any)
	address, _ := business["address"].(map[string]any)
	if rating["reviewCount"] != float64(3) || address["streetAddress"] != "Головна 1" || business["geo"] == nil {
		t.Fatalf("business with rating: %s", raw)
	}

	e.exec(`INSERT INTO service_points (provider_id, address_text, address_visibility, latitude, longitude, city_id)
		VALUES ($1, 'Таємна вулиця 9', 'hidden', -41.0, -120.0, $2)`, hidden, e.cityB)
	if blocked, _ := e.page("/servis/provider/" + e.tag + "_1"); blocked.Found {
		t.Fatalf("blocked: %+v", blocked)
	}

	res := smokeRequest(t, e.a, http.MethodGet, "/sitemap.xml", nil, "", nil)
	sitemap := string(res.body)
	noLeak(sitemap)
	for _, loc := range []string{"/beauty", "/health", "/beauty/" + e.slugA, "/provider/" + slug} {
		if !strings.Contains(sitemap, "<loc>"+seoBase+loc+"</loc>") {
			t.Errorf("sitemap misses %s", loc)
		}
	}
	for _, loc := range []string{"/tech<", "/jobs<", "/health/" + e.slugB, "/beauty/" + e.slugB, "/provider/" + e.tag + "_1<"} {
		if strings.Contains(sitemap, seoBase+loc) {
			t.Errorf("sitemap has %s", loc)
		}
	}

	robots := string(smokeRequest(t, e.a, http.MethodGet, "/robots.txt", nil, "", nil).body)
	if strings.Contains(robots, "Disallow: /servis/account\n") || !strings.Contains(robots, "Disallow: /servis/account/\n") {
		t.Errorf("robots: %s", robots)
	}
}

// Обірваний запит не повинен лишити в кеші «сторінки немає» для інших.
func TestServicesSEO_canceledRequestKeepsPage(t *testing.T) {
	e := newSEOEnv(t)
	path := "/servis/beauty/" + e.slugA
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/seo/page-meta?host=gaido-ua.com&path="+url.QueryEscape(path), nil)
	e.a.Router().ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))

	if p, raw := e.page(path); !p.Found {
		t.Fatalf("page is missing after a canceled request: %s", raw)
	}
}

func TestServicesSEO_catalogAndGroups(t *testing.T) {
	e := newSEOEnv(t)
	e.add(bizSpec{"Авто", "moderation", "auto", e.cityA, false})

	home, _ := e.page("/servis")
	catalog, raw := e.page("/servis/katalog")
	if !catalog.Found || catalog.NoIndex || catalog.Canonical != seoBase+"/katalog" || jsonLD(t, catalog)["ItemList"] == nil {
		t.Fatalf("catalog: %s", raw)
	}
	if catalog.Title == home.Title || catalog.Description == home.Description || catalog.CrawlBody.H1 == home.CrawlBody.H1 {
		t.Errorf("catalog repeats the home page: %+v", catalog)
	}

	// noindex залежить від того, чи є в базі опубліковані відгуки, тому тут не перевіряється.
	if reviews, raw := e.page("/servis/vidhuky"); !reviews.Found || reviews.Canonical != seoBase+"/vidhuky" {
		t.Errorf("reviews: %s", raw)
	}

	group, raw := e.page("/servis/transport")
	if !group.Found || group.NoIndex || group.Canonical != seoBase+"/transport" || !strings.Contains(group.CrawlBody.H1, "Транспорт") {
		t.Fatalf("group: %s", raw)
	}
	var categories []string
	for _, s := range group.CrawlBody.Sections {
		if s.Title == "Категорії" {
			for _, l := range s.Links {
				categories = append(categories, l.Href)
			}
		}
	}
	if len(categories) != 2 {
		t.Errorf("group categories: %v", categories)
	}
	if city, _ := e.page("/servis/transport/" + e.slugA); !city.Found || !city.NoIndex {
		t.Errorf("group with a city: %+v", city)
	}
	// Група з однієї категорії живе на сторінці категорії.
	for _, path := range []string{"/servis/orenda-zhytla", "/servis/katalog/" + e.slugA, "/servis/transport/nope"} {
		if p, _ := e.page(path); p.Found {
			t.Errorf("%s must be unknown: %+v", path, p)
		}
	}
}
