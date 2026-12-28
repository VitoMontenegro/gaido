package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

// transportBookingSeatsMax — обмеження transport_bookings.seats.
const transportBookingSeatsMax = 20

type transportBookingReq struct {
	ListingID      int64  `json:"listing_id"`
	DepartureID    *int64 `json:"departure_id"`
	FromStopID     *int64 `json:"from_stop_id"` // без зупинок — весь маршрут
	ToStopID       *int64 `json:"to_stop_id"`
	Seats          int    `json:"seats"`
	PassengerName  string `json:"passenger_name"`
	PassengerPhone string `json:"passenger_phone"`
	PassengerEmail string `json:"passenger_email"`
	Comment        string `json:"comment"`
}

func (h *Handlers) CreateTransportBooking(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	var req transportBookingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if req.ListingID <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	seats := req.Seats
	if seats <= 0 {
		seats = 1
	}
	if seats > transportBookingSeatsMax {
		response.Error(w, r, transportInvalid("В одній заявці можна забронювати до 20 місць"))
		return
	}
	if (req.FromStopID == nil) != (req.ToStopID == nil) {
		response.Error(w, r, transportInvalid("Оберіть зупинку посадки й зупинку висадки"))
		return
	}
	name := strings.TrimSpace(req.PassengerName)
	phone := strings.TrimSpace(req.PassengerPhone)
	if name == "" || phone == "" {
		response.Error(w, r, apperrors.New("VALIDATION", "Вкажіть ім'я та телефон", 400))
		return
	}

	listing, err := h.Transport.GetByID(r.Context(), req.ListingID)
	if err != nil || listing == nil || listing.Status != domain.TransportListingPublished {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	// Дата має належати цьому рейсу: від неї залежать вільні місця і право на відгук.
	hasUpcoming := len(upcomingDepartures(listing.Departures)) > 0
	if !slices.ContainsFunc(listing.Departures, func(d domain.TransportDeparture) bool {
		return req.DepartureID != nil && d.ID == *req.DepartureID
	}) {
		message := "Оберіть дату цього рейсу"
		if !hasUpcoming {
			message = "Немає доступних дат для бронювання"
		}
		response.Error(w, r, transportInvalid(message))
		return
	}

	id, err := h.TransportBookings.Create(r.Context(), domain.TransportBooking{
		ListingID:      req.ListingID,
		DepartureID:    req.DepartureID,
		FromStopID:     req.FromStopID,
		ToStopID:       req.ToStopID,
		UserID:         userID,
		ProviderID:     listing.ProviderID,
		Seats:          seats,
		PassengerName:  name,
		PassengerPhone: phone,
		PassengerEmail: strings.TrimSpace(req.PassengerEmail),
		Comment:        strings.TrimSpace(req.Comment),
		Status:         domain.TransportBookingPending,
	})
	if err != nil {
		h.transportBookingError(w, r, err, hasUpcoming)
		return
	}
	response.JSON(w, r, 201, map[string]any{"id": id, "status": domain.TransportBookingPending})
}

func (h *Handlers) transportBookingError(w http.ResponseWriter, r *http.Request, err error, hasUpcoming bool) {
	out := apperrors.ErrInternal
	switch {
	case errors.Is(err, postgres.ErrBookingPast) && !hasUpcoming:
		out = transportInvalid("Немає доступних дат для бронювання")
	case errors.Is(err, postgres.ErrBookingPast):
		out = transportInvalid("Ця дата вже минула. Оберіть іншу")
	case errors.Is(err, postgres.ErrBookingDeparture):
		out = transportInvalid("Цей виїзд недоступний. Оберіть інший")
	case errors.Is(err, postgres.ErrBookingSeats):
		out = transportInvalid("Недостатньо вільних місць")
	case errors.Is(err, postgres.ErrTransportSegment):
		out = errTransportSegment
	default:
		h.Log.Error("create transport booking failed", "error", err)
	}
	response.Error(w, r, out)
}

func (h *Handlers) ListMyTransportBookings(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	items, err := h.TransportBookings.ListByUser(r.Context(), userID)
	if err == nil {
		err = h.TransportReviews.AttachToBookings(r.Context(), userID, items)
	}
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if items == nil {
		items = []domain.TransportBooking{}
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

func (h *Handlers) ListIncomingTransportBookings(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil || p == nil {
		response.JSON(w, r, 200, map[string]any{"items": []any{}})
		return
	}
	items, err := h.TransportBookings.ListByProviderID(r.Context(), p.ID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if items == nil {
		items = []domain.TransportBooking{}
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

func (h *Handlers) UpdateTransportBookingStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	status := strings.TrimSpace(req.Status)
	if status != domain.TransportBookingConfirmed && status != domain.TransportBookingCancelled && status != domain.TransportBookingCompleted {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	if err != nil || p == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if err := h.TransportBookings.SetStatus(r.Context(), id, p.ID, status); errors.Is(err, postgres.ErrBookingTripStarted) {
		response.Error(w, r, apperrors.New("BOOKING_TRIP_STARTED", "Поїздка вже почалася, підтверджене бронювання не можна скасувати.", 409))
		return
	} else if errors.Is(err, postgres.ErrBookingDeparture) {
		response.Error(w, r, apperrors.New("BOOKING_DEPARTURE_CANCELLED", "Виїзд скасовано, тому відновити бронювання не можна.", 409))
		return
	} else if errors.Is(err, postgres.ErrBookingSeats) {
		response.Error(w, r, apperrors.New("BOOKING_SEATS", "Недостатньо вільних місць, щоб відновити скасоване бронювання.", 409))
		return
	} else if err != nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": status})
}

func (h *Handlers) GetTransportRideCompanions(w http.ResponseWriter, r *http.Request) {
	listingID, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var departureID *int64
	if v, err := strconv.ParseInt(r.URL.Query().Get("departure_id"), 10, 64); err == nil && v > 0 {
		departureID = &v
	}
	items, err := h.TransportBookings.ListCompanions(r.Context(), listingID, departureID, 20)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

func (h *Handlers) GetTransportBooking(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	b, err := h.TransportBookings.GetByID(r.Context(), id)
	if err != nil || b == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	p, _ := h.Providers.GetProviderByUserID(r.Context(), userID)
	if b.UserID != userID && (p == nil || b.ProviderID != p.ID) {
		response.Error(w, r, apperrors.ErrForbidden)
		return
	}
	if b.UserID == userID {
		items := []domain.TransportBooking{*b}
		if err := h.TransportReviews.AttachToBookings(r.Context(), userID, items); err != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
		b = &items[0]
	}
	response.JSON(w, r, 200, b)
}

func (h *Handlers) transportContactsUnlockedForClient(r *http.Request, providerID int64) bool {
	return h.transportContactsUnlocked(r, providerID)
}
