package handlers

import (
	"context"
	"strconv"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

const (
	forumLabel        = "Форум"
	forumRulesLabel   = "Правила"
	forumRulesHeading = "Правила форуму та заборонені теми"
)

// forumPageSEO — тексти списку оголошень. Сторінка бере їх із /seo/page-meta.
type forumPageSEO struct {
	path, rubric, label, heading, title, description, intro string
}

var forumHome = forumPageSEO{
	path:        "/forum",
	label:       forumLabel,
	heading:     "Оголошення українців за кордоном",
	title:       "Оголошення українців за кордоном: шукаю, дарую, продам",
	description: "Дошка оголошень українців за кордоном: знайдіть потрібне, віддайте зайве або продайте свої речі. Оберіть рубрику, категорію та місто.",
	intro:       "Шукаєте річ, житло чи майстра, хочете віддати зайве або продати своє? Оберіть рубрику й місто або додайте власне оголошення.",
}

var forumRubrics = []forumPageSEO{
	{
		path: "/forum/shukaiu", rubric: domain.ClassifiedRubricSeek, label: "Шукаю",
		heading:     "Шукаю: запити українців за кордоном",
		title:       "Шукаю: запити українців за кордоном",
		description: "Українці за кордоном шукають речі, житло, послуги та поради. Перегляньте запити у своєму місті й напишіть автору.",
		intro:       "Українці шукають речі, житло, послуги та поради. Можливо, саме ви можете допомогти.",
	},
	{
		path: "/forum/daruiu", rubric: domain.ClassifiedRubricGive, label: "Дарую",
		heading:     "Дарую: речі безкоштовно від українців",
		title:       "Дарую: речі безкоштовно від українців за кордоном",
		description: "Речі, які українці за кордоном віддають безкоштовно: оберіть категорію та місто й домовтеся з автором про зустріч.",
		intro:       "Речі, які віддають безкоштовно. Домовтеся з автором, коли й де їх можна забрати.",
	},
	{
		path: "/forum/prodam", rubric: domain.ClassifiedRubricSell, label: "Продам",
		heading:     "Продам: речі від українців за кордоном",
		title:       "Продам: оголошення українців за кордоном",
		description: "Речі, які продають українці за кордоном. Ціна вказана в оголошенні: оберіть категорію та місто й напишіть автору напряму.",
		intro:       "Речі, які продають українці поруч. Ціна вказана в оголошенні, про решту домовляйтеся з автором.",
	},
}

func forumRubric(rubric string) *forumPageSEO {
	for i := range forumRubrics {
		if forumRubrics[i].rubric == rubric {
			return &forumRubrics[i]
		}
	}
	return nil
}

type forumRulesSection struct {
	title string
	items []string
}

// forumRules — робочий текст: юридично його ще має перевірити власник сайту.
var forumRules = []forumRulesSection{
	{
		title: "Як працює форум",
		items: []string{
			"Оголошення публікується після перевірки модератором. Після будь-якої зміни воно проходить перевірку знову.",
			"Оголошення видно 30 днів. Перед завершенням ми надішлемо нагадування, і термін можна буде продовжити.",
			"За добу можна додати не більше 3 оголошень.",
			"Рубрики: «Шукаю» — вам щось потрібно; «Дарую» — віддаєте безкоштовно; «Продам» — продаєте за вказану ціну.",
		},
	},
	{
		title: "Правила оголошень",
		items: []string{
			"Одна річ або послуга — одне оголошення. Не публікуйте повтори.",
			"Пишіть правду: вказуйте справжній стан, ціну та місто. Використовуйте власні фото.",
			"У «Дарую» не можна вимагати оплату, передоплату чи «плату за доставку» як умову отримання.",
			"Не вказуйте чужі контакти й персональні дані без згоди людини.",
			"Спілкуйтеся ввічливо, без образ і дискримінації.",
			"Модератор може відхилити або зняти оголошення, що порушує ці правила, і вкаже причину.",
		},
	},
	{
		title: "Заборонені теми",
		items: []string{
			"Зброя, боєприпаси, вибухові речовини та їхні частини.",
			"Наркотики, психотропні речовини, алкоголь і тютюнові вироби.",
			"Ліки за рецептом та інші медичні засоби, обіг яких обмежено.",
			"Документи, посвідчення, дипломи, довідки та послуги з їхнього «оформлення».",
			"Інтимні послуги та матеріали для дорослих.",
			"Фінансові піраміди, «швидкий заробіток», позики під відсоток, продаж або оренда банківських карток, рахунків і SIM-карток.",
			"Незаконне працевлаштування, допомога в обході законів чи незаконному перетині кордонів.",
			"Крадені речі, підробки брендів і піратський контент.",
			"Тварини, яких заборонено утримувати чи продавати.",
			"Політична агітація, заклики до насильства, розпалювання ворожнечі, російська пропаганда.",
		},
	},
	{
		title: "Безпека",
		items: []string{
			"Не надсилайте передоплату незнайомцям і нікому не повідомляйте коди з SMS та дані картки.",
			"Зустрічайтеся в людних місцях і перевіряйте річ до оплати.",
			"Gaido UA не є стороною угоди та не відповідає за домовленості між користувачами.",
			"Якщо оголошення порушує правила, натисніть «Поскаржитись» — ми перевіримо.",
		},
	},
}

// isForumPath — сторінки форуму. Їх meta не кешується з тієї ж причини, що й у вакансій.
func isForumPath(path string) bool {
	route := strings.TrimPrefix(path, "/servis")
	return route == "/forum" || strings.HasPrefix(route, "/forum/")
}

// forumMeta — усі адреси /forum; parts — частини шляху після «forum». Невідома — nil.
func (h *Handlers) forumMeta(ctx context.Context, base, defaultImage string, parts []string) *SpaPageMeta {
	switch {
	case len(parts) == 0:
		return h.forumListMeta(ctx, base, defaultImage, forumHome)
	case len(parts) == 1 && parts[0] == "pravyla":
		return forumRulesMeta(base, defaultImage)
	case len(parts) == 2 && parts[0] == "ogoloshennia":
		return h.classifiedMeta(ctx, base, defaultImage, parts[1])
	case len(parts) == 1:
		for _, page := range forumRubrics {
			if page.path == "/forum/"+parts[0] {
				return h.forumListMeta(ctx, base, defaultImage, page)
			}
		}
	}
	return nil
}

func forumCrumbs(base string, tail ...[2]string) [][2]string {
	return serviceCrumbs(base, append([][2]string{
		{seoServicesHomeHeading, absURL(base, "/")},
		{forumLabel, absURL(base, forumHome.path)},
	}, tail...)...)
}

func classifiedRef(c *domain.Classified) string {
	return c.Slug + "-" + strconv.FormatInt(c.ID, 10)
}

// forumListMeta — форум або рубрика. Фільтри ?category=&city=&q= сюди не доходять,
// тому їхній canonical — сам список. Порожній список не індексується.
func (h *Handlers) forumListMeta(ctx context.Context, base, defaultImage string, page forumPageSEO) *SpaPageMeta {
	if h.Classifieds == nil {
		return nil
	}
	items, total, err := h.Classifieds.ListPublic(ctx, 0, postgres.ClassifiedParams{Rubric: page.rubric, Limit: postgres.ClassifiedMaxLimit})
	if err != nil {
		h.Log.Error("services meta: list classifieds", "error", err)
	}
	ads := make([]CrawlLink, 0, len(items))
	for i := range items {
		label := items[i].Title
		if items[i].CityName != "" {
			label += " — " + items[i].CityName
		}
		ads = append(ads, crawlLink(label, absURL(base, "/forum/ogoloshennia/"+classifiedRef(&items[i]))))
	}
	pageURL := absURL(base, page.path)
	var nav []CrawlLink
	crumbs := forumCrumbs(base)
	if page.rubric == "" {
		nav = append(nav, crawlLink(seoServicesHomeHeading, absURL(base, "/")))
	} else {
		nav = append(nav, crawlLink(forumHome.heading, absURL(base, forumHome.path)))
		crumbs = forumCrumbs(base, [2]string{page.label, pageURL})
	}
	for _, other := range forumRubrics {
		if other.path != page.path {
			nav = append(nav, crawlLink(other.label, absURL(base, other.path)))
		}
	}
	nav = append(nav, crawlLink(forumRulesHeading, absURL(base, "/forum/pravyla")))
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(page.title),
		Description: page.description,
		Canonical:   pageURL,
		OgImage:     defaultImage,
		NoIndex:     err == nil && total == 0,
		JsonLd:      appendJsonLd(nil, buildBreadcrumbJSON(base, crumbs)),
	}).withBody(newCrawlBody(page.heading, page.intro).withSection("", nil, nav).withSection("Оголошення", nil, ads))
}

