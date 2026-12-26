package handlers

import (
	"math"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/domain"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

type faqItem struct {
	question string
	answer   string
}

func appendJsonLd(out []string, blocks ...any) []string {
	for _, b := range blocks {
		if b == nil {
			continue
		}
		// «null» — це nil-мапа від будівника без даних: порожній блок не потрібен.
		if s := marshalJSONLD(b); s != "" && s != "null" {
			out = append(out, s)
		}
	}
	return out
}

func buildWebSiteJSON(base string) map[string]any {
	return buildWebSiteSearchJSON(base+"/", base+"/search?q={search_term_string}")
}

func buildOrganizationJSON(base string) map[string]any {
	return buildGuidesOrganizationJSON(base, seoPortalHomeDescription)
}

func buildGuidesOrganizationJSON(base, description string) map[string]any {
	return map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Organization",
		"name":        "Gaido UA",
		"url":         strings.TrimRight(base, "/") + "/",
		"description": description,
		"sameAs": []string{
			"https://www.instagram.com/gaido_ua/",
			"https://www.facebook.com/profile.php?id=61593557160858",
		},
	}
}

func buildWebSiteSearchJSON(siteURL, searchTemplate string) map[string]any {
	return map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebSite",
		"name":     "Gaido UA",
		"url":      siteURL,
		"potentialAction": map[string]any{
			"@type": "SearchAction",
			"target": map[string]any{
				"@type":       "EntryPoint",
				"urlTemplate": searchTemplate,
			},
			"query-input": "required name=search_term_string",
		},
	}
}

func buildFaqPageJSON(items []faqItem) map[string]any {
	if len(items) == 0 {
		return nil
	}
	entities := make([]map[string]any, len(items))
	for i, item := range items {
		entities[i] = map[string]any{
			"@type": "Question",
			"name":  item.question,
			"acceptedAnswer": map[string]any{
				"@type": "Answer",
				"text":  faqAnswerText(item.answer),
			},
		}
	}
	return map[string]any{
		"@context":   "https://schema.org",
		"@type":      "FAQPage",
		"mainEntity": entities,
	}
}

func countryExcursionFaq(countryName string) []faqItem {
	return []faqItem{
		{
			question: "Як знайти екскурсію українською " + ukInLocative(countryName) + "?",
			answer:   "Оберіть екскурсію в каталозі, перегляньте опис і дати, потім напишіть гіду напряму — він підтвердить час і деталі.",
		},
		{
			question: "Чи можна бронювати українською?",
			answer:   "Так. Більшість гідів на Gaido проводять екскурсії українською або англійською — мова вказана в описі.",
		},
		{
			question: "Як оплатити?",
			answer:   "Оплата узгоджується з гідом напряму — платформа допомагає знайти екскурсію та звʼязатися з автором маршруту.",
		},
	}
}

func cityExcursionFaq(cityName, countryName string) []faqItem {
	place := ukInLocative(cityName)
	if countryName != "" && !samePlaceName(cityName, countryName) {
		place = place + " (" + countryName + ")"
	}
	return []faqItem{
		{
			question: "Які екскурсії українською є " + place + "?",
			answer:   "У каталозі — групові та індивідуальні екскурсії українською: пішохідні прогулянки, оглядові маршрути та тематичні тури від місцевих гідів.",
		},
		{
			question: "Як обрати дату?",
			answer:   "На сторінці екскурсії перегляньте календар доступних дат або напишіть гіду — для індивідуальних турів час погоджується окремо.",
		},
		{
			question: "Чи є відгуки?",
			answer:   "Так. На сторінках гідів і екскурсій — відгуки мандрівників після проведених турів.",
		},
	}
}

func buildBreadcrumbJSON(base string, crumbs [][2]string) map[string]any {
	if len(crumbs) == 0 {
		return nil
	}
	items := make([]map[string]any, len(crumbs))
	for i, c := range crumbs {
		items[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     c[0],
			"item":     c[1],
		}
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "BreadcrumbList",
		"itemListElement": items,
	}
}

func buildPlaceJSON(base, name, path, countryName string) map[string]any {
	place := map[string]any{
		"@context": "https://schema.org",
		"@type":    "Place",
		"name":     name,
		"url":      base + path,
	}
	if countryName != "" {
		place["containedInPlace"] = map[string]any{
			"@type": "Country",
			"name":  countryName,
		}
	}
	return place
}

func buildExcursionItemListJSON(items []domain.ExcursionView, base, listName string) map[string]any {
	if len(items) == 0 {
		return nil
	}
	limit := len(items)
	if limit > 50 {
		limit = 50
	}
	elements := make([]map[string]any, limit)
	for i := 0; i < limit; i++ {
		e := items[i]
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"url":      base + "/excursion/" + e.Slug,
			"name":     e.Title,
		}
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "ItemList",
		"name":            listName,
		"numberOfItems":   limit,
		"itemListElement": elements,
	}
}

