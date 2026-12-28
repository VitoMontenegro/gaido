package handlers

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
	"github.com/vitomonte/experts-tourister/internal/service/turnstile"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

var (
	errProviderBlocked      = apperrors.New("PROVIDER_BLOCKED", "Профіль заблоковано. Зверніться до підтримки.", 403)
	errTurnstileFailed      = apperrors.New("TURNSTILE_FAILED", "Не вдалося підтвердити, що ви не робот. Спробуйте ще раз.", 400)
	errTurnstileUnavailable = apperrors.New("TURNSTILE_UNAVAILABLE", "Перевірка тимчасово недоступна. Спробуйте трохи пізніше.", 503)
)

func queryFloat(q url.Values, key string, limit float64) *float64 {
	v, err := strconv.ParseFloat(q.Get(key), 64)
	if err != nil || math.IsNaN(v) || math.Abs(v) > limit {
		return nil
	}
	return &v
}

func businessParamsFromRequest(r *http.Request) postgres.BusinessParams {
	q := r.URL.Query()
	p := postgres.BusinessParams{
		CategorySlug: strings.TrimSpace(q.Get("category")),
		GroupSlug:    strings.TrimSpace(q.Get("group")),
		CountrySlug:  strings.TrimSpace(q.Get("country")),
		CitySlug:     strings.TrimSpace(q.Get("city")),
		Query:        strings.ToValidUTF8(strings.ReplaceAll(q.Get("q"), "\x00", ""), ""),
		VerifiedOnly: q.Get("verified") == "1",
		OnlineOnly:   q.Get("online") == "1",
		WithJobs:     q.Get("jobs") == "1",
		Sort:         q.Get("sort"),
		Lat:          queryFloat(q, "lat", 90),
		Lng:          queryFloat(q, "lng", 180),
	}
	p.CityID, _ = strconv.ParseInt(q.Get("city_id"), 10, 64)
	p.RegionID, _ = strconv.ParseInt(q.Get("region_id"), 10, 64)
	p.RadiusKm, _ = strconv.Atoi(q.Get("radius_km"))
	p.Limit, _ = strconv.Atoi(q.Get("limit"))
	p.Offset, _ = strconv.Atoi(q.Get("offset"))
	return p
}

