package handlers

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

const (
	legacyHomeSEOTitle       = "Гіди та екскурсії"
	legacyHomeSEODescription = "Авторські маршрути від місцевих гідів — обирайте програму та звʼязуйтеся напряму"

	seoHomeTitle       = "Україномовні гіди та екскурсії за кордоном"
	seoHomeDescription = "Каталог приватних гідів і екскурсій українською за кордоном"

	seoPortalHomeTitle       = "Україномовні гіди, перевезення та послуги за кордоном"
	seoPortalHomeDescription = "Гіди та екскурсії українською, перевізники і послуги для українців за кордоном — пошук на Gaido UA"
	seoPortalHomeLead        = "Gaido UA — каталог україномовних гідів і авторських екскурсій, міжнародних перевезень і послуг для українців за кордоном. Оберіть розділ: знайдіть гіда та екскурсію українською, перевізника на маршрутку чи трансфер, фахівця з послуг у своєму місті — і звʼяжіться напряму."

	portalHubGuidesText = "Україномовні гіди та екскурсії за кордоном — приватні прогулянки, оглядові й тематичні маршрути українською в Європі та світі. На Gaido UA зібрано каталог гідів українською: місцеві експерти проводять авторські екскурсії, індивідуальні тури та групові програми без посередників.\n\nЗнайдіть гіда за містом або країною, порівняйте екскурсії українською за темою, тривалістю та ціною. Шукаєте оглядову прогулянку, гастрономічний маршрут, історичну екскурсію чи тур вихідного дня — напишіть гіду напряму, узгодьте дату, мову та склад групи.\n\nКаталог україномовних гідів підходить мандрівникам з України та діаспори: приватний гід, сімейна екскурсія, тур для компанії. Відкрийте розділ гідів, оберіть напрямок і забронюйте екскурсію українською."

	portalHubTransportText = "Міжнародні перевезення для українців: маршрутки, мікроавтобуси, попутки та регулярні рейси між містами України та Європи. У розділі перевезень Gaido UA — перевізники, з якими можна узгодити місце посадки, багаж і дату поїздки напряму.\n\nПорівняйте маршрути Київ — Варшава, Львів — Краків, Прага, Берлін, Будапешт та інші популярні напрямки. Шукайте трансфер в аеропорт, поїздку додому на свята або регулярний рейс маршрутки Європою — каталог міжнародних пасажирських перевезень зібрано для зручного пошуку.\n\nБронювання місця у перевізника без зайвих посередників: оберіть напрямок, напишіть і уточніть деталі. Міжнародні перевезення українською — для сімей, студентів і тих, хто регулярно їздить між країнами."

	portalHubServicesText = "Послуги українською за кордоном: лікарі, стоматологи, майстри, репетитори, юристи, перекладачі та допомога українцям у вашому місті. Каталог фахівців, які говорять українською, — щоб записатися та звʼязатися напряму, без мовного барʼєра.\n\nШукайте українськомовного лікаря, перевіреного майстра, репетитора для дітей або юридичну консультацію в країнах Європи. Послуги для українців за кордоном на Gaido UA охоплюють побут, здоровʼя, навчання та супровід сімʼї.\n\nОберіть місто, перегляньте профілі та напишіть фахівцю. Допомога українською поруч — зручний спосіб знайти свого спеціаліста, якщо ви живете або тимчасово перебуваєте за кордоном."

	portalFaqGuidesQ    = "Як знайти україномовного гіда?"
	portalFaqGuidesA    = "Оберіть країну або місто на головній, відкрийте каталог гідів і напишіть автору маршруту напряму."
	portalFaqSearchQ    = "Як працює пошук екскурсій і гідів?"
	portalFaqSearchA    = "Відкрийте розділ гідів, введіть місто, тему або імʼя — у каталозі зʼявляться відповідні екскурсії українською."
	portalFaqTransportQ = "Чи є перевезення для українців за кордоном?"
	portalFaqTransportA = "Так. У розділі перевезень — регулярні маршрутки та попутки між містами Європи."
	portalFaqServicesQ  = "Які послуги можна знайти на Gaido?"
	portalFaqServicesA  = "У розділі послуг — лікарі, майстри, транспорт і допомога українською за кордоном."
	portalFaqJoinQ      = "Як стати гідом або перевізником?"
	portalFaqJoinA      = "Зареєструйте профіль у відповідному розділі — після модерації вас побачать мандрівники."

	seoGuidesListHeading     = "Україномовні гіди"
	seoGuidesListDescription = "Каталог приватних гідів за кордоном — оберіть країну та екскурсію українською"

	seoSearchHeading     = "Пошук екскурсій українською"
	seoSearchDescription = "Знайдіть гіда та екскурсію українською за містом, темою, назвою або датою"

	seoJournalHeading     = "Журнал для туристів"
	seoJournalDescription = "Що подивитись у місті та як знайти перевіреного гіда українською за кордоном"

	seoNewsHeading     = "Новини"
	seoNewsDescription = "Новини для мандрівників — що варто знати перед поїздкою"

	seoForumsHeading     = "Форуми"
	seoForumsDescription = "Обговорення подорожей українською: поради, маршрути та враження мандрівників"

	seoCountriesHeading     = "Країни"
	seoCountriesDescription = "Знайдіть україномовного гіда та екскурсії у потрібній країні або місті. На сторінці зібрані напрямки, міста і каталог україномовних гідів за кордоном."

	seoAboutFallbackDescription = "Каталог україномовних гідів та авторських екскурсій за кордоном"

	seoGuidesHomeText = "Україномовні гіди та екскурсії за кордоном — приватні прогулянки, оглядові й тематичні маршрути українською в Європі та світі. На Gaido UA зібрано каталог україномовних гідів та екскурсій українською: місцеві експерти, авторські екскурсії, індивідуальні тури та групові програми без посередників.\n\nЗнайдіть гіда за містом або країною, порівняйте екскурсії за темою, тривалістю та ціною. Шукаєте оглядову прогулянку, гастрономічний маршрут, історичну екскурсію чи тур вихідного дня — напишіть гіду напряму, узгодьте дату, склад групи та ціну.\n\nКаталог україномовних гідів підходить мандрівникам з України та діаспори: приватний гід, сімейна екскурсія, тур для компанії. Відкрийте розділ гідів, оберіть напрямок і забронюйте екскурсію українською."

	seoTransportHomeTitle           = "Міжнародні перевезення"
	seoTransportHomeDescription     = "Міжнародні перевезення для українців: знайдіть перевізника на Gaido UA або придбайте квиток на автобус на сайті партнера TicketsClub."
	seoTransportSearchHeading       = "Пошук перевізника"
	seoTransportSearchDescription   = "Пошук перевізника за містом посадки, містом висадки та датою: міжнародні рейси для українців."
	seoTransportCitiesHeading       = "Напрямки"
	seoTransportCitiesDescription   = "Міста та міжнародні маршрути Vezu — рейси з і до популярних напрямків для українців."
	seoTransportCarriersHeading     = "Перевізники"
	seoTransportCarriersDescription = "Каталог перевізників Vezu — компанії, ФОП та приватні водії"
	seoTransportReviewsHeading      = "Відгуки пасажирів"
	seoTransportReviewsDescription  = "Відгуки пасажирів про міжнародні перевезення та перевізників на Gaido UA."

	seoServicesHomeHeading     = "Українські бізнеси та послуги"
	seoServicesHomeTitle       = "Українські бізнеси та послуги за кордоном"
	seoServicesHomeDescription = "Каталог українських бізнесів і фахівців за кордоном: краса, здоровʼя, юристи, ремонт, їжа та інше. Шукайте за категорією й містом."
	seoServicesEmptyText       = "Поки що тут немає закладів — додайте перший."

	seoServicesCatalogHeading     = "Каталог послуг та бізнесів"
	seoServicesCatalogDescription = "Усі українські бізнеси та фахівці за кордоном в одному каталозі: пошук за назвою, категорією, містом і країною."

	seoServicesReviewsTitle       = "Відгуки про сервіси"
	seoServicesReviewsHeading     = "Відгуки спільноти"
	seoServicesReviewsDescription = "Відгуки спільноти про українські бізнеси та послуги за кордоном."
)

