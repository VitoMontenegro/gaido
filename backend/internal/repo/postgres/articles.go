package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

type ArticleRepo struct{ db *DB }

func NewArticleRepo(db *DB) *ArticleRepo { return &ArticleRepo{db: db} }

var articleAuthorSelect = `
	NULLIF(TRIM(COALESCE(NULLIF(COALESCE(NULLIF(gp.public_name, ''), gp.display_name), ''), NULLIF(TRIM(CONCAT(u.first_name, ' ', u.last_name)), ''), u.login)), ''),
	` + authorAvatarSQL + `,
	` + PublicGuideSlugExpr("gp") + `
`

const articleAuthorJoin = `
	LEFT JOIN users u ON u.id = a.author_id
	LEFT JOIN guide_profiles gp ON gp.user_id = a.author_id
`

func attachAuthor(a *domain.Article, display, avatar, slug *string) {
	if a == nil {
		return
	}
	a.Author = articleAuthorFromScan(display, avatar, slug)
}

func articleAuthorFromScan(display, avatar, slug *string) *domain.ArticleAuthor {
	name := ""
	if display != nil {
		name = strings.TrimSpace(*display)
	}
	if name == "" {
		return nil
	}
	out := &domain.ArticleAuthor{DisplayName: name}
	if avatar != nil {
		out.AvatarURL = strings.TrimSpace(*avatar)
	}
	if slug != nil {
		out.GuideSlug = strings.TrimSpace(*slug)
	}
	return out
}

func scanArticle(row pgx.Row) (*domain.Article, error) {
	var a domain.Article
	var display, avatar, slug *string
	err := row.Scan(
		&a.ID, &a.Slug, &a.Title, &a.Excerpt, &a.BodyHTML, &a.CoverImageURL,
		&a.Status, &a.AuthorID, &a.PublishedAt, &a.CreatedAt, &a.UpdatedAt,
		&display, &avatar, &slug,
	)
	if err != nil {
		return nil, err
	}
	attachAuthor(&a, display, avatar, slug)
	return &a, nil
}

