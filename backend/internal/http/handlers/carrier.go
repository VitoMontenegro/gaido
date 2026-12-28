package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

// carrierProfileReq: поле, якого немає в запиті, не змінюється.
type carrierProfileReq struct {
	CarrierType      *string `json:"carrier_type"`
	Citizenship      *string `json:"citizenship"`
	BaseCityID       *int64  `json:"base_city_id"`
	About            *string `json:"about"`
	ExperienceYears  *int    `json:"experience_years"`
	ExperienceMonths *int    `json:"experience_months"`
	TripsCount       *int    `json:"trips_count"`
	HoursText        *string `json:"hours_text"`
	ContactPerson    *string `json:"contact_person"`
	DisplayName      *string `json:"display_name"`
	BusinessName     *string `json:"business_name"`
	Phone            *string `json:"phone"`
	Email            *string `json:"email"`
	Telegram         *string `json:"telegram"`
	Whatsapp         *string `json:"whatsapp"`
	Viber            *string `json:"viber"`
}

var (
	carrierPhoneRe    = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	carrierTelegramRe = regexp.MustCompile(`^(?:(?:https?://)?(?:t\.me|telegram\.me)/|@)?([A-Za-z0-9_]{5,32})/?$`)
	phoneSeparators   = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
)

func normalizeCarrierPhone(s string) (string, bool) {
	s = phoneSeparators.Replace(s)
	return s, carrierPhoneRe.MatchString(s)
}

// applyCarrierProfile накладає запит на профіль і перевіряє введені значення.
// Порожній контакт допустимий: незавершений профіль зберігається.
func applyCarrierProfile(p *domain.CarrierProfile, req carrierProfileReq) error {
	invalid := func(field, message string) error {
		return apperrors.New("VALIDATION", message, 400).WithDetails(map[string]string{"field": field})
	}
	text := func(dst *string, v *string) {
		if v != nil {
			*dst = strings.TrimSpace(*v)
		}
	}
	text(&p.CarrierType, req.CarrierType)
	text(&p.Citizenship, req.Citizenship)
	text(&p.About, req.About)
	text(&p.HoursText, req.HoursText)
	text(&p.ContactPerson, req.ContactPerson)
	text(&p.DisplayName, req.DisplayName)
	if p.DisplayName == "" {
		p.DisplayName = p.ContactPerson
	}
	if p.DisplayName == "" {
		return invalid("display_name", "Вкажіть назву або ПІБ")
	}
	if p.CarrierType == "" {
		p.CarrierType = domain.CarrierTypePrivate
	}
	switch p.CarrierType {
	case domain.CarrierTypeCompany, domain.CarrierTypeFOP, domain.CarrierTypePrivate, domain.CarrierTypeIndividual:
	default:
		return invalid("carrier_type", "Оберіть тип перевізника")
	}
	p.Citizenship = strings.ToUpper(p.Citizenship)
	if p.Citizenship == "" {
		p.Citizenship = "UA"
	}
	if req.BaseCityID != nil {
		p.BaseCityID = req.BaseCityID
	}
	if req.TripsCount != nil {
		p.TripsCount = *req.TripsCount
	}
	if req.ExperienceYears != nil {
		p.ExperienceYears = *req.ExperienceYears
	}
	if req.ExperienceMonths != nil {
		p.ExperienceMonths = *req.ExperienceMonths
	}
	if p.ExperienceYears < 0 || p.ExperienceYears > 80 {
		return invalid("experience_years", "Досвід у роках — від 0 до 80")
	}
	if p.ExperienceMonths < 0 || p.ExperienceMonths > 11 {
		return invalid("experience_months", "Досвід у місяцях — від 0 до 11")
	}

	contact := func(dst *string, v *string, field, message string, normalize func(string) (string, bool)) error {
		if v == nil {
			return nil
		}
		raw := strings.TrimSpace(*v)
		if raw == "" {
			*dst = ""
			return nil
		}
		value, ok := normalize(raw)
		if !ok {
			return invalid(field, message)
		}
		*dst = value
		return nil
	}
	const international = " у міжнародному форматі, наприклад +380501234567"
	return errors.Join(
		contact(&p.Email, req.Email, "email", "Некоректний e-mail", func(s string) (string, bool) {
			return s, len(s) <= 255 && emailRe.MatchString(s)
		}),
		contact(&p.Phone, req.Phone, "phone", "Вкажіть телефон"+international, normalizeCarrierPhone),
		contact(&p.Whatsapp, req.Whatsapp, "whatsapp", "Вкажіть номер WhatsApp"+international, normalizeCarrierPhone),
		contact(&p.Viber, req.Viber, "viber", "Вкажіть номер Viber"+international, normalizeCarrierPhone),
		contact(&p.Telegram, req.Telegram, "telegram", "Вкажіть імʼя користувача Telegram або посилання на профіль", func(s string) (string, bool) {
			m := carrierTelegramRe.FindStringSubmatch(s)
			if m == nil {
				return "", false
			}
			return "@" + m[1], true
		}),
	)
}

