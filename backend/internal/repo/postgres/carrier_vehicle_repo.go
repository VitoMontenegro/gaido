package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	ErrVehicleNotFound    = errors.New("carrier vehicle: not found")
	ErrVehicleReplacement = errors.New("carrier vehicle: replacement is not available")
)

// VehicleInUseError — на авто є майбутні виїзди, а заміну не вказано.
type VehicleInUseError struct{ Dates []string }

func (e *VehicleInUseError) Error() string { return "carrier vehicle: has future departures" }

// VehicleCapacityError — на ці дати вже заброньовано більше місць, ніж є в авто.
type VehicleCapacityError struct{ Dates []string }

func (e *VehicleCapacityError) Error() string {
	return fmt.Sprintf("carrier vehicle: not enough seats on %s", strings.Join(e.Dates, ", "))
}

// Майбутні виїзди авто $1: сьогоднішні та пізніші, не скасовані.
const vehicleFutureSQL = `d.vehicle_id = $1 AND d.status = 'scheduled' AND d.depart_on >= ` + transportTodaySQL

// ListVehicles повертає автомобілі перевізника без архівних.
func (r *CarrierRepo) ListVehicles(ctx context.Context, providerID int64) ([]domain.CarrierVehicle, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, provider_id, brand, model, year, vehicle_type, seats, photo_url,
			description, verification_status, is_primary
		FROM carrier_vehicles WHERE provider_id=$1 AND archived_at IS NULL ORDER BY is_primary DESC, id`, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.CarrierVehicle
	index := map[int64]int{}
	for rows.Next() {
		var v domain.CarrierVehicle
		if err := rows.Scan(
			&v.ID, &v.ProviderID, &v.Brand, &v.Model, &v.Year, &v.VehicleType, &v.Seats,
			&v.PhotoURL, &v.Description, &v.VerificationStatus, &v.IsPrimary,
		); err != nil {
			return nil, err
		}
		index[v.ID] = len(items)
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	photos, err := r.db.Pool.Query(ctx, `
		SELECT ph.id, ph.vehicle_id, ph.storage_key, ph.sort_order, ph.is_primary
		FROM carrier_vehicle_photos ph JOIN carrier_vehicles v ON v.id = ph.vehicle_id
		WHERE v.provider_id = $1 AND v.archived_at IS NULL ORDER BY ph.sort_order, ph.id`, providerID)
	if err != nil {
		return nil, err
	}
	var ph domain.CarrierVehiclePhoto
	_, err = pgx.ForEachRow(photos, []any{&ph.ID, &ph.VehicleID, &ph.StorageKey, &ph.SortOrder, &ph.IsPrimary}, func() error {
		i := index[ph.VehicleID]
		items[i].Photos = append(items[i].Photos, ph)
		return nil
	})
	return items, err
}

// FillFutureDates додає до кожного авто дати майбутніх виїздів — для кабінету.
func (r *CarrierRepo) FillFutureDates(ctx context.Context, items []domain.CarrierVehicle) error {
	for i := range items {
		rows, err := r.db.Pool.Query(ctx, `SELECT d.depart_on::text FROM transport_listing_departures d
			WHERE `+vehicleFutureSQL+` ORDER BY d.depart_on`, items[i].ID)
		if err != nil {
			return err
		}
		if items[i].FutureDates, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
	}
	return nil
}

func (r *CarrierRepo) CreateVehicle(ctx context.Context, v domain.CarrierVehicle) (int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if v.IsPrimary {
		if _, err := tx.Exec(ctx, `UPDATE carrier_vehicles SET is_primary=false WHERE provider_id=$1`, v.ProviderID); err != nil {
			return 0, err
		}
	}
	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO carrier_vehicles (provider_id, brand, model, year, vehicle_type, seats, photo_url, description, verification_status, is_primary)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		v.ProviderID, v.Brand, v.Model, v.Year, v.VehicleType, v.Seats, v.PhotoURL, v.Description, v.VerificationStatus, v.IsPrimary,
	).Scan(&id); err != nil {
		return 0, err
	}
	if err := saveVehiclePhotosTx(ctx, tx, id, v.Photos); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func saveVehiclePhotosTx(ctx context.Context, tx pgx.Tx, vehicleID int64, photos []domain.CarrierVehiclePhoto) error {
	if _, err := tx.Exec(ctx, `DELETE FROM carrier_vehicle_photos WHERE vehicle_id=$1`, vehicleID); err != nil {
		return err
	}
	for i, ph := range photos {
		if _, err := tx.Exec(ctx, `INSERT INTO carrier_vehicle_photos (vehicle_id, storage_key, sort_order, is_primary)
			VALUES ($1,$2,$3,$4)`, vehicleID, ph.StorageKey, i, ph.IsPrimary); err != nil {
			return err
		}
	}
	return nil
}

// UpdateVehicle зберігає авто та оновлює його в рейсах. v.Photos == nil — галерея не змінюється.
func (r *CarrierRepo) UpdateVehicle(ctx context.Context, v domain.CarrierVehicle) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if v.IsPrimary {
		if _, err := tx.Exec(ctx, `UPDATE carrier_vehicles SET is_primary=false WHERE provider_id=$1 AND id<>$2`, v.ProviderID, v.ID); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE carrier_vehicles SET brand=$2, model=$3, year=$4, vehicle_type=$5, seats=$6,
			photo_url=$7, description=$8, is_primary=$9, updated_at=NOW()
		WHERE id=$1 AND provider_id=$10 AND archived_at IS NULL`,
		v.ID, v.Brand, v.Model, v.Year, v.VehicleType, v.Seats, v.PhotoURL, v.Description, v.IsPrimary, v.ProviderID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrVehicleNotFound
	}
	if v.Photos != nil {
		if err := saveVehiclePhotosTx(ctx, tx, v.ID, v.Photos); err != nil {
			return err
		}
	}
	if err := fitDeparturesTx(ctx, tx, v.ID, v.Seats); err != nil {
		return err
	}
	if err := copyVehicleToListingsTx(ctx, tx, v.ID, v.ID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// fitDeparturesTx перевіряє, що вже заброньовані місця вміщуються в авто на seats місць,
// і зменшує кількість місць у продажу на майбутніх виїздах авто vehicleID.
func fitDeparturesTx(ctx context.Context, tx pgx.Tx, vehicleID int64, seats int) error {
	// Те саме блокування, що й під час бронювання: інакше місце продадуть між перевіркою і записом.
	if _, err := tx.Exec(ctx, `SELECT d.id FROM transport_listing_departures d
		WHERE `+vehicleFutureSQL+` ORDER BY d.id FOR UPDATE`, vehicleID); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
		SELECT d.depart_on::text
		FROM `+transportSegmentsSQL+`
		WHERE `+vehicleFutureSQL+` AND `+transportWholeRouteSQL+`
			AND COALESCE(d.seats_left, l.seats_total) - `+transportSegmentFreeSQL+` > $2
		ORDER BY d.depart_on`, vehicleID, seats)
	if err != nil {
		return err
	}
	dates, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if len(dates) > 0 {
		return &VehicleCapacityError{Dates: dates}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE transport_listing_departures d SET seats_left = $2
		FROM transport_listings l
		WHERE l.id = d.listing_id AND `+vehicleFutureSQL+` AND COALESCE(d.seats_left, l.seats_total) > $2`,
		vehicleID, seats); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE transport_listings SET seats_total = $2 WHERE vehicle_id = $1 AND seats_total > $2`, vehicleID, seats)
	return err
}

// copyVehicleToListingsTx переводить рейси з авто oldID на newID і оновлює старі колонки,
// які читають список і картка рейсу.
func copyVehicleToListingsTx(ctx context.Context, tx pgx.Tx, oldID, newID int64) error {
	_, err := tx.Exec(ctx, `
		UPDATE transport_listings l SET vehicle_id = v.id,
			vehicle_brand = btrim(v.brand || ' ' || v.model),
			vehicle_photo_url = COALESCE(NULLIF(v.photo_url, ''), CASE WHEN $1 = $2 THEN l.vehicle_photo_url ELSE '' END),
			updated_at = NOW()
		FROM carrier_vehicles v WHERE v.id = $2 AND l.vehicle_id = $1`, oldID, newID)
	return err
}

// ArchiveVehicle прибирає авто з кабінету. Майбутні виїзди переходять на replacementID (0 — заміни немає).
// Минулі виїзди не змінюються.
func (r *CarrierRepo) ArchiveVehicle(ctx context.Context, providerID, vehicleID, replacementID int64) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id int64
	err = tx.QueryRow(ctx, `SELECT id FROM carrier_vehicles
		WHERE id=$1 AND provider_id=$2 AND archived_at IS NULL FOR UPDATE`, vehicleID, providerID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrVehicleNotFound
	}
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT d.depart_on::text FROM transport_listing_departures d
		WHERE `+vehicleFutureSQL+` ORDER BY d.depart_on`, vehicleID)
	if err != nil {
		return err
	}
	dates, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	dates = slices.Compact(dates)

	if replacementID > 0 {
		var seats int
		err := tx.QueryRow(ctx, `SELECT seats FROM carrier_vehicles
			WHERE id=$1 AND provider_id=$2 AND id<>$3 AND archived_at IS NULL FOR UPDATE`,
			replacementID, providerID, vehicleID).Scan(&seats)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVehicleReplacement
		}
		if err != nil {
			return err
		}
		// Спочатку місткість, поки виїзди ще на старому авто.
		if err := fitDeparturesTx(ctx, tx, vehicleID, seats); err != nil {
			return err
		}
		bookings, err := bookingsTx(ctx, tx, vehicleFutureSQL, vehicleID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE transport_listing_departures d SET vehicle_id = $2
			WHERE `+vehicleFutureSQL, vehicleID, replacementID); err != nil {
			return err
		}
		if err := copyVehicleToListingsTx(ctx, tx, vehicleID, replacementID); err != nil {
			return err
		}
		// Пасажири дізнаються про інше авто.
		if err := settleBookingsTx(ctx, tx, bookings, true); err != nil {
			return err
		}
	} else {
		if len(dates) > 0 {
			return &VehicleInUseError{Dates: dates}
		}
		if _, err := tx.Exec(ctx, `UPDATE transport_listings SET vehicle_id = NULL WHERE vehicle_id = $1`, vehicleID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE carrier_vehicles SET archived_at = NOW(), is_primary = false, updated_at = NOW()
		WHERE id = $1`, vehicleID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
