package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// Розміщення туру платне; оплата й домовленість — поза сайтом. Адміністратор
// вручну погоджує тур після офлайн-домовленості. Автоматичної перевірки оплати немає.

func (h *Handlers) auditTour(r *http.Request, actor int64, action, entity string, id int64, note string) {
	if h.Audit == nil {
		return
	}
	_ = h.Audit.Log(r.Context(), &actor, action, entity, &id, "", note, r.RemoteAddr, r.UserAgent())
}

func adminTourID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	return id, err == nil && id > 0
}

func (h *Handlers) AdminListTours(w http.ResponseWriter, r *http.Request) {
	items, err := h.Tours.ListForReview(r.Context(), r.URL.Query().Get("queue"))
	if err != nil {
		h.tourErr(w, r, "admin list tours", err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		row := ownerTourDTO(t, t.Fields, t.Categories)
		row["organizer_name"] = t.OrganizerName
		row["organizer_id"] = t.OrganizerID
		out = append(out, row)
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

// AdminGetTour — жива версія, неопубліковані правки і заїзди для рішення.
func (h *Handlers) AdminGetTour(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	t, err := h.Tours.GetTourWithAggregates(r.Context(), id)
	if err != nil {
		h.tourErr(w, r, "admin get tour", err)
		return
	}
	if t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	org, _ := h.Tours.GetOrganizerByID(r.Context(), t.OrganizerID)
	deps, _ := h.Tours.ListDepartures(r.Context(), t.ID)
	out := ownerTourDTO(t, t.Fields, t.Categories)
	out["live"] = t.Fields
	if t.HasUnpublished {
		draft := tour.WorkingFields(t)
		cats, _ := h.Tours.CategoriesByIDs(r.Context(), draft.CategoryIDs)
		out["draft"] = draft
		out["draft_categories"] = categoryDTOs(cats)
	}
	out["departures"] = deps
	out["organizer"] = org
	response.JSON(w, r, 200, out)
}

func (h *Handlers) notifyOrganizer(r *http.Request, t *tour.Tour, ntype string, extra map[string]any) {
	if t == nil || t.OrganizerUserID == 0 {
		return
	}
	payload := map[string]any{"tour_id": t.ID, "title": t.Title}
	for k, v := range extra {
		payload[k] = v
	}
	b, _ := json.Marshal(payload)
	_ = h.CreateNotification(r.Context(), t.OrganizerUserID, ntype, string(b))
}

func (h *Handlers) AdminApproveTour(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	t, err := h.Tours.GetTour(r.Context(), id)
	if err != nil || t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	// Перевірка робочої версії ще раз — перед тим як вона стане публічною.
	if errs := tour.ValidateForSubmit(tour.WorkingFields(t)); len(errs) > 0 {
		response.Error(w, r, submitRequirementsResponse(errs))
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())
	if err := h.Tours.Approve(r.Context(), id, adminID, slugForTour); err != nil {
		h.tourErr(w, r, "approve tour", err)
		return
	}
	h.auditTour(r, adminID, "TOUR_APPROVED", "tour", id, "")
	h.notifyOrganizer(r, t, "TOUR_APPROVED", nil)
	h.AdminGetTour(w, r)
}

func (h *Handlers) AdminRejectTour(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	note := clip(sanitize.Text(req.Note), 2000)
	if utf8.RuneCountInString(note) < 3 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть причину відмови — її побачить організатор", 400))
		return
	}
	t, err := h.Tours.GetTour(r.Context(), id)
	if err != nil || t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())
	if err := h.Tours.Reject(r.Context(), id, adminID, note); err != nil {
		h.tourErr(w, r, "reject tour", err)
		return
	}
	h.auditTour(r, adminID, "TOUR_REJECTED", "tour", id, note)
	h.notifyOrganizer(r, t, "TOUR_REJECTED", map[string]any{"note": note})
	h.AdminGetTour(w, r)
}

func (h *Handlers) AdminUnpublishTour(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	t, err := h.Tours.GetTour(r.Context(), id)
	if err != nil || t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	note := clip(sanitize.Text(req.Note), 2000)
	if err := h.Tours.Unpublish(r.Context(), id, note); err != nil {
		h.tourErr(w, r, "admin unpublish tour", err)
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())
	h.auditTour(r, adminID, "TOUR_UNPUBLISHED", "tour", id, note)
	h.notifyOrganizer(r, t, "TOUR_UNPUBLISHED", map[string]any{"note": note})
	h.AdminGetTour(w, r)
}

// ---------- Довідник категорій ----------

func (h *Handlers) AdminListTourCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.Tours.ListCategories(r.Context(), false)
	if err != nil {
		h.tourErr(w, r, "admin list categories", err)
		return
	}
	if items == nil {
		items = []tour.Category{}
	}
	groups := make([]map[string]string, 0, len(tour.GroupOrder))
	for _, g := range tour.GroupOrder {
		groups = append(groups, map[string]string{"code": g, "label": tour.GroupLabels[g]})
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "groups": groups})
}

