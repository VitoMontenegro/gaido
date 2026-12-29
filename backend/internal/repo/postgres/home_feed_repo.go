package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// HomeFeedRepo — вибірки для головної порталу, яких немає в каталогах розділів.
type HomeFeedRepo struct{ db *DB }

func NewHomeFeedRepo(db *DB) *HomeFeedRepo { return &HomeFeedRepo{db: db} }

type HomeRoute struct {
	RideID      int64
	From, To    string
	Carrier     string
	VehicleType string
}

// NewestRoutes повертає опубліковані рейси, від нових до старих. Беруться лише рейси, де на найближчий
// виїзд ще можна сісти в першому місті й доїхати до останнього. countrySlug — країна виїзду або прибуття.
func (r *HomeFeedRepo) NewestRoutes(ctx context.Context, countrySlug string, limit int) ([]HomeRoute, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT l.id, cf.name, ct.name,
			COALESCE(NULLIF(l.company_name, ''), NULLIF(cp.display_name, ''), p.display_name),
			COALESCE(v.vehicle_type, '')
		FROM transport_listings l
		JOIN providers p ON p.id = l.provider_id
		JOIN users u ON u.id = p.user_id AND u.deleted_at IS NULL
		LEFT JOIN carrier_profiles cp ON cp.provider_id = l.provider_id
		JOIN LATERAL (
			SELECT f.city_id AS from_id, t.city_id AS to_id, d.vehicle_id
			FROM transport_listing_departures d
			JOIN transport_departure_stops f ON f.departure_id = d.id
			JOIN transport_departure_stops t ON t.departure_id = d.id AND t.position > f.position
			WHERE d.listing_id = l.id AND `+transportWholeRouteSQL+`
				AND `+transportSegmentOpenSQL+` AND `+transportSegmentFreeSQL+` > 0
			ORDER BY d.depart_on, d.id LIMIT 1
		) n ON TRUE
		JOIN cities cf ON cf.id = n.from_id
		JOIN cities ct ON ct.id = n.to_id
		LEFT JOIN carrier_vehicles v ON v.id = COALESCE(n.vehicle_id, l.vehicle_id)
		WHERE l.status = $1 AND cp.status IS DISTINCT FROM $2
			AND ($3 = '' OR EXISTS (SELECT 1 FROM countries co WHERE co.slug = $3 AND co.id IN (cf.country_id, ct.country_id)))
		ORDER BY l.created_at DESC, l.id DESC LIMIT $4`,
		domain.TransportListingPublished, domain.CarrierStatusSuspended, countrySlug, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[HomeRoute])
}

// HomeReview — відгук разом з імʼям з акаунта; назовні віддається лише скорочене імʼя.
type HomeReview struct {
	ID        int64
	AuthorID  int64
	FirstName string
	LastName  string
	Rating    int
	Text      string
	CreatedAt time.Time
	IsTour    bool
}

// newestReviews виконує запит із колонками HomeReview. Однаковий текст того самого автора
// (наприклад, про бізнес і про його послугу) рахується одним відгуком — найновішим.
func (r *HomeFeedRepo) newestReviews(ctx context.Context, query string, args ...any) ([]HomeReview, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, author_id, first_name, last_name, rating, body, created_at, is_tour FROM (
			SELECT DISTINCT ON (author_id, BTRIM(REGEXP_REPLACE(body, '\s+', ' ', 'g'))) *
			FROM (`+query+`) r
			WHERE BTRIM(body) <> ''
			ORDER BY author_id, BTRIM(REGEXP_REPLACE(body, '\s+', ' ', 'g')), created_at DESC, id DESC
		) x
		ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[HomeReview])
}

// GuideReviews — про екскурсії та тури, які відкриваються на сайті.
func (r *HomeFeedRepo) GuideReviews(ctx context.Context, limit int) ([]HomeReview, error) {
	return r.newestReviews(ctx, `
		SELECT gr.id, gr.author_id, a.first_name, a.last_name, gr.rating, gr.text AS body, gr.created_at,
			gr.tour_id IS NOT NULL AS is_tour
		FROM guide_reviews gr
		JOIN users a ON a.id = gr.author_id
		WHERE gr.status = $2 AND (
			EXISTS (SELECT 1 FROM excursions e JOIN guide_profiles g ON g.id = e.guide_id
				WHERE e.id = gr.excursion_id AND e.status = $3 AND g.status = $4)
			OR EXISTS (SELECT 1 FROM tours t JOIN tour_organizers o ON o.id = t.organizer_id
				JOIN users ou ON ou.id = o.user_id AND ou.deleted_at IS NULL
				WHERE t.id = gr.tour_id AND `+tour.PublicTourSQL+`))`,
		limit, domain.ReviewPublished, domain.ExcursionPublished, domain.GuideStatusActive)
}

// TransportReviews — про перевізників, чий профіль не призупинено й акаунт не видалено.
func (r *HomeFeedRepo) TransportReviews(ctx context.Context, limit int) ([]HomeReview, error) {
	return r.newestReviews(ctx, `
		SELECT pr.id, pr.author_id, a.first_name, a.last_name, pr.rating, pr.body, pr.created_at, FALSE AS is_tour
		FROM platform_reviews pr
		JOIN carrier_profiles cp ON cp.provider_id = pr.target_id AND cp.status <> $3
		JOIN providers p ON p.id = pr.target_id
		JOIN users ou ON ou.id = p.user_id AND ou.deleted_at IS NULL
		JOIN users a ON a.id = pr.author_id
		WHERE pr.target_type = $4 AND pr.status = $2`,
		limit, domain.PlatformReviewPublished, domain.CarrierStatusSuspended, domain.ReviewTargetCarrier)
}

// ServiceReviews — про бізнеси, які видно в каталозі, та їхні послуги.
func (r *HomeFeedRepo) ServiceReviews(ctx context.Context, limit int) ([]HomeReview, error) {
	return r.newestReviews(ctx, `
		SELECT r.id, r.author_id, a.first_name, a.last_name, r.rating, r.body, r.created_at, FALSE AS is_tour`+
		serviceReviewFromSQL+` AND r.status = $2 AND `+businessVisibleSQL,
		limit, domain.PlatformReviewPublished)
}
