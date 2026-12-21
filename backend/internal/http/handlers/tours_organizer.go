package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

var timeNow = time.Now

var tourSanitizers = tour.Sanitizers{Text: sanitize.Text, HTML: sanitize.HTML}

var (
	errOrganizerRequired = apperrors.New("ORGANIZER_PROFILE_REQUIRED", "Спочатку заповніть профіль організатора", 403)
	errTourLocked        = apperrors.New("TOUR_UNDER_REVIEW", "Тур на погодженні. Щоб внести зміни, відкличте його з погодження", 409)
	errTourNoDepartures  = apperrors.New("TOUR_NO_DEPARTURES", "Додайте хоча б один майбутній заїзд", 422)
	errTourNothing       = apperrors.New("TOUR_NOTHING_TO_SUBMIT", "Немає змін або нових дат для погодження", 409)
	errTourAlreadyQueued = apperrors.New("TOUR_ALREADY_PENDING", "Тур уже на погодженні", 409)
	errTourNotReviewable = apperrors.New("TOUR_NOT_REVIEWABLE", "Для цього тура немає що погоджувати", 409)
	errNotEnoughSeats    = apperrors.New("NOT_ENOUGH_SEATS", "Недостатньо вільних місць на цьому заїзді. Змініть кількість учасників або вручну скоригуйте місця", 409)
	errSeatsRange        = apperrors.New("VALIDATION_ERROR", "Некоректна кількість місць", 400)
	errDepartureInUse    = apperrors.New("DEPARTURE_IN_USE", "На цей заїзд є відкриті заявки. Спершу завершіть або скасуйте їх", 409)
	errDepartureFixed    = apperrors.New("DEPARTURE_APPROVED", "Дати погодженого заїзду не змінюються. Скасуйте його й додайте новий", 409)
	errDepartureExists   = apperrors.New("DEPARTURE_EXISTS", "Заїзд із такою датою початку вже є", 409)
	errTourHasBookings   = apperrors.New("TOUR_HAS_BOOKINGS", "У тура є підтверджені заявки — його не можна видалити. Зніміть тур з публікації", 409)
	errPartyLocked       = apperrors.New("PARTY_LOCKED", "Кількість учасників підтвердженої заявки не змінюється. Спершу поверніть заявку в роботу", 409)
)

// mapTourErr перетворює помилки пакета tour на відповіді API.
func mapTourErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, tour.ErrNotFound):
		return apperrors.ErrNotFound
	case errors.Is(err, tour.ErrLocked):
		return errTourLocked
	case errors.Is(err, tour.ErrNoDepartures):
		return errTourNoDepartures
	case errors.Is(err, tour.ErrNothingToSubmit):
		return errTourNothing
	case errors.Is(err, tour.ErrAlreadyPending):
		return errTourAlreadyQueued
	case errors.Is(err, tour.ErrNotReviewable):
		return errTourNotReviewable
	case errors.Is(err, tour.ErrNotEnoughSeats):
		return errNotEnoughSeats
	case errors.Is(err, tour.ErrSeatsRange):
		return errSeatsRange
	case errors.Is(err, tour.ErrDepartureInUse):
		return errDepartureInUse
	case errors.Is(err, tour.ErrDepartureImmutable):
		return errDepartureFixed
	case errors.Is(err, tour.ErrDepartureExists):
		return errDepartureExists
	case errors.Is(err, tour.ErrTourHasBookings):
		return errTourHasBookings
	case errors.Is(err, tour.ErrBadTransition):
		return apperrors.New("FORBIDDEN", "Такий перехід статусу недоступний", 403)
	case errors.Is(err, tour.ErrPartyLocked):
		return errPartyLocked
	}
	return apperrors.ErrInternal
}

func (h *Handlers) tourErr(w http.ResponseWriter, r *http.Request, op string, err error) {
	mapped := mapTourErr(err)
	if mapped == apperrors.ErrInternal {
		h.Log.Error("tours", "op", op, "err", err)
	}
	response.Error(w, r, mapped)
}

