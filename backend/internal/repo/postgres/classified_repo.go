package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

const (
	ClassifiedDefaultLimit = 24
	ClassifiedMaxLimit     = 60
)

var (
	ErrClassifiedCategory = errors.New("classified: unknown category")
	ErrClassifiedCity     = errors.New("classified: unknown city")
	ErrClassifiedStatus   = errors.New("classified: action is not allowed in this status")
	ErrClassifiedRevision = errors.New("classified: changed since it was read")
	ErrClassifiedOwn      = errors.New("classified: own listing")
)

// ClassifiedLimitError — добовий ліміт вичерпано; RetryAt — коли звільниться місце.
type ClassifiedLimitError struct{ RetryAt time.Time }

func (e *ClassifiedLimitError) Error() string { return "classified: daily limit reached" }

// classifiedVisibleSQL — оголошення c автора u бачать усі. Не чекає на фонове архівування.
const classifiedVisibleSQL = `(c.status = 'published' AND c.expires_at > NOW() AND u.deleted_at IS NULL AND u.status = 'ACTIVE')`

// classifiedStatusSQL — прострочене оголошення вже archived, навіть якщо фоновий цикл до нього не дійшов.
const classifiedStatusSQL = `CASE WHEN c.status = 'published' AND c.expires_at <= NOW() THEN 'archived' ELSE c.status END`

const classifiedFromSQL = `
	FROM classifieds c
	JOIN users u ON u.id = c.user_id
	JOIN classified_categories cat ON cat.slug = c.category_slug
	LEFT JOIN cities ci ON ci.id = c.city_id`

// classifiedSelectSQL: $1 — поточний відвідувач (0 — гість).
const classifiedSelectSQL = `
	SELECT c.id, c.rubric, cat.slug, cat.name, c.title, c.description, c.price::float8, c.currency,
		c.city_id, COALESCE(ci.name, ''), COALESCE(ci.slug, ''),
		ARRAY(SELECT p.storage_key::text FROM classified_photos p WHERE p.classified_id = c.id ORDER BY p.sort_order),
		` + classifiedStatusSQL + `, c.published_at, c.expires_at,
		u.first_name, u.last_name, u.login, c.user_id, c.user_id = $1::bigint,
		(SELECT COUNT(*) FROM classified_recommendations r WHERE r.classified_id = c.id),
		EXISTS (SELECT 1 FROM classified_recommendations r WHERE r.classified_id = c.id AND r.user_id = $1::bigint),
		c.contact_text, c.contact_url, c.reject_reason, c.revision, c.created_at, c.updated_at,
		` + classifiedVisibleSQL + classifiedFromSQL

func scanClassified(row pgx.CollectableRow) (domain.Classified, error) {
	var c domain.Classified
	var first, last string
	err := row.Scan(&c.ID, &c.Rubric, &c.Category.Slug, &c.Category.Name, &c.Title, &c.Description, &c.Price, &c.Currency,
		&c.CityID, &c.CityName, &c.CitySlug, &c.Photos, &c.Status, &c.PublishedAt, &c.ExpiresAt,
		&first, &last, &c.AuthorLogin, &c.UserID, &c.IsOwn, &c.RecommendationsCount, &c.IsRecommended,
		&c.ContactText, &c.ContactURL, &c.RejectReason, &c.Revision, &c.CreatedAt, &c.UpdatedAt, &c.IsVisible)
	c.Slug = classifiedSlug(c.Title)
	c.Author.Name = classifiedAuthorName(first, last)
	return c, err
}

func classifiedSlug(title string) string { return listingSlug(title, "ogoloshennia") }

// classifiedAuthorName не розкриває прізвища, зокрема коли заповнене лише воно
// або все імʼя записане в одне поле. Логін не показуємо: він часто містить прізвище.
func classifiedAuthorName(first, last string) string {
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	var name string
	switch {
	case first == "":
	case last == "":
		name = identity.PublicName("", "", first)
	default:
		name = identity.PublicName(first, last, "")
	}
	if name == "" {
		return "Користувач"
	}
	return name
}

type ClassifiedRepo struct{ db *DB }

func NewClassifiedRepo(db *DB) *ClassifiedRepo { return &ClassifiedRepo{db: db} }

