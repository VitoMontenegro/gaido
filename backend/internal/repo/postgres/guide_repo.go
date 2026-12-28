package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/locale"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

type GuideRepo struct{ db *DB }

func NewGuideRepo(db *DB) *GuideRepo { return &GuideRepo{db: db} }

// PublicGuideNameExpr — імʼя гіда для відвідувачів (без прізвища).
func PublicGuideNameExpr(alias string) string {
	return fmt.Sprintf(`COALESCE(NULLIF(%[1]s.public_name, ''), %[1]s.display_name)`, alias)
}

// ownerName бере імʼя та прізвище з профілю, а якщо їх немає — з акаунта.
func (r *GuideRepo) ownerName(ctx context.Context, userID int64, first, last string) (string, string, error) {
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	if first != "" && last != "" {
		return first, last, nil
	}
	var userFirst, userLast string
	err := r.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(first_name, ''), COALESCE(last_name, '') FROM users WHERE id=$1
	`, userID).Scan(&userFirst, &userLast)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", "", err
	}
	if first == "" {
		first = strings.TrimSpace(userFirst)
	}
	if last == "" {
		last = strings.TrimSpace(userLast)
	}
	return first, last, nil
}

// CreateProfile створює профіль. Порожній slug означає адресу «імʼя-id».
func (r *GuideRepo) CreateProfile(ctx context.Context, userID int64, guideType, displayName, slug string) (int64, string, error) {
	first, last, err := r.ownerName(ctx, userID, "", "")
	if err != nil {
		return 0, "", err
	}
	var id int64
	if err := r.db.Pool.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('guide_profiles', 'id'))`).Scan(&id); err != nil {
		return 0, "", err
	}
	if slug == "" {
		slug = identity.GuideSlug(first, last, displayName, id)
	}
	_, err = r.db.Pool.Exec(ctx, `
		INSERT INTO guide_profiles (id, user_id, guide_type, display_name, public_name, website_slug, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, id, userID, guideType, displayName, identity.PublicName(first, last, displayName), slug, domain.GuideStatusDraft)
	return id, slug, err
}

const guideProfileSelect = `id, user_id, guide_type, first_name, last_name, display_name, about, website_slug,
	rating_avg, rating_count, preferred_contact_method, phone, email, telegram, whatsapp, viber, response_hours,
	status, country_id, last_shown_at, created_at, avatar_url, COALESCE(NULLIF(public_name, ''), display_name)`

const catalogEligibleGuideSQL = ` AND COALESCE(TRIM(avatar_url), '') <> ''
AND EXISTS (SELECT 1 FROM excursions e WHERE e.guide_id = guide_profiles.id AND e.status = 'PUBLISHED')`

// Excursion in the country (published or draft), or no such tours but that country is set on the profile.
const catalogCountryExcursionSQL = `e.status IN ('PUBLISHED', 'DRAFT')`

const catalogCountryGuidesUnion = `
SELECT DISTINCT c.country_id, e.guide_id
FROM excursions e
JOIN cities c ON c.id = e.city_id AND c.is_active = true
WHERE ` + catalogCountryExcursionSQL + `
UNION
SELECT gco.country_id, gco.guide_id
FROM guide_countries gco
WHERE gco.is_active = true
  AND NOT EXISTS (SELECT 1 FROM excursions e WHERE e.guide_id = gco.guide_id AND ` + catalogCountryExcursionSQL + `)
UNION
SELECT gp.country_id, gp.id
FROM guide_profiles gp
WHERE gp.country_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM guide_countries gco WHERE gco.guide_id = gp.id AND gco.is_active = true)
  AND NOT EXISTS (SELECT 1 FROM excursions e WHERE e.guide_id = gp.id AND ` + catalogCountryExcursionSQL + `)
