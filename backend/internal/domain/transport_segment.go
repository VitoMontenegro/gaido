package domain

// TransportTripStop — зупинка конкретного виїзду. Час місцевий: YYYY-MM-DDTHH:MM, порожній — невідомий.
type TransportTripStop struct {
	ID           int64  `json:"id"`
	CityID       int64  `json:"city_id"`
	CityName     string `json:"city_name"`
	CitySlug     string `json:"city_slug"`
	CountryName  string `json:"country_name"`
	Place        string `json:"place"`
	PlaceDetails string `json:"place_details"`
	Timezone     string `json:"timezone"`
	ArriveLocal  string `json:"arrive_local"`
	DepartLocal  string `json:"depart_local"`
	TimeApprox   bool   `json:"time_approx"`
	Boarding     bool   `json:"boarding"`
	Alighting    bool   `json:"alighting"`
	IsTransfer   bool   `json:"is_transfer"`
	TransferNote string `json:"transfer_note"`
}

// TransportSegment — ділянка пасажира в межах одного виїзду.
type TransportSegment struct {
	FromStopID int64 `json:"from_stop_id"`
	ToStopID   int64 `json:"to_stop_id"`
	// BoardOn — місцева дата посадки; якщо BoardTimeUnknown, це дата виїзду рейсу («час уточнюйте»).
	BoardOn          string `json:"board_on"`
	BoardTimeUnknown bool   `json:"board_time_unknown"`
	// DurationMinutes=nil — час посадки або висадки невідомий.
	DurationMinutes *int `json:"duration_minutes"`
	Transfers       int  `json:"transfers"`
	// Fare=nil — «Уточнити ціну у перевізника».
	Fare *TransportRoutePrice `json:"fare"`
}

// TransportTripVehicle — автомобіль виїзду; Seats — загальна місткість, а не залишок місць.
type TransportTripVehicle struct {
	Type   string   `json:"type"`
	Brand  string   `json:"brand"`
	Model  string   `json:"model"`
	Year   *int     `json:"year"`
	Seats  int      `json:"seats"`
	Photos []string `json:"photos"`
}

type TransportTripCarrier struct {
	ProviderID       int64  `json:"provider_id"`
	Name             string `json:"name"`
	Slug             string `json:"slug"`
	CarrierType      string `json:"carrier_type"`
	ExperienceYears  int    `json:"experience_years"`
	ExperienceMonths int    `json:"experience_months"`
	// DocumentsComplete — значок «Перевірений перевізник».
	DocumentsComplete bool `json:"documents_complete"`
}

// TransportTripInfo — спільне для картки пошуку та сторінки маршруту. Контактів тут немає.
type TransportTripInfo struct {
	RideID       int64                `json:"ride_id"`
	DepartureID  int64                `json:"departure_id"`
	DepartOn     string               `json:"depart_on"`
	Carrier      TransportTripCarrier `json:"carrier"`
	Vehicle      TransportTripVehicle `json:"vehicle"`
	DriversCount *int                 `json:"drivers_count"`
	TripType     *string              `json:"trip_type"`     // null — ще не вказано
	TakesParcels *bool                `json:"takes_parcels"` // null — ще не вказано
	ExtraInfo    string               `json:"extra_info"`
}

// TransportSearchItem — картка результату пошуку за ділянкою.
type TransportSearchItem struct {
	TransportTripInfo
	Segment TransportSegment  `json:"segment"`
	From    TransportTripStop `json:"from"`
	To      TransportTripStop `json:"to"`
	// FullRoute — кінцеві міста рейсу; nil, якщо пасажир їде весь маршрут.
	FullRoute *TransportReviewRoute `json:"full_route"`
}

// TransportTrip — повний маршрут виїзду; Segment=nil — ділянку не обрано.
type TransportTrip struct {
	TransportTripInfo
	Stops   []TransportTripStop `json:"stops"`
	Segment *TransportSegment   `json:"segment"`
	// FullFare — тариф «перша → остання зупинка»; nil — «Уточнити ціну у перевізника».
	FullFare *TransportRoutePrice `json:"full_fare"`
}

// TransportSegmentStops — зупинки посадки й висадки одного виїзду.
type TransportSegmentStops struct {
	FromStopID int64 `json:"from_stop_id"`
	ToStopID   int64 `json:"to_stop_id"`
}

// TransportCatalogTrip — умови рейсу в картці перевізника: найближчий виїзд із такими умовами.
type TransportCatalogTrip struct {
	RideID       int64              `json:"ride_id"`
	DepartureID  int64              `json:"departure_id"`
	DepartOn     string             `json:"depart_on"`
	From         TransportRouteCity `json:"from"`
	To           TransportRouteCity `json:"to"`
	TripType     *string            `json:"trip_type"`     // null — ще не вказано
	TakesParcels *bool              `json:"takes_parcels"` // null — ще не вказано
	ExtraInfo    string             `json:"extra_info"`
}