func (r *ClassifiedRepo) query(ctx context.Context, viewerID int64, tail string, args ...any) ([]domain.Classified, error) {
	rows, err := r.db.Pool.Query(ctx, classifiedSelectSQL+tail, append([]any{viewerID}, args...)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanClassified)
}

// one повертає nil, якщо оголошення немає.
func (r *ClassifiedRepo) one(ctx context.Context, viewerID int64, tail string, args ...any) (*domain.Classified, error) {
	items, err := r.query(ctx, viewerID, tail, args...)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

func (r *ClassifiedRepo) Categories(ctx context.Context) ([]domain.ClassifiedCategory, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT slug, name FROM classified_categories ORDER BY sort_order, slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ClassifiedCategory])
}

// ClassifiedParams — фільтри списків. Нульові значення не фільтрують.
type ClassifiedParams struct {
	Rubric       string
	CategorySlug string
	CitySlug     string
	CityID       int64
	Query        string
	Status       string // лише для модератора
	Limit        int
	Offset       int
}

// list — спільна частина відкритого та модераторського списків.
func (r *ClassifiedRepo) list(ctx context.Context, viewerID int64, p ClassifiedParams, cond, order string) ([]domain.Classified, int, error) {
	if p.Limit <= 0 {
		p.Limit = ClassifiedDefaultLimit
	}
	p.Limit = min(p.Limit, ClassifiedMaxLimit)
	p.Offset = max(p.Offset, 0)
	p.Query = strings.TrimSpace(p.Query)
	if utf8.RuneCountInString(p.Query) > businessMaxQueryLen {
		p.Query = string([]rune(p.Query)[:businessMaxQueryLen])
	}
	args := []any{}
	where := []string{cond}
	// $1 зайнятий відвідувачем, тому нумерація фільтрів починається з $2.
	filter := func(sql string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(sql, len(args)+1))
	}
	if p.Rubric != "" {
		filter("c.rubric = $%d", p.Rubric)
	}
	if p.CategorySlug != "" {
		filter("c.category_slug = $%d", p.CategorySlug)
	}
	if p.CityID != 0 {
		filter("c.city_id = $%d", p.CityID)
	} else if p.CitySlug != "" {
		filter("ci.slug = $%d", p.CitySlug)
	}
	if p.Query != "" {
		filter("(c.title ILIKE ANY($%[1]d) OR c.description ILIKE ANY($%[1]d))", businessSearchPatterns(p.Query))
	}
	if p.Status != "" {
		filter(classifiedStatusSQL+" = $%d", p.Status)
	}
	tail := " WHERE " + strings.Join(where, " AND ")
	var total int
	// $1 має бути в кожному запиті, інакше Postgres не визначить його тип.
	if err := r.db.Pool.QueryRow(ctx, "SELECT COUNT(*)"+classifiedFromSQL+tail+" AND $1::bigint IS NOT NULL",
		append([]any{viewerID}, args...)...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 || p.Offset >= total {
		return []domain.Classified{}, total, nil
	}
	n := len(args) + 2
	items, err := r.query(ctx, viewerID, tail+" ORDER BY "+order+fmt.Sprintf(" LIMIT $%d OFFSET $%d", n, n+1),
		append(args, p.Limit, p.Offset)...)
	return items, total, err
}

// ListPublic — оголошення, які бачать усі, спершу нові.
func (r *ClassifiedRepo) ListPublic(ctx context.Context, viewerID int64, p ClassifiedParams) ([]domain.Classified, int, error) {
	p.Status = ""
	return r.list(ctx, viewerID, p, classifiedVisibleSQL, "c.published_at DESC, c.id DESC")
}

// ListForModeration — усі оголошення; черга pending починається з найдавніших.
func (r *ClassifiedRepo) ListForModeration(ctx context.Context, p ClassifiedParams) ([]domain.Classified, int, error) {
	order := "c.updated_at DESC, c.id DESC"
	if p.Status == domain.ClassifiedStatusPending {
		order = "c.updated_at, c.id"
	}
	return r.list(ctx, 0, p, "TRUE", order)
}

// ClassifiedSitemapEntry — опубліковане оголошення для sitemap.
type ClassifiedSitemapEntry struct {
	ID        int64
	Slug      string
	Rubric    string
	UpdatedAt time.Time
}

