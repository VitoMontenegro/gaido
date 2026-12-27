package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

const (
	JobDefaultLimit = 24
	JobMaxLimit     = 60
)

var (
	ErrJobCategory = errors.New("job: unknown category")
	ErrJobCity     = errors.New("job: unknown city")
	ErrJobCountry  = errors.New("job: unknown country")
)

// jobVisibleSQL — вакансію j бачать усі: вона активна, а її бізнес pr є в каталозі.
const jobVisibleSQL = `(` + businessActiveJobSQL + ` AND ` + businessPublicStatusSQL + ` AND u.deleted_at IS NULL AND EXISTS (
	SELECT 1 FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
	WHERE o.provider_id = pr.id AND ` + businessPublicOfferingSQL + `))`

const jobFromSQL = `
	FROM jobs j
	JOIN providers pr ON pr.id = j.provider_id
	JOIN users u ON u.id = pr.user_id
	LEFT JOIN cities ci ON ci.id = j.city_id
	LEFT JOIN countries cc ON cc.id = j.country_id
	LEFT JOIN service_categories cat ON cat.id = j.category_id`

// jobSelectSQL — прострочена вакансія вже archived, навіть якщо фоновий цикл до неї не дійшов.
const jobSelectSQL = `
	SELECT j.id, j.provider_id, j.title, COALESCE(NULLIF(j.company, ''), pr.display_name),
		COALESCE(cat.slug, ''), COALESCE(cat.name, ''), j.city_id, COALESCE(ci.name, ''), COALESCE(ci.slug, ''),
		j.region_id, j.country_id, COALESCE(cc.name, ''), COALESCE(cc.slug, ''), j.work_format, j.description, j.requirements, j.conditions, j.schedule_text, j.salary_text,
		j.language, j.employment_type,
		CASE WHEN j.status = 'published' AND j.expires_at <= NOW() THEN 'archived' ELSE j.status END,
		j.published_at, j.expires_at, j.contact_text, j.contact_url,
		pr.id, pr.website_slug, pr.display_name, pr.status = 'verified', pr.user_id,
		pr.phone, pr.email, pr.telegram, pr.whatsapp, pr.viber, pr.instagram, pr.facebook, pr.website,
		EXISTS (SELECT 1 FROM provider_subscriptions ps
			WHERE ps.provider_id = pr.id AND ps.status = 'ACTIVE' AND ps.expires_at > NOW()),
		` + jobVisibleSQL + jobFromSQL

func scanJob(row pgx.CollectableRow) (domain.Job, error) {
	var j domain.Job
	var cat domain.BusinessCategory
	var b domain.JobBusiness
	c := &j.BusinessContacts
	err := row.Scan(&j.ID, &j.ProviderID, &j.Title, &j.Company, &cat.Slug, &cat.Name, &j.CityID, &j.CityName, &j.CitySlug,
		&j.RegionID, &j.CountryID, &j.CountryName, &j.CountrySlug, &j.WorkFormat, &j.Description, &j.Requirements, &j.Conditions, &j.ScheduleText, &j.SalaryText,
		&j.Language, &j.EmploymentType, &j.Status, &j.PublishedAt, &j.ExpiresAt, &j.ContactText, &j.ContactURL,
		&b.ID, &b.Slug, &b.Name, &b.IsVerified, &j.OwnerUserID,
		&c.Phone, &c.Email, &c.Telegram, &c.Whatsapp, &c.Viber, &c.Instagram, &c.Facebook, &c.Website,
		&j.HasSubscription, &j.IsVisible)
	if cat.Slug != "" {
		j.Category = &cat
	}
	j.Business = &b
	j.Slug = listingSlug(j.Title, "vakansiia")
	return j, err
}

// listingSlug — частина адреси з назви вакансії або оголошення.
func listingSlug(title, fallback string) string {
	return strings.Trim(strings.ReplaceAll(identity.ProfileSlug(title, fallback), "_", "-"), "-")
}

type JobRepo struct{ db *DB }

