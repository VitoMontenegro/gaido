package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

const carrierVehicleMaxPhotos = 10

var carrierVehicleTypes = []string{"bus", "minibus", "minivan", "car"}

type carrierVehicleReq struct {
	Brand       string  `json:"brand"`
	Model       string  `json:"model"`
	Year        *int    `json:"year"`
	VehicleType string  `json:"vehicle_type"`
	Seats       int     `json:"seats"`
	Description *string `json:"description"`
	IsPrimary   *bool   `json:"is_primary"`
	// Photos — ключі у порядку показу; без поля галерея не змінюється.
	Photos *[]string `json:"photos"`
	// Cover — ключ обкладинки; порожній — перше фото.
	Cover string `json:"cover"`
}

// vehicleFromReq будує авто з запиту. current=nil — нове авто.
func (h *Handlers) vehicleFromReq(req carrierVehicleReq, current *domain.CarrierVehicle) (domain.CarrierVehicle, error) {
	invalid := func(field, message string) error {
		return apperrors.New("VALIDATION", message, 400).WithDetails(map[string]string{"field": field})
	}
	var v domain.CarrierVehicle
	if current != nil {
		v = *current
	} else {
		v.VerificationStatus = domain.VerificationPending
	}
	v.Brand, v.Model = strings.TrimSpace(req.Brand), strings.TrimSpace(req.Model)
	if v.Brand == "" || utf8.RuneCountInString(v.Brand) > 100 {
		return v, invalid("brand", "Вкажіть марку авто (до 100 символів)")
	}
	if v.Model == "" || utf8.RuneCountInString(v.Model) > 100 {
		return v, invalid("model", "Вкажіть модель авто (до 100 символів)")
	}
	if req.Year == nil || *req.Year < 1950 || *req.Year > time.Now().Year() {
		return v, invalid("year", "Вкажіть рік випуску — не пізніше поточного")
	}
	v.Year = req.Year
	if req.Seats < 1 || req.Seats > 100 {
		return v, invalid("seats", "Кількість пасажирських місць — від 1 до 100")
	}
	v.Seats = req.Seats
	vType := strings.TrimSpace(req.VehicleType)
	// Старі довільні значення лишаються, доки перевізник не обере інший тип.
	if !slices.Contains(carrierVehicleTypes, vType) && (current == nil || vType != current.VehicleType) {
		return v, invalid("vehicle_type", "Оберіть тип транспорту")
	}
	v.VehicleType = vType
	if req.Description != nil {
		v.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsPrimary != nil {
		v.IsPrimary = *req.IsPrimary
	}
	if req.Photos == nil {
		v.Photos = nil
		return v, nil
	}
	keys := []string{}
	for _, key := range *req.Photos {
		known := current != nil && slices.ContainsFunc(current.Photos, func(p domain.CarrierVehiclePhoto) bool { return p.StorageKey == key })
		if !known && (!businessPhotoRe.MatchString(key) || !h.publicPhotoExists(key)) {
			return v, invalid("photos", "Фото не знайдено. Завантажте його ще раз")
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	if len(keys) > carrierVehicleMaxPhotos {
		return v, invalid("photos", "Можна додати не більше 10 фото")
	}
	cover := req.Cover
	if !slices.Contains(keys, cover) {
		cover = ""
		if len(keys) > 0 {
			cover = keys[0]
		}
	}
	v.PhotoURL = cover
	v.Photos = []domain.CarrierVehiclePhoto{}
	for _, key := range keys {
		v.Photos = append(v.Photos, domain.CarrierVehiclePhoto{StorageKey: key, IsPrimary: key == cover})
	}
	return v, nil
}

func vehicleError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		appErr   *apperrors.AppError
		inUse    *postgres.VehicleInUseError
		capacity *postgres.VehicleCapacityError
	)
	switch {
	case errors.As(err, &appErr):
		response.Error(w, r, appErr)
	case errors.Is(err, postgres.ErrVehicleNotFound):
		response.Error(w, r, apperrors.ErrNotFound)
	case errors.Is(err, postgres.ErrVehicleReplacement):
		response.Error(w, r, apperrors.New("VALIDATION", "Оберіть інше авто для заміни", 400))
	case errors.As(err, &inUse):
		response.Error(w, r, apperrors.New("VEHICLE_IN_USE",
			"Авто призначене на майбутні рейси. Оберіть заміну", 409).WithDetails(map[string]any{"dates": inUse.Dates}))
	case errors.As(err, &capacity):
		response.Error(w, r, apperrors.New("VEHICLE_CAPACITY",
			"Заброньовано більше місць, ніж є в авто. Дати: "+strings.Join(capacity.Dates, ", "), 409).
			WithDetails(map[string]any{"dates": capacity.Dates}))
	default:
		response.Error(w, r, apperrors.ErrInternal)
	}
}

func (h *Handlers) CreateCarrierVehicle(w http.ResponseWriter, r *http.Request) {
	p, err := h.requireCarrierProvider(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	var req carrierVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	v, err := h.vehicleFromReq(req, nil)
	if err != nil {
		vehicleError(w, r, err)
		return
	}
	v.ProviderID = p.ID
	id, err := h.Carriers.CreateVehicle(r.Context(), v)
	if err != nil {
		h.Log.Error("create carrier vehicle failed", "error", err)
		vehicleError(w, r, err)
		return
	}
	response.JSON(w, r, 201, map[string]any{"id": id})
}

// ownVehicle повертає провайдера та його не архівне авто з {id}.
func (h *Handlers) ownVehicle(r *http.Request) (*domain.Provider, *domain.CarrierVehicle, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return nil, nil, apperrors.ErrValidation
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		return nil, nil, apperrors.ErrInternal
	}
	if p == nil {
		return nil, nil, apperrors.ErrCarrierProfileReq
	}
	items, err := h.Carriers.ListVehicles(r.Context(), p.ID)
	if err != nil {
		return nil, nil, apperrors.ErrInternal
	}
	for i := range items {
		if items[i].ID == id {
			return p, &items[i], nil
		}
	}
	return nil, nil, apperrors.ErrNotFound
}

func (h *Handlers) UpdateCarrierVehicle(w http.ResponseWriter, r *http.Request) {
	_, current, err := h.ownVehicle(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	var req carrierVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	v, err := h.vehicleFromReq(req, current)
	if err == nil {
		err = h.Carriers.UpdateVehicle(r.Context(), v)
	}
	if err != nil {
		vehicleError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}

func (h *Handlers) archiveVehicle(w http.ResponseWriter, r *http.Request, replacementID int64) {
	p, v, err := h.ownVehicle(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	if err := h.Carriers.ArchiveVehicle(r.Context(), p.ID, v.ID, replacementID); err != nil {
		vehicleError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "archived"})
}

// DeleteCarrierVehicle — архівація без заміни.
func (h *Handlers) DeleteCarrierVehicle(w http.ResponseWriter, r *http.Request) {
	h.archiveVehicle(w, r, 0)
}

func (h *Handlers) ArchiveCarrierVehicle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReplacementID int64 `json:"replacement_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	h.archiveVehicle(w, r, req.ReplacementID)
}
