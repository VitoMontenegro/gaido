package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/impersonate"
)

type AuditRepo struct{ db *DB }

func NewAuditRepo(db *DB) *AuditRepo { return &AuditRepo{db: db} }

// auditJSONValue приводит значение аудита к валидному JSON для колонки JSONB.
// Пустая строка → SQL NULL. Уже валидный JSON (объект, массив, число, bool, null)
// сохраняется как есть, чтобы не менять формат существующих записей. Всё остальное
// (логин, роль, статус, текст) кодируется как JSON-строка, иначе вставка падает.
func auditJSONValue(s string) any {
	if s == "" {
		return nil
	}
	if json.Valid([]byte(s)) {
		return s
	}
	b, _ := json.Marshal(s) // маршалинг строки не может завершиться ошибкой
	return string(b)
}

// Log пишет запись в audit_logs. Ошибка вставки логируется и возвращается,
// чтобы вызывающий код, даже игнорирующий результат, не терял её молча.
func (r *AuditRepo) Log(ctx context.Context, actorID *int64, action, entityType string, entityID *int64, oldVal, newVal, ip, ua string) error {
	if info := impersonate.FromContext(ctx); info != nil {
		id := info.ActorID
		actorID = &id
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO audit_logs (actor_id, action, entity_type, entity_id, old_value, new_value, ip, user_agent)
		VALUES ($1,$2,$3,$4, $5::jsonb, $6::jsonb, $7, $8)
	`, actorID, action, entityType, entityID, auditJSONValue(oldVal), auditJSONValue(newVal), ip, ua)
	if err != nil {
		slog.ErrorContext(ctx, "audit log insert failed", "action", action, "entity_type", entityType, "error", err)
		return fmt.Errorf("audit log %s: %w", action, err)
	}
	return nil
}

func (r *AuditRepo) ListRecent(ctx context.Context, limit int) ([]domain.AuditLogEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, actor_id, action, entity_type, entity_id, created_at
		FROM audit_logs ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.AuditLogEntry
	for rows.Next() {
		var e domain.AuditLogEntry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.EntityType, &e.EntityID, &e.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}
