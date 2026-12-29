package handlers

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

func (h *Handlers) resolveTransportMeta(ctx context.Context, path, base string) *SpaPageMeta {
	defaultImage := h.publicBaseURL() + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp"
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}

	switch {
	case path == "/":
		// Той самий порядок блоків, що й на сторінці: банер, дві плитки, напрямки,
		// «Ви перевізник?», часті питання.
		body := newCrawlBody(seoTransportHomeTitle, transportHomeLead, portalHubTransportText)
		nav := make([]CrawlLink, 0, len(transportHomeNav))
		for _, item := range transportHomeNav {
			nav = append(nav, crawlLink(item.Label, absURL(base, item.Path)))
		}
		body = body.withSection("", nil, nav)
		for _, tile := range transportHomeTiles {
			href := tile.URL
			if href == "" {
				href = absURL(base, tile.Path)
			}
			body = body.withSection(tile.Title, []string{tile.Text}, []CrawlLink{crawlLink(tile.Link, href)})
		}
		routes := make([]CrawlLink, 0, len(transportPopularRoutes)+1)
		for _, route := range transportPopularRoutes {
			routes = append(routes, crawlLink(route.Label, absURL(base, "/routes/"+route.From+"/"+route.To)))
		}
		routes = append(routes, crawlLink("Усі напрямки", absURL(base, "/cities")))
		body = body.withSection("Популярні напрямки", nil, routes)
		body = body.withSection("Ви перевізник?",
			[]string{"Додайте свій рейс, щоб пасажири могли знайти вас на Gaido UA."},
			[]CrawlLink{crawlLink("Стати перевізником", absURL(base, "/register/driver"))})
		body = body.withFAQ(transportHomeFAQ)
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoTransportHomeTitle),
			Description: seoTransportHomeDescription,
			Canonical:   absURL(base, "/"),
			OgImage:     defaultImage,
			JsonLd:      appendJsonLd(nil, buildFaqPageJSON(transportHomeFAQ)),
		}).withBody(body)
	case path == "/search":
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoTransportSearchHeading),
			Description: seoTransportSearchDescription,
			Canonical:   absURL(base, "/search"),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(seoTransportSearchHeading, seoTransportSearchDescription))
	case path == "/carriers":
		var carriers []domain.CarrierProfile
		if h.Carriers != nil {
			carriers, _, _ = h.Carriers.ListPublished(ctx, postgres.CarrierSearchParams{Limit: 50})
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoTransportCarriersHeading),
			Description: seoTransportCarriersDescription,
			Canonical:   absURL(base, "/carriers"),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(seoTransportCarriersHeading, seoTransportCarriersDescription).withSection("", nil, carrierCrawlLinks(base, carriers)))
	case path == "/reviews":
		return h.transportReviewsMeta(ctx, base, defaultImage)
	case path == "/cities":
		var rides []domain.TransportListing
		if h.Transport != nil {
			rides, _, _ = h.Transport.Search(ctx, postgres.TransportSearchParams{Limit: 100})
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoTransportCitiesHeading),
			Description: seoTransportCitiesDescription,
			Canonical:   absURL(base, "/cities"),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(seoTransportCitiesHeading, seoTransportCitiesDescription).withSection("", nil, cityFromRidesLinks(base, rides)))
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return nil
	}
	switch parts[0] {
	case "carriers":
		if len(parts) != 2 || h.Carriers == nil {
			return nil
		}
		c, err := h.Carriers.GetProfileBySlug(ctx, parts[1])
		if err != nil || c == nil || c.Status != domain.CarrierStatusPublished {
			return nil
		}
		title := strings.TrimSpace(c.DisplayName)
		if title == "" {
			title = strings.TrimSpace(c.BusinessName)
		}
		if title == "" {
			title = "Перевізник"
		}
		desc := truncateDesc(c.About, 160)
		if desc == "" {
			desc = title + " — міжнародні перевезення на Vezu"
		}
		var rides []domain.TransportListing
		if h.Transport != nil {
			rides, _ = h.Transport.ListByProvider(ctx, c.ProviderID)
			rides, _ = h.publicProviderRides(ctx, rides)
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(title),
			Description: desc,
			Canonical:   absURL(base, "/carriers/"+c.WebsiteSlug),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(title, splitParagraphs(c.About)...).withSection("Рейси", nil, rideCrawlLinks(base, rides)))
	case "cities":
		if len(parts) != 2 || h.Geo == nil {
			return nil
		}
		city, err := h.Geo.GetCityBySlug(ctx, parts[1])
		if err != nil || city == nil {
			return nil
		}
		// Як і на сторінці: разом із проміжними зупинками, де дозволено посадку чи висадку.
		var fromRides, toRides []domain.TransportListing
		if h.Transport != nil {
			fromRides, _, _ = h.Transport.Search(ctx, postgres.TransportSearchParams{FromCityID: city.ID, Limit: 100})
			toRides, _, _ = h.Transport.Search(ctx, postgres.TransportSearchParams{ToCityID: city.ID, Limit: 100})
		}
		fromLinks := rideCrawlLinks(base, fromRides)
		toLinks := rideCrawlLinks(base, toRides)
		count := len(fromLinks) + len(toLinks)
		heading := "Рейси: " + city.Name
		desc := seoCityHubDescription(city.Name, count)
		related := make([]CrawlLink, 0)
		for _, route := range transportPopularRoutes {
			if route.From == city.Slug || route.To == city.Slug {
				related = append(related, crawlLink(route.Label, absURL(base, "/routes/"+route.From+"/"+route.To)))
			}
		}
		body := newCrawlBody(heading, desc)
		body = body.withSection("Популярні маршрути", nil, related)
		body = body.withSection("З міста", nil, fromLinks)
		body = body.withSection("До міста", nil, toLinks)
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoCityHubHeading(city.Name)),
			Description: desc,
			Canonical:   absURL(base, "/cities/"+city.Slug),
			OgImage:     defaultImage,
		}).withBody(body)
	case "routes":
		if len(parts) != 3 || h.Geo == nil {
			return nil
		}
		fromCity, err := h.Geo.GetCityBySlug(ctx, parts[1])
		if err != nil || fromCity == nil {
			return nil
		}
		toCity, err := h.Geo.GetCityBySlug(ctx, parts[2])
		if err != nil || toCity == nil {
			return nil
		}
		var rides []domain.TransportListing
		total := 0
		if h.Transport != nil {
			rides, total, _ = h.Transport.Search(ctx, postgres.TransportSearchParams{
				FromCityID: fromCity.ID,
				ToCityID:   toCity.ID,
				Limit:      50,
			})
		}
		label := fromCity.Name + " → " + toCity.Name
		desc := seoRouteDescription(fromCity.Name, toCity.Name, total)
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(seoRouteHeading(fromCity.Name, toCity.Name)),
			Description: desc,
			Canonical:   absURL(base, "/routes/"+fromCity.Slug+"/"+toCity.Slug),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(label, desc).withSection("Рейси", nil, rideCrawlLinks(base, rides)))
	case "rides":
		if len(parts) != 2 || h.Transport == nil {
			return nil
		}
		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || id <= 0 {
			return nil
		}
		ride, err := h.Transport.GetByID(ctx, id)
		if err != nil || ride == nil || ride.Status != domain.TransportListingPublished {
			return nil
		}
		label := rideLabel(*ride)
		desc := truncateDesc(ride.Description, 160)
		if desc == "" {
			desc = label + " — міжнародні перевезення на Vezu"
		}
		paras := compactParagraphs([]string{label, ride.Description})
		var carrierLinks []CrawlLink
		if ride.ProviderSlug != "" {
			name := strings.TrimSpace(ride.ProviderName)
			if name == "" {
				name = "Перевізник"
			}
			carrierLinks = []CrawlLink{crawlLink(name, absURL(base, "/carriers/"+ride.ProviderSlug))}
		}
		return (&SpaPageMeta{
			Title:       pageTitleSuffix(label),
			Description: desc,
			Canonical:   absURL(base, "/rides/"+strconv.FormatInt(ride.ID, 10)),
			OgImage:     defaultImage,
		}).withBody(newCrawlBody(label, paras...).withSection("Перевізник", nil, carrierLinks))
	case "legal":
		if len(parts) != 2 {
			return nil
		}
		return h.legalPageMeta(ctx, base, defaultImage, parts[1])
	case "login", "register", "account", "admin", "moderator", "downloads":
		return &SpaPageMeta{Title: pageTitleSuffix(""), NoIndex: true}
	}
	return nil
}