func listingCoverImage(base, img string) string {
	img = strings.TrimSpace(img)
	if img == "" || strings.HasPrefix(img, "http://") || strings.HasPrefix(img, "https://") {
		return ""
	}
	return jsonLdAssetBase(base) + "/api/v1/media/public/" + strings.TrimPrefix(img, "/")
}

func buildExcursionAggregateProductJSON(items []domain.ExcursionView, base, name, description string) map[string]any {
	if len(items) == 0 {
		return nil
	}
	prices := make([]float64, 0, len(items))
	currency := "EUR"
	var images []string

	for _, e := range items {
		if e.PriceFrom > 0 {
			prices = append(prices, e.PriceFrom)
		}
		if e.Currency != "" {
			currency = e.Currency
		}
		if img := listingCoverImage(base, e.CoverImageURL); img != "" && len(images) < 8 {
			images = append(images, img)
		}
	}

	product := map[string]any{
		"@context": "https://schema.org",
		"@type":    "Product",
		"name":     name,
		"offers": map[string]any{
			"@type":         "AggregateOffer",
			"priceCurrency": currency,
			"offerCount":    len(items),
			"availability":  "https://schema.org/InStock",
		},
	}
	if description != "" {
		product["description"] = description
	}
	if len(prices) > 0 {
		minP, maxP := prices[0], prices[0]
		for _, p := range prices[1:] {
			if p < minP {
				minP = p
			}
			if p > maxP {
				maxP = p
			}
		}
		offers := product["offers"].(map[string]any)
		offers["lowPrice"] = minP
		offers["highPrice"] = maxP
	}
	if len(images) > 0 {
		product["image"] = images
	}
	if len(prices) == 0 {
		delete(product, "offers")
	}
	return product
}

func buildGuideItemListJSON(guides []domain.GuideProfile, base, listName string) map[string]any {
	if len(guides) == 0 {
		return nil
	}
	limit := len(guides)
	if limit > 50 {
		limit = 50
	}
	elements := make([]map[string]any, limit)
	for i := 0; i < limit; i++ {
		g := guides[i]
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     guidesvc.PublicName(&g),
			"url":      base + "/guide/" + g.WebsiteSlug,
		}
	}
	return urlItemListJSON(listName, elements)
}

func buildPublicGuideItemListJSON(guides []domain.PublicGuideDTO, base, listName string) map[string]any {
	if len(guides) == 0 {
		return nil
	}
	limit := len(guides)
	if limit > 50 {
		limit = 50
	}
	elements := make([]map[string]any, limit)
	for i := 0; i < limit; i++ {
		g := guides[i]
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     g.DisplayName,
			"url":      base + "/guide/" + g.Slug,
		}
	}
	return urlItemListJSON(listName, elements)
}

func urlItemListJSON(listName string, elements []map[string]any) map[string]any {
	if len(elements) == 0 {
		return nil
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "ItemList",
		"name":            listName,
		"numberOfItems":   len(elements),
		"itemListElement": elements,
	}
}

type countryGuideEntry struct {
	Name string
	Slug string
}

func buildCountriesCollectionJSON(base, description string, countries []countryGuideEntry) map[string]any {
	if len(countries) == 0 {
		return nil
	}
	elements := make([]map[string]any, len(countries))
	for i, c := range countries {
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     c.Name,
			"url":      base + "/countries/" + c.Slug,
		}
	}
	return map[string]any{
		"@context":    "https://schema.org",
		"@type":       "CollectionPage",
		"name":        seoCountriesHeading,
		"description": description,
		"url":         base + "/countries",
		"mainEntity": map[string]any{
			"@type":           "ItemList",
			"name":            seoCountriesHeading,
			"numberOfItems":   len(elements),
			"itemListElement": elements,
		},
	}
}

func buildCountryGuideItemListJSON(countries []countryGuideEntry, base string) map[string]any {
	if len(countries) == 0 {
		return nil
	}
	elements := make([]map[string]any, len(countries))
	for i, c := range countries {
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     c.Name,
			"url":      base + "/countries/" + c.Slug,
		}
	}
	return urlItemListJSON("Україномовні гіди за країнами", elements)
}

func buildPersonJSON(g *domain.GuideProfile, base string) map[string]any {
	url := base + "/guide/" + g.WebsiteSlug
	person := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Person",
		"name":        guidesvc.PublicName(g),
		"jobTitle":    "Гід",
		"url":         url,
		"description": truncateDesc(domain.PublicGuideAbout(g.About), 500),
	}
	if img := strings.TrimSpace(g.AvatarURL); img != "" {
		person["image"] = jsonLdAssetBase(base) + "/api/v1/media/public/" + img
	}
	if g.RatingCount > 0 {
		person["aggregateRating"] = map[string]any{
			"@type":       "AggregateRating",
			"worstRating": 1,
			"bestRating":  5,
			"ratingValue": g.RatingAvg,
			"reviewCount": g.RatingCount,
		}
	}
	return person
}

