package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	ErrTransportReviewOwn      = errors.New("transport review: own carrier")
	ErrTransportReviewNotReady = errors.New("transport review: trip is not confirmed or not finished")
	ErrTransportReviewExists   = errors.New("transport review: carrier already reviewed")
	ErrTransportReviewStatus   = errors.New("transport review: action is not allowed in this status")
	ErrTransportReviewRevision = errors.New("transport review: revision conflict")
)

// TransportReviewRepo — відгуки пасажирів про перевізників: platform_reviews з target_type='carrier'.
type TransportReviewRepo struct{ db *DB }

func NewTransportReviewRepo(db *DB) *TransportReviewRepo { return &TransportReviewRepo{db: db} }

// transportTripDoneSQL — перевізник підтвердив бронювання, і поїздка вже відбулася (аліас b).
// Дати беруться зі знімка в бронюванні, тому правка рейсу на них не впливає; без дати відгук недоступний.
// Бронювання, створене вже після виїзду, поїздкою не вважається.
const transportTripDoneSQL = `COALESCE(b.status IN ('confirmed', 'completed')
	AND GREATEST(b.depart_on, b.arrive_on) <= ` + transportTodaySQL + `
	AND (b.created_at AT TIME ZONE 'Europe/Kyiv')::date <= b.depart_on, FALSE)`