func (r *ArticleRepo) ListPublished(ctx context.Context, kind string, limit, offset int) ([]domain.ArticleListItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	kind = NormalizeArticleKind(kind)
	rows, err := r.db.Pool.Query(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.cover_image_url, a.published_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		WHERE a.status = $1 AND a.kind = $2
		ORDER BY a.published_at DESC NULLS LAST, a.id DESC
		LIMIT $3 OFFSET $4
	`, domain.ArticlePublished, kind, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticleList(rows)
}

func (r *ArticleRepo) ListPublishedByGuideSlug(ctx context.Context, slug string, limit, offset int) ([]domain.ArticleListItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.cover_image_url, a.published_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		WHERE a.status = $1 AND gp.website_slug = $2 AND gp.status = $3 AND a.kind = $4 AND ` + GuideHasPublicContactSQL("gp") + `
		ORDER BY a.published_at DESC NULLS LAST, a.id DESC
		LIMIT $5 OFFSET $6
	`, domain.ArticlePublished, slug, domain.GuideStatusActive, domain.ArticleKindJournal, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticleList(rows)
}

func scanArticleList(rows pgx.Rows) ([]domain.ArticleListItem, error) {
	var out []domain.ArticleListItem
	for rows.Next() {
		var item domain.ArticleListItem
		var display, avatar, slug *string
		if err := rows.Scan(&item.ID, &item.Slug, &item.Title, &item.Excerpt, &item.CoverImageURL, &item.PublishedAt, &display, &avatar, &slug); err != nil {
			return nil, err
		}
		item.Author = articleAuthorFromScan(display, avatar, slug)
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *ArticleRepo) GetPublishedBySlug(ctx context.Context, slug, kind string) (*domain.Article, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.body_html, a.cover_image_url, a.status, a.author_id, a.published_at, a.created_at, a.updated_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		WHERE a.slug = $1 AND a.status = $2 AND a.kind = $3
	`, slug, domain.ArticlePublished, NormalizeArticleKind(kind))
	a, err := scanArticle(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (r *ArticleRepo) ListAll(ctx context.Context) ([]domain.Article, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.body_html, a.cover_image_url, a.status, a.author_id, a.published_at, a.created_at, a.updated_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		ORDER BY COALESCE(a.published_at, a.created_at) DESC, a.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticleRows(rows)
}

func (r *ArticleRepo) ListByAuthor(ctx context.Context, authorID int64) ([]domain.Article, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.body_html, a.cover_image_url, a.status, a.author_id, a.published_at, a.created_at, a.updated_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		WHERE a.author_id = $1
		ORDER BY COALESCE(a.published_at, a.created_at) DESC, a.id DESC
	`, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArticleRows(rows)
}

func scanArticleRows(rows pgx.Rows) ([]domain.Article, error) {
	var out []domain.Article
	for rows.Next() {
		var a domain.Article
		var display, avatar, slug *string
		if err := rows.Scan(
			&a.ID, &a.Slug, &a.Title, &a.Excerpt, &a.BodyHTML, &a.CoverImageURL,
			&a.Status, &a.AuthorID, &a.PublishedAt, &a.CreatedAt, &a.UpdatedAt,
			&display, &avatar, &slug,
		); err != nil {
			return nil, err
		}
		attachAuthor(&a, display, avatar, slug)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ArticleRepo) GetByID(ctx context.Context, id int64) (*domain.Article, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT a.id, a.slug, a.title, a.excerpt, a.body_html, a.cover_image_url, a.status, a.author_id, a.published_at, a.created_at, a.updated_at,
		`+articleAuthorSelect+`
		FROM articles a
		`+articleAuthorJoin+`
		WHERE a.id = $1
	`, id)
	a, err := scanArticle(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

type ArticleInput struct {
	Slug          string
	Title         string
	Excerpt       string
	BodyHTML      string
	CoverImageURL string
	Status        string
	Kind          string
	AuthorID      *int64
	PublishedAt   *time.Time
}

func NormalizeArticleKind(kind string) string {
	if strings.EqualFold(strings.TrimSpace(kind), domain.ArticleKindNews) {
		return domain.ArticleKindNews
	}
	return domain.ArticleKindJournal
}

func (r *ArticleRepo) Create(ctx context.Context, in ArticleInput) (int64, error) {
	var id int64
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO articles (slug, title, excerpt, body_html, cover_image_url, status, kind, author_id, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`, in.Slug, in.Title, in.Excerpt, in.BodyHTML, in.CoverImageURL, in.Status, NormalizeArticleKind(in.Kind), in.AuthorID, in.PublishedAt).Scan(&id)
	return id, err
}

func (r *ArticleRepo) Update(ctx context.Context, id int64, in ArticleInput) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE articles
		SET slug = $2, title = $3, excerpt = $4, body_html = $5, cover_image_url = $6,
		    status = $7, author_id = $8, published_at = $9, updated_at = NOW()
		WHERE id = $1
	`, id, in.Slug, in.Title, in.Excerpt, in.BodyHTML, in.CoverImageURL, in.Status, in.AuthorID, in.PublishedAt)
	return err
}

func (r *ArticleRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM articles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ArticleRepo) ReassignAuthor(ctx context.Context, fromID, toID int64) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE articles SET author_id = $2, updated_at = NOW() WHERE author_id = $1
	`, fromID, toID)
	return err
}

func (r *ArticleRepo) AssignAdminToOrphans(ctx context.Context, adminID int64) error {
	if adminID <= 0 {
		return nil
	}
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE articles SET author_id = $1, updated_at = NOW() WHERE author_id IS NULL
	`, adminID)
	return err
}

func (r *ArticleRepo) SetAuthor(ctx context.Context, articleID, authorID int64) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE articles SET author_id = $2, updated_at = NOW() WHERE id = $1
	`, articleID, authorID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ArticleRepo) SlugTaken(ctx context.Context, slug string, excludeID int64) (bool, error) {
	var id int64
	err := r.db.Pool.QueryRow(ctx, `SELECT id FROM articles WHERE slug = $1 AND id <> $2`, slug, excludeID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func NormalizeArticleStatus(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case domain.ArticlePublished:
		return domain.ArticlePublished
	default:
		return domain.ArticleDraft
	}
}

func ArticlePublishedAt(status string, existing *time.Time) *time.Time {
	if status != domain.ArticlePublished {
		return nil
	}
	if existing != nil {
		return existing
	}
	now := time.Now().UTC()
	return &now
}
