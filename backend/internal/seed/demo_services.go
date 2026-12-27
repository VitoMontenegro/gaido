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
// Облікові записи: логін biz-demo-<slug> / пароль business12345, e-mail demo-<slug>@example.com.
// Телефони тестові (+XX 000 000 01XX), сайти та пошта — тільки на example.com.
// Фото: 4 бізнеси мають 1–3 фото, 4 — без фото.
//
// ЯК ВІДРІЗНИТИ ДЕМО-ДАНІ
//
//   - користувачі з логіном biz-demo-% і e-mail demo-%@example.com;
//   - у полі «Про бізнес» є мітка #demo-services.
//
// Очищення видаляє спершу вакансії демо-бізнесів (інакше jobs.provider_id став би NULL),
// а потім самі бізнеси й таких користувачів; їхні провайдери, послуги, точки і фото видаляються каскадно.
// Інші користувачі, гіди, перевізники й тури не чіпаються.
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
)

// demoPhotoKey — сталий ключ демо-фото: повторний сид перезаписує той самий файл.
// Справжні завантаження мають випадкові ключі, тому очищення не зачепить чужих файлів.
func demoPhotoKey(name string) string {
	sum := md5.Sum([]byte(demoBusinessMarker + "/" + name))
	return hex.EncodeToString(sum[:]) + ".jpg"
}

// copyDemoPhoto кладе статичне зображення у сховище медіа.
func (s *Seeder) copyDemoPhoto(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(demoBusinessPhotoDir, name))
	if err != nil {
		return "", err
	}
	key := demoPhotoKey(name)
	return key, os.WriteFile(s.Media.PublicPath(key), data, 0o644)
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
		Description: "Онлайн-консультації українською з питань перебування, праці, житла та документів для українців за кордоном. Працюємо відеозв'язком і в месенджерах. Фізичного офісу немає, тож адреси не вказано.",
		OwnerFirst:  "Андрій", OwnerLast: "Право",
		Category: "legal", Service: "legal",
		OfferingTitle: "Онлайн-консультація юриста", OfferingDescription: "Консультація відеозв'язком або в месенджері з письмовим резюме.",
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
		Visibility: domain.AddressExact, Label: "Майстерня", District: "Баїша", Address: "Rua Exemplo, 10",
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

// RunServicesDemo створює демо-бізнеси. reset=true — спершу видаляє попередні демо-дані.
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
	fmt.Printf("Демо-бізнеси: створено %d. Вхід: biz-demo-<slug> / %s\n", len(demoBusinessSpecs), demoBusinessPass)
	return nil
}

// CleanServicesDemo видаляє лише демо-бізнеси (логін biz-demo-%, e-mail demo-%@example.com)
// та їхні вакансії.
func (s *Seeder) CleanServicesDemo(ctx context.Context) error {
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
			if err := os.Remove(s.Media.PublicPath(demoPhotoKey(name))); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	fmt.Printf("Демо-бізнеси видалено: вакансій %d, провайдерів %d, користувачів %d (послуги, точки, фото — каскадно)\n",
		jobs.RowsAffected(), tag.RowsAffected(), users.RowsAffected())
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
		key, err := s.copyDemoPhoto(name)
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
