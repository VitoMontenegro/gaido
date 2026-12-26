package handlers

import (
	"context"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vitomonte/experts-tourister/internal/domain"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

func (h *Handlers) publicBaseURL() string {
	base := strings.TrimRight(h.Cfg.PublicBaseURL, "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	return base
}

// SpaPageMeta — page-specific HTML head for SPA crawlers (injected before JS).
type SpaPageMeta struct {
	Title       string
	Description string
	Canonical   string
	OgImage     string
	NoIndex     bool
	// LargeImagePreview asks Google to use a large thumbnail (country catalog covers).
	LargeImagePreview bool
	JsonLd            []string
	CrawlBody         CrawlBody
}

func pageTitleSuffix(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Gaido UA"
	}
	return name + " | Gaido UA"
}

func truncateDesc(s string, max int) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	cut := runes[:max]
	if max < len(runes) && !unicode.IsSpace(runes[max]) {
		if i := lastRuneSpace(cut); i > max/2 {
			cut = cut[:i]
		}
	}
	return strings.TrimSpace(string(cut))
}

func lastRuneSpace(runes []rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if unicode.IsSpace(runes[i]) {
			return i
		}
	}
	return -1
}

func (h *Handlers) mediaPublicURL(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	return h.publicBaseURL() + "/api/v1/media/public/" + key
}

func (h *Handlers) resolveSEOImage(img, fallback string) string {
	img = strings.TrimSpace(img)
	if img == "" {
		return fallback
	}
	switch {
	case strings.HasPrefix(img, "http://"), strings.HasPrefix(img, "https://"):
		return img
	case strings.HasPrefix(img, "/"):
		return h.publicBaseURL() + img
	default:
		return h.mediaPublicURL(img)
	}
}

func isPortalHome(host, path string) bool {
	switch strings.TrimSuffix(path, "/") {
	case "", "/":
	default:
		return false
	}
	switch normalizeHost(host) {
	case "gaido-ua.com", "www.gaido-ua.com", "staging.gaido-ua.com", "localhost", "127.0.0.1":
		return true
	default:
		return false
	}
}

func (h *Handlers) portalHomePageMeta(ctx context.Context) *SpaPageMeta {
	apex := h.publicBaseURL()
	defaultImage := apex + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp"
	hub := h.LoadPortalHubContent(ctx)
	title := strings.TrimSpace(hub.Title)
	if title == "" {
		title = seoPortalHomeTitle
	}
	lead := strings.TrimSpace(hub.Lead)
	if lead == "" {
		lead = seoPortalHomeLead
	}
	body := newCrawlBody(title, lead)
	for _, card := range hub.Cards {
		href := ""
		switch card.ID {
		case "guides":
			href = absURL(apex, "/svit/")
		case "transport":
			href = absURL(apex, "/vezu/")
		case "services":
			href = absURL(apex, "/servis/")
		}
		body = body.withSection(card.Title, splitParagraphs(card.Text), []CrawlLink{crawlLink(card.Title, href)})
	}
	if h.Reviews != nil {
		if reviews, err := h.Reviews.ListRecentPublished(ctx, 3, 0); err == nil && len(reviews) > 0 {
			var paragraphs []string
			for _, review := range reviews {
				name := strings.TrimSpace(review.AuthorName)
				if name == "" {
					name = "Мандрівник"
				}
				text := strings.TrimSpace(review.Text)
				if text == "" {
					text = "Без коментаря"
				}
				paragraphs = append(paragraphs, fmt.Sprintf("%s · %d з 5: %s", name, review.Rating, text))
			}
			body = body.withSection("Відгуки про гідів та екскурсії", paragraphs, []CrawlLink{crawlLink("Усі відгуки", apex+"/svit/reviews")})
		}
	}
	body = body.withFAQ(portalHomeFAQ())
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(title),
		Description: seoPortalHomeDescription,
		Canonical:   strings.TrimRight(apex, "/") + "/",
		OgImage:     defaultImage,
		JsonLd:      h.portalHomePageJsonLd(ctx, apex, apex+"/svit"),
	}).withBody(body)
}