func buildArticleJSON(a *domain.Article, base, pageURL string) map[string]any {
	article := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Article",
		"headline":    a.Title,
		"description": truncateDesc(a.Excerpt, 500),
		"url":         pageURL,
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  "Gaido UA",
		},
	}
	if a.Excerpt == "" {
		article["description"] = truncateDesc(a.Title, 500)
	}
	if img := strings.TrimSpace(a.CoverImageURL); img != "" {
		article["image"] = jsonLdAssetBase(base) + "/api/v1/media/public/" + img
	}
	if a.PublishedAt != nil {
		article["datePublished"] = a.PublishedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if !a.UpdatedAt.IsZero() {
		article["dateModified"] = a.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	} else if a.PublishedAt != nil {
		article["dateModified"] = article["datePublished"]
	}
	article["mainEntityOfPage"] = map[string]any{"@type": "WebPage", "@id": pageURL}
	article["inLanguage"] = "uk"
	if a.Author != nil && strings.TrimSpace(a.Author.DisplayName) != "" {
		author := map[string]any{
			"@type": "Person",
			"name":  a.Author.DisplayName,
		}
		if a.Author.GuideSlug != "" {
			author["url"] = base + "/guide/" + a.Author.GuideSlug
		}
		article["author"] = author
	}
	return article
}

func buildWebPageJSON(base, path, name, description, image string) map[string]any {
	page := map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebPage",
		"name":     name,
		"url":      base + path,
	}
	if description != "" {
		page["description"] = description
	}
	if image != "" {
		page["primaryImageOfPage"] = map[string]any{
			"@type": "ImageObject",
			"url":   image,
		}
	}
	return page
}

func excursionListingBlocks(items []domain.ExcursionView, base, name, description string) []any {
	var blocks []any
	if list := buildExcursionItemListJSON(items, base, name); list != nil {
		blocks = append(blocks, list)
	}
	if prod := buildExcursionAggregateProductJSON(items, base, name, description); prod != nil {
		blocks = append(blocks, prod)
	}
	return blocks
}

// buildLinkItemListJSON — ItemList з пар «назва, адреса».
func buildLinkItemListJSON(listName string, items [][2]string) map[string]any {
	elements := make([]map[string]any, len(items))
	for i, item := range items {
		elements[i] = map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     item[0],
			"url":      item[1],
		}
	}
	return urlItemListJSON(listName, elements)
}

type businessAddress struct {
	street, city, country string
	lat, lng              float64
}

// businessImages — фото бізнесу, а без них аватар.
func businessImages(base string, p *domain.Provider, profile *domain.BusinessProfile) []string {
	out := make([]string, 0, len(profile.Photos))
	for _, key := range profile.Photos {
		if img := listingCoverImage(base, key); img != "" {
			out = append(out, img)
		}
	}
	if len(out) == 0 {
		if img := listingCoverImage(base, p.AvatarURL); img != "" {
			out = append(out, img)
		}
	}
	return out
}

// buildLocalBusinessJSON не містить телефону, пошти й посилань: контакти
// відкриваються лише кнопкою на сторінці.
func buildLocalBusinessJSON(pageURL string, p *domain.Provider, description string, images []string, addr businessAddress) map[string]any {
	business := map[string]any{
		"@context": "https://schema.org",
		"@type":    "LocalBusiness",
		"@id":      pageURL + "#business",
		"name":     p.DisplayName,
		"url":      pageURL,
	}
	if description != "" {
		business["description"] = description
	}
	if len(images) > 0 {
		business["image"] = images
	}
	if addr.city != "" {
		address := map[string]any{"@type": "PostalAddress", "addressLocality": addr.city}
		if addr.street != "" {
			address["streetAddress"] = addr.street
		}
		if addr.country != "" {
			address["addressCountry"] = addr.country
		}
		business["address"] = address
	}
	if addr.lat != 0 || addr.lng != 0 {
		business["geo"] = map[string]any{"@type": "GeoCoordinates", "latitude": addr.lat, "longitude": addr.lng}
	}
	if p.RatingCount > 0 {
		business["aggregateRating"] = map[string]any{
			"@type":       "AggregateRating",
			"worstRating": 1,
			"bestRating":  5,
			"ratingValue": math.Round(p.RatingAvg*10) / 10,
			"reviewCount": p.RatingCount,
		}
	}
	return business
}
