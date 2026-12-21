package tour

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// FieldError — помилка конкретного поля (для підсвічування в інтерфейсі).
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

const (
	maxTitleLen       = 200
	minTitleLen       = 5
	maxDestinationLen = 200
	maxShortText      = 600
	maxLongText       = 8000
	maxHTMLLen        = 60000
	maxListItems      = 50
	maxListItemLen    = 300
	maxProgramDays    = MaxDurationDays
	maxExtraSections  = 20
	maxGallery        = 30
	maxPrice          = 10_000_000
)

func runes(s string) int { return utf8.RuneCountInString(s) }

// Sanitizers — функції очищення тексту (передаються з handlers, щоб пакет не тягнув bluemonday).
type Sanitizers struct {
	Text func(string) string
	HTML func(string) string
}

func (s Sanitizers) text(v string) string {
	v = strings.TrimSpace(v)
	if s.Text != nil {
		v = s.Text(v)
	}
	return strings.TrimSpace(v)
}

func (s Sanitizers) html(v string) string {
	v = strings.TrimSpace(v)
	if s.HTML != nil {
		v = s.HTML(v)
	}
	return strings.TrimSpace(v)
}

func cleanList(items []string, s Sanitizers) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		it = s.text(it)
		if it == "" {
			continue
		}
		out = append(out, it)
	}
	return out
}

// Normalize очищує й упорядковує поля перед валідацією і збереженням.
func Normalize(f *Fields, s Sanitizers) {
	f.Title = s.text(f.Title)
	f.Destination = s.text(f.Destination)
	f.Currency = strings.ToUpper(strings.TrimSpace(f.Currency))
	if f.Currency == "" {
		f.Currency = "EUR"
	}
	f.CoverImageURL = strings.TrimSpace(f.CoverImageURL)
	if f.CountryID != nil && *f.CountryID <= 0 {
		f.CountryID = nil
	}
	seenC := map[int64]bool{}
	cids := make([]int64, 0, len(f.CountryIDs))
	for _, id := range f.CountryIDs {
		if id > 0 && !seenC[id] {
			seenC[id] = true
			cids = append(cids, id)
		}
	}
	f.CountryIDs = cids
	if len(f.CountryIDs) == 0 && f.CountryID != nil {
		f.CountryIDs = []int64{*f.CountryID}
	}
	if len(f.CountryIDs) > 0 {
		id := f.CountryIDs[0]
		f.CountryID = &id
	}
	if f.StartCityID != nil && *f.StartCityID <= 0 {
		f.StartCityID = nil
	}
	f.Price = math.Round(f.Price*100) / 100
	seen := map[int64]bool{}
	cats := make([]int64, 0, len(f.CategoryIDs))
	for _, id := range f.CategoryIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			cats = append(cats, id)
		}
	}
	f.CategoryIDs = cats

	c := &f.Content
	c.StartCity = s.text(c.StartCity)
	c.EndCity = s.text(c.EndCity)
	c.BookingTerms = s.text(c.BookingTerms)
	c.Summary = s.text(c.Summary)
	c.DescriptionHTML = s.html(c.DescriptionHTML)
	c.Route = s.text(c.Route)
	c.RoutePoints = cleanList(c.RoutePoints, s)
	c.Accommodation = s.text(c.Accommodation)
	c.Meals = s.text(c.Meals)
	c.PriceIncludes = cleanList(c.PriceIncludes, s)
	c.PriceExcludes = cleanList(c.PriceExcludes, s)
	c.NotIncluded = cleanList(c.NotIncluded, s)
	c.PriceNotes = s.text(c.PriceNotes)
	c.Transfer = s.text(c.Transfer)
	c.Documents = s.text(c.Documents)
	c.PackingList = cleanList(c.PackingList, s)
	c.Difficulty = s.text(c.Difficulty)
	c.AgeInfo = s.text(c.AgeInfo)
	gallery := make([]string, 0, len(c.Gallery))
	for _, g := range c.Gallery {
		if g = strings.TrimSpace(g); g != "" {
			gallery = append(gallery, g)
		}
	}
	c.Gallery = gallery
	if f.CoverImageURL == "" && len(c.Gallery) > 0 {
		f.CoverImageURL = c.Gallery[0]
	}
	program := make([]ProgramDay, 0, len(c.Program))
	for _, d := range c.Program {
		d.Title = s.text(d.Title)
		d.Description = s.text(d.Description)
		if d.Title == "" && d.Description == "" {
			continue
		}
		program = append(program, d)
	}
	for i := range program {
		if program[i].Day <= 0 {
			program[i].Day = i + 1
		}
	}
	c.Program = program
	extra := make([]ExtraSection, 0, len(c.ExtraSections))
	for _, x := range c.ExtraSections {
		x.Title = s.text(x.Title)
		x.Body = s.text(x.Body)
		if x.Title == "" && x.Body == "" {
			continue
		}
		extra = append(extra, x)
	}
	c.ExtraSections = extra
}