// ListBusinesses — GET /businesses: каталог, один рядок на бізнес.
func (h *Handlers) ListBusinesses(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.Businesses.ListBusinesses(r.Context(), businessParamsFromRequest(r))
	if err != nil {
		h.serverError(w, r, "list businesses failed", err)
		return
	}
	paymentsOn, _ := h.Settings.GetBool(r.Context(), "guide_placement_payments_enabled", false)
	for i := range items {
		items[i].ContactChannels = []string{}
		if km := items[i].DistanceKm; km != nil {
			*km = math.Round(*km*10) / 10
		}
		// Канали показуємо лише тоді, коли /contacts/reveal справді їх видасть.
		if !paymentsOn || items[i].HasSubscription {
			items[i].ContactChannels = contactChannels(items[i].Contacts.Map())
		}
	}
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// ListBusinessMapPoints — GET /businesses/map-points з тими самими фільтрами.
func (h *Handlers) ListBusinessMapPoints(w http.ResponseWriter, r *http.Request) {
	items, err := h.Businesses.BusinessMapPoints(r.Context(), businessParamsFromRequest(r))
	if err != nil {
		h.serverError(w, r, "business map points failed", err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// addBusinessProfile доповнює відповідь фото, категорією, містом і форматом.
func addBusinessProfile(dto map[string]any, b *domain.BusinessProfile) {
	dto["photos"] = b.Photos
	dto["category"] = b.Category
	dto["city_id"] = b.CityID
	dto["city_name"] = b.CityName
	dto["city_slug"] = b.CitySlug
	dto["formats"] = b.Formats
}

type businessSubmitReq struct {
	Name           string   `json:"name"`
	Category       string   `json:"category"`
	CityID         *int64   `json:"city_id"`
	Description    string   `json:"description"`
	Phone          string   `json:"phone"`
	Email          string   `json:"email"`
	Telegram       string   `json:"telegram"`
	Whatsapp       string   `json:"whatsapp"`
	Viber          string   `json:"viber"`
	Instagram      string   `json:"instagram"`
	Facebook       string   `json:"facebook"`
	Website        string   `json:"website"`
	Formats        []string `json:"formats"`
	Photos         []string `json:"photos"`
	TurnstileToken string   `json:"turnstile_token"`
}

const (
	businessNameMaxLen        = 120
	businessDescriptionMaxLen = 5000
)

var (
	businessPhoneRe = regexp.MustCompile(`^\+?[0-9][0-9\s().-]{4,48}$`)
	businessPhotoRe = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)
	urlSchemeRe     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	hostPortRe      = regexp.MustCompile(`^[A-Za-z0-9.-]+:[0-9]+(/|$)`)
)

// normalizeHTTPURL приймає лише http(s); адресу без схеми доповнює https://.
func normalizeHTTPURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", true
	}
	if !urlSchemeRe.MatchString(raw) || hostPortRe.MatchString(raw) {
		raw = "https://" + strings.TrimPrefix(raw, "//")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		!strings.Contains(strings.Trim(u.Hostname(), "."), ".") || strings.ContainsAny(raw, " \t\r\n<>\"'`\\") {
		return "", false
	}
	return raw, true
}

// normalizeSocial приймає нікнейм або посилання http(s).
func normalizeSocial(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if strings.ContainsAny(raw, ":/") {
		return normalizeHTTPURL(raw)
	}
	return raw, !strings.ContainsAny(raw, "\r\n<>\"`\\")
}

func normalizeMessenger(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || businessPhoneRe.MatchString(raw) {
		return raw, true
	}
	if strings.ContainsAny(raw, ":/") {
		return normalizeHTTPURL(raw)
	}
	return "", false
}

// parseBusinessSubmit перевіряє форму й повертає помилки за полями.
func parseBusinessSubmit(req businessSubmitReq, photoExists func(string) bool) (postgres.BusinessSubmission, []tour.FieldError) {
	in := postgres.BusinessSubmission{
		Name:         strings.Join(strings.Fields(sanitize.Text(req.Name)), " "),
		CategorySlug: strings.TrimSpace(req.Category),
		CityID:       req.CityID,
		Description:  sanitize.Text(req.Description),
		Formats:      []string{},
		Photos:       []string{},
	}
	var errs []tour.FieldError
	add := func(field, message string) { errs = append(errs, tour.FieldError{Field: field, Message: message}) }

	if n := utf8.RuneCountInString(in.Name); n < 2 {
		add("name", "Вкажіть назву")
	} else if n > businessNameMaxLen {
		add("name", "Назва задовга: до 120 символів")
	}
	if in.CategorySlug == "" {
		add("category", "Оберіть категорію")
	}
	if utf8.RuneCountInString(in.Description) > businessDescriptionMaxLen {
		add("description", "Опис задовгий: до 5000 символів")
	}
	for _, f := range req.Formats {
		if f != domain.FormatOnSite && f != domain.FormatMobile && f != domain.FormatOnline {
			add("formats", "Невідомий формат роботи")
			break
		}
		if !slices.Contains(in.Formats, f) {
			in.Formats = append(in.Formats, f)
		}
	}
	if len(in.Formats) == 0 {
		in.Formats = append(in.Formats, domain.FormatOnSite)
	}
	if in.CityID != nil && *in.CityID <= 0 {
		in.CityID = nil
	}
	if in.CityID == nil && !slices.Contains(in.Formats, domain.FormatOnline) {
		add("city_id", "Оберіть місто або позначте, що працюєте онлайн")
	}

	c := &in.Contacts
	contact := func(field, raw string, dst *string, maxLen int, normalize func(string) (string, bool), message string) {
		v, ok := normalize(raw)
		if !ok || utf8.RuneCountInString(v) > maxLen {
			add(field, message)
			return
		}
		*dst = v
	}
	contact("phone", req.Phone, &c.Phone, 50, func(s string) (string, bool) {
		s = strings.TrimSpace(s)
		return s, s == "" || businessPhoneRe.MatchString(s)
	}, "Некоректний номер телефону")
	contact("email", req.Email, &c.Email, 255, func(s string) (string, bool) {
		s = strings.ToLower(strings.TrimSpace(s))
		return s, s == "" || emailRe.MatchString(s)
	}, "Некоректний e-mail")
	contact("telegram", req.Telegram, &c.Telegram, 100, normalizeSocial, "Вкажіть нікнейм Telegram або посилання https://")
	contact("whatsapp", req.Whatsapp, &c.Whatsapp, 50, normalizeMessenger, "Вкажіть номер WhatsApp або посилання https://")
	contact("viber", req.Viber, &c.Viber, 50, normalizeMessenger, "Вкажіть номер Viber або посилання https://")
	contact("instagram", req.Instagram, &c.Instagram, 100, normalizeSocial, "Вкажіть нікнейм Instagram або посилання https://")
	contact("facebook", req.Facebook, &c.Facebook, 100, normalizeSocial, "Вкажіть сторінку Facebook або посилання https:// (до 100 символів)")
	contact("website", req.Website, &c.Website, 500, normalizeHTTPURL, "Некоректна адреса сайту: дозволені лише посилання http(s)")
	if len(errs) == 0 && len(contactChannels(c.Map())) == 0 {
		add("contacts", "Вкажіть хоча б один контакт")
	}

	for _, key := range req.Photos {
		if !businessPhotoRe.MatchString(key) || !photoExists(key) {
			add("photos", "Фото не знайдено. Завантажте його ще раз")
			break
		}
		if !slices.Contains(in.Photos, key) {
			in.Photos = append(in.Photos, key)
		}
	}
	if len(in.Photos) > postgres.BusinessMaxPhotos {
		add("photos", "Можна додати не більше 8 фото")
	}
	return in, errs
}

func (h *Handlers) publicPhotoExists(key string) bool {
	st, err := os.Stat(h.Media.PublicPath(key))
	return err == nil && st.Mode().IsRegular()
}

// verifyTurnstile відповідає помилкою й повертає false, якщо перевірку не пройдено.
func (h *Handlers) verifyTurnstile(w http.ResponseWriter, r *http.Request, token string) bool {
	err := h.Turnstile.Verify(r.Context(), token, middleware.ClientIP(r, h.Cfg.TrustProxy))
	switch {
	case err == nil:
		return true
	case errors.Is(err, turnstile.ErrRejected):
		response.Error(w, r, errTurnstileFailed)
	default:
		h.Log.Error("turnstile verification unavailable", "error", err)
		response.Error(w, r, errTurnstileUnavailable)
	}
	return false
}

// SubmitProviderBusiness — POST /account/provider/submit: створює або оновлює бізнес.
func (h *Handlers) SubmitProviderBusiness(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	if h.rejectIfProviderClosed(w, r, userID) {
		return
	}
	var req businessSubmitReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	in, fieldErrs := parseBusinessSubmit(req, h.publicPhotoExists)
	if len(fieldErrs) > 0 {
		response.Error(w, r, fieldErrorsResponse(fieldErrs))
		return
	}
	if !h.verifyTurnstile(w, r, req.TurnstileToken) {
		return
	}
	in.UserID = userID
	res, err := h.Businesses.Submit(r.Context(), in)
	switch {
	case err == nil:
	case errors.Is(err, postgres.ErrBusinessBlocked):
		response.Error(w, r, errProviderBlocked)
		return
	case errors.Is(err, postgres.ErrBusinessRoleRevoked):
		response.Error(w, r, errRoleRevoked)
		return
	case errors.Is(err, postgres.ErrBusinessCategory):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "category", Message: "Оберіть категорію зі списку"}}))
		return
	case errors.Is(err, postgres.ErrBusinessCity):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "city_id", Message: "Оберіть місто зі списку"}}))
		return
	case errors.Is(err, identity.ErrSlugConflict):
		response.Error(w, r, apperrors.ErrSlugTaken)
		return
	default:
		h.Log.Error("submit business failed", "user_id", userID, "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	code := http.StatusOK
	if res.Created {
		code = http.StatusCreated
	}
	response.JSON(w, r, code, map[string]any{
		"id": res.ID, "slug": res.Slug, "status": res.Status,
		"offering_id": res.OfferingID, "offering_status": res.OfferingStatus,
		"is_visible": res.OfferingStatus == domain.OfferingStatusPublished,
	})
}