func isPortalNewsHost(host string) bool {
	switch normalizeHost(host) {
	case "gaido-ua.com", "www.gaido-ua.com", "staging.gaido-ua.com", "localhost", "127.0.0.1":
		return true
	default:
		return false
	}
}

func (h *Handlers) resolveNewsMeta(ctx context.Context, path, base string) *SpaPageMeta {
	base = strings.TrimRight(base, "/")
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	defaultImage := h.publicBaseURL() + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp"
	if path == "/news" {
		var articles []domain.ArticleListItem
		if h.Articles != nil {
			articles, _ = h.Articles.ListPublished(ctx, domain.ArticleKindNews, 50, 0)
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoNewsHeading),
			Description: seoNewsDescription,
			Canonical:   base + "/news",
			OgImage:     defaultImage,
			JsonLd:      h.simpleBreadcrumbJsonLd(base, "Новини", "/news"),
		}).withBody(newCrawlBody(seoNewsHeading, seoNewsDescription).withSection("", nil, articleCrawlLinks(base, "/news", articles)))
	}
	if !strings.HasPrefix(path, "/news/") {
		return nil
	}
	slug := strings.TrimPrefix(path, "/news/")
	if slug == "" || strings.Contains(slug, "/") {
		return nil
	}
	if h.Articles == nil {
		return nil
	}
	a, err := h.Articles.GetPublishedBySlug(ctx, slug, domain.ArticleKindNews)
	if err != nil || a == nil {
		return nil
	}
	desc := truncateDesc(a.Excerpt, 160)
	if desc == "" {
		desc = truncateDesc(a.Title, 160)
	}
	img := defaultImage
	if a.CoverImageURL != "" {
		img = h.mediaPublicURL(a.CoverImageURL)
	}
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(a.Title),
		Description: desc,
		Canonical:   base + "/news/" + a.Slug,
		OgImage:     img,
		JsonLd:      h.newsArticleJsonLd(a, base),
	}).withBody(newCrawlBody(a.Title, append([]string{a.Excerpt}, htmlParagraphs(a.BodyHTML)...)...))
}

func (h *Handlers) ResolveSpaPageMeta(ctx context.Context, host, path string) *SpaPageMeta {
	meta := h.resolveSpaPageMeta(ctx, host, path)
	if meta != nil && !h.Cfg.SiteIndexable {
		meta.NoIndex = true
	}
	return meta
}

