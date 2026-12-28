package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

const (
	// Лист, який не вдалося надіслати за три дні, уже не потрібен.
	transportMailMaxAge   = `INTERVAL '3 days'`
	transportMailAttempts = 6
)

// notifyTransportTx створює сповіщення на сайті та, якщо email=true, ставить лист у чергу.
func notifyTransportTx(ctx context.Context, tx pgx.Tx, userID int64, kind string, n domain.TransportNotice, email bool) error {
	payload, err := json.Marshal(n)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		WITH n AS (INSERT INTO notifications (user_id, type, payload) VALUES ($1, $2, $3) RETURNING id)
		INSERT INTO transport_notification_mails (notification_id) SELECT id FROM n WHERE $4`, userID, kind, payload, email)
	return err
}

// notifyCarrierTx сповіщає власника рейсу; маршрут і назва в сповіщенні заповнюються тут.
func notifyCarrierTx(ctx context.Context, tx pgx.Tx, listingID int64, kind string, n domain.TransportNotice) error {
	var userID int64
	var s domain.TransportNoticeSettings
	err := tx.QueryRow(ctx, `
		SELECT p.user_id, COALESCE(s.moderation_email, TRUE), COALESCE(s.cancellation_email, TRUE), `+transportRouteSQL+`
		FROM transport_listings l JOIN providers p ON p.id = l.provider_id
		LEFT JOIN transport_notification_settings s ON s.user_id = p.user_id
		WHERE l.id = $1`, listingID).Scan(&userID, &s.ModerationEmail, &s.CancellationEmail, &n.Route)
	if err != nil {
		return err
	}
	n.RideID = listingID
	email := s.CancellationEmail
	if kind == domain.NoticeTransportRidePublished || kind == domain.NoticeTransportRideNeedsChanges {
		email = s.ModerationEmail
	}
	return notifyTransportTx(ctx, tx, userID, kind, n, email)
}

// transportRouteSQL — «Київ → Відень» для рейсу l.
const transportRouteSQL = `COALESCE((
	SELECT (array_agg(c.name ORDER BY s.sort_order))[1] || ' → ' || (array_agg(c.name ORDER BY s.sort_order DESC))[1]
	FROM transport_listing_stops s JOIN cities c ON c.id = s.city_id WHERE s.listing_id = l.id), '')`

func (r *TransportRepo) NoticeSettings(ctx context.Context, userID int64) (domain.TransportNoticeSettings, error) {
	s := domain.TransportNoticeSettings{ModerationEmail: true, CancellationEmail: true}
	err := r.db.Pool.QueryRow(ctx, `SELECT moderation_email, cancellation_email FROM transport_notification_settings WHERE user_id = $1`,
		userID).Scan(&s.ModerationEmail, &s.CancellationEmail)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return s, err
}

func (r *TransportRepo) SaveNoticeSettings(ctx context.Context, userID int64, s domain.TransportNoticeSettings) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO transport_notification_settings (user_id, moderation_email, cancellation_email) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET moderation_email = EXCLUDED.moderation_email,
			cancellation_email = EXCLUDED.cancellation_email, updated_at = NOW()`, userID, s.ModerationEmail, s.CancellationEmail)
	return err
}

// ClaimNoticeMails бере листи з черги. Наступну спробу призначено одразу: якщо сервер зупиниться
// посеред надсилання, лист не загубиться, а інший екземпляр API не надішле його одночасно.
func (r *TransportRepo) ClaimNoticeMails(ctx context.Context, limit int) ([]domain.TransportNoticeMail, error) {
	rows, err := r.db.Pool.Query(ctx, `
		WITH due AS (
			SELECT m.notification_id FROM transport_notification_mails m
			JOIN notifications n ON n.id = m.notification_id
			WHERE m.sent_at IS NULL AND m.next_attempt_at <= NOW() AND m.attempts < $2
				AND n.created_at > NOW() - `+transportMailMaxAge+`
			ORDER BY m.notification_id LIMIT $1 FOR UPDATE OF m SKIP LOCKED
		), claimed AS (
			UPDATE transport_notification_mails m
			SET attempts = m.attempts + 1, next_attempt_at = NOW() + INTERVAL '5 minutes' * power(2, m.attempts)
			FROM due WHERE m.notification_id = due.notification_id RETURNING m.notification_id
		)
		SELECT n.id, n.user_id, n.type, n.payload FROM notifications n JOIN claimed c ON c.notification_id = n.id ORDER BY n.id`,
		limit, transportMailAttempts)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.TransportNoticeMail])
}

func (r *TransportRepo) MarkNoticeMailSent(ctx context.Context, notificationID int64) error {
	_, err := r.db.Pool.Exec(ctx, `UPDATE transport_notification_mails SET sent_at = NOW() WHERE notification_id = $1`, notificationID)
	return err
}
