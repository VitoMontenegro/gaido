package seed

// =============================================================================
// ДЕМО-БІЗНЕСИ КАТАЛОГУ /servis/ ДЛЯ ЛОКАЛЬНОГО ТЕСТУВАННЯ (8 бізнесів)
// =============================================================================
//
// Запуск (лише локально, APP_ENV=development або test; інакше команда відмовиться):
//
//	cd backend
//	go run ./cmd/migrate -cmd up          # міграція 000101_service_catalog.sql має бути застосована
//	go run ./cmd/seed -services           # створити демо-бізнеси (якщо вже є — помилка з підказкою)
//	go run ./cmd/seed -services-reset     # видалити демо-бізнеси і створити заново
//	go run ./cmd/seed -services-clean     # лише видалити демо-бізнеси
//
// ЩО СТВОРЮЄТЬСЯ
//
//   - 8 бізнесів у різних категоріях (з 28 активних) і містах (з довідника);
//   - 4 з них «Перевірено» (status = verified), 4 на модерації (status = moderation);
//   - 1 онлайн-бізнес без міста і без адреси;
//   - точна адреса (2), район (3), приблизна точка (1), прихована адреса (1);
//   - фото: 4 бізнеси мають від 1 до 3 фото, 4 без фото;
//   - кожен бізнес має одну опубліковану послугу;
//   - 2 бізнеси мають по одній вакансії (на місці в Берліні та віддалена). Вони позначені
//     вже нагаданими, тому лист про завершення терміну на демо-адреси не піде;
//   - рейтингу й відгуків немає: вони не вигадані.
//
// ДЕМО-ОГОЛОШЕННЯ ФОРУМУ /servis/forum (6 штук, по 2 на рубрику seek / give / sell)
//
//   - авторами є демо-користувачі biz-demo-<slug> (створюються разом із бізнесами, тому спершу -services);
//   - статус published, published_at з різними датами (від сьогодні до 5 днів тому), expires_at = +30 днів,
//     reminded_at = NOW(), тож листи про завершення терміну не підуть;
//   - price і currency лише в рубриці sell (EUR), в інших NULL;
//   - 3 оголошення з фото, 3 без: фото — копії з apps/web/public/images/home, лише там, де картинка
//     відповідає тексту; ключі фото мають окрему мітку #demo-classifieds;
//   - контакти тестові: +XX 000 000 02XX і e-mail на example.com.
//
// Облікові записи: логін biz-demo-<slug> / пароль business12345, e-mail demo-<slug>@example.com.
// Телефони тестові (+XX 000 000 01XX), сайти та пошта — тільки на example.com.
// Фото: 4 бізнеси мають 1–3 фото, 4 — без фото.
//
// ЯК ВІДРІЗНИТИ ДЕМО-ДАНІ
//
//   - користувачі з логіном biz-demo-% і e-mail demo-%@example.com;
//   - у полі «Про бізнес» є мітка #demo-services.
//
// Очищення йде у такому порядку:
//  1. скарги на демо-оголошення (complaints.target_type = 'classified'; зовнішнього ключа немає, тож окремо);
//  2. самі демо-оголошення (їхні фото, голоси й подання видаляються каскадно);
//  3. файли фото цих оголошень, якщо на них більше ніхто не посилається;
//  4. вакансії демо-бізнесів (інакше jobs.provider_id став би NULL), бізнеси й демо-користувачі;
//  5. файли фото бізнесів, якщо на них більше ніхто не посилається.
//
// Оголошення, які розробник сам створив під демо-користувачем biz-demo-%, видаляються разом із ним
// (такі оголошення не відрізняються від демо, бо мітки в них немає). Інші користувачі, їхні оголошення,
// гіди, перевізники й тури не чіпаються.
//
// Фото — копії статичних зображень сайту з apps/web/public/images/home. Вони кладуться в
// MEDIA_STORAGE_PATH/public під ключами того самого вигляду, що й завантажені з кабінету:
// інакше власник не зміг би зберегти форму, а og:image вказував би в нікуди.
// =============================================================================

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