// ListSitemap — оголошення, які бачать усі.
func (r *ClassifiedRepo) ListSitemap(ctx context.Context, limit int) ([]ClassifiedSitemapEntry, error) {
	rows, err := r.db.Pool.Query(ctx, "SELECT c.id, c.title, c.rubric, c.updated_at"+classifiedFromSQL+" WHERE "+classifiedVisibleSQL+
		" ORDER BY c.published_at DESC, c.id DESC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ClassifiedSitemapEntry, error) {
		var e ClassifiedSitemapEntry
		var title string
		err := row.Scan(&e.ID, &title, &e.Rubric, &e.UpdatedAt)
		e.Slug = classifiedSlug(title)
		return e, err
	})
}

func (r *ClassifiedRepo) GetPublic(ctx context.Context, viewerID, id int64) (*domain.Classified, error) {
	return r.one(ctx, viewerID, " WHERE c.id = $2 AND "+classifiedVisibleSQL, id)
}

// GetForReveal — оголошення, контакти якого можна показати: видиме всім або власне.
func (r *ClassifiedRepo) GetForReveal(ctx context.Context, viewerID, id int64) (*domain.Classified, error) {
	return r.one(ctx, viewerID, " WHERE c.id = $2 AND ("+classifiedVisibleSQL+" OR c.user_id = $1)", id)
}

// GetAny — для модератора, у будь-якому статусі.
func (r *ClassifiedRepo) GetAny(ctx context.Context, id int64) (*domain.Classified, error) {
	return r.one(ctx, 0, " WHERE c.id = $2", id)
}

func (r *ClassifiedRepo) ListOwn(ctx context.Context, userID int64) ([]domain.Classified, error) {
	return r.query(ctx, userID, " WHERE c.user_id = $1 ORDER BY c.created_at DESC, c.id DESC")
}

func (r *ClassifiedRepo) GetOwn(ctx context.Context, userID, id int64) (*domain.Classified, error) {
	return r.one(ctx, userID, " WHERE c.id = $2 AND c.user_id = $1", id)
}

// ClassifiedInput — форма оголошення. Price і Currency заповнені лише для sell.
type ClassifiedInput struct {
	Rubric       string
	CategorySlug string
	Title        string
	Description  string
	Price        *float64
	Currency     *string
	CityID       int64
	ContactText  string
	ContactURL   string
	Photos       []string
}

func checkClassifiedRefs(ctx context.Context, tx pgx.Tx, in ClassifiedInput) error {
	var category, city bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM classified_categories WHERE slug = $1),
			EXISTS (SELECT 1 FROM cities WHERE id = $2 AND is_active)`, in.CategorySlug, in.CityID).Scan(&category, &city); err != nil {
		return err
	}
	if !category {
		return ErrClassifiedCategory
	}
	if !city {
		return ErrClassifiedCity
	}
	return nil
}

func saveClassifiedPhotos(ctx context.Context, tx pgx.Tx, id int64, photos []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM classified_photos WHERE classified_id = $1`, id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO classified_photos (classified_id, storage_key, sort_order)
		SELECT $1, t.key, t.n - 1 FROM unnest($2::text[]) WITH ORDINALITY AS t(key, n)`, id, photos)
	return err
}

// Create надсилає оголошення на модерацію. Блокування рядка користувача впорядковує
// паралельні запити, а окремий журнал не дає обійти ліміт видаленням оголошень.
func (r *ClassifiedRepo) Create(ctx context.Context, userID int64, in ClassifiedInput) (int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := lockUser(ctx, tx, userID); err != nil {
		return 0, err
	}
	// clock_timestamp: NOW() — початок транзакції, тобто час до очікування на блокування.
	if _, err := tx.Exec(ctx, `
		DELETE FROM classified_submissions WHERE user_id = $1 AND created_at <= clock_timestamp() - INTERVAL '24 hours'`, userID); err != nil {
		return 0, err
	}
	var used int
	var retryAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*), MIN(created_at) + INTERVAL '24 hours' FROM classified_submissions WHERE user_id = $1`, userID).
		Scan(&used, &retryAt); err != nil {
		return 0, err
	}
	if used >= domain.ClassifiedDailyLimit {
		return 0, &ClassifiedLimitError{RetryAt: *retryAt}
	}
	if err := checkClassifiedRefs(ctx, tx, in); err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO classifieds (user_id, rubric, category_slug, title, description, price, currency, city_id, contact_text, contact_url)
		VALUES ($1,$2,$3,$4,$5,$6::float8::numeric,$7,$8,$9,$10) RETURNING id`,
		userID, in.Rubric, in.CategorySlug, in.Title, in.Description, in.Price, in.Currency, in.CityID, in.ContactText, in.ContactURL).
		Scan(&id); err != nil {
		return 0, err
	}
	if err := saveClassifiedPhotos(ctx, tx, id, in.Photos); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO classified_submissions (user_id, created_at) VALUES ($1, clock_timestamp())`, userID); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// lockUser впорядковує паралельні дії одного користувача, не заважаючи зовнішнім ключам.