`

func catalogEligibleClause(catalogOnly bool) string {
	if catalogOnly {
		return catalogEligibleGuideSQL
	}
	return ""
}

// GuideHasPublicContactSQL is true when phone, WhatsApp, Telegram, or email is set.
// alias is a guide_profiles table alias; empty means unqualified columns.
func GuideHasPublicContactSQL(alias string) string {
	col := func(name string) string {
		if alias == "" {
			return name
		}
		return alias + "." + name
	}
	return fmt.Sprintf(`(
		BTRIM(COALESCE(%s, '')) <> ''
		OR BTRIM(COALESCE(%s, '')) <> ''
		OR BTRIM(COALESCE(%s, '')) <> ''
		OR BTRIM(COALESCE(%s, '')) <> ''
	)`, col("phone"), col("whatsapp"), col("telegram"), col("email"))
}

// PublicGuideSlugExpr returns website_slug only for an active guide visitors can contact.
func PublicGuideSlugExpr(alias string) string {
	return fmt.Sprintf(
		`CASE WHEN %s.status = 'ACTIVE' AND BTRIM(COALESCE(%s.website_slug, '')) <> '' AND %s THEN %s.website_slug ELSE NULL END`,
		alias, alias, GuideHasPublicContactSQL(alias), alias,
	)
}

// PublicGuideIdentityCols blanks name, slug, and avatar when the guide has no public contact.
func PublicGuideIdentityCols(alias string) string {
	ok := GuideHasPublicContactSQL(alias)
	return fmt.Sprintf(
		`CASE WHEN %[1]s THEN %[3]s ELSE '' END, CASE WHEN %[1]s THEN %[2]s.website_slug ELSE '' END, CASE WHEN %[1]s THEN COALESCE(%[2]s.avatar_url, '') ELSE '' END`,
		ok, alias, PublicGuideNameExpr(alias),
	)
}

func (r *GuideRepo) GetByUserID(ctx context.Context, userID int64) (*domain.GuideProfile, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+guideProfileSelect+` FROM guide_profiles WHERE user_id=$1
	`, userID)
	return scanGuide(row)
}

func (r *GuideRepo) GetBySlug(ctx context.Context, slug string) (*domain.GuideProfile, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+guideProfileSelect+` FROM guide_profiles WHERE website_slug=$1
	`, slug)
	return scanGuide(row)
}

func (r *GuideRepo) GetByID(ctx context.Context, id int64) (*domain.GuideProfile, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+guideProfileSelect+` FROM guide_profiles WHERE id=$1
	`, id)
	return scanGuide(row)
}

func (r *GuideRepo) SlugTaken(ctx context.Context, slug string, exceptID int64) (bool, error) {
	var n int
	err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM guide_profiles WHERE website_slug=$1 AND id<>$2`, slug, exceptID).Scan(&n)
	return n > 0, err
}