const (
	demoBusinessMarker      = "#demo-services"
	demoBusinessLoginPrefix = "biz-demo-"
	demoBusinessLoginLike   = "biz-demo-%"
	demoBusinessEmailDomain = "@example.com"
	demoBusinessEmailLike   = "demo-%@example.com"
	demoBusinessPass        = "business12345"
	// demoBusinessPhotoDir — відносно backend/, звідки запускається cmd/seed.
	demoBusinessPhotoDir = "../apps/web/public/images/home"
	// demoClassifiedMarker — окрема мітка для фото оголошень, щоб їхні файли не збігалися з фото бізнесів.
	demoClassifiedMarker = "#demo-classifieds"
)

// demoPhotoKey — сталий ключ демо-фото: повторний сид перезаписує той самий файл.
// Справжні завантаження мають випадкові ключі, тому очищення не зачепить чужих файлів.
func demoPhotoKey(marker, name string) string {
	sum := md5.Sum([]byte(marker + "/" + name))
	return hex.EncodeToString(sum[:]) + ".jpg"
}

// copyDemoPhoto кладе статичне зображення у сховище медіа.
func (s *Seeder) copyDemoPhoto(marker, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(demoBusinessPhotoDir, name))
	if err != nil {
		return "", err
	}
	key := demoPhotoKey(marker, name)
	return key, os.WriteFile(s.Media.PublicPath(key), data, 0o644)
}