func lockUser(ctx context.Context, tx pgx.Tx, userID int64) error {
	var one int
	return tx.QueryRow(ctx, `SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL FOR NO KEY UPDATE`, userID).Scan(&one)
}

// Update замінює форму цілком і в будь-якому статусі повертає оголошення на модерацію.
// Термін не чіпає: його визначає схвалення.
func (r *ClassifiedRepo) Update(ctx context.Context, userID, id int64, in ClassifiedInput) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	// Спершу власник: чуже оголошення — 404, а не помилка полів.
	tag, err := tx.Exec(ctx, `
		UPDATE classifieds SET status = 'pending', revision = revision + 1, updated_at = NOW()
		WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if err := checkClassifiedRefs(ctx, tx, in); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE classifieds SET rubric=$2, category_slug=$3, title=$4, description=$5, price=$6::float8::numeric, currency=$7,
			city_id=$8, contact_text=$9, contact_url=$10
		WHERE id = $1`,
		id, in.Rubric, in.CategorySlug, in.Title, in.Description, in.Price, in.Currency, in.CityID, in.ContactText, in.ContactURL); err != nil {
		return err
	}
	if err := saveClassifiedPhotos(ctx, tx, id, in.Photos); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ClassifiedRepo) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM classifieds WHERE id = $1 AND user_id = $2`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// Withdraw знімає опубліковане оголошення. Непідтверджене в архів не потрапляє:
// інакше продовження опублікувало б його без модерації.
func (r *ClassifiedRepo) Withdraw(ctx context.Context, userID, id int64) error {
	return r.ownAction(ctx, userID, id, `status = 'archived'`)
}

// Extend відраховує новий термін від сьогодні. Архівне повертається без модерації:
// в архів потрапляє лише схвалений текст, а будь-яка правка веде в pending.
// Дата публікації оновлюється лише після справжнього завершення терміну.
func (r *ClassifiedRepo) Extend(ctx context.Context, userID, id int64) error {
	return r.ownAction(ctx, userID, id, `status = 'published', reminded_at = NULL,
		published_at = CASE WHEN expires_at <= NOW() THEN NOW() ELSE published_at END,
		expires_at = NOW() + make_interval(days => $3)`, domain.ListingTermDays)
}

func (r *ClassifiedRepo) ownAction(ctx context.Context, userID, id int64, set string, args ...any) error {
	tag, err := r.db.Pool.Exec(ctx, `UPDATE classifieds SET `+set+`, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND status IN ('published', 'archived')`, append([]any{id, userID}, args...)...)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	return r.missReason(ctx, `SELECT 1 FROM classifieds WHERE id = $1 AND user_id = $2`, ErrClassifiedStatus, id, userID)
}

// missReason: запис існує, але дія не пройшла — cause; немає — pgx.ErrNoRows.
func (r *ClassifiedRepo) missReason(ctx context.Context, sql string, cause error, args ...any) error {
	var one int
	if err := r.db.Pool.QueryRow(ctx, sql, args...).Scan(&one); err != nil {
		return err
	}
	return cause
}

// Publish схвалює саме ту версію, яку бачив модератор. Правка в межах терміну
// зберігає дату й термін, щоб нею не можна було піднімати оголошення у списку.
func (r *ClassifiedRepo) Publish(ctx context.Context, id int64, revision int) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE classifieds SET status = 'published', reject_reason = '', updated_at = NOW(),
			published_at = CASE WHEN expires_at > NOW() THEN published_at ELSE NOW() END,
			reminded_at = CASE WHEN expires_at > NOW() THEN reminded_at END,
			expires_at = CASE WHEN expires_at > NOW() THEN expires_at ELSE NOW() + make_interval(days => $3) END
		WHERE id = $1 AND revision = $2 AND status IN ('pending', 'rejected')`, id, revision, domain.ListingTermDays)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	var current int
	if err := r.db.Pool.QueryRow(ctx, `SELECT revision FROM classifieds WHERE id = $1`, id).Scan(&current); err != nil {
		return err
	}
	if current != revision {
		return ErrClassifiedRevision
	}
	return ErrClassifiedStatus
}

