package handlers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/homepage"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
)

const (
	// keySvitAboutVisible — чи показує /svit свій блок «Про нас». Не залежить від блока about на головній.
	keySvitAboutVisible = "svit_about_visible"

	homeBodyLimit    = 1 << 20
	homeVersionLimit = 100
)

var (
	errHomeInvalid  = apperrors.New("HOME_INVALID", "Перевірте виділені поля сторінки", 422)
	errHomeConflict = apperrors.New("REVISION_CONFLICT", "Сторінку вже змінив інший редактор. Оновіть сторінку, щоб побачити його правки", 409)
	errHomeNoDraft  = apperrors.New("HOME_NO_DRAFT", "Немає змін для публікації", 409)
)

type homePagePayload struct {
	// Revision 0 — діють тексти за замовчуванням.
	Revision         int              `json:"revision"`
	PublishedAt      *time.Time       `json:"published_at"`
	Blocks           []homepage.Block `json:"blocks"`
	Header           homepage.Header  `json:"header"`
	Footer           homepage.Footer  `json:"footer"`
	SvitAboutVisible bool             `json:"svit_about_visible"`
}

type homeDraftPayload struct {
	// Status: default — у БД порожньо, published — чернетки немає, draft — є ще не опубліковані зміни.
	Status    string           `json:"status"`
	Revision  int              `json:"revision"`
	Author    string           `json:"author"`
	UpdatedAt *time.Time       `json:"updated_at"`
	Content   homepage.Content `json:"content"`
	// Preview — той самий зміст, яким його побачить відвідувач після публікації.
	Preview homepage.Content `json:"preview"`
	// Problems — що завадить публікації.
	Problems []homepage.FieldError `json:"problems"`
}

// LoadPublishedHome повертає опублікований зміст, а без нього — тексти за замовчуванням.
// Помилку БД віддає як є: запасні тексти показали б розділи, закриті на цьому сайті.
func (h *Handlers) LoadPublishedHome(ctx context.Context) (homepage.Content, *homepage.Version, error) {
	v, err := h.HomePage.Published(ctx)
	if err != nil {
		return homepage.Content{}, nil, err
	}
	if v == nil {
		return homepage.Default(), nil, nil
	}
	return v.Content, v, nil
}

func (h *Handlers) GetHomePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	content, version, err := h.LoadPublishedHome(ctx)
	if err != nil {
		h.serverError(w, r, "home page load failed", err)
		return
	}
	aboutVisible, err := h.Settings.GetBool(ctx, keySvitAboutVisible, false)
	if err != nil {
		h.serverError(w, r, "home page settings load failed", err)
		return
	}
	content = content.Public()
	out := homePagePayload{Blocks: content.Blocks, Header: content.Header, Footer: content.Footer, SvitAboutVisible: aboutVisible}
	if version != nil {
		out.Revision, out.PublishedAt = version.Revision, version.PublishedAt
	}
	h.writeHomeJSON(w, r, out)
}

// writeHomeJSON віддає публічну відповідь головної з ETag.
func (h *Handlers) writeHomeJSON(w http.ResponseWriter, r *http.Request, out any) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(out); err != nil {
		h.serverError(w, r, "home page encode failed", err)
		return
	}
	// no-cache: копію можна тримати, але щоразу звіряти за ETag. Тому публікація видна одразу.
	sum := sha256.Sum256(body.Bytes())
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", etag)
	if strings.Contains(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body.Bytes())
}

