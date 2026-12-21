package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// Заявки на тур: привʼязані до конкретного тура і заїзду, відкривають діалог
// туриста з організатором (за зразком CRM гідів), доступні в кабінеті організатора.

type createTourInquiryReq struct {
	TourID      int64  `json:"tour_id"`
	DepartureID int64  `json:"departure_id"`
	PartySize   int    `json:"party_size"`
	Phone       string `json:"phone"`
	Telegram    string `json:"telegram"`
	Notes       string `json:"notes"`
	ChatOnly    bool   `json:"chat_only"`
}

// GetMyTourChat повертає вже відкритий чат поточного користувача по туру без створення нової заявки.
func (h *Handlers) GetMyTourChat(w http.ResponseWriter, r *http.Request) {
	tourID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || tourID <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	in, err := h.Tours.FindOpenInquiryByTour(r.Context(), uid, tourID)
	if err != nil {
		h.tourErr(w, r, "get my tour chat", err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"inquiry": in})
}

func (h *Handlers) CreateTourInquiry(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserIDFromContext(r.Context())
	var req createTourInquiryReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	t, err := h.Tours.GetTour(r.Context(), req.TourID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if t == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if public, _ := h.Tours.IsPublic(r.Context(), t.ID); !public {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Тур зараз недоступний для заявок", 400))
		return
	}
	if t.OrganizerUserID == uid {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Не можна створити заявку на власний тур", 400))
		return
	}
	if req.ChatOnly {
		if existing, err := h.Tours.FindOpenInquiryByTour(r.Context(), uid, t.ID); err == nil && existing != nil {
			response.JSON(w, r, 200, existing)
			return
		}
	}
	d, err := h.Tours.GetDeparture(r.Context(), req.DepartureID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	today := tour.Today(timeNow())
	if req.ChatOnly && (d == nil || d.TourID != t.ID) {
		deps, derr := h.Tours.PublicDepartures(r.Context(), t.ID)
		if derr != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
		if len(deps) == 0 {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "У тура поки немає дат заїзду", 400))
			return
		}
		d = &deps[0]
	}
	if d == nil || d.TourID != t.ID || d.Status != tour.DepartureApproved || d.StartDate.Before(today.Time) {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Оберіть дату заїзду зі списку", 400))
		return
	}
	if req.PartySize <= 0 {
		req.PartySize = 1
	}
	if req.PartySize > tour.MaxPartySize {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Учасників — максимум 100 в одній заявці", 400))
		return
	}
	if !req.ChatOnly && d.SeatsAvailable <= 0 {
		response.Error(w, r, apperrors.New("DEPARTURE_FULL", "На цей заїзд місць немає. Оберіть іншу дату або напишіть організатору напряму", 409))
		return
	}
	if !req.ChatOnly && req.PartySize > d.SeatsAvailable {
		response.Error(w, r, apperrors.New("NOT_ENOUGH_SEATS", "На цей заїзд залишилося місць: "+strconv.Itoa(d.SeatsAvailable), 409))
		return
	}
	phone := clip(sanitize.Text(req.Phone), 64)
	telegram := clip(sanitize.Text(req.Telegram), 100)
	if !req.ChatOnly && phone == "" && telegram == "" {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть телефон або Telegram для звʼязку", 400))
		return
	}
	notes := strings.TrimSpace(sanitize.Text(req.Notes))
	if req.ChatOnly && notes == "" {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Введіть текст повідомлення", 400))
		return
	}
	if utf8.RuneCountInString(notes) > 2000 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Побажання — максимум 2000 символів", 400))
		return
	}
	if existing, err := h.Tours.FindOpenInquiry(r.Context(), uid, d.ID); err == nil && existing != nil {
		response.JSON(w, r, 200, existing)
		return
	}
	in := &tour.Inquiry{
		TourID: t.ID, DepartureID: d.ID, OrganizerID: t.OrganizerID, TouristUserID: uid,
		PartySize: req.PartySize, Phone: phone, Telegram: telegram, Notes: notes,
	}
	if err := h.Tours.CreateInquiry(r.Context(), in); err != nil {
		h.tourErr(w, r, "create tour inquiry", err)
		return
	}
	sys := &tour.Message{InquiryID: in.ID, AuthorRole: tour.RoleSystem, Kind: "system",
		Body: "Заявку на заїзд " + d.StartDate.Format("02.01.2006") + "–" + d.EndDate.Format("02.01.2006") +
			" створено. Це чат мандрівника й організатора; місця резервуються після підтвердження організатором."}
	_ = h.Tours.InsertMessage(r.Context(), sys)
	lastID := sys.ID
	if notes != "" {
		uidCopy := uid
		msg := &tour.Message{InquiryID: in.ID, AuthorUserID: &uidCopy, AuthorRole: tour.RoleTourist, Kind: "text", Body: notes}
		if h.Tours.InsertMessage(r.Context(), msg) == nil {
			lastID = msg.ID
		}
	}
	_ = h.Tours.MarkRead(r.Context(), in.ID, uid, lastID)
	payload, _ := json.Marshal(map[string]any{"tour_inquiry_id": in.ID, "tour_id": t.ID, "tour_title": t.Title})
	_ = h.CreateNotification(r.Context(), t.OrganizerUserID, "TOUR_INQUIRY_NEW", string(payload))
	out, _ := h.Tours.GetInquiry(r.Context(), in.ID, uid)
	h.emailTourInquiryCreated(out)
	response.JSON(w, r, 201, out)
}

