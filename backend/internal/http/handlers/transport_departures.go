package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
)

const (
	transportDatesMax    = 366
	transportScopeThis   = "this"
	transportScopeFuture = "following"
)

// transportCarrier повертає профіль перевізника; без нього відповідає 404.
func (h *Handlers) transportCarrier(w http.ResponseWriter, r *http.Request) (int64, bool) {
	p, err := h.Providers.GetProviderByUserID(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil || p == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return 0, false
	}
	return p.ID, true
}

// transportFailed відповідає на помилку, якщо вона є.
func (h *Handlers) transportFailed(w http.ResponseWriter, r *http.Request, action string, err error) bool {
	if err == nil {
		return false
	}
	if transportListingError(w, r, err) == apperrors.ErrInternal {
		h.Log.Error(action+" failed", "ride_id", urlID(r), "error", err)
	}
	return true
}

// ListTransportDepartures — сьогоднішні й майбутні виїзди власного рейсу з розкладом і кількістю бронювань.
func (h *Handlers) ListTransportDepartures(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	ride, err := h.Transport.GetByID(r.Context(), urlID(r))
	if err != nil || ride == nil || ride.ProviderID != providerID {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	items, err := h.Transport.ListDepartureDetails(r.Context(), ride.ID)
	if h.transportFailed(w, r, "list transport departures", err) {
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// AddTransportDepartures додає дати за шаблоном рейсу; скасовані повертає, наявні не дублює.
func (h *Handlers) AddTransportDepartures(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	var req struct {
		Dates []string `json:"dates"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || len(req.Dates) == 0 || len(req.Dates) > transportDatesMax {
		response.Error(w, r, transportInvalid("Оберіть хоча б одну дату виїзду"))
		return
	}
	if err := cleanTransportDates(req.Dates); err != nil {
		transportListingError(w, r, err)
		return
	}
	slices.Sort(req.Dates)
	added, err := h.Transport.AddDepartures(r.Context(), providerID, urlID(r), slices.Compact(req.Dates))
	if h.transportFailed(w, r, "add transport departures", err) {
		return
	}
	response.JSON(w, r, 200, map[string]int{"added": added})
}

type transportScopeReq struct {
	Scope           string `json:"scope"`
	ConfirmBookings bool   `json:"confirm_bookings"`
}

// following: без scope змінюється лише обраний виїзд.
func (s transportScopeReq) following() (bool, error) {
	switch s.Scope {
	case "", transportScopeThis:
		return false, nil
	case transportScopeFuture:
		return true, nil
	}
	return false, transportInvalid("Оберіть «Лише цей виїзд» або «Цей і наступні виїзди»")
}

func urlDepartureID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(chi.URLParam(r, "departureID"), 10, 64)
	return id
}

func (h *Handlers) UpdateTransportDeparture(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	var req struct {
		transportScopeReq
		domain.TransportTerms
		Stops []domain.TransportStop `json:"stops"`
		Fares []domain.TransportFare `json:"fares"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	following, err := req.following()
	for i := range req.Stops {
		if err == nil {
			err = cleanTransportStop(req.Stops[i].TransportStopDetails)
		}
		if req.Stops[i].SortOrder <= 0 {
			req.Stops[i].SortOrder = i + 1
		}
	}
	if err == nil {
		err = cleanTransportTerms(&req.TransportTerms)
	}
	if err == nil {
		err = cleanTransportFares(req.Fares)
	}
	if err == nil {
		if missing := transportRideErrors(&domain.TransportListing{Terms: req.TransportTerms, Stops: req.Stops}, nil); len(missing) > 0 {
			err = transportRideIncomplete(missing)
		}
	}
	if err != nil {
		transportListingError(w, r, err)
		return
	}
	status, err := h.Transport.UpdateDeparture(r.Context(), providerID, urlID(r), domain.TransportDepartureChange{
		DepartureID: urlDepartureID(r), Following: following, Confirmed: req.ConfirmBookings, Moderated: h.IsModerationEnabled(r.Context()),
		Terms: req.TransportTerms, Stops: req.Stops, Fares: req.Fares,
	})
	if h.transportFailed(w, r, "update transport departure", err) {
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": status})
}

func (h *Handlers) CancelTransportDeparture(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	var req transportScopeReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	following, err := req.following()
	if err != nil {
		transportListingError(w, r, err)
		return
	}
	dates, err := h.Transport.CancelDepartures(r.Context(), providerID, urlID(r), urlDepartureID(r), following, req.ConfirmBookings)
	if h.transportFailed(w, r, "cancel transport departure", err) {
		return
	}
	response.JSON(w, r, 200, map[string]any{"cancelled": dates})
}