func fieldErrorsResponse(errs []tour.FieldError) error {
	return apperrors.New("VALIDATION_ERROR", errs[0].Message, 400).WithDetails(map[string]any{"fields": errs})
}

// submitRequirementsResponse — картка не готова до погодження/публікації (422 зі списком пунктів).
func submitRequirementsResponse(errs []tour.FieldError) error {
	return apperrors.New("TOUR_REQUIREMENTS", "Щоб надіслати тур на погодження, заповніть обовʼязкові пункти картки", 422).
		WithDetails(map[string]any{"fields": errs})
}

// currentOrganizer — профіль організатора поточного користувача або 403.
func (h *Handlers) currentOrganizer(w http.ResponseWriter, r *http.Request) (*tour.Organizer, bool) {
	o, err := h.Tours.GetOrganizerByUserID(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return nil, false
	}
	if o == nil {
		response.Error(w, r, errOrganizerRequired)
		return nil, false
	}
	if o.Status == tour.OrganizerBlocked {
		response.Error(w, r, apperrors.New("FORBIDDEN", "Кабінет організатора заблоковано. Звʼяжіться з адміністрацією", 403))
		return nil, false
	}
	return o, true
}

// ownTour — тур поточного організатора за {id}.
func (h *Handlers) ownTour(w http.ResponseWriter, r *http.Request) (*tour.Organizer, *tour.Tour, bool) {
	o, ok := h.currentOrganizer(w, r)
	if !ok {
		return nil, nil, false
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return nil, nil, false
	}
	t, err := h.Tours.GetTour(r.Context(), id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return nil, nil, false
	}
	if t == nil || t.OrganizerID != o.ID {
		response.Error(w, r, apperrors.ErrNotFound)
		return nil, nil, false
	}
	return o, t, true
}

// =========================== Профіль організатора ===========================