func (h *Handlers) ListCarriers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := postgres.CarrierSearchParams{}
	p.CarrierType = strings.TrimSpace(q.Get("carrier_type"))
	if v, err := strconv.ParseInt(q.Get("base_city_id"), 10, 64); err == nil {
		p.BaseCityID = v
	}
	p.VerifiedUkrainian = q.Get("verified_ukrainian") == "1" || q.Get("verified_ukrainian") == "true"
	if v, err := strconv.Atoi(q.Get("limit")); err == nil {
		p.Limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil {
		p.Offset = v
	}
	items, total, err := h.Carriers.ListPublished(r.Context(), p)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	providerIDs := make([]int64, len(items))
	for i := range items {
		providerIDs[i] = items[i].ProviderID
	}
	trips, err := h.Transport.CatalogTrips(r.Context(), providerIDs)
	if err != nil {
		h.Log.Error("carrier catalog trips failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		dto := carrierProfileDTO(r, item, h)
		maskContacts(dto)
		if list := trips[item.ProviderID]; len(list) > 0 {
			dto["trips"] = list
		}
		out = append(out, dto)
	}
	response.JSON(w, r, 200, map[string]any{"items": out, "total": total})
}

func (h *Handlers) GetCarrierPublic(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if h.redirectProfileAlias(w, r, "carrier", "/api/v1/carriers/", slug) {
		return
	}
	prof, err := h.Carriers.GetProfileBySlug(r.Context(), slug)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if prof == nil || prof.Status == domain.CarrierStatusSuspended {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	owner := prof.UserID > 0 && middleware.UserIDFromContext(r.Context()) == prof.UserID
	vehicles, _ := h.Carriers.ListVehicles(r.Context(), prof.ProviderID)
	prof.Vehicles = vehicles
	reviews, _ := h.Carriers.ListReviews(r.Context(), prof.ProviderID)
	for i := range reviews {
		reviews[i].AuthorName, _ = identity.AuthorName(reviews[i].AuthorFirstName, reviews[i].AuthorLastName)
	}
	prof.Reviews = reviews
	rides, _ := h.Transport.ListByProvider(r.Context(), prof.ProviderID)
	if !owner { // власник бачить усі свої рейси й дати, як у кабінеті
		if rides, err = h.publicProviderRides(r.Context(), rides); err != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
	}
	if err := h.Transport.ApplyNearestDeparture(r.Context(), rides); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	hideRemainingSeats(rides)
	prof.Rides = rides
	dto := carrierProfileDTO(r, *prof, h)
	maskContacts(dto)
	response.JSON(w, r, 200, dto)
}

func (h *Handlers) GetCarrierAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	hint := identityHintDTO(h.identityHint(r.Context(), userID, "carrier"))
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if p == nil {
		out := map[string]any{"profile": nil, "vehicles": []any{}}
		if hint != nil {
			out["identity_hint"] = hint
			out["website_slug"] = hint["website_slug"]
		}
		response.JSON(w, r, 200, out)
		return
	}
	prof, err := h.Carriers.GetProfileByProviderID(r.Context(), p.ID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	vehicles, err := h.Carriers.ListVehicles(r.Context(), p.ID)
	if err == nil {
		err = h.Carriers.FillFutureDates(r.Context(), vehicles)
	}
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	hasSub, _ := h.Providers.HasActiveSubscription(r.Context(), p.ID)
	out := map[string]any{
		"provider_id":         p.ID,
		"subscription_active": hasSub,
		"vehicles":            vehicles,
	}
	if prof != nil {
		out["website_slug"] = prof.WebsiteSlug
		out["profile"] = carrierProfileAdminDTO(r, *prof, h)
		out["missing"] = prof.MissingContacts()
	} else {
		out["profile"] = nil
		if hint != nil {
			out["identity_hint"] = hint
			out["website_slug"] = hint["website_slug"]
		}
	}
	response.JSON(w, r, 200, out)
}

func (h *Handlers) UpsertCarrierAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	if h.rejectIfRoleRevoked(w, r, userID, domain.RoleCarrier) {
		return
	}
	var req carrierProfileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	owner, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	var existing *domain.CarrierProfile
	if owner != nil {
		if existing, err = h.Carriers.GetProfileByProviderID(r.Context(), owner.ID); err != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
	}
	prof := domain.CarrierProfile{
		TrustLevel:      domain.CarrierTrustNew,
		IdentityStatus:  domain.VerificationPending,
		UkrainianStatus: domain.VerificationPending,
		BusinessStatus:  domain.VerificationPending,
		DocumentsStatus: domain.VerificationPending,
	}
	if existing != nil {
		prof = *existing
	}
	// Спочатку перевірка: невдалий запит не повинен створювати провайдера.
	if err := applyCarrierProfile(&prof, req); err != nil {
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			appErr = apperrors.ErrValidation
		}
		response.Error(w, r, appErr)
		return
	}
	p, err := h.ensureCarrierProvider(r, userID, req, prof.DisplayName)
	if err != nil {
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			appErr = apperrors.ErrInternal
		}
		response.Error(w, r, appErr)
		return
	}
	slug := strings.TrimSpace(prof.WebsiteSlug)
	if existing == nil || slug == "" {
		slug, err = h.uniqueCarrierSlug(r.Context(), "", prof.DisplayName, p.ID)
		if err != nil {
			response.Error(w, r, err)
			return
		}
	}
	prof.ProviderID = p.ID
	prof.WebsiteSlug = slug
	if existing == nil || existing.Status != domain.CarrierStatusSuspended {
		prof.Status = domain.CarrierStatusPublished
	}
	if err := h.Carriers.UpsertProfile(r.Context(), prof); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if h.SlugAliases != nil {
		_ = h.SlugAliases.Reserve(r.Context(), "carrier", slug, p.ID, true)
	}
	if err := h.Users.AddRole(r.Context(), userID, domain.RoleCarrier); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]any{
		"status": "ok", "website_slug": slug, "display_name": prof.DisplayName, "missing": prof.MissingContacts(),
	})
}

