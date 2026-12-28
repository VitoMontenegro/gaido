package domain

import "time"

// BusinessCategory — категорія бізнесу у відповідях каталогу.
type BusinessCategory struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// BusinessContacts — контакти бізнесу. У відкриті відповіді не потрапляють.
type BusinessContacts struct {
	Phone     string
	Email     string
	Telegram  string
	Whatsapp  string
	Viber     string
	Instagram string
	Facebook  string
	Website   string
}

// Map повертає контакти за ключами contact_channels.
func (c BusinessContacts) Map() map[string]string {
	return map[string]string{
		"phone": c.Phone, "email": c.Email, "telegram": c.Telegram, "whatsapp": c.Whatsapp,
		"viber": c.Viber, "instagram": c.Instagram, "facebook": c.Facebook, "website": c.Website,
	}
}

// CategoryWithCount — категорія з кількістю видимих бізнесів.
type CategoryWithCount struct {
	ServiceCategory
	Count int `json:"count"`
}

// CategoryGroup — група категорій на головній /servis/.
type CategoryGroup struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	IconKey   string `json:"icon_key"`
	SortOrder int    `json:"sort_order"`
	// Path — адреса сторінки всередині /servis.
	Path string `json:"path"`
	// Count — кількість унікальних бізнесів: бізнес у двох категоріях групи рахується один раз.
	Count      int                 `json:"count"`
	Categories []CategoryWithCount `json:"categories"`
}

// CategoryGroupPath — адреса групи. Група з однієї категорії веде на чинну сторінку категорії.
func CategoryGroupPath(slug string, categories []CategoryWithCount) string {
	if len(categories) == 1 {
		return "/" + categories[0].Slug
	}
	return "/" + slug
}

// ReservedServiceSlugs — перші сегменти адрес /servis/, зайняті сторінками.
// Slug категорій і груп не можуть із ними збігатися. Виняток — категорія legal:
// вона співіснує з адресами документів /legal/<документ>.
var ReservedServiceSlugs = []string{
	"provider", "vakansii", "forum", "katalog", "vidhuky", "account", "admin", "moderator",
	"login", "register", "forgot-password", "reset-password", "legal", "discover",
	"guides", "guide", "search", "map", "journal", "excursion", "downloads", "deploy",
}

// BusinessCard — картка каталогу: один бізнес, один рядок.
type BusinessCard struct {
	ID              int64            `json:"id"`
	Slug            string           `json:"slug"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	CoverURL        string           `json:"cover_url"`
	Category        BusinessCategory `json:"category"`
	CityName        string           `json:"city_name"`
	CitySlug        string           `json:"city_slug"`
	CountryName     string           `json:"country_name"`
	CountrySlug     string           `json:"country_slug"`
	IsVerified      bool             `json:"is_verified"`
	IsOnline        bool             `json:"is_online"`
	JobsCount       int              `json:"jobs_count"`
	DistanceKm      *float64         `json:"distance_km"`
	RatingAvg       float64          `json:"rating_avg"`
	RatingCount     int              `json:"rating_count"`
	ContactChannels []string         `json:"contact_channels"`

	Contacts        BusinessContacts `json:"-"`
	HasSubscription bool             `json:"-"`
}

const (
	MapPrecisionExact       = "exact"
	MapPrecisionApproximate = "approximate"
	MapPrecisionCity        = "city"
)

// BusinessMapPoint — точка бізнесу на карті. PointID = 0, коли бізнес не має адреси
// і показаний у центрі міста.
type BusinessMapPoint struct {
	PointID     int64            `json:"point_id"`
	BusinessID  int64            `json:"business_id"`
	Slug        string           `json:"slug"`
	Name        string           `json:"name"`
	Category    BusinessCategory `json:"category"`
	Label       string           `json:"label"`
	CityName    string           `json:"city_name"`
	CitySlug    string           `json:"city_slug"`
	CountryName string           `json:"country_name"`
	CountrySlug string           `json:"country_slug"`
	IsVerified  bool             `json:"is_verified"`
	Lat         float64          `json:"lat"`
	Lng         float64          `json:"lng"`
	Precision   string           `json:"precision"`
}

// BusinessProfile — дані бізнесу, яких немає в самому providers.
type BusinessProfile struct {
	Photos         []string
	Category       *BusinessCategory
	CityID         *int64
	CityName       string
	CitySlug       string
	Formats        []string
	OfferingID     int64
	OfferingStatus string
	IsVisible      bool
}

// BusinessCategoryCity — місто, в якому є бізнеси категорії.
type BusinessCategoryCity struct {
	CategorySlug string
	CitySlug     string
	CityName     string
	UpdatedAt    time.Time
}
