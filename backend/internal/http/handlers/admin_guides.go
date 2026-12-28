package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

func (h *Handlers) AdminListGuides(w http.ResponseWriter, r *http.Request) {
	q := adminListQuery(r)
	items, total, err := h.Guides.ListAdmin(r.Context(), q)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	ids := make([]int64, 0, len(items))
	for _, g := range items {
		ids = append(ids, g.ID)
	}
	allDocs, err := h.Guides.ListDocumentsByGuideIDs(r.Context(), ids)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	countries, err := h.Guides.ListAdminCountries(r.Context(), q.Status)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	citiesByGuide, err := h.Guides.ListCityNamesByGuideIDs(r.Context(), ids)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	docsByGuide := make(map[int64][]map[string]any)
	hasLicenseByGuide := make(map[int64]bool)
	for _, d := range allDocs {
		docsByGuide[d.GuideID] = append(docsByGuide[d.GuideID], map[string]any{
			"id":        d.ID,
			"type":      d.Type,
			"mime_type": d.MimeType,
			"size":      d.Size,
			"filename":  documentFilename(d.StorageKey),
		})
		if d.Type == domain.DocTypeGuideLicense || d.Type == domain.DocTypeEntertainerLicense {
			hasLicenseByGuide[d.GuideID] = true
		}
	}
	out := make([]map[string]any, 0, len(items))
	for _, g := range items {
		profile := guidesvc.BuildGuideAccountProfile(&g, hasLicenseByGuide[g.ID])
		docs := docsByGuide[g.ID]
		if docs == nil {
			docs = []map[string]any{}
		}
		cities := citiesByGuide[g.ID]
		if cities == nil {
			cities = []string{}
		}
		row := map[string]any{
			"id":             g.ID,
			"display_name":   g.DisplayName,
			"slug":           g.WebsiteSlug,
			"status":         g.Status,
			"avatar_url":     g.AvatarURL,
			"guide_type":     profile.GuideType,
			"catalog_status": profile.CatalogStatus,
			"created_at":     g.CreatedAt,
			"cities":         cities,
			"documents":      docs,
		}
		if profile.TypeBadge != nil {
			row["type_badge"] = *profile.TypeBadge
		}
		out = append(out, row)
	}
	if countries == nil {
		countries = []postgres.AdminCountry{}
	}
	response.JSON(w, r, 200, map[string]any{"items": out, "total": total, "limit": q.Limit, "offset": q.Offset, "countries": countries})
}

func documentFilename(storageKey string) string {
	name := filepath.Base(strings.ReplaceAll(storageKey, "\\", "/"))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "document"
	}
	return name
}

func (h *Handlers) AdminServeGuideDocument(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if id <= 0 {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	doc, err := h.Guides.GetDocumentByID(r.Context(), id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if doc == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	f, mime, err := h.Media.OpenGuideDocument(doc.StorageKey)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			h.Log.Error("guide document file unavailable", "document_id", doc.ID, "error", err)
		}
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", `inline; filename="`+strings.ReplaceAll(documentFilename(doc.StorageKey), `"`, "")+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, f)
}
func (h *Handlers) AdminUpdateGuide(w http.ResponseWriter, r *http.Request) {
	gid, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	g, err := h.Guides.GetByID(r.Context(), gid)
	if err != nil || g == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	var req struct {
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	g.AvatarURL = strings.TrimSpace(req.AvatarURL)
	if err := h.Guides.UpdateProfile(r.Context(), g); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	actor := middleware.UserIDFromContext(r.Context())
	_ = h.Audit.Log(r.Context(), &actor, "GUIDE_AVATAR_UPDATE", "guide", &gid, "", g.AvatarURL, r.RemoteAddr, r.UserAgent())
	response.JSON(w, r, 200, map[string]any{
		"id":           g.ID,
		"display_name": g.DisplayName,
		"slug":         g.WebsiteSlug,
		"status":       g.Status,
		"avatar_url":   g.AvatarURL,
	})
}
func (h *Handlers) AdminImpersonateGuide(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if id <= 0 {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	g, err := h.Guides.GetByID(r.Context(), id)
	if err != nil || g == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	u, err := h.Users.GetByID(r.Context(), g.UserID)
	if err != nil || u == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	for _, role := range u.Roles {
		if role == domain.RoleAdmin {
			response.Error(w, r, apperrors.ErrForbidden)
			return
		}
	}
	actor := middleware.UserIDFromContext(r.Context())
	_ = h.Audit.Log(r.Context(), &actor, "GUIDE_IMPERSONATE", "guide", &id, "", g.DisplayName, r.RemoteAddr, r.UserAgent())
	response.JSON(w, r, 200, map[string]any{
		"guide_id":     g.ID,
		"user_id":      g.UserID,
		"display_name": g.DisplayName,
		"slug":         g.WebsiteSlug,
		"status":       g.Status,
	})
}

func (h *Handlers) AdminDeleteGuide(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if id <= 0 {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	g, err := h.Guides.GetByID(r.Context(), id)
	if err != nil || g == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if err := h.Exc.DeleteAllByGuide(r.Context(), id); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if err := h.Guides.AdminDelete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, r, apperrors.ErrNotFound)
			return
		}
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	actor := middleware.UserIDFromContext(r.Context())
	_ = h.Audit.Log(r.Context(), &actor, "GUIDE_DELETE", "guide", &id, g.DisplayName, "", r.RemoteAddr, r.UserAgent())
	response.JSON(w, r, 200, map[string]string{"status": "deleted"})
}