func validCurrency(c string) bool {
	for _, v := range Currencies {
		if v == c {
			return true
		}
	}
	return false
}

// ValidateFields перевіряє обовʼязкові поля і межі. Обовʼязкові — лише ті, без яких
// не працюють логіка, фільтри та облік місць: назва, країна (напрямок), тривалість ≥ 2 днів,
// ціна, валюта і кількість учасників.
func ValidateFields(f Fields) []FieldError {
	var errs []FieldError
	add := func(field, msg string) { errs = append(errs, FieldError{Field: field, Message: msg}) }

	switch n := runes(f.Title); {
	case n == 0:
		add("title", "Вкажіть назву тура")
	case n < minTitleLen:
		add("title", fmt.Sprintf("Назва — щонайменше %d символів", minTitleLen))
	case n > maxTitleLen:
		add("title", fmt.Sprintf("Назва — максимум %d символів", maxTitleLen))
	}
	if len(f.CountryIDs) == 0 && f.CountryID == nil {
		add("country_id", "Оберіть країну (напрямок) тура")
	}
	if runes(f.Destination) > maxDestinationLen {
		add("destination", "Напрямок — максимум 200 символів")
	}
	switch {
	case f.DurationDays < MinDurationDays:
		add("duration_days", "Тур триває щонайменше 2 дні. Одноденні поїздки додавайте як екскурсії")
	case f.DurationDays > MaxDurationDays:
		add("duration_days", fmt.Sprintf("Тривалість — максимум %d днів", MaxDurationDays))
	}
	switch {
	case math.IsNaN(f.Price) || f.Price <= 0:
		add("price", "Вкажіть ціну тура")
	case f.Price > maxPrice:
		add("price", "Занадто велика ціна")
	}
	if !validCurrency(f.Currency) {
		add("currency", "Оберіть валюту")
	}
	switch {
	case f.MaxParticipants < 1:
		add("max_participants", "Вкажіть кількість учасників (від 1)")
	case f.MaxParticipants > MaxParticipantsCap:
		add("max_participants", fmt.Sprintf("Учасників — максимум %d", MaxParticipantsCap))
	}

	c := f.Content
	if runes(c.Summary) > maxShortText {
		add("content.summary", "Короткий опис — максимум 600 символів")
	}
	if len(c.DescriptionHTML) > maxHTMLLen {
		add("content.description_html", "Опис занадто довгий")
	}
	if runes(c.StartCity) > 120 {
		add("content.start_city", "Місто старту — максимум 120 символів")
	}
	if runes(c.EndCity) > 120 {
		add("content.end_city", "Місто закінчення — максимум 120 символів")
	}
	for field, v := range map[string]string{
		"content.booking_terms": c.BookingTerms,
		"content.route":         c.Route,
		"content.accommodation": c.Accommodation,
		"content.meals":         c.Meals,
		"content.price_notes":   c.PriceNotes,
		"content.transfer":      c.Transfer,
		"content.documents":     c.Documents,
		"content.difficulty":    c.Difficulty,
		"content.age_info":      c.AgeInfo,
	} {
		if runes(v) > maxLongText {
			add(field, "Текст занадто довгий (максимум 8000 символів)")
		}
	}
	for field, list := range map[string][]string{
		"content.route_points":   c.RoutePoints,
		"content.price_includes": c.PriceIncludes,
		"content.price_excludes": c.PriceExcludes,
		"content.not_included":   c.NotIncluded,
		"content.packing_list":   c.PackingList,
	} {
		if len(list) > maxListItems {
			add(field, "Забагато пунктів (максимум 50)")
			continue
		}
		for _, it := range list {
			if runes(it) > maxListItemLen {
				add(field, "Пункт списку — максимум 300 символів")
				break
			}
		}
	}
	if len(c.Program) > maxProgramDays {
		add("content.program", "Програма — забагато днів")
	}
	for _, d := range c.Program {
		if f.DurationDays >= MinDurationDays && d.Day > f.DurationDays {
			add("content.program", fmt.Sprintf("День %d виходить за тривалість тура (%d дн.)", d.Day, f.DurationDays))
			break
		}
		if runes(d.Title) > maxTitleLen || runes(d.Description) > maxLongText {
			add("content.program", "Опис дня занадто довгий")
			break
		}
	}
	if len(c.ExtraSections) > maxExtraSections {
		add("content.extra_sections", "Забагато додаткових розділів (максимум 20)")
	}
	for _, x := range c.ExtraSections {
		if runes(x.Title) > maxTitleLen || runes(x.Body) > maxLongText {
			add("content.extra_sections", "Додатковий розділ занадто довгий")
			break
		}
	}
	if len(c.Gallery) > maxGallery {
		add("content.gallery", "Фото — максимум 30")
	}
	return errs
}

