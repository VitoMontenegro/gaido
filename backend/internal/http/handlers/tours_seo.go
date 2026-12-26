package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/tour"
)

// SEO турів — той самий підхід, що й для екскурсій: Go формує title/description/
// canonical, JSON-LD і індексований текст (crawl body) для Next.js. Індексуються лише
// опубліковані тури з майбутніми заїздами; чернетки й неопубліковані правки — ні.

const (
	seoToursHeading     = "Тури українською: багатоденні збірні поїздки"
	seoToursDescription = "Авторські, гірські, йога-, гастрономічні та сімейні тури від 2 днів з українськомовними організаторами. Дати заїздів, ціни та програма по днях."
)

var tourCurrencySymbol = map[string]string{"EUR": "€", "USD": "$", "UAH": "грн", "PLN": "zł"}

func tourPriceText(price float64, currency string) string {
	sym := tourCurrencySymbol[strings.ToUpper(currency)]
	if sym == "" {
		sym = currency
	}
	return fmt.Sprintf("від %s %s", formatMoney(price), sym)
}

func tourDaysText(n int) string {
	return fmt.Sprintf("%d %s", n, daysWordUA(n))
}

func tourCrawlLinks(base string, items []*tour.Tour) []CrawlLink {
	links := make([]CrawlLink, 0, len(items))
	for _, t := range items {
		if t.Slug == "" {
			continue
		}
		label := t.Title
		if t.NextDeparture != nil {
			label = fmt.Sprintf("%s — %s, з %s", t.Title, tourDaysText(t.DurationDays), t.NextDeparture.StartDate.Format("02.01.2006"))
		}
		links = append(links, crawlLink(label, absURL(base, "/tour/"+t.Slug)))
	}
	return links
}

func (h *Handlers) tourCategoryLinks(ctx context.Context, base string) []CrawlLink {
	cats, err := h.Tours.ListCategories(ctx, true)
	if err != nil {
		return nil
	}
	var links []CrawlLink
	for _, c := range cats {
		if c.TourCount > 0 {
			links = append(links, crawlLink(c.Name, absURL(base, "/tours/"+c.Slug)))
		}
	}
	return links
}

func buildTourListJSON(base, name string, items []*tour.Tour) map[string]any {
	list := make([]map[string]any, 0, len(items))
	for i, t := range items {
		list = append(list, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"url":      base + "/tour/" + t.Slug,
			"name":     t.Title,
		})
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "ItemList",
		"name":            name,
		"itemListElement": list,
	}
}

// resolveToursMeta — /tours, /tours/{категорія}, /tour/{slug}.
func (h *Handlers) resolveToursMeta(ctx context.Context, parts []string, base, defaultImage string) *SpaPageMeta {
	if h.Tours == nil || len(parts) == 0 {
		return nil
	}
	switch {
	case parts[0] == "tours" && len(parts) == 1:
		items, _, _ := h.Tours.ListPublic(ctx, tour.PublicQuery{Limit: 60})
		body := newCrawlBody(seoToursHeading, seoToursDescription).
			withSection("Тематичні добірки", nil, h.tourCategoryLinks(ctx, base)).
			withSection("Найближчі тури", nil, tourCrawlLinks(base, items))
		jsonLd := h.simpleBreadcrumbJsonLd(base, "Тури", "/tours")
		if len(items) > 0 {
			jsonLd = appendJsonLd(jsonLd, buildTourListJSON(base, seoToursHeading, items))
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoToursHeading),
			Description: seoToursDescription,
			Canonical:   base + "/tours",
			OgImage:     defaultImage,
			JsonLd:      jsonLd,
		}).withBody(body)

	case parts[0] == "tours" && len(parts) == 2:
		c, err := h.Tours.GetCategoryBySlug(ctx, parts[1])
		if err != nil || c == nil || !c.IsActive {
			return nil
		}
		q := tour.PublicQuery{Limit: 60, CategoryIDs: map[string][]int64{c.Group: {c.ID}}}
		items, _, _ := h.Tours.ListPublic(ctx, q)
		heading := c.SEOTitle
		if heading == "" {
			heading = c.Name + " тури"
		}
		desc := c.SEODescription
		if desc == "" {
			desc = truncateDesc(fmt.Sprintf("%s: багатоденні збірні тури з українськомовними організаторами. Дати заїздів, ціни, програма по днях.", c.Name), 160)
		}
		paragraphs := []string{desc}
		if c.Intro != "" {
			paragraphs = append(paragraphs, splitParagraphs(c.Intro)...)
		}
		body := newCrawlBody(heading, paragraphs...).
			withSection("Тури", nil, tourCrawlLinks(base, items)).
			withSection("Інші добірки", nil, h.tourCategoryLinks(ctx, base))
		jsonLd := appendJsonLd(nil, buildBreadcrumbJSON(base, [][2]string{
			{"Головна", base + "/"}, {"Тури", base + "/tours"}, {c.Name, base + "/tours/" + c.Slug},
		}))
		if len(items) > 0 {
			jsonLd = appendJsonLd(jsonLd, buildTourListJSON(base, heading, items))
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(heading),
			Description: desc,
			Canonical:   base + "/tours/" + c.Slug,
			OgImage:     defaultImage,
			// Порожня добірка — тонкий контент: не індексуємо, доки немає турів.
			NoIndex: len(items) == 0,
			JsonLd:  jsonLd,
		}).withBody(body)

	case parts[0] == "tour" && len(parts) == 2:
		t, err := h.Tours.GetTourBySlug(ctx, parts[1])
		if err != nil || t == nil {
			if id, ok := tour.IDFromRef(parts[1]); ok {
				t, _ = h.Tours.GetTour(ctx, id)
			}
		}
		if t == nil || t.Slug == "" {
			return nil
		}
		if ok, err := h.Tours.IsPublic(ctx, t.ID); err != nil || !ok {
			return nil
		}
		deps, _ := h.Tours.PublicDepartures(ctx, t.ID)
		return h.tourDetailMeta(t, deps, base, defaultImage)
	}
	return nil
}

