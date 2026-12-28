package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

const (
	BusinessDefaultLimit = 24
	BusinessMaxLimit     = 60
	BusinessMaxPhotos    = 8
	businessMaxRadiusKm  = 500
	businessMaxMapPoints = 2000
	businessMaxQueryLen  = 100
)

const (
	BusinessSortRecommended = "recommended"
	BusinessSortNew         = "new"
	BusinessSortNearest     = "nearest"
)

var (
	ErrBusinessBlocked     = errors.New("business: provider is blocked")
	ErrBusinessRoleRevoked = errors.New("business: provider role is revoked")
	ErrBusinessCategory    = errors.New("business: unknown category")
	ErrBusinessCity        = errors.New("business: unknown city")
)

// businessPublicStatusSQL — статуси, з якими бізнес видно всім.
const businessPublicStatusSQL = `pr.status IN ('verified', 'moderation')`

// businessPublicOfferingSQL — послуга, що робить бізнес видимим у каталозі.
const businessPublicOfferingSQL = `o.status = 'published' AND sc.is_active`

// businessActiveJobSQL — яка вакансія вважається активною. Не чекає на фонове архівування.
const businessActiveJobSQL = `j.status = 'published' AND j.expires_at > NOW()`

// businessInCitySQL — чи працює бізнес pr у місті, що підходить під умову на cities c.
func businessInCitySQL(cond string) string {
	return `EXISTS (SELECT 1 FROM cities c WHERE ` + cond + ` AND (` + businessCityMemberSQL + `))`
}

// businessCityMemberSQL — міста бізнесу pr: основне, активні точки та зони обслуговування.
const businessCityMemberSQL = `
	c.id = pr.primary_city_id
	OR c.id IN (SELECT sp.city_id FROM service_points sp WHERE sp.provider_id = pr.id AND sp.is_active)
	OR c.id IN (SELECT z.city_id FROM service_zones z WHERE z.provider_id = pr.id AND z.is_active AND z.zone_kind = 'service_area')`

// businessCityIDSQL — місто бізнесу; якщо в профілі не вказане, береться місто першої точки.
const businessCityIDSQL = `COALESCE(pr.primary_city_id, (
	SELECT sp.city_id FROM service_points sp
	WHERE sp.provider_id = pr.id AND sp.is_active AND sp.city_id IS NOT NULL
	ORDER BY sp.id LIMIT 1))`

type BusinessRepo struct{ db *DB }

func NewBusinessRepo(db *DB) *BusinessRepo { return &BusinessRepo{db: db} }

// BusinessParams — фільтри каталогу. Lat/Lng задаються лише разом.
type BusinessParams struct {
	CategorySlug string
	GroupSlug    string
	CountrySlug  string
	CitySlug     string
	CityID       int64
	RegionID     int64
	Query        string
	VerifiedOnly bool
	OnlineOnly   bool
	WithJobs     bool
	Sort         string
	Lat, Lng     *float64
	RadiusKm     int
	Limit        int
	Offset       int
}

func (p *BusinessParams) normalize() {
	if p.Limit <= 0 {
		p.Limit = BusinessDefaultLimit
	}
	p.Limit = min(p.Limit, BusinessMaxLimit)
	p.Offset = max(p.Offset, 0)
	p.RadiusKm = min(max(p.RadiusKm, 0), businessMaxRadiusKm)
	p.Query = strings.TrimSpace(p.Query)
	if utf8.RuneCountInString(p.Query) > businessMaxQueryLen {
		p.Query = string([]rune(p.Query)[:businessMaxQueryLen])
	}
	if p.Lat == nil || p.Lng == nil {
		p.Lat, p.Lng = nil, nil
	}
	if p.CityID > 0 {
		p.CitySlug = ""
	}
}

func (p BusinessParams) hasCity() bool { return p.CityID > 0 || p.CitySlug != "" }

// businessQuery — спільна частина списку, лічильника та точок карти.
type businessQuery struct {
	from      string
	where     string
	args      []any
	hasAnchor bool
}