func seoCountryExcursionsHeading(name string) string {
	return "Екскурсії українською " + ukInLocative(name)
}

func seoCountryExcursionsDescription(name, priceFrom string) string {
	if price := strings.TrimSpace(priceFrom); price != "" {
		return seoCountryExcursionsHeading(name) + " " + price
	}
	return fmt.Sprintf("Екскурсії українською %s — ціни, гіди, авторські маршрути для українців", ukInLocative(name))
}

func countryListingOffer(items []domain.ExcursionView) (priceLabel, coverKey string) {
	var minPrice float64
	var currency string
	for _, e := range items {
		if coverKey == "" {
			coverKey = strings.TrimSpace(e.CoverImageURL)
		}
		if e.PriceFrom <= 0 {
			continue
		}
		if minPrice == 0 || e.PriceFrom < minPrice {
			minPrice = e.PriceFrom
			if e.Currency != "" {
				currency = e.Currency
			}
		}
	}
	if minPrice > 0 {
		priceLabel = formatFromPrice(minPrice, currency)
	}
	return priceLabel, coverKey
}

func formatFromPrice(amount float64, currency string) string {
	text := strconv.FormatFloat(amount, 'f', -1, 64)
	if amount == math.Trunc(amount) {
		text = strconv.FormatInt(int64(amount), 10)
	}
	symbol := "€"
	switch strings.ToUpper(currency) {
	case "", "EUR":
		symbol = "€"
	case "USD":
		symbol = "$"
	case "UAH":
		symbol = "₴"
	default:
		symbol = strings.ToUpper(currency)
	}
	return "від " + text + " " + symbol
}