func (h *Handlers) transportReviewsMeta(ctx context.Context, base, image string) *SpaPageMeta {
	meta := &SpaPageMeta{
		Title:       pageTitleSuffix(seoTransportReviewsHeading),
		Description: seoTransportReviewsDescription,
		Canonical:   absURL(base, "/reviews"),
		OgImage:     image,
	}
	paragraphs := []string{seoTransportReviewsDescription}
	if h.Carriers != nil {
		items, total, err := h.Carriers.ListTransportReviews(ctx, 0, transportReviewsDefaultLimit, 0)
		// Порожня сторінка відгуків не індексується; у разі помилки запиту індексацію не змінюємо.
		meta.NoIndex = err == nil && total == 0
		for _, rv := range items {
			author, _ := identity.AuthorName(rv.AuthorFirstName, rv.AuthorLastName)
			if rv.Route != nil {
				author += " (" + rv.Route.From.Name + " → " + rv.Route.To.Name + ")"
			}
			paragraphs = append(paragraphs, author+": "+rv.Body)
		}
	}
	return meta.withBody(newCrawlBody(seoTransportReviewsHeading, paragraphs...))
}

func (h *Handlers) resolveServicesMeta(ctx context.Context, path, base string) *SpaPageMeta {
	defaultImage := h.publicBaseURL() + "/api/v1/media/public/d2b27d81f09874a08b4dc3293fe67f2e.webp"
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	if path == "/" {
		return h.servicesHomeMeta(ctx, base, defaultImage)
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	switch parts[0] {
	case "vakansii":
		switch len(parts) {
		case 1:
			return h.vacanciesMeta(ctx, base, defaultImage)
		case 2:
			return h.vacancyMeta(ctx, base, defaultImage, parts[1])
		}
		return nil
	case "forum":
		return h.forumMeta(ctx, base, defaultImage, parts[1:])
	case "katalog":
		if len(parts) != 1 {
			return nil
		}
		return h.servicesCatalogMeta(ctx, base, defaultImage)
	case "vidhuky":
		if len(parts) != 1 {
			return nil
		}
		return h.servicesReviewsMeta(ctx, base, defaultImage)
	case "provider":
		if len(parts) != 2 {
			return nil
		}
		return h.businessPageMeta(ctx, base, defaultImage, parts[1])
	case "legal":
		// «legal» — це і категорія «Юридичні послуги», і адреса документів.
		if len(parts) == 2 {
			if _, ok := legalPageBySlug(domain.LegalContent{}, parts[1]); ok {
				return h.legalPageMeta(ctx, base, defaultImage, parts[1])
			}
		}
	case "login", "register", "account", "admin", "moderator", "downloads":
		return &SpaPageMeta{Title: pageTitleSuffix(""), NoIndex: true}
	}
	switch len(parts) {
	case 1:
		return h.serviceCategoryMeta(ctx, base, defaultImage, parts[0], "")
	case 2:
		return h.serviceCategoryMeta(ctx, base, defaultImage, parts[0], parts[1])
	}
	return nil
}

// serviceCategoryLinks — усі активні категорії: посилання для тексту сторінки та записи ItemList.
func (h *Handlers) serviceCategoryLinks(ctx context.Context, base string) (links []CrawlLink, entries [][2]string) {
	if h.Providers == nil {
		return nil, nil
	}
	cats, err := h.Providers.ListCategories(ctx)
	if err != nil {
		return nil, nil
	}
	for _, cat := range cats {
		if cat.Name == "" {
			continue
		}
		href := absURL(base, "/"+cat.Slug)
		links = append(links, crawlLink(cat.Name, href))
		entries = append(entries, [2]string{cat.Name, href})
	}
	return links, entries
}

// serviceBusinessLinks — перша сторінка каталогу за фільтром і загальна кількість бізнесів.
func (h *Handlers) serviceBusinessLinks(ctx context.Context, base string, params postgres.BusinessParams) (links []CrawlLink, entries [][2]string, total int, err error) {
	items, total, err := h.Businesses.ListBusinesses(ctx, params)
	if err != nil {
		h.Log.Error("services meta: list businesses", "error", err)
	}
	links = make([]CrawlLink, 0, len(items))
	entries = make([][2]string, 0, len(items))
	for _, b := range items {
		href := absURL(base, "/provider/"+b.Slug)
		links = append(links, crawlLink(b.Name, href))
		entries = append(entries, [2]string{b.Name, href})
	}
	return links, entries, total, err
}

// serviceReviewsCrawlLimit — перша порція, як у ReviewsPage.
const serviceReviewsCrawlLimit = 24

// servicesReviewsMeta — усі відгуки /servis/vidhuky; без опублікованих відгуків сторінка noindex.
func (h *Handlers) servicesReviewsMeta(ctx context.Context, base, defaultImage string) *SpaPageMeta {
	if h.ServiceReviews == nil {
		return nil
	}
	items, total, err := h.ServiceReviews.ListPublished(ctx, 0, serviceReviewsCrawlLimit, 0)
	if err != nil {
		h.Log.Error("service reviews meta failed", "error", err)
	}
	pageURL := absURL(base, "/vidhuky")
	reviews := make([]string, 0, len(items))
	var services []CrawlLink
	linked := map[string]bool{}
	for _, rv := range items {
		author, _ := identity.AuthorName(rv.AuthorFirstName, rv.AuthorLastName)
		reviews = append(reviews, author+" про «"+rv.ServiceName+"»: "+rv.Body)
		if !linked[rv.ServiceSlug] {
			linked[rv.ServiceSlug] = true
			services = append(services, crawlLink(rv.ServiceName, absURL(base, "/provider/"+rv.ServiceSlug)))
		}
	}
	body := newCrawlBody(seoServicesReviewsHeading, seoServicesReviewsDescription).
		withSection("", nil, []CrawlLink{crawlLink(seoServicesCrumb, absURL(base, "/"))}).
		withSection("Відгуки", reviews, nil).
		withSection("Сервіси з відгуками", nil, services)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(seoServicesReviewsTitle),
		Description: seoServicesReviewsDescription,
		Canonical:   pageURL,
		OgImage:     defaultImage,
		NoIndex:     err == nil && total == 0,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")}, [2]string{seoServicesReviewsHeading, pageURL})),
		),
	}).withBody(body)
}

