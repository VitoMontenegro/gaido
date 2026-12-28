package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// transportRideErrors — чого бракує рейсу для публікації. Поля: vehicle_id, stops.2.time, departures, contacts…
// (номер зупинки — за порядком руху від 1). contacts=nil — канали звʼязку не перевіряються.
func transportRideErrors(l *domain.TransportListing, contacts []string) []tour.FieldError {
	var out []tour.FieldError
	add := func(field, message string) { out = append(out, tour.FieldError{Field: field, Message: message}) }

	if len(contacts) > 0 {
		add("contacts", "Заповніть у профілі перевізника всі пʼять каналів звʼязку")
	}
	if l.Terms.VehicleID.Value == nil {
		add("vehicle_id", "Оберіть автомобіль")
	}
	if l.Terms.DriversCount.Value == nil {
		add("drivers_count", "Вкажіть кількість водіїв")
	}
	if l.Terms.TripType.Value == nil {
		add("trip_type", "Оберіть тип поїздки")
	}
	if l.Terms.TakesParcels.Value == nil {
		add("takes_parcels", "Вкажіть, чи берете посилки")
	}

	stops := slices.Clone(l.Stops)
	slices.SortStableFunc(stops, func(a, b domain.TransportStop) int { return a.SortOrder - b.SortOrder })
	if len(stops) < 2 {
		add("stops", "Маршрут має містити щонайменше 2 зупинки")
	}
	for i, s := range stops {
		field := fmt.Sprintf("stops.%d.", i+1)
		if s.CityID <= 0 {
			add(field+"city", "Оберіть місто")
		}
		d := s.TransportStopDetails
		if d == nil {
			d = &domain.TransportStopDetails{}
		}
		if d.Place == "" {
			add(field+"place", "Вкажіть вокзал або точну адресу")
		}
		switch {
		case i == 0 && (d.DepartTime == "" || d.DepartDay == nil || *d.DepartDay != 0):
			add(field+"time", "Вкажіть час відправлення в день виїзду")
		case i > 0 && i == len(stops)-1 && d.ArriveTime == "":
			add(field+"time", "Вкажіть день і час прибуття")
		case d.ArriveTime == "" && d.DepartTime == "":
			add(field+"time", "Вкажіть день і час зупинки")
		}
		if d.IsTransfer && d.TransferNote == "" {
			add(field+"transfer_note", "Поясніть пасажирам, як відбувається пересадка")
		}
	}
	return out
}

func hasUpcomingDate(deps []domain.TransportDeparture) bool {
	return slices.ContainsFunc(deps, func(d domain.TransportDeparture) bool { return d.DepartOn >= tour.Today(time.Now()).String() })
}

func transportRideIncomplete(errs []tour.FieldError) error {
	return apperrors.New("RIDE_INCOMPLETE", errs[0].Message, http.StatusBadRequest).WithDetails(map[string]any{"fields": errs})
}

// carrierRideDTO — рейс у кабінеті перевізника та в модератора: з умовами, тарифами і станом модерації.
func carrierRideDTO(item domain.TransportListing) map[string]any {
	dto := transportListingDTO(item, true)
	dto["trip_type"] = item.Terms.TripType
	dto["takes_parcels"] = item.Terms.TakesParcels
	dto["extra_info"] = item.Terms.ExtraInfo
	dto["drivers_count"] = item.Terms.DriversCount
	dto["vehicle_id"] = item.Terms.VehicleID
	dto["fares"] = item.Fares
	dto["reject_reason"] = item.RejectReason
	dto["revision"] = item.Revision
	upcoming := []string{}
	for _, d := range upcomingDepartures(item.Departures) {
		upcoming = append(upcoming, d.DepartOn)
	}
	dto["upcoming_dates"] = upcoming
	cancelled := []string{}
	today := tour.Today(time.Now()).String()
	for _, d := range item.Departures {
		if d.Status == domain.TransportDepartureCancelled && d.DepartOn >= today {
			cancelled = append(cancelled, d.DepartOn)
		}
	}
	dto["cancelled_dates"] = cancelled
	return dto
}

// UnpublishTransportRide знімає рейс із публікації або з модерації: він стає чернеткою, бронювання лишаються.
func (h *Handlers) UnpublishTransportRide(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	if h.transportFailed(w, r, "unpublish transport ride", h.Transport.Unpublish(r.Context(), providerID, urlID(r))) {
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": domain.TransportListingDraft})
}

// CancelTransportRide скасовує рейс і активні бронювання; за наявності бронювань потрібне confirm_bookings.
func (h *Handlers) CancelTransportRide(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.transportCarrier(w, r)
	if !ok {
		return
	}
	var req struct {
		Confirmed bool `json:"confirm_bookings"`
	}
	// Тіло необовʼязкове.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if h.transportFailed(w, r, "cancel transport ride", h.Transport.Cancel(r.Context(), providerID, urlID(r), req.Confirmed)) {
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": domain.TransportListingCancelled})
}

func (h *Handlers) ModListTransportRides(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status == "" {
		status = domain.TransportListingPending
	}
	items, err := h.Transport.ListForModeration(r.Context(), status)
	if err != nil {
		h.Log.Error("list transport rides for moderation failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		dto := carrierRideDTO(item)
		dto["customized_departures"] = item.Customized
		out = append(out, dto)
	}
	response.JSON(w, r, 200, map[string]any{"items": out})
}

func (h *Handlers) ModApproveTransportRide(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision int `json:"revision"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Revision <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	h.moderateTransportRide(w, r, []string{domain.TransportListingPending}, domain.TransportListingPublished, "", req.Revision)
}

// ModRejectTransportRide повертає рейс на доопрацювання; опублікований рейс також зникає з пошуку.
func (h *Handlers) ModRejectTransportRide(w http.ResponseWriter, r *http.Request) {
	if reason, ok := readRefusal(w, r); ok {
		h.moderateTransportRide(w, r, []string{domain.TransportListingPending, domain.TransportListingPublished},
			domain.TransportListingNeedsChanges, reason, 0)
	}
}

func (h *Handlers) moderateTransportRide(w http.ResponseWriter, r *http.Request, from []string, to, reason string, revision int) {
	ctx, id := r.Context(), urlID(r)
	if err := h.Transport.Moderate(ctx, id, from, to, reason, revision); err != nil {
		if transportListingError(w, r, err) == apperrors.ErrInternal {
			h.Log.Error("moderate transport ride failed", "error", err)
		}
		return
	}
	actor := middleware.UserIDFromContext(ctx)
	audit, _ := json.Marshal(map[string]any{"status": to, "revision": revision, "reason": reason})
	if err := h.Audit.Log(ctx, &actor, "TRANSPORT_RIDE_"+strings.ToUpper(to), "transport_listing", &id, "", string(audit),
		middleware.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent()); err != nil {
		h.Log.Error("transport ride audit failed", "ride_id", id, "error", err)
	}
	response.JSON(w, r, 200, map[string]string{"status": to})
}
