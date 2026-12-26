package seed

// =============================================================================
// ДЕМО-ТУРИ ДЛЯ ЛОКАЛЬНОГО ТЕСТУВАННЯ (43 тури)
// =============================================================================
//
// Запуск (лише локально; у production команда відмовиться працювати):
//
//	cd backend
//	go run ./cmd/migrate -cmd up          # міграція 000086_tours.sql має бути застосована
//	go run ./cmd/seed -tours              # створити демо-тури (якщо вже є — нічого не робить)
//	go run ./cmd/seed -tours-reset        # видалити демо-тури і створити заново (дати знову «від сьогодні»)
//	go run ./cmd/seed -tours-clean        # лише видалити демо-тури
//
// ЩО СТВОРЮЄТЬСЯ
//
//   - 4 демо-організатори з окремими акаунтами (логін / пароль):
//     tourorg1 / organizer12345 — «Карпатський Шлях» (організація)
//     tourorg2 / organizer12345 — «Море і Сонце Тревел» (організація)
//     tourorg3 / organizer12345 — Олена Мирна, йога й ретрити (приватна особа)
//     tourorg4 / organizer12345 — «Смаки Європи» (організація)
//   - якщо в базі є демо-гід guide1 (go run ./cmd/seed -demo) — йому теж додається
//     профіль організатора («гід = організатор», вхід guide1 / guide12345).
//   - 3 демо-мандрівники для заявок: tourdemo1..3 / tourist12345.
//   - 43 тури у різних станах (див. колонку «Сценарій» у demoTourSpecs нижче):
//     34 видно в каталозі (з них у 5 є правки/нові дати на погодженні), 2 опубліковані без майбутніх дат (приховані),
//     зміни/нові дати на погодженні, відхилені зміни, тури на погодженні, чернетки, відхилений тур.
//   - заїзди відносно СЬОГОДНІ: разові, щотижневі серії, щомісячні; є заповнені і з малою кількістю місць.
//   - заявки з чатом у різних статусах; підтверджені вже списали місця (узгоджено з tour_seat_log).
//
// ЯК ВІДРІЗНИТИ ДЕМО-ДАНІ (щоб знати, що лишити, а що видалити)
//
//   - акаунти демо-організаторів і мандрівників мають e-mail на домені @tours.demo.gaido;
//   - у полі «Про організатора» кожного демо-організатора є мітка #demo-seed;
//   - у кожного демо-тура в «Додаткових розділах» є розділ «Демо-дані» з описом сценарію,
//     тож на сторінці тура одразу видно, що саме він перевіряє.
//
// Очищення (-tours-clean) видаляє організаторів з міткою #demo-seed і користувачів
// @tours.demo.gaido; тури, заїзди, заявки й журнал місць видаляються каскадно.
// Акаунт guide1 і його профіль гіда не чіпаються.
//
// ЩО ПРАВИТИ
//
//   - склад турів — масив demoTourSpecs (одна стрічка = один тур);
//   - тексти за темами — demoThemes (що взяти, що входить, проживання тощо);
//   - організатори — demoTourOrganizers.
//
// Фото в демо-турах — 3–4 статичні зображення сайту (demoGalleryPool), не справжні локації;
// замініть їх у кабінеті, щоб перевірити завантаження галереї.
// =============================================================================

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

const (
	demoTourMarker      = "#demo-seed"
	demoTourEmailDomain = "@tours.demo.gaido"
	demoOrganizerPass   = "organizer12345"
	demoTouristPass     = "tourist12345"
)

// Сценарії: що саме перевіряє тур.
const (
	scPublished      = "published"        // у каталозі, кілька майбутніх заїздів
	scFewSeats       = "few_seats"        // у каталозі, на найближчому заїзді 1–2 місця
	scFull           = "full"             // у каталозі, найближчий заїзд заповнено (0 місць), наступні вільні
	scWeekly         = "weekly"           // у каталозі, щотижнева серія заїздів (series_id)
	scMonthly        = "monthly"          // у каталозі, щомісячна серія заїздів
	scNoDates        = "no_dates"         // опубліковано, але всі заїзди минули → прихований, у кабінеті серед чернеток
	scPendingChanges = "pending_changes"  // опубліковано; правки на погодженні — відвідувачі бачать стару версію
	scPendingDates   = "pending_dates"    // опубліковано; нові дати на погодженні (ще не видно)
	scRejectedChange = "changes_rejected" // опубліковано; зміни відхилено з коментарем
	scPendingNew     = "pending"          // новий тур на погодженні (черга адміністратора)
	scDraft          = "draft"            // чернетка (ще не надсилали)
	scDraftNoDates   = "draft_no_dates"   // чернетка без дат — кнопка «Надіслати» неактивна
	scRejected       = "rejected"         // відхилено адміністратором, з коментарем
)

var demoScenarioText = map[string]string{
	scPublished:      "Опублікований тур із кількома майбутніми заїздами. Перевірка: каталог, фільтри, сторінка тура, заявка.",
	scFewSeats:       "На найближчому заїзді лишилося 1–2 місця. Перевірка: позначка «Залишилось місць» на картці, обмеження кількості учасників у заявці.",
	scFull:           "Найближчий заїзд заповнено (0 місць), наступні — вільні. Перевірка: «Місць немає», заявка лише на вільні дати, ручна корекція місць.",
	scWeekly:         "Щотижнева серія заїздів (одна series_id). Перевірка: багато дат, фільтр за датами.",
	scMonthly:        "Щомісячна серія заїздів. Перевірка: повторення щомісяця, фільтр за датами.",
	scNoDates:        "Опублікований, але всі заїзди вже минули. Перевірка: тур прихований з каталогу і показується організатору серед чернеток («Немає майбутніх дат»). Додайте нову дату → потрібне повторне погодження.",
	scPendingChanges: "Опублікований; у draft_payload лежать правки (інша назва/ціна), вони на погодженні. Перевірка: відвідувачі бачать стару версію, адміністратор — обидві; після погодження публікується нова.",
	scPendingDates:   "Опублікований; додано нові дати, вони на погодженні. Перевірка: нові дати не видно відвідувачам до погодження.",
	scRejectedChange: "Опублікований; зміни відхилено з коментарем. Перевірка: у каталозі стара версія, організатор бачить коментар і може виправити або скасувати зміни.",
	scPendingNew:     "Новий тур на погодженні. Перевірка: черга адміністратора, блокування редагування, «Відкликати з погодження».",
	scDraft:          "Чернетка з датами. Перевірка: не видно відвідувачам, можна надіслати на погодження.",
	scDraftNoDates:   "Чернетка без жодного заїзду. Перевірка: надіслати на погодження не можна, доки немає майбутньої дати.",
	scRejected:       "Відхилено адміністратором. Перевірка: лишається чернеткою з коментарем, можна виправити й надіслати повторно.",
}

// demoTourSpec — один тур. Поля, які не заповнено, беруться з теми (demoThemes).
type demoTourSpec struct {
	Org         string   // ключ організатора: carpathian | sea | yoga | food | guide
	Title       string   // назва
	Country     string   // slug країни в таблиці countries (ISO-2 у нижньому регістрі; виняток: italy, spain, turkey, georgia, czechia, me)
	CountryName string   // назва країни, якщо її доведеться створити
	Destination string   // регіон / напрямок
	StartCity   string   // старт із міста (текст; також шукається в довіднику міст країни)
	EndCity     string   // закінчення в місті (порожньо — те саме, що старт)
	Days        int      // тривалість, днів (≥ 2)
	Price       float64  // ціна за учасника
	Currency    string   // EUR | UAH | USD | PLN
	Max         int      // учасників у групі
	Theme       string   // ключ у demoThemes
	Categories  []string // лише 9 «Видів турів»: pokhody-velo-sport, kamino-palomnytski, divochi-yoha, rizdvyani-novorichni, dytyachi, ekskursiini, retryty-wellness, hastronomichni, fototury
	Summary     string   // короткий опис
	Highlights  []string // заголовки днів програми між приїздом і відʼїздом (циклічно)
	Scenario    string   // див. константи sc*
	FirstInDays int      // через скільки днів від сьогодні перший заїзд
	EveryDays   int      // крок між разовими заїздами (для scPublished і подібних)
	Departures  int      // скільки заїздів створити
}

