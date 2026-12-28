package domain

import "encoding/json"

// TransportDepartureDetails — виїзд у кабінеті перевізника і в модератора: з власним розкладом, умовами й тарифами.
// Дні зупинок рахуються від дати виїзду, FromOrder і ToOrder тарифів — за SortOrder його зупинок.
type TransportDepartureDetails struct {
	ID         int64  `json:"id"`
	ListingID  int64  `json:"-"`
	DepartOn   string `json:"depart_on"`
	Status     string `json:"status"`
	Customized bool   `json:"customized"`
	// Departed — автобус із пасажирами вже вирушив: змінити чи скасувати виїзд не можна.
	Departed bool `json:"departed"`
	// Bookings — кількість активних бронювань.
	Bookings int `json:"bookings"`
	TransportTerms
	Stops []TransportStop `json:"stops"`
	Fares []TransportFare `json:"fares"`
}

// TransportDepartureChange — нові умови, розклад і тарифи виїзду DepartureID, а з Following — і наступних.
type TransportDepartureChange struct {
	DepartureID int64
	Following   bool
	// Confirmed — перевізник знає, що зміна зачепить бронювання.
	Confirmed bool
	Moderated bool
	Terms     TransportTerms
	Stops     []TransportStop
	Fares     []TransportFare
}

// Типи сповіщень про перевезення.
const (
	NoticeTransportBookingCancelled    = "TRANSPORT_BOOKING_CANCELLED"
	NoticeTransportBookingChanged      = "TRANSPORT_BOOKING_CHANGED"
	NoticeTransportRidePublished       = "TRANSPORT_RIDE_PUBLISHED"
	NoticeTransportRideNeedsChanges    = "TRANSPORT_RIDE_NEEDS_CHANGES"
	NoticeTransportRideCancelled       = "TRANSPORT_RIDE_CANCELLED"
	NoticeTransportDeparturesCancelled = "TRANSPORT_DEPARTURES_CANCELLED"
)

// TransportNotice — вміст сповіщення; дати — YYYY-MM-DD, моменти — YYYY-MM-DDTHH:MM за місцевим часом.
type TransportNotice struct {
	RideID  int64  `json:"ride_id"`
	Route   string `json:"route"`
	Carrier string `json:"carrier,omitempty"`
	// Date — день посадки пасажира до зміни.
	Date     string                  `json:"date,omitempty"`
	Dates    []string                `json:"dates,omitempty"`
	Bookings int                     `json:"bookings,omitempty"`
	Reason   string                  `json:"reason,omitempty"`
	Changes  []TransportNoticeChange `json:"changes,omitempty"`
}

// TransportNoticeChange — Field: board | alight | from_place | to_place | vehicle.
type TransportNoticeChange struct {
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

// TransportNoticeMail — лист із черги.
type TransportNoticeMail struct {
	NotificationID int64
	UserID         int64
	Type           string
	Payload        json.RawMessage
}

type TransportNoticeSettings struct {
	ModerationEmail   bool `json:"moderation_email"`
	CancellationEmail bool `json:"cancellation_email"`
}

// TransportDateBookings — скільки активних бронювань зачіпає зміна на цю дату виїзду.
type TransportDateBookings struct {
	Date     string `json:"date"`
	Bookings int    `json:"bookings"`
}