// Reject відхиляє оголошення з черги.
func (r *ClassifiedRepo) Reject(ctx context.Context, id int64, reason string) error {
	return r.refuse(ctx, id, reason, "status = 'pending'")
}

// Unpublish знімає вже схвалене оголошення. Статус rejected, а не archived:
// архівне автор повернув би продовженням без модерації.
func (r *ClassifiedRepo) Unpublish(ctx context.Context, id int64, reason string) error {
	return r.refuse(ctx, id, reason, "status IN ('published', 'archived')")
}

func (r *ClassifiedRepo) refuse(ctx context.Context, id int64, reason, from string) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE classifieds SET status = 'rejected', reject_reason = $2, updated_at = NOW() WHERE id = $1 AND `+from, id, reason)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	return r.missReason(ctx, `SELECT 1 FROM classifieds WHERE id = $1`, ErrClassifiedStatus, id)
}

// SetRecommendation ставить або знімає голос і повертає нову кількість.
// Невидиме оголошення — pgx.ErrNoRows, власне — ErrClassifiedOwn.
func (r *ClassifiedRepo) SetRecommendation(ctx context.Context, userID, id int64, on bool) (int, error) {
	var own bool
	if err := r.db.Pool.QueryRow(ctx, `SELECT c.user_id = $2 FROM classifieds c JOIN users u ON u.id = c.user_id
		WHERE c.id = $1 AND `+classifiedVisibleSQL, id, userID).Scan(&own); err != nil {
		return 0, err
	}
	if own {
		return 0, ErrClassifiedOwn
	}
	sql := `DELETE FROM classified_recommendations WHERE classified_id = $1 AND user_id = $2`
	if on {
		sql = `INSERT INTO classified_recommendations (classified_id, user_id) SELECT id, $2 FROM classifieds WHERE id = $1
			ON CONFLICT DO NOTHING`
	}
	if _, err := r.db.Pool.Exec(ctx, sql, id, userID); err != nil {
		return 0, err
	}
	var n int
	err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM classified_recommendations WHERE classified_id = $1`, id).Scan(&n)
	return n, err
}

// ClaimExpiryReminder — те саме, що JobRepo.ClaimExpiryReminder: одне нагадування на термін.
func (r *ClassifiedRepo) ClaimExpiryReminder(ctx context.Context) (*domain.ExpiryReminder, error) {
	var m domain.ExpiryReminder
	err := r.db.Pool.QueryRow(ctx, `
		WITH due AS (
			SELECT c.id, u.id AS user_id, u.email, u.first_name
			FROM classifieds c JOIN users u ON u.id = c.user_id
			WHERE `+classifiedVisibleSQL+` AND c.reminded_at IS NULL
				AND c.expires_at <= NOW() + make_interval(days => $1)
			ORDER BY c.expires_at, c.id LIMIT 1
			FOR UPDATE OF c SKIP LOCKED
		), claimed AS (
			UPDATE classifieds c SET reminded_at = NOW() FROM due WHERE c.id = due.id
			RETURNING c.id, c.title, c.expires_at, due.user_id, due.email, due.first_name
		), note AS (
			INSERT INTO notifications (user_id, type, payload)
			SELECT user_id, 'CLASSIFIED_EXPIRING', jsonb_build_object('classified_id', id, 'title', title, 'expires_at', expires_at) FROM claimed
		)
		SELECT id, title, expires_at, user_id, email, first_name FROM claimed`, domain.ListingReminderDays).
		Scan(&m.ID, &m.Title, &m.ExpiresAt, &m.UserID, &m.Email, &m.FirstName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ArchiveExpired переводить прострочені оголошення в архів.
func (r *ClassifiedRepo) ArchiveExpired(ctx context.Context) (int64, error) {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE classifieds SET status = 'archived', updated_at = NOW() WHERE status = 'published' AND expires_at <= NOW()`)
	return tag.RowsAffected(), err
}