func (h *Handlers) homeMediaExists(key string) bool {
	path := h.Media.PublicPath(key)
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func (h *Handlers) GetBanner(w http.ResponseWriter, r *http.Request) {
	page := chi.URLParam(r, "page")
	version, err := h.HomePage.ForPage(page).Published(r.Context())
	if err != nil {
		h.serverError(w, r, "banner load failed", err)
		return
	}
	content := homepage.DefaultForPage(page)
	if version != nil {
		content = version.Content
	}
	h.writeHomeJSON(w, r, content.Public().Blocks[0].Data.(*homepage.Hero).Image)
}

func (h *Handlers) writeHomeDraft(w http.ResponseWriter, r *http.Request, v *homepage.Version) {
	out := homeDraftPayload{Status: "default", Content: homepage.DefaultForPage(chi.URLParam(r, "page"))}
	if v != nil {
		out = homeDraftPayload{Status: v.Status, Revision: v.Revision, Author: v.Author, UpdatedAt: &v.UpdatedAt, Content: v.Content}
	}
	out.Preview = out.Content.Public()
	out.Problems = out.Content.ReadyForPage(chi.URLParam(r, "page"), h.homeMediaExists)
	if out.Problems == nil {
		out.Problems = []homepage.FieldError{}
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, r, http.StatusOK, out)
}

func (h *Handlers) AdminGetHomeDraft(w http.ResponseWriter, r *http.Request) {
	v, err := h.HomePage.ForPage(chi.URLParam(r, "page")).Current(r.Context())
	if err != nil {
		h.serverError(w, r, "home draft load failed", err)
		return
	}
	h.writeHomeDraft(w, r, v)
}

// decodeHomeBody читає тіло запиту. Поле revision обовʼязкове: без нього не видно чужих правок.
func decodeHomeBody(w http.ResponseWriter, r *http.Request, req any, revision **int) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, homeBodyLimit)).Decode(req)
	if err != nil || (revision != nil && *revision == nil) {
		response.Error(w, r, apperrors.ErrValidation)
		return false
	}
	return true
}

func homeInvalid(errs []homepage.FieldError) error {
	return errHomeInvalid.WithDetails(map[string]any{"errors": errs})
}

func (h *Handlers) homeEditError(w http.ResponseWriter, r *http.Request, msg string, err error) {
	var invalid *apperrors.AppError
	switch {
	case errors.As(err, &invalid):
		response.Error(w, r, invalid)
	case errors.Is(err, homepage.ErrConflict):
		// Хто й коли змінив — підказка редактору; без неї конфлікт лишається конфліктом.
		if cur, curErr := h.HomePage.ForPage(chi.URLParam(r, "page")).Current(r.Context()); curErr == nil && cur != nil {
			response.Error(w, r, errHomeConflict.WithDetails(map[string]any{
				"revision": cur.Revision, "author": cur.Author, "updated_at": cur.UpdatedAt,
			}))
			return
		}
		response.Error(w, r, errHomeConflict)
	case errors.Is(err, homepage.ErrNoDraft):
		response.Error(w, r, errHomeNoDraft)
	case errors.Is(err, homepage.ErrNotFound):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.serverError(w, r, msg, err)
	}
}

func (h *Handlers) auditHome(r *http.Request, action, entity string, id *int64, value any) {
	raw, _ := json.Marshal(value)
	actor := middleware.UserIDFromContext(r.Context())
	_ = h.Audit.Log(r.Context(), &actor, action, entity, id, "", string(raw), r.RemoteAddr, r.UserAgent())
}

func (h *Handlers) AdminSaveHomeDraft(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision *int             `json:"revision"`
		Content  homepage.Content `json:"content"`
	}
	if !decodeHomeBody(w, r, &req, &req.Revision) {
		return
	}
	if errs := req.Content.CleanForPage(chi.URLParam(r, "page")); len(errs) > 0 {
		response.Error(w, r, homeInvalid(errs))
		return
	}
	v, err := h.HomePage.ForPage(chi.URLParam(r, "page")).SaveDraft(r.Context(), middleware.UserIDFromContext(r.Context()), *req.Revision, req.Content)
	if err != nil {
		h.homeEditError(w, r, "home draft save failed", err)
		return
	}
	h.auditHome(r, "HOME_DRAFT_SAVE", "home_page", &v.ID, map[string]int{"revision": v.Revision})
	h.writeHomeDraft(w, r, v)
}

