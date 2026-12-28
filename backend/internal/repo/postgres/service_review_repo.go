package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	ErrServiceReviewOwn      = errors.New("service review: own business")
	ErrServiceReviewExists   = errors.New("service review: already published")
	ErrServiceReviewStatus   = errors.New("service review: action is not allowed in this status")
	ErrServiceReviewRevision = errors.New("service review: revision conflict")
)

// ServiceReviewRepo — відгуки про послуги: platform_reviews з target_type 'provider' або 'offering'.
// Відгуки про перевезення — у TransportReviewRepo.
type ServiceReviewRepo struct{ db *DB }

func NewServiceReviewRepo(db *DB) *ServiceReviewRepo { return &ServiceReviewRepo{db: db} }

const (
	serviceReviewTypesSQL = `('` + domain.ReviewTargetProvider + `', '` + domain.ReviewTargetOffering + `')`

	// serviceReviewFromSQL звʼязує відгук r з бізнесом pr; для відгуку про послугу заповнено ofr.
	serviceReviewFromSQL = `
	FROM platform_reviews r
	LEFT JOIN service_offerings ofr ON r.target_type = '` + domain.ReviewTargetOffering + `' AND ofr.id = r.target_id
	LEFT JOIN providers pr ON pr.id = CASE WHEN r.target_type = '` + domain.ReviewTargetProvider + `' THEN r.target_id ELSE ofr.provider_id END
	JOIN users a ON a.id = r.author_id
	WHERE r.target_type IN ` + serviceReviewTypesSQL

	// businessVisibleSQL — бізнес pr видно в каталозі. Ті самі умови, що й у buildBusinessQuery.
	businessVisibleSQL = `(` + businessPublicStatusSQL + `
		AND EXISTS (SELECT 1 FROM users u WHERE u.id = pr.user_id AND u.deleted_at IS NULL)
		AND EXISTS (SELECT 1 FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
			WHERE o.provider_id = pr.id AND ` + businessPublicOfferingSQL + `))`
)

// ListPublished повертає опубліковані відгуки про видимі бізнеси, від нових до старих, та їх кількість.
// providerID = 0 — про всі бізнеси.
func (r *ServiceReviewRepo) ListPublished(ctx context.Context, providerID int64, limit, offset int) ([]domain.ServiceReview, int, error) {
	from := serviceReviewFromSQL + ` AND r.status = $1 AND ($2::bigint = 0 OR pr.id = $2) AND ` + businessVisibleSQL
	var total int
	if err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*)`+from, domain.PlatformReviewPublished, providerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT x.*, COALESCE(ci.name, ''), COALESCE(ci.slug, '')
		FROM (
			SELECT r.id, a.first_name, a.last_name, CASE WHEN a.deleted_at IS NULL THEN a.avatar_url ELSE '' END,
				r.rating, r.body, r.created_at, pr.id AS provider_id, pr.display_name, pr.website_slug,
				COALESCE((SELECT o.title FROM service_offerings o JOIN service_categories sc ON sc.id = o.category_id
					WHERE o.id = ofr.id AND `+businessPublicOfferingSQL+`), '')`+from+`
			ORDER BY r.created_at DESC, r.id DESC LIMIT $3 OFFSET $4
		) x
		JOIN providers pr ON pr.id = x.provider_id
		LEFT JOIN cities ci ON ci.id = `+businessCityIDSQL+`
		ORDER BY x.created_at DESC, x.id DESC`, domain.PlatformReviewPublished, providerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []domain.ServiceReview{}
	for rows.Next() {
		var rv domain.ServiceReview
		if err := rows.Scan(&rv.ID, &rv.AuthorFirstName, &rv.AuthorLastName, &rv.AvatarURL,
			&rv.Rating, &rv.Body, &rv.CreatedAt, &rv.ProviderID, &rv.ServiceName, &rv.ServiceSlug, &rv.OfferingTitle,
			&rv.CityName, &rv.CitySlug); err != nil {
			return nil, 0, err
		}
		items = append(items, rv)
	}
	return items, total, rows.Err()
}

