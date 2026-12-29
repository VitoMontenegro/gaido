package handlers

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/homepage"
)

// Серверний HTML головної порталу: той самий опублікований зміст і ті самі правила
// видимості, що й у GET /home та GET /home/feed.

func (h *Handlers) portalHomePageMeta(ctx context.Context) *SpaPageMeta {
	apex := h.publicBaseURL()
	meta := &SpaPageMeta{
		Title:       pageTitleSuffix(seoPortalHomeTitle),
		Description: seoPortalHomeDescription,
		Canonical:   apex + "/",
		OgImage:     apex + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp",
	}
	content := homepage.Default()
	if h.HomePage != nil {
		published, _, err := h.LoadPublishedHome(ctx)
		if err != nil {
			// Тексти за замовчуванням показали б розділи, закриті на цьому сайті.
			if h.Log != nil {
				h.Log.Error("home meta: load failed", "error", err)
			}
			meta.JsonLd = portalHomeJsonLd(apex, homepage.Content{})
			return meta.withBody(newCrawlBody(seoPortalHomeTitle, seoPortalHomeDescription))
		}
		content = published
	}
	public := content.Public()
	meta.JsonLd = portalHomeJsonLd(apex, public)
	return meta.withBody(portalHomeBody(apex, public, h.portalHomeFeed(ctx, content)))
}

func (h *Handlers) portalHomeFeed(ctx context.Context, content homepage.Content) homepage.Feed {
	if h.DB == nil {
		return homepage.Feed{}
	}
	return content.LoadFeed(ctx, h.homeFeedSources(), func(source string, err error) {
		if h.Log != nil {
			h.Log.Error("home meta: feed source failed", "source", source, "error", err)
		}
	})
}

// portalHomeJsonLd повторює buildPortalHomeJsonLd з hubSeo.ts: клієнт замінює ці блоки своїми.
func portalHomeJsonLd(apex string, public homepage.Content) []string {
	siteURL := apex + "/"
	website := buildWebSiteSearchJSON(siteURL, apex+"/svit/search?q={search_term_string}")
	if !hasSectionLink(public, homepage.SectionGuides) {
		delete(website, "potentialAction")
	}
	var faq []faqItem
	for _, block := range public.Blocks {
		if d, ok := block.Data.(*homepage.FAQ); ok {
			for _, item := range d.Items {
				faq = append(faq, faqItem{question: item.Question, answer: html.EscapeString(item.Answer)})
			}
		}
	}
	blocks := []any{buildOrganizationJSON(siteURL), website}
	if page := buildFaqPageJSON(faq); page != nil {
		blocks = append(blocks, page)
	}
	return appendJsonLd(nil, blocks...)
}

func hasSectionLink(public homepage.Content, section string) bool {
	links := public.Header.Links
	for _, column := range public.Footer.Columns {
		links = append(links[:len(links):len(links)], column.Links...)
	}
	for _, l := range links {
		if l.Section == section {
			return true
		}
	}
	return false
}

// homeHref: «#якір» веде на головну, mailto:, tel: та https: лишаються як є.
func homeHref(apex, url string) string {
	switch {
	case strings.HasPrefix(url, "/"):
		return absURL(apex, url)
	case strings.HasPrefix(url, "#"):
		return apex + "/" + url
	}
	return url
}

func homeCrawlLinks(apex string, links []homepage.Link) []CrawlLink {
	out := make([]CrawlLink, 0, len(links))
	for _, l := range links {
		if l.Label != "" && l.URL != "" {
			out = append(out, crawlLink(l.Label, homeHref(apex, l.URL)))
		}
	}
	return out
}

func homeCardLink(apex string, card any) (CrawlLink, bool) {
	var title, url string
	switch c := card.(type) {
	case homepage.ExcursionCard:
		title, url = c.Title, c.URL
	case homepage.TourCard:
		title, url = c.Title, c.URL
	case homepage.RouteCard:
		title, url = c.Title, c.URL
	case homepage.SpecialistCard:
		title, url = c.Name, c.URL
		if c.Specialization != "" {
			title += " • " + c.Specialization
		}
	}
	return crawlLink(title, homeHref(apex, url)), title != "" && url != ""
}

