package postgres

import (
	"context"
	"errors"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

const maxFavoriteImport = 50

type FavoriteRepo struct{ db *DB }

func NewFavoriteRepo(db *DB) *FavoriteRepo { return &FavoriteRepo{db: db} }

func (r *FavoriteRepo) Toggle(ctx context.Context, userID int64, targetType string, targetID int64) (bool, error) {
	var id int64
	err := r.db.Pool.QueryRow(ctx, `SELECT id FROM favorites WHERE user_id=$1 AND target_type=$2 AND target_id=$3`, userID, targetType, targetID).Scan(&id)
	if err == nil {
		_, err = r.db.Pool.Exec(ctx, `DELETE FROM favorites WHERE id=$1`, id)
		return false, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	_, err = r.db.Pool.Exec(ctx, `INSERT INTO favorites (user_id, target_type, target_id) VALUES ($1,$2,$3)`, userID, targetType, targetID)
	return true, err
}

func (r *FavoriteRepo) AddMany(ctx context.Context, userID int64, items []domain.FavoriteRef) error {
	if len(items) > maxFavoriteImport {
		items = items[:maxFavoriteImport]
	}
	for _, item := range items {
		if !domain.ValidFavoriteType(item.TargetType) || item.TargetID <= 0 {
			continue
		}
		_, err := r.db.Pool.Exec(ctx, `
			INSERT INTO favorites (user_id, target_type, target_id)
			VALUES ($1,$2,$3)
			ON CONFLICT (user_id, target_type, target_id) DO NOTHING`,
			userID, item.TargetType, item.TargetID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *FavoriteRepo) List(ctx context.Context, userID int64) ([]domain.FavoriteRef, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT target_type, target_id FROM favorites WHERE user_id=$1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.FavoriteRef
	for rows.Next() {
		var item domain.FavoriteRef
		if err := rows.Scan(&item.TargetType, &item.TargetID); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *FavoriteRepo) ListEnriched(ctx context.Context, userID int64) ([]domain.FavoriteEnriched, error) {
	items, err := r.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return r.Enrich(ctx, items, false)
}

func (r *FavoriteRepo) Enrich(ctx context.Context, items []domain.FavoriteRef, publicOnly bool) ([]domain.FavoriteEnriched, error) {
	if len(items) > maxFavoriteImport {
		items = items[:maxFavoriteImport]
	}
	out := make([]domain.FavoriteEnriched, 0, len(items))
	for _, f := range items {
		item := domain.FavoriteEnriched{TargetType: f.TargetType, TargetID: f.TargetID}
		switch f.TargetType {
		case domain.FavoriteExcursion:
			q := `
				SELECT e.title, e.slug, CASE WHEN e.structured_content->>'gallery_managed' = 'true' THEN COALESCE(e.structured_content->'gallery'->>0, '') ELSE COALESCE(NULLIF(BTRIM(e.cover_image_url), ''), NULLIF(BTRIM(e.structured_content->'photo_locations'->>0), ''), '') END, COALESCE(c.name,''), e.price_from, e.currency,
					COALESCE(e.description, ''), COALESCE(e.body_html, ''), COALESCE(e.description_html, ''),
					COALESCE((SELECT AVG(r.rating)::float8 FROM guide_reviews r WHERE r.excursion_id=e.id AND r.status=$2), 0),
					COALESCE((SELECT COUNT(*)::int FROM guide_reviews r WHERE r.excursion_id=e.id AND r.status=$2), 0)
				FROM excursions e LEFT JOIN cities c ON c.id = e.city_id WHERE e.id=$1`
			args := []any{f.TargetID, domain.ReviewPublished}
			if publicOnly {
				q += ` AND e.status=$3`
				args = append(args, domain.ExcursionPublished)
			}
			err := r.db.Pool.QueryRow(ctx, q, args...).
				Scan(&item.Title, &item.Slug, &item.CoverImageURL, &item.CityName, &item.PriceFrom, &item.Currency,
					&item.Description, &item.BodyHTML, &item.DescriptionHTML, &item.RatingAvg, &item.RatingCount)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return nil, err
			}
			item.Description = favoriteExcursionPreview(item)
			item.BodyHTML = ""
			item.DescriptionHTML = ""
		case domain.FavoriteGuide:
			q := `SELECT COALESCE(NULLIF(public_name, ''), display_name), website_slug, COALESCE(avatar_url,'') FROM guide_profiles WHERE id=$1`
			args := []any{f.TargetID}
			if publicOnly {
				q += ` AND status=$2 AND ` + GuideHasPublicContactSQL("")
				args = append(args, domain.GuideStatusActive)
			}
			err := r.db.Pool.QueryRow(ctx, q, args...).
				Scan(&item.Title, &item.Slug, &item.AvatarURL)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return nil, err
			}
		case domain.FavoriteProvider:
			// Приховані бізнеси не показуються навіть власнику обраного, тому publicOnly тут не враховується.
			err := r.business(ctx, &item)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return nil, err
			}
		default:
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// business заповнює картку бізнесу, видимого в каталозі. Контакти не вибираються.
func (r *FavoriteRepo) business(ctx context.Context, item *domain.FavoriteEnriched) error {
	q := buildBusinessQuery(BusinessParams{})
	id := q.arg(item.TargetID)
	err := r.db.Pool.QueryRow(ctx, `
		SELECT pr.display_name, pr.website_slug, COALESCE(cover.url, ''), main.category_name,
			COALESCE(ci.name, ''), COALESCE(cn.name, ''),
			COALESCE(NULLIF(pr.about, ''), main.description, ''), pr.rating_avg, pr.rating_count`+
		q.from+`
		CROSS JOIN LATERAL (SELECT COALESCE(
			(SELECT ph.storage_key FROM provider_photos ph WHERE ph.provider_id = pr.id ORDER BY ph.sort_order, ph.id LIMIT 1),
			pr.avatar_url) AS url) cover`+
		q.where+" AND pr.id = "+id, q.args...).
		Scan(&item.Title, &item.Slug, &item.CoverImageURL, &item.CategoryName,
			&item.CityName, &item.CountryName, &item.Description, &item.RatingAvg, &item.RatingCount)
	if err != nil {
		return err
	}
	item.Description = favoritePreview(item.Description)
	return nil
}

var favoriteHTMLTags = regexp.MustCompile(`<[^>]*>`)

func favoriteExcursionPreview(item domain.FavoriteEnriched) string {
	value := item.DescriptionHTML
	if strings.TrimSpace(value) == "" {
		value = item.BodyHTML
	}
	if strings.TrimSpace(value) == "" {
		value = item.Description
	}
	return favoritePreview(value)
}

// favoritePreview — короткий текст без розмітки для картки.
func favoritePreview(value string) string {
	text := strings.Join(strings.Fields(sanitize.Text(favoriteHTMLTags.ReplaceAllString(value, " "))), " ")
	chars := []rune(text)
	if len(chars) <= 160 {
		return text
	}
	fragment := string(chars[:159])
	if i := strings.LastIndex(fragment, " "); i > len(fragment)/2 {
		fragment = fragment[:i]
	}
	return strings.TrimSpace(fragment) + "…"
}