func forumRulesMeta(base, defaultImage string) *SpaPageMeta {
	pageURL := absURL(base, "/forum/pravyla")
	body := newCrawlBody(forumRulesHeading, "Ці правила діють для всіх оголошень на форумі. Ознайомтеся з ними перед публікацією.")
	for _, s := range forumRules {
		body = body.withSection(s.title, s.items, nil)
	}
	body = body.withSection("", nil, []CrawlLink{crawlLink(forumHome.heading, absURL(base, forumHome.path))})
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(forumRulesHeading),
		Description: "Як працює форум оголошень Gaido UA, що можна публікувати, які теми заборонені та як убезпечити себе під час угоди.",
		Canonical:   pageURL,
		OgImage:     defaultImage,
		JsonLd:      appendJsonLd(nil, buildBreadcrumbJSON(base, forumCrumbs(base, [2]string{forumRulesLabel, pageURL}))),
	}).withBody(body)
}

// classifiedPrice — «Безкоштовно» чи «120.5 EUR»; у «Шукаю» ціни немає.
func classifiedPrice(c *domain.Classified) string {
	switch {
	case c.Rubric == domain.ClassifiedRubricGive:
		return "Безкоштовно"
	case c.Rubric == domain.ClassifiedRubricSell && c.Price != nil && c.Currency != nil:
		return strconv.FormatFloat(*c.Price, 'f', -1, 64) + " " + *c.Currency
	}
	return ""
}

