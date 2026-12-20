package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
)

type articleCityBrief struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type infoCategoryDef struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var infoCategories = []infoCategoryDef{
	{Slug: "visas", Title: "Візи й правила в’їзду", Description: "Безвіз, шенгенські правила, терміни перебування та вимоги на кордоні."},
	{Slug: "temporary_protection", Title: "Тимчасовий захист", Description: "Умови продовження, права, реєстрація та актуальні зміни в країнах ЄС."},
	{Slug: "transport", Title: "Транспорт з/до України", Description: "Потяги Укрзалізниці, міжнародні автобуси, пересадки та аеропорти."},
	{Slug: "tourism_news", Title: "Новини туризму", Description: "Ключові оновлення авіакомпаній, кордонів та туристичних напрямків."},
	{Slug: "tips", Title: "Поради мандрівникам", Description: "Страхування, зв’язок, документи та практичні пам’ятки для поїздок."},
}

type infoArticleDTO struct {
	ID                    int64      `json:"id"`
	Slug                  string     `json:"slug"`
	Title                 string     `json:"title"`
	Excerpt               string     `json:"excerpt"`
	BodyHTML              string     `json:"body_html,omitempty"`
	CoverImageURL         string     `json:"cover_image_url"`
	InfoCategory          string     `json:"info_category"`
	CountryID             *int64     `json:"country_id,omitempty"`
	CountryName           string     `json:"country_name,omitempty"`
	CountrySlug           string     `json:"country_slug,omitempty"`
	SourceURL             string     `json:"source_url,omitempty"`
	SourceName            string     `json:"source_name,omitempty"`
	VerifiedAt            *time.Time `json:"verified_at,omitempty"`
	RequiresOfficialCheck bool       `json:"requires_official_check"`
	PublishedAt           *time.Time `json:"published_at,omitempty"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// ListCityArticlesPublic — опубліковані статті журналу, привʼязані до міста (3–6 карток).
func (h *Handlers) ListCityArticlesPublic(w http.ResponseWriter, r *http.Request) {
	citySlug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if citySlug == "" {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 12 {
		limit = 6
	}
	rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT a.id, a.slug, a.title, a.excerpt, a.cover_image_url, a.published_at
		FROM articles a
		JOIN article_cities ac ON ac.article_id = a.id
		JOIN cities c ON c.id = ac.city_id
		WHERE c.slug = $1 AND a.status = $2 AND a.kind = 'journal'
		ORDER BY a.published_at DESC NULLS LAST, a.id DESC
		LIMIT $3
	`, citySlug, domain.ArticlePublished, limit)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer rows.Close()
	items := []domain.ArticleListItem{}
	for rows.Next() {
		var it domain.ArticleListItem
		if rows.Scan(&it.ID, &it.Slug, &it.Title, &it.Excerpt, &it.CoverImageURL, &it.PublishedAt) == nil {
			items = append(items, it)
		}
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// ListArticleCitiesPublic — міста, привʼязані до статті (для зворотних посилань).
func (h *Handlers) ListArticleCitiesPublic(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT c.id, c.slug, c.name
		FROM article_cities ac
		JOIN articles a ON a.id = ac.article_id
		JOIN cities c ON c.id = ac.city_id AND c.is_active = TRUE
		WHERE a.slug = $1
		ORDER BY c.name ASC
	`, slug)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer rows.Close()
	items := []articleCityBrief{}
	for rows.Next() {
		var c articleCityBrief
		if rows.Scan(&c.ID, &c.Slug, &c.Name) == nil {
			items = append(items, c)
		}
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// SetArticleCitiesCMS — привʼязати статтю до міст (мультивибір у редакторі).
func (h *Handlers) SetArticleCitiesCMS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var req struct {
		CityIDs []int64 `json:"city_ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	tx, err := h.DB.Pool.Begin(r.Context())
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `DELETE FROM article_cities WHERE article_id = $1`, id); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	for _, cid := range req.CityIDs {
		if cid <= 0 {
			continue
		}
		_, _ = tx.Exec(r.Context(), `INSERT INTO article_cities (article_id, city_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, cid)
	}
	if err := tx.Commit(r.Context()); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}

// ListInfoArticlesPublic — публічний список матеріалів розділу «Корисна інформація».
func (h *Handlers) ListInfoArticlesPublic(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	countrySlug := strings.TrimSpace(r.URL.Query().Get("country"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	sql := `
		SELECT a.id, a.slug, a.title, a.excerpt, a.cover_image_url, a.info_category,
		       a.country_id, COALESCE(co.name, ''), COALESCE(co.slug, ''),
		       a.source_url, a.source_name, a.verified_at, a.requires_official_check,
		       a.published_at, a.updated_at
		FROM articles a
		LEFT JOIN countries co ON co.id = a.country_id
		WHERE a.status = $1 AND a.kind = 'info'
	`
	args := []any{domain.ArticlePublished}
	n := 2
	if cat != "" {
		sql += fmt.Sprintf(` AND a.info_category = $%d`, n)
		args = append(args, cat)
		n++
	}
	if countrySlug != "" {
		sql += fmt.Sprintf(` AND co.slug = $%d`, n)
		args = append(args, countrySlug)
		n++
	}
	if q != "" {
		sql += fmt.Sprintf(` AND (a.title ILIKE $%d OR a.excerpt ILIKE $%d)`, n, n)
		args = append(args, "%"+q+"%")
		n++
	}
	sql += fmt.Sprintf(` ORDER BY COALESCE(a.verified_at, a.published_at, a.updated_at) DESC, a.id DESC LIMIT $%d OFFSET $%d`, n, n+1)
	args = append(args, limit, offset)

	rows, err := h.DB.Pool.Query(r.Context(), sql, args...)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer rows.Close()
	items := []infoArticleDTO{}
	for rows.Next() {
		var it infoArticleDTO
		if rows.Scan(
			&it.ID, &it.Slug, &it.Title, &it.Excerpt, &it.CoverImageURL, &it.InfoCategory,
			&it.CountryID, &it.CountryName, &it.CountrySlug,
			&it.SourceURL, &it.SourceName, &it.VerifiedAt, &it.RequiresOfficialCheck,
			&it.PublishedAt, &it.UpdatedAt,
		) == nil {
			items = append(items, it)
		}
	}
	response.JSON(w, r, 200, map[string]any{
		"items":      items,
		"categories": infoCategories,
	})
}

// GetInfoArticlePublic — детальна сторінка матеріалу «Корисна інформація».
func (h *Handlers) GetInfoArticlePublic(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	var it infoArticleDTO
	err := h.DB.Pool.QueryRow(r.Context(), `
		SELECT a.id, a.slug, a.title, a.excerpt, a.body_html, a.cover_image_url, a.info_category,
		       a.country_id, COALESCE(co.name, ''), COALESCE(co.slug, ''),
		       a.source_url, a.source_name, a.verified_at, a.requires_official_check,
		       a.published_at, a.updated_at
		FROM articles a
		LEFT JOIN countries co ON co.id = a.country_id
		WHERE a.slug = $1 AND a.status = $2 AND a.kind = 'info'
	`, slug, domain.ArticlePublished).Scan(
		&it.ID, &it.Slug, &it.Title, &it.Excerpt, &it.BodyHTML, &it.CoverImageURL, &it.InfoCategory,
		&it.CountryID, &it.CountryName, &it.CountrySlug,
		&it.SourceURL, &it.SourceName, &it.VerifiedAt, &it.RequiresOfficialCheck,
		&it.PublishedAt, &it.UpdatedAt,
	)
	if err != nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, 200, it)
}

// SaveArticleInfoMetaCMS — налаштування полів розділу «Корисна інформація» для статті.
func (h *Handlers) SaveArticleInfoMetaCMS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var req struct {
		Kind                  string `json:"kind"`
		InfoCategory          string `json:"info_category"`
		CountryID             *int64 `json:"country_id"`
		SourceURL             string `json:"source_url"`
		SourceName            string `json:"source_name"`
		RequiresOfficialCheck bool   `json:"requires_official_check"`
		MarkVerifiedNow       bool   `json:"mark_verified_now"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	kind := strings.TrimSpace(req.Kind)
	if kind != "journal" && kind != "news" && kind != "info" {
		kind = "journal"
	}
	var verifiedAt *time.Time
	if req.MarkVerifiedNow {
		now := time.Now().UTC()
		verifiedAt = &now
	}
	_, err = h.DB.Pool.Exec(r.Context(), `
		UPDATE articles
		SET kind = $2,
		    info_category = $3,
		    country_id = $4,
		    source_url = $5,
		    source_name = $6,
		    requires_official_check = $7,
		    verified_at = COALESCE($8, verified_at),
		    updated_at = NOW()
		WHERE id = $1
	`, id, kind, strings.TrimSpace(req.InfoCategory), req.CountryID,
		strings.TrimSpace(req.SourceURL), clip(sanitize.Text(req.SourceName), 200),
		req.RequiresOfficialCheck, verifiedAt)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}
