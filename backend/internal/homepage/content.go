// Package homepage зберігає зміст головної сторінки порталу: блоки, шапку, підвал,
// чернетку та опубліковані версії.
package homepage

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const (
	TypeHero       = "hero"
	TypeTiles      = "tiles"
	TypeAbout      = "about"
	TypeQuote      = "quote"
	TypeAudience   = "audience"
	TypeCollection = "collection"
	TypeReviews    = "reviews"
	TypeJoin       = "join"
	TypeFAQ        = "faq"
)

// Стани плитки. Розділ відкритий, лише якщо його плитка активна.
const (
	TileHidden = "hidden"
	TileSoon   = "soon"
	TileActive = "active"
)

// Джерела підбірок.
const (
	SourceExcursions  = "excursions"
	SourceTours       = "tours"
	SourceRoutes      = "routes"
	SourceSpecialists = "specialists"
)

// sourceSection — розділ, з якого джерело бере записи. Закритий розділ ховає підбірку,
// навіть якщо в самому блоці вказано інший.
var sourceSection = map[string]string{
	SourceExcursions:  SectionGuides,
	SourceTours:       SectionGuides,
	SourceRoutes:      SectionTransport,
	SourceSpecialists: SectionServices,
}

// Розділи сайту, з якими повʼязані плитки, підбірки, кнопки та посилання.
const (
	SectionGuides    = "guides"
	SectionTransport = "transport"
	SectionServices  = "services"
	SectionHotels    = "hotels"
	SectionFlights   = "flights"
	SectionInsurance = "insurance"
)

// Content — усе, що редактор змінює на головній. Порядок блоків і елементів — порядок у масивах.
type Content struct {
	Blocks []Block `json:"blocks"`
	Header Header  `json:"header"`
	Footer Footer  `json:"footer"`
}

type Block struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Visible bool      `json:"visible"`
	Data    BlockData `json:"data"`
}

// BlockData — вміст блока одного типу.
type BlockData interface {
	// clean очищає тексти й перевіряє формат: це потрібно й чернетці.
	clean(v *validator)
	// ready перевіряє, що блок можна показати відвідувачам.
	ready(v *validator)
	// public повертає копію без прихованих елементів і закритих розділів; false — показувати нічого.
	public(closed map[string]bool) (BlockData, bool)
}

func newBlockData(blockType string) BlockData {
	switch blockType {
	case TypeHero:
		return &Hero{}
	case TypeTiles:
		return &Tiles{}
	case TypeAbout:
		return &About{}
	case TypeQuote:
		return &Quote{}
	case TypeAudience:
		return &Audience{}
	case TypeCollection:
		return &Collection{}
	case TypeReviews:
		return &Reviews{}
	case TypeJoin:
		return &Join{}
	case TypeFAQ:
		return &FAQ{}
	}
	return nil
}

func (b *Block) UnmarshalJSON(raw []byte) error {
	var in struct {
		ID      string          `json:"id"`
		Type    string          `json:"type"`
		Visible bool            `json:"visible"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	data := newBlockData(in.Type)
	if data == nil {
		return fmt.Errorf("home block %q: unknown type %q", in.ID, in.Type)
	}
	// Без цієї перевірки пропущене поле data мовчки стерло б вміст блока.
	if len(in.Data) == 0 || bytes.Equal(in.Data, []byte("null")) {
		return fmt.Errorf("home block %q: data is required", in.ID)
	}
	if err := json.Unmarshal(in.Data, data); err != nil {
		return fmt.Errorf("home block %q: %w", in.ID, err)
	}
	*b = Block{ID: in.ID, Type: in.Type, Visible: in.Visible, Data: data}
	return nil
}

type Crop struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Photo — файл (ключ із медіасховища, шлях /images/… або https) і точка фокуса у відсотках.
type Photo struct {
	OriginalURL string `json:"original_url,omitempty"`
	Crop        *Crop  `json:"crop,omitempty"`
	URL         string `json:"url"`
	FocusX      int    `json:"focus_x"`
	FocusY      int    `json:"focus_y"`
}

func (p *Photo) UnmarshalJSON(raw []byte) error {
	type plain Photo
	out := plain{FocusX: 50, FocusY: 50}
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	*p = Photo(out)
	return nil
}

// Image — фото для компʼютера й телефона. Порожнє Mobile.URL означає «таке саме, як для компʼютера».
type Image struct {
	Desktop Photo  `json:"desktop"`
	Mobile  Photo  `json:"mobile"`
	Alt     string `json:"alt"`
}

type Link struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
	Section string `json:"section"`
	Label   string `json:"label"`
	URL     string `json:"url"`
}

type Hero struct {
	Eyebrow string `json:"eyebrow"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Image   Image  `json:"image"`
}

type Tile struct {
	ID          string `json:"id"`
	Section     string `json:"section"`
	State       string `json:"state"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	Icon        string `json:"icon"`
	Badge       string `json:"badge"`
	ButtonLabel string `json:"button_label"`
	URL         string `json:"url"`
	Image       Image  `json:"image"`
}

type Tiles struct {
	Background string `json:"background"`
	Items      []Tile `json:"items"`
}

type About struct {
	Background   string   `json:"background"`
	Eyebrow      string   `json:"eyebrow"`
	Title        string   `json:"title"`
	Lead         string   `json:"lead"`
	Paragraphs   []string `json:"paragraphs"`
	MissionTitle string   `json:"mission_title"`
	Mission      string   `json:"mission"`
	Image        Image    `json:"image"`
}

type Quote struct {
	Background string `json:"background"`
	Text       string `json:"text"`
}

type AudienceItem struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
	Icon    string `json:"icon"`
	Title   string `json:"title"`
	Text    string `json:"text"`
}

type Audience struct {
	Background string         `json:"background"`
	Title      string         `json:"title"`
	Items      []AudienceItem `json:"items"`
	NoteTitle  string         `json:"note_title"`
	Note       string         `json:"note"`
}

type Collection struct {
	Background string `json:"background"`
	Title      string `json:"title"`
	Source     string `json:"source"`
	Section    string `json:"section"`
	// Country — slug країни; порожньо — без фільтра.
	Country   string `json:"country"`
	Limit     int    `json:"limit"`
	AllLabel  string `json:"all_label"`
	AllURL    string `json:"all_url"`
	CardLabel string `json:"card_label"`
}

type Reviews struct {
	Background string `json:"background"`
	Title      string `json:"title"`
	Limit      int    `json:"limit"`
}

type Join struct {
	Background string `json:"background"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	Items      []Link `json:"items"`
}

type FAQItem struct {
	ID       string `json:"id"`
	Visible  bool   `json:"visible"`
	Section  string `json:"section"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type FAQ struct {
	Background string    `json:"background"`
	Title      string    `json:"title"`
	Items      []FAQItem `json:"items"`
}

type Header struct {
	Links []Link `json:"links"`
}

type FooterColumn struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
	Title   string `json:"title"`
	Links   []Link `json:"links"`
}

type FooterContacts struct {
	Title string `json:"title"`
	Email string `json:"email"`
	Links []Link `json:"links"`
}

type Footer struct {
	Tagline   string         `json:"tagline"`
	Columns   []FooterColumn `json:"columns"`
	Contacts  FooterContacts `json:"contacts"`
	Legal     []Link         `json:"legal"`
	Copyright string         `json:"copyright"`
	TopLabel  string         `json:"top_label"`
}
