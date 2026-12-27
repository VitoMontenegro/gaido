package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

var (
	errComplaintExists = apperrors.New("COMPLAINT_EXISTS", "Ви вже поскаржилися. Модератор розгляне скаргу.", 409)
	errComplaintOwn    = apperrors.New("OWN_TARGET", "Не можна поскаржитися на власну публікацію.", 403)
)

// CreateComplaint — POST /complaints: скарга на оголошення, вакансію або бізнес, які бачать усі.
func (h *Handlers) CreateComplaint(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	var req struct {
		TargetType string `json:"target_type"`
		TargetID   int64  `json:"target_id"`
		Reason     string `json:"reason"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if !postgres.ValidComplaintTarget(req.TargetType) {
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "target_type", Message: "На це не можна поскаржитися"}}))
		return
	}
	reason := sanitize.Text(strings.ReplaceAll(req.Reason, "\x00", ""))
	if n := utf8.RuneCountInString(reason); n < 3 || n > 1000 {
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "reason", Message: "Опишіть причину: від 3 до 1000 символів"}}))
		return
	}
	id, err := h.Providers.CreateComplaint(r.Context(), userID, req.TargetType, req.TargetID, reason)
	switch {
	case err == nil:
		response.JSON(w, r, http.StatusCreated, map[string]any{"id": id, "status": domain.ComplaintStatusOpen})
	case errors.Is(err, postgres.ErrComplaintDuplicate):
		response.Error(w, r, errComplaintExists)
	case errors.Is(err, postgres.ErrComplaintOwn):
		response.Error(w, r, errComplaintOwn)
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.Log.Error("create complaint failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
	}
}
