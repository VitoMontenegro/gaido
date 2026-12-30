package app_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/homepage"
)

const (
	homePublic    = "/api/v1/home"
	homeDraft     = "/api/v1/admin/home/draft"
	homePublish   = "/api/v1/admin/home/publish"
	homeVersions  = "/api/v1/admin/home/versions"
	homeSettings  = "/api/v1/admin/home/settings"
	homeDraftFeed = "/api/v1/admin/home/feed"
	homeMedia     = "/api/v1/admin/home/media"
)

type homeView struct {
	Revision         int              `json:"revision"`
	PublishedAt      *time.Time       `json:"published_at"`
	Blocks           []homepage.Block `json:"blocks"`
	Header           homepage.Header  `json:"header"`
	Footer           homepage.Footer  `json:"footer"`
	SvitAboutVisible bool             `json:"svit_about_visible"`
}

type homeDraftView struct {
	Status   string                `json:"status"`
	Revision int                   `json:"revision"`
	Author   string                `json:"author"`
	Content  homepage.Content      `json:"content"`
	Preview  homepage.Content      `json:"preview"`
	Problems []homepage.FieldError `json:"problems"`
}

type homeErrorView struct {
	Error struct {
		Code    string `json:"code"`
		Details struct {
			Revision int                   `json:"revision"`
			Author   string                `json:"author"`
			Errors   []homepage.FieldError `json:"errors"`
		} `json:"details"`
	} `json:"error"`
}

type homeEnv struct {
	t     *testing.T
	a     *app.App
	login string
	admin string
}

var homeLogins atomic.Int32

// homeLogin: uniqueLogin на macOS повторюється в межах секунди, тому префікс теж різний.
func homeLogin() string { return uniqueLogin(fmt.Sprintf("home%d_", homeLogins.Add(1))) }

// newHomeEnv ховає наявні версії й налаштування на час тесту: він має починатися з порожньої таблиці.
func newHomeEnv(t *testing.T) *homeEnv {
	t.Helper()
	a := newTestApp(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, testConfig().DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var rows int
	if err := conn.QueryRow(ctx, `SELECT COUNT(*) FROM home_page_versions`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows > 0 {
		t.Skip("home_page_versions is not empty: run on a separate database")
	}
	var saved []byte
	if err := conn.QueryRow(ctx, `SELECT (SELECT value FROM site_settings WHERE key = 'svit_about_visible')`).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		smokeExec(t, `DELETE FROM home_page_versions`)
		smokeExec(t, `DELETE FROM site_settings WHERE key = 'svit_about_visible'`)
		if saved != nil {
			smokeExec(t, `INSERT INTO site_settings (key, value) VALUES ('svit_about_visible', $1::jsonb)`, string(saved))
		}
	})
	smokeExec(t, `DELETE FROM site_settings WHERE key = 'svit_about_visible'`)
	login := homeLogin()
	token, _ := registerUser(t, a, login, false)
	grantRole(t, login, domain.RoleAdmin)
	return &homeEnv{t: t, a: a, login: login, admin: token}
}

func (e *homeEnv) call(method, path string, body any, want int) smokeResp {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, method, path, body, e.admin, nil)
	if res.code != want {
		e.t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.code, want, res.body)
	}
	return res
}

func (e *homeEnv) draft() homeDraftView {
	e.t.Helper()
	return decodeJSON[homeDraftView](e.t, e.call(http.MethodGet, homeDraft, nil, 200).body)
}

func (e *homeEnv) save(revision int, c homepage.Content) homeDraftView {
	e.t.Helper()
	return decodeJSON[homeDraftView](e.t, e.call(http.MethodPut, homeDraft, map[string]any{"revision": revision, "content": c}, 200).body)
}

func (e *homeEnv) publish(revision int) homeDraftView {
	e.t.Helper()
	return decodeJSON[homeDraftView](e.t, e.call(http.MethodPost, homePublish, map[string]any{"revision": revision}, 200).body)
}

func (e *homeEnv) public() homeView {
	e.t.Helper()
	return decodeJSON[homeView](e.t, e.call(http.MethodGet, homePublic, nil, 200).body)
}

