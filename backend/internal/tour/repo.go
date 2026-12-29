package tour

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

// Помилки репозиторію (handlers перетворюють їх на відповіді API).
var (
	ErrNotFound           = errors.New("not found")
	ErrLocked             = errors.New("tour is under review")
	ErrNoDepartures       = errors.New("no upcoming departures")
	ErrNothingToSubmit    = errors.New("nothing to submit")
	ErrAlreadyPending     = errors.New("already pending")
	ErrNotReviewable      = errors.New("nothing to review")
	ErrDepartureInUse     = errors.New("departure has open inquiries")
	ErrDepartureImmutable = errors.New("approved departure dates cannot change")
	ErrDepartureExists    = errors.New("departure with this start date exists")
	ErrTourHasBookings    = errors.New("tour has bookings")
	ErrBadTransition      = errors.New("status transition not allowed")
	ErrPartyLocked        = errors.New("party size locked while seats are reserved")
)

// todaySQL — «сьогодні» за київським часом (те саме, що Today у Go).
const todaySQL = `(NOW() AT TIME ZONE 'Europe/Kyiv')::date`

// publicDepartureSQL — заїзд, який бачать відвідувачі (аліас d).
const publicDepartureSQL = `d.status = 'approved' AND d.start_date >= ` + todaySQL

// publicTourSQL — тур у каталозі (аліаси t, o).
const publicTourSQL = `t.status = 'PUBLISHED' AND o.status = 'active' AND EXISTS (
	SELECT 1 FROM tour_departures d WHERE d.tour_id = t.id AND ` + publicDepartureSQL + `)`

// PublicTourSQL — та сама умова для запитів інших пакетів (аліаси t — tours, o — tour_organizers).
const PublicTourSQL = publicTourSQL

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// ============================== Організатори ==============================

const organizerCols = `o.id, o.user_id, o.kind, o.name, COALESCE(NULLIF(o.public_name, ''), o.name), o.about, o.logo_url, o.phone, o.email, o.telegram,
	o.viber, o.whatsapp, o.website, o.guide_id, COALESCE(gp.website_slug, ''), o.status, o.created_at, o.updated_at`

const organizerFrom = ` FROM tour_organizers o LEFT JOIN guide_profiles gp ON gp.id = o.guide_id`

func scanOrganizer(row pgx.Row) (*Organizer, error) {
	var o Organizer
	err := row.Scan(&o.ID, &o.UserID, &o.Kind, &o.Name, &o.PublicName, &o.About, &o.LogoURL, &o.Phone, &o.Email, &o.Telegram,
		&o.Viber, &o.Whatsapp, &o.Website, &o.GuideID, &o.GuideSlug, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *Repo) GetOrganizerByUserID(ctx context.Context, userID int64) (*Organizer, error) {
	return scanOrganizer(r.pool.QueryRow(ctx, `SELECT `+organizerCols+organizerFrom+` WHERE o.user_id = $1`, userID))
}

func (r *Repo) GetOrganizerByID(ctx context.Context, id int64) (*Organizer, error) {
	return scanOrganizer(r.pool.QueryRow(ctx, `SELECT `+organizerCols+organizerFrom+` WHERE o.id = $1`, id))
}

// PublicOrganizerName скорочує прізвище приватної особи; назви компаній не змінює.
func PublicOrganizerName(kind, first, last, name string) string {
	if kind != OrganizerIndividual {
		return strings.TrimSpace(name)
	}
	return identity.PublicName(first, last, name)
}

// UpsertOrganizer створює або оновлює профіль організатора поточного користувача.
func (r *Repo) UpsertOrganizer(ctx context.Context, o *Organizer) error {
	var first, last string
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(first_name, ''), COALESCE(last_name, '') FROM users WHERE id = $1`, o.UserID,
	).Scan(&first, &last); err != nil {
		return err
	}
	o.PublicName = PublicOrganizerName(o.Kind, first, last, o.Name)
	return r.pool.QueryRow(ctx, `
		INSERT INTO tour_organizers (user_id, kind, name, about, logo_url, phone, email, telegram, viber, whatsapp, website, guide_id, public_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (user_id) DO UPDATE SET
			kind = EXCLUDED.kind, name = EXCLUDED.name, public_name = EXCLUDED.public_name, about = EXCLUDED.about, logo_url = EXCLUDED.logo_url,
			phone = EXCLUDED.phone, email = EXCLUDED.email, telegram = EXCLUDED.telegram, viber = EXCLUDED.viber,
			whatsapp = EXCLUDED.whatsapp, website = EXCLUDED.website,
			guide_id = COALESCE(EXCLUDED.guide_id, tour_organizers.guide_id),
			updated_at = NOW()
		RETURNING id, status, created_at, updated_at`,
		o.UserID, o.Kind, o.Name, o.About, o.LogoURL, o.Phone, o.Email, o.Telegram, o.Viber, o.Whatsapp, o.Website, o.GuideID, o.PublicName,
	).Scan(&o.ID, &o.Status, &o.CreatedAt, &o.UpdatedAt)
}

func (r *Repo) ListOrganizers(ctx context.Context, limit, offset int) ([]Organizer, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tour_organizers`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `SELECT `+organizerCols+`,
			(SELECT COUNT(*) FROM tours t WHERE t.organizer_id = o.id)`+organizerFrom+`
		ORDER BY o.created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Organizer
	for rows.Next() {
		var o Organizer
		if err := rows.Scan(&o.ID, &o.UserID, &o.Kind, &o.Name, &o.PublicName, &o.About, &o.LogoURL, &o.Phone, &o.Email, &o.Telegram,
			&o.Viber, &o.Whatsapp, &o.Website, &o.GuideID, &o.GuideSlug, &o.Status, &o.CreatedAt, &o.UpdatedAt, &o.TourCount); err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

func (r *Repo) SetOrganizerStatus(ctx context.Context, id int64, status string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE tour_organizers SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ================================ Категорії ================================

const categoryCols = `c.id, c.slug, c.name, c.group_code, c.sort_order, c.is_active, c.seo_title, c.seo_description, c.intro, c.image_url`

func scanCategory(row pgx.Row, withCount bool) (*Category, error) {
	var c Category
	dest := []any{&c.ID, &c.Slug, &c.Name, &c.Group, &c.SortOrder, &c.IsActive, &c.SEOTitle, &c.SEODescription, &c.Intro, &c.ImageURL}
	if withCount {
		dest = append(dest, &c.TourCount)
	}
	err := row.Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ListCategories — довідник; TourCount — кількість турів у каталозі.
func (r *Repo) ListCategories(ctx context.Context, activeOnly bool) ([]Category, error) {
	where := ""
	if activeOnly {
		where = ` WHERE c.is_active`
	}
	rows, err := r.pool.Query(ctx, `SELECT `+categoryCols+`,
			(SELECT COUNT(*) FROM tour_category_links l
				JOIN tours t ON t.id = l.tour_id
				JOIN tour_organizers o ON o.id = t.organizer_id
				WHERE l.category_id = c.id AND `+publicTourSQL+`)
		FROM tour_categories c`+where+`
		ORDER BY c.group_code, c.sort_order, c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		c, err := scanCategory(rows, true)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *Repo) GetCategoryBySlug(ctx context.Context, slug string) (*Category, error) {
	slug = ResolveCategorySlug(strings.TrimSpace(slug))
	if slug == "" {
		return nil, nil
	}
	return scanCategory(r.pool.QueryRow(ctx, `SELECT `+categoryCols+`,
			(SELECT COUNT(*) FROM tour_category_links l
				JOIN tours t ON t.id = l.tour_id
				JOIN tour_organizers o ON o.id = t.organizer_id
				WHERE l.category_id = c.id AND `+publicTourSQL+`)
		FROM tour_categories c WHERE c.slug = $1`, slug), true)
}

func (r *Repo) GetCategoryByID(ctx context.Context, id int64) (*Category, error) {
	return scanCategory(r.pool.QueryRow(ctx, `SELECT `+categoryCols+` FROM tour_categories c WHERE c.id = $1`, id), false)
}

// ActiveCategoryIDs повертає ті з ids, що існують і активні.
func (r *Repo) ActiveCategoryIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT id FROM tour_categories WHERE id = ANY($1) AND is_active`, ids)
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

func (r *Repo) CategoriesBySlugs(ctx context.Context, slugs []string) ([]Category, error) {
	resolved := make([]string, 0, len(slugs))
	for _, s := range slugs {
		s = ResolveCategorySlug(strings.TrimSpace(s))
		if s != "" {
			resolved = append(resolved, s)
		}
	}
	slugs = resolved
	if len(slugs) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT `+categoryCols+` FROM tour_categories c WHERE c.slug = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		c, err := scanCategory(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *Repo) CategorySlugTaken(ctx context.Context, slug string, exceptID int64) (bool, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tour_categories WHERE slug = $1 AND id <> $2`, slug, exceptID).Scan(&n)
	return n > 0, err
}

