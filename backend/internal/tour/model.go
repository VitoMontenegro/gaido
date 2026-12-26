// Package tour — багатоденні збірні тури: організатори, заїзди, категорії, заявки.
//
// Пакет навмисно не залежить від HTTP і від інших репозиторіїв: правила
// (валідація, розклад, місця, статуси) — чисті функції з тестами, SQL — у repo.go.
package tour

import "time"

// Статуси тура (жива, публічна версія).
const (
	StatusDraft     = "DRAFT"
	StatusPending   = "PENDING"
	StatusPublished = "PUBLISHED"
	StatusRejected  = "REJECTED"
)

// Стан неопублікованих змін опублікованого тура (draft_payload).
const (
	ChangesNone     = ""
	ChangesEditing  = "editing"
	ChangesPending  = "pending"
	ChangesRejected = "rejected"
)

// Статуси заїзду.
const (
	DepartureDraft     = "draft"     // додано, ще не надіслано на погодження
	DeparturePending   = "pending"   // на погодженні
	DepartureApproved  = "approved"  // погоджено (видно відвідувачам, якщо тур опубліковано і дата не минула)
	DepartureCancelled = "cancelled" // скасовано організатором
)

// Тип організатора.
const (
	OrganizerOrganization = "organization"
	OrganizerIndividual   = "individual"
)

const (
	OrganizerActive  = "active"
	OrganizerBlocked = "blocked"
)

// Групи категорій. Самі категорії — у довіднику (tour_categories), групи фіксовані.
const (
	GroupMain     = "main" // основні види турів (походи, Каміно, йога, різдвяні…)
	GroupTheme    = "theme"
	GroupAudience = "audience"
	GroupOccasion = "occasion"
	GroupFormat   = "format"
)

// GroupLabels — підписи груп для інтерфейсу.
var GroupLabels = map[string]string{
	GroupMain:     "Види турів",
	GroupTheme:    "Тематика та заняття",
	GroupAudience: "Для кого",
	GroupOccasion: "Привід і сезон",
	GroupFormat:   "Формат і особливості",
}

// GroupOrder — порядок груп у фільтрах.
var GroupOrder = []string{GroupMain, GroupTheme, GroupAudience, GroupOccasion, GroupFormat}

func ValidGroup(g string) bool {
	_, ok := GroupLabels[g]
	return ok
}

// Обмеження.
const (
	MinDurationDays    = 2
	MaxDurationDays    = 60
	MaxParticipantsCap = 500
	MaxDeparturesBatch = 200
	MaxHorizonDays     = 3 * 366
	MaxPartySize       = 100
)

// Currencies — допустимі валюти ціни.
var Currencies = []string{"EUR", "UAH", "USD", "PLN"}

type ProgramDay struct {
	Day         int    `json:"day"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ExtraSection struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Content — розділи картки тура. Для збереження чернетки поля необовʼязкові;
// мінімум для погодження і публікації — у ValidateForSubmit.
// ExtraSections — довільні додаткові розділи («можливість додавати поля»).
type Content struct {
	StartCity       string         `json:"start_city"`    // старт із міста (текстом: місто може бути в іншій країні)
	EndCity         string         `json:"end_city"`      // закінчення в місті
	BookingTerms    string         `json:"booking_terms"` // умови бронювання та оплати
	Summary         string         `json:"summary"`
	DescriptionHTML string         `json:"description_html"`
	Route           string         `json:"route"`
	RoutePoints     []string       `json:"route_points"`
	Program         []ProgramDay   `json:"program"`
	Accommodation   string         `json:"accommodation"`
	Meals           string         `json:"meals"`
	PriceIncludes   []string       `json:"price_includes"`
	PriceExcludes   []string       `json:"price_excludes"`
	NotIncluded     []string       `json:"not_included"`
	PriceNotes      string         `json:"price_notes"`
	Transfer        string         `json:"transfer"`
	Documents       string         `json:"documents"`
	PackingList     []string       `json:"packing_list"`
	Difficulty      string         `json:"difficulty"`
	AgeInfo         string         `json:"age_info"`
	Gallery         []string       `json:"gallery"`
	ExtraSections   []ExtraSection `json:"extra_sections"`
}

// Fields — редагована частина тура. Для опублікованого тура неопубліковані
// правки зберігаються цілком у draft_payload саме в цьому форматі.
type Fields struct {
	Title           string  `json:"title"`
	CountryID       *int64  `json:"country_id"`
	CountryIDs      []int64 `json:"country_ids"`
	MultiCountry    bool    `json:"multi_country"`
	StartCityID     *int64  `json:"start_city_id"`
	Destination     string  `json:"destination"`
	DurationDays    int     `json:"duration_days"`
	Price           float64 `json:"price"`
	Currency        string  `json:"currency"`
	MaxParticipants int     `json:"max_participants"`
	CoverImageURL   string  `json:"cover_image_url"`
	CategoryIDs     []int64 `json:"category_ids"`
	Content         Content `json:"content"`
}

// TourCountry — країна маршруту (порядок = position).
type TourCountry struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type Category struct {
	ID             int64  `json:"id"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	Group          string `json:"group"`
	SortOrder      int    `json:"sort_order"`
	IsActive       bool   `json:"is_active"`
	SEOTitle       string `json:"seo_title"`
	SEODescription string `json:"seo_description"`
	Intro          string `json:"intro"`
	ImageURL       string `json:"image_url"`
	TourCount      int    `json:"tour_count"`
}