func (e *homeEnv) fails(method, path string, body any, status int, code string) homeErrorView {
	e.t.Helper()
	out := decodeJSON[homeErrorView](e.t, e.call(method, path, body, status).body)
	if out.Error.Code != code {
		e.t.Fatalf("%s %s: code %s, want %s", method, path, out.Error.Code, code)
	}
	return out
}

func withTitle(title string) homepage.Content {
	c := homepage.Default()
	c.Blocks[0].Data.(*homepage.Hero).Title = title
	return c
}

func heroTitle(blocks []homepage.Block) string {
	for _, b := range blocks {
		if hero, ok := b.Data.(*homepage.Hero); ok {
			return hero.Title
		}
	}
	return ""
}

func TestHomePage_defaults(t *testing.T) {
	e := newHomeEnv(t)
	got := e.public()
	if got.Revision != 0 || got.PublishedAt != nil || got.SvitAboutVisible {
		t.Fatalf("meta: %+v", got)
	}
	var types []string
	for _, b := range got.Blocks {
		types = append(types, b.Type)
	}
	want := []string{"hero", "tiles", "about", "quote", "audience", "collection", "collection", "collection", "collection", "reviews", "join", "faq"}
	if !slices.Equal(types, want) || len(got.Header.Links) != 7 || len(got.Footer.Columns) != 2 {
		t.Fatalf("content: %v", types)
	}
	d := e.draft()
	if d.Status != "default" || d.Revision != 0 || len(d.Problems) != 0 {
		t.Fatalf("draft: %+v", d)
	}
	e.fails(http.MethodPost, homePublish, map[string]any{"revision": 0}, 409, "HOME_NO_DRAFT")
}

func TestHomePage_accessOnlyForAdmin(t *testing.T) {
	e := newHomeEnv(t)
	login := homeLogin()
	mod, _ := registerUser(t, e.a, login, false)
	user, _ := registerUser(t, e.a, homeLogin(), false)
	grantRole(t, login, domain.RoleModerator)
	calls := [][2]string{
		{http.MethodGet, homeDraft}, {http.MethodPut, homeDraft}, {http.MethodPost, homePublish}, {http.MethodGet, homeVersions},
		{http.MethodPost, homeVersions + "/1/restore"}, {http.MethodGet, homeSettings}, {http.MethodPut, homeSettings},
		{http.MethodGet, homeDraftFeed}, {http.MethodPost, homeMedia},
	}
	for _, c := range calls {
		for token, want := range map[string]int{"": 401, user: 403, mod: 403} {
			if res := smokeRequest(t, e.a, c[0], c[1], map[string]any{}, token, nil); res.code != want {
				t.Errorf("%s %s: got %d, want %d", c[0], c[1], res.code, want)
			}
		}
	}
}