// removeMediaIfUnused видаляє файл, лише якщо жоден фото-рядок його не використовує.
func (s *Seeder) removeMediaIfUnused(ctx context.Context, key string) error {
	var used bool
	if err := s.DB.Pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM provider_photos WHERE storage_key = $1)
		    OR EXISTS (SELECT 1 FROM classified_photos WHERE storage_key = $1)`, key).Scan(&used); err != nil {
		return err
	}
	if used {
		return nil
	}
	if err := os.Remove(s.Media.PublicPath(key)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// demoBusinessSpec — один бізнес. Координати точки — зсув від центру міста (OffLat, OffLng), не реальна адреса.
type demoBusinessSpec struct {
	Slug, Name, Description  string
	OwnerFirst, OwnerLast    string
	Category, Service        string
	OfferingTitle            string
	OfferingDescription      string
	Formats                  []string
	City                     string // slug міста з довідника; порожньо — онлайн без адреси
	Status                   string // domain.ProviderStatusVerified | domain.ProviderStatusModeration
	Visibility               string // domain.Address*
	Label, District, Address string
	OffLat, OffLng           float64
	Photos                   []string
	Phone                    string
	HoursText                string
	Job                      *demoJobSpec
}

// demoJobSpec — вакансія демо-бізнесу. Місто й категорія — ті самі, що в бізнесу;
// власних контактів немає, тож показуються тестові контакти бізнесу.
type demoJobSpec struct {
	Title, Description, Requirements, Conditions string
	ScheduleText, SalaryText, Language           string
	Format                                       string // domain.JobFormat*
	Country                                      string // slug країни кандидатів (лише віддалена)
}

var demoBusinessSpecs = []demoBusinessSpec{
	{
		Slug: "svitanok-beauty", Name: "Студія «Світанок»",
		Description: "Українська студія краси в Берліні: стрижки, фарбування та укладки для жінок і чоловіків. Майстриня розмовляє українською, тож бажаний результат можна обговорити без перекладача. Записуйтеся заздалегідь за телефоном.",
		OwnerFirst:  "Олена", OwnerLast: "Світла",
		Category: "beauty", Service: "hair",
		OfferingTitle: "Стрижка та укладка", OfferingDescription: "Стрижка, укладка і поради щодо догляду вдома.",
		Formats: []string{"on_site"}, City: "berlin", Status: domain.ProviderStatusVerified,
		Visibility: domain.AddressExact, Label: "Студія на Прикладній", District: "Мітте", Address: "вул. Прикладна, 1",
		OffLat: 0.003, OffLng: 0.004,
		Photos: []string{"services.jpg", "search.jpg"},
		Phone:  "+49 000 000 0101", HoursText: "Вт–Нд 10:00–19:00",
		Job: &demoJobSpec{
			Title:        "Перукар-стиліст",
			Description:  "Шукаємо перукаря в студію краси в Берліні. Стрижки, фарбування та укладки для жінок і чоловіків, запис клієнтів веде адміністратор.",
			Requirements: "Досвід роботи від 1 року.\nУкраїнська мова та базова німецька.",
			Conditions:   "Своє робоче місце, матеріали надає студія.",
			ScheduleText: "Вт–Сб, 10:00–18:00", SalaryText: "За домовленістю", Language: "Українська, німецька",
			Format: domain.JobFormatOffice,
		},
	},
	{
		Slug: "ranok-medical", Name: "Медичний центр «Ранок»",
		Description: "Сімейний лікар і консультації українською мовою для дорослих і дітей у Варшаві. Прийом за записом, першу консультацію можна узгодити телефоном. Направлення до вузьких спеціалістів за потреби.",
		OwnerFirst:  "Марія", OwnerLast: "Ранкова",
		Category: "health", Service: "doctor",
		OfferingTitle: "Прийом сімейного лікаря", OfferingDescription: "Первинний огляд, направлення до спеціалістів і консультації українською.",
		Formats: []string{"on_site"}, City: "warsaw", Status: domain.ProviderStatusModeration,
		Visibility: domain.AddressDistrict, Label: "Прийомна", District: "Центр",
		OffLat: -0.002, OffLng: 0.002,
		Phone: "+48 000 000 0102", HoursText: "Пн–Пт 08:00–17:00",
	},
	{
		Slug: "pravnyk-online", Name: "Юридична консультація «Правник»",
		Description: "Онлайн-консультації українською з питань перебування, праці, житла та документів для українців за кордоном. Працюємо відеозвʼязком і в месенджерах. Фізичного офісу немає, тож адреси не вказано.",
		OwnerFirst:  "Андрій", OwnerLast: "Право",
		Category: "legal", Service: "legal",
		OfferingTitle: "Онлайн-консультація юриста", OfferingDescription: "Консультація відеозвʼязком або в месенджері з письмовим резюме.",
		Formats: []string{"online"}, City: "", Status: domain.ProviderStatusModeration,
		Phone: "+380 00 000 0103",
		Job: &demoJobSpec{
			Title:        "Помічник юриста (віддалено)",
			Description:  "Потрібна людина, яка прийматиме звернення клієнтів, готуватиме перелік документів і узгоджуватиме час консультацій. Робота повністю віддалена.",
			Requirements: "Грамотна українська, уважність до деталей.",
			ScheduleText: "Пн–Пт, 4 години на день", Language: "Українська",
			Format: domain.JobFormatRemote, Country: "pl",
		},
	},
	{
		Slug: "balans-accounting", Name: "Бухгалтерське бюро «Баланс»",
		Description: "Облік для фрилансерів і малого бізнесу, податкові декларації та реєстрація. Консультації українською та чеською. Точна адреса надається після запису.",
		OwnerFirst:  "Ірина", OwnerLast: "Рахункова",
		Category: "accounting", Service: "accounting",
		OfferingTitle: "Ведення обліку та декларації", OfferingDescription: "Щомісячний облік, податкові декларації, супровід перевірок.",
		Formats: []string{"on_site"}, City: "prague", Status: domain.ProviderStatusModeration,
		Visibility: domain.AddressHidden, Label: "Офіс", District: "", Address: "вул. Тиха, 5",
		OffLat: 0.001, OffLng: -0.001,
		Phone: "+420 000 000 0104", HoursText: "Пн–Пт 09:00–18:00",
	},
	{
		Slug: "shvydko-auto", Name: "Сервіс «Швидко-Авто»",
		Description: "Ремонт і діагностика легкових авто, заміна масла і колодок, шиномонтаж. Працюємо з автомобілями з українськими та місцевими номерами. Записуйтеся в месенджері.",
		OwnerFirst:  "Сергій", OwnerLast: "Мотор",
		Category: "auto", Service: "auto-repair",
		OfferingTitle: "Діагностика та ремонт авто", OfferingDescription: "Діагностика, заміна масла й колодок, шиномонтаж.",
		Formats: []string{"on_site"}, City: "vienna", Status: domain.ProviderStatusVerified,
		Visibility: domain.AddressDistrict, Label: "Сервісна зона", District: "16-й район",
		OffLat: 0.002, OffLng: 0.003,
		Photos: []string{"transport.jpg"},
		Phone:  "+43 000 000 0105", HoursText: "Пн–Сб 08:00–18:00",
	},
	{
		Slug: "paika-repair", Name: "Майстерня «Пайка»",
		Description: "Ремонт телефонів, ноутбуків і планшетів: заміна екранів і батарей, чистка, відновлення після заливання. Діагностика без оплати, роботи виконуємо з гарантією.",
		OwnerFirst:  "Дмитро", OwnerLast: "Паяльник",
		Category: "tech-repair", Service: "phone-repair",
		OfferingTitle: "Ремонт телефонів і ноутбуків", OfferingDescription: "Заміна екрана, батареї, чистка і діагностика.",
		Formats: []string{"on_site"}, City: "lisbon", Status: domain.ProviderStatusVerified,
		Visibility: domain.AddressExact, Label: "Майстерня", District: "Байша", Address: "Rua Exemplo, 10",
		OffLat: -0.002, OffLng: 0.001,
		Phone: "+351 000 000 0106", HoursText: "Пн–Сб 10:00–20:00",
	},
	{
		Slug: "malenki-zirochky", Name: "Клуб «Маленькі зірочки»",
		Description: "Заняття для дітей від 3 до 10 років: малювання, англійська і рухливі ігри. Групи українською й німецькою мовами. Пробне заняття безкоштовне, групи формуємо за віком.",
		OwnerFirst:  "Наталія", OwnerLast: "Зірочкіна",
		Category: "kids", Service: "kids",
		OfferingTitle: "Заняття для дітей", OfferingDescription: "Гуртки за віком, пробне заняття безкоштовно.",
		Formats: []string{"on_site"}, City: "hamburg", Status: domain.ProviderStatusModeration,
		Visibility: domain.AddressApproximate, Label: "Студія", District: "Центр", Address: "вул. Приклад, 7",
		OffLat: 0.002, OffLng: -0.003,
		Photos: []string{"guides.jpg", "about.jpg"},
		Phone:  "+49 000 000 0107", HoursText: "Пн–Пт 15:00–19:00, Сб 10:00–14:00",
	},
	{
		Slug: "sonyashnyk-cafe", Name: "Кафе «Соняшник»",
		Description: "Домашня українська кухня: борщ, вареники і випічка. Невелика зала й літня тераса, є замовлення на винос. Меню змінюється щотижня, сезонні страви оновлюємо раз на місяць.",
		OwnerFirst:  "Оксана", OwnerLast: "Соняшна",
		Category: "restaurants", Service: "cafe",
		OfferingTitle: "Домашні страви й кава", OfferingDescription: "Українські страви, випічка і кава з собою або в залі.",
		Formats: []string{"on_site"}, City: "krakow", Status: domain.ProviderStatusVerified,
		Visibility: domain.AddressDistrict, Label: "Кафе", District: "Казімєж",
		OffLat: 0.001, OffLng: 0.002,
		Photos: []string{"about.jpg", "excursions.jpg", "journal.jpg"},
		Phone:  "+48 000 000 0108", HoursText: "Щодня 09:00–21:00",
	},
}

// demoClassifiedSpec — одне демо-оголошення форуму /servis/forum.
type demoClassifiedSpec struct {
	Author      string  // slug демо-бізнесу; автор — користувач biz-demo-<slug>
	Rubric      string  // domain.ClassifiedRubric*
	Category    string  // slug з classified_categories
	City        string  // slug міста з довідника
	Title       string  // до 120 символів
	Description string  // без контактів
	Price       float64 // лише для sell; для інших рубрик не використовується
	Contact     string  // тестовий телефон або e-mail на example.com
	DaysAgo     int     // скільки днів тому опубліковано: дати в списку різні
	Photos      []string
}

var demoClassifiedSpecs = []demoClassifiedSpec{
	{
		Author: "svitanok-beauty", Rubric: domain.ClassifiedRubricSeek, Category: "services", City: "berlin",
		Title:       "Шукаю майстра з ремонту пральної машини",
		Description: "Пральна машина погано віджимає білизну й сильно гуде. Потрібен майстер, який огляне її вдома й назве ціну до початку робіт. Бажано з гарантією на роботу. Відповідаю протягом дня.",
		Contact:     "+49 000 000 0201", DaysAgo: 1,
	},
	{
		Author: "pravnyk-online", Rubric: domain.ClassifiedRubricSeek, Category: "housing", City: "lisbon",
		Title:       "Шукаю кімнату в Лісабоні на два місяці",
		Description: "Шукаю окрему кімнату або місце у спільній квартирі на два місяці, з початку березня. Бюджет — до 500 євро на місяць разом із комунальними послугами. Цікавить район Байша або інша частина центру, бажано поруч із зупинкою громадського транспорту. Потрібні Wi-Fi і пральна машина.",
		Contact:     "demo-kimnata@example.com", DaysAgo: 2,
	},
	{
		Author: "malenki-zirochky", Rubric: domain.ClassifiedRubricGive, Category: "kids", City: "hamburg",
		Title:       "Дарую дитячі книжки українською",
		Description: "Віддаю пів сумки дитячих книжок українською для дітей від 3 до 7 років: казки, абетку й нові розмальовки. Книжки в гарному стані: сторінки цілі, не порвані й не розписані. Самовивіз із центру Гамбурга. Віддам усе разом одній родині.",
		Contact:     "demo-kids-books@example.com", DaysAgo: 3,
	},
	{
		Author: "sonyashnyk-cafe", Rubric: domain.ClassifiedRubricGive, Category: "other", City: "krakow",
		Title:       "Дарую путівники та книжки про подорожі",
		Description: "Віддаю путівники Італією, Чорногорією та іншими балканськими країнами українською й англійською. Видання 2015–2022 років, частина — з картами. Без позначок і підкреслень. Забрати можна у Кракові, район Казімєж, у будні після 17:00.",
		Photos:      []string{"journal.jpg"},
		Contact:     "+48 000 000 0203", DaysAgo: 4,
	},
	{
		Author: "paika-repair", Rubric: domain.ClassifiedRubricSell, Category: "electronics", City: "berlin",
		Title:       "Продам дзеркальний фотоапарат з телеобʼєктивом",
		Description: "Дзеркальна камера з телеобʼєктивом 70–200 мм, f/2.8. Стан добрий, подряпин на корпусі майже немає, автофокус і вимірювання експозиції працюють. У комплекті зарядний пристрій, два акумулятори й сумка. Подивитися можна в Берліні, поштою не надсилаю.",
		Price:       1200,
		Photos:      []string{"search.jpg"},
		Contact:     "+49 000 000 0202", DaysAgo: 0,
	},
	{
		Author: "shvydko-auto", Rubric: domain.ClassifiedRubricSell, Category: "auto", City: "vienna",
		Title:       "Продам кемпер на базі Volkswagen T2",
		Description: "Жовтий кемпер 1976 року: спальне місце для двох, невеликий стіл і холодильник на 12 В. Двигун заводиться з першого разу, технічний огляд дійсний до весни. На порогах є іржа, її треба обробити. Подивитися можна у Відні, можливий торг.",
		Price:       9500,
		Photos:      []string{"excursions.jpg"},
		Contact:     "demo-camper@example.com", DaysAgo: 5,
	},
}

// RunServicesDemo створює демо-бізнеси й демо-оголошення. reset=true — спершу видаляє попередні демо-дані.
func (s *Seeder) RunServicesDemo(ctx context.Context, reset bool) error {
	if reset {
		if err := s.CleanServicesDemo(ctx); err != nil {
			return err
		}
	}
	var existing int
	if err := s.DB.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM providers WHERE about LIKE '%'||$1||'%'`, demoBusinessMarker).Scan(&existing); err != nil {
		return fmt.Errorf("таблиці каталогу недоступні — застосуйте міграцію 000101: %w", err)
	}
	if existing > 0 {
		return fmt.Errorf("демо-бізнеси вже є (%d з міткою %s); використайте -services-reset", existing, demoBusinessMarker)
	}
	for _, b := range demoBusinessSpecs {
		if err := s.createDemoBusiness(ctx, b); err != nil {
			return fmt.Errorf("business %q: %w", b.Slug, err)
		}
	}
	// Оголошення йдуть після бізнесів: їхні автори — демо-користувачі бізнесів.
	// Якщо цей крок впаде, бізнеси вже є: повтор без -services-reset вкаже на це.
	if err := s.createDemoClassifieds(ctx); err != nil {
		return fmt.Errorf("оголошення форуму: %w", err)
	}
	fmt.Printf("Демо-бізнеси: створено %d. Демо-оголошення форуму: створено %d. Вхід: biz-demo-<slug> / %s\n",
		len(demoBusinessSpecs), len(demoClassifiedSpecs), demoBusinessPass)
	return nil
}