func (h *Handlers) tourDetailMeta(t *tour.Tour, deps []tour.Departure, base, defaultImage string) *SpaPageMeta {
	url := base + "/tour/" + t.Slug
	where := t.CountryName
	if t.Destination != "" {
		where = strings.TrimSpace(t.Destination + ", " + t.CountryName)
	}
	prefix := fmt.Sprintf("%s — тур на %s, %s.", t.Title, tourDaysText(t.DurationDays), tourPriceText(t.Price, t.Currency))
	summary := t.Content.Summary
	if summary == "" {
		summary = strings.Join(htmlParagraphs(t.Content.DescriptionHTML), " ")
	}
	desc := seoMetaDescription(prefix, summary)
	img := h.tourImageURL(t.CoverImageURL, defaultImage)
	title := pageTitleSuffix(t.Title)
	if where != "" {
		title = pageTitleSuffix(fmt.Sprintf("%s — тур, %s", t.Title, where))
	}

	facts := []string{
		fmt.Sprintf("Тривалість: %s.", tourDaysText(t.DurationDays)),
		fmt.Sprintf("Ціна: %s з особи.", tourPriceText(t.Price, t.Currency)),
		fmt.Sprintf("Група: до %d учасників.", t.MaxParticipants),
	}
	if where != "" {
		facts = append(facts, "Напрямок: "+where+".")
	}
	if start := firstNonEmptyStr(t.Content.StartCity, t.StartCityName); start != "" {
		facts = append(facts, "Старт: "+start+".")
	}
	if t.Content.EndCity != "" {
		facts = append(facts, "Закінчення: "+t.Content.EndCity+".")
	}
	if t.OrganizerPublicName != "" {
		facts = append(facts, "Організатор: "+t.OrganizerPublicName+".")
	}
	body := newCrawlBody(t.Title, append([]string{summary}, facts...)...)
	if desc := htmlParagraphs(t.Content.DescriptionHTML); len(desc) > 0 {
		body = body.withSection("Опис", desc, nil)
	}
	var dates []string
	for i, d := range deps {
		if i >= 20 {
			break
		}
		state := fmt.Sprintf("вільних місць: %d", d.SeatsAvailable)
		if d.SeatsAvailable <= 0 {
			state = "місць немає"
		}
		dates = append(dates, fmt.Sprintf("%s – %s, %s", d.StartDate.Format("02.01.2006"), d.EndDate.Format("02.01.2006"), state))
	}
	body = body.withSection("Дати заїздів", dates, nil)
	if t.Content.Route != "" || len(t.Content.RoutePoints) > 0 {
		body = body.withSection("Маршрут", append(splitParagraphs(t.Content.Route), joinList(t.Content.RoutePoints)), nil)
	}
	var program []string
	for _, d := range t.Content.Program {
		program = append(program, strings.TrimSpace(fmt.Sprintf("День %d. %s %s", d.Day, d.Title, d.Description)))
	}
	body = body.withSection("Програма по днях", program, nil)
	body = body.withSection("Проживання", splitParagraphs(t.Content.Accommodation), nil)
	body = body.withSection("Харчування", splitParagraphs(t.Content.Meals), nil)
	if len(t.Content.PriceIncludes) > 0 {
		body = body.withSection("У вартість входить", []string{joinList(t.Content.PriceIncludes)}, nil)
	}
	if len(t.Content.PriceExcludes) > 0 {
		body = body.withSection("У вартість не входить", []string{joinList(t.Content.PriceExcludes)}, nil)
	}
	body = body.withSection("Умови бронювання та оплати", splitParagraphs(t.Content.BookingTerms), nil)
	body = body.withSection("Трансфер", splitParagraphs(t.Content.Transfer), nil)
	body = body.withSection("Документи", splitParagraphs(t.Content.Documents), nil)
	if len(t.Content.PackingList) > 0 {
		body = body.withSection("Що взяти з собою", []string{joinList(t.Content.PackingList)}, nil)
	}
	for _, x := range t.Content.ExtraSections {
		body = body.withSection(x.Title, splitParagraphs(x.Body), nil)
	}
	var catLinks []CrawlLink
	for _, c := range t.Categories {
		catLinks = append(catLinks, crawlLink(c.Name, absURL(base, "/tours/"+c.Slug)))
	}
	body = body.withSection("Добірки", nil, catLinks)

	return (&SpaPageMeta{
		Title:       title,
		Description: desc,
		Canonical:   url,
		OgImage:     img,
		JsonLd:      h.tourJsonLd(t, deps, base, url, img, desc),
	}).withBody(body)
}

