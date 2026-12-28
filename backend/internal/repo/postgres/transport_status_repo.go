package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	// ErrTransportStatus — дія недоступна в поточному статусі рейсу.
	ErrTransportStatus = errors.New("transport: action is not allowed in the current status")
	// ErrTransportRevision — рейс змінено після того, як його відкрив модератор.
	ErrTransportRevision = errors.New("transport: ride has changed")
)

// TransportBookedError — на ці дати є активні бронювання, які спершу треба скасувати.
type TransportBookedError struct{ Dates []string }

func (e *TransportBookedError) Error() string { return "transport: ride has active bookings" }

// lockListingTx блокує виїзди й рейс до кінця транзакції. Порядок той самий, що й у бронюванні: спершу виїзди.
func lockListingTx(ctx context.Context, tx pgx.Tx, listingID, providerID int64) (status string, err error) {
	if _, err := tx.Exec(ctx, `SELECT id FROM transport_listing_departures WHERE listing_id = $1 ORDER BY id FOR UPDATE`, listingID); err != nil {
		return "", err
	}
	err = tx.QueryRow(ctx, `SELECT status FROM transport_listings WHERE id = $1 AND provider_id = $2 FOR NO KEY UPDATE`,
		listingID, providerID).Scan(&status)
	return status, err
}

// moderatedContentTx — тексти й маршрути, які бачить пасажир: рейсу та виїздів, змінених окремо.
// Якщо зʼявилося щось нове, опублікований рейс знову йде на модерацію.
func moderatedContentTx(ctx context.Context, tx pgx.Tx, listingID int64) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT jsonb_build_array(company_name, driver_names, description)::text FROM transport_listings WHERE id = $1
		UNION ALL
		SELECT jsonb_build_array(l.extra_info, (
			SELECT jsonb_agg(jsonb_build_array(s.city_id, s.place, s.place_details, s.transfer_note) ORDER BY s.sort_order)
			FROM transport_listing_stops s WHERE s.listing_id = l.id))::text
		FROM transport_listings l WHERE l.id = $1
		UNION ALL
		SELECT jsonb_build_array(d.extra_info, (
			SELECT jsonb_agg(jsonb_build_array(s.city_id, s.place, s.place_details, s.transfer_note) ORDER BY s.position)
			FROM transport_departure_stops s WHERE s.departure_id = d.id))::text
		FROM transport_listing_departures d WHERE d.listing_id = $1 AND d.customized AND `+transportChangeableSQL, listingID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// remoderateTx повертає опублікований рейс на модерацію, якщо порівняно з before зʼявився новий текст або маршрут.
func remoderateTx(ctx context.Context, tx pgx.Tx, listingID int64, before []string) (bool, error) {
	now, err := moderatedContentTx(ctx, tx, listingID)
	if err != nil || !slices.ContainsFunc(now, func(s string) bool { return !slices.Contains(before, s) }) {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE transport_listings SET status = $2 WHERE id = $1`, listingID, domain.TransportListingPending)
	return err == nil, err
}

func bookedDates(items []transportBooking) error {
	if len(items) == 0 {
		return nil
	}
	dates := make([]string, len(items))
	for i, b := range items {
		dates[i] = b.DepartOn
	}
	return &TransportBookedError{Dates: slices.Compact(dates)}
}

