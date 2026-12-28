package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
)

func (h *Handlers) GetTransportNoticeSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.Transport.NoticeSettings(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		h.Log.Error("load transport notification settings failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, s)
}

func (h *Handlers) SaveTransportNoticeSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ModerationEmail   *bool `json:"moderation_email"`
		CancellationEmail *bool `json:"cancellation_email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.ModerationEmail == nil || req.CancellationEmail == nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	s := domain.TransportNoticeSettings{ModerationEmail: *req.ModerationEmail, CancellationEmail: *req.CancellationEmail}
	if err := h.Transport.SaveNoticeSettings(r.Context(), middleware.UserIDFromContext(r.Context()), s); err != nil {
		h.Log.Error("save transport notification settings failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, s)
}

// SendTransportNoticeMails надсилає листи з черги. Поки пошту не налаштовано, вони чекають.
func (h *Handlers) SendTransportNoticeMails(ctx context.Context) (int, error) {
	cfg, err := h.Mail.Load(ctx)
	if err != nil || !mailsvc.Configured(cfg) {
		return 0, err
	}
	due, err := h.Transport.ClaimNoticeMails(ctx, 50)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, m := range due {
		if err := h.sendTransportNoticeMail(ctx, m); err != nil {
			h.Log.Warn("transport notice mail failed", "error", err, "notification_id", m.NotificationID)
			continue
		}
		if err := h.Transport.MarkNoticeMailSent(ctx, m.NotificationID); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

func (h *Handlers) sendTransportNoticeMail(ctx context.Context, m domain.TransportNoticeMail) error {
	var n domain.TransportNotice
	if err := json.Unmarshal(m.Payload, &n); err != nil {
		return err
	}
	u, err := h.Users.GetByID(ctx, m.UserID)
	if err != nil {
		return err
	}
	if u == nil || strings.TrimSpace(u.Email) == "" {
		return nil
	}
	letter := mailsvc.TransportLetter(h.Cfg.PublicBaseURL, u.FirstName, m.Type, n)
	return h.Mail.SendHTML(ctx, u.Email, letter.Subject, letter.Text, letter.HTML)
}
