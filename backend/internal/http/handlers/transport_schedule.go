package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

const (
	transportPlaceMax     = 255
	transportNoteMax      = 500
	transportExtraInfoMax = 5000
	transportDriversMax   = 10
	transportFareMax      = 9_999_999_999 // NUMERIC(12,2)
)

var transportCurrencyRe = regexp.MustCompile(`^[A-Z]{3}$`)

func transportInvalid(message string) *apperrors.AppError {
	return apperrors.New("VALIDATION", message, http.StatusBadRequest)
}

// transportListingError відповідає на помилку перевірки або збереження рейсу і повертає надіслану помилку.
func transportListingError(w http.ResponseWriter, r *http.Request, err error) *apperrors.AppError {
	out := apperrors.ErrInternal
	var (
		appErr     *apperrors.AppError
		chronology *postgres.TransportChronologyError
		booked     *postgres.TransportBookedError
		capacity   *postgres.VehicleCapacityError
		confirm    *postgres.TransportConfirmError
	)
	switch {
	case errors.As(err, &appErr):
		out = appErr
	case errors.Is(err, pgx.ErrNoRows):
		out = apperrors.ErrNotFound
	case errors.Is(err, postgres.ErrTransportStop):
		out = transportInvalid("Перевірте зупинки маршруту: зупинка не належить рейсу або порядок повторюється")
	case errors.Is(err, postgres.ErrTransportChronology):
		out = transportInvalid("Час зупинок має зростати за ходом руху з урахуванням часових поясів")
		if errors.As(err, &chronology) {
			out = out.WithDetails(map[string]any{"fields": []tour.FieldError{{Field: fmt.Sprintf("stops.%d.time", chronology.Stop), Message: out.Message}}})
		}
	case errors.Is(err, postgres.ErrTransportStatus):
		out = apperrors.New("RIDE_STATUS", "Ця дія недоступна для рейсу в поточному статусі", http.StatusConflict)
	case errors.Is(err, postgres.ErrTransportRevision):
		out = apperrors.New("RIDE_CHANGED", "Перевізник змінив рейс. Перегляньте нову версію", http.StatusConflict)
	case errors.As(err, &booked):
		out = apperrors.New("RIDE_HAS_BOOKINGS", "Є активні бронювання на "+strings.Join(booked.Dates, ", ")+
			". Спершу скасуйте ці виїзди або бронювання", http.StatusConflict).WithDetails(map[string]any{"dates": booked.Dates})
	case errors.As(err, &confirm):
		out = apperrors.New("RIDE_BOOKINGS_CONFIRM", "Зміна зачепить пасажирів із бронюваннями. Підтвердьте її, і ми їх сповістимо",
			http.StatusConflict).WithDetails(map[string]any{"cancelled": confirm.Cancelled, "changed": confirm.Changed})
	case errors.Is(err, postgres.ErrTransportDeparture):
		out = apperrors.New("DEPARTURE_CLOSED", "Цей виїзд уже скасовано або він відбувся", http.StatusConflict)
	case errors.Is(err, postgres.ErrTransportSeriesRoute):
		out = apperrors.New("DEPARTURE_ROUTE", "У цього виїзду інші зупинки, ніж у рейсі. Змініть лише цей виїзд", http.StatusConflict)
	case errors.As(err, &capacity):
		out = apperrors.New("VEHICLE_CAPACITY", "Заброньовано більше місць, ніж є в авто. Дати: "+strings.Join(capacity.Dates, ", "),
			http.StatusConflict).WithDetails(map[string]any{"dates": capacity.Dates})
	case errors.Is(err, postgres.ErrTransportFarePair):
		out = transportInvalid("Тариф можна вказати один раз і лише для ділянки, де дозволені посадка й висадка")
	case errors.Is(err, postgres.ErrTransportVehicle):
		out = transportInvalid("Оберіть автомобіль зі свого списку")
	}
	response.Error(w, r, out)
	return out
}

// cleanTransportStop перевіряє й нормалізує подробиці зупинки; nil — старий клієнт.
func cleanTransportStop(d *domain.TransportStopDetails) error {
	if d == nil {
		return nil
	}
	d.Place, d.PlaceDetails, d.TransferNote = strings.TrimSpace(d.Place), strings.TrimSpace(d.PlaceDetails), strings.TrimSpace(d.TransferNote)
	if utf8.RuneCountInString(d.Place) > transportPlaceMax || utf8.RuneCountInString(d.PlaceDetails) > transportNoteMax ||
		utf8.RuneCountInString(d.TransferNote) > transportNoteMax {
		return transportInvalid("Опис зупинки задовгий")
	}
	for _, m := range []struct {
		day  *int
		time *string
	}{{d.ArriveDay, &d.ArriveTime}, {d.DepartDay, &d.DepartTime}} {
		*m.time = strings.TrimSpace(*m.time)
		if m.day == nil && *m.time == "" {
			continue
		}
		if m.day == nil || *m.day < 0 || *m.day > domain.TransportMaxDay {
			return transportInvalid("Вкажіть день і час зупинки разом; день — від 0 до 30 від дати старту")
		}
		if _, err := time.Parse("15:04", *m.time); err != nil {
			return transportInvalid("Вкажіть час зупинки у форматі ГГ:ХХ")
		}
	}
	return nil
}

// cleanTransportDates перевіряє дати виїздів: YYYY-MM-DD, не далі ніж за рік.
func cleanTransportDates(dates []string) error {
	last := time.Now().AddDate(1, 0, 1).Format(time.DateOnly)
	for _, d := range dates {
		if _, err := time.Parse(time.DateOnly, d); err != nil {
			return transportInvalid("Вкажіть дату виїзду у форматі РРРР-ММ-ДД")
		}
		if d > last {
			return transportInvalid("Дату виїзду можна додати не далі ніж на рік наперед")
		}
	}
	return nil
}

func cleanTransportTerms(t *domain.TransportTerms) error {
	if v := t.TripType.Value; v != nil && *v != domain.TransportKindRegular && *v != domain.TransportKindOccasional {
		return transportInvalid("Оберіть тип поїздки")
	}
	if v := t.DriversCount.Value; v != nil && (*v < 1 || *v > transportDriversMax) {
		return transportInvalid("Кількість водіїв має бути від 1 до 10")
	}
	if v := t.ExtraInfo.Value; v != nil {
		text := strings.TrimSpace(*v)
		if utf8.RuneCountInString(text) > transportExtraInfoMax {
			return transportInvalid("Додаткова інформація задовга")
		}
		t.ExtraInfo.Value = &text
	}
	return nil
}

func cleanTransportFares(fares []domain.TransportFare) error {
	for i := range fares {
		f := &fares[i]
		if f.Currency = strings.ToUpper(strings.TrimSpace(f.Currency)); f.Currency == "" {
			f.Currency = "EUR"
		}
		if f.Unit == "" {
			f.Unit = domain.TransportPriceUnitSeat
		}
		if !transportCurrencyRe.MatchString(f.Currency) ||
			(f.Unit != domain.TransportPriceUnitSeat && f.Unit != domain.TransportPriceUnitVehicle) {
			return transportInvalid("Перевірте валюту й одиницю тарифу")
		}
		if f.Amount != nil && (math.Round(*f.Amount*100) < 1 || *f.Amount > transportFareMax) {
			return transportInvalid("Вкажіть ціну більшу за нуль або оберіть «Уточнити ціну у перевізника»")
		}
	}
	return nil
}