var demoTourSpecs = []demoTourSpec{
	// --- «Карпатський Шлях»: гори, трекінг, зима ------------------------------------------
	{Org: "carpathian", Title: "Чорногірський хребет: 4 дні в наметах", Country: "ua", CountryName: "Україна", Destination: "Карпати, Чорногора", StartCity: "Івано-Франківськ", Days: 4, Price: 6900, Currency: "UAH", Max: 14, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Класичний маршрут хребтом Чорногора з ночівлями в наметах, сходженням на Говерлу і Піп Іван.", Highlights: []string{"Сходження на Говерлу", "Перехід до озера Несамовите", "Піп Іван і обсерваторія «Білий слон»"}, Scenario: scPublished, FirstInDays: 12, EveryDays: 14, Departures: 4},
	{Org: "carpathian", Title: "Свидовець: озера і полонини", Country: "ua", CountryName: "Україна", Destination: "Карпати, Свидовець", StartCity: "Львів", Days: 3, Price: 5200, Currency: "UAH", Max: 12, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Легкий трекінг для новачків: озеро Апшинець, полонина Драгобрат і нічліг у колибі.", Highlights: []string{"Озеро Апшинець", "Полонина Драгобрат"}, Scenario: scWeekly, FirstInDays: 5, Departures: 8},
	{Org: "carpathian", Title: "Новий рік у Карпатах: гуцульська колиба", Country: "ua", CountryName: "Україна", Destination: "Верховина", StartCity: "Львів", Days: 5, Price: 11800, Currency: "UAH", Max: 20, Theme: "winter", Categories: []string{"rizdvyani-novorichni", "dytyachi"}, Summary: "Зустріч Нового року в гуцульській садибі: колядки, бограч, сани і прогулянки засніженими полонинами.", Highlights: []string{"Святкова вечеря й колядки", "Катання на санях", "Майстер-клас писанкарства"}, Scenario: scFewSeats, FirstInDays: 30, EveryDays: 7, Departures: 2},
	{Org: "carpathian", Title: "Різдво на Гуцульщині", Country: "ua", CountryName: "Україна", Destination: "Косів, Криворівня", StartCity: "Івано-Франківськ", Days: 3, Price: 7400, Currency: "UAH", Max: 18, Theme: "winter", Categories: []string{"rizdvyani-novorichni", "ekskursiini"}, Summary: "Різдвяні традиції Гуцульщини: Свята вечеря, вертеп і храми Криворівні.", Highlights: []string{"Свята вечеря в родині", "Вертеп і колядники"}, Scenario: scFull, FirstInDays: 37, EveryDays: 7, Departures: 2},
	{Org: "carpathian", Title: "Сноуборд-кемп у Буковелі", Country: "ua", CountryName: "Україна", Destination: "Буковель", StartCity: "Київ", Days: 6, Price: 15500, Currency: "UAH", Max: 10, Theme: "winter", Categories: []string{"pokhody-velo-sport"}, Summary: "Тиждень з інструктором: від першого спуску до впевненого карвінгу.", Highlights: []string{"Заняття з інструктором", "Фрірайд-день", "Відеоаналіз техніки"}, Scenario: scMonthly, FirstInDays: 20, Departures: 4},
	{Org: "carpathian", Title: "Татри: Словаччина і Польща за 5 днів", Country: "sk", CountryName: "Словаччина", Destination: "Високі Татри", StartCity: "Ужгород", EndCity: "Закопане", Days: 5, Price: 420, Currency: "EUR", Max: 12, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Штрбське Плесо, Попрадське озеро і перехід до Морського Ока.", Highlights: []string{"Штрбське Плесо", "Попрадське озеро", "Морське Око"}, Scenario: scPendingDates, FirstInDays: 25, EveryDays: 21, Departures: 2},
	{Org: "carpathian", Title: "Румунські Фегераші: хребет і Трансфегераш", Country: "ro", CountryName: "Румунія", Destination: "Фегераш", StartCity: "Чернівці", Days: 6, Price: 480, Currency: "EUR", Max: 10, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Найвищі гори Румунії: Молдовяну, озеро Балеа і серпантин Трансфегераш.", Highlights: []string{"Озеро Балеа", "Вершина Молдовяну", "Замок Бран"}, Scenario: scNoDates, FirstInDays: -40, EveryDays: 14, Departures: 2},
	{Org: "carpathian", Title: "Чорногорія: каньйони і Дурмітор", Country: "me", CountryName: "Чорногорія", Destination: "Дурмітор", StartCity: "Подгориця", Days: 7, Price: 690, Currency: "EUR", Max: 12, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Каньйон Тари, Чорне озеро, рафтинг і ночівля на висоті 1500 м.", Highlights: []string{"Рафтинг по Тарі", "Чорне озеро", "Вершина Бобов Кук"}, Scenario: scPendingChanges, FirstInDays: 60, EveryDays: 14, Departures: 3},
	{Org: "carpathian", Title: "Сімейні вихідні в Карпатах", Country: "ua", CountryName: "Україна", Destination: "Сколівські Бескиди", StartCity: "Львів", Days: 2, Price: 3900, Currency: "UAH", Max: 20, Theme: "family", Categories: []string{"dytyachi"}, Summary: "Легкі прогулянки, водоспад Гук, екоферма і вечір біля ватри для батьків з дітьми.", Highlights: []string{"Водоспад Гук і екоферма"}, Scenario: scWeekly, FirstInDays: 3, Departures: 10},
	{Org: "carpathian", Title: "Ісландія: льодовики і північне сяйво", Country: "is", CountryName: "Ісландія", Destination: "Південне узбережжя", StartCity: "Рейк'явік", Days: 8, Price: 2450, Currency: "EUR", Max: 8, Theme: "photo", Categories: []string{"fototury"}, Summary: "Водоспади, чорні пляжі, льодовикова лагуна і полювання на північне сяйво з фотографом.", Highlights: []string{"Золоте кільце", "Водоспади Сельяландсфосс і Скоугафосс", "Льодовикова лагуна", "Нічна зйомка сяйва"}, Scenario: scPendingNew, FirstInDays: 75, EveryDays: 30, Departures: 2},

	// --- «Море і Сонце Тревел»: море, круїзи, автобусні ----------------------------------
	{Org: "sea", Title: "Кабо-Верде: острови Сал і Санту-Антан", Country: "cv", CountryName: "Кабо-Верде", Destination: "Сал, Санту-Антан", StartCity: "Сал", EndCity: "Сал", Days: 9, Price: 1690, Currency: "EUR", Max: 12, Theme: "sea", Categories: []string{"ekskursiini", "pokhody-velo-sport"}, Summary: "Трекінг вулканічними стежками Санту-Антана і відпочинок на пляжах Салу.", Highlights: []string{"Солоне озеро Педра-де-Луме", "Перехід Кова — Паул", "Пляж Санта-Марія", "Рибальські села"}, Scenario: scPublished, FirstInDays: 45, EveryDays: 28, Departures: 3},
	{Org: "sea", Title: "Хорватія: острови на яхті", Country: "hr", CountryName: "Хорватія", Destination: "Далмація", StartCity: "Спліт", Days: 7, Price: 1150, Currency: "EUR", Max: 8, Theme: "cruise", Categories: []string{"ekskursiini"}, Summary: "Тиждень на вітрильній яхті: Хвар, Віс, Блакитна печера і купання в бухтах.", Highlights: []string{"Острів Хвар", "Блакитна печера", "Острів Віс", "Корчула"}, Scenario: scMonthly, FirstInDays: 150, Departures: 4},
	{Org: "sea", Title: "Албанська Рив'єра автобусом", Country: "al", CountryName: "Албанія", Destination: "Ксаміль, Саранда", StartCity: "Київ", Days: 10, Price: 520, Currency: "EUR", Max: 45, Theme: "bus", Categories: []string{"ekskursiini", "dytyachi"}, Summary: "Автобусний тур із Києва до Іонічного моря з ночівлями в дорозі та 6 днями на морі.", Highlights: []string{"Переїзд через Угорщину і Сербію", "Ксаміль", "Бутрінт", "Блакитне Око"}, Scenario: scPublished, FirstInDays: 160, EveryDays: 10, Departures: 5},
	{Org: "sea", Title: "Болгарія: Созопіль і Несебр", Country: "bg", CountryName: "Болгарія", Destination: "Чорноморське узбережжя", StartCity: "Одеса", Days: 8, Price: 9800, Currency: "UAH", Max: 50, Theme: "bus", Categories: []string{"ekskursiini", "dytyachi"}, Summary: "Сімейний відпочинок на морі з автобусом з Одеси та екскурсіями старими містами.", Highlights: []string{"Старий Несебр", "Созопіль", "Бургаські озера"}, Scenario: scFull, FirstInDays: 170, EveryDays: 8, Departures: 4},
	{Org: "sea", Title: "Грецькі острови: Санторіні і Мілос", Country: "gr", CountryName: "Греція", Destination: "Кіклади", StartCity: "Афіни", Days: 8, Price: 1390, Currency: "EUR", Max: 14, Theme: "sea", Categories: []string{"ekskursiini", "fototury"}, Summary: "Захід сонця в Ії, пляжі Мілоса і морська прогулянка до Клефтіко.", Highlights: []string{"Ія і кальдера", "Пляж Сараківіко", "Морська прогулянка до Клефтіко"}, Scenario: scPendingDates, FirstInDays: 180, EveryDays: 14, Departures: 2},
	{Org: "sea", Title: "Норвезькі фʼорди: круїз і стежки", Country: "no", CountryName: "Норвегія", Destination: "Гейрангер, Берген", StartCity: "Берген", EndCity: "Олесунн", Days: 7, Price: 1980, Currency: "EUR", Max: 16, Theme: "cruise", Categories: []string{"ekskursiini", "fototury"}, Summary: "Круїз фʼордами, Мова Троля і прогулянки Бергеном.", Highlights: []string{"Гейрангерфʼорд", "Стежка Тролльстіген", "Брюгген у Бергені"}, Scenario: scRejectedChange, FirstInDays: 200, EveryDays: 21, Departures: 2},
	{Org: "sea", Title: "Єгипет: Червоне море і пустеля", Country: "eg", CountryName: "Єгипет", Destination: "Хургада, Луксор", StartCity: "Хургада", Days: 8, Price: 890, Currency: "USD", Max: 20, Theme: "sea", Categories: []string{"ekskursiini"}, Summary: "Снорклінг на рифах і день у Луксорі: Карнак і Долина Царів.", Highlights: []string{"Снорклінг на рифах", "Луксор і Карнак", "Джип-сафарі в пустелі"}, Scenario: scWeekly, FirstInDays: 14, Departures: 6},
	{Org: "sea", Title: "Туреччина: Лікійська стежка", Country: "turkey", CountryName: "Туреччина", Destination: "Лікія", StartCity: "Анталія", Days: 7, Price: 640, Currency: "EUR", Max: 12, Theme: "mountains", Categories: []string{"pokhody-velo-sport"}, Summary: "Найкрасивіші ділянки Лікійської стежки з купанням у бухтах щодня.", Highlights: []string{"Фаселіс", "Олімпос і Химера", "Бухта Аджісу"}, Scenario: scPendingNew, FirstInDays: 120, EveryDays: 14, Departures: 2},
	{Org: "sea", Title: "Морська подорож для старшого віку: Адріатика", Country: "me", CountryName: "Чорногорія", Destination: "Будва, Котор", StartCity: "Тиват", Days: 9, Price: 990, Currency: "EUR", Max: 25, Theme: "wellness", Categories: []string{"retryty-wellness"}, Summary: "Неспішний відпочинок: готель біля моря, лікувальні процедури і легкі екскурсії.", Highlights: []string{"Старе місто Котор", "Острів Святого Стефана", "Морська прогулянка Бокою"}, Scenario: scDraft, FirstInDays: 210, EveryDays: 14, Departures: 2},

	// --- Олена Мирна: йога, ретрити, жіночі -----------------------------------------------
	{Org: "yoga", Title: "Жіночий йога-ретрит на Новий рік у Португалії", Country: "pt", CountryName: "Португалія", Destination: "Алгарве", StartCity: "Фару", Days: 6, Price: 1100, Currency: "EUR", Max: 12, Theme: "yoga", Categories: []string{"divochi-yoha", "retryty-wellness", "rizdvyani-novorichni"}, Summary: "Зустріч Нового року в колі жінок: йога двічі на день, океан і практики намірів.", Highlights: []string{"Ранкова практика на березі океану", "Новорічне коло намірів", "Скелі Понта-да-Пієдаде", "День тиші"}, Scenario: scPublished, FirstInDays: 28, EveryDays: 365, Departures: 1},
	{Org: "yoga", Title: "Ретрит тиші в Карпатах", Country: "ua", CountryName: "Україна", Destination: "Яремче", StartCity: "Івано-Франківськ", Days: 4, Price: 8900, Currency: "UAH", Max: 14, Theme: "yoga", Categories: []string{"divochi-yoha", "retryty-wellness"}, Summary: "Чотири дні без поспіху: медитація, хатха-йога, прогулянки лісом і чани.", Highlights: []string{"Медитація на світанку", "Чани і трав'яний чай", "Практика тиші"}, Scenario: scMonthly, FirstInDays: 18, Departures: 6},
	{Org: "yoga", Title: "Жіноча експедиція в Марокко", Country: "ma", CountryName: "Марокко", Destination: "Марракеш, Сахара", StartCity: "Марракеш", Days: 8, Price: 1450, Currency: "EUR", Max: 10, Theme: "culture", Categories: []string{"ekskursiini", "divochi-yoha", "fototury"}, Summary: "Марракеш, Атлас і ніч у таборі в Сахарі — у жіночій групі з авторкою туру.", Highlights: []string{"Медина Марракеша", "Долина Дадес", "Ніч у пустелі", "Хамам і аргановий кооператив"}, Scenario: scFewSeats, FirstInDays: 55, EveryDays: 30, Departures: 3},
	{Org: "yoga", Title: "Йога і серфінг на Мадейрі", Country: "pt", CountryName: "Португалія", Destination: "Мадейра", StartCity: "Фуншал", Days: 7, Price: 1250, Currency: "EUR", Max: 12, Theme: "yoga", Categories: []string{"divochi-yoha", "retryty-wellness", "pokhody-velo-sport"}, Summary: "Ранкова йога, уроки серфінгу і левади Мадейри.", Highlights: []string{"Урок серфінгу", "Левада 25 джерел", "Пік Руйву на світанку"}, Scenario: scPendingChanges, FirstInDays: 90, EveryDays: 30, Departures: 2},
	{Org: "yoga", Title: "Детокс-ретрит у Грузії", Country: "georgia", CountryName: "Грузія", Destination: "Кахетія", StartCity: "Тбілісі", Days: 5, Price: 780, Currency: "EUR", Max: 12, Theme: "wellness", Categories: []string{"retryty-wellness", "divochi-yoha"}, Summary: "Сірчані лазні, йога у виноградниках і рослинне меню.", Highlights: []string{"Сірчані лазні Тбілісі", "Йога у виноградниках", "Монастир Бодбе"}, Scenario: scRejected, FirstInDays: 100, EveryDays: 30, Departures: 2},
	{Org: "yoga", Title: "Ретрит для мам з дітьми біля моря", Country: "bg", CountryName: "Болгарія", Destination: "Созопіль", StartCity: "Бургас", Days: 6, Price: 690, Currency: "EUR", Max: 16, Theme: "family", Categories: []string{"dytyachi", "divochi-yoha", "retryty-wellness"}, Summary: "Поки діти з аніматорами — мами на йозі; вечорами спільні ігри на пляжі.", Highlights: []string{"Дитячий клуб і йога для мам", "Пляжний день", "Вечір творчості"}, Scenario: scDraftNoDates, FirstInDays: 0, Departures: 0},

	// --- «Смаки Європи»: гастрономія, культура, фото -------------------------------------
	{Org: "food", Title: "Тоскана: вино, сир і трюфелі", Country: "italy", CountryName: "Італія", Destination: "Тоскана", StartCity: "Флоренція", Days: 6, Price: 1490, Currency: "EUR", Max: 12, Theme: "food", Categories: []string{"hastronomichni", "ekskursiini"}, Summary: "Дегустації в К'янті, полювання на трюфелі і кулінарний клас у фермерському будинку.", Highlights: []string{"Винарні К'янті", "Полювання на трюфелі", "Сієна і Сан-Джиміньяно", "Кулінарний клас"}, Scenario: scPublished, FirstInDays: 40, EveryDays: 21, Departures: 4},
	{Org: "food", Title: "Гастрономічна Грузія: від Тбілісі до Кахетії", Country: "georgia", CountryName: "Грузія", Destination: "Тбілісі, Кахетія", StartCity: "Тбілісі", Days: 5, Price: 690, Currency: "EUR", Max: 14, Theme: "food", Categories: []string{"hastronomichni", "ekskursiini"}, Summary: "Хачапурі, хінкалі, квеврі і грузинське застілля з тамадою.", Highlights: []string{"Майстер-клас хінкалі", "Винний погріб із квеврі", "Сігнагі"}, Scenario: scWeekly, FirstInDays: 9, Departures: 8},
	{Org: "food", Title: "Країна Басків: пінчос і океан", Country: "spain", CountryName: "Іспанія", Destination: "Сан-Себастьян, Більбао", StartCity: "Більбао", Days: 5, Price: 1190, Currency: "EUR", Max: 10, Theme: "food", Categories: []string{"hastronomichni", "ekskursiini"}, Summary: "Пінчос-тур Сан-Себастьяном, сидровня і музей Гуггенгайма.", Highlights: []string{"Пінчос-бари старого міста", "Сидровня", "Гуггенгайм"}, Scenario: scFull, FirstInDays: 35, EveryDays: 28, Departures: 3},
	{Org: "food", Title: "Різдвяні ярмарки Відня і Праги", Country: "at", CountryName: "Австрія", Destination: "Відень, Прага", StartCity: "Львів", EndCity: "Прага", Days: 4, Price: 390, Currency: "EUR", Max: 48, Theme: "bus", Categories: []string{"ekskursiini", "rizdvyani-novorichni"}, Summary: "Автобусний тур ярмарками: глінтвейн, пряники і різдвяні вогні столиць.", Highlights: []string{"Ярмарок біля Ратуші", "Празький Град", "Староміська площа"}, Scenario: scWeekly, FirstInDays: 4, Departures: 4},
	{Org: "food", Title: "Прованс у сезон лаванди", Country: "fr", CountryName: "Франція", Destination: "Прованс", StartCity: "Марсель", Days: 6, Price: 1350, Currency: "EUR", Max: 12, Theme: "photo", Categories: []string{"fototury", "ekskursiini", "hastronomichni"}, Summary: "Лавандові поля Валансоля, ринки Провансу і фотопрогулянки на світанку.", Highlights: []string{"Плато Валансоль", "Абатство Сенанк", "Руссільйон", "Ринок в Л'Іль-сюр-ла-Сорг"}, Scenario: scPendingNew, FirstInDays: 200, EveryDays: 7, Departures: 2},
	{Org: "food", Title: "Пивна Чехія: від Пльзеня до Чеського Крумлова", Country: "czechia", CountryName: "Чехія", Destination: "Богемія", StartCity: "Прага", Days: 4, Price: 560, Currency: "EUR", Max: 20, Theme: "food", Categories: []string{"hastronomichni", "ekskursiini"}, Summary: "Пивоварні Пльзеня, Будейовиці і казковий Чеський Крумлов.", Highlights: []string{"Пивоварня у Пльзені", "Чеське Будейовиці", "Чеський Крумлов"}, Scenario: scNoDates, FirstInDays: -20, EveryDays: 7, Departures: 2},
	{Org: "food", Title: "Сицилія: вулкан, море і канолі", Country: "italy", CountryName: "Італія", Destination: "Сицилія", StartCity: "Катанія", Days: 7, Price: 1290, Currency: "EUR", Max: 14, Theme: "food", Categories: []string{"hastronomichni", "pokhody-velo-sport"}, Summary: "Сходження на Етну, Таорміна, рибний ринок Катанії і уроки сицилійської кухні.", Highlights: []string{"Сходження на Етну", "Таорміна", "Сиракузи і Ортіджія", "Урок приготування канолі"}, Scenario: scDraft, FirstInDays: 95, EveryDays: 14, Departures: 2},
	{Org: "food", Title: "Краків і Закопане на вихідні", Country: "pl", CountryName: "Польща", Destination: "Малопольща", StartCity: "Львів", Days: 3, Price: 4200, Currency: "UAH", Max: 45, Theme: "bus", Categories: []string{"ekskursiini"}, Summary: "Старий Краків, соляна копальня Величка і канатка на Губалівку.", Highlights: []string{"Соляна копальня Величка", "Закопане і Губалівка"}, Scenario: scMonthly, FirstInDays: 11, Departures: 5},
	{Org: "food", Title: "Фототур Португалією: Лісабон і Порту", Country: "pt", CountryName: "Португалія", Destination: "Лісабон, Порту, Сінтра", StartCity: "Лісабон", EndCity: "Порту", Days: 7, Price: 1180, Currency: "EUR", Max: 10, Theme: "photo", Categories: []string{"fototury", "ekskursiini"}, Summary: "Вулиці Алфами, палаци Сінтри і долина Дору з фотографом-наставником.", Highlights: []string{"Алфама на світанку", "Палац Пена", "Рібейра в Порту", "Долина Дору"}, Scenario: scPublished, FirstInDays: 65, EveryDays: 30, Departures: 3},

	// --- Гід-організатор (guide1, якщо є) і ще кілька в інших організаторів ---------------
	{Org: "guide", Title: "Авторський тур Римом і Неаполем", Country: "italy", CountryName: "Італія", Destination: "Рим, Неаполь, Помпеї", StartCity: "Рим", EndCity: "Неаполь", Days: 5, Price: 890, Currency: "EUR", Max: 15, Theme: "culture", Categories: []string{"ekskursiini", "hastronomichni"}, Summary: "Від Колізею до Помпеїв з гідом, який живе в Італії 12 років.", Highlights: []string{"Колізей і Форум", "Ватикан", "Неаполь і піца", "Помпеї"}, Scenario: scPublished, FirstInDays: 22, EveryDays: 14, Departures: 4},
	{Org: "guide", Title: "Молодіжний тур Барселоною і Монсерратом", Country: "spain", CountryName: "Іспанія", Destination: "Каталонія", StartCity: "Барселона", Days: 4, Price: 540, Currency: "EUR", Max: 20, Theme: "culture", Categories: []string{"ekskursiini"}, Summary: "Гауді, пляжі Барселонети і схід сонця на Монсерраті.", Highlights: []string{"Саграда Фамілія і парк Гуель", "Монсерат", "Пляжний день"}, Scenario: scPublished, FirstInDays: 30, EveryDays: 14, Departures: 3},
	{Org: "sea", Title: "Дитячий табір на морі в Польщі", Country: "pl", CountryName: "Польща", Destination: "Балтійське узбережжя", StartCity: "Варшава", Days: 10, Price: 2600, Currency: "PLN", Max: 30, Theme: "family", Categories: []string{"dytyachi", "ekskursiini"}, Summary: "Табір для дітей 8–14 років з україномовними вожатими: море, спорт і творчість.", Highlights: []string{"Спортивні ігри на пляжі", "Екскурсія до Гданська", "Квест і вечір талантів"}, Scenario: scPublished, FirstInDays: 190, EveryDays: 10, Departures: 3},
	{Org: "carpathian", Title: "Еко-тур Поліссям: болота і зубри", Country: "ua", CountryName: "Україна", Destination: "Рівненське Полісся", StartCity: "Рівне", Days: 3, Price: 4800, Currency: "UAH", Max: 12, Theme: "eco", Categories: []string{"pokhody-velo-sport", "fototury", "dytyachi"}, Summary: "Рівненський заповідник, кладки над болотами і спостереження за птахами.", Highlights: []string{"Кладки Сира Погоня", "Спостереження за птахами"}, Scenario: scPublished, FirstInDays: 16, EveryDays: 21, Departures: 3},
	{Org: "carpathian", Title: "Австрійські Альпи: озера Зальцкаммергуту", Country: "at", CountryName: "Австрія", Destination: "Зальцкаммергут", StartCity: "Зальцбург", Days: 5, Price: 760, Currency: "EUR", Max: 12, Theme: "mountains", Categories: []string{"pokhody-velo-sport", "fototury"}, Summary: "Гальштат, Дахштайн і прогулянки навколо гірських озер з купанням.", Highlights: []string{"Гальштат", "Льодові печери Дахштайну", "Озеро Вольфгангзе"}, Scenario: scPublished, FirstInDays: 140, EveryDays: 14, Departures: 3},
	// --- Нові види турів: Каміно, паломницькі, вело -------------------------------------------
	{Org: "guide", Title: "Каміно де Сантьяго: Португальський шлях", Country: "spain", CountryName: "Іспанія", Destination: "Галісія", StartCity: "Туй", EndCity: "Сантьяго-де-Компостела", Days: 8, Price: 980, Currency: "EUR", Max: 14, Theme: "camino", Categories: []string{"kamino-palomnytski", "pokhody-velo-sport"}, Summary: "Останні 120 км Португальського шляху з отриманням Компостели: щодня 15–22 км, затишні альберге і групова підтримка.", Highlights: []string{"Туй — Порріньо", "Порріньо — Редондела", "Редондела — Понтеведра", "Понтеведра — Калдас-де-Рейс", "Калдас — Падрон", "Падрон — Сантьяго"}, Scenario: scPublished, FirstInDays: 50, EveryDays: 21, Departures: 3},
	{Org: "yoga", Title: "Паломницька поїздка: Рим і Ассізі", Country: "italy", CountryName: "Італія", Destination: "Лаціо, Умбрія", StartCity: "Рим", EndCity: "Рим", Days: 5, Price: 790, Currency: "EUR", Max: 20, Theme: "camino", Categories: []string{"kamino-palomnytski", "ekskursiini"}, Summary: "Базиліки Рима, Ватикан, Ассізі святого Франциска і тиха молитва в обителях Умбрії.", Highlights: []string{"Ватикан і базиліка святого Петра", "Ассізі", "Обитель Ла Верна"}, Scenario: scMonthly, FirstInDays: 33, Departures: 3},
	{Org: "carpathian", Title: "Велотур Дунаєм: Пассау — Відень", Country: "at", CountryName: "Австрія", Destination: "Долина Дунаю, Вахау", StartCity: "Пассау", EndCity: "Відень", Days: 6, Price: 890, Currency: "EUR", Max: 14, Theme: "bike", Categories: []string{"pokhody-velo-sport"}, Summary: "Найпопулярніший велошлях Європи: 330 км рівною дорогою вздовж Дунаю, абатство Мельк і виноградники Вахау.", Highlights: []string{"Пассау — Шлеген", "Шлеген — Лінц", "Лінц — Грайн", "Грайн — Мельк (Вахау)"}, Scenario: scPublished, FirstInDays: 165, EveryDays: 14, Departures: 4},
	{Org: "food", Title: "Святковий Будапешт і термальні купальні", Country: "hu", CountryName: "Угорщина", Destination: "Будапешт", StartCity: "Ужгород", Days: 3, Price: 260, Currency: "EUR", Max: 45, Theme: "wellness", Categories: []string{"retryty-wellness", "ekskursiini"}, Summary: "Купальні Сечені, вечірній Дунай і різдвяний ярмарок на площі Вереш-марті.", Highlights: []string{"Купальні Сечені", "Вечірній круїз Дунаєм"}, Scenario: scPublished, FirstInDays: 8, EveryDays: 7, Departures: 4},
}

// demoTheme — тексти, спільні для турів однієї теми.
type demoTheme struct {
	Accommodation string
	Meals         string
	Transfer      string
	Documents     string
	Difficulty    string
	AgeInfo       string
	Includes      []string
	Excludes      []string
	Packing       []string
	PriceNotes    string
	BookingTerms  string // умови бронювання та оплати (порожньо — demoBookingTerms)
}

// demoGalleryPool — фото для демо (статичні зображення сайту з apps/web/public/images/home).
// Це не реальні локації турів: замініть на свої фото в кабінеті організатора.
var demoGalleryPool = []string{
	"/images/home/about.jpg",
	"/images/home/hero-svit.jpg",
	"/images/home/excursions.jpg",
	"/images/home/journal.jpg",
	"/images/home/search.jpg",
}

const demoBookingTerms = "Бронювання — після заявки на сайті та підтвердження організатором. Передоплата 30% протягом 3 днів після підтвердження, решта — не пізніше ніж за 14 днів до старту. Оплата банківським переказом або карткою організатору напряму. Скасування за 21+ день — повернення передоплати; пізніше — передоплата переноситься на інший заїзд."

var demoThemes = map[string]demoTheme{
	"camino": {
		Accommodation: "Альберге та невеликі пансіони на маршруті; кімнати на 2–6 осіб.",
		Meals:         "Сніданки включено; «меню пілігрима» в кафе на маршруті за власний рахунок.",
		Transfer:      "Збір у місті старту; з міста закінчення — трансфер до аеропорту за запитом.",
		Documents:     "Біометричний паспорт, страхування, креденціал пілігрима (видаємо).",
		Difficulty:    "Середня: 15–22 км на день рівнинними стежками.",
		AgeInfo:       "Від 14 років.",
		Includes:      []string{"Проживання", "Сніданки", "Перевезення багажу між ночівлями", "Креденціал пілігрима", "Супровід керівника групи"},
		Excludes:      []string{"Авіаквитки", "Обіди та вечері", "Страхування", "Пожертви та свічки"},
		Packing:       []string{"Розношене трекінгове взуття", "Рюкзак 25–30 л", "Дощовик", "Пластирі від мозолів", "Мушля пілігрима"},
		PriceNotes:    "Одномісне розміщення — +25%.",
	},
	"bike": {
		Accommodation: "Готелі 3* і гастхофи біля велошляху.",
		Meals:         "Сніданки включено.",
		Transfer:      "Збір у місті старту; повернення з міста закінчення потягом за власний рахунок.",
		Documents:     "Біометричний паспорт, страхування з покриттям велосипедних поїздок.",
		Difficulty:    "Легка-середня: 50–70 км на день без значних підйомів.",
		AgeInfo:       "Від 12 років.",
		Includes:      []string{"Оренда велосипеда і шолома", "Проживання", "Сніданки", "Перевезення багажу", "Супровідний автомобіль"},
		Excludes:      []string{"Дорога до міста старту", "Обіди й вечері", "Електровелосипед (+120 €)", "Страхування"},
		Packing:       []string{"Велошорти", "Рукавички", "Вітрівка", "Сонцезахисні окуляри", "Пляшка для води"},
		PriceNotes:    "Електровелосипед — за попереднім замовленням.",
	},
	"mountains": {
		Accommodation: "Гірські притулки та намети (намети видаємо). Одна ніч — у гостьовому будинку з душем.",
		Meals:         "Сніданки й вечері готуємо разом на газових пальниках; обіди — перекуси на маршруті.",
		Transfer:      "Збір на вокзалі міста старту, далі груповий трансфер до початку маршруту і назад.",
		Documents:     "Паспорт або ID-картка; для закордонних маршрутів — біометричний паспорт і медичне страхування з покриттям активного відпочинку.",
		Difficulty:    "Середня: 12–18 км на день, набір висоти до 900 м.",
		AgeInfo:       "Від 14 років; до 18 — з дорослими.",
		Includes:      []string{"Супровід сертифікованого гіда", "Групове спорядження: намети, пальники, посуд", "Трансфер від міста старту", "Харчування на маршруті", "Аптечка й рація"},
		Excludes:      []string{"Дорога до міста старту", "Особисте спорядження", "Страхування", "Вхідні квитки до нацпарків"},
		Packing:       []string{"Трекінгові черевики", "Рюкзак 50–70 л", "Спальник до 0 °C", "Килимок", "Дощовик", "Налобний ліхтарик", "Трекінгові палиці"},
		PriceNotes:    "Передоплата 30% для бронювання місця, решта — за 14 днів до старту. Прокат спорядження — за запитом.",
	},
	"winter": {
		Accommodation: "Гуцульська садиба: номери на 2–4 особи з окремими санвузлами.",
		Meals:         "Триразове харчування, святкова вечеря з традиційними стравами.",
		Transfer:      "Трансфер мікроавтобусом від залізничного вокзалу.",
		Documents:     "Паспорт або ID-картка.",
		Difficulty:    "Легка: прогулянки до 6 км.",
		AgeInfo:       "Без обмежень; дітям до 6 років — знижка 50%.",
		Includes:      []string{"Проживання", "Харчування", "Святкова програма", "Катання на санях", "Трансфер"},
		Excludes:      []string{"Дорога до міста старту", "Ски-паси й прокат", "Алкоголь"},
		Packing:       []string{"Теплий одяг шарами", "Термобілизна", "Зимове взуття", "Шапка й рукавиці", "Святковий одяг"},
		PriceNotes:    "Ціна за особу при поселенні вдвох. Одномісне розміщення — +30%.",
	},
	"sea": {
		Accommodation: "Готелі 3* біля моря та гостьові будинки; двомісні номери.",
		Meals:         "Сніданки включено; обіди й вечері — у місцевих ресторанах за власний рахунок.",
		Transfer:      "Зустріч в аеропорту, групові трансфери між локаціями.",
		Documents:     "Біометричний паспорт, медичне страхування; для деяких країн — віза або електронний дозвіл (перевіряйте умови для свого громадянства).",
		Difficulty:    "Легка або середня: прогулянки до 10 км.",
		AgeInfo:       "Від 12 років.",
		Includes:      []string{"Проживання", "Сніданки", "Трансфери за програмою", "Супровід україномовного гіда", "Морська прогулянка"},
		Excludes:      []string{"Авіаквитки", "Страхування", "Туристичний податок", "Обіди та вечері"},
		Packing:       []string{"Купальник", "Сонцезахисний крем SPF 50", "Капелюх", "Зручні сандалі", "Маска для снорклінгу"},
		PriceNotes:    "Передоплата 40%. Авіаквитки допомагаємо підібрати, але купуєте ви.",
	},
	"cruise": {
		Accommodation: "Каюти на 2 особи; спільні душові на борту.",
		Meals:         "Сніданки й обіди на борту, вечері — у портах.",
		Transfer:      "Збір у марині міста старту.",
		Documents:     "Біометричний паспорт, страхування.",
		Difficulty:    "Легка; морська хвороба можлива — візьміть засоби.",
		AgeInfo:       "Від 10 років.",
		Includes:      []string{"Каюта", "Шкіпер і пальне", "Сніданки й обіди", "Спорядження для снорклінгу"},
		Excludes:      []string{"Портові збори", "Вечері", "Дорога до марини"},
		Packing:       []string{"Мʼяка сумка замість валізи", "Вітрівка", "Окуляри від сонця", "Засоби від заколисування"},
		PriceNotes:    "Ціна за місце в каюті. Каюта для двох — знижка 5%.",
	},
	"bus": {
		Accommodation: "Готелі 3* з ночівлями дорогою; на місці — апартаменти або готель біля центру.",
		Meals:         "Сніданки в готелях; решта — за власний рахунок.",
		Transfer:      "Комфортабельний автобус з кондиціонером і USB-зарядками, виїзд з міста старту.",
		Documents:     "Біометричний паспорт; для виїзду чоловіків — документи відповідно до чинних правил перетину кордону.",
		Difficulty:    "Легка.",
		AgeInfo:       "Без обмежень; діти до 12 років — знижка 10%.",
		Includes:      []string{"Проїзд автобусом", "Ночівлі за програмою", "Сніданки", "Супровід керівника групи", "Оглядові екскурсії"},
		Excludes:      []string{"Вхідні квитки", "Страхування", "Факультативні екскурсії"},
		Packing:       []string{"Подушка для подорожей", "Зручний одяг для дороги", "Павербанк", "Готівка в євро"},
		PriceNotes:    "Місця в автобусі — за черговістю оплати.",
	},
	"yoga": {
		Accommodation: "Ретрит-центр або вілла; кімнати на 2–3 особи, можливе одномісне розміщення.",
		Meals:         "Вегетаріанське триразове харчування, детокс-напої.",
		Transfer:      "Груповий трансфер з аеропорту / вокзалу в день заїзду та відʼїзду.",
		Documents:     "Паспорт; для закордонних ретритів — страхування.",
		Difficulty:    "Підходить для будь-якого рівня підготовки.",
		AgeInfo:       "18+.",
		Includes:      []string{"Проживання", "Харчування", "Дві практики щодня", "Медитації та лекції", "Трансфер"},
		Excludes:      []string{"Дорога до місця", "Масаж і SPA", "Страхування"},
		Packing:       []string{"Килимок для йоги (або на місці)", "Зручний одяг", "Щоденник", "Багаторазова пляшка"},
		PriceNotes:    "Ранній запис за 60 днів — знижка 10%.",
	},
	"wellness": {
		Accommodation: "Готель з басейном і SPA; двомісні номери.",
		Meals:         "Напівпансіон, дієтичне меню за запитом.",
		Transfer:      "Трансфер з аеропорту і на екскурсії.",
		Documents:     "Паспорт, страхування; довідка від лікаря для процедур — за потреби.",
		Difficulty:    "Легка.",
		AgeInfo:       "Без обмежень.",
		Includes:      []string{"Проживання", "Напівпансіон", "Доступ до SPA", "Екскурсії за програмою"},
		Excludes:      []string{"Лікувальні процедури понад програму", "Страхування", "Дорога"},
		Packing:       []string{"Купальник", "Тапочки для басейну", "Ліки, які приймаєте"},
		PriceNotes:    "Процедури бронюються заздалегідь.",
	},
	"food": {
		Accommodation: "Бутик-готелі та агротуризмо; двомісні номери.",
		Meals:         "Сніданки, дегустації та дві вечері-застілля включено.",
		Transfer:      "Мікроавтобус на весь маршрут.",
		Documents:     "Біометричний паспорт, страхування.",
		Difficulty:    "Легка.",
		AgeInfo:       "18+ (дегустації вина).",
		Includes:      []string{"Проживання", "Сніданки", "Дегустації за програмою", "Кулінарний майстер-клас", "Трансфери"},
		Excludes:      []string{"Авіаквитки", "Обіди", "Покупки на ринках"},
		Packing:       []string{"Зручне взуття для прогулянок", "Вільне місце у валізі для покупок"},
		PriceNotes:    "Дієтичні обмеження повідомте при бронюванні.",
	},
	"culture": {
		Accommodation: "Готелі 3–4* у центрі міст.",
		Meals:         "Сніданки; одна вечеря з місцевою кухнею.",
		Transfer:      "Переїзди між містами потягом або мікроавтобусом.",
		Documents:     "Біометричний паспорт, страхування.",
		Difficulty:    "Легка: багато пішки, до 15 км на день.",
		AgeInfo:       "Від 12 років.",
		Includes:      []string{"Проживання", "Сніданки", "Екскурсії з гідом", "Переїзди за програмою"},
		Excludes:      []string{"Вхідні квитки до музеїв", "Авіаквитки", "Страхування"},
		Packing:       []string{"Зручне взуття", "Одяг, що закриває плечі (для храмів)", "Павербанк"},
		PriceNotes:    "Квитки до музеїв бронюємо заздалегідь за ваш рахунок.",
	},
	"photo": {
		Accommodation: "Готелі та гостьові будинки біля найкращих точок зйомки.",
		Meals:         "Сніданки; решта — за власний рахунок.",
		Transfer:      "Позашляховик або мікроавтобус, підлаштовуємо розклад під світло.",
		Documents:     "Біометричний паспорт, страхування.",
		Difficulty:    "Середня: ранні підйоми і нічні зйомки.",
		AgeInfo:       "Від 16 років.",
		Includes:      []string{"Проживання", "Сніданки", "Фотонаставник", "Розбір знімків щовечора", "Трансфери"},
		Excludes:      []string{"Авіаквитки", "Обіди та вечері", "Оренда техніки"},
		Packing:       []string{"Камера й обʼєктиви", "Штатив", "Запасні акумулятори", "Теплий одяг для нічних зйомок"},
		PriceNotes:    "Підходить і для смартфонної фотографії.",
	},
	"family": {
		Accommodation: "Сімейні номери або котеджі.",
		Meals:         "Триразове харчування, дитяче меню.",
		Transfer:      "Трансфер від міста старту.",
		Documents:     "Документи дітей; для виїзду за кордон — згода другого з батьків за потреби.",
		Difficulty:    "Легка, підходить дітям від 4 років.",
		AgeInfo:       "Діти від 4 років разом з дорослими.",
		Includes:      []string{"Проживання", "Харчування", "Дитяча програма", "Трансфер", "Супровід вожатих"},
		Excludes:      []string{"Дорога до міста старту", "Страхування", "Особисті витрати"},
		Packing:       []string{"Головні убори", "Змінний одяг", "Улюблена іграшка", "Аптечка з дитячими ліками"},
		PriceNotes:    "Ціна за учасника; діти до 4 років — безкоштовно без окремого місця.",
	},
	"eco": {
		Accommodation: "Екосадиба з кімнатами на 2–4 особи.",
		Meals:         "Домашня кухня з місцевих продуктів.",
		Transfer:      "Трансфер від міста старту.",
		Documents:     "Паспорт або ID-картка.",
		Difficulty:    "Легка, до 10 км на день.",
		AgeInfo:       "Від 7 років.",
		Includes:      []string{"Проживання", "Харчування", "Супровід еколога", "Вхід до заповідника"},
		Excludes:      []string{"Дорога до міста старту", "Страхування"},
		Packing:       []string{"Гумові чоботи", "Бінокль", "Засоби від комарів"},
		PriceNotes:    "Частина вартості йде на підтримку заповідника.",
	},
}

type demoTourOrganizer struct {
	Key, Login, Email, FirstName, LastName string
	Kind, Name, About                      string
	Phone, Telegram, Viber, Website        string
}

var demoTourOrganizers = []demoTourOrganizer{
	{Key: "carpathian", Login: "tourorg1", Email: "tourorg1" + demoTourEmailDomain, FirstName: "Андрій", LastName: "Гірський",
		Kind: tour.OrganizerOrganization, Name: "Карпатський Шлях", About: "Організовуємо гірські походи з 2014 року: Карпати, Татри, Балкани. Сертифіковані гіди, власне спорядження.",
		Phone: "+380671112233", Telegram: "@karpatskyi_shlyakh", Website: "https://example.com/karpaty"},
	{Key: "sea", Login: "tourorg2", Email: "tourorg2" + demoTourEmailDomain, FirstName: "Марина", LastName: "Морська",
		Kind: tour.OrganizerOrganization, Name: "Море і Сонце Тревел", About: "Морські, круїзні та автобусні тури для українців у Європі.",
		Phone: "+48501222333", Viber: "+48501222333", Website: "https://example.com/more"},
	{Key: "yoga", Login: "tourorg3", Email: "tourorg3" + demoTourEmailDomain, FirstName: "Олена", LastName: "Мирна",
		Kind: tour.OrganizerIndividual, Name: "Олена Мирна", About: "Викладачка йоги, авторка жіночих ретритів і подорожей.",
		Telegram: "@olena_myrna_yoga"},
	{Key: "food", Login: "tourorg4", Email: "tourorg4" + demoTourEmailDomain, FirstName: "Віктор", LastName: "Смачний",
		Kind: tour.OrganizerOrganization, Name: "Смаки Європи", About: "Гастрономічні та культурні тури, різдвяні ярмарки і фототури.",
		Phone: "+420777333444", Telegram: "@smaky_evropy"},
}

// RunToursDemo створює демо-тури. reset=true — спершу видаляє попередні демо-дані.
func (s *Seeder) RunToursDemo(ctx context.Context, reset bool) error {
	if reset {
		if err := s.CleanToursDemo(ctx); err != nil {
			return err
		}
	}
	var existing int
	if err := s.DB.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tour_organizers WHERE about LIKE '%'||$1||'%'`, demoTourMarker).Scan(&existing); err != nil {
		return fmt.Errorf("таблиці турів недоступні — застосуйте міграцію 000086: %w", err)
	}
	if existing > 0 {
		return fmt.Errorf("демо-тури вже є (%d організаторів з міткою %s); використайте -tours-reset", existing, demoTourMarker)
	}

	orgIDs := map[string]int64{}
	for _, o := range demoTourOrganizers {
		if err := s.ensureUser(ctx, o.Login, o.Email, demoOrganizerPass, o.FirstName, o.LastName, []string{domain.RoleTourist}); err != nil {
			return fmt.Errorf("organizer user %s: %w", o.Login, err)
		}
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, NOW()) WHERE login = $1`, o.Login); err != nil {
			return err
		}
		id, err := s.insertDemoOrganizer(ctx, o.Login, nil, o)
		if err != nil {
			return err
		}
		orgIDs[o.Key] = id
	}

	// Гід = організатор (той самий акаунт guide1), якщо демо-гіди вже є.
	// Якщо в guide1 уже є власний (не демо) профіль організатора — не чіпаємо його.
	var guideHasOrganizer bool
	_ = s.DB.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tour_organizers o JOIN users u ON u.id = o.user_id WHERE u.login = 'guide1')`).Scan(&guideHasOrganizer)
	if g, err := s.guideIDByLogin(ctx, "guide1"); err == nil && g > 0 && !guideHasOrganizer {
		gid := g
		id, err := s.insertDemoOrganizer(ctx, "guide1", &gid, demoTourOrganizer{
			Kind: tour.OrganizerIndividual, Name: "Іван Петров — авторські тури",
			About: "Гід, який також організовує багатоденні авторські тури Італією та Іспанією.",
			Phone: "+390612345678", Telegram: "@ivan_guide",
		})
		if err != nil {
			return err
		}
		orgIDs["guide"] = id
	}

	tourists := []int64{}
	for i := 1; i <= 3; i++ {
		login := fmt.Sprintf("tourdemo%d", i)
		names := [][2]string{{"Ірина", "Мандрівна"}, {"Тарас", "Походенко"}, {"Софія", "Мрійник"}}[i-1]
		if err := s.ensureUser(ctx, login, login+demoTourEmailDomain, demoTouristPass, names[0], names[1], []string{domain.RoleTourist}); err != nil {
			return err
		}
		var id int64
		if err := s.DB.Pool.QueryRow(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, NOW()) WHERE login = $1 RETURNING id`, login).Scan(&id); err != nil {
			return err
		}
		tourists = append(tourists, id)
	}

	adminID, _ := s.Users.FirstAdminID(ctx)
	today := tour.Today(time.Now())
	created := 0
	for i, spec := range demoTourSpecs {
		orgID, ok := orgIDs[spec.Org]
		if !ok {
			// guide1 відсутній — віддаємо тур першому організатору, щоб тур усе одно був.
			orgID = orgIDs["carpathian"]
		}
		if err := s.createDemoTour(ctx, i, spec, orgID, today, tourists, adminID); err != nil {
			return fmt.Errorf("tour %q: %w", spec.Title, err)
		}
		created++
	}
	fmt.Printf("Демо-тури: створено %d турів, %d організаторів. Вхід: tourorg1..4 / %s, мандрівники tourdemo1..3 / %s\n",
		created, len(orgIDs), demoOrganizerPass, demoTouristPass)
	return nil
}

