package homepage

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func block[T BlockData](t *testing.T, c Content, id string) T {
	t.Helper()
	for _, b := range c.Blocks {
		if b.ID == id {
			return b.Data.(T)
		}
	}
	t.Fatalf("block %s not found", id)
	panic("unreachable")
}

func hasBlock(c Content, id string) bool {
	return slices.ContainsFunc(c.Blocks, func(b Block) bool { return b.ID == id })
}

func hasError(errs []FieldError, block, item, field, code string) bool {
	return slices.ContainsFunc(errs, func(e FieldError) bool {
		return e.BlockID == block && e.ItemID == item && e.Field == field && e.Code == code && e.Message != ""
	})
}

func TestDefault_orderAndTexts(t *testing.T) {
	c := Default()
	var ids []string
	for _, b := range c.Blocks {
		ids = append(ids, b.ID)
	}
	want := []string{"hero", "tiles", "about", "quote", "audience", "excursions", "tours", "routes", "specialists", "reviews", "join", "faq"}
	if !slices.Equal(ids, want) {
		t.Fatalf("order: %v", ids)
	}
	if n := len(block[*FAQ](t, c, "faq").Items); n != 9 {
		t.Fatalf("faq items: %d", n)
	}
	raw, _ := json.Marshal(c)
	if strings.ContainsAny(string(raw), "'’") {
		t.Fatal("default texts must use ʼ")
	}
}

// Тексти за замовчуванням мають проходити власні перевірки й не змінюватися від очищення.
func TestDefault_isValidAndStable(t *testing.T) {
	c := Default()
	if errs := c.Clean(); len(errs) > 0 {
		t.Fatalf("clean: %+v", errs)
	}
	if errs := c.Ready(func(string) bool { return false }); len(errs) > 0 {
		t.Fatalf("ready: %+v", errs)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Fatal("clean changed default content")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Content
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, back) {
		t.Fatal("json round trip changed content")
	}
}