type organizerReq struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	About    string `json:"about"`
	LogoURL  string `json:"logo_url"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Telegram string `json:"telegram"`
	Viber    string `json:"viber"`
	Whatsapp string `json:"whatsapp"`
	Website  string `json:"website"`
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n])
	}
	return s
}

// GetOrganizerAccount — профіль організатора; для гіда — підказка з профілю гіда.
func (h *Handlers) GetOrganizerAccount(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserIDFromContext(r.Context())
	o, err := h.Tours.GetOrganizerByUserID(r.Context(), uid)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := map[string]any{"organizer": o}
	if g, _ := h.Guides.GetByUserID(r.Context(), uid); g != nil {
		out["guide"] = map[string]any{
			"id": g.ID, "display_name": g.DisplayName, "about": g.About, "avatar_url": g.AvatarURL,
			"phone": g.Phone, "email": g.Email, "telegram": g.Telegram, "viber": g.Viber, "whatsapp": g.Whatsapp,
			"website_slug": g.WebsiteSlug,
		}
	}
	if o != nil {
		counts, _ := h.Tours.CountInquiryBuckets(r.Context(), o.ID)
		out["inquiry_counts"] = counts
		unread, _ := h.Tours.UnreadForUser(r.Context(), uid)
		out["unread"] = unread
	}
	response.JSON(w, r, 200, out)
}

func (h *Handlers) SaveOrganizerProfile(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserIDFromContext(r.Context())
	var req organizerReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	o := &tour.Organizer{
		UserID:   uid,
		Kind:     strings.TrimSpace(req.Kind),
		Name:     clip(sanitize.Text(req.Name), 200),
		About:    clip(sanitize.Text(req.About), 3000),
		LogoURL:  clip(req.LogoURL, 500),
		Phone:    clip(sanitize.Text(req.Phone), 64),
		Email:    strings.ToLower(clip(req.Email, 255)),
		Telegram: clip(sanitize.Text(req.Telegram), 255),
		Viber:    clip(sanitize.Text(req.Viber), 64),
		Whatsapp: clip(sanitize.Text(req.Whatsapp), 64),
		Website:  clip(req.Website, 500),
	}
	var errs []tour.FieldError
	if o.Kind != tour.OrganizerOrganization && o.Kind != tour.OrganizerIndividual {
		errs = append(errs, tour.FieldError{Field: "kind", Message: "Оберіть: організація чи приватна особа"})
	}
	if utf8.RuneCountInString(o.Name) < 2 {
		errs = append(errs, tour.FieldError{Field: "name", Message: "Вкажіть імʼя або назву організації"})
	}
	if o.Email != "" && !emailRe.MatchString(o.Email) {
		errs = append(errs, tour.FieldError{Field: "email", Message: "Некоректний e-mail"})
	}
	if o.Website != "" && !strings.HasPrefix(o.Website, "http://") && !strings.HasPrefix(o.Website, "https://") {
		o.Website = "https://" + o.Website
	}
	if !o.HasContact() {
		errs = append(errs, tour.FieldError{Field: "phone", Message: "Вкажіть хоча б один контакт для звʼязку з мандрівниками"})
	}
	if len(errs) > 0 {
		response.Error(w, r, fieldErrorsResponse(errs))
		return
	}
	if g, _ := h.Guides.GetByUserID(r.Context(), uid); g != nil {
		gid := g.ID
		o.GuideID = &gid
	}
	if err := h.Tours.UpsertOrganizer(r.Context(), o); err != nil {
		h.tourErr(w, r, "upsert organizer", err)
		return
	}
	saved, _ := h.Tours.GetOrganizerByUserID(r.Context(), uid)
	response.JSON(w, r, 200, map[string]any{"organizer": saved})
}

// UploadOrganizerMedia — завантаження фото для організатора без ролі гіда (/media вимагає RBAC-ролі).
func (h *Handlers) UploadOrganizerMedia(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.currentOrganizer(w, r); !ok {
		return
	}
	h.UploadMedia(w, r)
}

// ================================== Тури ==================================

// ownerTourDTO — тур для кабінету: робоча версія полів + стан погодження.
func ownerTourDTO(t *tour.Tour, f tour.Fields, cats []tour.Category) map[string]any {
	out := map[string]any{
		"id":                      t.ID,
		"slug":                    t.Slug,
		"status":                  t.Status,
		"state":                   tour.OwnerState(t.Status, t.UpcomingCount),
		"changes_status":          t.ChangesStatus,
		"has_unpublished_changes": t.HasUnpublished,
		"review_note":             t.ReviewNote,
		"submitted_at":            t.SubmittedAt,
		"published_at":            t.PublishedAt,
		"updated_at":              t.UpdatedAt,
		"upcoming_count":          t.UpcomingCount,
		"pending_departures":      t.PendingDepartures,
		"draft_departures":        t.DraftDepartures,
		"country_name":            t.CountryName,
		"start_city_name":         t.StartCityName,
		"fields":                  f,
		"categories":              categoryDTOs(cats),
		"title":                   f.Title,
		"cover_image_url":         f.CoverImageURL,
		"duration_days":           f.DurationDays,
		"price":                   f.Price,
		"currency":                f.Currency,
		// Чинні (погоджені) значення: за ними рахуються місця і дати заїздів опублікованого тура.
		"live_duration_days":    t.DurationDays,
		"live_max_participants": t.MaxParticipants,
	}
	if t.NextDeparture != nil {
		out["next_departure"] = t.NextDeparture
	}
	return out
}

func (h *Handlers) ListOrganizerTours(w http.ResponseWriter, r *http.Request) {
	o, ok := h.currentOrganizer(w, r)
	if !ok {
		return
	}
	items, err := h.Tours.ListByOrganizer(r.Context(), o.ID)
	if err != nil {
		h.tourErr(w, r, "list organizer tours", err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, ownerTourDTO(t, tour.WorkingFields(t), t.Categories))
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

func (h *Handlers) decodeTourFields(w http.ResponseWriter, r *http.Request) (tour.Fields, bool) {
	var f tour.Fields
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	if err := dec.Decode(&f); err != nil {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Некоректні дані форми", 400))
		return f, false
	}
	tour.Normalize(&f, tourSanitizers)
	if f.DurationDays == 0 {
		f.DurationDays = tour.MinDurationDays
	}
	if f.MaxParticipants == 0 {
		f.MaxParticipants = 1
	}
	errs := tour.ValidateSave(f)
	ids := f.CountryIDs
	if len(ids) == 0 && f.CountryID != nil {
		ids = []int64{*f.CountryID}
	}
	for _, id := range ids {
		if ok, err := h.Tours.CountryExists(r.Context(), id); err != nil || !ok {
			errs = append(errs, tour.FieldError{Field: "country_id", Message: "Країну не знайдено"})
			break
		}
	}
	if f.StartCityID != nil {
		if ok, err := h.Tours.CityExists(r.Context(), *f.StartCityID); err != nil || !ok {
			errs = append(errs, tour.FieldError{Field: "start_city_id", Message: "Місто не знайдено"})
		}
	}
	if len(f.CategoryIDs) > 0 {
		active, err := h.Tours.ActiveCategoryIDs(r.Context(), f.CategoryIDs)
		if err != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return f, false
		}
		f.CategoryIDs = active
	}
	if len(errs) > 0 {
		response.Error(w, r, fieldErrorsResponse(errs))
		return f, false
	}
	return f, true
}

func (h *Handlers) CreateOrganizerTour(w http.ResponseWriter, r *http.Request) {
	o, ok := h.currentOrganizer(w, r)
	if !ok {
		return
	}
	f, ok := h.decodeTourFields(w, r)
	if !ok {
		return
	}
	id, err := h.Tours.CreateTour(r.Context(), o.ID, f)
	if err != nil {
		h.tourErr(w, r, "create tour", err)
		return
	}
	h.respondOwnerTour(w, r, id, 201)
}

func (h *Handlers) respondOwnerTour(w http.ResponseWriter, r *http.Request, id int64, status int) {
	t, err := h.Tours.GetTourWithAggregates(r.Context(), id)
	if err != nil || t == nil {
		if err == nil {
			err = tour.ErrNotFound
		}
		h.tourErr(w, r, "get tour", err)
		return
	}
	f := tour.WorkingFields(t)
	cats, _ := h.Tours.CategoriesByIDs(r.Context(), f.CategoryIDs)
	deps, _ := h.Tours.ListDepartures(r.Context(), id)
	out := ownerTourDTO(t, f, cats)
	out["departures"] = deps
	response.JSON(w, r, status, out)
}

func (h *Handlers) GetOrganizerTour(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	h.respondOwnerTour(w, r, t.ID, 200)
}

// UpdateOrganizerTour: чернетку правимо напряму; опублікований тур — у draft_payload
// (відвідувачі бачать попередню версію до погодження); на погодженні — заблоковано.
func (h *Handlers) UpdateOrganizerTour(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if t.Status == tour.StatusPending || t.ChangesStatus == tour.ChangesPending {
		response.Error(w, r, errTourLocked)
		return
	}
	f, ok := h.decodeTourFields(w, r)
	if !ok {
		return
	}
	var err error
	if t.Status == tour.StatusPublished {
		err = h.Tours.SaveDraftPayload(r.Context(), t.ID, f)
	} else {
		err = h.Tours.UpdateLive(r.Context(), t.ID, f)
	}
	if err != nil {
		h.tourErr(w, r, "update tour", err)
		return
	}
	h.respondOwnerTour(w, r, t.ID, 200)
}

func (h *Handlers) DeleteOrganizerTour(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if err := h.Tours.DeleteTour(r.Context(), t.ID); err != nil {
		h.tourErr(w, r, "delete tour", err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "deleted"})
}

// SubmitOrganizerTour — надіслати тур, зміни або нові дати на погодження.
func (h *Handlers) SubmitOrganizerTour(w http.ResponseWriter, r *http.Request) {
	o, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	// Обовʼязкові пункти картки — перевірка робочої версії на сервері.
	f := tour.WorkingFields(t)
	if errs := tour.ValidateForSubmit(f); len(errs) > 0 {
		response.Error(w, r, submitRequirementsResponse(errs))
		return
	}
	if err := h.Tours.Submit(r.Context(), t.ID); err != nil {
		h.tourErr(w, r, "submit tour", err)
		return
	}
	payload, _ := json.Marshal(map[string]any{"tour_id": t.ID, "title": f.Title, "organizer": o.Name})
	h.NotifyAdmins(r.Context(), "TOUR_REVIEW_REQUESTED", string(payload))
	h.emailTourSubmitted(o, t.ID, f.Title)
	h.respondOwnerTour(w, r, t.ID, 200)
}

func (h *Handlers) WithdrawOrganizerTour(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if err := h.Tours.Withdraw(r.Context(), t.ID); err != nil {
		h.tourErr(w, r, "withdraw tour", err)
		return
	}
	h.respondOwnerTour(w, r, t.ID, 200)
}

func (h *Handlers) DiscardOrganizerTourChanges(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if err := h.Tours.DiscardDraftPayload(r.Context(), t.ID); err != nil {
		h.tourErr(w, r, "discard tour changes", err)
		return
	}
	h.respondOwnerTour(w, r, t.ID, 200)
}

func (h *Handlers) UnpublishOrganizerTour(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if err := h.Tours.Unpublish(r.Context(), t.ID, ""); err != nil {
		h.tourErr(w, r, "unpublish tour", err)
		return
	}
	h.respondOwnerTour(w, r, t.ID, 200)
}

// ================================= Заїзди =================================

type departuresReq struct {
	// Окремі дати, додані вручну.
	StartDates []string `json:"start_dates"`
	// Або правило повторення.
	Recurrence *struct {
		StartDate string `json:"start_date"`
		Frequency string `json:"frequency"`
		Interval  int    `json:"interval"`
		Weekdays  []int  `json:"weekdays"`
		Until     string `json:"until"`
	} `json:"recurrence"`
}

// CreateOrganizerDepartures — додати заїзди вручну або повторенням. Нові заїзди
// мають статус «чернетка» і стають видимими лише після погодження.
func (h *Handlers) CreateOrganizerDepartures(w http.ResponseWriter, r *http.Request) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return
	}
	if t.Status == tour.StatusPending {
		response.Error(w, r, errTourLocked)
		return
	}
	var req departuresReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	today := tour.Today(timeNow())
	var starts []tour.Date
	seriesID := ""
	switch {
	case req.Recurrence != nil:
		start, ok1 := tour.ParseDate(req.Recurrence.StartDate)
		until, _ := tour.ParseDate(req.Recurrence.Until)
		if !ok1 {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть дату першого заїзду", 400))
			return
		}
		list, err := tour.GenerateStarts(tour.Recurrence{
			Start: start, Frequency: req.Recurrence.Frequency, Interval: req.Recurrence.Interval,
			Weekdays: req.Recurrence.Weekdays, Until: until,
		}, today)
		if err != nil {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", err.Error(), 400))
			return
		}
		starts = list
		if len(list) > 1 {
			seriesID = uuid.NewString()[:8]
		}
	default:
		if len(req.StartDates) == 0 {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Вкажіть дату заїзду", 400))
			return
		}
		if len(req.StartDates) > tour.MaxDeparturesBatch {
			response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Забагато дат за один раз (максимум 200)", 400))
			return
		}
		for _, s := range req.StartDates {
			d, ok := tour.ParseDate(s)
			if !ok {
				response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Некоректна дата: "+s, 400))
				return
			}
			if err := tour.ValidateDepartureStart(d, today); err != nil {
				response.Error(w, r, apperrors.New("VALIDATION_ERROR", fmt.Sprintf("%s: %s", s, err.Error()), 400))
				return
			}
			starts = append(starts, d)
		}
	}
	f := tour.WorkingFields(t)
	duration := f.DurationDays
	seats := f.MaxParticipants
	if t.Status == tour.StatusPublished {
		// Місткість і тривалість нових заїздів — за чинною (погодженою) версією.
		duration, seats = t.DurationDays, t.MaxParticipants
	}
	created, skipped, err := h.Tours.CreateDepartures(r.Context(), t.ID, starts, duration, seats, seriesID)
	if err != nil {
		h.tourErr(w, r, "create departures", err)
		return
	}
	deps, _ := h.Tours.ListDepartures(r.Context(), t.ID)
	if created == nil {
		created = []tour.Date{}
	}
	if skipped == nil {
		skipped = []tour.Date{}
	}
	response.JSON(w, r, 201, map[string]any{
		"created":          created,
		"skipped":          skipped,
		"departures":       deps,
		"needs_submission": true,
	})
}

func (h *Handlers) ownDeparture(w http.ResponseWriter, r *http.Request) (*tour.Tour, *tour.Departure, bool) {
	_, t, ok := h.ownTour(w, r)
	if !ok {
		return nil, nil, false
	}
	depID, err := strconv.ParseInt(chi.URLParam(r, "depId"), 10, 64)
	if err != nil || depID <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return nil, nil, false
	}
	d, err := h.Tours.GetDeparture(r.Context(), depID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return nil, nil, false
	}
	if d == nil || d.TourID != t.ID {
		response.Error(w, r, apperrors.ErrNotFound)
		return nil, nil, false
	}
	return t, d, true
}

func (h *Handlers) UpdateOrganizerDeparture(w http.ResponseWriter, r *http.Request) {
	t, d, ok := h.ownDeparture(w, r)
	if !ok {
		return
	}
	var req struct {
		StartDate string `json:"start_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	start, okDate := tour.ParseDate(req.StartDate)
	if !okDate {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Некоректна дата", 400))
		return
	}
	if err := tour.ValidateDepartureStart(start, tour.Today(timeNow())); err != nil {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", err.Error(), 400))
		return
	}
	duration := tour.WorkingFields(t).DurationDays
	if t.Status == tour.StatusPublished {
		duration = t.DurationDays
	}
	if err := h.Tours.MoveDeparture(r.Context(), d.ID, start, duration); err != nil {
		h.tourErr(w, r, "move departure", err)
		return
	}
	deps, _ := h.Tours.ListDepartures(r.Context(), t.ID)
	response.JSON(w, r, 200, map[string]any{"departures": deps})
}