// servicesCatalogMeta — повний каталог /servis/katalog.
func (h *Handlers) servicesCatalogMeta(ctx context.Context, base, defaultImage string) *SpaPageMeta {
	if h.Businesses == nil {
		return nil
	}
	pageURL := absURL(base, "/katalog")
	categories, _ := h.serviceCategoryLinks(ctx, base)
	links, entries, _, _ := h.serviceBusinessLinks(ctx, base, postgres.BusinessParams{})
	body := newCrawlBody(seoServicesCatalogHeading, seoServicesCatalogDescription).
		withSection("", nil, []CrawlLink{crawlLink(seoServicesCrumb, absURL(base, "/"))}).
		withSection("Категорії", nil, categories).
		withSection("Бізнеси", nil, links)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(seoServicesCatalogHeading),
		Description: seoServicesCatalogDescription,
		Canonical:   pageURL,
		OgImage:     defaultImage,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")}, [2]string{seoServicesCatalogHeading, pageURL})),
			buildLinkItemListJSON(seoServicesCatalogHeading, entries),
		),
	}).withBody(body)
}

func (h *Handlers) servicesHomeMeta(ctx context.Context, base, defaultImage string) *SpaPageMeta {
	links, entries := h.serviceCategoryLinks(ctx, base)
	paidContacts := false
	if h.Settings != nil {
		paidContacts, _ = h.Settings.GetBool(ctx, "guide_placement_payments_enabled", false)
	}
	faq := servicesHomeFAQ(paidContacts)
	catalogLinks := []CrawlLink{crawlLink("Усі сервіси", absURL(base, "/katalog"))}
	for _, g := range h.serviceGroupPages(ctx) {
		catalogLinks = append(catalogLinks, crawlLink(g.Name, absURL(base, g.Path)))
	}
	body := newCrawlBody(seoServicesHomeHeading, seoServicesHomeDescription).
		withSection("Каталог", nil, catalogLinks).
		withSection("Категорії", nil, links).
		withSection("Вакансії та оголошення", nil, []CrawlLink{
			crawlLink(seoVacanciesHeading, absURL(base, "/vakansii")),
			crawlLink(forumHome.heading, absURL(base, forumHome.path)),
		}).
		withFAQ(faq)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(seoServicesHomeTitle),
		Description: seoServicesHomeDescription,
		Canonical:   absURL(base, "/"),
		OgImage:     defaultImage,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")})),
			buildLinkItemListJSON("Категорії", entries),
			buildFaqPageJSON(faq),
		),
	}).withBody(body)
}