func TestBlock_rejectsMissingData(t *testing.T) {
	for _, raw := range []string{
		`{"id":"hero","type":"hero","visible":true}`,
		`{"id":"hero","type":"hero","visible":true,"data":null}`,
		`{"id":"x","type":"banner","data":{}}`,
	} {
		var b Block
		if err := json.Unmarshal([]byte(raw), &b); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestPhoto_focusDefaultsToCenter(t *testing.T) {
	var p Photo
	if err := json.Unmarshal([]byte(`{"url":"a","focus_y":0}`), &p); err != nil || p.FocusX != 50 || p.FocusY != 0 {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestClean_blockSet(t *testing.T) {
	c := Default()
	c.Blocks = append(c.Blocks[1:], c.Blocks[1])
	errs := c.Clean()
	if !hasError(errs, "hero", "", "id", "missing_block") || !hasError(errs, "tiles", "", "id", "unknown_block") {
		t.Fatalf("%+v", errs)
	}
}

func TestClean_textAndFields(t *testing.T) {
	c := Default()
	hero := block[*Hero](t, c, "hero")
	hero.Title = "  <b>Будь</b>\n своїм<script>alert(1)</script> "
	hero.Text = "Перший\nдругий &lt;img src=x onerror=1&gt;"
	hero.Image.Desktop = Photo{URL: "/images/../secret.png", FocusX: 101}
	tiles := block[*Tiles](t, c, "tiles")
	tiles.Items[0].State = "open"
	tiles.Items[1].ID = "tours"
	block[*Collection](t, c, "routes").Limit = 0
	block[*Quote](t, c, "quote").Text = strings.Repeat("ї", maxText+1)
	c.Header.Links[2].URL = "javascript:alert(1)"
	c.Footer.Columns[0].Links[1].URL = "//evil.example"
	c.Footer.Contacts.Email = "Хтось <a@b.c>"

	errs := c.Clean()
	if hero.Title != "Будь своїм" || hero.Text != "Перший\nдругий" {
		t.Fatalf("texts: %q %q", hero.Title, hero.Text)
	}
	for _, w := range [][4]string{
		{"hero", "", "image.desktop.url", "bad_image"},
		{"hero", "", "image.desktop", "bad_focus"},
		{"tiles", "tours", "state", "invalid"},
		{"tiles", "tours", "id", "bad_id"},
		{"routes", "", "limit", "invalid"},
		{"quote", "", "text", "too_long"},
		{"header", "transport", "url", "bad_link"},
		{"footer", "transport", "url", "bad_link"},
		{"footer", "", "contacts.email", "bad_email"},
	} {
		if !hasError(errs, w[0], w[1], w[2], w[3]) {
			t.Errorf("missing error %v", w)
		}
	}
	if len(errs) != 9 {
		t.Errorf("errors: %+v", errs)
	}
}

func TestValidLink(t *testing.T) {
	for _, s := range []string{"/", "/#about", "#faq", "/svit/search?type=tour", "https://t.me/gaido_ua_bot", "mailto:a@b.co", "tel:+380441112233"} {
		if !validLink(s) {
			t.Errorf("rejected %q", s)
		}
	}
	for _, s := range []string{
		"svit", "//evil.example", `/\evil.example`, `\\evil`, "javascript:alert(1)", "JaVaScRiPt:alert(1)", "data:text/html,x",
		"http://example.com", "https://", "https://user:pw@example.com", "/svit/../api", "/%2e%2e/x", "/api/v1/auth/logout", "/a b", "#", "mailto:",
	} {
		if validLink(s) {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestReady_activeTileNeedsPhotoAndLink(t *testing.T) {
	c := Default()
	tiles := block[*Tiles](t, c, "tiles")
	tiles.Items[1].Image = emptyImage()
	tiles.Items[1].URL = ""
	errs := c.Ready(nil)
	if len(errs) != 2 || !hasError(errs, "tiles", "transport", "image.desktop.url", "required") || !hasError(errs, "tiles", "transport", "url", "required") {
		t.Fatalf("%+v", errs)
	}
	for _, state := range []string{TileSoon, TileHidden} {
		tiles.Items[1].State = state
		if errs := c.Ready(nil); len(errs) > 0 {
			t.Fatalf("%s: %+v", state, errs)
		}
	}
}

func TestReady_photo(t *testing.T) {
	c := Default()
	hero := block[*Hero](t, c, "hero")
	key := strings.Repeat("a", 32) + ".webp"
	hero.Image = Image{Desktop: Photo{URL: key}, Mobile: emptyPhoto()}
	errs := c.Ready(func(string) bool { return false })
	if !hasError(errs, "hero", "", "image.alt", "required") || !hasError(errs, "hero", "", "image.desktop.url", "missing_file") {
		t.Fatalf("%+v", errs)
	}
	// Прихований блок публікації не заважає.
	c.Blocks[0].Visible = false
	if errs := c.Ready(func(string) bool { return false }); len(errs) > 0 {
		t.Fatalf("hidden: %+v", errs)
	}
}

func TestPublic_soonTileClosesSection(t *testing.T) {
	c := Default()
	tiles := block[*Tiles](t, c, "tiles")
	tiles.Items[2].State = TileSoon
	tiles.Items[3].State = TileHidden
	pub := c.Public()

	got := block[*Tiles](t, pub, "tiles").Items
	if len(got) != 5 {
		t.Fatalf("tiles: %d", len(got))
	}
	if s := got[2]; s.URL != "" || s.Image.Desktop.URL != "" || s.ButtonLabel != "" || s.Badge == "" || s.Icon == "" || s.Title == "" {
		t.Fatalf("soon tile: %+v", s)
	}
	if hasBlock(pub, "specialists") || !hasBlock(pub, "routes") {
		t.Fatal("collections do not follow the section state")
	}
	isServices := func(l Link) bool { return l.Section == SectionServices }
	if slices.ContainsFunc(block[*Join](t, pub, "join").Items, isServices) ||
		slices.ContainsFunc(pub.Header.Links, isServices) || slices.ContainsFunc(pub.Footer.Columns[0].Links, isServices) {
		t.Fatal("links to a closed section are public")
	}
	if n := len(block[*FAQ](t, pub, "faq").Items); n != 8 {
		t.Fatalf("faq: %d", n)
	}
	// Вихідний зміст не змінюється: фото й адреса лишаються в адмінці.
	if tiles.Items[2].URL != "/servis/" || tiles.Items[2].Image.Desktop.URL == "" || len(tiles.Items) != 6 {
		t.Fatal("public view changed the source")
	}
	// Стан плитки діє і тоді, коли блок плиток приховано.
	c.Blocks[1].Visible = false
	if pub := c.Public(); hasBlock(pub, "tiles") || hasBlock(pub, "specialists") {
		t.Fatal("hidden tiles block opened the section")
	}
}

func TestPublic_dropsHiddenAndEmpty(t *testing.T) {
	c := Default()
	c.Blocks[3].Visible = false
	join := block[*Join](t, c, "join")
	for i := range join.Items {
		join.Items[i].Visible = false
	}
	c.Footer.Columns[1].Visible = false
	pub := c.Public()
	if hasBlock(pub, "quote") || hasBlock(pub, "join") || len(pub.Footer.Columns) != 1 {
		t.Fatal("hidden content is public")
	}
}