// ValidateSave — межі полів для чернетки. Порожні обовʼязкові поля дозволені:
// «Зберегти чернетку» не блокує незаповнену форму.
func ValidateSave(f Fields) []FieldError {
	filled := f
	if runes(filled.Title) < minTitleLen {
		filled.Title = "Чернетка тура"
	}
	if len(filled.CountryIDs) == 0 && filled.CountryID == nil {
		id := int64(1)
		filled.CountryID = &id
	}
	if filled.DurationDays < MinDurationDays {
		filled.DurationDays = MinDurationDays
	}
	if filled.Price <= 0 {
		filled.Price = 1
	}
	if !validCurrency(filled.Currency) {
		filled.Currency = "EUR"
	}
	if filled.MaxParticipants < 1 {
		filled.MaxParticipants = 1
	}
	var errs []FieldError
	for _, e := range ValidateFields(filled) {
		switch e.Field {
		case "title", "country_id", "duration_days", "price", "currency", "max_participants":
			continue
		default:
			errs = append(errs, e)
		}
	}
	if n := runes(f.Title); n > maxTitleLen {
		errs = append(errs, FieldError{Field: "title", Message: fmt.Sprintf("Назва — максимум %d символів", maxTitleLen)})
	}
	if f.DurationDays != 0 && (f.DurationDays < MinDurationDays || f.DurationDays > MaxDurationDays) {
		msg := fmt.Sprintf("Тривалість — максимум %d днів", MaxDurationDays)
		if f.DurationDays < MinDurationDays {
			msg = "Тур триває щонайменше 2 дні. Одноденні поїздки додавайте як екскурсії"
		}
		errs = append(errs, FieldError{Field: "duration_days", Message: msg})
	}
	if math.IsNaN(f.Price) || f.Price < 0 || f.Price > maxPrice {
		errs = append(errs, FieldError{Field: "price", Message: "Некоректна ціна"})
	}
	return errs
}

// MinGalleryPhotos — мінімум фото локацій для публікації.
const MinGalleryPhotos = 3

// ValidateForSubmit — обовʼязкові пункти картки для погодження і публікації
// (додатково до ValidateFields): програма на кожен день, міста старту і закінчення,
// що входить і що оплачується додатково, умови бронювання й оплати, ≥ 3 фото локацій.
// Дата заїзду, організатор і контакти перевіряються окремо (Submit / профіль організатора).
func ValidateForSubmit(f Fields) []FieldError {
	errs := ValidateFields(f)
	add := func(field, msg string) { errs = append(errs, FieldError{Field: field, Message: msg}) }
	c := f.Content
	if f.DurationDays >= MinDurationDays {
		described := map[int]bool{}
		for _, d := range c.Program {
			if strings.TrimSpace(d.Description) != "" {
				described[d.Day] = true
			}
		}
		var missing []string
		for day := 1; day <= f.DurationDays; day++ {
			if !described[day] {
				missing = append(missing, fmt.Sprint(day))
			}
		}
		if len(missing) > 0 {
			add("content.program", "Опишіть програму на кожен день (бракує: "+strings.Join(missing, ", ")+")")
		}
	}
	if f.MultiCountry && len(f.CountryIDs) < 2 {
		add("country_ids", "Додайте щонайменше 2 країни")
	}
	if len(f.CategoryIDs) == 0 {
		add("category_ids", "Оберіть вид туру")
	}
	if runes(c.Summary) == 0 {
		add("content.summary", "Заповніть це поле")
	}
	if f.CoverImageURL == "" && len(c.Gallery) == 0 {
		add("cover_image_url", "Заповніть це поле")
	}
	if len(f.CountryIDs) > 1 {
		// кілька країн — ок; 1 країна теж ок. 0 уже перевірено в ValidateFields.
	} else if len(f.CountryIDs) == 0 && f.CountryID == nil {
		add("country_id", "Заповніть це поле")
	}
	if c.StartCity == "" {
		add("content.start_city", "Вкажіть місто старту")
	}
	if c.EndCity == "" {
		add("content.end_city", "Вкажіть місто закінчення")
	}
	if len(c.PriceIncludes) == 0 {
		add("content.price_includes", "Вкажіть, що входить у вартість")
	}
	if len(c.PriceExcludes) == 0 {
		add("content.price_excludes", "Вкажіть, що оплачується додатково")
	}
	if runes(c.BookingTerms) < 10 {
		add("content.booking_terms", "Опишіть умови бронювання та оплати")
	}
	if len(c.Gallery) < MinGalleryPhotos {
		add("content.gallery", fmt.Sprintf("Додайте щонайменше %d фото локацій (зараз %d)", MinGalleryPhotos, len(c.Gallery)))
	}
	return errs
}