func (h *Handlers) ModListCarriers(w http.ResponseWriter, r *http.Request) {
	items, err := h.Carriers.ListPendingModeration(r.Context())
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, carrierProfileDTO(r, item, h))
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

func (h *Handlers) ModApproveCarrier(w http.ResponseWriter, r *http.Request) {
	providerID, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Carriers.SetStatus(r.Context(), providerID, domain.CarrierStatusPublished); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "published"})
}

func (h *Handlers) ModRejectCarrier(w http.ResponseWriter, r *http.Request) {
	providerID, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Carriers.SetStatus(r.Context(), providerID, domain.CarrierStatusSuspended); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "suspended"})
}

func (h *Handlers) ModVerifyCarrier(w http.ResponseWriter, r *http.Request) {
	providerID, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	field := chi.URLParam(r, "field")
	var req struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	status := req.Status
	if status == "" {
		status = domain.VerificationVerified
	}
	if err := h.Carriers.SetVerification(r.Context(), providerID, field, status); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}

func (h *Handlers) requireCarrierProvider(r *http.Request) (*domain.Provider, error) {
	p, err := h.Providers.GetProviderByUserID(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		return nil, apperrors.ErrInternal
	}
	if p == nil {
		return nil, apperrors.ErrCarrierProfileReq
	}
	return p, nil
}