func scanGuide(row pgx.Row) (*domain.GuideProfile, error) {
	var g domain.GuideProfile
	err := row.Scan(&g.ID, &g.UserID, &g.GuideType, &g.FirstName, &g.LastName, &g.DisplayName, &g.About,
		&g.WebsiteSlug, &g.RatingAvg, &g.RatingCount, &g.PreferredContactMethod, &g.Phone, &g.Email,
		&g.Telegram, &g.Whatsapp, &g.Viber, &g.ResponseHours, &g.Status, &g.CountryID, &g.LastShownAt, &g.CreatedAt, &g.AvatarURL, &g.PublicName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err == nil {
		g.About = sanitize.Text(g.About)
	}
	return &g, err
}

func scanGuideRow(rows pgx.Rows) (domain.GuideProfile, error) {
	var g domain.GuideProfile
	err := rows.Scan(&g.ID, &g.UserID, &g.GuideType, &g.FirstName, &g.LastName, &g.DisplayName, &g.About,
		&g.WebsiteSlug, &g.RatingAvg, &g.RatingCount, &g.PreferredContactMethod, &g.Phone, &g.Email,
		&g.Telegram, &g.Whatsapp, &g.Viber, &g.ResponseHours, &g.Status, &g.CountryID, &g.LastShownAt, &g.CreatedAt, &g.AvatarURL, &g.PublicName)
	if err == nil {
		g.About = sanitize.Text(g.About)
	}
	return g, err
}

func (r *GuideRepo) SetWebsiteSlug(ctx context.Context, id int64, slug string) error {
	_, err := r.db.Pool.Exec(ctx, `UPDATE guide_profiles SET website_slug=$2, updated_at=NOW() WHERE id=$1`, id, slug)
	return err
}

func (r *GuideRepo) UpdateProfile(ctx context.Context, g *domain.GuideProfile) error {
	first, last, err := r.ownerName(ctx, g.UserID, g.FirstName, g.LastName)
	if err != nil {
		return err
	}
	g.PublicName = identity.PublicName(first, last, g.DisplayName)
	_, err = r.db.Pool.Exec(ctx, `
		UPDATE guide_profiles SET guide_type=$2, first_name=$3, last_name=$4, display_name=$5, about=$6,
			preferred_contact_method=$7, phone=$8, email=$9, telegram=$10, whatsapp=$11, viber=$12, response_hours=$13, status=$14,
			country_id=$15, avatar_url=$16, website_slug=$17, public_name=$18, updated_at=NOW()
		WHERE id=$1
	`, g.ID, g.GuideType, g.FirstName, g.LastName, g.DisplayName, g.About, g.PreferredContactMethod,
		g.Phone, g.Email, g.Telegram, g.Whatsapp, g.Viber, g.ResponseHours, g.Status, g.CountryID, g.AvatarURL, g.WebsiteSlug, g.PublicName)
	return err
}

func (r *GuideRepo) ListAdminCountries(ctx context.Context, status string) ([]AdminCountry, error) {
	q := `
		SELECT DISTINCT co.slug, co.name
		FROM countries co
		JOIN (` + catalogCountryGuidesUnion + `) ccg ON ccg.country_id = co.id
		JOIN guide_profiles gp ON gp.id = ccg.guide_id
		WHERE co.is_active = true`
	args := []any{}
	if status != "" {
		q += ` AND gp.status=$1`
		args = append(args, status)
	}
	q += ` ORDER BY co.name`
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AdminCountry, 0)
	for rows.Next() {
		var c AdminCountry
		if err := rows.Scan(&c.Slug, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListCityNamesByGuideIDs(ctx context.Context, ids []int64) (map[int64][]string, error) {
	out := make(map[int64][]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT guide_id, name FROM (
			SELECT DISTINCT ON (guide_id, name) guide_id, name, ord_group, ord_pos, ord_id
			FROM (
				SELECT gc.guide_id, c.name, 0 AS ord_group, gc.position AS ord_pos, gc.id AS ord_id
				FROM guide_cities gc
				JOIN cities c ON c.id = gc.city_id AND c.is_active = true
				WHERE gc.guide_id = ANY($1) AND gc.is_active = true
				UNION ALL
				SELECT e.guide_id, c.name, 1 AS ord_group, 0 AS ord_pos, e.id AS ord_id
				FROM excursions e
				JOIN cities c ON c.id = e.city_id AND c.is_active = true
				WHERE e.guide_id = ANY($1) AND e.status = 'PUBLISHED'
			) src
			ORDER BY guide_id, name, ord_group ASC, ord_pos ASC, ord_id ASC
		) d
		ORDER BY guide_id, ord_group ASC, ord_pos ASC, ord_id ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var guideID int64
		var name string
		if err := rows.Scan(&guideID, &name); err != nil {
			return nil, err
		}
		out[guideID] = append(out[guideID], name)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListPreviewCityNamesByGuideIDs(ctx context.Context, ids []int64) (map[int64][]string, error) {
	out := make(map[int64][]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT guide_id, name FROM (
			SELECT DISTINCT ON (guide_id, name) guide_id, name, ord_group, ord_pos, ord_id
			FROM (
				SELECT gc.guide_id, c.name, 0 AS ord_group, gc.position AS ord_pos, gc.id AS ord_id
				FROM guide_cities gc
				JOIN cities c ON c.id = gc.city_id AND c.is_active = true
				WHERE gc.guide_id = ANY($1)
				  AND gc.is_active = true
				  AND COALESCE(TRIM(c.name), '') <> ''
				UNION ALL
				SELECT e.guide_id, c.name, 1 AS ord_group, 0 AS ord_pos, MIN(e.id) AS ord_id
				FROM excursions e
				JOIN cities c ON c.id = e.city_id AND c.is_active = true
				WHERE e.guide_id = ANY($1)
				  AND e.status = $2
				  AND COALESCE(TRIM(c.name), '') <> ''
				GROUP BY e.guide_id, c.name
			) src
			ORDER BY guide_id, name, ord_group ASC, ord_pos ASC, ord_id ASC
		) d
		ORDER BY guide_id, ord_group ASC, ord_pos ASC, ord_id ASC
	`, ids, domain.ExcursionPublished)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var guideID int64
		var name string
		if err := rows.Scan(&guideID, &name); err != nil {
			return nil, err
		}
		out[guideID] = append(out[guideID], name)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListAdmin(ctx context.Context, q AdminListQuery) ([]domain.GuideProfile, int, error) {
	q.Limit, q.Offset = ClampAdminPage(q.Limit, q.Offset)
	where, args := adminGuideWhere(q)
	var total int
	if err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM guide_profiles`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := adminOrderSQL(q.OrderAsc)
	n := len(args) + 1
	sql := fmt.Sprintf(`SELECT `+guideProfileSelect+` FROM guide_profiles%s ORDER BY created_at %s, id %s LIMIT $%d OFFSET $%d`, where, order, order, n, n+1)
	rows, err := r.db.Pool.Query(ctx, sql, append(args, q.Limit, q.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]domain.GuideProfile, 0)
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, g)
	}
	return out, total, rows.Err()
}

func (r *GuideRepo) ActivateAllForCatalogFilling(ctx context.Context) (int64, error) {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE guide_profiles
		SET status=$1, updated_at=NOW()
		WHERE status IN ($2, $3, $4)
	`, domain.GuideStatusActive, domain.GuideStatusDraft, domain.GuideStatusWaitingPayment, domain.GuideStatusExpired)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *GuideRepo) SetStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.Pool.Exec(ctx, `UPDATE guide_profiles SET status=$2, updated_at=NOW() WHERE id=$1`, id, status)
	return err
}

func (r *GuideRepo) AdminDelete(ctx context.Context, id int64) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, `DELETE FROM favorites WHERE target_type = 'GUIDE' AND target_id = $1`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `
		DELETE FROM favorites
		WHERE target_type = 'EXCURSION'
		  AND target_id IN (SELECT id FROM excursions WHERE guide_id = $1)
	`, id); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `DELETE FROM guide_profiles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return tx.Commit(ctx)
}

func publicGuideFilter(cityID, countryID *int64, guideType string) (string, []any) {
	q := ` FROM guide_profiles WHERE status=$1 AND ` + GuideHasPublicContactSQL("")
	args := []any{domain.GuideStatusActive}
	n := 2
	if cityID != nil {
		q += fmt.Sprintf(` AND id IN (
			SELECT e.guide_id FROM excursions e
			WHERE e.status='PUBLISHED' AND e.city_id=$%d
		)`, n)
		args = append(args, *cityID)
		n++
	}
	if countryID != nil {
		q += fmt.Sprintf(` AND id IN (
			SELECT guide_id FROM (`+catalogCountryGuidesUnion+`) ccg WHERE country_id=$%d
		)`, n)
		args = append(args, *countryID)
		n++
	}
	if guideType != "" {
		q += fmt.Sprintf(` AND guide_type=$%d`, n)
		args = append(args, guideType)
	}
	return q, args
}

func guideSortName(displayName, firstName, lastName string) string {
	if name := strings.TrimSpace(displayName); name != "" {
		return name
	}
	return strings.TrimSpace(firstName + " " + lastName)
}

// PublishedExcursionCounts returns published excursion totals for the given guides.
// cityID and countryID narrow the count to that place; both nil counts every published excursion.
func (r *GuideRepo) PublishedExcursionCounts(ctx context.Context, ids []int64, cityID, countryID *int64) (map[int64]int, error) {
	out := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	q := `
		SELECT e.guide_id, COUNT(*)::int
		FROM excursions e
		LEFT JOIN cities c ON c.id = e.city_id
		WHERE e.status = $2 AND e.guide_id = ANY($1)`
	args := []any{ids, domain.ExcursionPublished}
	n := 3
	if cityID != nil {
		q += fmt.Sprintf(` AND e.city_id = $%d`, n)
		args = append(args, *cityID)
		n++
	}
	if countryID != nil {
		q += fmt.Sprintf(` AND c.country_id = $%d`, n)
		args = append(args, *countryID)
	}
	q += ` GROUP BY e.guide_id`
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var guideID int64
		var count int
		if err := rows.Scan(&guideID, &count); err != nil {
			return nil, err
		}
		out[guideID] = count
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListPublic(ctx context.Context, cityID, countryID *int64, guideType string, limit, offset int) ([]domain.GuideProfile, error) {
	where, args := publicGuideFilter(cityID, countryID, guideType)
	n := len(args) + 1
	q := `SELECT ` + guideProfileSelect + where + fmt.Sprintf(` ORDER BY rating_avg DESC, rating_count DESC, last_shown_at ASC NULLS FIRST LIMIT $%d OFFSET $%d`, n, n+1)
	rows, err := r.db.Pool.Query(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideProfile
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListPublicByName(ctx context.Context, cityID, countryID *int64, guideType string, limit, offset int) ([]domain.GuideProfile, int, error) {
	where, args := publicGuideFilter(cityID, countryID, guideType)
	rows, err := r.db.Pool.Query(ctx, `SELECT id, first_name, last_name, display_name`+where, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	type nameRow struct {
		id          int64
		firstName   string
		lastName    string
		displayName string
	}
	list := make([]nameRow, 0)
	for rows.Next() {
		var row nameRow
		if err := rows.Scan(&row.id, &row.firstName, &row.lastName, &row.displayName); err != nil {
			return nil, 0, err
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].id < list[j].id })
	locale.SortByName(list, func(row nameRow) string {
		return guideSortName(row.displayName, row.firstName, row.lastName)
	})
	total := len(list)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	if limit < 0 {
		limit = 0
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := list[offset:end]
	if len(page) == 0 {
		return []domain.GuideProfile{}, total, nil
	}
	ids := make([]int64, len(page))
	for i, row := range page {
		ids[i] = row.id
	}
	loaded, err := r.db.Pool.Query(ctx, `SELECT `+guideProfileSelect+` FROM guide_profiles WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, 0, err
	}
	defer loaded.Close()
	byID := make(map[int64]domain.GuideProfile, len(ids))
	for loaded.Next() {
		g, err := scanGuideRow(loaded)
		if err != nil {
			return nil, 0, err
		}
		byID[g.ID] = g
	}
	if err := loaded.Err(); err != nil {
		return nil, 0, err
	}
	out := make([]domain.GuideProfile, 0, len(ids))
	for _, id := range ids {
		if g, ok := byID[id]; ok {
			out = append(out, g)
		}
	}
	return out, total, nil
}

func (r *GuideRepo) ListTopRated(ctx context.Context, limit int, exclude []int64, catalogOnly bool) ([]domain.GuideProfile, error) {
	q := `SELECT ` + guideProfileSelect + ` FROM guide_profiles WHERE status=$1 AND ` + GuideHasPublicContactSQL("") + ` AND rating_count > 0` + catalogEligibleClause(catalogOnly)
	args := []any{domain.GuideStatusActive}
	n := 2
	if len(exclude) > 0 {
		q += fmt.Sprintf(` AND NOT (id = ANY($%d))`, n)
		args = append(args, exclude)
		n++
	}
	q += fmt.Sprintf(` ORDER BY rating_avg DESC, rating_count DESC LIMIT $%d`, n)
	args = append(args, limit)
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideProfile
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListByExcursionCount(ctx context.Context, limit int, exclude []int64, catalogOnly bool) ([]domain.GuideProfile, error) {
	q := `SELECT ` + guideProfileSelect + ` FROM guide_profiles WHERE status=$1 AND ` + GuideHasPublicContactSQL("") + catalogEligibleClause(catalogOnly)
	args := []any{domain.GuideStatusActive}
	n := 2
	if len(exclude) > 0 {
		q += fmt.Sprintf(` AND NOT (id = ANY($%d))`, n)
		args = append(args, exclude)
		n++
	}
	q += fmt.Sprintf(` ORDER BY (
		SELECT COUNT(*)::int FROM excursions e WHERE e.guide_id = guide_profiles.id AND e.status = 'PUBLISHED'
	) DESC, rating_avg DESC, rating_count DESC LIMIT $%d`, n)
	args = append(args, limit)
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideProfile
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListPublicRandom(ctx context.Context, limit int, exclude []int64, catalogOnly bool) ([]domain.GuideProfile, error) {
	q := `SELECT ` + guideProfileSelect + ` FROM guide_profiles WHERE status=$1 AND ` + GuideHasPublicContactSQL("") + catalogEligibleClause(catalogOnly)
	args := []any{domain.GuideStatusActive}
	n := 2
	if len(exclude) > 0 {
		q += fmt.Sprintf(` AND NOT (id = ANY($%d))`, n)
		args = append(args, exclude)
		n++
	}
	q += fmt.Sprintf(` ORDER BY RANDOM() LIMIT $%d`, n)
	args = append(args, limit)
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideProfile
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GuideRepo) TouchShown(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.Pool.Exec(ctx, `UPDATE guide_profiles SET last_shown_at=NOW() WHERE id = ANY($1)`, ids)
	return err
}

func (r *GuideRepo) HasDocument(ctx context.Context, guideID int64, docType string) (bool, error) {
	var exists bool
	err := r.db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM guide_documents WHERE guide_id=$1 AND type=$2)`, guideID, docType).Scan(&exists)
	return exists, err
}

func (r *GuideRepo) DeleteDocumentByType(ctx context.Context, guideID int64, docType string) error {
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM guide_documents WHERE guide_id=$1 AND type=$2`, guideID, docType)
	return err
}

func (r *GuideRepo) DeleteLicenseDocuments(ctx context.Context, guideID int64) error {
	_, err := r.db.Pool.Exec(ctx, `
		DELETE FROM guide_documents
		WHERE guide_id=$1 AND type IN ($2, $3)
	`, guideID, domain.DocTypeGuideLicense, domain.DocTypeEntertainerLicense)
	return err
}

func (r *GuideRepo) AddDocument(ctx context.Context, guideID int64, docType, key, mime string, size int64, checksum string) error {
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM guide_documents WHERE guide_id=$1 AND type=$2`, guideID, docType)
	if err != nil {
		return err
	}
	_, err = r.db.Pool.Exec(ctx, `
		INSERT INTO guide_documents (guide_id, type, storage_key, mime_type, size, checksum) VALUES ($1,$2,$3,$4,$5,$6)
	`, guideID, docType, key, mime, size, checksum)
	return err
}

// ReplaceLicenseDocument лишає в гіда один документ — новий — і повертає ключі файлів,
// які більше ніде не використовуються.
func (r *GuideRepo) ReplaceLicenseDocument(ctx context.Context, d domain.GuideDocument) ([]string, error) {
	var old []string
	err := pgx.BeginFunc(ctx, r.db.Pool, func(tx pgx.Tx) error {
		// Блокування профілю: паралельні завантаження не залишать двох документів.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM guide_profiles WHERE id=$1 FOR UPDATE`, d.GuideID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			DELETE FROM guide_documents WHERE guide_id=$1 AND type IN ($2, $3) RETURNING storage_key
		`, d.GuideID, domain.DocTypeGuideLicense, domain.DocTypeEntertainerLicense)
		if err != nil {
			return err
		}
		if old, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO guide_documents (guide_id, type, storage_key, mime_type, size, checksum) VALUES ($1,$2,$3,$4,$5,$6)
		`, d.GuideID, d.Type, d.StorageKey, d.MimeType, d.Size, d.Checksum)
		return err
	})
	if err != nil {
		return nil, err
	}
	return old, nil
}

func (r *GuideRepo) GetDocumentByID(ctx context.Context, id int64) (*domain.GuideDocument, error) {
	var d domain.GuideDocument
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, guide_id, type, storage_key, mime_type, size, checksum
		FROM guide_documents WHERE id=$1`, id).Scan(
		&d.ID, &d.GuideID, &d.Type, &d.StorageKey, &d.MimeType, &d.Size, &d.Checksum,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}

func (r *GuideRepo) ListAllDocuments(ctx context.Context) ([]domain.GuideDocument, error) {
	return r.ListDocumentsByGuideIDs(ctx, nil)
}

func (r *GuideRepo) ListDocumentsByGuideIDs(ctx context.Context, ids []int64) ([]domain.GuideDocument, error) {
	q := `SELECT id, guide_id, type, storage_key, mime_type, size, checksum FROM guide_documents`
	var args []any
	if ids != nil {
		if len(ids) == 0 {
			return []domain.GuideDocument{}, nil
		}
		q += ` WHERE guide_id = ANY($1)`
		args = append(args, ids)
	}
	q += ` ORDER BY guide_id, type`
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideDocument
	for rows.Next() {
		var d domain.GuideDocument
		if err := rows.Scan(&d.ID, &d.GuideID, &d.Type, &d.StorageKey, &d.MimeType, &d.Size, &d.Checksum); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListDocuments(ctx context.Context, guideID int64) ([]domain.GuideDocument, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT id, guide_id, type, storage_key, mime_type, size, checksum FROM guide_documents WHERE guide_id=$1`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideDocument
	for rows.Next() {
		var d domain.GuideDocument
		if err := rows.Scan(&d.ID, &d.GuideID, &d.Type, &d.StorageKey, &d.MimeType, &d.Size, &d.Checksum); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ListDocumentsForModeration(ctx context.Context, limit int) ([]domain.GuideDocumentModerationItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT d.id, d.guide_id, g.display_name, g.status, g.guide_type,
		       d.type, d.mime_type, d.size, d.created_at
		FROM guide_documents d
		JOIN guide_profiles g ON g.id = d.guide_id
		ORDER BY d.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideDocumentModerationItem
	for rows.Next() {
		var item domain.GuideDocumentModerationItem
		var uploadedAt time.Time
		if err := rows.Scan(
			&item.ID, &item.GuideID, &item.GuideName, &item.GuideStatus, &item.GuideType,
			&item.Type, &item.MimeType, &item.Size, &uploadedAt,
		); err != nil {
			return nil, err
		}
		item.UploadedAt = uploadedAt.UTC().Format(time.RFC3339)
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *GuideRepo) AddCity(ctx context.Context, guideID, cityID int64, primary bool) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO guide_cities (guide_id, city_id, is_primary) VALUES ($1,$2,$3)
		ON CONFLICT (guide_id, city_id) DO UPDATE SET is_active=true, is_primary=EXCLUDED.is_primary
	`, guideID, cityID, primary)
	return err
}

func (r *GuideRepo) ListCities(ctx context.Context, guideID int64) ([]domain.GuideCityBrief, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT c.id, c.slug, c.name, co.slug, gc.is_primary
		FROM guide_cities gc
		JOIN cities c ON c.id = gc.city_id AND c.is_active = true
		JOIN countries co ON co.id = c.country_id AND co.is_active = true
		WHERE gc.guide_id = $1 AND gc.is_active = true
		ORDER BY gc.position ASC, gc.id ASC
	`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideCityBrief
	for rows.Next() {
		var c domain.GuideCityBrief
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.CountrySlug, &c.IsPrimary); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GuideRepo) RemoveCity(ctx context.Context, guideID, cityID int64) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE guide_cities SET is_active=false
		WHERE guide_id=$1 AND city_id=$2 AND is_active=true
	`, guideID, cityID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *GuideRepo) ReplaceCities(ctx context.Context, guideID int64, cityIDs []int64, primaryID int64) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if len(cityIDs) == 0 {
		if _, err := tx.Exec(ctx, `UPDATE guide_cities SET is_active=false WHERE guide_id=$1`, guideID); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE guide_cities SET is_active=false
		WHERE guide_id=$1 AND NOT (city_id = ANY($2))
	`, guideID, cityIDs); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `UPDATE guide_cities SET is_primary=false WHERE guide_id=$1`, guideID); err != nil {
		return err
	}

	effectivePrimary := primaryID
	if effectivePrimary <= 0 && len(cityIDs) > 0 {
		effectivePrimary = cityIDs[0]
	}

	for idx, cityID := range cityIDs {
		primary := cityID == effectivePrimary
		if _, err := tx.Exec(ctx, `
			INSERT INTO guide_cities (guide_id, city_id, is_primary, position) VALUES ($1,$2,$3,$4)
			ON CONFLICT (guide_id, city_id) DO UPDATE SET is_active=true, is_primary=EXCLUDED.is_primary, position=EXCLUDED.position
		`, guideID, cityID, primary, idx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *GuideRepo) ListCountries(ctx context.Context, guideID int64) ([]domain.GuideCountryBrief, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT co.id, co.slug, co.name, gc.is_primary
		FROM guide_countries gc
		JOIN countries co ON co.id = gc.country_id AND co.is_active = true
		WHERE gc.guide_id = $1 AND gc.is_active = true
		ORDER BY gc.is_primary DESC, co.name
	`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.GuideCountryBrief
	for rows.Next() {
		var c domain.GuideCountryBrief
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.IsPrimary); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GuideRepo) ReplaceCountries(ctx context.Context, guideID int64, countryIDs []int64, primaryID int64) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if len(countryIDs) == 0 {
		if _, err := tx.Exec(ctx, `UPDATE guide_countries SET is_active=false WHERE guide_id=$1`, guideID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE guide_profiles SET country_id=NULL WHERE id=$1`, guideID); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE guide_countries SET is_active=false
		WHERE guide_id=$1 AND NOT (country_id = ANY($2))
	`, guideID, countryIDs); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `UPDATE guide_countries SET is_primary=false WHERE guide_id=$1`, guideID); err != nil {
		return err
	}

	effectivePrimary := primaryID
	if effectivePrimary <= 0 && len(countryIDs) > 0 {
		effectivePrimary = countryIDs[0]
	}

	for _, countryID := range countryIDs {
		primary := countryID == effectivePrimary
		if _, err := tx.Exec(ctx, `
			INSERT INTO guide_countries (guide_id, country_id, is_primary) VALUES ($1,$2,$3)
			ON CONFLICT (guide_id, country_id) DO UPDATE SET is_active=true, is_primary=EXCLUDED.is_primary
		`, guideID, countryID, primary); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `UPDATE guide_profiles SET country_id=$2 WHERE id=$1`, guideID, effectivePrimary); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