// createDemoClassifieds створює демо-оголошення однією транзакцією.
func (s *Seeder) createDemoClassifieds(ctx context.Context) error {
	tx, err := s.DB.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	now := time.Now()
	for _, c := range demoClassifiedSpecs {
		login := demoBusinessLoginPrefix + c.Author
		var authorID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE login = $1 AND email LIKE $2`,
			login, demoBusinessEmailLike).Scan(&authorID); err != nil {
			return fmt.Errorf("%q: автор %s: %w", c.Title, login, err)
		}
		var cityID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM cities WHERE slug = $1 AND is_active ORDER BY id LIMIT 1`,
			c.City).Scan(&cityID); err != nil {
			return fmt.Errorf("%q: місто %s: %w", c.Title, c.City, err)
		}

		var price *float64
		var currency *string
		if c.Rubric == domain.ClassifiedRubricSell {
			p, cur := c.Price, "EUR"
			price, currency = &p, &cur
		}
		published := now.AddDate(0, 0, -c.DaysAgo)
		expires := published.AddDate(0, 0, domain.ListingTermDays)

		var id int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO classifieds (user_id, rubric, category_slug, title, description, price, currency,
			                         city_id, contact_text, status, published_at, expires_at, reminded_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'published', $10, $11, NOW())
			RETURNING id`,
			authorID, c.Rubric, c.Category, c.Title, c.Description, price, currency,
			cityID, c.Contact, published, expires,
		).Scan(&id); err != nil {
			return fmt.Errorf("%q: %w", c.Title, err)
		}

		for i, name := range c.Photos {
			key, err := s.copyDemoPhoto(demoClassifiedMarker, name)
			if err != nil {
				return fmt.Errorf("%q: фото %s: %w", c.Title, name, err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO classified_photos (classified_id, sort_order, storage_key) VALUES ($1, $2, $3)`,
				id, i, key); err != nil {
				return fmt.Errorf("%q: фото: %w", c.Title, err)
			}
		}
	}
	return tx.Commit(ctx)
}