func (h *Handlers) tourInquiryRole(r *http.Request, in *tour.Inquiry) string {
	uid := middleware.UserIDFromContext(r.Context())
	switch {
	case uid == 0 || in == nil:
		return ""
	case uid == in.TouristUserID:
		return tour.RoleTourist
	case uid == in.OrganizerUserID:
		return tour.RoleOrganizer
	case hasAnyRole(middleware.RolesFromContext(r.Context()), domain.RoleAdmin, domain.RoleModerator):
		return tour.RoleAdmin
	}
	return ""
}

func (h *Handlers) loadTourInquiry(w http.ResponseWriter, r *http.Request) (*tour.Inquiry, string, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return nil, "", false
	}
	in, err := h.Tours.GetInquiry(r.Context(), id, middleware.UserIDFromContext(r.Context()))
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return nil, "", false
	}
	if in == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return nil, "", false
	}
	role := h.tourInquiryRole(r, in)
	if role == "" {
		response.Error(w, r, apperrors.ErrForbidden)
		return nil, "", false
	}
	return in, role, true
}

func tourInquiryPeer(in *tour.Inquiry, role string) int64 {
	switch role {
	case tour.RoleTourist:
		return in.OrganizerUserID
	case tour.RoleOrganizer:
		return in.TouristUserID
	}
	return 0
}

func (h *Handlers) withPeerRead(r *http.Request, in *tour.Inquiry, role string) {
	if peer := tourInquiryPeer(in, role); peer > 0 {
		in.PeerLastReadID, _ = h.Tours.PeerLastRead(r.Context(), in.ID, peer)
	}
}

