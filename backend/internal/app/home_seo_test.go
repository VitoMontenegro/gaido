package app_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/homepage"
)

type seoMetaView struct {
	Title     string   `json:"title"`
	JsonLd    []string `json:"json_ld"`
	CrawlBody struct {
		H1         string   `json:"h1"`
		Paragraphs []string `json:"paragraphs"`
		Sections   []struct {
			Title      string   `json:"title"`
			Paragraphs []string `json:"paragraphs"`
			Links      []struct {
				Label string `json:"label"`
				Href  string `json:"href"`
			} `json:"links"`
		} `json:"sections"`
		FAQ []struct {
			Question string `json:"question"`
		} `json:"faq"`
	} `json:"crawl_body"`
}

func (v seoMetaView) hrefs() (out []string) {
	for _, s := range v.CrawlBody.Sections {
		for _, l := range s.Links {
			out = append(out, l.Href)
		}
	}
	return out
}

func (v seoMetaView) linksTo(part string) bool {
	return slices.ContainsFunc(v.hrefs(), func(href string) bool { return strings.Contains(href, part) })
}

// text — увесь серверний текст і розмітка сторінки.
func (v seoMetaView) text(t *testing.T) string {
	t.Helper()
	body, err := json.Marshal(v.CrawlBody)
	if err != nil {
		t.Fatal(err)
	}
	return string(body) + strings.Join(v.JsonLd, "")
}

func (v seoMetaView) ldTypes(t *testing.T) (out []string) {
	t.Helper()
	for _, raw := range v.JsonLd {
		var block struct {
			Type string `json:"@type"`
		}
		if err := json.Unmarshal([]byte(raw), &block); err != nil {
			t.Fatal(err)
		}
		out = append(out, block.Type)
	}
	return out
}

func (e *homeEnv) seo(path, host string) seoMetaView {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, http.MethodGet, "/api/v1/seo/page-meta?path="+path+"&host="+host, nil, "", nil)
	if res.code != 200 {
		e.t.Fatalf("page-meta %s: %d %s", path, res.code, res.body)
	}
	return decodeJSON[seoMetaView](e.t, res.body)
}

func (e *homeEnv) configure(change func(*homepage.Content)) {
	e.t.Helper()
	c := homepage.Default()
	change(&c)
	e.publish(e.save(e.draft().Revision, c).Revision)
}

func TestHomeSEO_emptyDatabase(t *testing.T) {
	e := newHomeEnv(t)
	got := e.seo("/", "localhost")
	if got.CrawlBody.H1 != "Будь своїм серед своїх" || len(got.CrawlBody.FAQ) != 9 {
		t.Fatalf("h1=%q faq=%d", got.CrawlBody.H1, len(got.CrawlBody.FAQ))
	}
	if types := got.ldTypes(t); !slices.Equal(types, []string{"Organization", "WebSite", "FAQPage"}) {
		t.Fatalf("json-ld: %v", types)
	}
	for _, href := range []string{"/svit/countries", "/svit/guides", "/news", "/vezu/", "/servis/", "/#about", "mailto:helpgaido@gmail.com"} {
		if !got.linksTo(href) {
			t.Errorf("no link %s: %v", href, got.hrefs())
		}
	}
	for _, want := range []string{"Gaido UA єднає", "Для кого платформа", "Ми віримо", "Страхування", "SearchAction"} {
		if !strings.Contains(got.text(t), want) {
			t.Errorf("no %q", want)
		}
	}
	if got.linksTo("/about") && !got.linksTo("/#about") || got.linksTo("/svit/about") {
		t.Errorf("old about link: %v", got.hrefs())
	}
}

func TestHomeSEO_hiddenBlockAndQuestion(t *testing.T) {
	e := newHomeEnv(t)
	e.configure(func(c *homepage.Content) {
		for i, b := range c.Blocks {
			switch d := b.Data.(type) {
			case *homepage.Quote:
				c.Blocks[i].Visible = false
			case *homepage.FAQ:
				d.Items[0].Visible = false
			}
		}
	})
	got := e.seo("/", "localhost")
	text := got.text(t)
	for _, hidden := range []string{"Ми віримо", "Як обрати екскурсію чи тур українською?"} {
		if strings.Contains(text, hidden) {
			t.Errorf("hidden text is visible: %q", hidden)
		}
	}
	if len(got.CrawlBody.FAQ) != 8 {
		t.Errorf("faq = %d", len(got.CrawlBody.FAQ))
	}
}

func TestHomeSEO_closedSection(t *testing.T) {
	e := newHomeEnv(t)
	e.configure(func(c *homepage.Content) {
		for _, b := range c.Blocks {
			if d, ok := b.Data.(*homepage.Tiles); ok {
				d.Items[0].State = homepage.TileSoon // guides
			}
		}
	})
	got := e.seo("/", "localhost")
	// Форум і журнал не належать розділу: їхні посилання лишаються, як і на сторінці.
	for _, href := range []string{"/svit/search", "/svit/tours", "/svit/countries", "/svit/guides", "/svit/register/"} {
		if got.linksTo(href) {
			t.Errorf("closed section link %s: %v", href, got.hrefs())
		}
	}
	text := got.text(t)
	for _, hidden := range []string{"Як обрати екскурсію чи тур українською?", "Обрати тур", "SearchAction"} {
		if strings.Contains(text, hidden) {
			t.Errorf("closed section text: %q", hidden)
		}
	}
}

func TestHomeSEO_publicationIsImmediate(t *testing.T) {
	e := newHomeEnv(t)
	e.configure(func(c *homepage.Content) { c.Blocks[0].Data.(*homepage.Hero).Title = "Перший заголовок" })
	if h1 := e.seo("/", "localhost").CrawlBody.H1; h1 != "Перший заголовок" {
		t.Fatalf("h1 = %q", h1)
	}
	draft := homepage.Default()
	draft.Blocks[0].Data.(*homepage.Hero).Title = "Другий заголовок"
	saved := e.save(e.draft().Revision, draft)
	if h1 := e.seo("/", "localhost").CrawlBody.H1; h1 != "Перший заголовок" {
		t.Fatalf("draft is visible: %q", h1)
	}
	e.publish(saved.Revision)
	if h1 := e.seo("/", "localhost").CrawlBody.H1; h1 != "Другий заголовок" {
		t.Fatalf("after publish h1 = %q", h1)
	}
}

func TestHomeSEO_feedCardsAreLinks(t *testing.T) {
	e := newFeedEnv(t)
	id := e.excursion(e.guide(), day1)
	got := e.home.seo("/", "localhost")
	if id == 0 || !got.linksTo("/svit/excursion/"+e.country+"-e") {
		t.Fatalf("no card link: %v", got.hrefs())
	}
}

// Сторінка /svit кешується на хвилину, тому кожна перевірка бере свій host.
func TestHomeSEO_svitAbout(t *testing.T) {
	e := newHomeEnv(t)
	hasAbout := func(host string) bool {
		return slices.ContainsFunc(e.seo("/svit", host).CrawlBody.Sections, func(s struct {
			Title      string   `json:"title"`
			Paragraphs []string `json:"paragraphs"`
			Links      []struct {
				Label string `json:"label"`
				Href  string `json:"href"`
			} `json:"links"`
		}) bool {
			return strings.HasPrefix(s.Title, "Про ")
		})
	}
	if hasAbout("staging.gaido-ua.com") {
		t.Error("about block is hidden by default")
	}
	e.call(http.MethodPut, homeSettings, map[string]any{"svit_about_visible": true}, 200)
	if !hasAbout("www.gaido-ua.com") {
		t.Error("about block is enabled but missing")
	}
}