// CleanServicesDemo видаляє лише демо-дані: оголошення і скарги на них, вакансії, бізнеси
// та демо-користувачів (логін biz-demo-%, e-mail demo-%@example.com). Порядок — у шапці файлу.
func (s *Seeder) CleanServicesDemo(ctx context.Context) error {
	// Підзапити з двома аргументами: логін і e-mail демо-користувачів.
	demoUsers := `SELECT id FROM users WHERE login LIKE $1 AND email LIKE $2`
	demoClassifieds := `SELECT id FROM classifieds WHERE user_id IN (` + demoUsers + `)`

	complaints, err := s.DB.Pool.Exec(ctx,
		`DELETE FROM complaints WHERE target_type = 'classified' AND target_id IN (`+demoClassifieds+`)`,
		demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}

	// Ключі фото беремо до видалення оголошень: після каскаду рядків уже не буде.
	rows, err := s.DB.Pool.Query(ctx,
		`SELECT DISTINCT storage_key FROM classified_photos WHERE classified_id IN (`+demoClassifieds+`)`,
		demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}
	var classifiedKeys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		classifiedKeys = append(classifiedKeys, key)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	classifieds, err := s.DB.Pool.Exec(ctx, `DELETE FROM classifieds WHERE user_id IN (`+demoUsers+`)`,
		demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}
	for _, key := range classifiedKeys {
		if err := s.removeMediaIfUnused(ctx, key); err != nil {
			return err
		}
	}

	jobs, err := s.DB.Pool.Exec(ctx, `
		DELETE FROM jobs WHERE provider_id IN (
			SELECT id FROM providers
			WHERE about LIKE '%'||$1||'%'
			  AND user_id IN (SELECT id FROM users WHERE login LIKE $2 AND email LIKE $3))`,
		demoBusinessMarker, demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}
	tag, err := s.DB.Pool.Exec(ctx, `
		DELETE FROM providers
		WHERE about LIKE '%'||$1||'%'
		  AND user_id IN (SELECT id FROM users WHERE login LIKE $2 AND email LIKE $3)`,
		demoBusinessMarker, demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}
	users, err := s.DB.Pool.Exec(ctx, `DELETE FROM users WHERE login LIKE $1 AND email LIKE $2`,
		demoBusinessLoginLike, demoBusinessEmailLike)
	if err != nil {
		return err
	}
	for _, b := range demoBusinessSpecs {
		for _, name := range b.Photos {
			if err := s.removeMediaIfUnused(ctx, demoPhotoKey(demoBusinessMarker, name)); err != nil {
				return err
			}
		}
	}
	fmt.Printf("Демо видалено: скарг %d, оголошень %d (фото — файли, якщо не використовуються), вакансій %d, провайдерів %d, користувачів %d (послуги, точки, фото бізнесів — каскадно)\n",
		complaints.RowsAffected(), classifieds.RowsAffected(), jobs.RowsAffected(), tag.RowsAffected(), users.RowsAffected())
	return nil
}

