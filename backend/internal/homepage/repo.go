package homepage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"
)

var (
	// ErrConflict — зміст уже змінив хтось інший: revision застаріла.
	ErrConflict = errors.New("home page: stale revision")
	ErrNoDraft  = errors.New("home page: no draft")
	ErrNotFound = errors.New("home page: version not found")
)

// Version — рядок історії. Content заповнено лише там, де він потрібен.
type Version struct {
	ID          int64      `json:"id"`
	Status      string     `json:"status"`
	Revision    int        `json:"revision"`
	Author      string     `json:"author"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at"`
	Content     Content    `json:"-"`
}

type Repo struct {
	pool *pgxpool.Pool
	page string
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool, page: "home"} }

// ForPage повертає окремий екземпляр для запиту, не змінюючи спільний репозиторій.
func (r Repo) ForPage(page string) *Repo {
	if page != "" {
		r.page = page
	}
	return &r
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Автор — той, хто останнім змінив чернетку, а для опублікованих версій — хто опублікував.
const versionColumns = `v.id, v.status, v.revision,
	COALESCE(NULLIF(BTRIM(u.first_name || ' ' || u.last_name), ''), u.login, ''),
	v.created_at, v.updated_at, v.published_at`

const versionFrom = ` FROM home_page_versions v
	LEFT JOIN users u ON u.id = COALESCE(v.published_by, v.updated_by)`

// one повертає nil, якщо рядка немає.
func one(ctx context.Context, q querier, where string, args ...any) (*Version, error) {
	var v Version
	var raw []byte
	err := q.QueryRow(ctx, `SELECT `+versionColumns+`, v.content`+versionFrom+` `+where, args...).
		Scan(&v.ID, &v.Status, &v.Revision, &v.Author, &v.CreatedAt, &v.UpdatedAt, &v.PublishedAt, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &v.Content); err != nil {
		return nil, err
	}
	return &v, nil
}

// Published повертає nil, якщо ще нічого не опубліковано.
func (r *Repo) Published(ctx context.Context) (*Version, error) {
	return one(ctx, r.pool, `WHERE v.page_key = $1 AND v.status = 'published'`, r.page)
}

// Current — те, з чого починає редактор: чернетка, а без неї опублікована версія. nil — немає жодної.
func (r *Repo) Current(ctx context.Context) (*Version, error) { return r.current(ctx, r.pool) }

func (r *Repo) current(ctx context.Context, q querier) (*Version, error) {
	return one(ctx, q, `WHERE v.page_key = $1 AND v.status IN ('draft', 'published') ORDER BY v.status = 'draft' DESC LIMIT 1`, r.page)
}

// edit виконує зміну, якщо редактор бачив останню revision. Блокування робить перевірку й запис одним цілим.
func (r *Repo) edit(ctx context.Context, revision int, fn func(tx pgx.Tx, cur *Version) error) (*Version, error) {
	var out *Version
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('home_page_versions:' || $1::text))`, r.page); err != nil {
			return err
		}
		cur, err := r.current(ctx, tx)
		if err != nil {
			return err
		}
		if (cur == nil && revision != 0) || (cur != nil && cur.Revision != revision) {
			return ErrConflict
		}
		if err := fn(tx, cur); err != nil {
			return err
		}
		out, err = r.current(ctx, tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) saveDraft(ctx context.Context, tx pgx.Tx, actor int64, c Content) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO home_page_versions (status, content, revision, created_by, updated_by, page_key)
		VALUES ('draft', $1::jsonb, (SELECT COALESCE(MAX(revision), 0) + 1 FROM home_page_versions WHERE page_key = $3), $2, $2, $3)
		ON CONFLICT (page_key, status) WHERE status IN ('draft', 'published')
		DO UPDATE SET content = EXCLUDED.content, revision = EXCLUDED.revision,
			updated_by = EXCLUDED.updated_by, updated_at = NOW()`, raw, actor, r.page)
	return err
}

// SaveDraft створює або замінює чернетку.
func (r *Repo) SaveDraft(ctx context.Context, actor int64, revision int, c Content) (*Version, error) {
	return r.edit(ctx, revision, func(tx pgx.Tx, _ *Version) error { return r.saveDraft(ctx, tx, actor, c) })
}

// Restore копіює попередню версію в чернетку. Сайт зміниться лише після публікації.
func (r *Repo) Restore(ctx context.Context, actor int64, revision int, id int64) (*Version, error) {
	return r.edit(ctx, revision, func(tx pgx.Tx, _ *Version) error {
		old, err := one(ctx, tx, `WHERE v.id = $1 AND v.page_key = $2 AND v.status <> 'draft'`, id, r.page)
		if err != nil {
			return err
		}
		if old == nil {
			return ErrNotFound
		}
		return r.saveDraft(ctx, tx, actor, old.Content)
	})
}

// Publish робить чернетку опублікованою, а попередню версію переносить в архів.
// check перевіряє вже заблоковану чернетку: її помилка скасовує публікацію.
func (r *Repo) Publish(ctx context.Context, actor int64, revision int, check func(Content) error) (*Version, error) {
	return r.edit(ctx, revision, func(tx pgx.Tx, cur *Version) error {
		if cur == nil || cur.Status != StatusDraft {
			return ErrNoDraft
		}
		if err := check(cur.Content); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE home_page_versions SET status = 'archived' WHERE page_key = $1 AND status = 'published'`, r.page); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE home_page_versions
			SET status = 'published', published_at = NOW(), published_by = $2 WHERE id = $1 AND page_key = $3`, cur.ID, actor, r.page)
		return err
	})
}

// Versions — опубліковані версії від нових до старих.
func (r *Repo) Versions(ctx context.Context, limit int) ([]Version, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+versionColumns+versionFrom+`
		WHERE v.page_key = $2 AND v.status <> 'draft' ORDER BY v.published_at DESC, v.id DESC LIMIT $1`, limit, r.page)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.ID, &v.Status, &v.Revision, &v.Author, &v.CreatedAt, &v.UpdatedAt, &v.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
