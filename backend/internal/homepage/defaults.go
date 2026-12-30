package homepage

func emptyPhoto() Photo { return Photo{FocusX: 50, FocusY: 50} }
func emptyImage() Image { return Image{Desktop: emptyPhoto(), Mobile: emptyPhoto()} }

// asset — фото з apps/web/public/images/home. Поруч лежить така сама картинка в .avif.
func asset(name string) Photo {
	return Photo{URL: "/images/home/" + name + ".webp", FocusX: 50, FocusY: 50}
}

func link(id, section, label, url string) Link {
	return Link{ID: id, Visible: true, Section: section, Label: label, URL: url}
}

// Default — тексти ТЗ. Діють, доки на сайті не опубліковано жодної версії.
func Default() Content {
	return Content{
		Blocks: []Block{
			{ID: "hero", Type: TypeHero, Visible: true, Data: &Hero{
				Eyebrow: "Для українців — від українців",
				Title:   "Будь своїм серед своїх",
				Text:    "Знаходьте потрібні послуги за кордоном. Спілкуйтеся рідною мовою, обирайте та домовляйтеся без посередників.",
				Image:   BannerImage("home"),
			}},
			{ID: "tiles", Type: TypeTiles, Visible: true, Data: &Tiles{Background: "mint", Items: []Tile{
				{
					ID: "tours", Section: SectionGuides, State: TileActive, Icon: "compass", Badge: "Незабаром",
					Title: "Екскурсії та тури", Text: "Оберіть місто й прогулянку українською. Узгодьте з гідом дату та розмір групи.",
					ButtonLabel: "Обрати тур", URL: "/svit/",
					Image: Image{Desktop: asset("portal-tile-tours-308"), Mobile: emptyPhoto(), Alt: "Мандрівниця з мапою біля Колізею"},
				},
				{
					ID: "transport", Section: SectionTransport, State: TileActive, Icon: "bus", Badge: "Незабаром",
					Title: "Перевезення та квитки", Text: "Оберіть рейс і уточніть у перевізника ціну квитка та місце посадки.",
					ButtonLabel: "Знайти рейс", URL: "/vezu/",
					Image: Image{Desktop: asset("portal-tile-transport-308"), Mobile: emptyPhoto(), Alt: "Білий мікроавтобус на гірській дорозі"},
				},
				{
					ID: "services", Section: SectionServices, State: TileActive, Icon: "briefcase", Badge: "Незабаром",
					Title: "Сервіси за кордоном", Text: "Знайдіть у своєму місті лікаря, майстра чи юриста, який говорить українською.",
					ButtonLabel: "Знайти фахівця", URL: "/servis/",
					Image: Image{Desktop: asset("portal-tile-services-308"), Mobile: emptyPhoto(), Alt: "Українські фахівці різних професій"},
				},
				soonTile("hotels", SectionHotels, "building", "Бронювання готелів"),
				soonTile("flights", SectionFlights, "plane", "Авіаквитки"),
				soonTile("insurance", SectionInsurance, "shield", "Страхування"),
			}}},
			{ID: "about", Type: TypeAbout, Visible: true, Data: &About{
				Background: "white",
				Eyebrow:    "Про проєкт",
				Title:      "Gaido UA єднає",
				Lead:       "Gaido UA — інформаційна платформа, створена українцями для українців у всьому світі.",
				Paragraphs: []string{
					"Тут ви можете відкривати нові міста разом з україномовними гідами, знаходити перевізників і попутників, планувати подорожі та знайомитися з українськими фахівцями, спільнотами й закладами, які допоможуть вам адаптуватися та інтегруватися на новому місці.",
					"А якщо ви проводите екскурсії, надаєте послуги чи маєте власний бізнес — Gaido UA допоможе розповісти про себе, знайти нових клієнтів, партнерів та стати частиною української спільноти.",
				},
				MissionTitle: "Наша місія",
				Mission:      "допомагати українцям знаходити одне одного, підтримувати український бізнес за кордоном, створювати нові можливості для співпраці та зберігати звʼязок із рідною мовою й культурою незалежно від відстані.",
				Image: Image{
					Desktop: asset("portal-about-1402"), Mobile: asset("portal-about-700"),
					Alt: "Друзі планують подорож за картою на пікніку. Поруч граються діти, біля автобуса зустрічають гостей, а гід розповідає про подорож.",
				},
			}},
			{ID: "quote", Type: TypeQuote, Visible: true, Data: &Quote{
				Background: "mint",
				Text:       "«Ми віримо, що де б не жили українці, вони не повинні почуватися чужими. Нас багато, і ми можемо бути ближчими одне до одного».",
			}},
			{ID: "audience", Type: TypeAudience, Visible: true, Data: &Audience{
				Background: "white",
				Title:      "Для кого платформа",
				Items: []AudienceItem{
					{ID: "travelers", Visible: true, Icon: "bus", Title: "Для мандрівників", Text: "Легко знайдіть перевізника до потрібного міста, порівняйте рейси й замовте квитки."},
					{ID: "explorers", Visible: true, Icon: "compass", Title: "Для тих, хто шукає вражень", Text: "Знайдіть україномовного гіда, оберіть авторську екскурсію містом або вирушайте в багатоденний тур."},
					{ID: "residents", Visible: true, Icon: "home", Title: "Для тих, хто живе за кордоном", Text: "Знайдіть поруч фахівців, які розмовляють українською, від сімейного лікаря до майстра з ремонту."},
					{ID: "providers", Visible: true, Icon: "users", Title: "Для надавачів послуг", Text: "Створіть профіль, додайте фото й описи своїх послуг та спілкуйтеся безпосередньо з замовниками."},
				},
				NoteTitle: "Як працює платформа.",
				Note:      "Gaido UA не проводить екскурсії і не надає послуг перевезення. Ми допомагаємо знайти виконавця та звʼязатися з ним. Ціну, дату, оплату й умови скасування ви узгоджуєте безпосередньо з ним.",
			}},
			collection("excursions", SourceExcursions, SectionGuides, "Нові екскурсії", "/svit/search", ""),
			collection("tours", SourceTours, SectionGuides, "Нові тури", "/svit/tours", "Переглянути тури"),
			collection("routes", SourceRoutes, SectionTransport, "Нові маршрути", "/vezu/search", ""),
			collection("specialists", SourceSpecialists, SectionServices, "Нові спеціалісти", "/servis/katalog?sort=new", "Усі послуги"),
			{ID: "reviews", Type: TypeReviews, Visible: true, Data: &Reviews{Background: "page", Title: "Останні відгуки", Limit: 3}},
			{ID: "join", Type: TypeJoin, Visible: true, Data: &Join{
				Background: "mint",
				Title:      "Долучайтеся до Gaido UA",
				Text:       "Оберіть свою роль, щоб перейти до відповідної форми реєстрації.",
				Items: []Link{
					link("guide", SectionGuides, "Я гід", "/svit/register/guide"),
					link("organizer", SectionGuides, "Я організатор турів", "/svit/register/organizer"),
					link("carrier", SectionTransport, "Я перевізник", "/vezu/register/driver"),
					link("provider", SectionServices, "Я надаю послуги", "/servis/register/provider"),
				},
			}},
			{ID: "faq", Type: TypeFAQ, Visible: true, Data: &FAQ{Background: "white", Title: "Часті запитання", Items: defaultFAQ()}},
		},
		Header: Header{Links: []Link{
			link("home", "", "Головна", "/"),
			link("tours", SectionGuides, "Екскурсії та тури", "/svit/"),
			link("transport", SectionTransport, "Перевезення", "/vezu/"),
			link("services", SectionServices, "Сервіси", "/servis/"),
			link("about", "", "Про проєкт", "/#about"),
			link("forum", "", "Форум", "/svit/forums"),
			link("login", "", "Увійти", "/svit/login"),
		}},
		Footer: Footer{
			Tagline: "Для українців — від українців",
			Columns: []FooterColumn{
				{ID: "catalog", Visible: true, Title: "Каталог", Links: []Link{
					link("tours", SectionGuides, "Екскурсії та тури", "/svit/"),
					link("transport", SectionTransport, "Перевезення", "/vezu/"),
					link("services", SectionServices, "Сервіси", "/servis/"),
					link("countries", SectionGuides, "Країни та міста", "/svit/countries"),
					link("guides", SectionGuides, "Гіди", "/svit/guides"),
				}},
				{ID: "community", Visible: true, Title: "Спільнота", Links: []Link{
					link("about", "", "Про проєкт", "/#about"),
					link("journal", "", "Журнал", "/svit/journal"),
					link("news", "", "Новини", "/news"),
					link("forum", "", "Форум", "/svit/forums"),
				}},
			},
			Contacts: FooterContacts{Title: "Контакти", Email: "helpgaido@gmail.com", Links: []Link{
				link("telegram", "", "Telegram", "https://t.me/gaido_ua_bot"),
				link("instagram", "", "Instagram", "https://www.instagram.com/gaido_ua/"),
				link("facebook", "", "Facebook", "https://www.facebook.com/profile.php?id=61593557160858"),
			}},
			Legal: []Link{
				link("site-rules", "", "Правила користування", "/svit/legal/site-rules"),
				link("privacy", "", "Політика конфіденційності", "/svit/legal/privacy"),
			},
			Copyright: "Gaido UA",
			TopLabel:  "Нагору",
		},
	}
}

