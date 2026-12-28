package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/impersonate"
	"github.com/vitomonte/experts-tourister/internal/media"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

var errDocumentTooLarge = errors.New("document too large")

type carrierDocumentDTO struct {
	Type       string     `json:"type"`
	Required   bool       `json:"required"`
	Uploaded   bool       `json:"uploaded"`
	MimeType   string     `json:"mime_type,omitempty"`
	SizeBytes  int64      `json:"size_bytes,omitempty"`
	UploadedAt *time.Time `json:"uploaded_at,omitempty"`
	// ID — лише для адміністратора: за ним відкривається файл.
	ID int64 `json:"id,omitempty"`
}

// carrierDocumentsDTO — документи для поточного статусу, далі решта завантажених.
func (h *Handlers) carrierDocumentsDTO(ctx context.Context, prof *domain.CarrierProfile, admin bool) (map[string]any, error) {
	docs, err := h.Carriers.ListDocuments(ctx, prof.ProviderID)
	if err != nil {
		return nil, err
	}
	required := domain.RequiredCarrierDocuments(prof.CarrierType)
	items := make([]carrierDocumentDTO, 0, len(required)+len(docs))
	for _, t := range required {
		items = append(items, carrierDocumentDTO{Type: t, Required: true})
	}
	complete := len(required)
	for _, d := range docs {
		i := slices.Index(required, d.Type)
		if i < 0 {
			items = append(items, carrierDocumentDTO{Type: d.Type})
			i = len(items) - 1
		} else {
			complete--
		}
		it := &items[i]
		it.Uploaded, it.MimeType, it.SizeBytes, it.UploadedAt = true, d.MimeType, d.SizeBytes, &d.UploadedAt
		if admin {
			it.ID = d.ID
		}
	}
	return map[string]any{
		"carrier_type": prof.CarrierType,
		"complete":     complete == 0,
		"items":        items,
		"max_bytes":    h.Cfg.MediaMaxUploadBytes,
	}, nil
}

func (h *Handlers) ownCarrierProfile(w http.ResponseWriter, r *http.Request) *domain.CarrierProfile {
	prof, err := h.Carriers.GetProfileByUserID(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return nil
	}
	if prof == nil {
		response.Error(w, r, apperrors.ErrCarrierProfileReq)
	}
	return prof
}

func (h *Handlers) writeCarrierDocuments(w http.ResponseWriter, r *http.Request, prof *domain.CarrierProfile, admin bool) {
	dto, err := h.carrierDocumentsDTO(r.Context(), prof, admin)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	response.JSON(w, r, 200, dto)
}

func (h *Handlers) ListCarrierDocuments(w http.ResponseWriter, r *http.Request) {
	if prof := h.ownCarrierProfile(w, r); prof != nil {
		h.writeCarrierDocuments(w, r, prof, false)
	}
}

// readCarrierDocument читає поле file потоково: ParseMultipartForm міг би скинути документ у тимчасову теку.
func (h *Handlers) readCarrierDocument(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	limit := h.Cfg.MediaMaxUploadBytes
	r.Body = http.MaxBytesReader(w, r.Body, limit+1<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	for {
		part, err := mr.NextPart()
		if err != nil {
			return nil, err
		}
		if part.FormName() != "file" {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, limit+1))
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > limit {
			return nil, errDocumentTooLarge
		}
		return data, nil
	}
}

func (h *Handlers) carrierDocumentError(err error) *apperrors.AppError {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, errDocumentTooLarge), errors.As(err, &tooLarge):
		return apperrors.New("DOCUMENT_TOO_LARGE", "Файл завеликий. Дозволено до "+strconv.FormatInt(h.Cfg.MediaMaxUploadBytes>>20, 10)+" МБ", 400)
	case errors.Is(err, media.ErrImageTooLarge):
		return apperrors.New("DOCUMENT_INVALID", "Зображення має занадто велику роздільну здатність", 400)
	case errors.Is(err, media.ErrDocumentUnreadable):
		return apperrors.New("DOCUMENT_INVALID", "Не вдалося прочитати зображення. Оберіть інший файл", 400)
	default:
		return apperrors.New("DOCUMENT_INVALID", "Завантажте файл PDF, JPG, PNG або WebP", 400)
	}
}

