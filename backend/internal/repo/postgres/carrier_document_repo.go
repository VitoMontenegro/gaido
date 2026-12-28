package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

var (
	ErrCarrierDocumentOwner   = errors.New("carrier document: carrier not found")
	ErrCarrierDocumentExpired = errors.New("carrier document: upload expired")
)

// carrierDocumentsCompleteSQL — чи завантажено весь комплект для статусу перевізника cp.
// Обчислюється в кожному запиті, тому окремої позначки, яка могла б застаріти, немає.
var carrierDocumentsCompleteSQL = func() string {
	complete := func(carrierType string) string {
		types := domain.RequiredCarrierDocuments(carrierType)
		return fmt.Sprintf(`(SELECT COUNT(*) FROM carrier_documents cd
			WHERE cd.provider_id = cp.provider_id AND cd.doc_type IN ('%s')) = %d`, strings.Join(types, "','"), len(types))
	}
	return fmt.Sprintf(`(CASE cp.carrier_type WHEN '%s' THEN %s WHEN '%s' THEN %s ELSE %s END)`,
		domain.CarrierTypeCompany, complete(domain.CarrierTypeCompany),
		domain.CarrierTypeFOP, complete(domain.CarrierTypeFOP), complete(domain.CarrierTypePrivate))
}()

const carrierDocumentColumns = `id, provider_id, doc_type, storage_key, mime_type, size_bytes, uploaded_at`

func scanCarrierDocument(row pgx.Row) (domain.CarrierDocument, error) {
	var d domain.CarrierDocument
	err := row.Scan(&d.ID, &d.ProviderID, &d.Type, &d.StorageKey, &d.MimeType, &d.SizeBytes, &d.UploadedAt)
	return d, err
}

func (r *CarrierRepo) ListDocuments(ctx context.Context, providerID int64) ([]domain.CarrierDocument, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT `+carrierDocumentColumns+` FROM carrier_documents WHERE provider_id = $1 ORDER BY id`, providerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.CarrierDocument, error) { return scanCarrierDocument(row) })
}

// GetDocument повертає nil, якщо документа немає.
func (r *CarrierRepo) GetDocument(ctx context.Context, id int64) (*domain.CarrierDocument, error) {
	d, err := scanCarrierDocument(r.db.Pool.QueryRow(ctx, `SELECT `+carrierDocumentColumns+` FROM carrier_documents WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// ReserveDocumentFile викликається перед записом файлу: якщо документ так і не збережуть, файл приберуть за годину.
func (r *CarrierRepo) ReserveDocumentFile(ctx context.Context, key string) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO carrier_document_deletions (storage_key, not_before) VALUES ($1, NOW() + INTERVAL '1 hour')`, key)
	return err
}

// SaveDocument записує документ замість попереднього того ж типу; старий файл тригер ставить у чергу видалення.
func (r *CarrierRepo) SaveDocument(ctx context.Context, d domain.CarrierDocument) error {
	return pgx.BeginFunc(ctx, r.db.Pool, func(tx pgx.Tx) error {
		// Блокування користувача: його не видалять між перевіркою і записом.
		var one int
		err := tx.QueryRow(ctx, `
			SELECT 1 FROM users u JOIN providers p ON p.user_id = u.id JOIN carrier_profiles cp ON cp.provider_id = p.id
			WHERE p.id = $1 AND u.deleted_at IS NULL FOR SHARE OF u`, d.ProviderID).Scan(&one)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCarrierDocumentOwner
		}
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM carrier_document_deletions WHERE storage_key = $1`, d.StorageKey)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrCarrierDocumentExpired
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO carrier_documents (provider_id, doc_type, storage_key, mime_type, size_bytes)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (provider_id, doc_type) DO UPDATE SET
				storage_key = EXCLUDED.storage_key, mime_type = EXCLUDED.mime_type,
				size_bytes = EXCLUDED.size_bytes, uploaded_at = NOW()`,
			d.ProviderID, d.Type, d.StorageKey, d.MimeType, d.SizeBytes)
		return err
	})
}

func (r *CarrierRepo) DeleteDocument(ctx context.Context, providerID int64, docType string) (bool, error) {
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM carrier_documents WHERE provider_id = $1 AND doc_type = $2`, providerID, docType)
	return tag.RowsAffected() > 0, err
}

// PurgeDocumentFiles стирає файли з черги. Невдалу спробу відкладає на 10 хвилин.
func (r *CarrierRepo) PurgeDocumentFiles(ctx context.Context, remove func(key string) error) (int, error) {
	removed := 0
	var failed error
	for range 200 {
		more := false
		err := pgx.BeginFunc(ctx, r.db.Pool, func(tx pgx.Tx) error {
			var key string
			err := tx.QueryRow(ctx, `
				SELECT storage_key FROM carrier_document_deletions
				WHERE not_before <= NOW() ORDER BY not_before LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&key)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			more = true
			if err := remove(key); err != nil {
				failed = errors.Join(failed, err)
				_, err = tx.Exec(ctx, `UPDATE carrier_document_deletions SET not_before = $2 WHERE storage_key = $1`, key, time.Now().Add(10*time.Minute))
				return err
			}
			removed++
			_, err = tx.Exec(ctx, `DELETE FROM carrier_document_deletions WHERE storage_key = $1`, key)
			return err
		})
		if err != nil {
			return removed, errors.Join(failed, err)
		}
		if !more {
			break
		}
	}
	return removed, failed
}