// AttachToBookings додає до бронювань пасажира його відгуки та ознаку, чи можна зараз написати відгук.
func (r *TransportReviewRepo) AttachToBookings(ctx context.Context, userID int64, items []domain.TransportBooking) error {
	if len(items) == 0 {
		return nil
	}
	byID := make(map[int64]*domain.TransportBooking, len(items))
	ids := make([]int64, 0, len(items))
	for i := range items {
		byID[items[i].ID] = &items[i]
		ids = append(ids, items[i].ID)
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT b.id,
			p.user_id IS DISTINCT FROM b.user_id AND `+transportTripDoneSQL+`
				AND (pr.id IS NULL OR (pr.status <> $3 AND (pr.booking_id IS NULL OR pr.booking_id = b.id))),
			COALESCE(pr.booking_id = b.id, FALSE),
			COALESCE(pr.id, 0), COALESCE(pr.rating, 0), COALESCE(pr.body, ''), COALESCE(pr.status, ''), COALESCE(pr.reject_reason, '')
		FROM transport_bookings b
		JOIN providers p ON p.id = b.provider_id
		LEFT JOIN platform_reviews pr
			ON pr.author_id = b.user_id AND pr.target_type = $4 AND pr.target_id = b.provider_id
		WHERE b.user_id = $1 AND b.id = ANY($2)`,
		userID, ids, domain.PlatformReviewPublished, domain.ReviewTargetCarrier)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var can, here bool
		var rv domain.TransportBookingReview
		if err := rows.Scan(&id, &can, &here, &rv.ID, &rv.Rating, &rv.Body, &rv.Status, &rv.RejectReason); err != nil {
			return err
		}
		b := byID[id]
		b.CanReview = can
		if here {
			b.Review = &rv
		}
	}
	return rows.Err()
}

// Save створює відгук за бронюванням або оновлює неопублікований; кожна версія знову йде на модерацію.
func (r *TransportReviewRepo) Save(ctx context.Context, userID, bookingID int64, rating int, body string) (*domain.TransportBookingReview, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var providerID, listingID int64
	var own, done bool
	// FOR UPDATE: перевізник не може скасувати бронювання між перевіркою і записом.
	if err := tx.QueryRow(ctx, `
		SELECT b.provider_id, b.listing_id, COALESCE(p.user_id = b.user_id, FALSE), `+transportTripDoneSQL+`
		FROM transport_bookings b
		JOIN providers p ON p.id = b.provider_id
		WHERE b.id = $1 AND b.user_id = $2
		FOR UPDATE OF b`, bookingID, userID).Scan(&providerID, &listingID, &own, &done); err != nil {
		return nil, err
	}
	if own {
		return nil, ErrTransportReviewOwn
	}
	if !done {
		return nil, ErrTransportReviewNotReady
	}

	rv := domain.TransportBookingReview{Rating: rating, Body: body}
	err = tx.QueryRow(ctx, `
		INSERT INTO platform_reviews (author_id, target_type, target_id, rating, body, status, listing_id, booking_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (author_id, target_type, target_id) DO UPDATE SET
			rating = EXCLUDED.rating, body = EXCLUDED.body, status = EXCLUDED.status,
			listing_id = EXCLUDED.listing_id, booking_id = EXCLUDED.booking_id,
			reject_reason = '', revision = platform_reviews.revision + 1, updated_at = NOW()
		WHERE platform_reviews.status <> $9
			AND (platform_reviews.booking_id IS NULL OR platform_reviews.booking_id = EXCLUDED.booking_id)
		RETURNING id, status`,
		userID, domain.ReviewTargetCarrier, providerID, rating, body, domain.PlatformReviewPending,
		listingID, bookingID, domain.PlatformReviewPublished).Scan(&rv.ID, &rv.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTransportReviewExists
	}
	if err != nil {
		return nil, err
	}
	return &rv, tx.Commit(ctx)
}

const moderatedTransportReviewSQL = `
	SELECT pr.id, pr.status, pr.rating, pr.body, pr.reject_reason, pr.revision, pr.created_at, pr.updated_at,
		TRIM(u.first_name || ' ' || u.last_name), u.login,
		COALESCE(NULLIF(cp.display_name, ''), p.display_name, ''),
		COALESCE(NULLIF(cp.website_slug, ''), p.website_slug, ''),
		cf.name, cf.slug, ct.name, ct.slug,
		b.id, b.status, COALESCE(b.depart_on::text, '')
	FROM platform_reviews pr
	JOIN users u ON u.id = pr.author_id
	LEFT JOIN providers p ON p.id = pr.target_id
	LEFT JOIN carrier_profiles cp ON cp.provider_id = pr.target_id
	LEFT JOIN transport_bookings b ON b.id = pr.booking_id
	LEFT JOIN LATERAL (
		SELECT city_id FROM transport_listing_stops WHERE listing_id = pr.listing_id ORDER BY sort_order LIMIT 1
	) sf ON TRUE
	LEFT JOIN LATERAL (
		SELECT city_id FROM transport_listing_stops WHERE listing_id = pr.listing_id ORDER BY sort_order DESC LIMIT 1
	) st ON TRUE
	LEFT JOIN cities cf ON cf.id = sf.city_id AND sf.city_id <> st.city_id
	LEFT JOIN cities ct ON ct.id = st.city_id AND sf.city_id <> st.city_id
	WHERE pr.target_type = '` + domain.ReviewTargetCarrier + `'`

func scanModeratedTransportReview(row pgx.Row) (*domain.ModeratedTransportReview, error) {
	var rv domain.ModeratedTransportReview
	var fromName, fromSlug, toName, toSlug, bookingStatus *string
	var bookingID *int64
	var departOn string
	if err := row.Scan(&rv.ID, &rv.Status, &rv.Rating, &rv.Body, &rv.RejectReason, &rv.Revision, &rv.CreatedAt, &rv.UpdatedAt,
		&rv.AuthorName, &rv.AuthorLogin, &rv.CarrierName, &rv.CarrierSlug,
		&fromName, &fromSlug, &toName, &toSlug, &bookingID, &bookingStatus, &departOn); err != nil {
		return nil, err
	}
	if fromName != nil && toName != nil {
		rv.Route = &domain.TransportReviewRoute{
			From: domain.TransportRouteCity{Name: *fromName, Slug: *fromSlug},
			To:   domain.TransportRouteCity{Name: *toName, Slug: *toSlug},
		}
	}
	if bookingID != nil {
		rv.Booking = &domain.ModeratedReviewBooking{ID: *bookingID, Status: *bookingStatus, DepartOn: departOn}
	}
	return &rv, nil
}

// ListForModeration: черга PENDING — від найстаріших, решта — від нових. Порожній status — усі.
func (r *TransportReviewRepo) ListForModeration(ctx context.Context, status string, limit, offset int) ([]domain.ModeratedTransportReview, int, error) {
	var total int
	if err := r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM platform_reviews WHERE target_type = $1 AND ($2 = '' OR status = $2)`,
		domain.ReviewTargetCarrier, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := `pr.updated_at DESC, pr.id DESC`
	if status == domain.PlatformReviewPending {
		order = `pr.updated_at, pr.id`
	}
	rows, err := r.db.Pool.Query(ctx, moderatedTransportReviewSQL+`
		AND ($1 = '' OR pr.status = $1) ORDER BY `+order+` LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []domain.ModeratedTransportReview{}
	for rows.Next() {
		rv, err := scanModeratedTransportReview(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rv)
	}
	return items, total, rows.Err()
}

func (r *TransportReviewRepo) GetForModeration(ctx context.Context, id int64) (*domain.ModeratedTransportReview, error) {
	return scanModeratedTransportReview(r.db.Pool.QueryRow(ctx, moderatedTransportReviewSQL+` AND pr.id = $1`, id))
}

// Publish публікує саме ту версію, яку бачив модератор.
func (r *TransportReviewRepo) Publish(ctx context.Context, id int64, revision int) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE platform_reviews SET status = $3, reject_reason = '', updated_at = NOW()
		WHERE id = $1 AND target_type = $4 AND revision = $2 AND status <> $3`,
		id, revision, domain.PlatformReviewPublished, domain.ReviewTargetCarrier)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	rv, err := r.GetForModeration(ctx, id)
	if err != nil {
		return err
	}
	if rv.Revision != revision {
		return ErrTransportReviewRevision
	}
	return ErrTransportReviewStatus
}

// Reject відхиляє відгук із черги або знімає вже опублікований.
func (r *TransportReviewRepo) Reject(ctx context.Context, id int64, reason string) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE platform_reviews SET status = $3, reject_reason = $2, updated_at = NOW()
		WHERE id = $1 AND target_type = $4 AND status <> $3`,
		id, reason, domain.PlatformReviewRejected, domain.ReviewTargetCarrier)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	if _, err := r.GetForModeration(ctx, id); err != nil {
		return err
	}
	return ErrTransportReviewStatus
}
