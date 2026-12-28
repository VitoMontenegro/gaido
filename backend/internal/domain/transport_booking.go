package domain

import "time"

type TransportBooking struct {
	ID             int64     `json:"id"`
	ListingID      int64     `json:"listing_id"`
	DepartureID    *int64    `json:"departure_id,omitempty"`
	UserID         int64     `json:"user_id,omitempty"`
	ProviderID     int64     `json:"provider_id,omitempty"`
	Seats          int       `json:"seats"`
	PassengerName  string    `json:"passenger_name"`
	PassengerPhone string    `json:"passenger_phone"`
	PassengerEmail string    `json:"passenger_email,omitempty"`
	Comment        string    `json:"comment,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
	DepartOn       string    `json:"depart_on,omitempty"`
	ListingTitle   string    `json:"listing_title,omitempty"`
	RouteLabel     string    `json:"route_label,omitempty"`
	PriceAmount    float64   `json:"price_amount,omitempty"`
	PriceCurrency  string    `json:"price_currency,omitempty"`
	PriceUnit      string    `json:"price_unit,omitempty"`
	ProviderName   string    `json:"provider_name,omitempty"`
	ProviderSlug   string    `json:"provider_slug,omitempty"`

	// Ділянка пасажира. Під час створення без зупинок бронюється весь маршрут.
	// Ціна й міста — на момент бронювання; місця й місцевий час — за чинним розкладом виїзду.
	FromStopID  *int64 `json:"from_stop_id,omitempty"`
	ToStopID    *int64 `json:"to_stop_id,omitempty"`
	FromPlace   string `json:"from_place,omitempty"`
	ToPlace     string `json:"to_place,omitempty"`
	BoardLocal  string `json:"board_local,omitempty"`
	AlightLocal string `json:"alight_local,omitempty"`

	// CanReview і Review заповнені лише для самого пасажира.
	CanReview bool                    `json:"can_review,omitempty"`
	Review    *TransportBookingReview `json:"review,omitempty"`
}

// TransportBookingReview — власний відгук пасажира за бронюванням.
type TransportBookingReview struct {
	ID           int64  `json:"id"`
	Rating       int    `json:"rating"`
	Body         string `json:"body"`
	Status       string `json:"status"`
	RejectReason string `json:"reject_reason,omitempty"`
}
