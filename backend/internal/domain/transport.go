package domain

import "time"

type TransportListing struct {
	ID                 int64                `json:"id"`
	ProviderID         int64                `json:"provider_id"`
	Kind               string               `json:"kind"`
	CompanyName        string               `json:"company_name"`
	DriverNames        string               `json:"driver_names"`
	VehicleBrand       string               `json:"vehicle_brand"`
	VehiclePhotoURL    string               `json:"vehicle_photo_url,omitempty"`
	Phone              string               `json:"phone,omitempty"`
	Email              string               `json:"email,omitempty"`
	Telegram           string               `json:"telegram,omitempty"`
	Whatsapp           string               `json:"whatsapp,omitempty"`
	Viber              string               `json:"viber,omitempty"`
	PriceAmount        float64              `json:"price_amount"`
	PriceCurrency      string               `json:"price_currency"`
	PriceUnit          string               `json:"price_unit"` // seat | vehicle
	SeatsTotal         int                  `json:"seats_total"`
	ParcelsAccepted    bool                 `json:"parcels_accepted"`
	ParcelsTerms       string               `json:"parcels_terms,omitempty"`
	DepartTime         string               `json:"depart_time"`
	ArriveTimeApprox   string               `json:"arrive_time_approx,omitempty"`
	Status             string               `json:"status"`
	CreatedAt          time.Time            `json:"created_at,omitempty"`
	UpdatedAt          time.Time            `json:"updated_at,omitempty"`
	Stops              []TransportStop      `json:"stops,omitempty"`
	Departures         []TransportDeparture `json:"departures,omitempty"`
	ProviderName       string               `json:"provider_name,omitempty"`
	ProviderSlug       string               `json:"provider_slug,omitempty"`
	ContactsUnlocked   bool                 `json:"contacts_unlocked,omitempty"`
	CarrierType        string               `json:"carrier_type,omitempty"`
	VerifiedUkrainian  bool                 `json:"verified_ukrainian,omitempty"`
	SubscriptionActive bool                 `json:"subscription_active,omitempty"`
	Description        string               `json:"description,omitempty"`
	SeatsAvailable     *int                 `json:"seats_available,omitempty"`

	// Segment — ділянка, якої стосується ціна у списку за парою міст; nil — весь маршрут.
	Segment *TransportReviewRoute `json:"segment,omitempty"`
	// SegmentStops — зупинки виїзду для посилання з такого списку; лише для пошуку за обома містами.
	SegmentStops *TransportSegmentStops `json:"segment_stops,omitempty"`

	// NextDepartureID — найближчий виїзд, з якого взято ціну, час, тип поїздки й посилки в публічних списках.
	NextDepartureID int64   `json:"next_departure_id,omitempty"`
	TripType        *string `json:"trip_type,omitempty"`     // nil — не вказано
	TakesParcels    *bool   `json:"takes_parcels,omitempty"` // nil — не вказано

	// Нова модель; назовні віддає лише кабінет. Fares=nil під час збереження — тарифи не змінюються.
	Terms TransportTerms  `json:"-"`
	Fares []TransportFare `json:"-"`

	// Стан модерації; назовні віддає лише кабінет і модератор.
	RejectReason string `json:"-"`
	Revision     int    `json:"-"`
	// Moderated — чи діє модерація: без неї надісланий рейс публікується одразу. Лише для збереження.
	Moderated bool `json:"-"`
	// Confirmed — перевізник підтвердив, що зміна зачепить бронювання. Лише для збереження.
	Confirmed bool `json:"-"`
	// Customized — майбутні виїзди, змінені окремо; лише для модератора.
	Customized []TransportDepartureDetails `json:"-"`
}

type TransportStop struct {
	ID          int64  `json:"id,omitempty"`
	ListingID   int64  `json:"listing_id,omitempty"`
	CityID      int64  `json:"city_id"`
	CityName    string `json:"city_name,omitempty"`
	CitySlug    string `json:"city_slug,omitempty"`
	CountryName string `json:"country_name,omitempty"`
	SortOrder   int    `json:"sort_order"`

	// Details=nil: у відповіді полів немає, а під час збереження наявні значення зберігаються.
	*TransportStopDetails
}

type TransportDeparture struct {
	ID        int64  `json:"id,omitempty"`
	ListingID int64  `json:"listing_id,omitempty"`
	DepartOn  string `json:"depart_on"`
	ArriveOn  string `json:"arrive_on,omitempty"`
	SeatsLeft *int   `json:"seats_left,omitempty"`
	Status    string `json:"-"` // scheduled | cancelled
	// Restore — повернути скасований виїзд; лише в запиті на збереження.
	Restore bool `json:"restore,omitempty"`
}

// TransportRoutePair — пара slug міст; прямий і зворотний маршрути — різні пари.
type TransportRoutePair struct {
	From string
	To   string
}

type TransportRouteCity struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	CountryCode string `json:"country_code,omitempty"`
}

// TransportRoutePrice — мінімум для однієї пари «валюта + одиниця тарифу».
type TransportRoutePrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Unit     string  `json:"unit"`
}

type TransportPopularRoute struct {
	From   TransportRouteCity    `json:"from"`
	To     TransportRouteCity    `json:"to"`
	Prices []TransportRoutePrice `json:"prices"`
}

type TransportReviewRoute struct {
	From TransportRouteCity `json:"from"`
	To   TransportRouteCity `json:"to"`
}

// TransportReview — публічний відгук пасажира про перевізника.
type TransportReview struct {
	ID         int64                 `json:"id"`
	AuthorName string                `json:"author_name"`
	Initials   string                `json:"initials"`
	Route      *TransportReviewRoute `json:"route"`
	Body       string                `json:"body"`
	Rating     *int                  `json:"rating"`
	CreatedAt  time.Time             `json:"created_at"`

	// Імʼя з акаунта: з нього будується AuthorName, назовні не віддається.
	AuthorFirstName string `json:"-"`
	AuthorLastName  string `json:"-"`
}

// ModeratedTransportReview — відгук у черзі модератора: з повним імʼям автора і бронюванням.
type ModeratedTransportReview struct {
	ID           int64                 `json:"id"`
	Status       string                `json:"status"`
	Rating       int                   `json:"rating"`
	Body         string                `json:"body"`
	RejectReason string                `json:"reject_reason"`
	Revision     int                   `json:"revision"`
	AuthorName   string                `json:"author_name"`
	AuthorLogin  string                `json:"author_login"`
	CarrierName  string                `json:"carrier_name"`
	CarrierSlug  string                `json:"carrier_slug"`
	Route        *TransportReviewRoute `json:"route"`
	// Booking — nil, якщо поїздку не підтверджено (старий відгук) або бронювання видалено разом із рейсом.
	Booking   *ModeratedReviewBooking `json:"booking"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type ModeratedReviewBooking struct {
	ID       int64  `json:"id"`
	Status   string `json:"status"`
	DepartOn string `json:"depart_on"`
}