// CleanToursDemo видаляє лише демо-дані турів (за міткою і доменом e-mail).
func (s *Seeder) CleanToursDemo(ctx context.Context) error {
	tag, err := s.DB.Pool.Exec(ctx, `DELETE FROM tour_organizers WHERE about LIKE '%'||$1||'%'`, demoTourMarker)
	if err != nil {
		return err
	}
	users, err := s.DB.Pool.Exec(ctx, `DELETE FROM users WHERE email LIKE '%'||$1`, demoTourEmailDomain)
	if err != nil {
		return err
	}
	fmt.Printf("Демо-тури видалено: організаторів %d, користувачів %d (тури, заїзди і заявки — каскадно)\n", tag.RowsAffected(), users.RowsAffected())
	return nil
}

func (s *Seeder) guideIDByLogin(ctx context.Context, login string) (int64, error) {
	var id int64
	err := s.DB.Pool.QueryRow(ctx, `SELECT g.id FROM guide_profiles g JOIN users u ON u.id = g.user_id WHERE u.login = $1`, login).Scan(&id)
	return id, err
}

func (s *Seeder) insertDemoOrganizer(ctx context.Context, login string, guideID *int64, o demoTourOrganizer) (int64, error) {
	var id int64
	email := o.Email
	err := s.DB.Pool.QueryRow(ctx, `
		INSERT INTO tour_organizers (user_id, kind, name, about, phone, email, telegram, viber, website, guide_id, public_name)
		SELECT u.id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11 FROM users u WHERE u.login = $1
		ON CONFLICT (user_id) DO UPDATE SET about = EXCLUDED.about
		RETURNING id`,
		login, o.Kind, o.Name, o.About+"\n\nДемо-організатор для локального тестування ("+demoTourMarker+").",
		o.Phone, email, o.Telegram, o.Viber, o.Website, guideID, tour.PublicOrganizerName(o.Kind, "", "", o.Name)).Scan(&id)
	return id, err
}

