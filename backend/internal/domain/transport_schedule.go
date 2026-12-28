package domain

import "encoding/json"

// TransportMaxDay — найбільший зсув зупинки в днях від дати старту.
const TransportMaxDay = 30

const (
	TransportDepartureScheduled = "scheduled"
	TransportDepartureCancelled = "cancelled"
)

// Optional відрізняє поле, якого немає в запиті (Set=false), від явного null.
type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set, o.Value = true, nil
	return json.Unmarshal(b, &o.Value)
}

func (o Optional[T]) MarshalJSON() ([]byte, error) { return json.Marshal(o.Value) }

// TransportTerms — умови поїздки, що копіюються на кожен виїзд.
// Під час збереження поля з Set=false лишаються без змін.
type TransportTerms struct {
	TripType     Optional[string] `json:"trip_type"`     // regular | occasional | null — ще не вказано
	TakesParcels Optional[bool]   `json:"takes_parcels"` // null — ще не вказано
	ExtraInfo    Optional[string] `json:"extra_info"`
	DriversCount Optional[int]    `json:"drivers_count"`
	VehicleID    Optional[int64]  `json:"vehicle_id"`
}

// TransportStopDetails — місце, розклад і правила зупинки. Час місцевий, HH:MM; порожній — невідомий.
type TransportStopDetails struct {
	Place        string `json:"place"`
	PlaceDetails string `json:"place_details"`
	Timezone     string `json:"timezone,omitempty"` // лише для читання: визначається за містом
	ArriveDay    *int   `json:"arrive_day"`
	ArriveTime   string `json:"arrive_time"`
	DepartDay    *int   `json:"depart_day"`
	DepartTime   string `json:"depart_time"`
	TimeApprox   bool   `json:"time_approx"`
	Boarding     bool   `json:"boarding"`
	Alighting    bool   `json:"alighting"`
	IsTransfer   bool   `json:"is_transfer"`
	TransferNote string `json:"transfer_note"`
}

// TransportFare — тариф ділянки між зупинками з порядком FromOrder і ToOrder.
// Amount=nil — «Уточнити ціну у перевізника».
type TransportFare struct {
	FromOrder  int      `json:"from_order"`
	ToOrder    int      `json:"to_order"`
	FromStopID int64    `json:"from_stop_id,omitempty"`
	ToStopID   int64    `json:"to_stop_id,omitempty"`
	Amount     *float64 `json:"amount"`
	Currency   string   `json:"currency"`
	Unit       string   `json:"unit"`
}
