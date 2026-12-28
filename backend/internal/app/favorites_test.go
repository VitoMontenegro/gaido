package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func (e *bizEnv) favorites(method, path, token string, body any) (map[string]map[string]any, string) {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, method, path, body, token, nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("%s %s: %d %s", method, path, res.code, res.body)
	}
	var out struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(res.body, &out); err != nil {
		e.t.Fatal(err)
	}
	items := map[string]map[string]any{}
	for _, it := range out.Items {
		items[fmt.Sprintf("%v:%v", it["target_type"], it["target_id"])] = it
	}
	return items, string(res.body)
}

func TestFavorites_businesses(t *testing.T) {
	e := newBizEnv(t, nil)

	shown, _ := e.add(bizSpec{name: "Видимий", status: "verified", category: "beauty", city: e.cityA})
	e.exec(`UPDATE providers SET about = 'Стрижки та фарбування', rating_avg = 4.5, rating_count = 2 WHERE id = $1`, shown)
	e.exec(`INSERT INTO provider_photos (provider_id, storage_key, sort_order) VALUES ($1, 'providers/photo.webp', 0)`, shown)
	blocked, _ := e.add(bizSpec{name: "Заблокований", status: "blocked", category: "beauty", city: e.cityA})
	draft, draftOffering := e.add(bizSpec{name: "Без послуги", status: "verified", category: "beauty", city: e.cityA})
	e.exec(`UPDATE service_offerings SET status = 'draft' WHERE id = $1`, draftOffering)
	deleted, _ := e.add(bizSpec{name: "Видалений", status: "verified", category: "beauty", city: e.cityA})
	e.exec(`UPDATE users SET deleted_at = NOW() WHERE id = (SELECT user_id FROM providers WHERE id = $1)`, deleted)

	// Гід з екскурсією: їхні записи в обраному не повинні змінитися.
	guideLogin := e.tag + "g"
	registerUser(t, e.a, guideLogin, true)
	guide := e.id(`UPDATE guide_profiles SET status = 'ACTIVE', public_name = 'Гід Тест', phone = '+4930999888'
		WHERE user_id = (SELECT id FROM users WHERE email = $1 || '@test.local') RETURNING id`, guideLogin)
	excursion := e.id(`INSERT INTO excursions (guide_id, city_id, title, slug, status, description, price_from, currency)
		VALUES ($1, $2, 'Прогулянка', $3, 'PUBLISHED', 'Опис прогулянки', 25, 'EUR') RETURNING id`, guide, e.cityA, e.tag+"-exc")
	t.Cleanup(func() { e.exec(`DELETE FROM excursions WHERE id = $1`, excursion) })

	ref := func(kind string, id int64) map[string]any {
		return map[string]any{"target_type": kind, "target_id": id}
	}
	refs := map[string]any{"items": []map[string]any{
		ref("GUIDE", guide), ref("EXCURSION", excursion),
		ref("PROVIDER", shown), ref("PROVIDER", blocked), ref("PROVIDER", draft), ref("PROVIDER", deleted),
	}}
	shownKey := fmt.Sprintf("PROVIDER:%d", shown)
	guideKey, excursionKey := fmt.Sprintf("GUIDE:%d", guide), fmt.Sprintf("EXCURSION:%d", excursion)

	check := func(step string, items map[string]map[string]any, body string) {
		t.Helper()
		if len(items) != 3 {
			t.Fatalf("%s: want 3 items, got %s", step, body)
		}
		want := map[string]any{
			"target_type": "PROVIDER", "target_id": float64(shown), "title": e.tag + " Видимий",
			"slug": items[shownKey]["slug"], "cover_image_url": "providers/photo.webp",
			"category_name": items[shownKey]["category_name"], "city_name": "Місто А", "country_name": "Тест",
			"description": "Стрижки та фарбування", "rating_avg": 4.5, "rating_count": float64(2),
		}
		if !reflect.DeepEqual(items[shownKey], want) || want["slug"] == nil || want["category_name"] == nil {
			t.Fatalf("%s: business item %v", step, items[shownKey])
		}
		for _, secret := range []string{"+4930111222", "secretnick", "@test.local"} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s: response leaks %q: %s", step, secret, body)
			}
		}
		if got := items[guideKey]; !reflect.DeepEqual(got, map[string]any{
			"target_type": "GUIDE", "target_id": float64(guide), "title": "Гід Тест", "slug": got["slug"],
		}) {
			t.Fatalf("%s: guide item %v", step, got)
		}
		if got := items[excursionKey]; !reflect.DeepEqual(got, map[string]any{
			"target_type": "EXCURSION", "target_id": float64(excursion), "title": "Прогулянка", "slug": e.tag + "-exc",
			"city_name": "Місто А", "price_from": float64(25), "currency": "EUR", "description": "Опис прогулянки",
		}) {
			t.Fatalf("%s: excursion item %v", step, got)
		}
	}

	items, body := e.favorites(http.MethodPost, "/api/v1/favorites/resolve", "", refs)
	check("resolve", items, body)

	token, _ := registerUser(t, e.a, e.tag+"u", false)
	items, body = e.favorites(http.MethodPost, "/api/v1/favorites/import", token, refs)
	check("import", items, body)
	items, body = e.favorites(http.MethodGet, "/api/v1/favorites", token, nil)
	check("list", items, body)

	res := smokeRequest(t, e.a, http.MethodPost, "/api/v1/favorites", ref("PROVIDER", shown), token, nil)
	if res.code != http.StatusOK || !strings.Contains(string(res.body), `"favorited":false`) {
		t.Fatalf("toggle off: %d %s", res.code, res.body)
	}
	items, body = e.favorites(http.MethodGet, "/api/v1/favorites", token, nil)
	if _, ok := items[shownKey]; ok || len(items) != 2 {
		t.Fatalf("after toggle: %s", body)
	}
}
