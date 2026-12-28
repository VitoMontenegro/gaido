package handlers

import (
	"cmp"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

const (
	transportSearchDefaultLimit = 20
	transportSearchMaxLimit     = 100
	transportPassengersMax      = 100
)

// errTransportSegment — обраної ділянки вже немає. Повний рейс замість неї не підставляємо.
var errTransportSegment = apperrors.New("SEGMENT_UNAVAILABLE",
	"Ця ділянка маршруту змінилася або вже недоступна. Поверніться до пошуку", http.StatusConflict)

func transportFieldError(field, message string) *apperrors.AppError {
	return transportInvalid(message).WithDetails(map[string]string{"field": field})
}

// transportPassengers — кількість пасажирів із запиту; без параметра — один.
func transportPassengers(q url.Values) (int, *apperrors.AppError) {
	raw := strings.TrimSpace(q.Get("passengers"))
	if raw == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > transportPassengersMax {
		return 0, transportFieldError("passengers", "Вкажіть кількість пасажирів — ціле число від 1")
	}
	return n, nil
}

type transportSearchFilter struct {
	departFrom, departTo string // HH:MM, місцевий час посадки
	transfers            string // "" | direct | transfer
	providerID           int64
	sort                 string // departure | duration | price
}

func parseTransportSearchFilter(q url.Values) (transportSearchFilter, *apperrors.AppError) {
	f := transportSearchFilter{
		departFrom: strings.TrimSpace(q.Get("depart_from")), departTo: strings.TrimSpace(q.Get("depart_to")),
		transfers: q.Get("transfers"), sort: q.Get("sort"),
	}
	for _, field := range []struct {
		name  string
		value *string
	}{{"depart_from", &f.departFrom}, {"depart_to", &f.departTo}} {
		if *field.value == "" {
			continue
		}
		at, err := time.Parse("15:04", *field.value)
		if err != nil {
			return f, transportFieldError(field.name, "Вкажіть час у форматі ГГ:ХХ")
		}
		*field.value = at.Format("15:04")
	}
	if !slices.Contains([]string{"", "direct", "transfer"}, f.transfers) {
		return f, transportFieldError("transfers", "Невідомий фільтр пересадок")
	}
	if f.sort == "" {
		f.sort = "departure"
	}
	if !slices.Contains([]string{"departure", "duration", "price"}, f.sort) {
		return f, transportFieldError("sort", "Невідоме сортування")
	}
	if raw := q.Get("provider_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return f, transportFieldError("provider_id", "Невідомий перевізник")
		}
		f.providerID = id
	}
	return f, nil
}

func (f transportSearchFilter) match(item domain.TransportSearchItem) bool {
	if f.providerID > 0 && item.Carrier.ProviderID != f.providerID {
		return false
	}
	if (f.transfers == "direct" && item.Segment.Transfers > 0) || (f.transfers == "transfer" && item.Segment.Transfers == 0) {
		return false
	}
	if f.departFrom == "" && f.departTo == "" {
		return true
	}
	// Рейс із невідомим часом посадки під фільтр часу не підходить.
	_, at, known := strings.Cut(cmp.Or(item.From.DepartLocal, item.From.ArriveLocal), "T")
	return known && (f.departFrom == "" || at >= f.departFrom) && (f.departTo == "" || at <= f.departTo)
}

// sortTransportSegments впорядковує список, уже відсортований за часом посадки.
// Ціни порівнюються лише в межах однієї валюти й одиниці: спершу найчисленніша така група,
// рейси без ціни — в кінці.
func sortTransportSegments(items []domain.TransportSearchItem, by string) {
	switch by {
	case "duration":
		slices.SortStableFunc(items, func(a, b domain.TransportSearchItem) int {
			x, y := a.Segment.DurationMinutes, b.Segment.DurationMinutes
			if x == nil || y == nil {
				return nilLast(x == nil, y == nil)
			}
			return cmp.Compare(*x, *y)
		})
	case "price":
		group := func(p *domain.TransportRoutePrice) string { return p.Unit + " " + p.Currency }
		size := map[string]int{}
		for _, item := range items {
			if item.Segment.Fare != nil {
				size[group(item.Segment.Fare)]++
			}
		}
		slices.SortStableFunc(items, func(a, b domain.TransportSearchItem) int {
			x, y := a.Segment.Fare, b.Segment.Fare
			if x == nil || y == nil {
				return nilLast(x == nil, y == nil)
			}
			gx, gy := group(x), group(y)
			return cmp.Or(cmp.Compare(size[gy], size[gx]), cmp.Compare(gx, gy), cmp.Compare(x.Amount, y.Amount))
		})
	}
}