func (h *Handlers) PutCarrierDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.UserIDFromContext(ctx)
	if impersonate.FromContext(ctx) != nil {
		response.Error(w, r, apperrors.ErrForbidden)
		return
	}
	if h.rejectIfRoleRevoked(w, r, userID, domain.RoleCarrier) {
		return
	}
	docType := chi.URLParam(r, "type")
	if !domain.ValidCarrierDocumentType(docType) {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	prof := h.ownCarrierProfile(w, r)
	if prof == nil {
		return
	}
	if !slices.Contains(domain.RequiredCarrierDocuments(prof.CarrierType), docType) {
		response.Error(w, r, apperrors.New("DOCUMENT_NOT_REQUIRED", "Для вашого статусу цей документ не потрібен", 400))
		return
	}
	data, err := h.readCarrierDocument(w, r)
	if err != nil {
		response.Error(w, r, h.carrierDocumentError(err))
		return
	}
	key, mime, err := h.Media.NewCarrierDocumentKey(data)
	if err != nil {
		response.Error(w, r, h.carrierDocumentError(err))
		return
	}
	if err = h.Carriers.ReserveDocumentFile(ctx, key); err == nil {
		if err = h.Media.WriteCarrierDocument(key, data); err == nil {
			err = h.Carriers.SaveDocument(ctx, domain.CarrierDocument{
				ProviderID: prof.ProviderID, Type: docType, StorageKey: key, MimeType: mime, SizeBytes: int64(len(data)),
			})
		}
	}
	if err != nil {
		// Файл не чіпаємо: якщо запис усе ж відбувся, він потрібен; інакше його прибере черга.
		if errors.Is(err, postgres.ErrCarrierDocumentOwner) {
			response.Error(w, r, apperrors.ErrCarrierProfileReq)
			return
		}
		h.Log.Error("carrier document save failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	_ = h.Audit.Log(ctx, &userID, "CARRIER_DOCUMENT_UPLOAD", "carrier", &prof.ProviderID, "", docType, r.RemoteAddr, r.UserAgent())
	h.purgeCarrierDocumentFiles(ctx)
	h.writeCarrierDocuments(w, r, prof, false)
}

func (h *Handlers) DeleteCarrierDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if impersonate.FromContext(ctx) != nil {
		response.Error(w, r, apperrors.ErrForbidden)
		return
	}
	prof := h.ownCarrierProfile(w, r)
	if prof == nil {
		return
	}
	docType := chi.URLParam(r, "type")
	found, err := h.Carriers.DeleteDocument(ctx, prof.ProviderID, docType)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if !found {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	userID := middleware.UserIDFromContext(ctx)
	_ = h.Audit.Log(ctx, &userID, "CARRIER_DOCUMENT_DELETE", "carrier", &prof.ProviderID, docType, "", r.RemoteAddr, r.UserAgent())
	h.purgeCarrierDocumentFiles(ctx)
	h.writeCarrierDocuments(w, r, prof, false)
}

// PurgeCarrierDocumentFiles стирає з диска файли видалених і замінених документів.
func (h *Handlers) PurgeCarrierDocumentFiles(ctx context.Context) (int, error) {
	return h.Carriers.PurgeDocumentFiles(ctx, h.Media.RemoveCarrierDocument)
}

// purgeCarrierDocumentFiles — одразу після зміни; невдачу повторить фонова задача.
func (h *Handlers) purgeCarrierDocumentFiles(ctx context.Context) {
	if _, err := h.PurgeCarrierDocumentFiles(context.WithoutCancel(ctx)); err != nil {
		h.Log.Warn("carrier document file removal failed", "error", err)
	}
}

// requireDocumentsAdmin дублює RBAC маршруту: документи бачить лише ROLE_ADMIN.
func requireDocumentsAdmin(w http.ResponseWriter, r *http.Request) bool {
	if slices.Contains(middleware.RolesFromContext(r.Context()), domain.RoleAdmin) {
		return true
	}
	response.Error(w, r, apperrors.ErrForbidden)
	return false
}

func (h *Handlers) AdminListCarrierDocuments(w http.ResponseWriter, r *http.Request) {
	if !requireDocumentsAdmin(w, r) {
		return
	}
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	prof, err := h.Carriers.GetProfileByProviderID(r.Context(), id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if prof == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	h.writeCarrierDocuments(w, r, prof, true)
}

func (h *Handlers) AdminServeCarrierDocument(w http.ResponseWriter, r *http.Request) {
	if !requireDocumentsAdmin(w, r) {
		return
	}
	ctx := r.Context()
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	doc, err := h.Carriers.GetDocument(ctx, id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if doc == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	f, err := h.Media.OpenCarrierDocument(doc.StorageKey)
	if err != nil {
		h.Log.Error("carrier document file unavailable", "document_id", doc.ID, "error", err)
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	defer f.Close()
	actor := middleware.UserIDFromContext(ctx)
	// Без запису в аудит файл не видаємо.
	if err := h.Audit.Log(ctx, &actor, "CARRIER_DOCUMENT_VIEW", "carrier", &doc.ProviderID, "", doc.Type, r.RemoteAddr, r.UserAgent()); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	hdr := w.Header()
	hdr.Set("Content-Type", doc.MimeType)
	hdr.Set("Content-Disposition", `attachment; filename="`+doc.Type+"-"+strconv.FormatInt(doc.ProviderID, 10)+filepath.Ext(doc.StorageKey)+`"`)
	hdr.Set("Cache-Control", "private, no-store")
	hdr.Set("X-Content-Type-Options", "nosniff")
	hdr.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	hdr.Set("X-Robots-Tag", "noindex")
	http.ServeContent(w, r, "", time.Time{}, f)
}