func (h *Handlers) resolveSpaPageMeta(ctx context.Context, host, path string) *SpaPageMeta {
	if isPortalHome(host, path) {
		return h.portalHomePageMeta(ctx)
	}
	if isPortalNewsHost(host) {
		if meta := h.resolveNewsMeta(ctx, path, h.publicBaseURL()); meta != nil {
			return meta
		}
	}
	if ok, route, base := sectionPage(host, path, h.publicBaseURL(), "/vezu", "vezu.gaido-ua.com"); ok {
		return h.resolveTransportMeta(ctx, route, base)
	}
	if ok, route, base := sectionPage(host, path, h.publicBaseURL(), "/servis", "servis.gaido-ua.com"); ok {
		return h.resolveServicesMeta(ctx, route, base)
	}

	ok, path, base := guidesPage(host, path, h.publicBaseURL())
	if !ok {
		return nil
	}

	defaultImage := h.publicBaseURL() + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp"

	switch {
	case path == "/":
		content := h.LoadHomeContent(ctx)
		title := strings.TrimSpace(content.SEOTitle)
		if title == "" || title == legacyHomeSEOTitle {
			title = seoHomeTitle
		}
		desc := truncateDesc(content.SEODescription, 160)
		if desc == "" || desc == legacyHomeSEODescription {
			desc = truncateDesc(content.HeroSubtitle, 160)
		}
		if desc == "" || desc == legacyHomeSEODescription {
			desc = seoHomeDescription
		}
		if h.Guides != nil && h.Geo != nil {
			_, guideCount, guideErr := h.Guides.ListPublicByName(ctx, nil, nil, "", 1, 0)
			countries, countryErr := h.Geo.ListCountryCatalog(ctx)
			countryCount := len(countries)
			if countryErr == nil && countryCount == 0 {
				points, err := h.Geo.ListMapPoints(ctx)
				if err != nil {
					countryErr = err
				} else {
					slugs := make(map[string]struct{})
					for _, point := range points {
						slugs[point.CountrySlug] = struct{}{}
					}
					countryCount = len(slugs)
				}
			}
			if guideErr == nil && countryErr == nil && guideCount >= 10 && countryCount >= 5 {
				desc = fmt.Sprintf("%d+ україномовних гідів у %d+ країнах. Обирайте екскурсію за містом і зв’язуйтеся з гідом напряму на Gaido UA.", guideCount/10*10, countryCount/5*5)
			}
		}
		destinations := h.ResolvePopularDestinations(ctx, content.PopularCitySlugs)
		featured := h.ResolveLatestExcursions(ctx, 8)
		if len(featured) == 0 {
			featured = h.ResolveFeaturedExcursions(ctx, 8)
		}
		var guides []domain.PublicGuideDTO
		if h.Featured != nil && h.Guides != nil {
			guides = h.ResolveFeaturedGuides(ctx, 4)
		}
		body := newCrawlBody(title, append([]string{desc}, splitParagraphs(seoGuidesHomeText)...)...)
		body = body.withSection("", nil, categoryTileLinks(base, content.CategoryTiles))
		body = body.withSection("Нові маршрути", nil, excursionCrawlLinks(base, featured))
		if h.Reviews != nil {
			if reviews, err := h.Reviews.ListRecentPublished(ctx, 6, 0); err == nil && len(reviews) > 0 {
				var paragraphs []string
				if avg, count, err := h.Reviews.PublishedRatingStats(ctx); err == nil && count > 0 {
					paragraphs = append(paragraphs, fmt.Sprintf("%.1f · %d відгуків", math.Round(avg*10)/10, count))
				}
				for _, review := range reviews {
					paragraphs = append(paragraphs, fmt.Sprintf("%s: %s", review.AuthorName, review.Text))
				}
				body = body.withSection("Відгуки мандрівників", paragraphs, []CrawlLink{crawlLink("Усі відгуки", base+"/reviews")})
			}
		}
		body = body.withSection("Фаворити мандрівників", nil, guideCrawlLinks(base, guides))
		body = body.withSection("Популярні напрямки", nil, destinationCrawlLinks(base, destinations))
		if content.AboutText != "" || content.AboutTitle != "" {
			aboutTitle := content.AboutTitle
			if aboutTitle == "" {
				aboutTitle = "Про нас"
			}
			body = body.withSection(aboutTitle, splitParagraphs(content.AboutText), nil)
		}
		body = body.withFAQ(faqFromHome(content))
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(title),
			Description: desc,
			Canonical:   base + "/",
			OgImage:     h.resolveSEOImage(content.SEOImageURL, defaultImage),
			JsonLd:      append(h.homePageJsonLd(ctx, base, content), h.reviewsPageJsonLd(ctx, base, "/", 6)...),
		}).withBody(body)
	case path == "/reviews":
		heading := "Відгуки мандрівників"
		desc := "Відгуки та фото мандрівників про екскурсії українською на Gaido UA."
		var paragraphs []string
		if h.Reviews != nil {
			if reviews, err := h.Reviews.ListRecentPublished(ctx, 10, 0); err == nil {
				for _, review := range reviews {
					paragraphs = append(paragraphs, fmt.Sprintf("%s: %s", review.AuthorName, review.Text))
				}
			}
		}
		return (&SpaPageMeta{Title: pageTitleSuffix(heading), Description: desc, Canonical: base + "/reviews", OgImage: defaultImage, JsonLd: h.reviewsPageJsonLd(ctx, base, "/reviews", 10)}).withBody(newCrawlBody(heading, desc).withSection("Відгуки", paragraphs, nil))
	case path == "/search":
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoSearchHeading),
			Description: seoSearchDescription,
			Canonical:   base + "/search",
			OgImage:     defaultImage,
			NoIndex:     true,
			JsonLd:      h.searchPageJsonLd(base),
		}).withBody(newCrawlBody(seoSearchHeading, seoSearchDescription))
	case path == "/map":
		meta := h.countriesIndexMeta(ctx, base, defaultImage)
		meta.Canonical = base + "/countries"
		meta.NoIndex = true
		return meta
	case path == "/countries":
		return h.countriesIndexMeta(ctx, base, defaultImage)
	case path == "/guides":
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoGuidesListHeading),
			Description: seoGuidesListDescription,
			Canonical:   base + "/guides",
			OgImage:     defaultImage,
			JsonLd:      h.guidesListPageJsonLd(ctx, base),
		}).withBody(newCrawlBody(seoGuidesListHeading, seoGuidesListDescription).withSection("", nil, countryGuideCrawlLinks(base, h.countriesWithGuides(ctx))))
	case path == "/journal":
		var articles []domain.ArticleListItem
		if h.Articles != nil {
			// Ліміт репозиторію — 100: віддаємо краулеру максимум посилань (на клієнті — «Показати ще»).
			articles, _ = h.Articles.ListPublished(ctx, domain.ArticleKindJournal, 100, 0)
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoJournalHeading),
			Description: seoJournalDescription,
			Canonical:   base + "/journal",
			OgImage:     defaultImage,
			JsonLd:      h.simpleBreadcrumbJsonLd(base, "Журнал", "/journal"),
		}).withBody(newCrawlBody(seoJournalHeading, seoJournalDescription).withSection("", nil, articleCrawlLinks(base, "/journal", articles)))
	case path == "/forums":
		var links []CrawlLink
		if h.Forums != nil {
			if forums, err := h.Forums.List(ctx); err == nil {
				for _, f := range forums {
					if f.Audience != domain.ForumAudiencePublic || f.Slug == "" {
						continue
					}
					links = append(links, crawlLink(f.Title, absURL(base, "/forums/"+f.Slug)))
				}
			}
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoForumsHeading),
			Description: seoForumsDescription,
			Canonical:   base + "/forums",
			OgImage:     defaultImage,
			JsonLd:      h.simpleBreadcrumbJsonLd(base, "Форуми", "/forums"),
		}).withBody(newCrawlBody(seoForumsHeading, seoForumsDescription).withSection("", nil, links))
	case path == "/about":
		about := h.LoadAboutContent(ctx)
		title := about.HeroEyebrow
		if title == "" {
			title = "Про Gaido"
		}
		desc := about.HeroLead
		if desc == "" {
			desc = seoAboutFallbackDescription
		}
		body := newCrawlBody(title, append([]string{about.HeroTitle, desc}, about.Story...)...)
		if about.Belief != "" {
			body = body.withSection("", []string{about.Belief}, nil)
		}
		audienceParas := compactParagraphs(append([]string{about.AudienceLead}, audienceParagraphs(about.Audience)...))
		body = body.withSection(about.AudienceTitle, audienceParas, nil)
		body = body.withSection("", compactParagraphs([]string{about.Mission, about.Tagline, about.Closing, about.Disclaimer}), nil)
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(title),
			Description: desc,
			Canonical:   base + "/about",
			OgImage:     defaultImage,
			JsonLd:      h.simpleBreadcrumbJsonLd(base, title, "/about"),
		}).withBody(body)
	case path == "/favorites":
		return &SpaPageMeta{
			Title:       pageTitleSuffix("Обране"),
			Description: "Збережені екскурсії та гіди",
			Canonical:   base + "/favorites",
			OgImage:     defaultImage,
			NoIndex:     true,
		}
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return nil
	}

	if parts[0] == "tours" || parts[0] == "tour" {
		return h.resolveToursMeta(ctx, parts, base, defaultImage)
	}

	switch parts[0] {
	case "excursion":
		if len(parts) != 2 || h.Exc == nil {
			return nil
		}
		e, err := h.getExcursionViewByRef(ctx, parts[1])
		if err != nil || e == nil || e.Status != domain.ExcursionPublished {
			return nil
		}
		desc := seoMetaDescription(seoExcursionMetaPrefix(e.Title, e.CityName, e.GuideName), excursionDescriptionText(&e.Excursion))
		img := defaultImage
		if e.CoverImageURL != "" {
			img = h.mediaPublicURL(e.CoverImageURL)
		}
		title := pageTitleSuffix(e.Title)
		if e.CityName != "" {
			title = pageTitleSuffix(fmt.Sprintf("%s — екскурсія %s", e.Title, ukInLocative(e.CityName)))
		}
		var guideLinks []CrawlLink
		if e.GuideName != "" && e.GuideSlug != "" {
			guideLinks = []CrawlLink{crawlLink(e.GuideName, absURL(base, "/guide/"+e.GuideSlug))}
		}
		body := newCrawlBody(e.Title, excursionCrawlParagraphs(e)...).withSection("Гід", nil, guideLinks)
		if route := excursionRouteParagraphs(e); len(route) > 0 {
			body = body.withSection("Маршрут", route, nil)
		}
		return (&SpaPageMeta{
			Title:       title,
			Description: desc,
			Canonical:   base + "/excursion/" + e.Slug,
			OgImage:     img,
			JsonLd:      h.excursionDetailJsonLd(ctx, e, base),
		}).withBody(body)

	case "guide":
		if len(parts) != 2 || h.Guides == nil {
			return nil
		}
		g, err := h.Guides.GetBySlug(ctx, parts[1])
		if err != nil || !guideVisiblePublicly(g) {
			return nil
		}
		cityName := ""
		if names, err := h.Guides.ListPreviewCityNamesByGuideIDs(ctx, []int64{g.ID}); err == nil {
			if list := names[g.ID]; len(list) > 0 {
				cityName = list[0]
			}
		}
		heading := seoGuideHeading(guidesvc.PublicName(g), cityName)
		desc := seoMetaDescription(heading, domain.PublicGuideAbout(g.About))
		img := defaultImage
		if g.AvatarURL != "" {
			img = h.mediaPublicURL(g.AvatarURL)
		}
		var excursions []domain.ExcursionView
		if h.Exc != nil {
			excursions, _ = h.Exc.ListPublishedByGuide(ctx, g.ID)
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(heading),
			Description: desc,
			Canonical:   base + "/guide/" + g.WebsiteSlug,
			OgImage:     img,
			JsonLd:      h.guidePageJsonLd(ctx, g, base),
		}).withBody(newCrawlBody(heading, guideCrawlParagraphs(g, cityName, excursions)...).withSection("Екскурсії", nil, excursionCrawlLinks(base, excursions)))

	case "countries":
		if len(parts) != 2 || h.Geo == nil {
			return nil
		}
		c, err := h.Geo.GetCountryBySlug(ctx, parts[1])
		if err != nil || c == nil {
			return nil
		}
		var page *domain.PlacePage
		if h.PlacePages != nil {
			page, _ = h.PlacePages.GetBySlug(ctx, domain.PlaceTypeCountry, c.Slug)
		}
		var items []domain.ExcursionView
		if h.Exc != nil {
			items, _ = h.Exc.ListPublicEnriched(ctx, nil, c.Slug, "", nil, 50, 0)
		}
		priceLabel, coverKey := countryListingOffer(items)
		heading := placeHeading(page, seoCountryExcursionsHeading(c.Name))
		meta := &SpaPageMeta{
			Title:             pageTitleSuffix(heading),
			Description:       truncateDesc(seoCountryExcursionsDescription(c.Name, priceLabel), 160),
			Canonical:         base + "/countries/" + c.Slug,
			OgImage:           defaultImage,
			LargeImagePreview: true,
			JsonLd:            h.countryPageJsonLd(ctx, c, base, page, items),
		}
		h.applyPlacePageMeta(meta, page, defaultImage)
		if priceLabel != "" && !strings.Contains(meta.Description, priceLabel) {
			meta.Description = truncateDesc(strings.TrimSpace(meta.Description+" "+priceLabel), 160)
		}
		if coverKey != "" && (meta.OgImage == "" || meta.OgImage == defaultImage) {
			meta.OgImage = h.mediaPublicURL(coverKey)
		}
		faq := placeFAQItems(page)
		if len(faq) == 0 {
			faq = countryExcursionFaq(c.Name)
		}
		intro := []string{defaultCountryIntro(c.Name)}
		if page != nil {
			intro = append(compactParagraphs([]string{page.Excerpt}), htmlParagraphs(page.IntroHTML)...)
			if len(intro) == 0 {
				intro = []string{defaultCountryIntro(c.Name)}
			}
		}
		body := newCrawlBody(heading, intro...)
		body = body.withSection("Екскурсії", nil, excursionCrawlLinks(base, items))
		if cities := cityCrawlLinks(base, items); len(cities) > 0 {
			body = body.withSection("Міста", nil, cities)
		}
		if h.Guides != nil {
			countryID := c.ID
			var guides []domain.GuideProfile
			for offset := 0; ; offset += 50 {
				batch, err := h.Guides.ListPublic(ctx, nil, &countryID, "", 50, offset)
				if err != nil || len(batch) == 0 {
					break
				}
				guides = append(guides, batch...)
				if len(batch) < 50 {
					break
				}
			}
			if links := guideProfileCrawlLinks(base, guides); len(links) > 0 {
				body = body.withSection("Гіди", nil, links)
			}
		}
		body = body.withFAQ(faq)
		return meta.withBody(body)

	case "city":
		if len(parts) != 2 || h.Geo == nil {
			return nil
		}
		city, err := h.Geo.GetCityBySlug(ctx, parts[1])
		if err != nil || city == nil {
			return nil
		}
		var page *domain.PlacePage
		if h.PlacePages != nil {
			page, _ = h.PlacePages.GetBySlug(ctx, domain.PlaceTypeCity, city.Slug)
		}
		countryName := ""
		if country, err := h.Geo.GetCountryBySlug(ctx, city.CountrySlug); err == nil && country != nil {
			countryName = country.Name
		}
		cityID := city.ID
		var items []domain.ExcursionView
		if h.Exc != nil {
			items, _ = h.Exc.ListPublicEnriched(ctx, &cityID, "", "", nil, 50, 0)
		}
		heading := placeHeading(page, seoCityExcursionsHeading(city.Name))
		meta := &SpaPageMeta{
			Title:       pageTitleSuffix(heading),
			Description: truncateDesc(seoCityExcursionsDescription(city.Name, countryName), 160),
			Canonical:   base + "/city/" + city.Slug,
			OgImage:     defaultImage,
			JsonLd:      h.cityPageJsonLd(ctx, city, base, page, items),
		}
		h.applyPlacePageMeta(meta, page, defaultImage)
		faq := placeFAQItems(page)
		if len(faq) == 0 {
			faq = cityExcursionFaq(city.Name, countryName)
		}
		intro := []string{defaultCityIntro(city.Name, countryName)}
		if page != nil {
			intro = append(compactParagraphs([]string{page.Excerpt}), htmlParagraphs(page.IntroHTML)...)
			if len(intro) == 0 {
				intro = []string{defaultCityIntro(city.Name, countryName)}
			}
		}
		body := newCrawlBody(heading, intro...)
		body = body.withSection("Екскурсії", nil, excursionCrawlLinks(base, items))
		if h.Guides != nil {
			if guides, err := h.Guides.ListPublic(ctx, &cityID, nil, "", 50, 0); err == nil {
				if links := guideProfileCrawlLinks(base, guides); len(links) > 0 {
					body = body.withSection("Україномовні гіди", nil, links)
				}
			}
		}
		body = body.withFAQ(faq)
		return meta.withBody(body)

	case "guides":
		if len(parts) == 3 && parts[1] == "countries" {
			if h.Geo == nil {
				return nil
			}
			c, err := h.Geo.GetCountryBySlug(ctx, parts[2])
			if err != nil || c == nil {
				return nil
			}
			heading := seoGuidesCountryHeading(c.Name)
			desc := seoGuidesCountryDescription(c.Name)
			var guides []domain.GuideProfile
			if h.Guides != nil {
				countryID := c.ID
				guides, _ = h.Guides.ListPublic(ctx, nil, &countryID, "", 50, 0)
			}
			return (&SpaPageMeta{
				Title:       pageTitleSuffix(heading),
				Description: truncateDesc(desc, 160),
				Canonical:   base + "/countries/" + c.Slug,
				NoIndex:     true,
				OgImage:     defaultImage,
				JsonLd:      h.guidesCountryPageJsonLd(ctx, c, base),
			}).withBody(newCrawlBody(heading, desc).withSection("", nil, guideProfileCrawlLinks(base, guides)))
		}

	case "journal":
		if len(parts) != 2 || h.Articles == nil {
			return nil
		}
		a, err := h.Articles.GetPublishedBySlug(ctx, parts[1], domain.ArticleKindJournal)
		if err != nil || a == nil {
			return nil
		}
		desc := truncateDesc(a.Excerpt, 160)
		if desc == "" {
			desc = truncateDesc(a.Title, 160)
		}
		img := defaultImage
		if a.CoverImageURL != "" {
			img = h.mediaPublicURL(a.CoverImageURL)
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(a.Title),
			Description: desc,
			Canonical:   base + "/journal/" + a.Slug,
			OgImage:     img,
			JsonLd:      h.journalArticleJsonLd(a, base),
		}).withBody(newCrawlBody(a.Title, append([]string{a.Excerpt}, htmlParagraphs(a.BodyHTML)...)...))

	case "forums":
		if h.Forums == nil {
			return nil
		}
		if len(parts) == 2 {
			f, err := h.Forums.GetBySlug(ctx, parts[1])
			if err != nil || f == nil {
				return nil
			}
			if f.Audience != domain.ForumAudiencePublic {
				return &SpaPageMeta{
					Title:   pageTitleSuffix(f.Title),
					NoIndex: true,
				}
			}
			desc := truncateDesc(f.Description, 160)
			if desc == "" {
				desc = seoForumsDescription
			}
			var links []CrawlLink
			if topics, err := h.Forums.ListTopics(ctx, f.ID, 50, 0); err == nil {
				for _, topic := range topics {
					links = append(links, crawlLink(topic.Title, absURL(base, "/forums/"+f.Slug+"/"+strconv.FormatInt(topic.ID, 10))))
				}
			}
			return (&SpaPageMeta{
				Title:       pageTitleSuffix(f.Title),
				Description: desc,
				Canonical:   base + "/forums/" + f.Slug,
				OgImage:     defaultImage,
				JsonLd:      h.forumBoardJsonLd(base, f),
			}).withBody(newCrawlBody(f.Title, f.Description).withSection("Теми", nil, links))
		}
		if len(parts) != 3 {
			return nil
		}
		topicID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || topicID <= 0 {
			return nil
		}
		t, err := h.Forums.GetTopic(ctx, topicID)
		if err != nil || t == nil || t.ForumSlug != parts[1] {
			return nil
		}
		if t.ForumAudience != domain.ForumAudiencePublic {
			return &SpaPageMeta{
				Title:   pageTitleSuffix(t.Title),
				NoIndex: true,
			}
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(t.Title),
			Description: truncateDesc(t.Title+" — "+t.ForumTitle, 160),
			Canonical:   base + "/forums/" + t.ForumSlug + "/" + strconv.FormatInt(t.ID, 10),
			OgImage:     defaultImage,
			JsonLd:      h.forumTopicJsonLd(base, t),
		}).withBody(newCrawlBody(t.Title, t.ForumTitle))

	case "legal":
		if len(parts) != 2 {
			return nil
		}
		return h.legalPageMeta(ctx, base, defaultImage, parts[1])

	case "ukrainians-in":
		if len(parts) != 2 {
			return nil
		}
		name := parts[1]
		if h.Geo != nil {
			city, err := h.Geo.GetCityBySlug(ctx, parts[1])
			if err == nil && city != nil {
				name = city.Name
			}
		}
		return &SpaPageMeta{
			Title:       pageTitleSuffix("Українці " + ukInLocative(name)),
			Description: truncateDesc("Українські послуги та ресурси "+ukInLocative(name)+" та поруч.", 160),
			Canonical:   base + "/ukrainians-in/" + parts[1],
			NoIndex:     true,
		}

	case "login", "register", "account", "admin", "moderator", "downloads":
		return &SpaPageMeta{
			Title:   pageTitleSuffix(""),
			NoIndex: true,
		}
	}

	return nil
}