// Save створює відгук або оновлює неопублікований; кожна версія йде на модерацію.
// Прихований або неіснуючий бізнес чи послуга — pgx.ErrNoRows.
func (r *ServiceReviewRepo) Save(ctx context.Context, authorID int64, targetType string, targetID int64, rating int, body string) (id int64, created bool, err error) {
	target := `SELECT pr.user_id FROM providers pr WHERE pr.id = $1 AND ` + businessVisibleSQL
	if targetType == domain.ReviewTargetOffering {
		target = `SELECT pr.user_id
			FROM service_offerings o
			JOIN service_categories sc ON sc.id = o.category_id
			JOIN providers pr ON pr.id = o.provider_id
			WHERE o.id = $1 AND ` + businessPublicOfferingSQL + ` AND ` + businessVisibleSQL
	}
	var ownerID int64
	if err := r.db.Pool.QueryRow(ctx, target, targetID).Scan(&ownerID); err != nil {
		return 0, false, err
	}
	if ownerID == authorID {
		return 0, false, ErrServiceReviewOwn
	}
	err = r.db.Pool.QueryRow(ctx, `
		INSERT INTO platform_reviews (author_id, target_type, target_id, rating, body, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (author_id, target_type, target_id) DO UPDATE SET
			rating = EXCLUDED.rating, body = EXCLUDED.body, status = EXCLUDED.status,
			reject_reason = '', revision = platform_reviews.revision + 1, updated_at = NOW()
		WHERE platform_reviews.status <> $7
		RETURNING id, revision = 1`,
		authorID, targetType, targetID, rating, body, domain.PlatformReviewPending, domain.PlatformReviewPublished).Scan(&id, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrServiceReviewExists
	}
	return id, created, err
}

const ownServiceReviewColsSQL = `r.id, r.target_type, r.target_id, COALESCE(pr.id, 0),
	COALESCE(pr.display_name, ''), COALESCE(pr.website_slug, ''), COALESCE(ofr.title, ''),
	r.rating, r.body, r.status, r.reject_reason, r.created_at, r.updated_at`

func ownServiceReviewDest(rv *domain.OwnServiceReview) []any {
	return []any{&rv.ID, &rv.TargetType, &rv.TargetID, &rv.ProviderID, &rv.ServiceName, &rv.ServiceSlug, &rv.OfferingTitle,
		&rv.Rating, &rv.Body, &rv.Status, &rv.RejectReason, &rv.CreatedAt, &rv.UpdatedAt}
}