// classifiedMeta — сторінка оголошення. Шукаємо за id: зі старим чи чужим slug
// сторінка відкривається, а canonical веде на правильну адресу.
// Усе, що бачить не кожен (на модерації, прострочене, автор видалений), — nil.
//
// Розмітка — лише крихти. Product/Offer не додаємо: серед оголошень є житло й послуги,
// а стану, наявності та продавця-організації форма не знає. Імені автора й контактів тут немає.
func (h *Handlers) classifiedMeta(ctx context.Context, base, defaultImage, ref string) *SpaPageMeta {
	m := listingRefRe.FindStringSubmatch(ref)
	if h.Classifieds == nil || m == nil {
		return nil
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	c, err := h.Classifieds.GetPublic(ctx, 0, id)
	if err != nil {
		h.Log.Error("services meta: get classified", "classified_id", id, "error", err)
	}
	if err != nil || c == nil {
		return nil
	}
	rubric := forumRubric(c.Rubric)
	if rubric == nil {
		return nil
	}

	title := c.Title
	// «Продам: Продам велосипед» — зайвий повтор.
	if !strings.Contains(strings.ToLower(title), strings.ToLower(rubric.label)) {
		title = rubric.label + ": " + title
	}
	if c.CityName != "" {
		title += ", " + c.CityName
	}
	facts := make([]string, 0, 4)
	for _, v := range []string{rubric.label, c.Category.Name, c.CityName, classifiedPrice(c)} {
		if v != "" {
			facts = append(facts, v)
		}
	}
	lead := strings.Join(facts, " · ")
	image := defaultImage
	if len(c.Photos) > 0 {
		if img := listingCoverImage(base, c.Photos[0]); img != "" {
			image = img
		}
	}
	pageURL := absURL(base, "/forum/ogoloshennia/"+classifiedRef(c))
	rubricURL := absURL(base, rubric.path)
	body := newCrawlBody(c.Title, append([]string{lead}, splitParagraphs(c.Description)...)...).withSection("", nil, []CrawlLink{
		crawlLink(rubric.heading, rubricURL),
		crawlLink(forumHome.heading, absURL(base, forumHome.path)),
	})
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(title),
		Description: seoMetaDescription(lead, c.Description),
		Canonical:   pageURL,
		OgImage:     image,
		JsonLd: appendJsonLd(nil, buildBreadcrumbJSON(base,
			forumCrumbs(base, [2]string{rubric.label, rubricURL}, [2]string{c.Title, pageURL}))),
	}).withBody(body)
}
