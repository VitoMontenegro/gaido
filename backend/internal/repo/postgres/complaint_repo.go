package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrComplaintDuplicate = errors.New("complaint: already open")
	ErrComplaintOwn       = errors.New("complaint: own listing")
)

// complaintTargets — на що можна поскаржитися. Запит повертає власника, якщо ціль бачать усі.
var complaintTargets = map[string]string{
	"classified": `SELECT c.user_id FROM classifieds c JOIN users u ON u.id = c.user_id
		WHERE c.id = $1 AND ` + classifiedVisibleSQL,
	"job": `SELECT pr.user_id` + jobFromSQL + ` WHERE j.id = $1 AND ` + jobVisibleSQL,
	"provider": `SELECT pr.user_id FROM providers pr JOIN users u ON u.id = pr.user_id
		WHERE pr.id = $1 AND ` + businessPublicStatusSQL + ` AND u.deleted_at IS NULL`,
}

func ValidComplaintTarget(kind string) bool { return complaintTargets[kind] != "" }

// CreateComplaint приймає скаргу. Невидима ціль — pgx.ErrNoRows. Поки попередня скарга
// цього автора відкрита, друга не створюється; паралельні запити впорядковує блокування.
func (r *ProviderRepo) CreateComplaint(ctx context.Context, reporterID int64, kind string, targetID int64, reason string) (int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := lockUser(ctx, tx, reporterID); err != nil {
		return 0, err
	}
	var ownerID int64
	if err := tx.QueryRow(ctx, complaintTargets[kind], targetID).Scan(&ownerID); err != nil {
		return 0, err
	}
	if ownerID == reporterID {
		return 0, ErrComplaintOwn
	}
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO complaints (reporter_id, target_type, target_id, reason)
		SELECT $1, $2::text, $3, $4
		WHERE NOT EXISTS (SELECT 1 FROM complaints
			WHERE reporter_id = $1 AND target_type = $2::text AND target_id = $3 AND status = 'open')
		RETURNING id`, reporterID, kind, targetID, reason).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrComplaintDuplicate
	}
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}