// createDemoBusiness створює користувача, бізнес, точку, послугу і фото однією транзакцією.
func (s *Seeder) createDemoBusiness(ctx context.Context, b demoBusinessSpec) error {
	login := demoBusinessLoginPrefix + b.Slug
	email := "demo-" + b.Slug + demoBusinessEmailDomain
	if err := s.ensureUser(ctx, login, email, demoBusinessPass, b.OwnerFirst, b.OwnerLast,
		[]string{domain.RoleTourist, domain.RoleProvider}); err != nil {
		return fmt.Errorf("користувач: %w", err)
	}
	if _, err := s.DB.Pool.Exec(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, NOW()) WHERE login = $1`, login); err != nil {
		return err
	}
	var userID int64
	if err := s.DB.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login = $1`, login).Scan(&userID); err != nil {
		return err
	}

	tx, err := s.DB.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cityID *int64
	var cityLat, cityLng float64
	if b.City != "" {
		var id int64
		if err := tx.QueryRow(ctx, `SELECT id, COALESCE(latitude, 0), COALESCE(longitude, 0) FROM cities WHERE slug = $1 AND is_active ORDER BY id LIMIT 1`,
			b.City).Scan(&id, &cityLat, &cityLng); err != nil {
			return fmt.Errorf("місто %s: %w", b.City, err)
		}
		cityID = &id
	}

	var catID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM service_categories WHERE slug = $1 AND is_active`, b.Category).Scan(&catID); err != nil {
		return fmt.Errorf("категорія %s: %w", b.Category, err)
	}
	var svcID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM services WHERE slug = $1 AND category_id = $2`, b.Service, catID).Scan(&svcID); err != nil {
		return fmt.Errorf("послуга %s/%s: %w", b.Category, b.Service, err)
	}

	about := b.Description + "\n\nДемо-бізнес для локального тестування (" + demoBusinessMarker + ")."
	var pid int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO providers (user_id, website_slug, display_name, business_name, about, status,
		                       phone, email, website, primary_city_id, languages, response_hours)
		VALUES ($1, $2, $3, $3, $4, $5, $6, $7, $8, $9, '{uk}', 'до доби')
		RETURNING id`,
		userID, b.Slug, b.Name, about, b.Status, b.Phone, email, "https://example.com/"+b.Slug, cityID,
	).Scan(&pid); err != nil {
		return fmt.Errorf("провайдер: %w", err)
	}

	var ptID int64
	if cityID != nil {
		address := ""
		if b.Visibility == domain.AddressExact {
			address = b.Address
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO service_points (provider_id, label, address_text, district, address_visibility,
			                            latitude, longitude, hours_text, city_id, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
			RETURNING id`,
			pid, b.Label, address, b.District, b.Visibility,
			cityLat+b.OffLat, cityLng+b.OffLng, b.HoursText, *cityID,
		).Scan(&ptID); err != nil {
			return fmt.Errorf("точка: %w", err)
		}
	}

	var offID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO service_offerings (provider_id, service_id, category_id, title, slug, description,
		                               formats, languages, status, has_availability)
		VALUES ($1, $2, $3, $4, $5, $6, $7, '{uk}', $8, FALSE)
		RETURNING id`,
		pid, svcID, catID, b.OfferingTitle, b.Slug, b.OfferingDescription, b.Formats, domain.OfferingStatusPublished,
	).Scan(&offID); err != nil {
		return fmt.Errorf("послуга бізнесу: %w", err)
	}
	if ptID != 0 {
		if _, err := tx.Exec(ctx, `INSERT INTO offering_points (offering_id, point_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, offID, ptID); err != nil {
			return err
		}
	}

	for i, name := range b.Photos {
		key, err := s.copyDemoPhoto(demoBusinessMarker, name)
		if err != nil {
			return fmt.Errorf("фото %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO provider_photos (provider_id, storage_key, sort_order) VALUES ($1, $2, $3)`, pid, key, i); err != nil {
			return fmt.Errorf("фото: %w", err)
		}
	}

	if j := b.Job; j != nil {
		// reminded_at одразу: на демо-адреси листів не надсилаємо.
		if _, err := tx.Exec(ctx, `
			INSERT INTO jobs (provider_id, title, category_id, city_id, region_id, work_format, description,
				requirements, conditions, schedule_text, salary_text, language, status, published_at, expires_at, reminded_at,
				country_id)
			VALUES ($1, $2, $3, $4, (SELECT region_id FROM cities WHERE id = $4), $5, $6, $7, $8, $9, $10, $11,
				'published', NOW(), NOW() + make_interval(days => $12), NOW(),
				(SELECT id FROM countries WHERE slug = $13 AND is_active))`,
			pid, j.Title, catID, cityID, j.Format, j.Description, j.Requirements, j.Conditions,
			j.ScheduleText, j.SalaryText, j.Language, domain.ListingTermDays, j.Country); err != nil {
			return fmt.Errorf("вакансія: %w", err)
		}
	}

	return tx.Commit(ctx)
}
