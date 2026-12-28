package app_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

type categoryGroupList struct {
	Items []domain.CategoryGroup `json:"items"`
}

func (e *bizEnv) groups() map[string]domain.CategoryGroup {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, http.MethodGet, "/api/v1/category-groups", nil, "", nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("category groups: %d %s", res.code, res.body)
	}
	out := map[string]domain.CategoryGroup{}
	for _, g := range decodeJSON[categoryGroupList](e.t, res.body).Items {
		out[g.Slug] = g
	}
	return out
}

func TestCategoryGroups_list(t *testing.T) {
	e := newBizEnv(t, nil)
	res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/category-groups", nil, "", nil)
	if res.code != http.StatusOK {
		t.Fatalf("category groups: %d %s", res.code, res.body)
	}
	// Назви й порядок — з ТЗ, адреси — з рішення 1 дорожньої карти.
	want := [][3]string{
		{"Оренда житла", "/real-estate", "real-estate"},
		{"Краса та косметологія", "/beauty", "beauty"},
		{"Ресторани й кавʼярні", "/restorany-ta-kaviarni", "ukrainian-food,restaurants"},
		{"Транспорт", "/transport", "auto,transport-taxi"},
		{"Діти, догляд, освіта та розваги", "/dity-osvita-rozvahy", "education,kids,leisure,celebrations"},
		{"Послуги для дому та саду", "/dim-i-sad", "tech-repair,cleaning,garden,pets"},
		{"Будівництво і ремонт", "/home-repair", "home-repair"},
		{"Бізнес і фахівці", "/biznes-i-fakhivtsi", "accounting,translation,shops,finance,other"},
		{"Юридичні послуги", "/legal", "legal"},
		{"Підтримка та інтеграція", "/pidtrymka-ta-intehratsiia", "help-ukrainians,ukrainian-places"},
		{"Подорожі та відпочинок", "/tourism", "tourism"},
		{"Лікарі та здоровʼя", "/likari-ta-zdorovia", "health,sport"},
		{"Фото та відео", "/photo-video", "photo-video"},
		{"IT-послуги", "/it", "it"},
	}
	items := decodeJSON[categoryGroupList](t, res.body).Items
	if len(items) != len(want) {
		t.Fatalf("want %d groups, got %d", len(want), len(items))
	}
	total := 0
	for i, g := range items {
		var slugs []string
		for _, c := range g.Categories {
			slugs = append(slugs, c.Slug)
			if c.Name == "" || c.ID == 0 {
				t.Errorf("%s: incomplete category %+v", g.Slug, c)
			}
		}
		total += len(slugs)
		if got := [3]string{g.Name, g.Path, strings.Join(slugs, ",")}; got != want[i] {
			t.Errorf("group %d: got %v, want %v", i+1, got, want[i])
		}
		if g.ID == 0 || g.IconKey == "" || g.SortOrder != i+1 {
			t.Errorf("group %d is incomplete: %+v", i+1, g)
		}
	}
	if active := e.id(`SELECT COUNT(*) FROM service_categories WHERE is_active`); total != 28 || active != 28 {
		t.Errorf("categories: %d in groups, %d active, want 28", total, active)
	}
}

func TestCategoryGroups_countsUniqueBusinesses(t *testing.T) {
	e := newBizEnv(t, nil)
	count := func(g domain.CategoryGroup, slug string) int {
		i := slices.IndexFunc(g.Categories, func(c domain.CategoryWithCount) bool { return c.Slug == slug })
		return g.Categories[i].Count
	}
	const group = "restorany-ta-kaviarni"
	before := e.groups()[group]
	p, _ := e.add(bizSpec{"both", "moderation", "restaurants", e.cityA, false})
	e.offering(p, "ukrainian-food", "published", false)
	e.offering(p, "restaurants", "published", false)
	e.add(bizSpec{"hidden", "blocked", "restaurants", e.cityA, false})

	after := e.groups()[group]
	if after.Count != before.Count+1 {
		t.Errorf("group count: %d → %d, want +1", before.Count, after.Count)
	}
	for _, slug := range []string{"restaurants", "ukrainian-food"} {
		if count(after, slug) != count(before, slug)+1 {
			t.Errorf("%s: %d → %d, want +1", slug, count(before, slug), count(after, slug))
		}
	}
	if got := e.names("group=" + group); !slices.Equal(got, []string{"both"}) {
		t.Errorf("a business in two categories of a group must be listed once: %v", got)
	}
}