func (h *Handlers) AdminSaveTourCategory(w http.ResponseWriter, r *http.Request) {
	var c tour.Category
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&c); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if idStr := chi.URLParam(r, "id"); idStr != "" {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			response.Error(w, r, apperrors.ErrValidation)
			return
		}
		c.ID = id
	} else {
		c.ID = 0
		c.IsActive = true
	}
	c.Name = clip(sanitize.Text(c.Name), 120)
	c.SEOTitle = clip(sanitize.Text(c.SEOTitle), 200)
	c.SEODescription = clip(sanitize.Text(c.SEODescription), 400)
	c.Intro = clip(sanitize.Text(c.Intro), 4000)
	c.ImageURL = clip(strings.TrimSpace(c.ImageURL), 500)
	c.Slug = strings.TrimSpace(c.Slug)
	if c.Slug == "" {
		c.Slug = guidesvc.ArticleSlug("", c.Name)
	} else {
		c.Slug = guidesvc.ArticleSlug(c.Slug, c.Name)
	}
	if utf8.RuneCountInString(c.Name) < 2 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть назву категорії", 400))
		return
	}
	if !tour.ValidGroup(c.Group) {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Оберіть групу категорії", 400))
		return
	}
	if taken, err := h.Tours.CategorySlugTaken(r.Context(), c.Slug, c.ID); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	} else if taken {
		response.Error(w, r, apperrors.New("SLUG_TAKEN", "Така адреса категорії вже існує", 409))
		return
	}
	if err := h.Tours.SaveCategory(r.Context(), &c); err != nil {
		h.tourErr(w, r, "save category", err)
		return
	}
	saved, _ := h.Tours.GetCategoryByID(r.Context(), c.ID)
	response.JSON(w, r, 200, saved)
}

func (h *Handlers) AdminDeleteTourCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if err := h.Tours.DeleteCategory(r.Context(), id); err != nil {
		h.tourErr(w, r, "delete category", err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "deleted"})
}

// ---------- Організатори ----------

func (h *Handlers) AdminListTourOrganizers(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	items, total, err := h.Tours.ListOrganizers(r.Context(), limit, offset)
	if err != nil {
		h.tourErr(w, r, "list organizers", err)
		return
	}
	if items == nil {
		items = []tour.Organizer{}
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

func (h *Handlers) AdminSetTourOrganizerStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := adminTourID(r)
	if !ok {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Status != tour.OrganizerActive && req.Status != tour.OrganizerBlocked {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if err := h.Tours.SetOrganizerStatus(r.Context(), id, req.Status); err != nil {
		h.tourErr(w, r, "set organizer status", err)
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())
	h.auditTour(r, adminID, "TOUR_ORGANIZER_"+strings.ToUpper(req.Status), "tour_organizer", id, "")
	response.JSON(w, r, 200, map[string]string{"status": req.Status})
}

// AdminListTourInquiries — заявки на тури для підтримки (за організатором або всі останні).
func (h *Handlers) AdminListTourInquiries(w http.ResponseWriter, r *http.Request) {
	orgID, _ := strconv.ParseInt(r.URL.Query().Get("organizer_id"), 10, 64)
	uid := middleware.UserIDFromContext(r.Context())
	items, err := h.Tours.ListInquiries(r.Context(), 0, orgID, 0, r.URL.Query().Get("status"), uid)
	if err != nil {
		h.tourErr(w, r, "admin tour inquiries", err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}