func (h *Handlers) ListMyTourInquiries(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserIDFromContext(r.Context())
	items, err := h.Tours.ListInquiries(r.Context(), uid, 0, 0, r.URL.Query().Get("status"), uid)
	if err != nil {
		h.tourErr(w, r, "list my tour inquiries", err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

func (h *Handlers) ListOrganizerInquiries(w http.ResponseWriter, r *http.Request) {
	o, ok := h.currentOrganizer(w, r)
	if !ok {
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	depID, _ := strconv.ParseInt(r.URL.Query().Get("departure_id"), 10, 64)
	items, err := h.Tours.ListInquiries(r.Context(), 0, o.ID, depID, r.URL.Query().Get("status"), uid)
	if err != nil {
		h.tourErr(w, r, "list organizer inquiries", err)
		return
	}
	counts, _ := h.Tours.CountInquiryBuckets(r.Context(), o.ID)
	response.JSON(w, r, 200, map[string]any{"items": items, "counts": counts})
}

func (h *Handlers) GetTourInquiry(w http.ResponseWriter, r *http.Request) {
	in, role, ok := h.loadTourInquiry(w, r)
	if !ok {
		return
	}
	h.withPeerRead(r, in, role)
	response.JSON(w, r, 200, map[string]any{"inquiry": in, "role": role})
}

func tourInquiryStatusText(status, reason string) string {
	switch status {
	case tour.InquiryDiscussing:
		return "Заявку взято в роботу."
	case tour.InquiryPending:
		return "Організатор очікує підтвердження від мандрівника (наприклад, передоплати)."
	case tour.InquiryBooked:
		return "Участь підтверджено. Місця зарезервовано."
	case tour.InquiryDone:
		return "Поїздку завершено."
	case tour.InquiryCancelled:
		if reason != "" {
			return "Заявку скасовано. Причина: " + reason
		}
		return "Заявку скасовано."
	case tour.InquiryNew:
		return "Заявку повернуто в нові."
	}
	return "Статус заявки змінено."
}

// PatchTourInquiry — зміна статусу (з автоматичним обліком місць) і кількості учасників.
func (h *Handlers) PatchTourInquiry(w http.ResponseWriter, r *http.Request) {
	in, role, ok := h.loadTourInquiry(w, r)
	if !ok {
		return
	}
	var req struct {
		Status       *string `json:"status"`
		CancelReason string  `json:"cancel_reason"`
		PartySize    *int    `json:"party_size"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	if req.PartySize != nil && *req.PartySize != in.PartySize {
		if role == tour.RoleTourist && in.Status != tour.InquiryNew && in.Status != tour.InquiryDiscussing {
			response.Error(w, r, apperrors.New("FORBIDDEN", "Кількість учасників можна змінити до підтвердження. Напишіть організатору в чаті", 403))
			return
		}
		if *req.PartySize < 1 || *req.PartySize > tour.MaxPartySize {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Учасників — від 1 до 100", 400))
			return
		}
		if err := h.Tours.SetPartySize(r.Context(), in.ID, *req.PartySize); err != nil {
			h.tourErr(w, r, "set party size", err)
			return
		}
		_ = h.Tours.InsertMessage(r.Context(), &tour.Message{InquiryID: in.ID, AuthorRole: tour.RoleSystem, Kind: "system",
			Body: "Кількість учасників змінено: " + strconv.Itoa(*req.PartySize) + "."})
	}
	if req.Status != nil {
		next := strings.TrimSpace(*req.Status)
		reason := clip(sanitize.Text(req.CancelReason), 500)
		if next == tour.InquiryCancelled && next != in.Status && utf8.RuneCountInString(reason) < 3 {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть причину скасування", 400))
			return
		}
		res, err := h.Tours.TransitionInquiry(r.Context(), in.ID, uid, role, next, reason)
		if err != nil {
			h.tourErr(w, r, "transition tour inquiry", err)
			return
		}
		if res.From != res.To {
			_ = h.Tours.InsertMessage(r.Context(), &tour.Message{InquiryID: in.ID, AuthorRole: tour.RoleSystem, Kind: "system",
				Body: tourInquiryStatusText(next, reason)})
			payload, _ := json.Marshal(map[string]any{"tour_inquiry_id": in.ID, "status": next, "tour_title": in.TourTitle})
			h.notifyTourInquiryPeers(r, in, role, "TOUR_INQUIRY_UPDATE", string(payload))
			if next == tour.InquiryBooked {
				h.emailTourInquiryConfirmed(in)
			}
		}
	}
	out, _ := h.Tours.GetInquiry(r.Context(), in.ID, uid)
	h.withPeerRead(r, out, role)
	response.JSON(w, r, 200, map[string]any{"inquiry": out, "role": role})
}

func (h *Handlers) notifyTourInquiryPeers(r *http.Request, in *tour.Inquiry, actor, ntype, payload string) {
	if actor != tour.RoleTourist {
		_ = h.CreateNotification(r.Context(), in.TouristUserID, ntype, payload)
	}
	if actor != tour.RoleOrganizer && in.OrganizerUserID > 0 {
		_ = h.CreateNotification(r.Context(), in.OrganizerUserID, ntype, payload)
	}
}

func (h *Handlers) ListTourInquiryMessages(w http.ResponseWriter, r *http.Request) {
	in, role, ok := h.loadTourInquiry(w, r)
	if !ok {
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	items, err := h.Tours.ListMessages(r.Context(), in.ID, after)
	if err != nil {
		h.tourErr(w, r, "list tour messages", err)
		return
	}
	h.withPeerRead(r, in, role)
	response.JSON(w, r, 200, map[string]any{"items": items, "peer_last_read_id": in.PeerLastReadID})
}

func (h *Handlers) PostTourInquiryMessage(w http.ResponseWriter, r *http.Request) {
	in, role, ok := h.loadTourInquiry(w, r)
	if !ok {
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	body := strings.TrimSpace(sanitize.Text(req.Body))
	if body == "" || utf8.RuneCountInString(body) > 4000 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Повідомлення — від 1 до 4000 символів", 400))
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	m := &tour.Message{InquiryID: in.ID, AuthorUserID: &uid, AuthorRole: role, Kind: "text", Body: body}
	if err := h.Tours.InsertMessage(r.Context(), m); err != nil {
		h.tourErr(w, r, "post tour message", err)
		return
	}
	_ = h.Tours.MarkRead(r.Context(), in.ID, uid, m.ID)
	if role == tour.RoleOrganizer {
		_ = h.Tours.TouchFirstReply(r.Context(), in.ID)
	}
	preview := body
	if rr := []rune(preview); len(rr) > 120 {
		preview = string(rr[:120]) + "…"
	}
	payload, _ := json.Marshal(map[string]any{"tour_inquiry_id": in.ID, "tour_title": in.TourTitle, "text_preview": preview})
	h.notifyTourInquiryPeers(r, in, role, "TOUR_INQUIRY_MESSAGE", string(payload))
	response.JSON(w, r, 201, m)
}

func (h *Handlers) MarkTourInquiryRead(w http.ResponseWriter, r *http.Request) {
	in, _, ok := h.loadTourInquiry(w, r)
	if !ok {
		return
	}
	var req struct {
		LastID int64 `json:"last_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.LastID > 0 {
		_ = h.Tours.MarkRead(r.Context(), in.ID, middleware.UserIDFromContext(r.Context()), req.LastID)
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}