func NewJobRepo(db *DB) *JobRepo { return &JobRepo{db: db} }

func (r *JobRepo) query(ctx context.Context, tail string, args ...any) ([]domain.Job, error) {
	rows, err := r.db.Pool.Query(ctx, jobSelectSQL+tail, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanJob)
}

// one повертає nil, якщо вакансії немає.
func (r *JobRepo) one(ctx context.Context, tail string, args ...any) (*domain.Job, error) {
	items, err := r.query(ctx, tail, args...)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

// JobParams — фільтри відкритого списку. Нульові значення не фільтрують.
type JobParams struct {
	CategorySlug string
	CitySlug     string
	CityID       int64
	RegionID     int64
	ProviderID   int64
	Limit        int
	Offset       int
}

// ListJobs повертає сторінку активних вакансій видимих бізнесів і загальну кількість.
func (r *JobRepo) ListJobs(ctx context.Context, p JobParams) ([]domain.Job, int, error) {
	if p.Limit <= 0 {
		p.Limit = JobDefaultLimit
	}
	p.Limit = min(p.Limit, JobMaxLimit)
	p.Offset = max(p.Offset, 0)
	where := ` WHERE ` + jobVisibleSQL + `
		AND ($1 = '' OR cat.slug = $1)
		AND ($2 = '' OR ci.slug = $2)
		AND ($3::bigint = 0 OR j.city_id = $3)
		AND ($4::bigint = 0 OR COALESCE(ci.region_id, j.region_id) = $4)
		AND ($5::bigint = 0 OR j.provider_id = $5)`
	args := []any{p.CategorySlug, p.CitySlug, p.CityID, p.RegionID, p.ProviderID}
	var total int
	if err := r.db.Pool.QueryRow(ctx, "SELECT COUNT(*)"+jobFromSQL+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 || p.Offset >= total {
		return []domain.Job{}, total, nil
	}
	items, err := r.query(ctx, where+" ORDER BY j.published_at DESC, j.id DESC LIMIT $6 OFFSET $7", append(args, p.Limit, p.Offset)...)
	return items, total, err
}

// JobSitemapEntry — сторінка вакансії в sitemap.
type JobSitemapEntry struct {
	ID        int64
	Slug      string
	UpdatedAt time.Time
}

// ListSitemapJobs — вакансії, які бачать усі.
func (r *JobRepo) ListSitemapJobs(ctx context.Context, limit int) ([]JobSitemapEntry, error) {
	rows, err := r.db.Pool.Query(ctx, "SELECT j.id, j.title, j.updated_at"+jobFromSQL+" WHERE "+jobVisibleSQL+
		" ORDER BY j.id LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (JobSitemapEntry, error) {
		var e JobSitemapEntry
		var title string
		err := row.Scan(&e.ID, &title, &e.UpdatedAt)
		e.Slug = listingSlug(title, "vakansiia")
		return e, err
	})
}

// GetPublic повертає вакансію, яку бачать усі.
func (r *JobRepo) GetPublic(ctx context.Context, id int64) (*domain.Job, error) {
	return r.one(ctx, " WHERE j.id = $1 AND "+jobVisibleSQL, id)
}

// GetForReveal — вакансія, контакти якої можна показати: видима всім або власна.
func (r *JobRepo) GetForReveal(ctx context.Context, id, userID int64) (*domain.Job, error) {
	return r.one(ctx, " WHERE j.id = $1 AND ("+jobVisibleSQL+" OR (pr.user_id = $2 AND pr.status <> 'blocked'))", id, userID)
}

func (r *JobRepo) ListByProvider(ctx context.Context, providerID int64) ([]domain.Job, error) {
	return r.query(ctx, " WHERE j.provider_id = $1 ORDER BY j.created_at DESC, j.id DESC", providerID)
}

func (r *JobRepo) GetByProvider(ctx context.Context, providerID, id int64) (*domain.Job, error) {
	return r.one(ctx, " WHERE j.id = $1 AND j.provider_id = $2", id, providerID)
}

// JobInput — форма вакансії. TermDays = 0 залишає чинний термін.
type JobInput struct {
	Title        string
	CategorySlug string
	CityID       *int64
	CountryID    *int64
	WorkFormat   string
	Description  string
	Requirements string
	Conditions   string
	ScheduleText string
	SalaryText   string
	Language     string
	ContactText  string
	ContactURL   string
	TermDays     int
}

func (r *JobRepo) categoryAndRegion(ctx context.Context, in JobInput) (categoryID int64, regionID *int64, err error) {
	err = r.db.Pool.QueryRow(ctx, `SELECT id FROM service_categories WHERE slug = $1 AND is_active`, in.CategorySlug).Scan(&categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, ErrJobCategory
	}
	if err != nil {
		return categoryID, nil, err
	}
	if in.CountryID != nil {
		var ok bool
		err = r.db.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM countries WHERE id = $1 AND is_active)`, *in.CountryID).Scan(&ok)
		if err == nil && !ok {
			err = ErrJobCountry
		}
		if err != nil {
			return 0, nil, err
		}
	}
	if in.CityID == nil {
		return categoryID, nil, nil
	}
	err = r.db.Pool.QueryRow(ctx, `SELECT region_id FROM cities WHERE id = $1 AND is_active`, *in.CityID).Scan(&regionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, ErrJobCity
	}
	return categoryID, regionID, err
}

// Create публікує вакансію. Назва компанії береться з профілю бізнесу під час читання.
func (r *JobRepo) Create(ctx context.Context, providerID int64, in JobInput) (int64, error) {
	categoryID, regionID, err := r.categoryAndRegion(ctx, in)
	if err != nil {
		return 0, err
	}
	if in.TermDays <= 0 {
		in.TermDays = domain.ListingTermDays
	}
	var id int64
	err = r.db.Pool.QueryRow(ctx, `
		INSERT INTO jobs (provider_id, title, category_id, city_id, region_id, work_format, description, requirements,
			conditions, schedule_text, salary_text, language, contact_text, contact_url, status, published_at, expires_at, country_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,'published',NOW(),NOW() + make_interval(days => $15),$16)
		RETURNING id`,
		providerID, in.Title, categoryID, in.CityID, regionID, in.WorkFormat, in.Description, in.Requirements,
		in.Conditions, in.ScheduleText, in.SalaryText, in.Language, in.ContactText, in.ContactURL, in.TermDays, in.CountryID).Scan(&id)
	return id, err
}

// Update замінює поля форми. Новий термін діє лише для активної вакансії й скидає нагадування.
func (r *JobRepo) Update(ctx context.Context, providerID, id int64, in JobInput) error {
	categoryID, regionID, err := r.categoryAndRegion(ctx, in)
	if err != nil {
		return err
	}
	return r.write(ctx, `
		UPDATE jobs j SET title=$3, category_id=$4, city_id=$5, region_id=$6, work_format=$7, description=$8,
			requirements=$9, conditions=$10, schedule_text=$11, salary_text=$12, language=$13, contact_text=$14,
			contact_url=$15, country_id=$17, updated_at=NOW(),
			expires_at = CASE WHEN $16::int > 0 AND `+businessActiveJobSQL+`
				THEN NOW() + make_interval(days => $16::int) ELSE j.expires_at END,
			reminded_at = CASE WHEN $16::int > 0 AND `+businessActiveJobSQL+` THEN NULL ELSE j.reminded_at END
		WHERE j.id=$1 AND j.provider_id=$2`,
		id, providerID, in.Title, categoryID, in.CityID, regionID, in.WorkFormat, in.Description, in.Requirements,
		in.Conditions, in.ScheduleText, in.SalaryText, in.Language, in.ContactText, in.ContactURL, in.TermDays, in.CountryID)
}

func (r *JobRepo) Delete(ctx context.Context, providerID, id int64) error {
	return r.write(ctx, `DELETE FROM jobs WHERE id = $1 AND provider_id = $2`, id, providerID)
}

// Close знімає активну вакансію; закрита або архівна залишається як є.
func (r *JobRepo) Close(ctx context.Context, providerID, id int64) error {
	return r.write(ctx, `
		UPDATE jobs j SET status = CASE WHEN `+businessActiveJobSQL+` THEN 'closed' ELSE j.status END, updated_at = NOW()
		WHERE j.id = $1 AND j.provider_id = $2`, id, providerID)
}

// Extend відраховує новий термін від сьогодні й повертає закриту або архівну вакансію.
// Дата публікації оновлюється лише після справжнього завершення терміну,
// щоб закриття й продовження не піднімали вакансію у списку.
func (r *JobRepo) Extend(ctx context.Context, providerID, id int64) error {
	return r.write(ctx, `
		UPDATE jobs SET status = 'published', reminded_at = NULL, updated_at = NOW(),
			published_at = CASE WHEN expires_at <= NOW() THEN NOW() ELSE published_at END,
			expires_at = NOW() + make_interval(days => $3)
		WHERE id = $1 AND provider_id = $2`, id, providerID, domain.ListingTermDays)
}

// write повертає pgx.ErrNoRows, якщо запис чужий або не існує.
func (r *JobRepo) write(ctx context.Context, sql string, args ...any) error {
	tag, err := r.db.Pool.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// ClaimExpiryReminder одним запитом позначає одну вакансію, термін якої спливає, і створює
// сповіщення власнику. Повертає nil, коли нагадувати нікому. Блокування рядка й reminded_at
// гарантують одне нагадування на термін за будь-якої кількості екземплярів.
func (r *JobRepo) ClaimExpiryReminder(ctx context.Context) (*domain.ExpiryReminder, error) {
	var m domain.ExpiryReminder
	err := r.db.Pool.QueryRow(ctx, `
		WITH due AS (
			SELECT j.id, u.id AS user_id, u.email, u.first_name
			FROM jobs j
			JOIN providers pr ON pr.id = j.provider_id AND pr.status <> 'blocked'
			JOIN users u ON u.id = pr.user_id AND u.deleted_at IS NULL AND NOT ($2 = ANY(u.revoked_roles))
			WHERE `+businessActiveJobSQL+` AND j.reminded_at IS NULL
				AND j.expires_at <= NOW() + make_interval(days => $1)
			ORDER BY j.expires_at, j.id LIMIT 1
			FOR UPDATE OF j SKIP LOCKED
		), claimed AS (
			UPDATE jobs j SET reminded_at = NOW() FROM due WHERE j.id = due.id
			RETURNING j.id, j.title, j.expires_at, due.user_id, due.email, due.first_name
		), note AS (
			INSERT INTO notifications (user_id, type, payload)
			SELECT user_id, 'JOB_EXPIRING', jsonb_build_object('job_id', id, 'title', title, 'expires_at', expires_at) FROM claimed
		)
		SELECT id, title, expires_at, user_id, email, first_name FROM claimed`,
		domain.ListingReminderDays, domain.RoleProvider).
		Scan(&m.ID, &m.Title, &m.ExpiresAt, &m.UserID, &m.Email, &m.FirstName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ArchiveExpired переводить прострочені вакансії в архів.
func (r *JobRepo) ArchiveExpired(ctx context.Context) (int64, error) {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE jobs SET status = 'archived', updated_at = NOW() WHERE status = 'published' AND expires_at <= NOW()`)
	return tag.RowsAffected(), err
}

// SeedJob додає демо-вакансію довільної компанії.
func (r *JobRepo) SeedJob(ctx context.Context, j *domain.Job) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO jobs (provider_id, title, company, city_id, description, requirements, schedule_text,
			salary_text, language, employment_type, contact_text, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		j.ProviderID, j.Title, j.Company, j.CityID, j.Description, j.Requirements, j.ScheduleText,
		j.SalaryText, j.Language, j.EmploymentType, j.ContactText, j.Status)
	return err
}
