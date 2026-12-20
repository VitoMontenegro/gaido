package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

func (h *Handlers) ListGuides(w http.ResponseWriter, r *http.Request) {
	limit, offset := paginate(r)
	var cityID, countryID *int64
	if c := r.URL.Query().Get("city_id"); c != "" {
		if id, err := strconv.ParseInt(c, 10, 64); err == nil {
			cityID = &id
		}
	}
	if slug := r.URL.Query().Get("country_slug"); slug != "" {
		country, err := h.Geo.GetCountryBySlug(r.Context(), slug)
		if err != nil || country == nil {
			response.Error(w, r, apperrors.ErrNotFound)
			return
		}
		countryID = &country.ID
	}
	guideType := r.URL.Query().Get("guide_type")
	byName := r.URL.Query().Get("sort") == "name"
	var items []domain.GuideProfile
	var total int
	var err error
	if byName {
		items, total, err = h.Guides.ListPublicByName(r.Context(), cityID, countryID, guideType, limit, offset)
	} else {
		items, err = h.Guides.ListPublic(r.Context(), cityID, countryID, guideType, limit, offset)
	}
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]domain.PublicGuideDTO, 0, len(items))
	ids := make([]int64, 0, len(items))
	for _, g := range items {
		out = append(out, h.publicGuideDTO(r.Context(), &g))
		ids = append(ids, g.ID)
	}
	if !byName {
		_ = h.Guides.TouchShown(r.Context(), ids)
	}
	h.attachGuideCities(r.Context(), out)
	h.attachGuideExcursionCounts(r.Context(), out, cityID, countryID)
	payload := map[string]any{"items": out, "limit": limit, "offset": offset}
	if byName {
		payload["total"] = total
	}
	response.JSON(w, r, 200, payload)
}
func (h *Handlers) ListTopGuides(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	out := h.ResolveTopGuides(r.Context(), limit)
	response.JSON(w, r, 200, map[string]any{"items": out})
}
func (h *Handlers) guideEligibleForTop(ctx context.Context, g *domain.GuideProfile) bool {
	if g == nil || strings.TrimSpace(g.AvatarURL) == "" {
		return false
	}
	ok, err := h.Exc.HasPublishedByGuide(ctx, g.ID)
	return err == nil && ok
}

func (h *Handlers) ResolveTopGuides(ctx context.Context, limit int) []domain.PublicGuideDTO {
	out := make([]domain.PublicGuideDTO, 0, limit)
	seen := map[int64]bool{}
	var touchIDs []int64

	placements, _ := h.Featured.ListActiveBySlotType(ctx, domain.FeaturedSlotGuide, limit)
	for _, p := range placements {
		if len(out) >= limit {
			break
		}
		g, _ := h.Guides.GetByID(ctx, p.GuideID)
		if !guideVisiblePublicly(g) || seen[g.ID] {
			continue
		}
		seen[g.ID] = true
		if !h.guideEligibleForTop(ctx, g) {
			continue
		}
		touchIDs = append(touchIDs, g.ID)
		dto := h.publicGuideDTO(ctx, g)
		dto.IsPromoted = true
		out = append(out, dto)
	}

	if len(out) < limit {
		exclude := make([]int64, 0, len(seen))
		for id := range seen {
			exclude = append(exclude, id)
		}
		byExcursions, _ := h.Guides.ListByExcursionCount(ctx, limit-len(out), exclude, true)
		for i := range byExcursions {
			g := &byExcursions[i]
			if seen[g.ID] {
				continue
			}
			seen[g.ID] = true
			touchIDs = append(touchIDs, g.ID)
			out = append(out, h.publicGuideDTO(ctx, g))
			if len(out) >= limit {
				break
			}
		}
	}

	_ = h.Guides.TouchShown(ctx, touchIDs)
	h.attachGuideCities(ctx, out)
	return out
}
func (h *Handlers) GetGuide(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if h.redirectProfileAlias(w, r, "guide", "/api/v1/guides/", slug) {
		return
	}
	g, err := h.Guides.GetBySlug(r.Context(), slug)
	if err != nil || !guideVisiblePublicly(g) {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	dto := h.publicGuideDTO(r.Context(), g)
	if avg, count, err := h.Reviews.GuideRatingStats(r.Context(), g.ID); err == nil {
		dto.RatingAvg = avg
		dto.RatingCount = count
	}
	items := []domain.PublicGuideDTO{dto}
	h.attachGuideCities(r.Context(), items)
	response.JSON(w, r, 200, items[0])
}
func (h *Handlers) ListExcursions(w http.ResponseWriter, r *http.Request) {
	limit, offset := paginate(r)
	var cityID *int64
	if c := r.URL.Query().Get("city_id"); c != "" {
		if id, err := strconv.ParseInt(c, 10, 64); err == nil {
			cityID = &id
		}
	}
	var dateFilter *time.Time
	if d := r.URL.Query().Get("date"); d != "" {
		if t, err := parseDateQuery(d); err == nil {
			dateFilter = t
		}
	}
	items, err := h.Exc.ListPublicEnriched(r.Context(), cityID, r.URL.Query().Get("country_slug"), r.URL.Query().Get("q"), dateFilter, limit, offset)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	total, err := h.Exc.CountPublicEnriched(r.Context(), cityID, r.URL.Query().Get("country_slug"), r.URL.Query().Get("q"), dateFilter)
	if err != nil {
		total = len(items)
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}
func (h *Handlers) GetExcursion(w http.ResponseWriter, r *http.Request) {
	e, err := h.getExcursionViewByRef(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if e != nil && e.Status == "MOVED_TO_TOUR" {
		var tourSlug string
		var tourID int64
		_ = h.DB.Pool.QueryRow(r.Context(), `
			SELECT t.id, COALESCE(t.slug, '') FROM excursions ex
			JOIN tours t ON t.id = ex.migrated_to_tour_id
			WHERE ex.id = $1
		`, e.ID).Scan(&tourID, &tourSlug)
		if tourID > 0 {
			target := tourSlug
			if target == "" {
				target = strconv.FormatInt(tourID, 10)
			}
			w.Header().Set("X-Moved-To-Tour", target)
			response.JSON(w, r, 301, map[string]any{
				"moved_to_tour":      true,
				"migrated_tour_id":   tourID,
				"migrated_tour_slug": target,
			})
			return
		}
	}
	if !h.canViewExcursion(r.Context(), e) {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	e.MapEmbedURL = guidesvc.ResolveMapEmbed(e.MapEmbedURL)
	if g, err := h.Guides.GetByID(r.Context(), e.GuideID); err == nil && g != nil && g.HasPublicContact() {
		e.GuideContacts = h.publicGuideDTO(r.Context(), g).Contacts
		e.GuideAbout = domain.PublicGuideAbout(g.About)
	}
	if avg, count, err := h.Reviews.GuideRatingStats(r.Context(), e.GuideID); err == nil {
		e.GuideRatingAvg = avg
		e.GuideRatingCount = count
	}
	response.JSON(w, r, 200, e)
}
func (h *Handlers) ListGuideExcursions(w http.ResponseWriter, r *http.Request) {
	g, err := h.Guides.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil || !guideVisiblePublicly(g) {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	items, err := h.Exc.ListPublishedByGuide(r.Context(), g.ID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}