func (h *Handlers) tourJsonLd(t *tour.Tour, deps []tour.Departure, base, url, img, desc string) []string {
	var offers []map[string]any
	for i, d := range deps {
		if i >= 10 {
			break
		}
		avail := "https://schema.org/InStock"
		if d.SeatsAvailable <= 0 {
			avail = "https://schema.org/SoldOut"
		}
		offers = append(offers, map[string]any{
			"@type":              "Offer",
			"price":              t.Price,
			"priceCurrency":      t.Currency,
			"availability":       avail,
			"url":                url,
			"validFrom":          t.UpdatedAt.Format(time.RFC3339),
			"availabilityStarts": d.StartDate.String(),
			"availabilityEnds":   d.EndDate.String(),
		})
	}
	trip := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "TouristTrip",
		"name":        t.Title,
		"description": desc,
		"url":         url,
		"image":       img,
		"inLanguage":  "uk",
	}
	if len(offers) > 0 {
		trip["offers"] = offers
	}
	if t.OrganizerPublicName != "" {
		trip["provider"] = map[string]any{"@type": "Organization", "name": t.OrganizerPublicName}
	}
	if len(t.Content.Program) > 0 {
		items := make([]map[string]any, 0, len(t.Content.Program))
		for i, d := range t.Content.Program {
			name := d.Title
			if name == "" {
				name = fmt.Sprintf("День %d", d.Day)
			}
			items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "item": map[string]any{
				"@type": "TouristAttraction", "name": name, "description": truncateDesc(d.Description, 300),
			}})
		}
		trip["itinerary"] = map[string]any{"@type": "ItemList", "itemListElement": items}
	}
	crumbs := [][2]string{{"Головна", base + "/"}, {"Тури", base + "/tours"}}
	if len(t.Categories) > 0 {
		crumbs = append(crumbs, [2]string{t.Categories[0].Name, base + "/tours/" + t.Categories[0].Slug})
	}
	crumbs = append(crumbs, [2]string{t.Title, url})
	return appendJsonLd(nil, trip, buildBreadcrumbJSON(base, crumbs))
}

// tourImageURL — абсолютна адреса фото: ключ медіа або статичний шлях (/images/...).
func (h *Handlers) tourImageURL(img, fallback string) string {
	img = strings.TrimSpace(img)
	switch {
	case img == "":
		return fallback
	case strings.HasPrefix(img, "http://"), strings.HasPrefix(img, "https://"):
		return img
	case strings.HasPrefix(img, "/"):
		return strings.TrimRight(h.publicBaseURL(), "/") + img
	}
	return h.mediaPublicURL(img)
}

// writeTourSitemap — каталог, непорожні добірки і публічні тури.
func (h *Handlers) writeTourSitemap(ctx context.Context, base, today string, writeURL func(loc, lastmod string)) {
	if h.Tours == nil {
		return
	}
	slugs, mods, err := h.Tours.SitemapTours(ctx, 5000)
	if err != nil {
		h.Log.Warn("tour sitemap", "err", err)
		return
	}
	if len(slugs) == 0 {
		return
	}
	writeURL(base+"/tours", today)
	if cats, err := h.Tours.ListCategories(ctx, true); err == nil {
		for _, c := range cats {
			if c.TourCount > 0 {
				writeURL(base+"/tours/"+c.Slug, today)
			}
		}
	}
	for i, s := range slugs {
		writeURL(base+"/tour/"+s, mods[i].Format("2006-01-02"))
	}
}