// overbookedDatesTx — майбутні виїзди, де заброньовано більше місць, ніж є.
func overbookedDatesTx(ctx context.Context, tx pgx.Tx, listingID int64) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT d.depart_on::text FROM `+transportSegmentsSQL+`
		WHERE l.id = $1 AND d.status = 'scheduled' AND d.depart_on >= `+transportTodaySQL+`
			AND `+transportSegmentFreeSQL+` < 0
		ORDER BY 1`, listingID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// newOverbookedTx — VehicleCapacityError, якщо зміна (стан до неї — before) залишила пасажирів без місць.
func newOverbookedTx(ctx context.Context, tx pgx.Tx, listingID int64, before []string) error {
	over, err := overbookedDatesTx(ctx, tx, listingID)
	if err != nil {
		return err
	}
	over = slices.DeleteFunc(over, func(d string) bool { return slices.Contains(before, d) })
	if len(over) > 0 {
		return &VehicleCapacityError{Dates: over}
	}
	return nil
}

// Unpublish знімає рейс із публікації або з модерації. Бронювання лишаються чинними.
func (r *TransportRepo) Unpublish(ctx context.Context, providerID, listingID int64) error {
	return r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, status string) error {
		if status != domain.TransportListingPublished && status != domain.TransportListingPending {
			return ErrTransportStatus
		}
		return setListingStatusTx(ctx, tx, listingID, domain.TransportListingDraft)
	})
}

// Cancel скасовує рейс разом з активними бронюваннями майбутніх виїздів і сповіщає пасажирів.
func (r *TransportRepo) Cancel(ctx context.Context, providerID, listingID int64, confirmed bool) error {
	return r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, status string) error {
		if status == domain.TransportListingCancelled {
			return ErrTransportStatus
		}
		bookings, err := changeableBookingsTx(ctx, tx, listingID)
		if err != nil {
			return err
		}
		if len(bookings) > 0 && !confirmed {
			return &TransportConfirmError{Cancelled: countByDate(bookings)}
		}
		if err := cancelBookingsTx(ctx, tx, bookings); err != nil {
			return err
		}
		if err := setListingStatusTx(ctx, tx, listingID, domain.TransportListingCancelled); err != nil {
			return err
		}
		if status != domain.TransportListingPublished && len(bookings) == 0 {
			return nil
		}
		return notifyCarrierTx(ctx, tx, listingID, domain.NoticeTransportRideCancelled, domain.TransportNotice{Bookings: len(bookings)})
	})
}

// Delete видаляє рейс разом з історією бронювань, тому спершу треба скасувати активні.
func (r *TransportRepo) Delete(ctx context.Context, providerID, listingID int64) error {
	return r.inListing(ctx, providerID, listingID, func(tx pgx.Tx, _ string) error {
		bookings, err := bookingsTx(ctx, tx, `b.listing_id = $1 AND d.status = 'scheduled' AND d.depart_on >= `+transportTodaySQL, listingID)
		if err != nil {
			return err
		}
		if err := bookedDates(bookings); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM transport_listings WHERE id = $1`, listingID)
		return err
	})
}

func setListingStatusTx(ctx context.Context, tx pgx.Tx, listingID int64, status string) error {
	_, err := tx.Exec(ctx, `UPDATE transport_listings SET status = $2, reject_reason = '', revision = revision + 1, updated_at = NOW()
		WHERE id = $1`, listingID, status)
	return err
}

// inListing виконує act у транзакції із заблокованими рейсом і виїздами.
func (r *TransportRepo) inListing(ctx context.Context, providerID, listingID int64, act func(tx pgx.Tx, status string) error) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	status, err := lockListingTx(ctx, tx, listingID, providerID)
	if err != nil {
		return err
	}
	if err := act(tx, status); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Moderate — рішення модератора щодо рейсу в одному зі статусів from; revision=0 — без перевірки версії.
// Перевізник отримує сповіщення.
func (r *TransportRepo) Moderate(ctx context.Context, listingID int64, from []string, to, reason string, revision int) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var current string
	var currentRevision int
	err = tx.QueryRow(ctx, `SELECT status, revision FROM transport_listings WHERE id = $1 FOR NO KEY UPDATE`, listingID).Scan(&current, &currentRevision)
	if err != nil {
		return err
	}
	if !slices.Contains(from, current) {
		return ErrTransportStatus
	}
	if revision != 0 && revision != currentRevision {
		return ErrTransportRevision
	}
	if _, err := tx.Exec(ctx, `UPDATE transport_listings SET status = $2, reject_reason = $3, updated_at = NOW() WHERE id = $1`,
		listingID, to, reason); err != nil {
		return err
	}
	kind := domain.NoticeTransportRideNeedsChanges
	if to == domain.TransportListingPublished {
		kind = domain.NoticeTransportRidePublished
	}
	if err := notifyCarrierTx(ctx, tx, listingID, kind, domain.TransportNotice{Reason: reason}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
