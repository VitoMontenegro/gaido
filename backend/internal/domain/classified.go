package domain

import "time"

const (
	ClassifiedStatusPending   = "pending"
	ClassifiedStatusPublished = "published"
	ClassifiedStatusRejected  = "rejected"
	ClassifiedStatusArchived  = "archived"
)

const (
	ClassifiedRubricSeek = "seek"
	ClassifiedRubricGive = "give"
	ClassifiedRubricSell = "sell"
)

const (
	ClassifiedMaxPhotos  = 5
	ClassifiedDailyLimit = 3
)

func ValidClassifiedStatus(s string) bool {
	switch s {
	case ClassifiedStatusPending, ClassifiedStatusPublished, ClassifiedStatusRejected, ClassifiedStatusArchived:
		return true
	}
	return false
}

func ValidClassifiedRubric(s string) bool {
	return s == ClassifiedRubricSeek || s == ClassifiedRubricGive || s == ClassifiedRubricSell
}

type ClassifiedCategory struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Classified — оголошення дошки «Шукаю / Дарую / Продам».
// Контакти у відкриті відповіді не потрапляють.
type Classified struct {
	ID          int64              `json:"id"`
	Slug        string             `json:"slug"`
	Rubric      string             `json:"rubric"`
	Category    ClassifiedCategory `json:"category"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	// Price і Currency заповнені лише в рубриці sell.
	Price       *float64   `json:"price"`
	Currency    *string    `json:"currency"`
	CityID      *int64     `json:"city_id,omitempty"`
	CityName    string     `json:"city_name"`
	CitySlug    string     `json:"city_slug"`
	Photos      []string   `json:"photos"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	ExpiresAt   *time.Time `json:"expires_at"`

	Author               ClassifiedAuthor `json:"author"`
	RecommendationsCount int              `json:"recommendations_count"`
	// IsRecommended і IsOwn — для поточного відвідувача.
	IsRecommended   bool     `json:"is_recommended"`
	IsOwn           bool     `json:"is_own"`
	ContactChannels []string `json:"contact_channels"`

	UserID       int64     `json:"-"`
	AuthorLogin  string    `json:"-"`
	ContactText  string    `json:"-"`
	ContactURL   string    `json:"-"`
	RejectReason string    `json:"-"`
	Revision     int       `json:"-"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
	IsVisible    bool      `json:"-"`
}

// ClassifiedAuthor — усе, що відвідувачі бачать про автора: імʼя без прізвища.
type ClassifiedAuthor struct {
	Name string `json:"name"`
}