func (h *Handlers) countriesIndexMeta(ctx context.Context, base, defaultImage string) *SpaPageMeta {
	var countryLinks []CrawlLink
	var countryEntries []countryGuideEntry
	var cityLinks []CrawlLink
	if h.Geo != nil {
		if countries, err := h.Geo.ListCountriesWithExcursions(ctx); err == nil {
			for _, c := range countries {
				if c.Slug == "" || c.Name == "" {
					continue
				}
				countryLinks = append(countryLinks, crawlLink(c.Name, absURL(base, "/countries/"+c.Slug)))
				countryEntries = append(countryEntries, countryGuideEntry{Name: c.Name, Slug: c.Slug})
			}
		}
		if points, err := h.Geo.ListMapPoints(ctx); err == nil {
			for _, p := range points {
				if p.Slug == "" || p.Name == "" {
					continue
				}
				cityLinks = append(cityLinks, crawlLink(p.Name, absURL(base, "/city/"+p.Slug)))
			}
		}
	}
	var guideLinks []CrawlLink
	if h.Guides != nil {
		if guides, err := h.Guides.ListPublic(ctx, nil, nil, "", 8, 0); err == nil {
			guideLinks = guideProfileCrawlLinks(base, guides)
		}
	}
	var excursionLinks []CrawlLink
	if h.Exc != nil {
		if items, err := h.Exc.ListPublicEnriched(ctx, nil, "", "", nil, 8, 0); err == nil {
			excursionLinks = excursionCrawlLinks(base, items)
		}
	}
	var page *domain.PlacePage
	if h.PlacePages != nil {
		page, _ = h.PlacePages.GetBySlug(ctx, domain.PlaceTypeCountriesIndex, domain.PlaceCountriesIndexSlug)
	}
	heading := placeHeading(page, seoCountriesHeading)
	lead := seoCountriesDescription
	if page != nil {
		if ex := strings.TrimSpace(page.Excerpt); ex != "" {
			lead = ex
		}
	}
	body := newCrawlBody(heading, lead).
		withSection("Країни", nil, countryLinks).
		withSection("Міста", nil, cityLinks).
		withSection("Екскурсії", nil, excursionLinks).
		withSection("Гіди", nil, guideLinks)
	if page != nil {
		if paras := htmlParagraphs(page.IntroHTML); len(paras) > 0 {
			body.Paragraphs = append(body.Paragraphs, paras...)
		}
		if faq := placeFAQItems(page); len(faq) > 0 {
			body = body.withFAQ(faq)
		}
	}
	desc := seoCountriesDescription
	jsonLd := h.simpleBreadcrumbJsonLd(base, heading, "/countries")
	jsonLd = appendJsonLd(jsonLd, buildCountriesCollectionJSON(base, desc, countryEntries))
	meta := &SpaPageMeta{
		Title:       pageTitleSuffix(heading),
		Description: desc,
		Canonical:   base + "/countries",
		OgImage:     defaultImage,
		JsonLd:      jsonLd,
	}
	h.applyPlacePageMeta(meta, page, defaultImage)
	if meta.Description == seoCountriesDescription && page != nil && strings.TrimSpace(page.SEODescription) == "" {
		meta.Description = truncateDesc(lead, 160)
	}
	if faq := placeFAQItems(page); len(faq) > 0 {
		meta.JsonLd = appendJsonLd(meta.JsonLd, buildFaqPageJSON(faq))
	}
	return meta.withBody(body)
}

func guidesPage(host, path, publicBase string) (ok bool, routePath, pageBase string) {
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	publicBase = strings.TrimRight(publicBase, "/")
	if path == "/svit" || strings.HasPrefix(path, "/svit/") {
		route := strings.TrimPrefix(path, "/svit")
		if route == "" {
			route = "/"
		}
		return true, route, publicBase + "/svit"
	}
	if !isGuidesHost(host) {
		return false, path, publicBase
	}
	pageBase = publicBase
	if normalizeHost(host) == "svit.gaido-ua.com" {
		pageBase = publicBase + "/svit"
	}
	return true, path, pageBase
}

func normalizeHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.LastIndex(h, ":"); i != -1 && !strings.HasPrefix(h, "[") {
		h = h[:i]
	}
	return strings.TrimSuffix(h, ".")
}

func isGuidesHost(host string) bool {
	h := normalizeHost(host)
	return h == "svit.gaido-ua.com"
}

// HTMLEscapeAttr escapes text for HTML attribute values.
func HTMLEscapeAttr(s string) string {
	return html.EscapeString(s)
}
