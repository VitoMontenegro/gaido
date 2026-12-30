package homepage

import (
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vitomonte/experts-tourister/internal/sanitize"
)

// FieldError вказує на конкретне поле: блок, елемент у ньому та шлях до поля.
// Для шапки й підвалу block_id дорівнює «header» і «footer».
type FieldError struct {
	BlockID   string `json:"block_id"`
	BlockType string `json:"block_type"`
	ItemID    string `json:"item_id,omitempty"`
	Field     string `json:"field"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}

const (
	maxLine   = 200
	maxText   = 2000
	maxURL    = 500
	maxItems  = 50
	maxCards  = 12
	blockHead = "header"
	blockFoot = "footer"
)

var (
	idRe       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	countryRe  = regexp.MustCompile(`^[a-z0-9-]{1,100}$`)
	iconRe     = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	mediaKeyRe = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|jpeg|png|webp)$`)
	staticRe   = regexp.MustCompile(`^/images/[A-Za-z0-9_/-]+\.(jpg|jpeg|png|webp|avif)$`)

	sections    = []string{"", SectionGuides, SectionTransport, SectionServices, SectionHotels, SectionFlights, SectionInsurance}
	backgrounds = []string{"white", "mint", "page"}
	tileStates  = []string{TileHidden, TileSoon, TileActive}
	sources     = []string{SourceExcursions, SourceTours, SourceRoutes, SourceSpecialists}
)

type validator struct {
	blockID, blockType, itemID string
	errs                       []FieldError
	// mediaExists перевіряє завантажений файл за ключем.
	mediaExists func(key string) bool
}

func (v *validator) fail(field, code, message string) {
	v.errs = append(v.errs, FieldError{v.blockID, v.blockType, v.itemID, field, code, message})
}

// Clean очищає тексти на місці та перевіряє формат. Незаповнені поля чернетці дозволені.
func (c *Content) Clean() []FieldError {
	v := &validator{}
	c.checkBlockSet(v)
	for i := range c.Blocks {
		b := &c.Blocks[i]
		v.blockID, v.blockType, v.itemID = b.ID, b.Type, ""
		if b.Data != nil {
			b.Data.clean(v)
		}
	}
	v.blockID, v.blockType, v.itemID = blockHead, blockHead, ""
	v.links(&c.Header.Links, "links")
	v.blockID, v.blockType, v.itemID = blockFoot, blockFoot, ""
	c.Footer.clean(v)
	return v.errs
}

// Ready перевіряє, чи можна публікувати. Приховане не перевіряється.
func (c Content) Ready(mediaExists func(key string) bool) []FieldError {
	v := &validator{mediaExists: mediaExists}
	for _, b := range c.Blocks {
		if b.Visible && b.Data != nil {
			v.blockID, v.blockType, v.itemID = b.ID, b.Type, ""
			b.Data.ready(v)
		}
	}
	v.blockID, v.blockType, v.itemID = blockHead, blockHead, ""
	v.linksReady(c.Header.Links)
	v.blockID, v.blockType, v.itemID = blockFoot, blockFoot, ""
	c.Footer.ready(v)
	return v.errs
}

// checkBlockSet: блоки можна переставляти й ховати, але не додавати чи видаляти.
func (c *Content) checkBlockSet(v *validator) {
	want := map[string]string{}
	for _, b := range Default().Blocks {
		want[b.ID] = b.Type
	}
	for _, b := range c.Blocks {
		v.blockID, v.blockType = b.ID, b.Type
		if want[b.ID] != b.Type {
			v.fail("id", "unknown_block", "Невідомий або повторений блок")
			continue
		}
		delete(want, b.ID)
	}
	for _, b := range Default().Blocks {
		if _, missing := want[b.ID]; missing {
			v.blockID, v.blockType = b.ID, b.Type
			v.fail("id", "missing_block", "Блок не можна видалити, його можна приховати")
		}
	}
}

// plain прибирає розмітку. Повтор потрібен для кодованої: «&lt;b&gt;» після першого проходу стає тегом.
func plain(s string) string {
	for range 5 {
		next := sanitize.Text(s)
		if next == s {
			break
		}
		s = next
	}
	return s
}

func (v *validator) length(s, field string, limit int) {
	if utf8.RuneCountInString(s) > limit {
		v.fail(field, "too_long", "Текст задовгий")
	}
}