func (h *Handlers) AdminPublishHome(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision *int `json:"revision"`
	}
	if !decodeHomeBody(w, r, &req, &req.Revision) {
		return
	}
	check := func(c homepage.Content) error {
		page := chi.URLParam(r, "page")
		if errs := c.CleanForPage(page); len(errs) > 0 {
			return homeInvalid(errs)
		}
		if errs := c.ReadyForPage(page, h.homeMediaExists); len(errs) > 0 {
			return homeInvalid(errs)
		}
		return nil
	}
	v, err := h.HomePage.ForPage(chi.URLParam(r, "page")).Publish(r.Context(), middleware.UserIDFromContext(r.Context()), *req.Revision, check)
	if err != nil {
		h.homeEditError(w, r, "home publish failed", err)
		return
	}
	h.auditHome(r, "HOME_PUBLISH", "home_page", &v.ID, map[string]int{"revision": v.Revision})
	h.writeHomeDraft(w, r, v)
}

func (h *Handlers) AdminListHomeVersions(w http.ResponseWriter, r *http.Request) {
	items, err := h.HomePage.ForPage(chi.URLParam(r, "page")).Versions(r.Context(), homeVersionLimit)
	if err != nil {
		h.serverError(w, r, "home versions load failed", err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) AdminRestoreHomeVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	var req struct {
		Revision *int `json:"revision"`
	}
	if !decodeHomeBody(w, r, &req, &req.Revision) {
		return
	}
	v, err := h.HomePage.ForPage(chi.URLParam(r, "page")).Restore(r.Context(), middleware.UserIDFromContext(r.Context()), *req.Revision, id)
	if err != nil {
		h.homeEditError(w, r, "home restore failed", err)
		return
	}
	h.auditHome(r, "HOME_RESTORE", "home_page", &v.ID, map[string]int64{"from_version": id, "revision": int64(v.Revision)})
	h.writeHomeDraft(w, r, v)
}

func (h *Handlers) AdminGetHomeSettings(w http.ResponseWriter, r *http.Request) {
	visible, err := h.Settings.GetBool(r.Context(), keySvitAboutVisible, false)
	if err != nil {
		h.serverError(w, r, "home settings load failed", err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]bool{"svit_about_visible": visible})
}

func (h *Handlers) AdminSetHomeSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SvitAboutVisible *bool `json:"svit_about_visible"`
	}
	if !decodeHomeBody(w, r, &req, nil) {
		return
	}
	if req.SvitAboutVisible == nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if err := h.Settings.Set(r.Context(), keySvitAboutVisible, strconv.FormatBool(*req.SvitAboutVisible)); err != nil {
		h.serverError(w, r, "home settings save failed", err)
		return
	}
	h.auditHome(r, "HOME_SETTINGS_UPDATE", "site_settings", nil, map[string]bool{keySvitAboutVisible: *req.SvitAboutVisible})
	h.AdminGetHomeSettings(w, r)
}

// AdminUploadHomePhoto приймає фото головної. На відміну від /media, не ставить позначку в кутку й не перекодовує файл.
func (h *Handlers) AdminUploadHomePhoto(w http.ResponseWriter, r *http.Request) {
	// Запас — на межі й заголовки multipart.
	r.Body = http.MaxBytesReader(w, r.Body, h.Cfg.MediaMaxUploadBytes+homeBodyLimit)
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Не вдалося завантажити фото", 400))
		return
	}
	defer file.Close()
	key, err := h.Media.SaveCleanImage(file, header.Header.Get("Content-Type"), h.Cfg.MediaMaxUploadBytes)
	if err != nil {
		h.Log.Warn("home photo rejected", "err", err, "request_id", middleware.GetRequestID(r.Context()))
		response.Error(w, r, mediaUploadError(err))
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]string{"public_key": key})
}