func nilLast(x, y bool) int {
	switch {
	case x == y:
		return 0
	case x:
		return 1
	}
	return -1
}

type transportSearchCarrier struct {
	ProviderID int64  `json:"provider_id"`
	Name       string `json:"name"`
}

// SearchTransportSegments шукає ділянки A → B всередині одного виїзду за місцевою датою посадки.
func (h *Handlers) SearchTransportSegments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := postgres.TransportSegmentSearch{Date: strings.TrimSpace(q.Get("date"))}
	p.FromCityID, _ = strconv.ParseInt(q.Get("from_city_id"), 10, 64)
	p.ToCityID, _ = strconv.ParseInt(q.Get("to_city_id"), 10, 64)
	passengers, invalid := transportPassengers(q)
	p.Passengers = passengers
	_, dateErr := time.Parse(time.DateOnly, p.Date)
	switch {
	case p.FromCityID <= 0:
		invalid = transportFieldError("from_city_id", "Оберіть місто відправлення")
	case p.ToCityID <= 0:
		invalid = transportFieldError("to_city_id", "Оберіть місто прибуття")
	case p.FromCityID == p.ToCityID:
		invalid = transportFieldError("to_city_id", "Міста відправлення та прибуття мають відрізнятися")
	case dateErr != nil:
		invalid = transportFieldError("date", "Оберіть дату поїздки")
	}
	filter, filterErr := parseTransportSearchFilter(q)
	if invalid == nil {
		invalid = filterErr
	}
	if invalid != nil {
		response.Error(w, r, invalid)
		return
	}
	today, err := h.Transport.CityToday(r.Context(), p.FromCityID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, r, transportFieldError("from_city_id", "Оберіть місто відправлення"))
		return
	}
	if err == nil && p.Date < today {
		response.Error(w, r, transportFieldError("date", "Ця дата вже минула. Оберіть іншу"))
		return
	}
	var found []domain.TransportSearchItem
	if err == nil {
		found, err = h.Transport.SearchSegments(r.Context(), p)
	}
	if err != nil {
		h.Log.Error("transport segment search failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}

	// Список для фільтра — всі перевізники на цю дату, незалежно від обраних фільтрів.
	carriers := []transportSearchCarrier{}
	items := make([]domain.TransportSearchItem, 0, len(found))
	for _, item := range found {
		c := transportSearchCarrier{ProviderID: item.Carrier.ProviderID, Name: item.Carrier.Name}
		if !slices.ContainsFunc(carriers, func(x transportSearchCarrier) bool { return x.ProviderID == c.ProviderID }) {
			carriers = append(carriers, c)
		}
		if filter.match(item) {
			items = append(items, item)
		}
	}
	sortTransportSegments(items, filter.sort)

	total := len(items)
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = transportSearchDefaultLimit
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	start := min(max(offset, 0), total)
	end := min(start+min(limit, transportSearchMaxLimit), total)
	response.JSON(w, r, 200, map[string]any{"items": items[start:end], "total": total, "carriers": carriers})
}

// transportTrip — маршрут виїзду для сторінки рейсу: з обраною ділянкою (fromStop і toStop) або без неї.
// ok=false — відповідь з помилкою вже надіслано.
func (h *Handlers) transportTrip(w http.ResponseWriter, r *http.Request, rideID int64) (trip *domain.TransportTrip, ok bool) {
	q := r.URL.Query()
	passengers, invalid := transportPassengers(q)
	p := postgres.TransportTripParams{RideID: rideID, Passengers: passengers}
	for _, field := range []struct {
		name  string
		value *int64
	}{{"departure_id", &p.DepartureID}, {"fromStop", &p.FromStopID}, {"toStop", &p.ToStopID}} {
		raw := q.Get(field.name)
		if raw == "" {
			continue
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			invalid = transportFieldError(field.name, "Некоректне посилання на рейс")
		}
		*field.value = id
	}
	if invalid == nil && (p.FromStopID > 0) != (p.ToStopID > 0) {
		invalid = transportInvalid("Оберіть зупинку посадки й зупинку висадки")
	}
	if invalid != nil {
		response.Error(w, r, invalid)
		return nil, false
	}
	trip, err := h.Transport.GetTrip(r.Context(), p)
	if errors.Is(err, postgres.ErrTransportSegment) {
		response.Error(w, r, errTransportSegment)
		return nil, false
	}
	if err != nil {
		h.Log.Error("transport trip failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
		return nil, false
	}
	return trip, true
}