// line — текст в один рядок.
func (v *validator) line(s *string, field string) {
	*s = strings.Join(strings.Fields(plain(*s)), " ")
	v.length(*s, field, maxLine)
}

// text — текст, де переноси рядків зберігаються.
func (v *validator) text(s *string, field string) {
	*s = strings.ReplaceAll(plain(*s), "\r\n", "\n")
	v.length(*s, field, maxText)
}

func (v *validator) oneOf(s, field string, allowed []string) {
	if !slices.Contains(allowed, s) {
		v.fail(field, "invalid", "Недопустиме значення")
	}
}

func (v *validator) icon(s, field string) {
	if s != "" && !iconRe.MatchString(s) {
		v.fail(field, "invalid", "Недопустима назва іконки")
	}
}

func (v *validator) limit(n int, field string) {
	if n < 1 || n > maxCards {
		v.fail(field, "invalid", "Кількість карток — від 1 до 12")
	}
}

func (v *validator) link(s *string, field string) {
	*s = strings.TrimSpace(*s)
	if *s != "" && !validLink(*s) {
		v.fail(field, "bad_link", "Вкажіть адресу на сайті, що починається з «/», або повну адресу з https://")
	}
}

func validLink(s string) bool {
	if len(s) > maxURL || strings.ContainsFunc(s, func(r rune) bool {
		return r == '\\' || unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return false
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Hostname() != "" && u.User == nil
	case "mailto":
		_, err := mail.ParseAddress(u.Opaque)
		return err == nil
	case "tel":
		return u.Opaque != ""
	case "":
	default:
		return false
	}
	if strings.HasPrefix(s, "#") {
		return len(s) > 1
	}
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
		return false
	}
	return !slices.Contains(strings.Split(u.Path, "/"), "..") && u.Path != "/api" && !strings.HasPrefix(u.Path, "/api/")
}

func (v *validator) image(img *Image, field string) {
	v.line(&img.Alt, field+".alt")
	v.photo(&img.Desktop, field+".desktop")
	v.photo(&img.Mobile, field+".mobile")
}

func (v *validator) photo(p *Photo, field string) {
	p.URL = strings.TrimSpace(p.URL)
	if p.URL == "" {
		*p = emptyPhoto()
		return
	}
	external := strings.HasPrefix(p.URL, "https://") && validLink(p.URL)
	if !mediaKeyRe.MatchString(p.URL) && !staticRe.MatchString(p.URL) && !external {
		v.fail(field+".url", "bad_image", "Завантажте фото або вкажіть адресу з https://")
	}
	if p.OriginalURL != "" || p.Crop != nil {
		if v.blockType != TypeHero || !(mediaKeyRe.MatchString(p.OriginalURL) || staticRe.MatchString(p.OriginalURL) || (strings.HasPrefix(p.OriginalURL, "https://") && validLink(p.OriginalURL))) {
			v.fail(field+".url", "bad_image", "Перевірте адресу оригіналу")
		}
		if c := p.Crop; c != nil && (c.X < 0 || c.Y < 0 || c.Width <= 0 || c.Height <= 0 || c.X > 100000-c.Width || c.Y > 100000-c.Height) {
			v.fail(field+".url", "bad_crop", "Перевірте розміри рамки")
		}
	}
	if p.FocusX < 0 || p.FocusX > 100 || p.FocusY < 0 || p.FocusY > 100 {
		v.fail(field, "bad_focus", "Точка фокуса має бути в межах фото")
	}
}

func (v *validator) required(s, field, message string) {
	if s == "" {
		v.fail(field, "required", message)
	}
}

// imageReady: у показаного фото має бути файл і опис.
func (v *validator) imageReady(img Image, field string) {
	if img.Desktop.URL == "" && img.Mobile.URL == "" {
		return
	}
	v.required(img.Desktop.URL, field+".desktop.url", "Додайте фото для компʼютера")
	v.required(img.Alt, field+".alt", "Додайте опис фото")
	for _, p := range []struct{ name, url string }{{"desktop", img.Desktop.URL}, {"mobile", img.Mobile.URL}, {"desktop", img.Desktop.OriginalURL}, {"mobile", img.Mobile.OriginalURL}} {
		if v.mediaExists != nil && mediaKeyRe.MatchString(p.url) && !v.mediaExists(p.url) {
			v.fail(field+"."+p.name+".url", "missing_file", "Файл фото не знайдено, завантажте його ще раз")
		}
	}
}

