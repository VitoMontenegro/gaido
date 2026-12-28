package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

var transportSlugRe = regexp.MustCompile(`^[a-z0-9-]+$`)

type transportListingReq struct {
	Kind             string                      `json:"kind"`
	CompanyName      string                      `json:"company_name"`
	DriverNames      string                      `json:"driver_names"`
	VehicleBrand     string                      `json:"vehicle_brand"`
	VehiclePhotoURL  string                      `json:"vehicle_photo_url"`
	Phone            string                      `json:"phone"`
	Email            string                      `json:"email"`
	Telegram         string                      `json:"telegram"`
	Whatsapp         string                      `json:"whatsapp"`
	Viber            string                      `json:"viber"`
	PriceAmount      float64                     `json:"price_amount"`
	PriceCurrency    string                      `json:"price_currency"`
	PriceUnit        string                      `json:"price_unit"`
	SeatsTotal       int                         `json:"seats_total"`
	ParcelsAccepted  bool                        `json:"parcels_accepted"`
	ParcelsTerms     string                      `json:"parcels_terms"`
	DepartTime       string                      `json:"depart_time"`
	ArriveTimeApprox string                      `json:"arrive_time_approx"`
	Status           string                      `json:"status"`
	Description      string                      `json:"description"`
	Stops            []domain.TransportStop      `json:"stops"`
	Departures       []domain.TransportDeparture `json:"departures"`
	ProviderSlug     string                      `json:"provider_slug"`
	ProviderName     string                      `json:"provider_name"`

	domain.TransportTerms
	Fares []domain.TransportFare `json:"fares"`

	ConfirmBookings bool `json:"confirm_bookings"`
}