// serviceGroupPages — групи з власною сторінкою. Група з однієї категорії живе на
// сторінці категорії.
func (h *Handlers) serviceGroupPages(ctx context.Context) []domain.CategoryGroup {
	if h.Businesses == nil {
		return nil
	}
	groups, err := h.Businesses.ListCategoryGroups(ctx)
	if err != nil {
		h.Log.Error("services meta: category groups", "error", err)
		return nil
	}
	return slices.DeleteFunc(groups, func(g domain.CategoryGroup) bool { return g.Path != "/"+g.Slug })
}

// serviceCrumbs — крихти розділу: головна сайту й далі переданий шлях.
func serviceCrumbs(base string, tail ...[2]string) [][2]string {
	return append([][2]string{{"Головна", jsonLdAssetBase(base) + "/"}}, tail...)
}

// serviceCategoryMeta — сторінка категорії або пари «категорія + місто».
// Невідома чи вимкнена категорія та невідоме місто — nil.
func (h *Handlers) serviceCategoryMeta(ctx context.Context, base, defaultImage, categorySlug, citySlug string) *SpaPageMeta {
	if h.Providers == nil || h.Businesses == nil {
		return nil
	}
	cats, err := h.Providers.ListCategories(ctx)
	if err != nil {
		return nil
	}
	i := slices.IndexFunc(cats, func(c domain.ServiceCategory) bool { return c.Slug == categorySlug })
	if i < 0 {
		return h.serviceGroupMeta(ctx, base, defaultImage, categorySlug, citySlug)
	}
	cat := cats[i]
	cityName := ""
	if citySlug != "" {
		if h.Geo == nil {
			return nil
		}
		city, err := h.Geo.GetCityBySlug(ctx, citySlug)
		if err != nil || city == nil {
			return nil
		}
		cityName = city.Name
	}

	heading, desc, paragraphs := serviceCategoryPageCopy(cat.Slug, cat.Name, cityName)
	catURL := absURL(base, "/"+cat.Slug)
	pageURL := catURL
	crumbs := serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")}, [2]string{cat.Name, catURL})
	navigation := []CrawlLink{crawlLink(seoServicesCrumb, absURL(base, "/"))}
	if citySlug != "" {
		pageURL = catURL + "/" + citySlug
		crumbs = append(crumbs, [2]string{cityName, pageURL})
		navigation = append(navigation, crawlLink(cat.Name, catURL))
	}

	links, entries, total, err := h.serviceBusinessLinks(ctx, base, postgres.BusinessParams{CategorySlug: cat.Slug, CitySlug: citySlug})
	if err == nil && total == 0 {
		paragraphs = append(paragraphs, seoServicesEmptyText)
	}

	var cityLinks []CrawlLink
	if pairs, err := h.Businesses.ListCategoryCities(ctx, cat.Slug, 200); err == nil {
		for _, p := range pairs {
			if p.CitySlug != citySlug {
				cityLinks = append(cityLinks, crawlLink(p.CityName, catURL+"/"+p.CitySlug))
			}
		}
	}

	body := newCrawlBody(heading, paragraphs...).
		withSection("", nil, navigation).
		withSection("Бізнеси", nil, links).
		withSection("Міста", nil, cityLinks)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(heading),
		Description: truncateDesc(desc, seoMetaDescriptionMax),
		Canonical:   pageURL,
		OgImage:     defaultImage,
		NoIndex:     citySlug != "" && err == nil && total == 0,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, crumbs),
			buildLinkItemListJSON(heading, entries),
		),
	}).withBody(body)
}