// ensureCarrierProvider не пише контакти в providers: вони спільні з послугами.
func (h *Handlers) ensureCarrierProvider(r *http.Request, userID int64, req carrierProfileReq, displayName string) (*domain.Provider, error) {
	business := ""
	if req.BusinessName != nil {
		business = strings.TrimSpace(*req.BusinessName)
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		internalSlug, err := h.uniqueProviderSlug(r.Context(), "", displayName, 0)
		if err != nil {
			return nil, err
		}
		id, err := h.Providers.CreateProvider(r.Context(), userID, internalSlug, displayName)
		if err != nil {
			return nil, err
		}
		if h.SlugAliases != nil {
			_ = h.SlugAliases.Reserve(r.Context(), "provider", internalSlug, id, true)
		}
		p, err = h.Providers.GetProviderByUserID(r.Context(), userID)
		if err != nil || p == nil {
			return &domain.Provider{ID: id, UserID: userID}, nil
		}
	}
	if business != "" {
		p.BusinessName = business
		_ = h.Providers.UpdateProvider(r.Context(), p)
	}
	return p, nil
}

func carrierProfileDTO(r *http.Request, prof domain.CarrierProfile, h *Handlers) map[string]any {
	hasSub, _ := h.Providers.HasActiveSubscription(r.Context(), prof.ProviderID)
	owner := prof.UserID > 0 && middleware.UserIDFromContext(r.Context()) == prof.UserID
	published := prof.Status == domain.CarrierStatusPublished
	dto := map[string]any{
		"provider_id":         prof.ProviderID,
		"carrier_type":        prof.CarrierType,
		"citizenship":         prof.Citizenship,
		"base_city_id":        prof.BaseCityID,
		"base_city_name":      prof.BaseCityName,
		"base_city_slug":      prof.BaseCitySlug,
		"about":               prof.About,
		"experience_years":    prof.ExperienceYears,
		"experience_months":   prof.ExperienceMonths,
		"trips_count":         prof.TripsCount,
		"trust_level":         prof.TrustLevel,
		"identity_status":     prof.IdentityStatus,
		"ukrainian_status":    prof.UkrainianStatus,
		"business_status":     prof.BusinessStatus,
		"documents_complete":  prof.DocumentsComplete,
		"hours_text":          prof.HoursText,
		"contact_person":      prof.ContactPerson,
		"status":              prof.Status,
		"display_name":        prof.DisplayName,
		"business_name":       prof.BusinessName,
		"website_slug":        prof.WebsiteSlug,
		"avatar_url":          prof.AvatarURL,
		"rating_avg":          prof.RatingAvg,
		"rating_count":        prof.RatingCount,
		"subscription_active": hasSub,
		"contacts_unlocked":   true,
		"verified_ukrainian":  prof.UkrainianStatus == domain.VerificationVerified,
		"preview":             owner && !published,
	}
	dto["phone"] = prof.Phone
	dto["email"] = prof.Email
	dto["telegram"] = prof.Telegram
	dto["whatsapp"] = prof.Whatsapp
	dto["viber"] = prof.Viber
	if len(prof.Vehicles) > 0 {
		dto["vehicles"] = prof.Vehicles
	}
	if len(prof.Rides) > 0 {
		rides := make([]map[string]any, 0, len(prof.Rides))
		for _, ride := range prof.Rides {
			rideDTO := transportListingDTO(ride, true)
			rideDTO["documents_complete"] = prof.DocumentsComplete
			rides = append(rides, rideDTO)
		}
		dto["rides"] = rides
	}
	if len(prof.Reviews) > 0 {
		dto["reviews"] = prof.Reviews
	}
	return dto
}

func (h *Handlers) transportContactsUnlocked(r *http.Request, providerID int64) bool {
	return true
}

func (h *Handlers) enrichTransportCarrierMeta(ctx context.Context, items []domain.TransportListing) map[int64]domain.CarrierProfile {
	if h.Carriers == nil || len(items) == 0 {
		return map[int64]domain.CarrierProfile{}
	}
	ids := make([]int64, 0, len(items))
	seen := map[int64]bool{}
	for _, item := range items {
		if !seen[item.ProviderID] {
			ids = append(ids, item.ProviderID)
			seen[item.ProviderID] = true
		}
	}
	meta, err := h.Carriers.GetCarrierMetaByProviderIDs(ctx, ids)
	if err != nil {
		return map[int64]domain.CarrierProfile{}
	}
	return meta
}