func (h *Handlers) DeleteOrganizerDeparture(w http.ResponseWriter, r *http.Request) {
	t, d, ok := h.ownDeparture(w, r)
	if !ok {
		return
	}
	if err := h.Tours.RemoveDeparture(r.Context(), d.ID); err != nil {
		h.tourErr(w, r, "remove departure", err)
		return
	}
	deps, _ := h.Tours.ListDepartures(r.Context(), t.ID)
	response.JSON(w, r, 200, map[string]any{"departures": deps})
}

// AdjustOrganizerSeats — ручне значення вільних місць, «заповнено» і записи поза сайтом.
func (h *Handlers) AdjustOrganizerSeats(w http.ResponseWriter, r *http.Request) {
	_, d, ok := h.ownDeparture(w, r)
	if !ok {
		return
	}
	var req struct {
		Mode  string `json:"mode"`
		Value int    `json:"value"`
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if d.Status == tour.DepartureCancelled {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Заїзд скасовано", 400))
		return
	}
	updated, err := h.Tours.AdjustSeats(r.Context(), d.ID, middleware.UserIDFromContext(r.Context()), req.Mode, req.Value, sanitize.Text(req.Note))
	if err != nil {
		h.tourErr(w, r, "adjust seats", err)
		return
	}
	response.JSON(w, r, 200, updated)
}

func (h *Handlers) OrganizerSeatLog(w http.ResponseWriter, r *http.Request) {
	_, d, ok := h.ownDeparture(w, r)
	if !ok {
		return
	}
	items, err := h.Tours.SeatLog(r.Context(), d.ID)
	if err != nil {
		h.tourErr(w, r, "seat log", err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// slugForTour — адреса тура: транслітерована назва + id (стабільна і унікальна).
func slugForTour(title string, id int64) string {
	base := guidesvc.ArticleSlug("", title)
	if base == "" || base == "article" {
		base = "tour"
	}
	if len(base) > 120 {
		base = strings.Trim(base[:120], "-")
	}
	return fmt.Sprintf("%s-%d", base, id)
}