func soonTile(id, section, icon, title string) Tile {
	return Tile{ID: id, Section: section, State: TileSoon, Icon: icon, Title: title, Badge: "Незабаром", Image: emptyImage()}
}

func collection(id, source, section, title, allURL, cardLabel string) Block {
	return Block{ID: id, Type: TypeCollection, Visible: true, Data: &Collection{
		Background: "page", Title: title, Source: source, Section: section,
		Limit: 3, AllLabel: "Усі", AllURL: allURL, CardLabel: cardLabel,
	}}
}

func defaultFAQ() []FAQItem {
	return []FAQItem{
		{ID: "choose-tour", Visible: true, Section: SectionGuides,
			Question: "Як обрати екскурсію чи тур українською?",
			Answer:   "Відкрийте відповідний розділ і оберіть екскурсію чи тур. Звʼяжіться з гідом або організатором, щоб уточнити деталі. Бронювання та оплату узгоджуйте безпосередньо з надавачем послуг."},
		{ID: "find-carrier", Visible: true, Section: SectionTransport,
			Question: "Як знайти перевізника й купити квиток на автобус?",
			Answer:   "У розділі «Перевезення» оберіть «Перевізники» або «Автобусні квитки». Вкажіть міста відправлення й прибуття та дату поїздки. Звʼяжіться з перевізником, щоб уточнити наявність місць, ціну квитка, спосіб оплати й умови перевезення багажу. Автобусні квитки можна забронювати на сайті партнера. Перед бронюванням уважно прочитайте умови оформлення квитків."},
		{ID: "find-specialist", Visible: true, Section: SectionServices,
			Question: "Як знайти фахівця за кордоном?",
			Answer:   "Відкрийте «Сервіси», виберіть країну й місто. Перегляньте пропозиції та звʼяжіться з фахівцем, щоб узгодити час і вартість послуги."},
		{ID: "hotels", Visible: true,
			Question: "Чи можна забронювати готель?",
			Answer:   "Бронювання готелів готуємо до запуску. Поки що забронювати номер через Gaido UA неможливо."},
		{ID: "flights", Visible: true,
			Question: "Чи вже доступні авіаквитки?",
			Answer:   "Пошук і купівля авіаквитків поки недоступні. Коли розділ запрацює, його можна буде відкрити з головної сторінки."},
		{ID: "insurance", Visible: true,
			Question: "Чи можна оформити туристичне страхування?",
			Answer:   "Розділ «Страхування» ще не запущено. Якщо поїздка вже запланована, зверніться безпосередньо до страхової компанії."},
		{ID: "payment", Visible: true,
			Question: "З ким узгоджувати оплату або скасування?",
			Answer:   "Зверніться до гіда, організатора, перевізника або фахівця, з яким ви домовилися. Перед оплатою уточніть, за яких умов повертають передоплату в разі скасування та чи можна змінити дату."},
		{ID: "leave-review", Visible: true,
			Question: "Де залишити відгук?",
			Answer:   "Увійдіть у свій акаунт. Про гіда, екскурсію, тур чи фахівця відгук залишають на відповідній сторінці у формі «Залишити відгук». Про перевізника — після поїздки: відкрийте «Мої бронювання» в кабінеті пасажира та натисніть «Залишити відгук»."},
		{ID: "add-offer", Visible: true,
			Question: "Як додати свою пропозицію на Gaido UA?",
			Answer:   "У блоці «Долучайтеся до Gaido UA» оберіть свою роль і заповніть відповідну форму реєстрації. Після реєстрації відкриється ваш особистий кабінет, де ви зможете додати пропозицію."},
	}
}

// Банери за замовчуванням. У редакторі доступний також оригінал у повному розмірі.
func BannerImage(page string) Image {
	alt := map[string]string{
		"home":   "Друзі обіймаються на березі гірського озера",
		"svit":   "Мандрівники з українським прапором на площі в Празі",
		"servis": "Дві жінки спілкуються за столиком у кафе на площі в Празі",
	}
	photo := func(device string) Photo {
		path := "/images/home/banner-" + page + "-" + device
		return Photo{URL: path + ".webp", OriginalURL: path + ".png", FocusX: 50, FocusY: 50}
	}
	image := Image{Desktop: photo("desktop"), Mobile: photo("mobile"), Alt: alt[page]}
	if page != "home" {
		image.Desktop.FocusY = 0
	}
	return image
}

func DefaultForPage(page string) Content {
	if page == "" {
		return Default()
	}
	return Content{Blocks: []Block{{ID: TypeHero, Type: TypeHero, Visible: true, Data: &Hero{Image: BannerImage(page)}}}}
}