// ValidateDepartureStart — дата початку заїзду не в минулому і не далі горизонту.
func ValidateDepartureStart(start, today Date) error {
	if start.IsZero() {
		return errors.New("Вкажіть дату початку")
	}
	if start.Before(today.Time) {
		return errors.New("Дата початку вже минула")
	}
	if start.After(today.AddDays(MaxHorizonDays).Time) {
		return errors.New("Дата початку — не далі ніж на 3 роки вперед")
	}
	return nil
}

// --- Статуси заявки ------------------------------------------------------

func ValidInquiryStatus(s string) bool {
	switch s {
	case InquiryNew, InquiryDiscussing, InquiryPending, InquiryBooked, InquiryDone, InquiryCancelled:
		return true
	}
	return false
}

func InquiryOpen(s string) bool {
	switch s {
	case InquiryNew, InquiryDiscussing, InquiryPending, InquiryBooked:
		return true
	}
	return false
}

// CanTransition — дозволені переходи статусів заявки на тур.
// Організатор веде заявку (в роботу → очікує оплати → підтверджено → завершено),
// турист може лише скасувати відкриту заявку, адміністратор — будь-що.
func CanTransition(from, to, role string) bool {
	if !ValidInquiryStatus(to) {
		return false
	}
	if from == to {
		return true
	}
	if role == RoleAdmin {
		return true
	}
	if from == InquiryDone || from == InquiryCancelled {
		return false
	}
	switch role {
	case RoleTourist:
		return to == InquiryCancelled
	case RoleOrganizer:
		switch to {
		case InquiryDiscussing:
			return from == InquiryNew || from == InquiryPending
		case InquiryPending:
			return from == InquiryNew || from == InquiryDiscussing || from == InquiryBooked
		case InquiryBooked:
			return from == InquiryNew || from == InquiryDiscussing || from == InquiryPending
		case InquiryDone:
			return from == InquiryBooked
		case InquiryCancelled:
			return true
		}
	}
	return false
}

// --- Місця ------------------------------------------------------------------

var (
	ErrNotEnoughSeats = errors.New("not enough seats")
	ErrSeatsRange     = errors.New("seats out of range")
)

// SeatChange — результат перерахунку місць.
type SeatChange struct {
	Seats    int    // нове значення вільних місць
	Reserved int    // скільки місць тепер утримує заявка
	Delta    int    // зміна вільних місць (для журналу); 0 — без змін
	Reason   string // код причини для журналу
}

// holdsSeats — статуси, у яких заявка утримує місця.
func holdsSeats(status string) bool { return status == InquiryBooked || status == InquiryDone }

// ApplyInquirySeats рахує, як зміниться кількість вільних місць при переході заявки
// у статус next. Ідемпотентно: заявка, яка вже утримує місця, не списує їх удруге,
// а заявка без утримання нічого не повертає. Повернення не перевищує місткість.
func ApplyInquirySeats(next string, party, reserved, seats, capacity int) (SeatChange, error) {
	out := SeatChange{Seats: seats, Reserved: reserved}
	switch {
	case holdsSeats(next) && reserved == 0:
		if party <= 0 {
			party = 1
		}
		if seats < party {
			return out, ErrNotEnoughSeats
		}
		out.Seats = seats - party
		out.Reserved = party
		out.Delta = -party
		out.Reason = "inquiry_confirmed"
	case !holdsSeats(next) && reserved > 0:
		ns := seats + reserved
		if capacity > 0 && ns > capacity {
			ns = capacity
		}
		out.Seats = ns
		out.Reserved = 0
		out.Delta = ns - seats
		out.Reason = "inquiry_released"
	}
	return out, nil
}

// Режими ручного коригування місць.
const (
	SeatsSet     = "set"     // встановити точне значення
	SeatsFull    = "full"    // позначити заїзд заповненим (0 вільних)
	SeatsOffline = "offline" // записали учасників поза сайтом (−value)
	SeatsReturn  = "return"  // учасники поза сайтом відмовилися (+value)
)

// ManualSeats повертає нове значення вільних місць після ручного коригування.
func ManualSeats(mode string, value, seats, capacity int) (int, error) {
	switch mode {
	case SeatsSet:
		if value < 0 || (capacity > 0 && value > capacity) {
			return seats, ErrSeatsRange
		}
		return value, nil
	case SeatsFull:
		return 0, nil
	case SeatsOffline:
		if value < 1 {
			return seats, ErrSeatsRange
		}
		if value > seats {
			return seats, ErrNotEnoughSeats
		}
		return seats - value, nil
	case SeatsReturn:
		if value < 1 {
			return seats, ErrSeatsRange
		}
		ns := seats + value
		if capacity > 0 && ns > capacity {
			ns = capacity
		}
		return ns, nil
	}
	return seats, ErrSeatsRange
}