func (s *Seeder) demoCountryID(ctx context.Context, slug, name string) (*int64, error) {
	var id int64
	err := s.DB.Pool.QueryRow(ctx, `SELECT id FROM countries WHERE slug = $1`, slug).Scan(&id)
	if err != nil {
		id, err = s.Geo.EnsureCountry(ctx, slug, name)
		if err != nil {
			return nil, err
		}
	}
	return &id, nil
}

func (s *Seeder) demoCityID(ctx context.Context, countryID *int64, name string) *int64 {
	if countryID == nil || strings.TrimSpace(name) == "" {
		return nil
	}
	var id int64
	if err := s.DB.Pool.QueryRow(ctx, `SELECT id FROM cities WHERE country_id = $1 AND lower(name) = lower($2) ORDER BY is_active DESC LIMIT 1`, *countryID, name).Scan(&id); err != nil {
		return nil
	}
	return &id
}

// demoContent будує розділи картки з теми та специфікації тура.
func demoContent(spec demoTourSpec) tour.Content {
	th := demoThemes[spec.Theme]
	program := []tour.ProgramDay{{Day: 1, Title: "Збір групи та знайомство", Description: "Зустріч у " + firstNonEmpty(spec.StartCity, "місці старту") + ", трансфер до місця проживання, вечеря та інструктаж щодо програми."}}
	for d := 2; d < spec.Days; d++ {
		h := "Вільний день"
		if len(spec.Highlights) > 0 {
			h = spec.Highlights[(d-2)%len(spec.Highlights)]
		}
		program = append(program, tour.ProgramDay{Day: d, Title: h, Description: fmt.Sprintf("%s. Виїзд після сніданку, повернення ввечері. Час на фото, відпочинок і спілкування з групою.", h)})
	}
	program = append(program, tour.ProgramDay{Day: spec.Days, Title: "Повернення", Description: "Сніданок, підсумки подорожі й трансфер до " + firstNonEmpty(spec.StartCity, "місця старту") + "."})

	points := []string{}
	if spec.StartCity != "" {
		points = append(points, spec.StartCity)
	}
	points = append(points, spec.Highlights...)
	if spec.StartCity != "" {
		points = append(points, spec.StartCity)
	}

	desc := fmt.Sprintf("<p>%s</p><p>Це демо-тур для перевірки сайту. Тексти згенеровано з теми «%s» — правте їх у кабінеті організатора або в масиві <code>demoTourSpecs</code>.</p><ul>", spec.Summary, spec.Theme)
	for _, h := range spec.Highlights {
		desc += "<li>" + h + "</li>"
	}
	desc += "</ul>"

	gallery := make([]string, 0, 4)
	for i := 0; i < 3+spec.Days%2; i++ {
		gallery = append(gallery, demoGalleryPool[(len(spec.Title)+i)%len(demoGalleryPool)])
	}
	terms := th.BookingTerms
	if terms == "" {
		terms = demoBookingTerms
	}
	return tour.Content{
		StartCity:       spec.StartCity,
		EndCity:         firstNonEmpty(spec.EndCity, spec.StartCity),
		BookingTerms:    terms,
		Summary:         spec.Summary,
		DescriptionHTML: desc,
		Route:           fmt.Sprintf("Маршрут проходить регіоном %s. Точний розклад може змінюватися залежно від погоди.", spec.Destination),
		RoutePoints:     points,
		Program:         program,
		Accommodation:   th.Accommodation,
		Meals:           th.Meals,
		PriceIncludes:   th.Includes,
		PriceExcludes:   th.Excludes,
		PriceNotes:      th.PriceNotes,
		Transfer:        th.Transfer,
		Documents:       th.Documents,
		PackingList:     th.Packing,
		Difficulty:      th.Difficulty,
		AgeInfo:         th.AgeInfo,
		Gallery:         gallery,
		ExtraSections: []tour.ExtraSection{
			{Title: "Умови скасування", Body: "Повернення передоплати — при скасуванні не пізніше ніж за 21 день до старту. Пізніше — передоплата переноситься на інший заїзд."},
			{Title: "Демо-дані", Body: "Сценарій: " + spec.Scenario + ". " + demoScenarioText[spec.Scenario] + " Мітка " + demoTourMarker + "."},
		},
	}
}

