package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

const (
	serviceReviewsDefaultLimit = 20
	serviceReviewsMaxLimit     = 100
	serviceReviewBodyMin       = 10
	serviceReviewBodyMax       = 2000
)

var (
	errServiceReviewOwn      = apperrors.New("OWN_TARGET", "Не можна залишити відгук про власний бізнес.", 403)
	errServiceReviewExists   = apperrors.New("SERVICE_REVIEW_EXISTS", "Ви вже залишили відгук.", 409)
	errServiceReviewStatus   = apperrors.New("REVIEW_STATUS", "Статус відгуку вже змінився. Оновіть список.", 409)
	errServiceReviewRevision = apperrors.New("REVISION_CONFLICT", "Автор змінив відгук. Перегляньте нову версію.", 409)
)

func (h *Handlers) serviceReviewError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, postgres.ErrServiceReviewOwn):
		response.Error(w, r, errServiceReviewOwn)
	case errors.Is(err, postgres.ErrServiceReviewExists):
		response.Error(w, r, errServiceReviewExists)
	case errors.Is(err, postgres.ErrServiceReviewStatus):
		response.Error(w, r, errServiceReviewStatus)
	case errors.Is(err, postgres.ErrServiceReviewRevision):
		response.Error(w, r, errServiceReviewRevision)
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.serverError(w, r, "service review request failed", err, "path", r.URL.Path)
	}
}

func serviceReviewsPage(r *http.Request) (limit, offset int) {
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = serviceReviewsDefaultLimit
	}
	offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))
	return min(limit, serviceReviewsMaxLimit), max(offset, 0)
}

// serviceReviewsProvider читає необовʼязковий provider_id; 0 — усі бізнеси.
func serviceReviewsProvider(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.URL.Query().Get("provider_id")
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return 0, false
	}
	return id, true
}

// ListServiceReviews — GET /services/reviews: опубліковані відгуки про видимі бізнеси, від нових до старих.
func (h *Handlers) ListServiceReviews(w http.ResponseWriter, r *http.Request) {
	providerID, ok := serviceReviewsProvider(w, r)
	if !ok {
		return
	}
	limit, offset := serviceReviewsPage(r)
	items, total, err := h.ServiceReviews.ListPublished(r.Context(), providerID, limit, offset)
	if err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	for i := range items {
		items[i].AuthorName, items[i].Initials = identity.AuthorName(items[i].AuthorFirstName, items[i].AuthorLastName)
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// ListOwnServiceReviews — GET /account/services/reviews: власні відгуки зі статусом і причиною відхилення.
func (h *Handlers) ListOwnServiceReviews(w http.ResponseWriter, r *http.Request) {
	providerID, ok := serviceReviewsProvider(w, r)
	if !ok {
		return
	}
	limit, offset := serviceReviewsPage(r)
	items, total, err := h.ServiceReviews.ListOwn(r.Context(), middleware.UserIDFromContext(r.Context()), providerID, limit, offset)
	if err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// CreatePlatformReview — POST /platform-reviews: відгук про бізнес або послугу; публікує його лише модератор.
// Відгук про перевезення можливий лише за бронюванням: SaveTransportBookingReview.
func (h *Handlers) CreatePlatformReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	var req struct {
		TargetType string `json:"target_type"`
		TargetID   int64  `json:"target_id"`
		Rating     int    `json:"rating"`
		Body       string `json:"body"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if req.TargetType != domain.ReviewTargetOffering && req.TargetType != domain.ReviewTargetProvider {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	var errs []tour.FieldError
	if req.Rating < 1 || req.Rating > 5 {
		errs = append(errs, tour.FieldError{Field: "rating", Message: "Поставте оцінку від 1 до 5"})
	}
	body := sanitize.Text(strings.ReplaceAll(req.Body, "\x00", ""))
	if n := utf8.RuneCountInString(body); n < serviceReviewBodyMin || n > serviceReviewBodyMax {
		errs = append(errs, tour.FieldError{Field: "body", Message: "Напишіть відгук: від 10 до 2000 символів"})
	}
	if len(errs) > 0 {
		response.Error(w, r, fieldErrorsResponse(errs))
		return
	}
	id, created, err := h.ServiceReviews.Save(r.Context(), userID, req.TargetType, req.TargetID, req.Rating, body)
	if err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	code := http.StatusOK
	if created {
		code = http.StatusCreated
	}
	response.JSON(w, r, code, map[string]any{"id": id, "status": domain.PlatformReviewPending})
}

func (h *Handlers) ModListServiceReviews(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !domain.ValidPlatformReviewStatus(status) {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	limit, offset := serviceReviewsPage(r)
	items, total, err := h.ServiceReviews.ListForModeration(r.Context(), status, limit, offset)
	if err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

func (h *Handlers) ModPublishServiceReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision int `json:"revision"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Revision <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	h.moderateServiceReview(w, r, "PUBLISHED", "", func(id int64) error {
		return h.ServiceReviews.Publish(r.Context(), id, req.Revision)
	})
}

// ModRejectServiceReview відхиляє відгук із черги або знімає опублікований.
func (h *Handlers) ModRejectServiceReview(w http.ResponseWriter, r *http.Request) {
	if reason, ok := readRefusal(w, r); ok {
		h.moderateServiceReview(w, r, "REJECTED", reason, func(id int64) error {
			return h.ServiceReviews.Reject(r.Context(), id, reason)
		})
	}
}

func (h *Handlers) moderateServiceReview(w http.ResponseWriter, r *http.Request, event, reason string, act func(id int64) error) {
	ctx, id := r.Context(), urlID(r)
	if err := act(id); err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	rv, err := h.ServiceReviews.GetForModeration(ctx, id)
	if err != nil {
		h.serviceReviewError(w, r, err)
		return
	}
	actor := middleware.UserIDFromContext(ctx)
	audit, _ := json.Marshal(map[string]any{"status": rv.Status, "revision": rv.Revision, "reason": reason})
	if err := h.Audit.Log(ctx, &actor, "SERVICE_REVIEW_"+event, "service_review", &id, "", string(audit), middleware.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent()); err != nil {
		h.Log.Error("service review audit failed", "review_id", id, "error", err)
	}
	response.JSON(w, r, 200, rv)
}