type Organizer struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	// PublicName — назва для відвідувачів: у приватних осіб прізвище скорочене.
	PublicName string   `json:"-"`
	About     string    `json:"about"`
	LogoURL   string    `json:"logo_url"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Telegram  string    `json:"telegram"`
	Viber     string    `json:"viber"`
	Whatsapp  string    `json:"whatsapp"`
	Website   string    `json:"website"`
	GuideID   *int64    `json:"guide_id,omitempty"`
	GuideSlug string    `json:"guide_slug,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	TourCount int       `json:"tour_count"`
}

// HasContact — є хоча б один спосіб звʼязку напряму.
func (o *Organizer) HasContact() bool {
	if o == nil {
		return false
	}
	for _, v := range []string{o.Phone, o.Email, o.Telegram, o.Viber, o.Whatsapp, o.Website} {
		if v != "" {
			return true
		}
	}
	return false
}

type Departure struct {
	ID             int64      `json:"id"`
	TourID         int64      `json:"tour_id"`
	StartDate      Date       `json:"start_date"`
	EndDate        Date       `json:"end_date"`
	SeatsAvailable int        `json:"seats_available"`
	SeatsManualAt  *time.Time `json:"seats_manual_at,omitempty"`
	Status         string     `json:"status"`
	SeriesID       string     `json:"series_id,omitempty"`
	BookedCount    int        `json:"booked_count"`
	OpenInquiries  int        `json:"open_inquiries"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Tour — тур із живою (опублікованою) версією полів.
type Tour struct {
	ID          int64  `json:"id"`
	OrganizerID int64  `json:"organizer_id"`
	Slug        string `json:"slug"`
	Status      string `json:"status"`
	Fields
	CountryName   string     `json:"country_name"`
	CountrySlug   string     `json:"country_slug"`
	StartCityName string     `json:"start_city_name"`
	ChangesStatus string     `json:"changes_status"`
	ReviewNote    string     `json:"review_note"`
	SubmittedAt   *time.Time `json:"submitted_at,omitempty"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	ReviewedAt    *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Categories []Category    `json:"categories"`
	Countries  []TourCountry `json:"countries"`
	Departures []Departure   `json:"departures,omitempty"`
	Organizer  *Organizer    `json:"organizer,omitempty"`

	// Агрегати для списків.
	NextDeparture      *Departure `json:"next_departure,omitempty"`
	UpcomingCount      int        `json:"upcoming_count"`
	PendingDepartures  int        `json:"pending_departures"`
	DraftDepartures    int        `json:"draft_departures"`
	HasUnpublished     bool       `json:"has_unpublished_changes"`
	OrganizerName      string     `json:"organizer_name,omitempty"`
	OrganizerPublicName string    `json:"-"`
	OrganizerLogoURL   string     `json:"organizer_logo_url,omitempty"`
	OrganizerUserID    int64      `json:"-"`
	OrganizerStatus    string     `json:"-"`
	draftPayload       []byte
}

// CategorySlugAliases — старі адреси видів турів → актуальний slug (порожнє = увесь каталог).
var CategorySlugAliases = map[string]string{
	"rizdvyani-novorichni": "svyatkovi-tury",
	"fototury":             "",
	"hiking":               "pokhody-velo-sport",
}