// demoCategorySlugs — категорії тура (лише 9 «Видів турів», міграція 000088).
func demoCategorySlugs(spec demoTourSpec) []string {
	return spec.Categories
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func (s *Seeder) categoryIDsBySlugs(ctx context.Context, slugs []string) ([]int64, error) {
	rows, err := s.DB.Pool.Query(ctx, `SELECT id FROM tour_categories WHERE slug = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Seeder) createDemoTour(ctx context.Context, idx int, spec demoTourSpec, orgID int64, today tour.Date, tourists []int64, adminID int64) error {
	countryID, err := s.demoCountryID(ctx, spec.Country, spec.CountryName)
	if err != nil {
		return err
	}
	cats, err := s.categoryIDsBySlugs(ctx, demoCategorySlugs(spec))
	if err != nil {
		return err
	}
	f := tour.Fields{
		Title:           spec.Title,
		CountryID:       countryID,
		StartCityID:     s.demoCityID(ctx, countryID, spec.StartCity),
		Destination:     spec.Destination,
		DurationDays:    spec.Days,
		Price:           spec.Price,
		Currency:        spec.Currency,
		MaxParticipants: spec.Max,
		CategoryIDs:     cats,
		Content:         demoContent(spec),
	}
	if len(f.Content.Gallery) > 0 {
		f.CoverImageURL = f.Content.Gallery[0]
	}
	// Демо-тури відповідають тим самим вимогам до картки, що й справжні.
	if errs := tour.ValidateForSubmit(f); len(errs) > 0 {
		return fmt.Errorf("некоректна специфікація: %s — %s", errs[0].Field, errs[0].Message)
	}
	repo := tour.NewRepo(s.DB.Pool)
	id, err := repo.CreateTour(ctx, orgID, f)
	if err != nil {
		return err
	}

	// --- заїзди ---
	depStatus := tour.DepartureApproved
	switch spec.Scenario {
	case scPendingNew:
		depStatus = tour.DeparturePending
	case scDraft, scRejected:
		depStatus = tour.DepartureDraft
	}
	series := ""
	var starts []tour.Date
	switch spec.Scenario {
	case scWeekly:
		series = fmt.Sprintf("demo-w%d", idx)
		for i := 0; i < spec.Departures; i++ {
			starts = append(starts, today.AddDays(spec.FirstInDays+7*i))
		}
	case scMonthly:
		series = fmt.Sprintf("demo-m%d", idx)
		first := today.AddDays(spec.FirstInDays)
		for i := 0; i < spec.Departures; i++ {
			starts = append(starts, tour.NewDate(first.AddDate(0, i, 0)))
		}
	default:
		step := spec.EveryDays
		if step <= 0 {
			step = 14
		}
		for i := 0; i < spec.Departures; i++ {
			starts = append(starts, today.AddDays(spec.FirstInDays+step*i))
		}
	}
	var depIDs []int64
	for i, st := range starts {
		seats := spec.Max
		switch {
		case spec.Scenario == scFull && i == 0:
			seats = 0
		case spec.Scenario == scFewSeats && i == 0:
			seats = 2
		}
		var depID int64
		if err := s.DB.Pool.QueryRow(ctx, `
			INSERT INTO tour_departures (tour_id, start_date, end_date, seats_available, status, series_id, seats_manual_at)
			VALUES ($1, $2::date, $3::date, $4, $5, $6, CASE WHEN $4 <> $7 THEN NOW() END) RETURNING id`,
			id, st.Time, tour.EndForDuration(st, spec.Days).Time, seats, depStatus, series, spec.Max).Scan(&depID); err != nil {
			return err
		}
		depIDs = append(depIDs, depID)
		if seats != spec.Max {
			// Ручне коригування (записи поза сайтом) — у журнал, щоб історія місць була узгоджена.
			if _, err := s.DB.Pool.Exec(ctx, `INSERT INTO tour_seat_log (departure_id, delta, seats_after, reason, note)
				VALUES ($1, $2, $3, $4, 'Демо: записи поза сайтом')`, depID, seats-spec.Max, seats, map[bool]string{true: "manual_full", false: "manual_offline"}[seats == 0]); err != nil {
				return err
			}
		}
	}

	// --- статус тура ---
	slug := fmt.Sprintf("%s-%d", guidesvc.ArticleSlug("", spec.Title), id)
	var adminArg any
	if adminID > 0 {
		adminArg = adminID
	}
	publish := func() error {
		_, err := s.DB.Pool.Exec(ctx, `UPDATE tours SET status = 'PUBLISHED', slug = $2, published_at = NOW() - interval '10 days',
			submitted_at = NOW() - interval '11 days', reviewed_at = NOW() - interval '10 days', reviewed_by = $3 WHERE id = $1`, id, slug, adminArg)
		return err
	}
	switch spec.Scenario {
	case scPublished, scFewSeats, scFull, scWeekly, scMonthly, scNoDates:
		if err := publish(); err != nil {
			return err
		}
	case scPendingChanges, scRejectedChange:
		if err := publish(); err != nil {
			return err
		}
		changed := f
		changed.Title = f.Title + " (оновлена програма)"
		changed.Price = f.Price + 50
		changed.Content.Summary = "ОНОВЛЕНО: " + f.Content.Summary
		b, _ := json.Marshal(changed)
		status, note := tour.ChangesPending, ""
		if spec.Scenario == scRejectedChange {
			status, note = tour.ChangesRejected, "Демо: підвищення ціни потрібно погодити з адміністрацією окремо. Поверніть попередню ціну або напишіть нам."
		}
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE tours SET draft_payload = $2, changes_status = $3, review_note = $4, submitted_at = NOW() - interval '1 day' WHERE id = $1`,
			id, b, status, note); err != nil {
			return err
		}
	case scPendingDates:
		if err := publish(); err != nil {
			return err
		}
		last := starts[len(starts)-1]
		for i := 1; i <= 2; i++ {
			st := last.AddDays(30 * i)
			if _, err := s.DB.Pool.Exec(ctx, `INSERT INTO tour_departures (tour_id, start_date, end_date, seats_available, status)
				VALUES ($1, $2::date, $3::date, $4, 'pending')`, id, st.Time, tour.EndForDuration(st, spec.Days).Time, spec.Max); err != nil {
				return err
			}
		}
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE tours SET submitted_at = NOW() - interval '2 hours' WHERE id = $1`, id); err != nil {
			return err
		}
	case scPendingNew:
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE tours SET status = 'PENDING', submitted_at = NOW() - interval '1 day' WHERE id = $1`, id); err != nil {
			return err
		}
	case scRejected:
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE tours SET status = 'REJECTED', submitted_at = NOW() - interval '5 days', reviewed_at = NOW() - interval '4 days',
			reviewed_by = $2, review_note = 'Демо: додайте програму по днях і уточніть, що входить у вартість. Після цього надішліть повторно.' WHERE id = $1`, id, adminArg); err != nil {
			return err
		}
	}

	// --- заявки (лише на опубліковані тури з майбутніми погодженими заїздами) ---
	if spec.Scenario == scNoDates || len(depIDs) == 0 || len(tourists) == 0 {
		return nil
	}
	switch spec.Scenario {
	case scPublished, scFewSeats, scFull, scWeekly, scMonthly, scPendingChanges, scPendingDates, scRejectedChange:
	default:
		return nil
	}
	// Ротація статусів, щоб у кабінеті були всі вкладки.
	plans := []struct {
		status string
		party  int
		text   string
	}{
		{tour.InquiryNew, 2, "Добрий день! Чи можна поїхати вдвох з подругою? Ми вперше в такому турі."},
		{tour.InquiryDiscussing, 1, "Чи потрібне власне спорядження, чи можна взяти напрокат?"},
		{tour.InquiryBooked, 2, "Передоплату надіслала, чекаємо підтвердження."},
		{tour.InquiryPending, 3, "Нас троє, одна дитина 12 років. Яка буде ціна?"},
		{tour.InquiryCancelled, 1, "На жаль, змінилися плани."},
		{tour.InquiryDone, 2, "Дякуємо за чудову поїздку!"},
	}
	p := plans[idx%len(plans)]
	tourist := tourists[idx%len(tourists)]
	depID := depIDs[len(depIDs)-1] // найпізніший заїзд — там напевно є місця
	if p.status == tour.InquiryDone {
		depID = depIDs[0]
	}
	var seats int
	if err := s.DB.Pool.QueryRow(ctx, `SELECT seats_available FROM tour_departures WHERE id = $1`, depID).Scan(&seats); err != nil {
		return err
	}
	reserved := 0
	if (p.status == tour.InquiryBooked || p.status == tour.InquiryDone) && seats >= p.party {
		reserved = p.party
	} else if p.status == tour.InquiryBooked || p.status == tour.InquiryDone {
		p.status = tour.InquiryDiscussing // немає місць — не підтверджуємо, щоб облік лишався коректним
	}
	cancelReason, cancelledBy := "", ""
	if p.status == tour.InquiryCancelled {
		cancelReason, cancelledBy = "Змінилися плани", tour.RoleTourist
	}
	var inqID int64
	if err := s.DB.Pool.QueryRow(ctx, `
		INSERT INTO tour_inquiries (tour_id, departure_id, organizer_id, tourist_user_id, status, party_size, seats_reserved, phone, notes,
			cancel_reason, cancelled_by, first_reply_at, closed_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'+380501234567',$8,$9,$10,
			CASE WHEN $5 <> 'new' THEN NOW() - interval '1 day' END,
			CASE WHEN $5 IN ('done','cancelled') THEN NOW() END,
			NOW() - interval '2 days')
		RETURNING id`,
		id, depID, orgID, tourist, p.status, p.party, reserved, p.text, cancelReason, cancelledBy).Scan(&inqID); err != nil {
		return err
	}
	if reserved > 0 {
		if _, err := s.DB.Pool.Exec(ctx, `UPDATE tour_departures SET seats_available = seats_available - $2 WHERE id = $1`, depID, reserved); err != nil {
			return err
		}
		if _, err := s.DB.Pool.Exec(ctx, `INSERT INTO tour_seat_log (departure_id, inquiry_id, delta, seats_after, reason)
			VALUES ($1, $2, $3, $4, 'inquiry_confirmed')`, depID, inqID, -reserved, seats-reserved); err != nil {
			return err
		}
	}
	msgs := []struct {
		role, kind, body string
		author           *int64
	}{
		{tour.RoleSystem, "system", "Заявку створено (демо). Це чат мандрівника й організатора; місця резервуються після підтвердження.", nil},
		{tour.RoleTourist, "text", p.text, &tourist},
	}
	if p.status != tour.InquiryNew {
		msgs = append(msgs, struct {
			role, kind, body string
			author           *int64
		}{tour.RoleOrganizer, "text", "Вітаємо! Дякуємо за інтерес до туру. Відповідаю на ваші питання нижче 🙂", nil})
	}
	if st := tourInquiryDemoStatusText(p.status); st != "" {
		msgs = append(msgs, struct {
			role, kind, body string
			author           *int64
		}{tour.RoleSystem, "system", st, nil})
	}
	for _, m := range msgs {
		author := m.author
		if m.role == tour.RoleOrganizer {
			var uid int64
			if err := s.DB.Pool.QueryRow(ctx, `SELECT user_id FROM tour_organizers WHERE id = $1`, orgID).Scan(&uid); err == nil {
				author = &uid
			}
		}
		if _, err := s.DB.Pool.Exec(ctx, `INSERT INTO tour_inquiry_messages (inquiry_id, author_user_id, author_role, kind, body, created_at)
			VALUES ($1, $2, $3, $4, $5, NOW() - interval '1 day')`, inqID, author, m.role, m.kind, m.body); err != nil {
			return err
		}
	}
	return nil
}

func tourInquiryDemoStatusText(status string) string {
	switch status {
	case tour.InquiryBooked:
		return "Участь підтверджено. Місця зарезервовано."
	case tour.InquiryPending:
		return "Організатор очікує підтвердження від мандрівника (наприклад, передоплати)."
	case tour.InquiryCancelled:
		return "Заявку скасовано. Причина: Змінилися плани"
	case tour.InquiryDone:
		return "Поїздку завершено."
	case tour.InquiryDiscussing:
		return "Заявку взято в роботу."
	}
	return ""
}