// rejectIfProviderClosed — роль знято адміністратором або профіль заблоковано.
func (h *Handlers) rejectIfProviderClosed(w http.ResponseWriter, r *http.Request, userID int64) bool {
	if h.rejectIfRoleRevoked(w, r, userID, domain.RoleProvider) {
		return true
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return true
	}
	if p != nil && p.Status == domain.ProviderStatusBlocked {
		response.Error(w, r, errProviderBlocked)
		return true
	}
	return false
}

// UploadProviderMedia — POST /account/provider/media: фото бізнесу до отримання ролі
// (/media вимагає RBAC-ролі).
func (h *Handlers) UploadProviderMedia(w http.ResponseWriter, r *http.Request) {
	if h.rejectIfProviderClosed(w, r, middleware.UserIDFromContext(r.Context())) {
		return
	}
	h.uploadPhoto(w, r)
}

// uploadPhoto приймає лише зображення.
func (h *Handlers) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	// Форма може містити два файли: кадр і оригінал.
	r.Body = http.MaxBytesReader(w, r.Body, 2*h.Cfg.MediaMaxUploadBytes+1<<20)
	for _, field := range []string{"file", "original"} {
		file, _, err := r.FormFile(field)
		if err != nil {
			continue
		}
		head := make([]byte, 5)
		n, _ := file.Read(head)
		_ = file.Close()
		// /media приймає і PDF, але для фото він не підходить.
		if string(head[:n]) == "%PDF-" {
			response.Error(w, r, mediaUploadError(errors.New("unsupported mime type")))
			return
		}
	}
	h.UploadMedia(w, r)
}