func seoCityExcursionsHeading(name string) string {
	return "Екскурсії українською " + ukInLocative(name)
}

func samePlaceName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func seoCityExcursionsDescription(city, country string) string {
	where := ukInLocative(city)
	if country != "" && !samePlaceName(city, country) {
		where = where + ", " + country
	}
	return fmt.Sprintf("Гіди та авторські екскурсії українською %s — бронювання напряму з гідом", where)
}

func seoGuidesCountryHeading(name string) string {
	return "Україномовні гіди " + ukInLocative(name)
}

func seoGuidesCountryDescription(name string) string {
	return fmt.Sprintf("Україномовні гіди %s — авторські маршрути та екскурсії", ukInLocative(name))
}

func seoGuideHeading(name, city string) string {
	city = primaryCityName(city)
	if city == "" {
		return name + " — україномовний гід"
	}
	return fmt.Sprintf("%s — україномовний гід %s", name, ukInLocative(city))
}

func primaryCityName(joined string) string {
	parts := strings.Split(joined, "·")
	if len(parts) == 0 {
		return ""
	}
	return strings.TrimSpace(parts[0])
}

func defaultCountryIntro(name string) string {
	return "Оберіть авторську екскурсію українською " + ukInLocative(name) + " від місцевих гідів. Порівняйте ціни, перегляньте маршрути та напишіть гіду напряму для бронювання дати."
}

func defaultCityIntro(city, country string) string {
	where := ukInLocative(city)
	if country != "" && !samePlaceName(city, country) {
		where = where + ", " + country
	}
	return "Авторські екскурсії українською " + where + " від місцевих гідів. Оберіть маршрут, перегляньте ціни та напишіть гіду для підтвердження дати."
}

func seoCityHubHeading(cityName string) string {
	return "Рейси з " + cityName + " та до " + cityName
}

func seoCityHubDescription(cityName string, count int) string {
	if count > 0 {
		return fmt.Sprintf("%d рейсів через %s — регулярні маршрутки та попутки для українців", count, cityName)
	}
	return "Міжнародні рейси з " + cityName + " та до " + cityName + " — бронювання на Vezu"
}

