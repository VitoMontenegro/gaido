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
	transportReviewsDefaultLimit = 20
	transportReviewsMaxLimit     = 100
	transportReviewBodyMin       = 10
	transportReviewBodyMax       = 2000
)

var (
	errTransportReviewOwn      = apperrors.New("OWN_TARGET", "Не можна залишити відгук про себе.", 403)
	errTransportReviewNotReady = apperrors.New("TRIP_NOT_FINISHED", "Відгук можна залишити після підтвердженої поїздки.", 409)
	errTransportReviewExists   = apperrors.New("TRANSPORT_REVIEW_EXISTS", "Ви вже залишили відгук про цього перевізника.", 409)
	errTransportReviewStatus   = apperrors.New("REVIEW_STATUS", "Статус відгуку вже змінився. Оновіть список.", 409)
	errTransportReviewRevision = apperrors.New("REVISION_CONFLICT", "Автор змінив відгук. Перегляньте нову версію.", 409)
)

func transportReviewsPage(r *http.Request) (limit, offset int) {
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = transportReviewsDefaultLimit
	}
	offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))
	return min(limit, transportReviewsMaxLimit), max(offset, 0)
}

func (h *Handlers) transportReviewError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, postgres.ErrTransportReviewOwn):
		response.Error(w, r, errTransportReviewOwn)
	case errors.Is(err, postgres.ErrTransportReviewNotReady):
		response.Error(w, r, errTransportReviewNotReady)
	case errors.Is(err, postgres.ErrTransportReviewExists):
		response.Error(w, r, errTransportReviewExists)
	case errors.Is(err, postgres.ErrTransportReviewStatus):
		response.Error(w, r, errTransportReviewStatus)
	case errors.Is(err, postgres.ErrTransportReviewRevision):
		response.Error(w, r, errTransportReviewRevision)
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.serverError(w, r, "transport review request failed", err, "path", r.URL.Path)
	}
}

// ListTransportReviews віддає опубліковані відгуки про перевізників, від нових до старих.
// Параметр provider_id залишає відгуки лише про одного перевізника.
func (h *Handlers) ListTransportReviews(w http.ResponseWriter, r *http.Request) {
	var providerID int64
	if raw := r.URL.Query().Get("provider_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.Error(w, r, apperrors.ErrValidation)
			return
		}
		providerID = id
	}
	limit, offset := transportReviewsPage(r)
	items, total, err := h.Carriers.ListTransportReviews(r.Context(), providerID, limit, offset)
	if err != nil {
		h.Log.Error("transport reviews failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	for i := range items {
		items[i].AuthorName, items[i].Initials = identity.AuthorName(items[i].AuthorFirstName, items[i].AuthorLastName)
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// SaveTransportBookingReview — відгук пасажира за власним бронюванням; публікує його лише модератор.
func (h *Handlers) SaveTransportBookingReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Rating int    `json:"rating"`
		Body   string `json:"body"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "rating", Message: "Поставте оцінку від 1 до 5"}}))
		return
	}
	body := sanitize.Text(strings.ReplaceAll(req.Body, "\x00", ""))
	if n := utf8.RuneCountInString(body); n < transportReviewBodyMin || n > transportReviewBodyMax {
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "body", Message: "Напишіть відгук: від 10 до 2000 символів"}}))
		return
	}
	rv, err := h.TransportReviews.Save(r.Context(), userID, urlID(r), req.Rating, body)
	if err != nil {
		h.transportReviewError(w, r, err)
		return
	}
	response.JSON(w, r, 200, rv)
}

func (h *Handlers) ModListTransportReviews(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !domain.ValidPlatformReviewStatus(status) {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	limit, offset := transportReviewsPage(r)
	items, total, err := h.TransportReviews.ListForModeration(r.Context(), status, limit, offset)
	if err != nil {
		h.transportReviewError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

func (h *Handlers) ModPublishTransportReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision int `json:"revision"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Revision <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	h.moderateTransportReview(w, r, "PUBLISHED", "", func(id int64) error {
		return h.TransportReviews.Publish(r.Context(), id, req.Revision)
	})
}

// ModRejectTransportReview відхиляє відгук із черги або знімає опублікований.
func (h *Handlers) ModRejectTransportReview(w http.ResponseWriter, r *http.Request) {
	if reason, ok := readRefusal(w, r); ok {
		h.moderateTransportReview(w, r, "REJECTED", reason, func(id int64) error {
			return h.TransportReviews.Reject(r.Context(), id, reason)
		})
	}
}

func (h *Handlers) moderateTransportReview(w http.ResponseWriter, r *http.Request, event, reason string, act func(id int64) error) {
	ctx, id := r.Context(), urlID(r)
	if err := act(id); err != nil {
		h.transportReviewError(w, r, err)
		return
	}
	rv, err := h.TransportReviews.GetForModeration(ctx, id)
	if err != nil {
		h.transportReviewError(w, r, err)
		return
	}
	actor := middleware.UserIDFromContext(ctx)
	audit, _ := json.Marshal(map[string]any{"status": rv.Status, "revision": rv.Revision, "reason": reason})
	if err := h.Audit.Log(ctx, &actor, "TRANSPORT_REVIEW_"+event, "transport_review", &id, "", string(audit), middleware.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent()); err != nil {
		h.Log.Error("transport review audit failed", "review_id", id, "error", err)
	}
	response.JSON(w, r, 200, rv)
}