func TestHomePage_draftPublishRestore(t *testing.T) {
	e := newHomeEnv(t)
	first := e.save(0, withTitle("Перша <b>версія</b>"))
	if first.Status != "draft" || first.Revision != 1 || first.Author == "" || heroTitle(first.Content.Blocks) != "Перша версія" {
		t.Fatalf("draft: %+v", first)
	}
	if got := e.public(); got.Revision != 0 || heroTitle(got.Blocks) == "Перша версія" {
		t.Fatal("draft is public")
	}
	before := e.call(http.MethodGet, homePublic, nil, 200).hdr.Get("ETag")
	if p := e.publish(1); p.Status != "published" {
		t.Fatalf("publish: %s", p.Status)
	}
	res := e.call(http.MethodGet, homePublic, nil, 200)
	etag := res.hdr.Get("ETag")
	if heroTitle(decodeJSON[homeView](t, res.body).Blocks) != "Перша версія" || etag == before || res.hdr.Get("Cache-Control") != "no-cache" {
		t.Fatal("published content is not served")
	}
	if res := smokeRequestHeader(t, e.a, http.MethodGet, homePublic, nil, "", nil, http.Header{"If-None-Match": {etag}}); res.code != 304 || len(res.body) != 0 {
		t.Fatalf("etag: %d", res.code)
	}

	// Порядок і видимість блоків зберігаються.
	c := withTitle("Друга версія")
	c.Blocks[2], c.Blocks[3] = c.Blocks[3], c.Blocks[2]
	c.Blocks[4].Visible = false
	e.publish(e.save(1, c).Revision)
	got := e.public()
	if got.Revision != 2 || got.Blocks[2].ID != "quote" || got.Blocks[3].ID != "about" || got.Blocks[4].ID != "excursions" {
		t.Fatalf("order: %+v", got.Blocks)
	}

	list := decodeJSON[struct {
		Items []homepage.Version `json:"items"`
	}](t, e.call(http.MethodGet, homeVersions, nil, 200).body).Items
	if len(list) != 2 || list[0].Status != "published" || list[1].Status != "archived" || list[1].Revision != 1 || list[0].Author == "" {
		t.Fatalf("versions: %+v", list)
	}

	restore := adPath(homeVersions, list[1].ID, "/restore")
	e.fails(http.MethodPost, restore, map[string]any{"revision": 1}, 409, "REVISION_CONFLICT")
	e.fails(http.MethodPost, adPath(homeVersions, list[1].ID+1000, "/restore"), map[string]any{"revision": 2}, 404, "NOT_FOUND")
	restored := decodeJSON[homeDraftView](t, e.call(http.MethodPost, restore, map[string]any{"revision": 2}, 200).body)
	if restored.Status != "draft" || restored.Revision != 3 || heroTitle(restored.Content.Blocks) != "Перша версія" {
		t.Fatalf("restore: %+v", restored)
	}
	if heroTitle(e.public().Blocks) != "Друга версія" {
		t.Fatal("restore changed the site before publishing")
	}
	e.publish(3)
	if heroTitle(e.public().Blocks) != "Перша версія" {
		t.Fatal("restored version is not published")
	}
	for action, want := range map[string]int{"HOME_DRAFT_SAVE": 2, "HOME_PUBLISH": 3, "HOME_RESTORE": 1} {
		if n := e.auditCount(action); n != want {
			t.Errorf("audit %s: %d, want %d", action, n, want)
		}
	}
}