// serviceGroupMeta — сторінка групи з кількох категорій, за потреби з містом.
// Група з однієї категорії живе на сторінці категорії, тому тут її немає. Порожні групи
// та пари з містом (їхній вміст уже є на сторінках категорій) не індексуються.
func (h *Handlers) serviceGroupMeta(ctx context.Context, base, defaultImage, groupSlug, citySlug string) *SpaPageMeta {
	groups, err := h.Businesses.ListCategoryGroups(ctx)
	if err != nil {
		return nil
	}
	i := slices.IndexFunc(groups, func(g domain.CategoryGroup) bool { return g.Slug == groupSlug && g.Path == "/"+groupSlug })
	if i < 0 {
		return nil
	}
	group := groups[i]
	cityName := ""
	if citySlug != "" {
		if h.Geo == nil {
			return nil
		}
		city, err := h.Geo.GetCityBySlug(ctx, citySlug)
		if err != nil || city == nil {
			return nil
		}
		cityName = city.Name
	}

	heading, desc, paragraphs := serviceCategoryPageCopy(group.Slug, group.Name, cityName)
	if citySlug == "" {
		heading, desc, paragraphs = serviceGroupPageCopy(group.Name)
	}
	groupURL := absURL(base, "/"+group.Slug)
	pageURL := groupURL
	crumbs := serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")}, [2]string{group.Name, groupURL})
	navigation := []CrawlLink{crawlLink(seoServicesCrumb, absURL(base, "/"))}
	if citySlug != "" {
		pageURL = groupURL + "/" + citySlug
		crumbs = append(crumbs, [2]string{cityName, pageURL})
		navigation = append(navigation, crawlLink(group.Name, groupURL))
	}
	categories := make([]CrawlLink, 0, len(group.Categories))
	for _, c := range group.Categories {
		categories = append(categories, crawlLink(c.Name, absURL(base, "/"+c.Slug)))
	}
	links, entries, total, err := h.serviceBusinessLinks(ctx, base, postgres.BusinessParams{GroupSlug: group.Slug, CitySlug: citySlug})
	if err == nil && total == 0 {
		paragraphs = append(paragraphs, seoServicesEmptyText)
	}

	body := newCrawlBody(heading, paragraphs...).
		withSection("", nil, navigation).
		withSection("Категорії", nil, categories).
		withSection("Бізнеси", nil, links)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(heading),
		Description: truncateDesc(desc, seoMetaDescriptionMax),
		Canonical:   pageURL,
		OgImage:     defaultImage,
		NoIndex:     citySlug != "" || (err == nil && total == 0),
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, crumbs),
			buildLinkItemListJSON(heading, entries),
		),
	}).withBody(body)
}