func TestBusinesses_groupAndCountry(t *testing.T) {
	e := newBizEnv(t, nil)
	// Друга країна з містом, що має той самий slug, що й місто А.
	other := e.id(`INSERT INTO countries (slug, name) VALUES ($1, 'Інша') RETURNING id`, e.tag+"-x")
	t.Cleanup(func() { e.exec(`DELETE FROM countries WHERE id = $1`, other) })
	region := e.id(`INSERT INTO regions (country_id, slug, name) VALUES ($1, 'r', 'Інша') RETURNING id`, other)
	twin := e.id(`INSERT INTO cities (country_id, region_id, slug, name, latitude, longitude)
		VALUES ($1, $2, $3, 'Місто В', -50, -120) RETURNING id`, other, region, e.slugA)

	e.add(bizSpec{"food", "verified", "restaurants", e.cityA, false})
	taxi, _ := e.add(bizSpec{"taxi", "moderation", "transport-taxi", twin, false})
	auto, _ := e.add(bizSpec{"auto", "moderation", "auto", e.cityB, true})
	e.offering(auto, "beauty", "draft", false)
	nowhere, _ := e.add(bizSpec{"nowhere", "moderation", "it", e.cityA, true})
	e.exec(`UPDATE providers SET primary_city_id = NULL WHERE id = $1`, nowhere)
	for i, name := range []string{"nowhere", "auto", "taxi", "food"} {
		e.exec(`UPDATE providers SET created_at = NOW() - make_interval(days => $2) WHERE display_name = $1`, e.tag+" "+name, i)
	}

	check := func(cases [][2]string) {
		t.Helper()
		for _, tc := range cases {
			if got := strings.Join(e.names(tc[0]+"&sort=new"), ","); got != tc[1] {
				t.Errorf("%q: got %q, want %q", tc[0], got, tc[1])
			}
		}
	}
	home, away := "country="+e.tag, "country="+e.tag+"-x"
	check([][2]string{
		{"group=transport", "auto,taxi"},
		{"group=restorany-ta-kaviarni", "food"},
		{"group=krasa-ta-kosmetolohiia", ""}, // лише чернетка
		{"group=nope", ""},
		{"group=beauty", ""}, // slug категорії — не група
		{"group=transport&category=auto", "auto"},
		{"group=transport&category=restaurants", ""},
		{"group=transport&online=1", "auto"},
		{home, "auto,food"},
		{away, "taxi"},
		{"country=nope", ""},
		{home + "&group=transport", "auto"},
		{"city=" + e.slugA, "taxi,food"},
		{home + "&city=" + e.slugA, "food"},
		{away + "&city=" + e.slugA, "taxi"},
		{away + "&city=" + e.slugB, ""},
	})

	// Точка та зона обслуговування в іншій країні теж рахуються.
	e.exec(`INSERT INTO service_points (provider_id, label, address_visibility, latitude, longitude, city_id)
		VALUES ($1, 'X', 'hidden', -50, -120, $2)`, auto, twin)
	e.exec(`INSERT INTO service_zones (provider_id, zone_type, region_id) VALUES ($1, 'region', $2)`, taxi, e.region)
	check([][2]string{{away, "auto,taxi"}, {home, "auto,taxi,food"}})

	for _, it := range e.list("").Items {
		want := [2]string{"Тест", e.tag}
		switch strings.TrimPrefix(it.Name, e.tag+" ") {
		case "taxi":
			want = [2]string{"Інша", e.tag + "-x"}
		case "nowhere":
			want = [2]string{}
		}
		if got := [2]string{it.CountryName, it.CountrySlug}; got != want {
			t.Errorf("%s: country %v, want %v", it.Name, got, want)
		}
	}

	res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/businesses/map-points?q="+e.tag+"&group=transport&"+away, nil, "", nil)
	points := decodeJSON[struct {
		Items []domain.BusinessMapPoint `json:"items"`
	}](t, res.body).Items
	if len(points) != 2 {
		t.Fatalf("map points: %d %s", res.code, res.body)
	}
	for _, p := range points {
		if p.CountryName != "Інша" || p.CountrySlug != e.tag+"-x" {
			t.Errorf("map point country: %+v", p)
		}
	}

	e.exec(`UPDATE countries SET is_active = FALSE WHERE id = $1`, other)
	check([][2]string{{away, ""}})
}