func seoRouteHeading(fromName, toName string) string {
	return "Рейси " + fromName + " → " + toName
}

func seoRouteDescription(fromName, toName string, count int) string {
	if count > 0 {
		return fmt.Sprintf("%d рейсів %s → %s: маршрутки, попутки, ціни та бронювання для українців", count, fromName, toName)
	}
	return "Міжнародні рейси " + fromName + " → " + toName + " — маршрутки та попутки для українців за кордоном"
}

// transportHomeFAQ — дослівно з ТЗ (розділ 5). Той самий текст — у
// packages/transport/src/lib/popularRoutes.ts (HOME_FAQ).
var transportHomeFAQ = []faqItem{
	{question: "Як знайти рейс і зв’язатися з перевізником?", answer: "Оберіть популярний маршрут або натисніть «Знайти перевізника» та вкажіть, звідки, куди й коли хочете їхати. Створіть акаунт на Gaido UA або увійдіть у свій. Відкрийте контакти перевізника на сторінці рейсу й зв’яжіться з ним, щоб уточнити деталі поїздки."},
	{question: "Коли видно контакти перевізника?", answer: "Увійдіть в акаунт Gaido UA. Контакти можна переглянути на сторінці рейсу або в профілі перевізника."},
	{question: "Чи можна забронювати місце онлайн?", answer: "Так. На сторінці рейсу оберіть дату та кількість місць і надішліть запит. Бронювання підтверджує перевізник."},
	{question: "Де придбати автобусний квиток?", answer: "У блоці «Автобусні квитки» натисніть «Перейти на TicketsClub». Вибір рейсу й оплата відбуваються на сайті партнера. Входити в акаунт Gaido UA для переходу не потрібно."},
	{question: "Як перевізнику додати рейс?", answer: "Натисніть «Стати перевізником», зареєструйтеся та заповніть профіль. Додайте рейс у кабінеті. Після модерації він з’явиться в пошуку."},
}

var transportPopularRoutes = []struct {
	Label string
	From  string
	To    string
}{
	{Label: "Варшава → Львів", From: "warsaw", To: "lviv"},
	{Label: "Краків → Київ", From: "krakow", To: "kyiv"},
	{Label: "Берлін → Львів", From: "berlin", To: "lviv"},
	{Label: "Прага → Київ", From: "prague", To: "kyiv"},
	{Label: "Гданськ → Варшава", From: "gdansk", To: "warsaw"},
}

const transportTicketsClubURL = "https://ticketsclub.com.ua/?ref=svit_gaido"

// transportHomeTiles — дві плитки головної /vezu/ (HomeActionTiles.tsx).
// Path — адреса всередині розділу, URL — зовнішня.
var transportHomeTiles = []struct {
	Title string
	Text  string
	Link  string
	Path  string
	URL   string
}{
	{
		Title: "Перевізники",
		Text:  "Перевізники самі додають рейси на Gaido UA. Знайдіть поїздку за маршрутом і домовтеся з перевізником напряму.",
		Link:  "Знайти перевізника",
		Path:  "/search",
	},
	{
		Title: "Автобусні квитки",
		Text:  "Порівняйте розклад і ціни на автобусні рейси. Квитки можна придбати на сайті партнера TicketsClub.",
		Link:  "Перейти на TicketsClub (відкриється в новій вкладці)",
		URL:   transportTicketsClubURL,
	},
}

// transportHomeNav — пункти меню розділу в серверному HTML головної.
var transportHomeNav = []struct {
	Label string
	Path  string
}{
	{Label: "Пошук рейсів", Path: "/search"},
	{Label: "Напрямки", Path: "/cities"},
	{Label: "Перевізники", Path: "/carriers"},
	{Label: "Відгуки", Path: "/reviews"},
}

const transportHomeLead = "Знайдіть перевізника на Gaido UA або придбайте квиток на автобус на сайті партнера."