func (h *Handlers) ListTransportRides(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := postgres.TransportSearchParams{}
	if v, err := strconv.ParseInt(q.Get("from_city_id"), 10, 64); err == nil {
		p.FromCityID = v
	}
	if v, err := strconv.ParseInt(q.Get("to_city_id"), 10, 64); err == nil {
		p.ToCityID = v
	}
	p.DateFrom = strings.TrimSpace(q.Get("date_from"))
	p.Kind = strings.TrimSpace(q.Get("kind"))
	if v, err := strconv.Atoi(q.Get("limit")); err == nil {
		p.Limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil {
		p.Offset = v
	}
	p.CarrierType = strings.TrimSpace(q.Get("carrier_type"))
	p.VerifiedUkrainian = q.Get("verified_ukrainian") == "1" || q.Get("verified_ukrainian") == "true"

	items, total, err := h.Transport.Search(r.Context(), p)
	if err != nil {
		h.Log.Error("transport search failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	carrierMeta := h.enrichTransportCarrierMeta(r.Context(), items)
	out := make([]map[string]any, 0, len(items))
	hideRemainingSeats(items)
	for _, item := range items {
		unlocked := h.transportContactsUnlockedForClient(r, item.ProviderID)
		dto := transportListingDTO(item, unlocked)
		if meta, ok := carrierMeta[item.ProviderID]; ok {
			dto["carrier_type"] = meta.CarrierType
			dto["verified_ukrainian"] = meta.UkrainianStatus == domain.VerificationVerified
			dto["documents_complete"] = meta.DocumentsComplete
		}
		maskContacts(dto)
		out = append(out, dto)
	}
	response.JSON(w, r, 200, map[string]any{"items": out, "total": total})
}

// transportPopularRoutesMax — скільки карток напрямків показує головна /vezu/.
const transportPopularRoutesMax = 5

// ListTransportPopularRoutes віддає популярні напрямки з мінімальними цінами доступних рейсів.
func (h *Handlers) ListTransportPopularRoutes(w http.ResponseWriter, r *http.Request) {
	pairs := make([]domain.TransportRoutePair, 0, len(transportPopularRoutes))
	for _, route := range transportPopularRoutes {
		pairs = append(pairs, domain.TransportRoutePair{From: route.From, To: route.To})
	}
	items, err := h.Transport.PopularRoutes(r.Context(), pairs)
	if err != nil {
		h.Log.Error("transport popular routes failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if len(items) > transportPopularRoutesMax {
		items = items[:transportPopularRoutesMax]
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// upcomingDepartures — сьогоднішні й майбутні виїзди (за київським часом), зокрема розпродані.
func upcomingDepartures(deps []domain.TransportDeparture) []domain.TransportDeparture {
	today := tour.Today(time.Now()).String()
	out := make([]domain.TransportDeparture, 0, len(deps))
	for _, d := range deps {
		if d.DepartOn >= today && d.Status != domain.TransportDepartureCancelled {
			out = append(out, d)
		}
	}
	return out
}

// hideRemainingSeats — залишок місць у публічних відповідях не виводиться.
func hideRemainingSeats(rides []domain.TransportListing) {
	for i := range rides {
		for j := range rides[i].Departures {
			rides[i].Departures[j].SeatsLeft = nil
		}
	}
}

// publicProviderRides — опубліковані рейси перевізника, на які ще можна забронювати місце.
func (h *Handlers) publicProviderRides(ctx context.Context, rides []domain.TransportListing) ([]domain.TransportListing, error) {
	out := make([]domain.TransportListing, 0, len(rides))
	for _, ride := range rides {
		if ride.Status != domain.TransportListingPublished {
			continue
		}
		deps, err := h.Transport.ListOpenDepartures(ctx, ride.ID)
		if err != nil {
			return nil, err
		}
		if ride.Departures = deps; len(deps) > 0 {
			out = append(out, ride)
		}
	}
	return out, nil
}

func (h *Handlers) GetTransportRide(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	item, err := h.Transport.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if item == nil || item.Status != domain.TransportListingPublished {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	trip, ok := h.transportTrip(w, r, item.ID)
	if !ok {
		return
	}
	if item.Departures, err = h.Transport.ListAvailableDepartures(r.Context(), item.ID); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	loggedIn := middleware.UserIDFromContext(r.Context()) > 0
	unlocked := h.transportContactsUnlockedForClient(r, item.ProviderID)
	hasSub, _ := h.Providers.HasActiveSubscription(r.Context(), item.ProviderID)
	for i := range item.Departures {
		item.Departures[i].SeatsLeft = nil
	}
	dto := transportListingDTO(*item, unlocked)
	maskContacts(dto)
	dto["trip"] = trip
	dto["subscription_active"] = hasSub
	dto["logged_in"] = loggedIn
	dto["description"] = item.Description
	if h.Carriers != nil {
		if meta, err := h.Carriers.GetProfileByProviderID(r.Context(), item.ProviderID); err == nil && meta != nil {
			dto["carrier_type"] = meta.CarrierType
			dto["verified_ukrainian"] = meta.UkrainianStatus == domain.VerificationVerified
			dto["documents_complete"] = meta.DocumentsComplete
		}
	}
	_ = loggedIn
	response.JSON(w, r, 200, dto)
}

func (h *Handlers) ListMyTransportRides(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if p == nil {
		response.JSON(w, r, 200, map[string]any{"items": []any{}})
		return
	}
	items, err := h.Transport.ListByProvider(r.Context(), p.ID)
	if err == nil {
		err = h.Transport.AttachSchedule(r.Context(), items)
	}
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, carrierRideDTO(item))
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

func (h *Handlers) CreateTransportRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	var req transportListingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	listing, err := h.parseTransportListingReq(req)
	if err != nil {
		transportListingError(w, r, err)
		return
	}
	p, err := h.requireCarrierProfile(r, userID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			response.Error(w, r, appErr)
			return
		}
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	listing.ProviderID = p.ID
	listing.Moderated = h.IsModerationEnabled(r.Context())
	if listing.Status != domain.TransportListingDraft {
		prof, err := h.Carriers.GetProfileByProviderID(r.Context(), p.ID)
		if err != nil || prof == nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
		errs := transportRideErrors(listing, prof.MissingContacts())
		if !hasUpcomingDate(listing.Departures) {
			errs = append(errs, tour.FieldError{Field: "departures", Message: "Додайте хоча б одну майбутню дату виїзду"})
		}
		if len(errs) > 0 {
			transportListingError(w, r, transportRideIncomplete(errs))
			return
		}
		listing.Status = domain.TransportListingPublished
		if listing.Moderated {
			listing.Status = domain.TransportListingPending
		}
	}
	id, err := h.Transport.Create(r.Context(), listing)
	if err != nil {
		if transportListingError(w, r, err) == apperrors.ErrInternal {
			h.Log.Error("create transport listing failed", "error", err)
		}
		return
	}
	response.JSON(w, r, 201, map[string]any{"id": id, "status": listing.Status})
}

func (h *Handlers) UpdateTransportRide(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := urlID(r)
	if id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	p, err := h.Providers.GetProviderByUserID(ctx, middleware.UserIDFromContext(ctx))
	if err != nil || p == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	current, err := h.Transport.GetByID(ctx, id)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if current == nil || current.ProviderID != p.ID {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	// Полів, яких немає в запиті, збереження не змінює: редактор їх не показує.
	req := transportListingReq{
		Kind: current.Kind, CompanyName: current.CompanyName, DriverNames: current.DriverNames,
		VehicleBrand: current.VehicleBrand, VehiclePhotoURL: current.VehiclePhotoURL,
		Phone: current.Phone, Email: current.Email, Telegram: current.Telegram, Whatsapp: current.Whatsapp, Viber: current.Viber,
		PriceAmount: current.PriceAmount, PriceCurrency: current.PriceCurrency, PriceUnit: current.PriceUnit,
		SeatsTotal: current.SeatsTotal, ParcelsAccepted: current.ParcelsAccepted, ParcelsTerms: current.ParcelsTerms,
		DepartTime: current.DepartTime, ArriveTimeApprox: current.ArriveTimeApprox, Description: current.Description,
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	listing, err := h.parseTransportListingReq(req)
	if err != nil {
		transportListingError(w, r, err)
		return
	}
	listing.ID = id
	listing.ProviderID = p.ID
	listing.Moderated = h.IsModerationEnabled(ctx)

	published := current.Status == domain.TransportListingPublished
	// Стара форма не знає нових полів, тому нею можна лише змінити вже опублікований рейс.
	legacy := !slices.ContainsFunc(listing.Stops, func(s domain.TransportStop) bool { return s.TransportStopDetails != nil })
	if listing.Status != domain.TransportListingDraft && !(published && legacy) {
		var missing []string
		if !published { // опубліковані раніше редагуються без пʼяти контактів
			prof, err := h.Carriers.GetProfileByProviderID(ctx, p.ID)
			if err != nil {
				response.Error(w, r, apperrors.ErrInternal)
				return
			}
			if prof == nil {
				response.Error(w, r, apperrors.ErrCarrierProfileReq)
				return
			}
			missing = prof.MissingContacts()
		}
		errs := transportRideErrors(listing, missing)
		if !published && !hasUpcomingDate(listing.Departures) {
			errs = append(errs, tour.FieldError{Field: "departures", Message: "Додайте хоча б одну майбутню дату виїзду"})
		}
		if len(errs) > 0 {
			transportListingError(w, r, transportRideIncomplete(errs))
			return
		}
	}
	if err := h.Transport.Update(ctx, listing); err != nil {
		if transportListingError(w, r, err) == apperrors.ErrInternal {
			h.Log.Error("update transport listing failed", "error", err)
		}
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": listing.Status})
}

func (h *Handlers) DeleteTransportRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil || p == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if err := h.Transport.Delete(r.Context(), p.ID, id); err != nil {
		transportListingError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "deleted"})
}

func (h *Handlers) requireCarrierProfile(r *http.Request, userID int64) (*domain.Provider, error) {
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperrors.ErrCarrierProfileReq
	}
	prof, err := h.Carriers.GetProfileByProviderID(r.Context(), p.ID)
	if err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, apperrors.ErrCarrierProfileReq
	}
	return p, nil
}

func (h *Handlers) parseTransportListingReq(req transportListingReq) (*domain.TransportListing, error) {
	kind := req.Kind
	if kind == "" {
		kind = domain.TransportKindRegular
	}
	if kind != domain.TransportKindRegular && kind != domain.TransportKindOccasional {
		return nil, apperrors.ErrValidation
	}
	currency := strings.TrimSpace(req.PriceCurrency)
	if currency == "" {
		currency = "EUR"
	}
	// Порожнє значення від старих клієнтів: новий рейс отримає seat, наявний збереже свою одиницю.
	priceUnit := strings.TrimSpace(req.PriceUnit)
	switch priceUnit {
	case "", domain.TransportPriceUnitSeat, domain.TransportPriceUnitVehicle:
	default:
		return nil, apperrors.ErrValidation
	}
	departTime := strings.TrimSpace(req.DepartTime)
	if departTime == "" {
		departTime = "08:00"
	}
	status := strings.TrimSpace(req.Status)
	if status != domain.TransportListingDraft {
		status = domain.TransportListingPending // надіслати; остаточний статус визначає сервер
	}
	seats := req.SeatsTotal
	if seats <= 0 {
		seats = 1
	}
	stops := make([]domain.TransportStop, 0, len(req.Stops))
	for i, s := range req.Stops {
		order := s.SortOrder
		if order <= 0 {
			order = i + 1
		}
		if err := cleanTransportStop(s.TransportStopDetails); err != nil {
			return nil, err
		}
		stops = append(stops, domain.TransportStop{
			ID: s.ID, CityID: s.CityID, SortOrder: order, TransportStopDetails: s.TransportStopDetails,
		})
	}
	if err := cleanTransportTerms(&req.TransportTerms); err != nil {
		return nil, err
	}
	if err := cleanTransportFares(req.Fares); err != nil {
		return nil, err
	}
	dates := make([]string, 0, len(req.Departures))
	for _, d := range req.Departures {
		if d.DepartOn != "" {
			dates = append(dates, d.DepartOn)
		}
	}
	if err := cleanTransportDates(dates); err != nil {
		return nil, err
	}
	return &domain.TransportListing{
		Confirmed:        req.ConfirmBookings,
		Kind:             kind,
		CompanyName:      strings.TrimSpace(req.CompanyName),
		DriverNames:      strings.TrimSpace(req.DriverNames),
		VehicleBrand:     strings.TrimSpace(req.VehicleBrand),
		VehiclePhotoURL:  strings.TrimSpace(req.VehiclePhotoURL),
		Phone:            strings.TrimSpace(req.Phone),
		Email:            strings.TrimSpace(req.Email),
		Telegram:         strings.TrimSpace(req.Telegram),
		Whatsapp:         strings.TrimSpace(req.Whatsapp),
		Viber:            strings.TrimSpace(req.Viber),
		PriceAmount:      req.PriceAmount,
		PriceCurrency:    currency,
		PriceUnit:        priceUnit,
		SeatsTotal:       seats,
		ParcelsAccepted:  req.ParcelsAccepted,
		ParcelsTerms:     strings.TrimSpace(req.ParcelsTerms),
		DepartTime:       departTime,
		ArriveTimeApprox: strings.TrimSpace(req.ArriveTimeApprox),
		Status:           status,
		Description:      strings.TrimSpace(req.Description),
		Stops:            stops,
		Departures:       req.Departures,
		Terms:            req.TransportTerms,
		Fares:            req.Fares,
	}, nil
}

func transportListingDTO(item domain.TransportListing, contactsUnlocked bool) map[string]any {
	dto := map[string]any{
		"id":                  item.ID,
		"provider_id":         item.ProviderID,
		"kind":                item.Kind,
		"company_name":        item.CompanyName,
		"driver_names":        item.DriverNames,
		"vehicle_brand":       item.VehicleBrand,
		"vehicle_photo_url":   item.VehiclePhotoURL,
		"price_amount":        item.PriceAmount,
		"price_currency":      item.PriceCurrency,
		"price_unit":          item.PriceUnit,
		"seats_total":         item.SeatsTotal,
		"parcels_accepted":    item.ParcelsAccepted,
		"parcels_terms":       item.ParcelsTerms,
		"depart_time":         item.DepartTime,
		"arrive_time_approx":  item.ArriveTimeApprox,
		"status":              item.Status,
		"provider_name":       item.ProviderName,
		"provider_slug":       item.ProviderSlug,
		"contacts_unlocked":   contactsUnlocked,
		"subscription_active": contactsUnlocked,
		"stops":               item.Stops,
		"departures":          item.Departures,
	}
	if item.NextDepartureID > 0 {
		dto["next_departure_id"] = item.NextDepartureID
		dto["trip_type"] = item.TripType
		dto["takes_parcels"] = item.TakesParcels
	}
	if item.Segment != nil {
		dto["segment"] = item.Segment
	}
	if item.SegmentStops != nil {
		dto["segment_stops"] = item.SegmentStops
	}
	if contactsUnlocked {
		dto["phone"] = item.Phone
		dto["email"] = item.Email
		dto["telegram"] = item.Telegram
		dto["whatsapp"] = item.Whatsapp
		dto["viber"] = item.Viber
	}
	return dto
}