// items обходить елементи списку: перевіряє кількість і унікальність id.
func items[T any](v *validator, list *[]T, field string, id func(*T) string, each func(*T)) {
	if *list == nil {
		*list = []T{}
	}
	if len(*list) > maxItems {
		v.fail(field, "too_many", "Забагато елементів")
		return
	}
	parent := v.itemID
	seen := map[string]bool{}
	for i := range *list {
		item := &(*list)[i]
		v.itemID = id(item)
		if !idRe.MatchString(v.itemID) || seen[v.itemID] {
			v.fail("id", "bad_id", "Елемент без ідентифікатора або з повтореним")
		}
		seen[v.itemID] = true
		each(item)
	}
	v.itemID = parent
}

func (v *validator) links(list *[]Link, field string) {
	items(v, list, field, func(l *Link) string { return l.ID }, func(l *Link) {
		v.line(&l.Label, "label")
		v.link(&l.URL, "url")
		v.oneOf(l.Section, "section", sections)
	})
}

func (v *validator) linksReady(list []Link) {
	parent := v.itemID
	for _, l := range list {
		if l.Visible {
			v.itemID = l.ID
			v.required(l.Label, "label", "Додайте назву посилання")
			v.required(l.URL, "url", "Додайте адресу посилання")
		}
	}
	v.itemID = parent
}

func (d *Hero) clean(v *validator) {
	v.line(&d.Eyebrow, "eyebrow")
	v.line(&d.Title, "title")
	v.text(&d.Text, "text")
	v.image(&d.Image, "image")
}

func (d *Hero) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	v.imageReady(d.Image, "image")
}

func (d *Tiles) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	items(v, &d.Items, "items", func(t *Tile) string { return t.ID }, func(t *Tile) {
		v.oneOf(t.Section, "section", sections)
		v.oneOf(t.State, "state", tileStates)
		v.line(&t.Title, "title")
		v.text(&t.Text, "text")
		v.icon(t.Icon, "icon")
		v.line(&t.Badge, "badge")
		v.line(&t.ButtonLabel, "button_label")
		v.link(&t.URL, "url")
		v.image(&t.Image, "image")
	})
}

func (d *Tiles) ready(v *validator) {
	for _, t := range d.Items {
		v.itemID = t.ID
		if t.State != TileHidden {
			v.required(t.Title, "title", "Додайте назву плитки")
		}
		switch t.State {
		case TileActive:
			v.required(t.Image.Desktop.URL, "image.desktop.url", "Додайте фото: без нього плитка не може бути активною")
			v.required(t.URL, "url", "Додайте адресу: без неї плитка не може бути активною")
			v.required(t.ButtonLabel, "button_label", "Додайте напис на кнопці")
			if t.Image.Desktop.URL != "" {
				v.imageReady(t.Image, "image")
			}
		case TileSoon:
			v.required(t.Icon, "icon", "Оберіть іконку")
			v.required(t.Badge, "badge", "Додайте мітку, наприклад «Незабаром»")
		}
	}
	v.itemID = ""
}

func (d *About) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Eyebrow, "eyebrow")
	v.line(&d.Title, "title")
	v.text(&d.Lead, "lead")
	if len(d.Paragraphs) > maxItems {
		v.fail("paragraphs", "too_many", "Забагато абзаців")
	}
	for i := range d.Paragraphs {
		v.text(&d.Paragraphs[i], "paragraphs")
	}
	d.Paragraphs = keep(d.Paragraphs, func(p string) bool { return p != "" })
	v.line(&d.MissionTitle, "mission_title")
	v.text(&d.Mission, "mission")
	v.image(&d.Image, "image")
}

func (d *About) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	v.imageReady(d.Image, "image")
}

func (d *Quote) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.text(&d.Text, "text")
}

func (d *Quote) ready(v *validator) {
	v.required(d.Text, "text", "Додайте текст цитати")
}

func (d *Audience) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Title, "title")
	items(v, &d.Items, "items", func(i *AudienceItem) string { return i.ID }, func(i *AudienceItem) {
		v.icon(i.Icon, "icon")
		v.line(&i.Title, "title")
		v.text(&i.Text, "text")
	})
	v.line(&d.NoteTitle, "note_title")
	v.text(&d.Note, "note")
}

func (d *Audience) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	for _, i := range d.Items {
		if i.Visible {
			v.itemID = i.ID
			v.required(i.Title, "title", "Додайте назву картки")
			v.required(i.Text, "text", "Додайте текст картки")
		}
	}
	v.itemID = ""
}