func (e *homeEnv) auditCount(action string) int {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, testConfig().DatabaseURL)
	if err != nil {
		e.t.Fatal(err)
	}
	defer conn.Close(ctx)
	var n int
	if err := conn.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = $1
		AND actor_id = (SELECT id FROM users WHERE email = $2)`, action, e.login+"@test.local").Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestHomePage_conflict(t *testing.T) {
	e := newHomeEnv(t)
	e.save(0, withTitle("Моя"))
	got := e.fails(http.MethodPut, homeDraft, map[string]any{"revision": 0, "content": withTitle("Чужа")}, 409, "REVISION_CONFLICT")
	if got.Error.Details.Revision != 1 || got.Error.Details.Author == "" {
		t.Fatalf("details: %+v", got.Error.Details)
	}
	e.publish(1)
	// Після публікації чернетки немає, але застаріла вкладка все одно не перезаписує нове.
	e.fails(http.MethodPut, homeDraft, map[string]any{"revision": 0, "content": withTitle("Чужа")}, 409, "REVISION_CONFLICT")
	e.fails(http.MethodPut, homeDraft, map[string]any{"content": withTitle("Без номера")}, 400, "VALIDATION_ERROR")

	// Одночасні збереження з однією revision: проходить рівно одне.
	var wg sync.WaitGroup
	codes := make([]int, 5)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = smokeRequest(t, e.a, http.MethodPut, homeDraft, map[string]any{"revision": 1, "content": withTitle("Гонка")}, e.admin, nil).code
		}()
	}
	wg.Wait()
	slices.Sort(codes)
	if !slices.Equal(codes, []int{200, 409, 409, 409, 409}) {
		t.Fatalf("race: %v", codes)
	}
}

func TestHomePage_publishRequiresTilePhotoAndLink(t *testing.T) {
	e := newHomeEnv(t)
	c := homepage.Default()
	tile := &c.Blocks[1].Data.(*homepage.Tiles).Items[0]
	tile.URL, tile.Image.Desktop.URL = "", ""
	saved := e.save(0, c)
	if len(saved.Problems) != 2 {
		t.Fatalf("problems: %+v", saved.Problems)
	}
	got := e.fails(http.MethodPost, homePublish, map[string]any{"revision": 1}, 422, "HOME_INVALID").Error.Details.Errors
	if len(got) != 2 || got[0].BlockID != "tiles" || got[0].ItemID != "tours" || got[0].Field != "image.desktop.url" || got[1].Field != "url" {
		t.Fatalf("errors: %+v", got)
	}
	if e.public().Revision != 0 || e.draft().Status != "draft" {
		t.Fatal("failed publish changed the state")
	}
	tile.URL = "javascript:alert(1)"
	got = e.fails(http.MethodPut, homeDraft, map[string]any{"revision": 1, "content": c}, 422, "HOME_INVALID").Error.Details.Errors
	if len(got) != 1 || got[0].Code != "bad_link" {
		t.Fatalf("link: %+v", got)
	}
}

func TestHomePage_svitAboutSetting(t *testing.T) {
	e := newHomeEnv(t)
	e.call(http.MethodPut, homeSettings, map[string]any{}, 400)
	e.call(http.MethodPut, homeSettings, map[string]any{"svit_about_visible": false}, 200)
	got := e.public()
	if got.SvitAboutVisible || !slices.ContainsFunc(got.Blocks, func(b homepage.Block) bool { return b.ID == "about" }) {
		t.Fatal("the /svit setting must not affect the home page block")
	}
}

func TestHomePage_bannerIsolation(t *testing.T) {
	e := newHomeEnv(t)
	home := e.save(0, withTitle("Чернетка головної"))
	const base = "/api/v1/admin/home/banners/"
	rev := func(n int) map[string]int { return map[string]int{"revision": n} }
	publish := func(page, alt string, revision int) {
		t.Helper()
		c := homepage.DefaultForPage(page)
		img := &c.Blocks[0].Data.(*homepage.Hero).Image
		img.Alt = alt
		img.Mobile.Crop = &homepage.Crop{X: 20, Width: 500, Height: 300}
		saved := decodeJSON[homeDraftView](t, e.call("PUT", base+page+"/draft", map[string]any{"revision": revision, "content": c}, 200).body)
		if saved.Revision != revision+1 || saved.Content.Blocks[0].Data.(*homepage.Hero).Image.Mobile.Crop == nil {
			t.Fatal("Змінилися координати або номер версії")
		}
		e.call("POST", base+page+"/publish", rev(saved.Revision), 200)
	}
	publish("svit", "Перше фото", 0)
	publish("servis", "Кафе", 0)
	publish("svit", "Друге фото", 1)
	e.call("POST", base+"svit/publish", rev(1), 409)
	history := decodeJSON[struct {
		Items []homepage.Version `json:"items"`
	}](t, e.call("GET", base+"svit/versions", nil, 200).body)
	if len(history.Items) != 2 {
		t.Fatal("Сторонні версії в історії")
	}
	restore := fmt.Sprintf("/versions/%d/restore", history.Items[1].ID)
	e.call("POST", base+"servis"+restore, rev(1), 404)
	draft := decodeJSON[homeDraftView](t, e.call("POST", base+"svit"+restore, rev(2), 200).body)
	if draft.Content.Blocks[0].Data.(*homepage.Hero).Image.Alt != "Перше фото" || draft.Status != "draft" {
		t.Fatal("Не відновлено чернетку")
	}
	for page, alt := range map[string]string{"svit": "Друге фото", "servis": "Кафе"} {
		image := decodeJSON[homepage.Image](t, e.call("GET", homePublic+"/banners/"+page, nil, 200).body)
		if image.Alt != alt || image.Mobile.OriginalURL != "" || image.Mobile.Crop != nil {
			t.Fatalf("Публічний банер %s: %+v", page, image)
		}
	}
	if got := e.draft(); got.Revision != home.Revision || got.Status != "draft" || heroTitle(got.Content.Blocks) != "Чернетка головної" {
		t.Fatal("Змінилася головна")
	}
}