func (r *Repo) SaveCategory(ctx context.Context, c *Category) error {
	if c.ID == 0 {
		return r.pool.QueryRow(ctx, `
			INSERT INTO tour_categories (slug, name, group_code, sort_order, is_active, seo_title, seo_description, intro, image_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
			c.Slug, c.Name, c.Group, c.SortOrder, c.IsActive, c.SEOTitle, c.SEODescription, c.Intro, c.ImageURL).Scan(&c.ID)
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE tour_categories SET slug=$2, name=$3, group_code=$4, sort_order=$5, is_active=$6,
			seo_title=$7, seo_description=$8, intro=$9, image_url=$10, updated_at=NOW()
		WHERE id = $1`,
		c.ID, c.Slug, c.Name, c.Group, c.SortOrder, c.IsActive, c.SEOTitle, c.SEODescription, c.Intro, c.ImageURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCategory видаляє категорію разом із привʼязками до турів.
func (r *Repo) DeleteCategory(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM tour_categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) categoriesForTours(ctx context.Context, ids []int64) (map[int64][]Category, error) {
	out := map[int64][]Category{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT l.tour_id, `+categoryCols+`
		FROM tour_category_links l JOIN tour_categories c ON c.id = l.category_id
		WHERE l.tour_id = ANY($1)
		ORDER BY c.group_code, c.sort_order, c.name`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tourID int64
		var c Category
		if err := rows.Scan(&tourID, &c.ID, &c.Slug, &c.Name, &c.Group, &c.SortOrder, &c.IsActive, &c.SEOTitle, &c.SEODescription, &c.Intro, &c.ImageURL); err != nil {
			return nil, err
		}
		out[tourID] = append(out[tourID], c)
	}
	return out, rows.Err()
}

// CategoriesByIDs — категорії у порядку довідника (для показу чернетки).
func (r *Repo) CategoriesByIDs(ctx context.Context, ids []int64) ([]Category, error) {
	if len(ids) == 0 {
		return []Category{}, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT `+categoryCols+` FROM tour_categories c WHERE c.id = ANY($1)
		ORDER BY c.group_code, c.sort_order, c.name`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		c, err := scanCategory(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// ================================== Тури ==================================

const tourCols = `t.id, t.organizer_id, t.slug, t.status, t.title, t.country_id, t.start_city_id, t.destination,
	t.duration_days, t.price::float8, t.currency, t.max_participants, t.cover_image_url, t.content, t.draft_payload,
	t.changes_status, t.review_note, t.submitted_at, t.published_at, t.reviewed_at, t.created_at, t.updated_at,
	COALESCE(co.name, ''), COALESCE(co.slug, ''), COALESCE(sc.name, ''), o.name, COALESCE(NULLIF(o.public_name, ''), o.name), o.user_id, o.status, COALESCE(o.logo_url, '')`

const tourFrom = ` FROM tours t
	JOIN tour_organizers o ON o.id = t.organizer_id
	LEFT JOIN countries co ON co.id = t.country_id
	LEFT JOIN cities sc ON sc.id = t.start_city_id`

func scanTour(row pgx.Row, extra ...any) (*Tour, error) {
	var t Tour
	var content, payload []byte
	dest := []any{&t.ID, &t.OrganizerID, &t.Slug, &t.Status, &t.Title, &t.CountryID, &t.StartCityID, &t.Destination,
		&t.DurationDays, &t.Price, &t.Currency, &t.MaxParticipants, &t.CoverImageURL, &content, &payload,
		&t.ChangesStatus, &t.ReviewNote, &t.SubmittedAt, &t.PublishedAt, &t.ReviewedAt, &t.CreatedAt, &t.UpdatedAt,
		&t.CountryName, &t.CountrySlug, &t.StartCityName, &t.OrganizerName, &t.OrganizerPublicName, &t.OrganizerUserID, &t.OrganizerStatus, &t.OrganizerLogoURL}
	dest = append(dest, extra...)
	err := row.Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(content) > 0 {
		_ = json.Unmarshal(content, &t.Content)
	}
	if len(payload) > 0 && string(payload) != "null" {
		t.SetDraftPayload(payload)
		t.HasUnpublished = true
	}
	return &t, nil
}

func (r *Repo) attachCategories(ctx context.Context, tours []*Tour) error {
	ids := make([]int64, 0, len(tours))
	for _, t := range tours {
		ids = append(ids, t.ID)
	}
	m, err := r.categoriesForTours(ctx, ids)
	if err != nil {
		return err
	}
	for _, t := range tours {
		t.Categories = m[t.ID]
		if t.Categories == nil {
			t.Categories = []Category{}
		}
		t.CategoryIDs = make([]int64, 0, len(t.Categories))
		for _, c := range t.Categories {
			t.CategoryIDs = append(t.CategoryIDs, c.ID)
		}
	}
	return nil
}

// GetTour — тур за id (жива версія; draft_payload — у DraftPayload()).
func (r *Repo) GetTour(ctx context.Context, id int64) (*Tour, error) {
	t, err := scanTour(r.pool.QueryRow(ctx, `SELECT `+tourCols+tourFrom+` WHERE t.id = $1`, id))
	if err != nil || t == nil {
		return t, err
	}
	if err := r.attachCategories(ctx, []*Tour{t}); err != nil {
		return nil, err
	}
	if err := r.attachCountries(ctx, []*Tour{t}); err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repo) GetTourBySlug(ctx context.Context, slug string) (*Tour, error) {
	t, err := scanTour(r.pool.QueryRow(ctx, `SELECT `+tourCols+tourFrom+` WHERE t.slug = $1`, slug))
	if err != nil || t == nil {
		return t, err
	}
	if err := r.attachCategories(ctx, []*Tour{t}); err != nil {
		return nil, err
	}
	if err := r.attachCountries(ctx, []*Tour{t}); err != nil {
		return nil, err
	}
	return t, nil
}

// IDFromRef — id з кінця slug («karpaty-za-3-dni-15» → 15) або з числа.
func IDFromRef(ref string) (int64, bool) {
	ref = strings.TrimSpace(ref)
	if i := strings.LastIndex(ref, "-"); i >= 0 {
		ref = ref[i+1:]
	}
	id, err := strconv.ParseInt(ref, 10, 64)
	return id, err == nil && id > 0
}

// IsPublic — тур видно відвідувачам (опубліковано, організатор активний, є майбутній погоджений заїзд).
func (r *Repo) IsPublic(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tours t JOIN tour_organizers o ON o.id = t.organizer_id
		WHERE t.id = $1 AND `+publicTourSQL+`)`, id).Scan(&ok)
	return ok, err
}

func contentJSON(c Content) []byte {
	b, _ := json.Marshal(c)
	return b
}

// CreateTour створює чернетку.
func (r *Repo) CreateTour(ctx context.Context, organizerID int64, f Fields) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO tours (organizer_id, title, country_id, start_city_id, destination, duration_days, price, currency,
			max_participants, cover_image_url, content)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
		organizerID, f.Title, f.CountryID, f.StartCityID, f.Destination, f.DurationDays, f.Price, f.Currency,
		f.MaxParticipants, f.CoverImageURL, contentJSON(f.Content)).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := setCategories(ctx, tx, id, f.CategoryIDs); err != nil {
		return 0, err
	}
	if err := setCountries(ctx, tx, id, f.CountryIDs, f.CountryID); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func setCategories(ctx context.Context, tx pgx.Tx, tourID int64, ids []int64) error {
	if _, err := tx.Exec(ctx, `DELETE FROM tour_category_links WHERE tour_id = $1`, tourID); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO tour_category_links (tour_id, category_id)
		SELECT $1, c.id FROM tour_categories c WHERE c.id = ANY($2)
		ON CONFLICT DO NOTHING`, tourID, ids)
	return err
}

// applyFieldsTx записує поля в живу версію. Якщо змінилася місткість, вільні місця
// майбутніх заїздів зсуваються на різницю (не нижче 0 і не вище нової місткості).
func applyFieldsTx(ctx context.Context, tx pgx.Tx, id int64, f Fields) error {
	var oldMax int
	if err := tx.QueryRow(ctx, `SELECT max_participants FROM tours WHERE id = $1`, id).Scan(&oldMax); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE tours SET title=$2, country_id=$3, start_city_id=$4, destination=$5, duration_days=$6, price=$7,
			currency=$8, max_participants=$9, cover_image_url=$10, content=$11, updated_at=NOW()
		WHERE id = $1`,
		id, f.Title, f.CountryID, f.StartCityID, f.Destination, f.DurationDays, f.Price, f.Currency,
		f.MaxParticipants, f.CoverImageURL, contentJSON(f.Content))
	if err != nil {
		return err
	}
	if delta := f.MaxParticipants - oldMax; delta != 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE tour_departures SET seats_available = GREATEST(0, LEAST(seats_available + $2, $3)), updated_at = NOW()
			WHERE tour_id = $1 AND status <> 'cancelled' AND start_date >= `+todaySQL,
			id, delta, f.MaxParticipants); err != nil {
			return err
		}
	}
	// Тривалість — властивість тура: дати закінчення незабронованих майбутніх заїздів перераховуються.
	if _, err := tx.Exec(ctx, `
		UPDATE tour_departures SET end_date = start_date + ($2::int - 1), updated_at = NOW()
		WHERE tour_id = $1 AND status <> 'cancelled' AND start_date >= `+todaySQL+`
			AND end_date <> start_date + ($2::int - 1)`, id, f.DurationDays); err != nil {
		return err
	}
	if err := setCategories(ctx, tx, id, f.CategoryIDs); err != nil {
		return err
	}
	return setCountries(ctx, tx, id, f.CountryIDs, f.CountryID)
}

func setCountries(ctx context.Context, tx pgx.Tx, tourID int64, ids []int64, primary *int64) error {
	if _, err := tx.Exec(ctx, `DELETE FROM tour_countries WHERE tour_id = $1`, tourID); err != nil {
		return err
	}
	if len(ids) == 0 && primary != nil && *primary > 0 {
		ids = []int64{*primary}
	}
	for i, id := range ids {
		if id <= 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO tour_countries (tour_id, country_id, position)
			VALUES ($1, $2, $3)
			ON CONFLICT (tour_id, country_id) DO UPDATE SET position = EXCLUDED.position`,
			tourID, id, i+1); err != nil {
			return err
		}
	}
	if len(ids) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE tours SET country_id = $2 WHERE id = $1`, tourID, ids[0]); err != nil {
			return err
		}
	}
	return nil
}

// UpdateLive — редагування тура, який ще не опубліковано (DRAFT / REJECTED).
func (r *Repo) UpdateLive(ctx context.Context, id int64, f Fields) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := applyFieldsTx(ctx, tx, id, f); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SaveDraftPayload — правки опублікованого тура; публічна версія не змінюється.
func (r *Repo) SaveDraftPayload(ctx context.Context, id int64, f Fields) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE tours SET draft_payload = $2, changes_status = 'editing', updated_at = NOW()
		WHERE id = $1`, id, b)
	return err
}

// DiscardDraftPayload — «Скасувати зміни» опублікованого тура.
func (r *Repo) DiscardDraftPayload(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status, changes string
	if err := tx.QueryRow(ctx, `SELECT status, changes_status FROM tours WHERE id = $1 FOR UPDATE`, id).Scan(&status, &changes); err != nil {
		return err
	}
	if changes == ChangesPending {
		return ErrLocked
	}
	if _, err := tx.Exec(ctx, `UPDATE tours SET draft_payload = NULL, changes_status = '', updated_at = NOW() WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WorkingFields — поля, які бачить і редагує організатор: чернетка правок, якщо є, інакше жива версія.
func WorkingFields(t *Tour) Fields {
	if p := t.DraftPayload(); len(p) > 0 {
		var f Fields
		if json.Unmarshal(p, &f) == nil {
			return f
		}
	}
	return t.Fields
}

// ListByOrganizer — тури організатора з агрегатами заїздів.
func (r *Repo) ListByOrganizer(ctx context.Context, organizerID int64) ([]*Tour, error) {
	return r.listWithAggregates(ctx, `WHERE t.organizer_id = $1 ORDER BY t.updated_at DESC LIMIT 500`, organizerID)
}

const aggregateCols = `,
	(SELECT COUNT(*) FROM tour_departures d WHERE d.tour_id = t.id AND ` + publicDepartureSQL + `),
	(SELECT COUNT(*) FROM tour_departures d WHERE d.tour_id = t.id AND d.status = 'pending' AND d.start_date >= ` + todaySQL + `),
	(SELECT COUNT(*) FROM tour_departures d WHERE d.tour_id = t.id AND d.status = 'draft' AND d.start_date >= ` + todaySQL + `),
	nd.id, nd.start_date, nd.end_date, nd.seats_available`

const nextDepartureJoin = `
	LEFT JOIN LATERAL (
		SELECT d.id, d.start_date, d.end_date, d.seats_available FROM tour_departures d
		WHERE d.tour_id = t.id AND d.status <> 'cancelled' AND d.start_date >= ` + todaySQL + `
		ORDER BY (d.status = 'approved') DESC, d.start_date LIMIT 1
	) nd ON TRUE`

func (r *Repo) listWithAggregates(ctx context.Context, tail string, args ...any) ([]*Tour, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+tourCols+aggregateCols+tourFrom+nextDepartureJoin+` `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Tour
	for rows.Next() {
		var ndID *int64
		var ndStart, ndEnd *time.Time
		var ndSeats *int
		var upcoming, pending, drafts int
		t, err := scanTour(rows, &upcoming, &pending, &drafts, &ndID, &ndStart, &ndEnd, &ndSeats)
		if err != nil {
			return nil, err
		}
		t.UpcomingCount, t.PendingDepartures, t.DraftDepartures = upcoming, pending, drafts
		if ndID != nil && ndStart != nil && ndEnd != nil {
			seats := 0
			if ndSeats != nil {
				seats = *ndSeats
			}
			t.NextDeparture = &Departure{ID: *ndID, TourID: t.ID, StartDate: NewDate(*ndStart), EndDate: NewDate(*ndEnd), SeatsAvailable: seats}
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachCategories(ctx, out); err != nil {
		return nil, err
	}
	if err := r.attachCountries(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) attachCountries(ctx context.Context, tours []*Tour) error {
	ids := make([]int64, 0, len(tours))
	byID := map[int64]*Tour{}
	for _, t := range tours {
		ids = append(ids, t.ID)
		byID[t.ID] = t
		t.Countries = []TourCountry{}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT tc.tour_id, co.id, co.slug, co.name, tc.position
		FROM tour_countries tc
		JOIN countries co ON co.id = tc.country_id
		WHERE tc.tour_id = ANY($1)
		ORDER BY tc.tour_id, tc.position, co.name`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var tourID int64
		var c TourCountry
		if err := rows.Scan(&tourID, &c.ID, &c.Slug, &c.Name, &c.Position); err != nil {
			return err
		}
		if t := byID[tourID]; t != nil {
			t.Countries = append(t.Countries, c)
			t.CountryIDs = append(t.CountryIDs, c.ID)
		}
	}
	for _, t := range tours {
		if len(t.Countries) == 0 && t.CountryID != nil && t.CountryName != "" {
			t.Countries = []TourCountry{{ID: *t.CountryID, Slug: t.CountrySlug, Name: t.CountryName, Position: 1}}
			t.CountryIDs = []int64{*t.CountryID}
		}
	}
	return rows.Err()
}

// PublicQuery — пошук і фільтри каталогу.
type PublicQuery struct {
	Q           string
	CategoryIDs map[string][]int64 // група → категорії (OR усередині групи, AND між групами)
	CountrySlug string
	DateFrom    *Date
	DateTo      *Date
	PriceMin    *float64
	PriceMax    *float64
	DaysMin     *int
	DaysMax     *int
	OrganizerID int64
	// ActiveOwner прибирає тури організаторів, які видалили акаунт.
	ActiveOwner bool
	Sort        string
	Limit       int
	Offset      int
}

// ListPublic — каталог: лише опубліковані тури з майбутніми погодженими заїздами.
// Найближчий заїзд рахується з урахуванням фільтра дат.
func (r *Repo) ListPublic(ctx context.Context, q PublicQuery) ([]*Tour, int, error) {
	args := []any{}
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	depCond := publicDepartureSQL
	if q.DateFrom != nil {
		depCond += ` AND d.start_date >= ` + arg(q.DateFrom.Time) + `::date`
	}
	if q.DateTo != nil {
		depCond += ` AND d.start_date <= ` + arg(q.DateTo.Time) + `::date`
	}
	where := []string{
		`t.status = 'PUBLISHED'`, `o.status = 'active'`,
		`EXISTS (SELECT 1 FROM tour_departures d WHERE d.tour_id = t.id AND ` + depCond + `)`,
	}
	if s := strings.TrimSpace(q.Q); s != "" {
		p := arg("%" + strings.ToLower(s) + "%")
		where = append(where, `(LOWER(t.title) LIKE `+p+` OR LOWER(t.destination) LIKE `+p+
			` OR LOWER(COALESCE(co.name, '')) LIKE `+p+` OR LOWER(COALESCE(sc.name, '')) LIKE `+p+
			` OR LOWER(COALESCE(t.content->>'summary', '')) LIKE `+p+` OR LOWER(o.name) LIKE `+p+`)`)
	}
	for _, group := range GroupOrder {
		ids := q.CategoryIDs[group]
		if len(ids) == 0 {
			continue
		}
		where = append(where, `EXISTS (SELECT 1 FROM tour_category_links l WHERE l.tour_id = t.id AND l.category_id = ANY(`+arg(ids)+`))`)
	}
	if q.CountrySlug != "" {
		p := arg(q.CountrySlug)
		where = append(where, `EXISTS (
			SELECT 1 FROM tour_countries tc
			JOIN countries c2 ON c2.id = tc.country_id
			WHERE tc.tour_id = t.id AND (c2.slug = `+p+` OR LOWER(c2.name) = LOWER(`+p+`))
		)`)
	}
	if q.PriceMin != nil {
		where = append(where, `t.price >= `+arg(*q.PriceMin))
	}
	if q.PriceMax != nil {
		where = append(where, `t.price <= `+arg(*q.PriceMax))
	}
	if q.DaysMin != nil {
		where = append(where, `t.duration_days >= `+arg(*q.DaysMin))
	}
	if q.DaysMax != nil {
		where = append(where, `t.duration_days <= `+arg(*q.DaysMax))
	}
	if q.OrganizerID > 0 {
		where = append(where, `t.organizer_id = `+arg(q.OrganizerID))
	}
	if q.ActiveOwner {
		where = append(where, `EXISTS (SELECT 1 FROM users u WHERE u.id = o.user_id AND u.deleted_at IS NULL)`)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)`+tourFrom+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := `t.published_at DESC NULLS LAST, t.id DESC`
	switch q.Sort {
	case "price_asc":
		order = `t.price ASC, nd.start_date ASC`
	case "price_desc":
		order = `t.price DESC, nd.start_date ASC`
	case "duration":
		order = `t.duration_days ASC, nd.start_date ASC`
	case "dates", "soon":
		order = `nd.start_date ASC, t.id DESC`
	case "new", "":
		order = `t.published_at DESC NULLS LAST, t.id DESC`
	}
	limit := q.Limit
	if limit <= 0 || limit > 60 {
		limit = 24
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}
	join := `
		LEFT JOIN LATERAL (
			SELECT d.id, d.start_date, d.end_date, d.seats_available FROM tour_departures d
			WHERE d.tour_id = t.id AND ` + depCond + `
			ORDER BY d.start_date LIMIT 1
		) nd ON TRUE`
	sql := `SELECT ` + tourCols + aggregateCols + tourFrom + join + whereSQL +
		` ORDER BY ` + order + ` LIMIT ` + arg(limit) + ` OFFSET ` + arg(offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*Tour
	for rows.Next() {
		var ndID *int64
		var ndStart, ndEnd *time.Time
		var ndSeats *int
		var upcoming, pending, drafts int
		t, err := scanTour(rows, &upcoming, &pending, &drafts, &ndID, &ndStart, &ndEnd, &ndSeats)
		if err != nil {
			return nil, 0, err
		}
		t.UpcomingCount = upcoming
		if ndID != nil && ndStart != nil && ndEnd != nil {
			seats := 0
			if ndSeats != nil {
				seats = *ndSeats
			}
			t.NextDeparture = &Departure{ID: *ndID, TourID: t.ID, StartDate: NewDate(*ndStart), EndDate: NewDate(*ndEnd), SeatsAvailable: seats, Status: DepartureApproved}
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := r.attachCategories(ctx, out); err != nil {
		return nil, 0, err
	}
	if err := r.attachCountries(ctx, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// PublicCountries — країни, у яких є тури в каталозі.
func (r *Repo) PublicCountries(ctx context.Context) ([][3]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT co.slug, co.name, COUNT(DISTINCT t.id)::text
		FROM tours t
		JOIN tour_organizers o ON o.id = t.organizer_id
		JOIN tour_countries tc ON tc.tour_id = t.id
		JOIN countries co ON co.id = tc.country_id
		WHERE `+publicTourSQL+`
		GROUP BY co.slug, co.name ORDER BY co.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][3]string
	for rows.Next() {
		var v [3]string
		if err := rows.Scan(&v[0], &v[1], &v[2]); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// SitemapTours — slug і дата зміни публічних турів.
func (r *Repo) SitemapTours(ctx context.Context, limit int) ([]string, []time.Time, error) {
	rows, err := r.pool.Query(ctx, `SELECT t.slug, t.updated_at`+tourFrom+`
		WHERE `+publicTourSQL+` AND t.slug <> '' ORDER BY t.id LIMIT $1`, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var slugs []string
	var mods []time.Time
	for rows.Next() {
		var s string
		var m time.Time
		if err := rows.Scan(&s, &m); err != nil {
			return nil, nil, err
		}
		slugs = append(slugs, s)
		mods = append(mods, m)
	}
	return slugs, mods, rows.Err()
}

// ------------------------- Погодження (статуси) -------------------------

// Submit надсилає тур / зміни / нові дати на погодження.
func (r *Repo) Submit(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status, changes string
	var payload []byte
	if err := tx.QueryRow(ctx, `SELECT status, changes_status, draft_payload FROM tours WHERE id = $1 FOR UPDATE`, id).
		Scan(&status, &changes, &payload); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var active, drafts int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE status IN ('draft', 'pending', 'approved')),
			COUNT(*) FILTER (WHERE status = 'draft')
		FROM tour_departures WHERE tour_id = $1 AND start_date >= `+todaySQL, id).Scan(&active, &drafts); err != nil {
		return err
	}
	switch status {
	case StatusPending:
		return ErrAlreadyPending
	case StatusDraft, StatusRejected:
		if active == 0 {
			return ErrNoDepartures
		}
		if _, err := tx.Exec(ctx, `UPDATE tours SET status = 'PENDING', submitted_at = NOW(), review_note = '', updated_at = NOW() WHERE id = $1`, id); err != nil {
			return err
		}
	case StatusPublished:
		if changes == ChangesPending {
			return ErrAlreadyPending
		}
		hasPayload := len(payload) > 0 && string(payload) != "null"
		if !hasPayload && drafts == 0 {
			return ErrNothingToSubmit
		}
		if active == 0 {
			return ErrNoDepartures
		}
		newChanges := ChangesNone
		if hasPayload {
			newChanges = ChangesPending
		}
		if _, err := tx.Exec(ctx, `UPDATE tours SET changes_status = $2, submitted_at = NOW(), review_note = '', updated_at = NOW() WHERE id = $1`, id, newChanges); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE tour_departures SET status = 'pending', updated_at = NOW()
		WHERE tour_id = $1 AND status = 'draft' AND start_date >= `+todaySQL, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Withdraw — організатор відкликає заявку на погодження, щоб далі редагувати.
func (r *Repo) Withdraw(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status, changes string
	var payload []byte
	if err := tx.QueryRow(ctx, `SELECT status, changes_status, draft_payload FROM tours WHERE id = $1 FOR UPDATE`, id).
		Scan(&status, &changes, &payload); err != nil {
		return err
	}
	switch {
	case status == StatusPending:
		if _, err := tx.Exec(ctx, `UPDATE tours SET status = 'DRAFT', updated_at = NOW() WHERE id = $1`, id); err != nil {
			return err
		}
	case status == StatusPublished:
		next := ChangesNone
		if len(payload) > 0 && string(payload) != "null" {
			next = ChangesEditing
		}
		if _, err := tx.Exec(ctx, `UPDATE tours SET changes_status = $2, updated_at = NOW() WHERE id = $1`, id, next); err != nil {
			return err
		}
	default:
		return ErrNotReviewable
	}
	if _, err := tx.Exec(ctx, `UPDATE tour_departures SET status = 'draft', updated_at = NOW() WHERE tour_id = $1 AND status = 'pending'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Approve — рішення адміністратора «погодити». Для першої публікації slugFn формує адресу.
// Для опублікованого тура застосовує draft_payload; до того відвідувачі бачать попередню версію.
func (r *Repo) Approve(ctx context.Context, id, adminID int64, slugFn func(title string, id int64) string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status, changes, slug, title string
	var payload []byte
	if err := tx.QueryRow(ctx, `SELECT status, changes_status, draft_payload, slug, title FROM tours WHERE id = $1 FOR UPDATE`, id).
		Scan(&status, &changes, &payload, &slug, &title); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var pendingDeps int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM tour_departures WHERE tour_id = $1 AND status = 'pending'`, id).Scan(&pendingDeps); err != nil {
		return err
	}
	switch status {
	case StatusPending:
		if slug == "" && slugFn != nil {
			slug = slugFn(title, id)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE tours SET status = 'PUBLISHED', slug = $2, published_at = COALESCE(published_at, NOW()),
				reviewed_at = NOW(), reviewed_by = $3, review_note = '', updated_at = NOW()
			WHERE id = $1`, id, slug, adminID); err != nil {
			return err
		}
	case StatusPublished:
		hasPayload := len(payload) > 0 && string(payload) != "null"
		if changes != ChangesPending && pendingDeps == 0 {
			return ErrNotReviewable
		}
		if changes == ChangesPending && hasPayload {
			var f Fields
			if err := json.Unmarshal(payload, &f); err != nil {
				return fmt.Errorf("draft payload: %w", err)
			}
			if err := applyFieldsTx(ctx, tx, id, f); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE tours SET draft_payload = CASE WHEN changes_status = 'pending' THEN NULL ELSE draft_payload END,
				changes_status = CASE WHEN changes_status = 'pending' THEN '' ELSE changes_status END,
				reviewed_at = NOW(), reviewed_by = $2, review_note = '', updated_at = NOW()
			WHERE id = $1`, id, adminID); err != nil {
			return err
		}
	default:
		return ErrNotReviewable
	}
	if _, err := tx.Exec(ctx, `UPDATE tour_departures SET status = 'approved', updated_at = NOW() WHERE tour_id = $1 AND status = 'pending'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Reject — відмова. Неопублікований тур стає REJECTED (чернетка з причиною);
// опублікований лишається у каталозі в попередній версії, правки повертаються на доопрацювання.
func (r *Repo) Reject(ctx context.Context, id, adminID int64, note string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status, changes string
	if err := tx.QueryRow(ctx, `SELECT status, changes_status FROM tours WHERE id = $1 FOR UPDATE`, id).Scan(&status, &changes); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var pendingDeps int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM tour_departures WHERE tour_id = $1 AND status = 'pending'`, id).Scan(&pendingDeps); err != nil {
		return err
	}
	switch status {
	case StatusPending:
		if _, err := tx.Exec(ctx, `UPDATE tours SET status = 'REJECTED', review_note = $2, reviewed_at = NOW(), reviewed_by = $3, updated_at = NOW() WHERE id = $1`,
			id, note, adminID); err != nil {
			return err
		}
	case StatusPublished:
		if changes != ChangesPending && pendingDeps == 0 {
			return ErrNotReviewable
		}
		if _, err := tx.Exec(ctx, `
			UPDATE tours SET changes_status = CASE WHEN changes_status = 'pending' THEN 'rejected' ELSE changes_status END,
				review_note = $2, reviewed_at = NOW(), reviewed_by = $3, updated_at = NOW()
			WHERE id = $1`, id, note, adminID); err != nil {
			return err
		}
	default:
		return ErrNotReviewable
	}
	if _, err := tx.Exec(ctx, `UPDATE tour_departures SET status = 'draft', updated_at = NOW() WHERE tour_id = $1 AND status = 'pending'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Unpublish знімає тур з каталогу (організатор або адміністратор). Неопубліковані правки
// переносяться в чернетку, щоб нічого не загубилося. Повторна публікація — через погодження.
func (r *Repo) Unpublish(ctx context.Context, id int64, note string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status string
	var payload []byte
	if err := tx.QueryRow(ctx, `SELECT status, draft_payload FROM tours WHERE id = $1 FOR UPDATE`, id).Scan(&status, &payload); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if status != StatusPublished {
		return ErrNotReviewable
	}
	if len(payload) > 0 && string(payload) != "null" {
		var f Fields
		if json.Unmarshal(payload, &f) == nil {
			if err := applyFieldsTx(ctx, tx, id, f); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE tours SET status = 'DRAFT', draft_payload = NULL, changes_status = '',
		review_note = $2, updated_at = NOW() WHERE id = $1`, id, note); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE tour_departures SET status = 'draft', updated_at = NOW() WHERE tour_id = $1 AND status = 'pending'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DeleteTour — лише якщо немає підтверджених заявок.
func (r *Repo) DeleteTour(ctx context.Context, id int64) error {
	var booked int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tour_inquiries WHERE tour_id = $1 AND seats_reserved > 0 AND status = 'booked'`, id).Scan(&booked); err != nil {
		return err
	}
	if booked > 0 {
		return ErrTourHasBookings
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM tours WHERE id = $1`, id)
	return err
}

// ListForReview — черга погодження: нові тури, правки опублікованих і нові дати.
func (r *Repo) ListForReview(ctx context.Context, queue string) ([]*Tour, error) {
	switch queue {
	case "all":
		return r.listWithAggregates(ctx, `ORDER BY t.updated_at DESC LIMIT 300`)
	case "published":
		return r.listWithAggregates(ctx, `WHERE t.status = 'PUBLISHED' ORDER BY t.updated_at DESC LIMIT 300`)
	case "rejected":
		return r.listWithAggregates(ctx, `WHERE t.status = 'REJECTED' OR t.changes_status = 'rejected' ORDER BY t.updated_at DESC LIMIT 300`)
	case "draft":
		return r.listWithAggregates(ctx, `WHERE t.status = 'DRAFT' ORDER BY t.updated_at DESC LIMIT 300`)
	}
	return r.listWithAggregates(ctx, `WHERE t.status = 'PENDING' OR t.changes_status = 'pending'
		OR (t.status = 'PUBLISHED' AND EXISTS (SELECT 1 FROM tour_departures d WHERE d.tour_id = t.id AND d.status = 'pending'))
		ORDER BY t.submitted_at ASC NULLS LAST, t.id LIMIT 300`)
}

// ================================= Заїзди =================================

const departureCols = `d.id, d.tour_id, d.start_date, d.end_date, d.seats_available, d.seats_manual_at, d.status, d.series_id, d.created_at,
	(SELECT COALESCE(SUM(i.seats_reserved), 0) FROM tour_inquiries i WHERE i.departure_id = d.id AND i.status IN ('booked', 'done')),
	(SELECT COUNT(*) FROM tour_inquiries i WHERE i.departure_id = d.id AND i.status IN ('new', 'discussing', 'pending', 'booked'))`

func scanDeparture(row pgx.Row) (*Departure, error) {
	var d Departure
	var start, end time.Time
	err := row.Scan(&d.ID, &d.TourID, &start, &end, &d.SeatsAvailable, &d.SeatsManualAt, &d.Status, &d.SeriesID, &d.CreatedAt,
		&d.BookedCount, &d.OpenInquiries)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.StartDate, d.EndDate = NewDate(start), NewDate(end)
	return &d, nil
}

func (r *Repo) queryDepartures(ctx context.Context, sql string, args ...any) ([]Departure, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Departure{}
	for rows.Next() {
		d, err := scanDeparture(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

// ListDepartures — усі заїзди тура для кабінету (включно з минулими і скасованими).
func (r *Repo) ListDepartures(ctx context.Context, tourID int64) ([]Departure, error) {
	return r.queryDepartures(ctx, `SELECT `+departureCols+` FROM tour_departures d WHERE d.tour_id = $1
		ORDER BY d.start_date DESC LIMIT 1000`, tourID)
}

// PublicDepartures — майбутні погоджені заїзди (минулі приховано).
func (r *Repo) PublicDepartures(ctx context.Context, tourID int64) ([]Departure, error) {
	return r.queryDepartures(ctx, `SELECT `+departureCols+` FROM tour_departures d WHERE d.tour_id = $1 AND `+publicDepartureSQL+`
		ORDER BY d.start_date LIMIT 400`, tourID)
}

func (r *Repo) GetDeparture(ctx context.Context, id int64) (*Departure, error) {
	return scanDeparture(r.pool.QueryRow(ctx, `SELECT `+departureCols+` FROM tour_departures d WHERE d.id = $1`, id))
}

// CreateDepartures додає заїзди (статус draft — до погодження). Дати, які вже є, пропускаються.
func (r *Repo) CreateDepartures(ctx context.Context, tourID int64, starts []Date, durationDays, seats int, seriesID string) (created []Date, skipped []Date, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)
	for _, s := range starts {
		end := EndForDuration(s, durationDays)
		tag, err := tx.Exec(ctx, `
			INSERT INTO tour_departures (tour_id, start_date, end_date, seats_available, status, series_id)
			SELECT $1, $2::date, $3::date, $4, 'draft', $5
			WHERE NOT EXISTS (SELECT 1 FROM tour_departures WHERE tour_id = $1 AND start_date = $2::date AND status <> 'cancelled')`,
			tourID, s.Time, end.Time, seats, seriesID)
		if err != nil {
			return nil, nil, err
		}
		if tag.RowsAffected() == 0 {
			skipped = append(skipped, s)
		} else {
			created = append(created, s)
		}
	}
	return created, skipped, tx.Commit(ctx)
}

// MoveDeparture змінює дату ще не погодженого заїзду.
func (r *Repo) MoveDeparture(ctx context.Context, id int64, start Date, durationDays int) error {
	d, err := r.GetDeparture(ctx, id)
	if err != nil {
		return err
	}
	if d == nil {
		return ErrNotFound
	}
	if d.Status != DepartureDraft {
		return ErrDepartureImmutable
	}
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tour_departures WHERE tour_id = $1 AND start_date = $2::date AND id <> $3 AND status <> 'cancelled')`,
		d.TourID, start.Time, id).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrDepartureExists
	}
	_, err = r.pool.Exec(ctx, `UPDATE tour_departures SET start_date = $2::date, end_date = $3::date, updated_at = NOW() WHERE id = $1`,
		id, start.Time, EndForDuration(start, durationDays).Time)
	return err
}

// RemoveDeparture: непогоджений заїзд видаляється, погоджений — скасовується
// (лише без відкритих заявок, щоб нікого не загубити).
func (r *Repo) RemoveDeparture(ctx context.Context, id int64) error {
	d, err := r.GetDeparture(ctx, id)
	if err != nil {
		return err
	}
	if d == nil {
		return ErrNotFound
	}
	if d.OpenInquiries > 0 {
		return ErrDepartureInUse
	}
	if d.Status == DepartureDraft || d.Status == DeparturePending {
		var hasInquiries bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tour_inquiries WHERE departure_id = $1)`, id).Scan(&hasInquiries); err != nil {
			return err
		}
		if !hasInquiries {
			_, err := r.pool.Exec(ctx, `DELETE FROM tour_departures WHERE id = $1`, id)
			return err
		}
	}
	_, err = r.pool.Exec(ctx, `UPDATE tour_departures SET status = 'cancelled', updated_at = NOW() WHERE id = $1`, id)
	return err
}

// AdjustSeats — ручне коригування місць організатором (актуальне значення, «заповнено»,
// записи поза сайтом). Наступні підтвердження і скасування змінюють уже нове значення.
func (r *Repo) AdjustSeats(ctx context.Context, departureID, actorUserID int64, mode string, value int, note string) (*Departure, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var seats, capacity int
	err = tx.QueryRow(ctx, `
		SELECT d.seats_available, t.max_participants FROM tour_departures d JOIN tours t ON t.id = d.tour_id
		WHERE d.id = $1 FOR UPDATE OF d`, departureID).Scan(&seats, &capacity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	next, err := ManualSeats(mode, value, seats, capacity)
	if err != nil {
		return nil, err
	}
	if next != seats {
		if _, err := tx.Exec(ctx, `UPDATE tour_departures SET seats_available = $2, seats_manual_at = NOW(), updated_at = NOW() WHERE id = $1`,
			departureID, next); err != nil {
			return nil, err
		}
		if err := logSeats(ctx, tx, departureID, nil, actorUserID, next-seats, next, "manual_"+mode, note); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetDeparture(ctx, departureID)
}

func logSeats(ctx context.Context, tx pgx.Tx, departureID int64, inquiryID *int64, actor int64, delta, after int, reason, note string) error {
	var actorArg any
	if actor > 0 {
		actorArg = actor
	}
	if len([]rune(note)) > 500 {
		note = string([]rune(note)[:500])
	}
	_, err := tx.Exec(ctx, `INSERT INTO tour_seat_log (departure_id, inquiry_id, actor_user_id, delta, seats_after, reason, note)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, departureID, inquiryID, actorArg, delta, after, reason, note)
	return err
}

func (r *Repo) SeatLog(ctx context.Context, departureID int64) ([]SeatLogEntry, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, departure_id, inquiry_id, delta, seats_after, reason, note, created_at
		FROM tour_seat_log WHERE departure_id = $1 ORDER BY id DESC LIMIT 100`, departureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SeatLogEntry{}
	for rows.Next() {
		var e SeatLogEntry
		if err := rows.Scan(&e.ID, &e.DepartureID, &e.InquiryID, &e.Delta, &e.SeatsAfter, &e.Reason, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ================================= Заявки =================================

const inquirySelect = `SELECT i.id, i.tour_id, i.departure_id, i.organizer_id, i.tourist_user_id, i.status, i.party_size,
		i.seats_reserved, i.phone, i.telegram, i.notes, i.cancel_reason, i.cancelled_by, i.first_reply_at, i.closed_at, i.created_at, i.updated_at,
		t.title, t.slug, t.status, t.price, t.currency, d.start_date, d.end_date, d.seats_available, o.name, COALESCE(NULLIF(o.public_name, ''), o.name), o.user_id,
		TRIM(BOTH FROM COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, '')), u.email,
		(SELECT COUNT(*) FROM tour_inquiry_messages m WHERE m.inquiry_id = i.id AND m.kind = 'text'
			AND m.id > COALESCE(rd.last_read_message_id, 0) AND COALESCE(m.author_user_id, 0) <> $1),
		lm.created_at, COALESCE(lm.body, '')
	FROM tour_inquiries i
	JOIN tours t ON t.id = i.tour_id
	JOIN tour_departures d ON d.id = i.departure_id
	JOIN tour_organizers o ON o.id = i.organizer_id
	JOIN users u ON u.id = i.tourist_user_id
	LEFT JOIN tour_inquiry_reads rd ON rd.inquiry_id = i.id AND rd.user_id = $1
	LEFT JOIN LATERAL (
		SELECT body, created_at FROM tour_inquiry_messages WHERE inquiry_id = i.id ORDER BY id DESC LIMIT 1
	) lm ON TRUE`

func scanInquiry(row pgx.Row) (*Inquiry, error) {
	var in Inquiry
	var start, end time.Time
	err := row.Scan(&in.ID, &in.TourID, &in.DepartureID, &in.OrganizerID, &in.TouristUserID, &in.Status, &in.PartySize,
		&in.SeatsReserved, &in.Phone, &in.Telegram, &in.Notes, &in.CancelReason, &in.CancelledBy, &in.FirstReplyAt, &in.ClosedAt, &in.CreatedAt, &in.UpdatedAt,
		&in.TourTitle, &in.TourSlug, &in.TourStatus, &in.TourPrice, &in.TourCurrency, &start, &end, &in.SeatsAvailable, &in.OrganizerName, &in.OrganizerPublicName, &in.OrganizerUserID,
		&in.TouristName, &in.TouristEmail, &in.Unread, &in.LastMessageAt, &in.LastPreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	in.StartDate, in.EndDate = NewDate(start), NewDate(end)
	if r := []rune(in.LastPreview); len(r) > 120 {
		in.LastPreview = string(r[:120]) + "…"
	}
	return &in, nil
}

// forViewer показує мандрівнику публічну назву організатора замість повної.
func forViewer(userID int64) func(*Inquiry, error) (*Inquiry, error) {
	return func(in *Inquiry, err error) (*Inquiry, error) {
		if in != nil && userID == in.TouristUserID {
			in.OrganizerName = in.OrganizerPublicName
		}
		return in, err
	}
}

func (r *Repo) GetInquiry(ctx context.Context, id, viewerUserID int64) (*Inquiry, error) {
	return forViewer(viewerUserID)(scanInquiry(r.pool.QueryRow(ctx, inquirySelect+` WHERE i.id = $2`, viewerUserID, id)))
}

// FindOpenInquiry — відкрита заявка туриста на цей заїзд (щоб не дублювати).
func (r *Repo) FindOpenInquiry(ctx context.Context, touristUserID, departureID int64) (*Inquiry, error) {
	return forViewer(touristUserID)(scanInquiry(r.pool.QueryRow(ctx, inquirySelect+` WHERE i.tourist_user_id = $2 AND i.departure_id = $3
		AND i.status IN ('new', 'discussing', 'pending', 'booked') ORDER BY i.id DESC LIMIT 1`, touristUserID, touristUserID, departureID)))
}

// FindOpenInquiryByTour — будь-яка відкрита заявка туриста на цей тур.
func (r *Repo) FindOpenInquiryByTour(ctx context.Context, touristUserID, tourID int64) (*Inquiry, error) {
	return forViewer(touristUserID)(scanInquiry(r.pool.QueryRow(ctx, inquirySelect+` WHERE i.tourist_user_id = $2 AND i.tour_id = $3
		AND i.status IN ('new', 'discussing', 'pending', 'booked') ORDER BY i.id DESC LIMIT 1`, touristUserID, touristUserID, tourID)))
}

func inquiryStatusClause(filter string) string {
	switch filter {
	case InquiryNew, InquiryDiscussing, InquiryPending, InquiryBooked:
		return ` AND i.status = '` + filter + `'`
	case "archive":
		return ` AND i.status IN ('done', 'cancelled')`
	case "open":
		return ` AND i.status IN ('new', 'discussing', 'pending', 'booked')`
	}
	return ""
}

// ListInquiries — заявки туриста (touristUserID > 0) або організатора (organizerID > 0).
func (r *Repo) ListInquiries(ctx context.Context, touristUserID, organizerID, departureID int64, filter string, viewerUserID int64) ([]Inquiry, error) {
	where := ` WHERE ($2 = 0 OR i.tourist_user_id = $2) AND ($3 = 0 OR i.organizer_id = $3) AND ($4 = 0 OR i.departure_id = $4)`
	rows, err := r.pool.Query(ctx, inquirySelect+where+inquiryStatusClause(filter)+
		` ORDER BY COALESCE(lm.created_at, i.created_at) DESC LIMIT 200`, viewerUserID, touristUserID, organizerID, departureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Inquiry{}
	for rows.Next() {
		in, err := forViewer(viewerUserID)(scanInquiry(rows))
		if err != nil {
			return nil, err
		}
		out = append(out, *in)
	}
	return out, rows.Err()
}

func (r *Repo) CountInquiryBuckets(ctx context.Context, organizerID int64) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, `SELECT status, COUNT(*) FROM tour_inquiries WHERE organizer_id = $1 GROUP BY status`, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{InquiryNew: 0, InquiryDiscussing: 0, InquiryPending: 0, InquiryBooked: 0}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		out[s] = n
	}
	return out, rows.Err()
}

func (r *Repo) CreateInquiry(ctx context.Context, in *Inquiry) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO tour_inquiries (tour_id, departure_id, organizer_id, tourist_user_id, status, party_size, phone, telegram, notes)
		VALUES ($1,$2,$3,$4,'new',$5,$6,$7,$8) RETURNING id, created_at, updated_at`,
		in.TourID, in.DepartureID, in.OrganizerID, in.TouristUserID, in.PartySize, in.Phone, in.Telegram, in.Notes,
	).Scan(&in.ID, &in.CreatedAt, &in.UpdatedAt)
}

// TransitionResult — що змінилося при зміні статусу.
type TransitionResult struct {
	From    string
	To      string
	Seats   SeatChange
	Changed bool
}

// TransitionInquiry змінює статус заявки і в тій самій транзакції — вільні місця заїзду.
// Рядки заявки і заїзду блокуються (FOR UPDATE), тому паралельні або повторні запити
// не спишуть і не повернуть місця двічі: стан утримання зберігається в seats_reserved.
func (r *Repo) TransitionInquiry(ctx context.Context, id, actorUserID int64, role, next, reason string) (*TransitionResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var status string
	var party, reserved int
	var departureID int64
	err = tx.QueryRow(ctx, `SELECT status, party_size, seats_reserved, departure_id FROM tour_inquiries WHERE id = $1 FOR UPDATE`, id).
		Scan(&status, &party, &reserved, &departureID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	res := &TransitionResult{From: status, To: next}
	if !CanTransition(status, next, role) {
		return nil, ErrBadTransition
	}
	var seats, capacity int
	if err := tx.QueryRow(ctx, `
		SELECT d.seats_available, t.max_participants FROM tour_departures d JOIN tours t ON t.id = d.tour_id
		WHERE d.id = $1 FOR UPDATE OF d`, departureID).Scan(&seats, &capacity); err != nil {
		return nil, err
	}
	change, err := ApplyInquirySeats(next, party, reserved, seats, capacity)
	if err != nil {
		return nil, err
	}
	res.Seats = change
	if change.Seats != seats {
		if _, err := tx.Exec(ctx, `UPDATE tour_departures SET seats_available = $2, updated_at = NOW() WHERE id = $1`, departureID, change.Seats); err != nil {
			return nil, err
		}
	}
	if change.Reason != "" {
		idCopy := id
		if err := logSeats(ctx, tx, departureID, &idCopy, actorUserID, change.Seats-seats, change.Seats, change.Reason, ""); err != nil {
			return nil, err
		}
	}
	if status != next || change.Reserved != reserved {
		res.Changed = true
		closed := next == InquiryDone || next == InquiryCancelled
		var cancelReason, cancelledBy any = nil, nil
		if next == InquiryCancelled {
			cancelReason, cancelledBy = reason, role
		}
		if _, err := tx.Exec(ctx, `
			UPDATE tour_inquiries SET status = $2, seats_reserved = $3,
				cancel_reason = COALESCE($4, cancel_reason), cancelled_by = COALESCE($5, cancelled_by),
				closed_at = CASE WHEN $6 THEN COALESCE(closed_at, NOW()) ELSE NULL END,
				updated_at = NOW()
			WHERE id = $1`, id, next, change.Reserved, cancelReason, cancelledBy, closed); err != nil {
			return nil, err
		}
	}
	return res, tx.Commit(ctx)
}

// SetPartySize — змінити кількість учасників, поки місця не утримуються.
func (r *Repo) SetPartySize(ctx context.Context, id int64, size int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE tour_inquiries SET party_size = $2, updated_at = NOW() WHERE id = $1 AND seats_reserved = 0`, id, size)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrPartyLocked
	}
	return nil
}

func (r *Repo) InsertMessage(ctx context.Context, m *Message) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO tour_inquiry_messages (inquiry_id, author_user_id, author_role, kind, body)
		VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		m.InquiryID, m.AuthorUserID, m.AuthorRole, m.Kind, m.Body).Scan(&m.ID, &m.CreatedAt)
}

func (r *Repo) TouchFirstReply(ctx context.Context, inquiryID int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE tour_inquiries SET first_reply_at = COALESCE(first_reply_at, NOW()),
		status = CASE WHEN status = 'new' THEN 'discussing' ELSE status END, updated_at = NOW() WHERE id = $1`, inquiryID)
	return err
}

func (r *Repo) ListMessages(ctx context.Context, inquiryID, after int64) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.inquiry_id, m.author_user_id, m.author_role,
			CASE
				WHEN m.author_role = 'organizer' THEN COALESCE(NULLIF(TRIM(COALESCE(NULLIF(o.public_name, ''), o.name)), ''), 'Організатор')
				WHEN m.author_role = 'admin' THEN 'Підтримка Gaido'
				WHEN m.author_role = 'tourist' THEN TRIM(BOTH FROM COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, ''))
				ELSE ''
			END,
			m.kind, m.body, m.created_at
		FROM tour_inquiry_messages m
		JOIN tour_inquiries i ON i.id = m.inquiry_id
		JOIN tour_organizers o ON o.id = i.organizer_id
		LEFT JOIN users u ON u.id = m.author_user_id
		WHERE m.inquiry_id = $1 AND m.id > $2
		ORDER BY m.id LIMIT 500`, inquiryID, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.InquiryID, &m.AuthorUserID, &m.AuthorRole, &m.AuthorName, &m.Kind, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repo) MarkRead(ctx context.Context, inquiryID, userID, lastID int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO tour_inquiry_reads (inquiry_id, user_id, last_read_message_id) VALUES ($1,$2,$3)
		ON CONFLICT (inquiry_id, user_id) DO UPDATE
		SET last_read_message_id = GREATEST(tour_inquiry_reads.last_read_message_id, EXCLUDED.last_read_message_id)`,
		inquiryID, userID, lastID)
	return err
}

func (r *Repo) PeerLastRead(ctx context.Context, inquiryID, peerUserID int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(last_read_message_id), 0) FROM tour_inquiry_reads WHERE inquiry_id = $1 AND user_id = $2`,
		inquiryID, peerUserID).Scan(&id)
	return id, err
}

// UnreadForUser — кількість непрочитаних повідомлень у заявках на тури (для бейджа в кабінеті).
func (r *Repo) UnreadForUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tour_inquiry_messages m
		JOIN tour_inquiries i ON i.id = m.inquiry_id
		JOIN tour_organizers o ON o.id = i.organizer_id
		LEFT JOIN tour_inquiry_reads rd ON rd.inquiry_id = i.id AND rd.user_id = $1
		WHERE (i.tourist_user_id = $1 OR o.user_id = $1) AND m.kind = 'text'
			AND m.id > COALESCE(rd.last_read_message_id, 0) AND COALESCE(m.author_user_id, 0) <> $1`, userID).Scan(&n)
	return n, err
}

// GetTourWithAggregates — тур з агрегатами заїздів (для кабінету).
func (r *Repo) GetTourWithAggregates(ctx context.Context, id int64) (*Tour, error) {
	list, err := r.listWithAggregates(ctx, `WHERE t.id = $1`, id)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return list[0], nil
}

func (r *Repo) CountryExists(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM countries WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

func (r *Repo) CityExists(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cities WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}