func (d *Collection) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Title, "title")
	v.oneOf(d.Source, "source", sources)
	v.oneOf(d.Section, "section", sections)
	d.Country = strings.TrimSpace(d.Country)
	if d.Country != "" && !countryRe.MatchString(d.Country) {
		v.fail("country", "invalid", "Оберіть країну зі списку")
	}
	v.limit(d.Limit, "limit")
	v.line(&d.AllLabel, "all_label")
	v.link(&d.AllURL, "all_url")
	v.line(&d.CardLabel, "card_label")
}

func (d *Collection) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	v.required(d.AllLabel, "all_label", "Додайте напис посилання «Усі»")
	v.required(d.AllURL, "all_url", "Додайте адресу посилання «Усі»")
}

func (d *Reviews) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Title, "title")
	v.limit(d.Limit, "limit")
}

func (d *Reviews) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
}

func (d *Join) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Title, "title")
	v.text(&d.Text, "text")
	v.links(&d.Items, "items")
}

func (d *Join) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	v.linksReady(d.Items)
}

func (d *FAQ) clean(v *validator) {
	v.oneOf(d.Background, "background", backgrounds)
	v.line(&d.Title, "title")
	items(v, &d.Items, "items", func(i *FAQItem) string { return i.ID }, func(i *FAQItem) {
		v.oneOf(i.Section, "section", sections)
		v.line(&i.Question, "question")
		v.text(&i.Answer, "answer")
	})
}

func (d *FAQ) ready(v *validator) {
	v.required(d.Title, "title", "Додайте заголовок")
	for _, i := range d.Items {
		if i.Visible {
			v.itemID = i.ID
			v.required(i.Question, "question", "Додайте запитання")
			v.required(i.Answer, "answer", "Додайте відповідь")
		}
	}
	v.itemID = ""
}

func (f *Footer) clean(v *validator) {
	v.line(&f.Tagline, "tagline")
	v.line(&f.Copyright, "copyright")
	v.line(&f.TopLabel, "top_label")
	items(v, &f.Columns, "columns", func(c *FooterColumn) string { return c.ID }, func(c *FooterColumn) {
		v.line(&c.Title, "title")
		v.links(&c.Links, "links")
	})
	v.line(&f.Contacts.Title, "contacts.title")
	f.Contacts.Email = strings.TrimSpace(f.Contacts.Email)
	if f.Contacts.Email != "" {
		if a, err := mail.ParseAddress(f.Contacts.Email); err != nil || a.Address != f.Contacts.Email {
			v.fail("contacts.email", "bad_email", "Невірний формат email")
		}
	}
	v.links(&f.Contacts.Links, "contacts.links")
	v.links(&f.Legal, "legal")
}

func (f *Footer) ready(v *validator) {
	for _, c := range f.Columns {
		if c.Visible {
			v.itemID = c.ID
			v.required(c.Title, "title", "Додайте назву колонки")
			v.linksReady(c.Links)
		}
	}
	v.itemID = ""
	v.linksReady(f.Contacts.Links)
	v.linksReady(f.Legal)
}

// У розділах редактор керує лише фото. Заголовок, пошук і меню належать самій сторінці.
func (c *Content) CleanForPage(page string) []FieldError {
	if page == "" {
		return c.Clean()
	}
	v := &validator{blockID: TypeHero, blockType: TypeHero}
	if len(c.Blocks) != 1 || c.Blocks[0].ID != TypeHero || c.Blocks[0].Type != TypeHero || c.Blocks[0].Data == nil {
		v.fail("image", "bad_banner", "Вкажіть один банер сторінки")
		return v.errs
	}
	img := c.Blocks[0].Data.(*Hero).Image
	v.image(&img, "image")
	*c = DefaultForPage(page)
	c.Blocks[0].Data.(*Hero).Image = img
	return v.errs
}

func (c Content) ReadyForPage(page string, exists func(string) bool) []FieldError {
	if page == "" {
		return c.Ready(exists)
	}
	v := &validator{blockID: TypeHero, blockType: TypeHero, mediaExists: exists}
	img := c.Blocks[0].Data.(*Hero).Image
	if img.Desktop.URL == "" && img.Mobile.URL == "" {
		v.fail("image.desktop.url", "required", "Додайте фото для компʼютера")
	}
	v.imageReady(img, "image")
	return v.errs
}