func (q *businessQuery) arg(v any) string {
	q.args = append(q.args, v)
	return fmt.Sprintf("$%d", len(q.args))
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func businessSearchPatterns(query string) []string {
	terms := expandSearchTerms(query)
	for i, t := range terms {
		terms[i] = likeEscaper.Replace(t)
	}
	return searchPatterns(terms)
}

func buildBusinessQuery(p BusinessParams) *businessQuery {
	q := &businessQuery{}
	offering := []string{"o.provider_id = pr.id", businessPublicOfferingSQL}
	where := []string{businessPublicStatusSQL, "u.deleted_at IS NULL"}

	if p.CategorySlug != "" {
		offering = append(offering, "sc.slug = "+q.arg(p.CategorySlug))
	}
	if p.GroupSlug != "" {
		offering = append(offering, "EXISTS (SELECT 1 FROM service_category_groups g WHERE g.id = sc.group_id AND g.is_active AND g.slug = "+q.arg(p.GroupSlug)+")")
	}
	if p.OnlineOnly {
		offering = append(offering, "'online' = ANY(o.formats)")
	}
	if p.Query != "" {
		n := q.arg(businessSearchPatterns(p.Query))
		var parts []string
		for _, col := range []string{"pr.display_name", "pr.business_name", "pr.profession", "pr.about", "o.title", "o.description", "sc.name", "ci.name"} {
			parts = append(parts, col+" ILIKE ANY("+n+")")
		}
		offering = append(offering, "("+strings.Join(parts, " OR ")+")")
	}
	if p.VerifiedOnly {
		where = append(where, "pr.status = 'verified'")
	}
	if p.WithJobs {
		where = append(where, "EXISTS (SELECT 1 FROM jobs j WHERE j.provider_id = pr.id AND "+businessActiveJobSQL+")")
	}

	cityCond := ""
	if p.CityID > 0 {
		cityCond = "c.id = " + q.arg(p.CityID)
	} else if p.CitySlug != "" {
		cityCond = "c.slug = " + q.arg(p.CitySlug)
	}
	if p.CountrySlug != "" {
		country := "(SELECT co.id FROM countries co WHERE co.is_active AND co.slug = " + q.arg(p.CountrySlug) + ")"
		where = append(where, "("+businessInCitySQL("c.country_id = "+country)+
			" OR EXISTS (SELECT 1 FROM service_zones z JOIN regions rg ON rg.id = z.region_id WHERE z.provider_id = pr.id AND z.is_active AND rg.country_id = "+country+"))")
		if cityCond != "" {
			// Однойменні міста є в різних країнах.
			cityCond += " AND c.country_id = " + country
		}
	}

	anchorLat, anchorLng := "NULL::float8", "NULL::float8"
	switch {
	case p.Lat != nil:
		q.hasAnchor = true
		anchorLat, anchorLng = q.arg(*p.Lat)+"::float8", q.arg(*p.Lng)+"::float8"
	case p.hasCity() && (p.RadiusKm > 0 || p.Sort == BusinessSortNearest):
		// Без координат відвідувача відлік іде від центру міста.
		q.hasAnchor = true
		anchorLat = "(SELECT NULLIF(c.latitude, 0) FROM cities c WHERE " + cityCond + " AND c.is_active ORDER BY c.id LIMIT 1)"
		anchorLng = "(SELECT NULLIF(c.longitude, 0) FROM cities c WHERE " + cityCond + " AND c.is_active ORDER BY c.id LIMIT 1)"
	}

	distance := "NULL::float8 AS km"
	if q.hasAnchor {
		// Відстань рахується від тих самих координат, що й на карті: точна
		// відстань до прихованої адреси дала б змогу її обчислити.
		distance = fmt.Sprintf(`(
			SELECT MIN(ST_Distance(
				ST_SetSRID(ST_MakePoint(loc.lng, loc.lat), 4326)::geography,
				ST_SetSRID(ST_MakePoint(%s, %s), 4326)::geography)) / 1000.0
			FROM (
				SELECT
					CASE sp.address_visibility WHEN 'exact' THEN sp.latitude
						WHEN 'hidden' THEN pc.latitude ELSE sp.latitude + %[3]v END AS lat,
					CASE sp.address_visibility WHEN 'exact' THEN sp.longitude
						WHEN 'hidden' THEN pc.longitude ELSE sp.longitude + %[3]v END AS lng
				FROM service_points sp
				LEFT JOIN cities pc ON pc.id = COALESCE(sp.city_id, ci.id)
				WHERE sp.provider_id = pr.id AND sp.is_active
				UNION ALL
				SELECT ci.latitude, ci.longitude
				WHERE NOT EXISTS (SELECT 1 FROM service_points sp WHERE sp.provider_id = pr.id AND sp.is_active)
			) loc
			WHERE loc.lat <> 0 OR loc.lng <> 0
		) AS km`, anchorLng, anchorLat, publicCoordsOffset)
	}

	withinRadius := ""
	if p.RadiusKm > 0 && q.hasAnchor {
		withinRadius = "dist.km <= " + q.arg(float64(p.RadiusKm))
	}
	switch {
	case cityCond != "" && withinRadius != "" && p.Lat == nil:
		// Радіус навколо міста розширює пошук за його межі.
		where = append(where, "("+businessInCitySQL(cityCond)+" OR "+withinRadius+")")
	default:
		if cityCond != "" {
			where = append(where, businessInCitySQL(cityCond))
		}
		if withinRadius != "" {
			where = append(where, withinRadius)
		}
	}
	if p.RegionID > 0 {
		n := q.arg(p.RegionID)
		where = append(where, "("+businessInCitySQL("c.region_id = "+n)+
			" OR EXISTS (SELECT 1 FROM service_zones z WHERE z.provider_id = pr.id AND z.is_active AND z.region_id = "+n+"))")
	}

	q.from = `
		FROM providers pr
		JOIN users u ON u.id = pr.user_id
		LEFT JOIN cities ci ON ci.id = ` + businessCityIDSQL + `
		LEFT JOIN countries cn ON cn.id = ci.country_id
		JOIN LATERAL (
			SELECT o.id, o.description, sc.slug AS category_slug, sc.name AS category_name
			FROM service_offerings o
			JOIN service_categories sc ON sc.id = o.category_id
			WHERE ` + strings.Join(offering, " AND ") + `
			ORDER BY o.id LIMIT 1
		) main ON TRUE
		CROSS JOIN LATERAL (SELECT ` + distance + `) dist`
	q.where = " WHERE " + strings.Join(where, " AND ")
	return q
}

func businessOrderSQL(sort string, hasAnchor bool) string {
	switch {
	case sort == BusinessSortNew:
		return "pr.created_at DESC, pr.id DESC"
	case sort == BusinessSortNearest && hasAnchor:
		return "dist.km ASC NULLS LAST, pr.id DESC"
	default:
		return `(pr.status = 'verified') DESC, pr.rating_avg DESC, pr.rating_count DESC,
			(cover.url <> '') DESC, (pr.about <> '') DESC, pr.created_at DESC, pr.id DESC`
	}
}

// ListBusinesses повертає сторінку каталогу й загальну кількість. Один рядок — один бізнес.
func (r *BusinessRepo) ListBusinesses(ctx context.Context, p BusinessParams) ([]domain.BusinessCard, int, error) {
	p.normalize()
	q := buildBusinessQuery(p)
	var total int
	if err := r.db.Pool.QueryRow(ctx, "SELECT COUNT(*)"+q.from+q.where, q.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	out := []domain.BusinessCard{}
	if total == 0 || p.Offset >= total {
		return out, total, nil
	}
	page := " LIMIT " + q.arg(p.Limit) + " OFFSET " + q.arg(p.Offset)
	rows, err := r.db.Pool.Query(ctx, `
		SELECT pr.id, pr.website_slug, pr.display_name,
			LEFT(COALESCE(NULLIF(pr.about, ''), main.description), 300),
			cover.url, main.category_slug, main.category_name,
			COALESCE(ci.name, ''), COALESCE(ci.slug, ''), COALESCE(cn.name, ''), COALESCE(cn.slug, ''), pr.status = 'verified',
			EXISTS (SELECT 1 FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
				WHERE o.provider_id = pr.id AND `+businessPublicOfferingSQL+` AND 'online' = ANY(o.formats)),
			(SELECT COUNT(*) FROM jobs j WHERE j.provider_id = pr.id AND `+businessActiveJobSQL+`),
			dist.km, pr.rating_avg, pr.rating_count,
			pr.phone, pr.email, pr.telegram, pr.whatsapp, pr.viber, pr.instagram, pr.facebook, pr.website,
			EXISTS (SELECT 1 FROM provider_subscriptions ps
				WHERE ps.provider_id = pr.id AND ps.status = 'ACTIVE' AND ps.expires_at > NOW())`+
		q.from+`
		CROSS JOIN LATERAL (SELECT COALESCE(
			(SELECT ph.storage_key FROM provider_photos ph WHERE ph.provider_id = pr.id ORDER BY ph.sort_order, ph.id LIMIT 1),
			pr.avatar_url) AS url) cover`+
		q.where+" ORDER BY "+businessOrderSQL(p.Sort, q.hasAnchor)+page, q.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var b domain.BusinessCard
		c := &b.Contacts
		if err := rows.Scan(&b.ID, &b.Slug, &b.Name, &b.Description, &b.CoverURL, &b.Category.Slug, &b.Category.Name,
			&b.CityName, &b.CitySlug, &b.CountryName, &b.CountrySlug, &b.IsVerified, &b.IsOnline, &b.JobsCount, &b.DistanceKm, &b.RatingAvg, &b.RatingCount,
			&c.Phone, &c.Email, &c.Telegram, &c.Whatsapp, &c.Viber, &c.Instagram, &c.Facebook, &c.Website,
			&b.HasSubscription); err != nil {
			return nil, 0, err
		}
		out = append(out, b)
	}
	return out, total, rows.Err()
}

// BusinessMapPoints повертає точки всіх бізнесів, що підходять під фільтри.
// Точна адреса віддається лише з видимістю exact.
func (r *BusinessRepo) BusinessMapPoints(ctx context.Context, p BusinessParams) ([]domain.BusinessMapPoint, error) {
	p.normalize()
	q := buildBusinessQuery(p)
	limit := " LIMIT " + q.arg(businessMaxMapPoints)
	rows, err := r.db.Pool.Query(ctx, `
		SELECT pr.id, pr.website_slug, pr.display_name, main.category_slug, main.category_name, pr.status = 'verified',
			COALESCE(sp.id, 0), COALESCE(sp.label, ''), COALESCE(sp.district, ''), COALESCE(sp.address_visibility, ''),
			COALESCE(sp.latitude, 0), COALESCE(sp.longitude, 0),
			COALESCE(pc.name, ''), COALESCE(pc.slug, ''), COALESCE(pcn.name, ''), COALESCE(pcn.slug, ''), COALESCE(pc.latitude, 0), COALESCE(pc.longitude, 0)`+
		q.from+`
		LEFT JOIN service_points sp ON sp.provider_id = pr.id AND sp.is_active
		LEFT JOIN cities pc ON pc.id = COALESCE(sp.city_id, ci.id)
		LEFT JOIN countries pcn ON pcn.id = pc.country_id`+
		q.where+" ORDER BY pr.id, sp.id"+limit, q.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.BusinessMapPoint{}
	for rows.Next() {
		var m domain.BusinessMapPoint
		var sp domain.ServicePoint
		var cityLat, cityLng float64
		if err := rows.Scan(&m.BusinessID, &m.Slug, &m.Name, &m.Category.Slug, &m.Category.Name, &m.IsVerified,
			&sp.ID, &sp.Label, &sp.District, &sp.AddressVisibility, &sp.Latitude, &sp.Longitude,
			&m.CityName, &m.CitySlug, &m.CountryName, &m.CountrySlug, &cityLat, &cityLng); err != nil {
			return nil, err
		}
		if placeBusinessMapPoint(&m, sp, cityLat, cityLng) {
			out = append(out, m)
		}
	}
	return out, rows.Err()
}

// placeBusinessMapPoint заповнює координати й підпис з урахуванням приватності адреси.
// Бізнес без точки показується в центрі міста.
func placeBusinessMapPoint(m *domain.BusinessMapPoint, sp domain.ServicePoint, cityLat, cityLng float64) bool {
	if sp.ID == 0 {
		sp.AddressVisibility = domain.AddressHidden
	}
	pub, ok := publicPoint(sp, pointCity{Name: m.CityName, Lat: cityLat, Lng: cityLng})
	m.PointID, m.Label, m.Lat, m.Lng = pub.ID, pub.Label, pub.Latitude, pub.Longitude
	switch sp.AddressVisibility {
	case domain.AddressExact:
		m.Precision = domain.MapPrecisionExact
	case domain.AddressHidden:
		m.Precision = domain.MapPrecisionCity
	default:
		m.Precision = domain.MapPrecisionApproximate
	}
	return ok
}

// CountByCategory — кількість видимих бізнесів за slug активної категорії.
func (r *BusinessRepo) CountByCategory(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT sc.slug, COUNT(DISTINCT pr.id)
		FROM service_offerings o
		JOIN service_categories sc ON sc.id = o.category_id
		JOIN providers pr ON pr.id = o.provider_id
		JOIN users u ON u.id = pr.user_id AND u.deleted_at IS NULL
		WHERE `+businessPublicOfferingSQL+` AND `+businessPublicStatusSQL+`
		GROUP BY sc.slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var slug string
		var n int
		if err := rows.Scan(&slug, &n); err != nil {
			return nil, err
		}
		out[slug] = n
	}
	return out, rows.Err()
}

// ListCategoryGroups — активні групи за порядком з активними категоріями та кількістю бізнесів.
// Групи без активних категорій не показуються.
func (r *BusinessRepo) ListCategoryGroups(ctx context.Context) ([]domain.CategoryGroup, error) {
	rows, err := r.db.Pool.Query(ctx, `
		WITH visible AS (
			SELECT DISTINCT sc.id AS category_id, sc.group_id, pr.id AS provider_id
			FROM service_offerings o
			JOIN service_categories sc ON sc.id = o.category_id
			JOIN providers pr ON pr.id = o.provider_id
			JOIN users u ON u.id = pr.user_id AND u.deleted_at IS NULL
			WHERE `+businessPublicOfferingSQL+` AND `+businessPublicStatusSQL+`
		)
		SELECT g.id, g.slug, g.name, g.icon_key, g.sort_order,
			(SELECT COUNT(DISTINCT v.provider_id) FROM visible v WHERE v.group_id = g.id),
			sc.id, sc.slug, sc.name, sc.icon, sc.sort_order,
			(SELECT COUNT(*) FROM visible v WHERE v.category_id = sc.id)
		FROM service_category_groups g
		JOIN service_categories sc ON sc.group_id = g.id AND sc.is_active
		WHERE g.is_active
		ORDER BY g.sort_order, g.id, sc.sort_order, sc.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CategoryGroup{}
	for rows.Next() {
		var g domain.CategoryGroup
		var c domain.CategoryWithCount
		if err := rows.Scan(&g.ID, &g.Slug, &g.Name, &g.IconKey, &g.SortOrder, &g.Count,
			&c.ID, &c.Slug, &c.Name, &c.Icon, &c.SortOrder, &c.Count); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1].ID != g.ID {
			out = append(out, g)
		}
		last := &out[len(out)-1]
		last.Categories = append(last.Categories, c)
	}
	for i := range out {
		out[i].Path = domain.CategoryGroupPath(out[i].Slug, out[i].Categories)
	}
	return out, rows.Err()
}

// IsListed — чи показується бізнес у каталозі.
func (r *BusinessRepo) IsListed(ctx context.Context, providerID int64) (bool, error) {
	q := buildBusinessQuery(BusinessParams{})
	id := q.arg(providerID)
	var ok bool
	err := r.db.Pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1"+q.from+q.where+" AND pr.id = "+id+")", q.args...).Scan(&ok)
	return ok, err
}

// BusinessSitemapEntry — сторінка бізнесу в sitemap.
type BusinessSitemapEntry struct {
	Slug      string
	UpdatedAt time.Time
}

// ListSitemapBusinesses — усі бізнеси, видимі в каталозі.
func (r *BusinessRepo) ListSitemapBusinesses(ctx context.Context, limit int) ([]BusinessSitemapEntry, error) {
	q := buildBusinessQuery(BusinessParams{})
	n := q.arg(limit)
	rows, err := r.db.Pool.Query(ctx, "SELECT pr.website_slug, pr.updated_at"+q.from+q.where+
		" AND pr.website_slug <> '' ORDER BY pr.id LIMIT "+n, q.args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BusinessSitemapEntry, error) {
		var e BusinessSitemapEntry
		err := row.Scan(&e.Slug, &e.UpdatedAt)
		return e, err
	})
}

// ListCategoryCities — непорожні пари «категорія + місто». categorySlug "" — усі категорії.
func (r *BusinessRepo) ListCategoryCities(ctx context.Context, categorySlug string, limit int) ([]domain.BusinessCategoryCity, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT sc.slug, c.slug, c.name, MAX(pr.updated_at)
		FROM service_offerings o
		JOIN service_categories sc ON sc.id = o.category_id
		JOIN providers pr ON pr.id = o.provider_id
		JOIN users u ON u.id = pr.user_id AND u.deleted_at IS NULL
		JOIN cities c ON c.is_active AND c.slug <> '' AND (`+businessCityMemberSQL+`)
		WHERE `+businessPublicOfferingSQL+` AND `+businessPublicStatusSQL+` AND ($1 = '' OR sc.slug = $1)
		GROUP BY sc.slug, c.slug, c.name
		ORDER BY sc.slug, c.name, c.slug
		LIMIT $2`, categorySlug, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.BusinessCategoryCity, error) {
		var p domain.BusinessCategoryCity
		err := row.Scan(&p.CategorySlug, &p.CitySlug, &p.CityName, &p.UpdatedAt)
		return p, err
	})
}

// mainOfferingOrderSQL — основна послуга бізнесу: найперша, відхилені модератором — в останню чергу.
const mainOfferingOrderSQL = `(o.status = 'rejected'), o.id`

// GetProfile повертає фото, категорію, місто й формат бізнесу.
// publicOnly враховує лише опубліковані послуги активних категорій.
func (r *BusinessRepo) GetProfile(ctx context.Context, providerID int64, publicOnly bool) (*domain.BusinessProfile, error) {
	out := &domain.BusinessProfile{Photos: []string{}, Formats: []string{}}
	err := r.db.Pool.QueryRow(ctx, `
		SELECT ci.id, COALESCE(ci.name, ''), COALESCE(ci.slug, ''),
			`+businessPublicStatusSQL+` AND EXISTS (
				SELECT 1 FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
				WHERE o.provider_id = pr.id AND `+businessPublicOfferingSQL+`)
		FROM providers pr
		LEFT JOIN cities ci ON ci.id = `+businessCityIDSQL+`
		WHERE pr.id = $1`, providerID).Scan(&out.CityID, &out.CityName, &out.CitySlug, &out.IsVisible)
	if err != nil {
		return nil, err
	}

	cond := ""
	if publicOnly {
		cond = " AND " + businessPublicOfferingSQL
	}
	var cat domain.BusinessCategory
	err = r.db.Pool.QueryRow(ctx, `
		SELECT o.id, o.status, o.formats, sc.slug, sc.name
		FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
		WHERE o.provider_id = $1`+cond+` ORDER BY `+mainOfferingOrderSQL+` LIMIT 1`, providerID).
		Scan(&out.OfferingID, &out.OfferingStatus, &out.Formats, &cat.Slug, &cat.Name)
	switch {
	case err == nil:
		out.Category = &cat
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, `
		SELECT storage_key FROM provider_photos WHERE provider_id = $1 ORDER BY sort_order, id`, providerID)
	if err != nil {
		return nil, err
	}
	photos, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out.Photos = append(out.Photos, photos...)
	return out, nil
}

// BusinessSubmission — форма «Додати бізнес». Порожнє поле очищає значення.
type BusinessSubmission struct {
	UserID       int64
	Name         string
	CategorySlug string
	CityID       *int64
	Description  string
	Contacts     domain.BusinessContacts
	Formats      []string
	Photos       []string
}

type BusinessSubmitResult struct {
	ID             int64
	Slug           string
	Status         string
	OfferingID     int64
	OfferingStatus string
	Created        bool
}

const submitAttempts = 3

// Submit однією транзакцією створює або оновлює бізнес, його основну послугу,
// фото, адресу профілю та видає роль автора.
func (r *BusinessRepo) Submit(ctx context.Context, in BusinessSubmission) (*BusinessSubmitResult, error) {
	for attempt := 1; ; attempt++ {
		res, err := r.submitOnce(ctx, in)
		var pgErr *pgconn.PgError
		// Однакову адресу могли щойно зайняти паралельно: наступна спроба підбере іншу.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" || errors.Is(err, errSlugReserved) {
			if attempt < submitAttempts {
				continue
			}
			return nil, identity.ErrSlugConflict
		}
		return res, err
	}
}