// seoMetaDescriptionMax is the meta description length Google typically shows in full.
const seoMetaDescriptionMax = 160

// seoMetaDescription builds "<who/where>. <start of the page text>" capped at 160 runes
// (cut on a word boundary). Only the meta tag is shortened, never the page text itself.
func seoMetaDescription(prefix, text string) string {
	prefix = strings.Join(strings.Fields(prefix), " ")
	text = strings.Join(strings.Fields(text), " ")
	if prefix == "" {
		return truncateDesc(text, seoMetaDescriptionMax)
	}
	if text == "" {
		return truncateDesc(prefix, seoMetaDescriptionMax)
	}
	if !strings.HasSuffix(prefix, ".") && !strings.HasSuffix(prefix, "!") && !strings.HasSuffix(prefix, "?") {
		prefix += "."
	}
	return truncateDesc(prefix+" "+text, seoMetaDescriptionMax)
}

// seoExcursionMetaPrefix: "Назва — екскурсія у Барселоні. Гід — Олена".
func seoExcursionMetaPrefix(title, city, guideName string) string {
	prefix := strings.TrimSpace(title)
	if loc := ukInLocative(primaryCityName(city)); loc != "" {
		prefix += " — екскурсія " + loc
	}
	if name := strings.TrimSpace(guideName); name != "" {
		prefix += ". Гід — " + name
	}
	return prefix
}

type serviceCategorySEO struct {
	heading string // H1; назва міста додається в кінці: «… у Берліні»
	lead    string // початок meta description
	intro   string // вступний текст сторінки
}