// businessPageMeta — сторінка бізнесу. Бізнес, якого немає в каталозі, лишається
// доступним за посиланням, але без індексації та розмітки.
func (h *Handlers) businessPageMeta(ctx context.Context, base, defaultImage, slug string) *SpaPageMeta {
	if h.Providers == nil || h.Businesses == nil {
		return nil
	}
	p, err := h.Providers.GetProviderBySlug(ctx, slug)
	if err != nil || p == nil {
		return nil
	}
	if p.Status != domain.ProviderStatusVerified && p.Status != domain.ProviderStatusModeration {
		return nil
	}
	pageURL := absURL(base, "/provider/"+p.WebsiteSlug)
	listed, err := h.Businesses.IsListed(ctx, p.ID)
	if err != nil {
		return nil
	}
	if !listed {
		return &SpaPageMeta{Title: pageTitleSuffix(p.DisplayName), Canonical: pageURL, OgImage: defaultImage, NoIndex: true}
	}
	profile, err := h.Businesses.GetProfile(ctx, p.ID, true)
	if err != nil {
		return nil
	}

	offerings, _ := h.Providers.ListOfferingsByProvider(ctx, p.ID, true)
	offeringParas := make([]string, 0, len(offerings))
	about := p.About
	for _, o := range offerings {
		line := strings.TrimSpace(o.Title)
		if o.Description != "" {
			if line != "" {
				line += ". "
			}
			line += strings.TrimSpace(o.Description)
		}
		if line != "" {
			offeringParas = append(offeringParas, line)
		}
		if about == "" {
			about = o.Description
		}
	}

	title := p.DisplayName
	if profile.CityName != "" {
		title += " — " + profile.CityName
	}
	desc := truncateDesc(about, seoMetaDescriptionMax)
	if desc == "" {
		desc = p.DisplayName + " — послуги українською за кордоном"
	}
	images := businessImages(base, p, profile)
	ogImage := defaultImage
	if len(images) > 0 {
		ogImage = images[0]
	}

	crumbs := serviceCrumbs(base, [2]string{seoServicesCrumb, absURL(base, "/")})
	navigation := []CrawlLink{crawlLink(seoServicesCrumb, absURL(base, "/"))}
	if c := profile.Category; c != nil {
		catURL := absURL(base, "/"+c.Slug)
		crumbs = append(crumbs, [2]string{c.Name, catURL})
		navigation = append(navigation, crawlLink(c.Name, catURL))
		if profile.CitySlug != "" {
			crumbs = append(crumbs, [2]string{profile.CityName, catURL + "/" + profile.CitySlug})
			navigation = append(navigation, crawlLink(c.Name+" "+ukInLocative(profile.CityName), catURL+"/"+profile.CitySlug))
		}
	}
	crumbs = append(crumbs, [2]string{p.DisplayName, pageURL})

	body := newCrawlBody(p.DisplayName, splitParagraphs(p.About)...)
	if p.Profession != "" {
		body.Paragraphs = append([]string{p.Profession}, body.Paragraphs...)
	}
	body = body.withSection("", nil, navigation).withSection("Послуги", offeringParas, nil)

	return (&SpaPageMeta{
		Title:       pageTitleSuffix(title),
		Description: desc,
		Canonical:   pageURL,
		OgImage:     ogImage,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, crumbs),
			buildLocalBusinessJSON(pageURL, p, truncateDesc(about, 500), images, h.businessAddress(ctx, p.ID, profile)),
		),
	}).withBody(body)
}

// businessAddress — адреса для розмітки з тих самих відкритих точок, що бачить відвідувач.
// Вулиця й координати — лише для точки з точною адресою, інакше тільки місто.
func (h *Handlers) businessAddress(ctx context.Context, providerID int64, profile *domain.BusinessProfile) businessAddress {
	out := businessAddress{city: profile.CityName}
	citySlug := profile.CitySlug
	points, err := h.Providers.ListPublicPointsByProvider(ctx, providerID)
	if err == nil {
		for _, pt := range points {
			if pt.AddressVisibility != domain.AddressExact || strings.TrimSpace(pt.AddressText) == "" {
				continue
			}
			out.street, out.lat, out.lng = strings.TrimSpace(pt.AddressText), pt.Latitude, pt.Longitude
			if pt.CityID != nil && h.Geo != nil {
				if city, err := h.Geo.GetCityByID(ctx, *pt.CityID); err == nil && city != nil {
					out.city, citySlug = city.Name, city.Slug
				}
			}
			break
		}
	}
	if citySlug != "" && h.Geo != nil {
		if city, err := h.Geo.GetCityBySlug(ctx, citySlug); err == nil && city != nil {
			out.country = countryISOFromSlug(city.CountrySlug)
		}
	}
	return out
}
