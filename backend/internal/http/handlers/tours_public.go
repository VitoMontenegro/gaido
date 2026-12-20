package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// ---------- DTO ----------

func publicOrganizerDTO(o *tour.Organizer) map[string]any {
	if o == nil {
		return nil
	}
	return map[string]any{
		"id":         o.ID,
		"kind":       o.Kind,
		"name":       o.Name,
		"about":      o.About,
		"logo_url":   o.LogoURL,
		"guide_slug": o.GuideSlug,
		"is_guide":   o.GuideID != nil && o.GuideSlug != "",
		"contacts": map[string]any{
			"phone":    o.Phone,
			"email":    o.Email,
			"telegram": o.Telegram,
			"viber":    o.Viber,
			"whatsapp": o.Whatsapp,
			"website":  o.Website,
		},
	}
}

func publicDepartureDTO(d tour.Departure) map[string]any {
	return map[string]any{
		"id":              d.ID,
		"start_date":      d.StartDate,
		"end_date":        d.EndDate,
		"seats_available": d.SeatsAvailable,
		"is_full":         d.SeatsAvailable <= 0,
	}
}

func categoryDTOs(items []tour.Category) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, c := range items {
		out = append(out, map[string]any{"id": c.ID, "slug": c.Slug, "name": c.Name, "group": c.Group})
	}
	return out
}

// tourCardDTO — картка тура в каталозі (лише публічні поля живої версії).
func tourCardDTO(t *tour.Tour) map[string]any {
	out := map[string]any{
		"id":               t.ID,
		"slug":             t.Slug,
		"title":            t.Title,
		"country_name":     t.CountryName,
		"country_slug":     t.CountrySlug,
		"start_city_name":  firstNonEmptyStr(t.Content.StartCity, t.StartCityName),
		"start_city":       firstNonEmptyStr(t.Content.StartCity, t.StartCityName),
		"end_city":         t.Content.EndCity,
		"destination":      t.Destination,
		"duration_days":    t.DurationDays,
		"price":            t.Price,
		"currency":         t.Currency,
		"max_participants": t.MaxParticipants,
		"cover_image_url":  t.CoverImageURL,
		"summary":          t.Content.Summary,
		"categories":       categoryDTOs(t.Categories),
		"organizer_name":   t.OrganizerName,
		"upcoming_count":   t.UpcomingCount,
	}
	if t.NextDeparture != nil {
		out["next_departure"] = publicDepartureDTO(*t.NextDeparture)
	}
	return out
}

func tourDetailDTO(t *tour.Tour, f tour.Fields, cats []tour.Category, deps []tour.Departure, org *tour.Organizer) map[string]any {
	depOut := make([]map[string]any, 0, len(deps))
	for _, d := range deps {
		depOut = append(depOut, publicDepartureDTO(d))
	}
	return map[string]any{
		"id":               t.ID,
		"slug":             t.Slug,
		"status":           t.Status,
		"title":            f.Title,
		"country_id":       f.CountryID,
		"country_name":     t.CountryName,
		"country_slug":     t.CountrySlug,
		"start_city_name":  firstNonEmptyStr(f.Content.StartCity, t.StartCityName),
		"destination":      f.Destination,
		"duration_days":    f.DurationDays,
		"price":            f.Price,
		"currency":         f.Currency,
		"max_participants": f.MaxParticipants,
		"cover_image_url":  f.CoverImageURL,
		"content":          f.Content,
		"categories":       categoryDTOs(cats),
		"departures":       depOut,
		"organizer":        publicOrganizerDTO(org),
		"published_at":     t.PublishedAt,
		"updated_at":       t.UpdatedAt,
	}
}

// ---------- Каталог ----------

func parseOptFloat(s string) *float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v < 0 {
		return nil
	}
	return &v
}

func parseOptInt(s string) *int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 0 {
		return nil
	}
	return &v
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// tourQueryFromRequest розбирає фільтри каталогу:
// q, category (slug через кому, можна повторювати), country, date_from, date_to,
// price_min, price_max, days_min, days_max, sort, limit, offset.
func (h *Handlers) tourQueryFromRequest(r *http.Request) (tour.PublicQuery, []tour.Category, error) {
	v := r.URL.Query()
	q := tour.PublicQuery{
		Q:           strings.TrimSpace(v.Get("q")),
		CountrySlug: strings.TrimSpace(v.Get("country")),
		PriceMin:    parseOptFloat(v.Get("price_min")),
		PriceMax:    parseOptFloat(v.Get("price_max")),
		DaysMin:     parseOptInt(v.Get("days_min")),
		DaysMax:     parseOptInt(v.Get("days_max")),
		Sort:        v.Get("sort"),
	}
	if len([]rune(q.Q)) > 100 {
		q.Q = string([]rune(q.Q)[:100])
	}
	if d, ok := tour.ParseDate(v.Get("date_from")); ok {
		q.DateFrom = &d
	}
	if d, ok := tour.ParseDate(v.Get("date_to")); ok {
		q.DateTo = &d
	}
	if n, err := strconv.Atoi(v.Get("limit")); err == nil {
		q.Limit = n
	}
	if n, err := strconv.Atoi(v.Get("offset")); err == nil {
		q.Offset = n
	}
	var slugs []string
	for _, raw := range v["category"] {
		slugs = append(slugs, splitCSV(raw)...)
	}
	if len(slugs) > 20 {
		slugs = slugs[:20]
	}
	var selected []tour.Category
	if len(slugs) > 0 {
		cats, err := h.Tours.CategoriesBySlugs(r.Context(), slugs)
		if err != nil {
			return q, nil, err
		}
		q.CategoryIDs = map[string][]int64{}
		for _, c := range cats {
			q.CategoryIDs[c.Group] = append(q.CategoryIDs[c.Group], c.ID)
		}
		if len(cats) == 0 {
			// Невідомі категорії — порожній результат, а не весь каталог.
			q.CategoryIDs[tour.GroupTheme] = []int64{-1}
		}
		selected = cats
	}
	return q, selected, nil
}

