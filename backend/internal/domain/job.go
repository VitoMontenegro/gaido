package domain

import "time"

const (
	JobStatusPublished = "published"
	JobStatusClosed    = "closed"
	JobStatusArchived  = "archived"
)

const (
	JobFormatOffice = "office"
	JobFormatRemote = "remote"
	JobFormatHybrid = "hybrid"
)

// Терміни однакові для вакансій і оголошень форуму.
const (
	ListingTermDays     = 30
	ListingReminderDays = 3
)

// Job — вакансія. Контакти у відкриті відповіді не потрапляють.
type Job struct {
	ID         int64             `json:"id"`
	Slug       string            `json:"slug"`
	ProviderID *int64            `json:"provider_id,omitempty"`
	Title      string            `json:"title"`
	Company    string            `json:"company"`
	Category   *BusinessCategory `json:"category"`
	CityID     *int64            `json:"city_id,omitempty"`
	CityName   string            `json:"city_name"`
	CitySlug   string            `json:"city_slug"`
	RegionID   *int64            `json:"region_id,omitempty"`
	// CountryID і CountryName — країна кандидатів на віддалену роботу; порожньо — без обмежень.
	CountryID      *int64    `json:"country_id,omitempty"`
	CountryName    string    `json:"country_name"`
	CountrySlug    string    `json:"-"`
	WorkFormat     string    `json:"work_format"`
	Description    string    `json:"description"`
	Requirements   string    `json:"requirements"`
	Conditions     string    `json:"conditions"`
	ScheduleText   string    `json:"schedule_text"`
	SalaryText     string    `json:"salary_text"`
	Language       string    `json:"language"`
	EmploymentType string    `json:"employment_type"`
	Status         string    `json:"status"`
	PublishedAt    time.Time `json:"published_at"`
	ExpiresAt      time.Time `json:"expires_at"`

	Business        *JobBusiness `json:"business"`
	ContactChannels []string     `json:"contact_channels"`

	ContactText      string           `json:"-"`
	ContactURL       string           `json:"-"`
	BusinessContacts BusinessContacts `json:"-"`
	OwnerUserID      int64            `json:"-"`
	HasSubscription  bool             `json:"-"`
	IsVisible        bool             `json:"-"`
}

// JobBusiness — бізнес, що розмістив вакансію.
type JobBusiness struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	IsVerified bool   `json:"is_verified"`
}

// ExpiryReminder — запис, термін якого спливає; власнику вже створено сповіщення.
type ExpiryReminder struct {
	ID        int64
	Title     string
	ExpiresAt time.Time
	UserID    int64
	Email     string
	FirstName string
}