func ResolveCategorySlug(slug string) string {
	if next, ok := CategorySlugAliases[slug]; ok {
		return next
	}
	return slug
}

// DraftPayload — сирі неопубліковані правки (для репозиторію/хендлерів).
func (t *Tour) DraftPayload() []byte { return t.draftPayload }

// SetDraftPayload використовується репозиторієм при скануванні.
func (t *Tour) SetDraftPayload(b []byte) { t.draftPayload = b }

// OwnerState — стан тура для кабінету організатора.
//
//	draft     — чернетка (ще не надсилали);
//	pending   — на погодженні;
//	rejected  — відхилено (лишається чернеткою);
//	no_dates  — опубліковано, але немає майбутніх погоджених заїздів: прихований
//	            з каталогу і показується організатору серед чернеток;
//	published — у каталозі.
func OwnerState(status string, upcomingApproved int) string {
	switch status {
	case StatusPending:
		return "pending"
	case StatusRejected:
		return "rejected"
	case StatusPublished:
		if upcomingApproved == 0 {
			return "no_dates"
		}
		return "published"
	default:
		return "draft"
	}
}

// Ролі учасників заявки.
const (
	RoleTourist   = "tourist"
	RoleOrganizer = "organizer"
	RoleAdmin     = "admin"
	RoleSystem    = "system"
)

// Статуси заявки на тур (ті самі коди, що й у CRM гідів).
const (
	InquiryNew        = "new"
	InquiryDiscussing = "discussing"
	InquiryPending    = "pending"
	InquiryBooked     = "booked"
	InquiryDone       = "done"
	InquiryCancelled  = "cancelled"
)

type Inquiry struct {
	ID              int64      `json:"id"`
	TourID          int64      `json:"tour_id"`
	DepartureID     int64      `json:"departure_id"`
	OrganizerID     int64      `json:"organizer_id"`
	TouristUserID   int64      `json:"tourist_user_id"`
	Status          string     `json:"status"`
	PartySize       int        `json:"party_size"`
	SeatsReserved   int        `json:"seats_reserved"`
	Phone           string     `json:"phone"`
	Telegram        string     `json:"telegram"`
	Notes           string     `json:"notes"`
	CancelReason    string     `json:"cancel_reason,omitempty"`
	CancelledBy     string     `json:"cancelled_by,omitempty"`
	FirstReplyAt    *time.Time `json:"first_reply_at,omitempty"`
	ClosedAt        *time.Time `json:"closed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	TourTitle       string     `json:"tour_title"`
	TourSlug        string     `json:"tour_slug"`
	TourStatus      string     `json:"tour_status"`
	TourPrice       float64    `json:"tour_price"`
	TourCurrency    string     `json:"tour_currency"`
	StartDate       Date       `json:"start_date"`
	EndDate         Date       `json:"end_date"`
	SeatsAvailable  int        `json:"seats_available"`
	OrganizerName   string     `json:"organizer_name"`
	OrganizerPublicName string `json:"-"`
	OrganizerUserID int64      `json:"organizer_user_id"`
	TouristName     string     `json:"tourist_name"`
	TouristEmail    string     `json:"tourist_email,omitempty"`
	Unread          int        `json:"unread"`
	PeerLastReadID  int64      `json:"peer_last_read_id"`
	LastMessageAt   *time.Time `json:"last_message_at,omitempty"`
	LastPreview     string     `json:"last_preview,omitempty"`
}

type Message struct {
	ID           int64     `json:"id"`
	InquiryID    int64     `json:"inquiry_id"`
	AuthorUserID *int64    `json:"author_user_id,omitempty"`
	AuthorRole   string    `json:"author_role"`
	AuthorName   string    `json:"author_name,omitempty"`
	Kind         string    `json:"kind"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
}

// SeatLogEntry — журнал змін вільних місць заїзду.
type SeatLogEntry struct {
	ID          int64     `json:"id"`
	DepartureID int64     `json:"departure_id"`
	InquiryID   *int64    `json:"inquiry_id,omitempty"`
	Delta       int       `json:"delta"`
	SeatsAfter  int       `json:"seats_after"`
	Reason      string    `json:"reason"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}