func (h *Handlers) ListTours(w http.ResponseWriter, r *http.Request) {
	q, _, err := h.tourQueryFromRequest(r)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	items, total, err := h.Tours.ListPublic(r.Context(), q)
	if err != nil {
		h.Log.Error("list tours", "err", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, tourCardDTO(t))
	}
	response.JSON(w, r, 200, map[string]any{"items": out, "total": total})
}

func (h *Handlers) ListTourCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.Tours.ListCategories(r.Context(), true)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	groups := make([]map[string]string, 0, len(tour.GroupOrder))
	for _, g := range tour.GroupOrder {
		groups = append(groups, map[string]string{"code": g, "label": tour.GroupLabels[g]})
	}
	if items == nil {
		items = []tour.Category{}
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "groups": groups})
}

func (h *Handlers) GetTourCategory(w http.ResponseWriter, r *http.Request) {
	c, err := h.Tours.GetCategoryBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if c == nil || !c.IsActive {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, 200, c)
}

func (h *Handlers) ListTourCountries(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Tours.PublicCountries(r.Context())
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		n, _ := strconv.Atoi(c[2])
		out = append(out, map[string]any{"slug": c[0], "name": c[1], "tour_count": n})
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

// ---------- Сторінка тура ----------

func (h *Handlers) tourByRef(r *http.Request, ref string) (*tour.Tour, error) {
	t, err := h.Tours.GetTourBySlug(r.Context(), ref)
	if err != nil || t != nil {
		return t, err
	}
	if id, ok := tour.IDFromRef(ref); ok {
		return h.Tours.GetTour(r.Context(), id)
	}
	return nil, nil
}

func (h *Handlers) isTourOwnerOrAdmin(r *http.Request, t *tour.Tour) bool {
	uid := middleware.UserIDFromContext(r.Context())
	if uid == 0 || t == nil {
		return false
	}
	if t.OrganizerUserID == uid {
		return true
	}
	return hasAnyRole(middleware.RolesFromContext(r.Context()), domain.RoleAdmin, domain.RoleModerator)
}

// GetTourPublic — публічна сторінка тура. Відвідувачі бачать лише опубліковану версію
// і майбутні погоджені заїзди. Власник і адміністратор з ?preview=1 бачать робочу версію.
func (h *Handlers) GetTourPublic(w http.ResponseWriter, r *http.Request) {
	t, err := h.tourByRef(r, chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	org, _ := h.Tours.GetOrganizerByID(r.Context(), t.OrganizerID)
	preview := r.URL.Query().Get("preview") == "1" && h.isTourOwnerOrAdmin(r, t)
	if preview {
		f := tour.WorkingFields(t)
		cats, _ := h.Tours.CategoriesByIDs(r.Context(), f.CategoryIDs)
		deps, _ := h.Tours.ListDepartures(r.Context(), t.ID)
		visible := make([]tour.Departure, 0, len(deps))
		today := tour.Today(timeNow())
		for _, d := range deps {
			if d.Status != tour.DepartureCancelled && !d.StartDate.Before(today.Time) {
				visible = append(visible, d)
			}
		}
		reverseDepartures(visible)
		out := tourDetailDTO(t, f, cats, visible, org)
		out["preview"] = true
		out["has_unpublished_changes"] = t.HasUnpublished
		out["changes_status"] = t.ChangesStatus
		response.JSON(w, r, 200, out)
		return
	}
	public, err := h.Tours.IsPublic(r.Context(), t.ID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if !public {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	deps, err := h.Tours.PublicDepartures(r.Context(), t.ID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := tourDetailDTO(t, t.Fields, t.Categories, deps, org)
	out["can_edit"] = h.isTourOwnerOrAdmin(r, t)
	response.JSON(w, r, 200, out)
}

func firstNonEmptyStr(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func reverseDepartures(d []tour.Departure) {
	for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
		d[i], d[j] = d[j], d[i]
	}
}