func (r *BusinessRepo) submitOnce(ctx context.Context, in BusinessSubmission) (*BusinessSubmitResult, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	// Блокування рядка користувача впорядковує паралельні відправки і зняття ролі адміністратором.
	var revoked bool
	if err := tx.QueryRow(ctx, `
		SELECT $2 = ANY(revoked_roles) FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		in.UserID, domain.RoleProvider).Scan(&revoked); err != nil {
		return nil, err
	}
	if revoked {
		return nil, ErrBusinessRoleRevoked
	}

	var categoryID int64
	err = tx.QueryRow(ctx, `SELECT id FROM service_categories WHERE slug = $1 AND is_active`, in.CategorySlug).Scan(&categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBusinessCategory
	}
	if err != nil {
		return nil, err
	}
	if in.CityID != nil {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cities WHERE id = $1 AND is_active)`, *in.CityID).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrBusinessCity
		}
	}

	res := &BusinessSubmitResult{}
	var oldName, oldAbout string
	err = tx.QueryRow(ctx, `
		SELECT id, website_slug, status, display_name, about FROM providers WHERE user_id = $1 FOR UPDATE`, in.UserID).
		Scan(&res.ID, &res.Slug, &res.Status, &oldName, &oldAbout)
	if errors.Is(err, pgx.ErrNoRows) {
		res.Created = true
	} else if err != nil {
		return nil, err
	}
	if res.Status == domain.ProviderStatusBlocked {
		return nil, ErrBusinessBlocked
	}
	if res.Status != domain.ProviderStatusVerified {
		res.Status = domain.ProviderStatusModeration
	}
	if strings.TrimSpace(res.Slug) == "" {
		res.Slug, err = identity.AllocateProfileSlug(in.Name, "provider", func(s string) (bool, error) {
			var taken bool
			err := tx.QueryRow(ctx, `
				SELECT EXISTS (SELECT 1 FROM providers WHERE website_slug = $1 AND id <> $2)
					OR EXISTS (SELECT 1 FROM profile_slug_aliases WHERE space = 'provider' AND slug = $1 AND profile_id <> $2)`,
				s, res.ID).Scan(&taken)
			return taken, err
		})
		if err != nil {
			return nil, err
		}
	}

	if res.Created {
		if err := tx.QueryRow(ctx, `
			INSERT INTO providers (user_id, website_slug, display_name, status, languages)
			VALUES ($1, $2, $3, $4, '{uk}') RETURNING id`, in.UserID, res.Slug, in.Name, res.Status).Scan(&res.ID); err != nil {
			return nil, err
		}
	}
	c := in.Contacts
	if _, err := tx.Exec(ctx, `
		UPDATE providers SET website_slug = $2, display_name = $3, status = $4, about = $5, primary_city_id = $6,
			phone = $7, email = $8, telegram = $9, whatsapp = $10, viber = $11, instagram = $12, facebook = $13,
			website = $14, updated_at = NOW()
		WHERE id = $1`, res.ID, res.Slug, in.Name, res.Status, in.Description, in.CityID,
		c.Phone, c.Email, c.Telegram, c.Whatsapp, c.Viber, c.Instagram, c.Facebook, c.Website); err != nil {
		return nil, err
	}
	if err := reserveSlugAlias(ctx, tx, "provider", res.Slug, res.ID, true); err != nil {
		return nil, err
	}
	if err := submitMainOffering(ctx, tx, in, res, categoryID, oldName, oldAbout); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM provider_photos WHERE provider_id = $1`, res.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO provider_photos (provider_id, storage_key, sort_order)
		SELECT $1, t.key, t.n - 1 FROM unnest($2::text[]) WITH ORDINALITY AS t(key, n)`, res.ID, in.Photos); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users SET roles = array_append(roles, $2), updated_at = NOW()
		WHERE id = $1 AND NOT ($2 = ANY(roles))`, in.UserID, domain.RoleProvider); err != nil {
		return nil, err
	}
	return res, tx.Commit(ctx)
}

// submitMainOffering публікує основну послугу. Власні назву й опис послуги, які автор
// задав окремо, форма бізнесу не перезаписує; відхилену модератором не повертає.
func submitMainOffering(ctx context.Context, tx pgx.Tx, in BusinessSubmission, res *BusinessSubmitResult, categoryID int64, oldName, oldAbout string) error {
	err := tx.QueryRow(ctx, `
		SELECT o.id, o.status FROM service_offerings o WHERE o.provider_id = $1
		ORDER BY `+mainOfferingOrderSQL+` LIMIT 1 FOR UPDATE`, res.ID).Scan(&res.OfferingID, &res.OfferingStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		res.OfferingStatus = domain.OfferingStatusPublished
		return tx.QueryRow(ctx, `
			INSERT INTO service_offerings (provider_id, category_id, title, slug, description, formats, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			res.ID, categoryID, in.Name, identity.ProfileSlug(in.Name, "service"), in.Description, in.Formats, res.OfferingStatus).
			Scan(&res.OfferingID)
	}
	if err != nil {
		return err
	}
	if res.OfferingStatus != domain.OfferingStatusRejected {
		res.OfferingStatus = domain.OfferingStatusPublished
	}
	_, err = tx.Exec(ctx, `
		UPDATE service_offerings SET
			service_id = CASE WHEN category_id = $2 THEN service_id END,
			category_id = $2,
			title = CASE WHEN title IN ('', $3) THEN $4 ELSE title END,
			description = CASE WHEN description IN ('', $5) THEN $6 ELSE description END,
			formats = $7, status = $8, updated_at = $9
		WHERE id = $1`,
		res.OfferingID, categoryID, oldName, in.Name, oldAbout, in.Description, in.Formats, res.OfferingStatus, time.Now())
	return err
}