var serviceCategoryCopy = map[string]serviceCategorySEO{
	"beauty": {
		heading: "Українські майстри краси",
		lead:    "Перукарі, майстри манікюру, косметологи та візажисти",
		intro:   "Стрижка, манікюр чи догляд за шкірою — простіше, коли з майстром можна порозумітися рідною мовою.",
	},
	"health": {
		heading: "Українські лікарі та фахівці зі здоровʼя",
		lead:    "Лікарі, стоматологи, психологи й реабілітологи",
		intro:   "Розповісти про самопочуття рідною мовою легше: тут зібрані фахівці зі здоровʼя, які працюють з українцями.",
	},
	"legal": {
		heading: "Українські юристи та юридичні послуги",
		lead:    "Юристи й консультанти з міграційних, сімейних і трудових питань",
		intro:   "Документи, дозвіл на проживання, договори й суперечки — юридичні питання краще обговорювати мовою, яку ви добре розумієте.",
	},
	"accounting": {
		heading: "Українські бухгалтери та податкові консультанти",
		lead:    "Бухгалтери, декларації, податки й супровід підприємців",
		intro:   "Податкові правила в кожній країні свої. Знайдіть бухгалтера, який пояснить їх українською.",
	},
	"real-estate": {
		heading: "Українські рієлтори та фахівці з нерухомості",
		lead:    "Оренда й купівля житла, рієлтори та супровід угод",
		intro:   "Пошук квартири за кордоном має багато тонкощів: від договору оренди до купівлі власного житла.",
	},
	"education": {
		heading: "Українські репетитори та курси",
		lead:    "Репетитори, мовні курси, школи та навчання для дорослих",
		intro:   "Мова країни проживання, шкільні предмети чи нова професія — навчайтеся з викладачами, які розуміють ваш досвід.",
	},
	"kids": {
		heading: "Українські послуги для дітей",
		lead:    "Дитсадки, гуртки, няні та розвиткові заняття",
		intro:   "Заняття українською допомагають дітям зберігати мову та знаходити друзів далеко від дому.",
	},
	"translation": {
		heading: "Українські перекладачі",
		lead:    "Письмові та усні переклади, присяжні перекладачі",
		intro:   "Переклад документів для установ і усний супровід на зустрічах — оберіть перекладача під своє завдання.",
	},
	"auto": {
		heading: "Українські автосервіси та авторемонт",
		lead:    "Автосервіси, шиномонтаж, підбір і пригін авто, перевезення",
		intro:   "Ремонт, техогляд чи пригін машини — поясніть проблему майстрові без словника.",
	},
	"home-repair": {
		heading: "Українські майстри з ремонту та будівництва",
		lead:    "Ремонт квартир, будівельні роботи, сантехніки та електрики",
		intro:   "Від дрібної поломки до ремонту під ключ: обговоріть обсяг робіт, терміни й ціну українською.",
	},
	"tech-repair": {
		heading: "Українські майстри з ремонту техніки",
		lead:    "Ремонт телефонів, компʼютерів і побутової техніки",
		intro:   "Зламався телефон, ноутбук чи пральна машина — знайдіть майстра та опишіть несправність своїми словами.",
	},
	"ukrainian-food": {
		heading: "Українська кухня та кондитери",
		lead:    "Домашні страви, торти, випічка та смаколики на замовлення",
		intro:   "Вареники, борщ, хліб чи святковий торт — смак дому від українських кухарів і кондитерів.",
	},
	"restaurants": {
		heading: "Українські ресторани та кафе",
		lead:    "Ресторани, кафе та кавʼярні з українською кухнею й атмосферою",
		intro:   "Місця, де можна пообідати, випити кави та почути рідну мову.",
	},
	"shops": {
		heading: "Українські магазини та продукти",
		lead:    "Крамниці з українськими продуктами й товарами",
		intro:   "Знайомі продукти, книжки, сувеніри та інші товари з України — у крамницях поруч або з доставкою.",
	},
	"leisure": {
		heading: "Українське дозвілля та розваги",
		lead:    "Клуби, майстер-класи, концерти та активний відпочинок",
		intro:   "Знайдіть, чим зайнятися у вільний час і де познайомитися зі своїми людьми.",
	},
	"photo-video": {
		heading: "Українські фотографи та відеографи",
		lead:    "Фото- та відеозйомка подій, портретів і бізнесу",
		intro:   "Сімейна фотосесія, весілля чи ролик для бізнесу — перегляньте профілі та домовтеся про зйомку.",
	},
	"celebrations": {
		heading: "Українські організатори свят та івентів",
		lead:    "Ведучі, декор, музика та організація свят",
		intro:   "Весілля, день народження чи корпоратив у традиціях, які вам близькі.",
	},
	"it": {
		heading: "Українські IT та діджитал фахівці",
		lead:    "Розробка сайтів, дизайн, реклама та IT-підтримка",
		intro:   "Сайт, реклама в соцмережах чи налаштування техніки для бізнесу — знайдіть виконавця серед своїх.",
	},
	"finance": {
		heading: "Українські фінансові та страхові консультанти",
		lead:    "Страхування, кредити, фінансові консультації",
		intro:   "Банки, страховки й кредити в новій країні: розберіться в умовах разом із консультантом, який говорить українською.",
	},
	"sport": {
		heading: "Українські тренери та спортивні клуби",
		lead:    "Тренери, спортивні секції, йога та танці",
		intro:   "Тренування для дорослих і дітей — особисто або онлайн.",
	},
	"transport-taxi": {
		heading: "Українські водії, таксі та трансфери",
		lead:    "Таксі, трансфери в аеропорт і поїздки містом",
		intro:   "Зустріч в аеропорту, переїзд речей чи поїздка містом з водієм, який вас розуміє.",
	},
	"tourism": {
		heading: "Українські фахівці з подорожей",
		lead:    "Турагенти, організатори поїздок і відпочинку",
		intro:   "Сплануйте відпустку чи поїздку з тими, хто пояснить усі деталі українською.",
	},
	"cleaning": {
		heading: "Українські клінінгові послуги",
		lead:    "Прибирання житла й офісів, миття вікон та хімчистка",
		intro:   "Регулярне чи генеральне прибирання — узгодьте графік і обсяг роботи напряму.",
	},
	"garden": {
		heading: "Українські садівники та догляд за садом",
		lead:    "Догляд за садом, городом і прибудинковою територією",
		intro:   "Стрижка газону, обрізка дерев чи сезонні роботи на ділянці.",
	},
	"pets": {
		heading: "Українські послуги для домашніх улюбленців",
		lead:    "Грумери, ветеринари, перетримка та вигул тварин",
		intro:   "Подбайте про свого улюбленця: догляд, лікування чи перетримка на час поїздки.",
	},
	"help-ukrainians": {
		heading: "Допомога українцям за кордоном",
		lead:    "Волонтери, громадські організації та консультації для українців",
		intro:   "Підтримка з адаптацією, документами та побутом від спільнот і людей, які самі пройшли цей шлях.",
	},
	"ukrainian-places": {
		heading: "Українські місця за кордоном",
		lead:    "Церкви, культурні центри, бібліотеки та осередки спільноти",
		intro:   "Місця, де зустрічається українська спільнота та живе наша культура.",
	},
	"other": {
		heading: "Інші українські послуги",
		lead:    "Послуги українських фахівців, що не увійшли в інші категорії",
		intro:   "Не знайшли потрібну категорію? Перегляньте інші пропозиції українських фахівців.",
	},
}

