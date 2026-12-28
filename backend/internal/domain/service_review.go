package domain

import "time"

// ServiceReview — опублікований відгук про бізнес або його послугу, яким його бачать відвідувачі.
type ServiceReview struct {
	ID         int64     `json:"id"`
	AuthorName string    `json:"author_name"`
	Initials   string    `json:"initials"`
	AvatarURL  string    `json:"avatar_url"`
	Rating     int       `json:"rating"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`

	ProviderID  int64  `json:"provider_id"`
	ServiceName string `json:"service_name"`
	ServiceSlug string `json:"service_slug"`
	// OfferingTitle — послуга, якої стосується відгук; порожньо, якщо він про бізнес загалом.
	OfferingTitle string `json:"offering_title"`
	// CityName — місто бізнесу: у користувачів міста немає.
	CityName string `json:"city_name"`
	CitySlug string `json:"city_slug"`

	// Імʼя з акаунта: з нього будується AuthorName, назовні не віддається.
	AuthorFirstName string `json:"-"`
	AuthorLastName  string `json:"-"`
}

// OwnServiceReview — відгук у кабінеті автора: зі статусом і причиною відхилення.
type OwnServiceReview struct {
	ID            int64     `json:"id"`
	TargetType    string    `json:"target_type"`
	TargetID      int64     `json:"target_id"`
	ProviderID    int64     `json:"provider_id"`
	ServiceName   string    `json:"service_name"`
	ServiceSlug   string    `json:"service_slug"`
	OfferingTitle string    `json:"offering_title"`
	Rating        int       `json:"rating"`
	Body          string    `json:"body"`
	Status        string    `json:"status"`
	RejectReason  string    `json:"reject_reason"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ModeratedServiceReview — відгук у черзі модератора.
type ModeratedServiceReview struct {
	OwnServiceReview
	Revision    int    `json:"revision"`
	AuthorName  string `json:"author_name"`
	AuthorLogin string `json:"author_login"`
}