// portalHomeBody складає текст блоками в порядку сторінки. public — вже без прихованого.
func portalHomeBody(apex string, public homepage.Content, feed homepage.Feed) CrawlBody {
	cards := map[string][]any{}
	for _, c := range feed.Collections {
		cards[c.ID] = c.Items
	}
	// H1 — заголовок банера; без банера сторінка показує прихований заголовок з назвою.
	body := newCrawlBody(seoPortalHomeTitle)
	for _, block := range public.Blocks {
		if d, ok := block.Data.(*homepage.Hero); ok {
			if d.Title != "" {
				body.H1 = d.Title
			}
			body.Paragraphs = compactParagraphs(append([]string{d.Eyebrow}, splitParagraphs(d.Text)...))
		}
	}
	body = body.withSection("", nil, homeCrawlLinks(apex, public.Header.Links))

	for _, block := range public.Blocks {
		switch d := block.Data.(type) {
		case *homepage.Tiles:
			for _, tile := range d.Items {
				var links []CrawlLink
				if tile.URL != "" && tile.ButtonLabel != "" {
					links = []CrawlLink{crawlLink(tile.ButtonLabel, homeHref(apex, tile.URL))}
				}
				body = body.withSection(tile.Title, append(splitParagraphs(tile.Text), tile.Badge), links)
			}
		case *homepage.About:
			paragraphs := append([]string{d.Eyebrow}, splitParagraphs(d.Lead)...)
			for _, p := range d.Paragraphs {
				paragraphs = append(paragraphs, splitParagraphs(p)...)
			}
			if d.Mission != "" && d.MissionTitle != "" {
				paragraphs = append(paragraphs, d.MissionTitle+" — "+d.Mission)
			} else {
				paragraphs = append(paragraphs, d.Mission)
			}
			body = body.withSection(d.Title, paragraphs, nil)
		case *homepage.Quote:
			body = body.withSection("", splitParagraphs(d.Text), nil)
		case *homepage.Audience:
			var paragraphs []string
			for _, item := range d.Items {
				paragraphs = append(paragraphs, item.Title)
				paragraphs = append(paragraphs, splitParagraphs(item.Text)...)
			}
			paragraphs = append(paragraphs, d.NoteTitle)
			paragraphs = append(paragraphs, splitParagraphs(d.Note)...)
			body = body.withSection(d.Title, paragraphs, nil)
		case *homepage.Collection:
			var links []CrawlLink
			for _, card := range cards[block.ID] {
				if l, ok := homeCardLink(apex, card); ok {
					links = append(links, l)
				}
			}
			// Порожньої підбірки на сторінці немає разом із заголовком.
			if len(links) == 0 {
				continue
			}
			if d.AllLabel != "" && d.AllURL != "" {
				links = append(links, crawlLink(d.AllLabel, homeHref(apex, d.AllURL)))
			}
			body = body.withSection(d.Title, nil, links)
		case *homepage.Reviews:
			if feed.Reviews == nil || len(feed.Reviews.Items) == 0 {
				continue
			}
			var paragraphs []string
			for _, r := range feed.Reviews.Items {
				paragraphs = append(paragraphs, fmt.Sprintf("%s · %d з 5 · %s: %s", r.AuthorName, r.Rating, r.SectionLabel, r.Text))
			}
			body = body.withSection(d.Title, paragraphs, nil)
		case *homepage.Join:
			body = body.withSection(d.Title, splitParagraphs(d.Text), homeCrawlLinks(apex, d.Items))
		case *homepage.FAQ:
			body.FAQTitle = d.Title
			for _, item := range d.Items {
				// CrawlBody вставляє відповідь як HTML, а в редакторі це простий текст.
				body = body.withFAQ([]faqItem{{question: item.Question, answer: html.EscapeString(item.Answer)}})
			}
		}
	}

	footer := public.Footer
	body = body.withSection("", []string{footer.Tagline}, nil)
	for _, column := range footer.Columns {
		body = body.withSection(column.Title, nil, homeCrawlLinks(apex, column.Links))
	}
	contacts := homeCrawlLinks(apex, footer.Contacts.Links)
	if email := footer.Contacts.Email; email != "" {
		contacts = append([]CrawlLink{crawlLink(email, "mailto:"+email)}, contacts...)
	}
	if len(contacts) > 0 {
		body = body.withSection(footer.Contacts.Title, nil, contacts)
	}
	return body.withSection("", nil, homeCrawlLinks(apex, footer.Legal))
}