// seoServiceCategory — тексти категорії; для доданої пізніше — складені з її назви.
func seoServiceCategory(slug, name string) serviceCategorySEO {
	if c, ok := serviceCategoryCopy[slug]; ok {
		return c
	}
	return serviceCategorySEO{
		heading: name + " — українські бізнеси",
		lead:    "Українські бізнеси та фахівці в категорії «" + name + "»",
		intro:   "Перегляньте українські бізнеси в категорії «" + name + "» та звʼяжіться з ними напряму.",
	}
}

// serviceCategoryPageCopy — H1, meta description і абзаци сторінки категорії;
// city "" — без міста.
func serviceCategoryPageCopy(slug, name, city string) (heading, description string, paragraphs []string) {
	c := seoServiceCategory(slug, name)
	if city == "" {
		return c.heading, c.lead + " — українські бізнеси за кордоном у каталозі Gaido UA.", []string{c.intro}
	}
	where := ukInLocative(city)
	heading = c.heading + " " + where
	return heading,
		c.lead + " " + where + ". Профілі та контакти в каталозі Gaido UA.",
		[]string{heading + ": перегляньте профілі та напишіть тому, хто вам підходить.", c.intro}
}

// servicesHomeFAQ — питання й відповіді на головній /servis. Сторінка каталогу бере
// їх із crawl_body.faq (GET /seo/page-meta?path=/servis), тому текст збігається з розміткою.
func servicesHomeFAQ(paidContacts bool) []faqItem {
	price := "Так, додати бізнес у каталог зараз можна безкоштовно."
	if paidContacts {
		price = "Додати бізнес у каталог можна безкоштовно. Щоб відвідувачі могли відкрити ваші контакти, потрібне платне розміщення."
	}
	return []faqItem{
		{
			question: "Як потрапити в каталог?",
			answer:   "Увійдіть або зареєструйтеся, натисніть «Додати себе в каталог» і заповніть форму: назва, категорія, місто та контакти. Бізнес зʼявиться в каталозі одразу після надсилання.",
		},
		{
			question: "Чи безкоштовно додати бізнес?",
			answer:   price,
		},
		{
			question: "Як працює позначка «Перевірено»?",
			answer:   "Модератор переглядає профіль і, якщо все гаразд, ставить позначку «Перевірено». До перевірки бізнес уже видно в каталозі, але без позначки. У сортуванні «Рекомендовані» перевірені бізнеси показуються першими.",
		},
		{
			question: "Як розмістити вакансію?",
			answer:   "Додайте свій бізнес у каталог, а потім у кабінеті «Мій бізнес» натисніть «Додати вакансію». Вакансія доступна до 30 днів; за 3 дні до завершення ми нагадаємо, і її можна буде продовжити.",
		},
	}
}