// ListOwn повертає відгуки автора в будь-якому статусі. providerID = 0 — про всі бізнеси.
func (r *ServiceReviewRepo) ListOwn(ctx context.Context, authorID, providerID int64, limit, offset int) ([]domain.OwnServiceReview, int, error) {
	const from = serviceReviewFromSQL + ` AND r.author_id = $1 AND ($2::bigint = 0 OR pr.id = $2)`
	var total int
	if err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*)`+from, authorID, providerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Pool.Query(ctx, `SELECT `+ownServiceReviewColsSQL+from+`
		ORDER BY r.updated_at DESC, r.id DESC LIMIT $3 OFFSET $4`, authorID, providerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []domain.OwnServiceReview{}
	for rows.Next() {
		var rv domain.OwnServiceReview
		if err := rows.Scan(ownServiceReviewDest(&rv)...); err != nil {
			return nil, 0, err
		}
		items = append(items, rv)
	}
	return items, total, rows.Err()
}

const moderatedServiceReviewSQL = `SELECT ` + ownServiceReviewColsSQL + `,
	r.revision, TRIM(a.first_name || ' ' || a.last_name), a.login` + serviceReviewFromSQL

func scanModeratedServiceReview(row pgx.Row) (*domain.ModeratedServiceReview, error) {
	var rv domain.ModeratedServiceReview
	if err := row.Scan(append(ownServiceReviewDest(&rv.OwnServiceReview), &rv.Revision, &rv.AuthorName, &rv.AuthorLogin)...); err != nil {
		return nil, err
	}
	return &rv, nil
}

// ListForModeration: черга PENDING — від найстаріших, решта — від нових. Порожній status — усі.
func (r *ServiceReviewRepo) ListForModeration(ctx context.Context, status string, limit, offset int) ([]domain.ModeratedServiceReview, int, error) {
	var total int
	if err := r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM platform_reviews WHERE target_type IN `+serviceReviewTypesSQL+` AND ($1 = '' OR status = $1)`,
		status).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := `r.updated_at DESC, r.id DESC`
	if status == domain.PlatformReviewPending {
		order = `r.updated_at, r.id`
	}
	rows, err := r.db.Pool.Query(ctx, moderatedServiceReviewSQL+`
		AND ($1 = '' OR r.status = $1) ORDER BY `+order+` LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []domain.ModeratedServiceReview{}
	for rows.Next() {
		rv, err := scanModeratedServiceReview(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rv)
	}
	return items, total, rows.Err()
}

func (r *ServiceReviewRepo) GetForModeration(ctx context.Context, id int64) (*domain.ModeratedServiceReview, error) {
	return scanModeratedServiceReview(r.db.Pool.QueryRow(ctx, moderatedServiceReviewSQL+` AND r.id = $1`, id))
}

// Publish публікує саме ту версію, яку бачив модератор, і перераховує рейтинг.
func (r *ServiceReviewRepo) Publish(ctx context.Context, id int64, revision int) error {
	return r.setStatus(ctx, id, revision, domain.PlatformReviewPublished, "")
}

// Reject відхиляє відгук із черги або знімає опублікований; рейтинг змінюється лише в другому випадку.
func (r *ServiceReviewRepo) Reject(ctx context.Context, id int64, reason string) error {
	return r.setStatus(ctx, id, 0, domain.PlatformReviewRejected, reason)
}

func (r *ServiceReviewRepo) setStatus(ctx context.Context, id int64, revision int, status, reason string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var providerID, offeringID int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(pr.id, 0), COALESCE(ofr.id, 0)`+serviceReviewFromSQL+` AND r.id = $1`, id).
		Scan(&providerID, &offeringID); err != nil {
		return err
	}
	// Рядок бізнесу блокується першим: рішення про його відгуки виконуються по черзі,
	// і кожен перерахунок бачить попередній.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM providers WHERE id = $1 FOR NO KEY UPDATE`, providerID); err != nil {
		return err
	}
	var old string
	var current int
	if err := tx.QueryRow(ctx, `SELECT status, revision FROM platform_reviews WHERE id = $1 FOR UPDATE`, id).Scan(&old, &current); err != nil {
		return err
	}
	if revision > 0 && revision != current {
		return ErrServiceReviewRevision
	}
	if old == status {
		return ErrServiceReviewStatus
	}
	if _, err := tx.Exec(ctx, `
		UPDATE platform_reviews SET status = $2, reject_reason = $3, updated_at = NOW() WHERE id = $1`, id, status, reason); err != nil {
		return err
	}
	if old == domain.PlatformReviewPublished || status == domain.PlatformReviewPublished {
		if err := recalcServiceRating(ctx, tx, providerID, offeringID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// recalcServiceRating рахує рейтинг бізнесу за всіма опублікованими відгуками про нього та його послуги,
// а рейтинг послуги — лише за її відгуками. Відгуки про перевезення не враховуються.
func recalcServiceRating(ctx context.Context, tx pgx.Tx, providerID, offeringID int64) error {
	if _, err := tx.Exec(ctx, `
		UPDATE providers p SET rating_avg = s.avg, rating_count = s.n
		FROM (
			SELECT COALESCE(AVG(r.rating), 0)::numeric(3,2) AS avg, COUNT(*)::int AS n
			FROM platform_reviews r
			WHERE r.status = $2 AND ((r.target_type = $3 AND r.target_id = $1)
				OR (r.target_type = $4 AND r.target_id IN (SELECT id FROM service_offerings WHERE provider_id = $1)))
		) s
		WHERE p.id = $1`,
		providerID, domain.PlatformReviewPublished, domain.ReviewTargetProvider, domain.ReviewTargetOffering); err != nil {
		return err
	}
	if offeringID == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		UPDATE service_offerings o SET rating_avg = s.avg, rating_count = s.n
		FROM (
			SELECT COALESCE(AVG(rating), 0)::numeric(3,2) AS avg, COUNT(*)::int AS n
			FROM platform_reviews WHERE status = $2 AND target_type = $3 AND target_id = $1
		) s
		WHERE o.id = $1`, offeringID, domain.PlatformReviewPublished, domain.ReviewTargetOffering)
	return err
}
