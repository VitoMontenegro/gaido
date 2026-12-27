package handlers

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

const (
	classifiedTitleMaxLen  = 120
	classifiedTextMaxLen   = 3000
	classifiedMaxPrice     = 100_000_000
	classifiedReasonMaxLen = 500
)

var (
	errAccountBlocked     = apperrors.New("ACCOUNT_BLOCKED", "Акаунт заблоковано. Зверніться до підтримки.", 403)
	errClassifiedLimit    = apperrors.New("CLASSIFIED_DAILY_LIMIT", "Можна додати не більше 3 оголошень за добу. Спробуйте пізніше.", 429)
	errClassifiedStatus   = apperrors.New("CLASSIFIED_STATUS", "Ця дія недоступна для оголошення в його поточному статусі.", 409)
	errClassifiedRevision = apperrors.New("REVISION_CONFLICT", "Автор змінив оголошення. Перегляньте нову версію.", 409)
	errClassifiedOwn      = apperrors.New("OWN_CLASSIFIED", "Не можна рекомендувати власне оголошення.", 403)
)

func setClassifiedChannels(items []domain.Classified) {
	for i := range items {
		items[i].ContactChannels = contactChannels(listingContacts(items[i].ContactText, items[i].ContactURL))
	}
}

func classifiedParams(r *http.Request) postgres.ClassifiedParams {
	q := r.URL.Query()
	p := postgres.ClassifiedParams{
		Rubric:       strings.TrimSpace(q.Get("rubric")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
		CitySlug:     strings.TrimSpace(q.Get("city")),
		Query:        strings.ToValidUTF8(strings.ReplaceAll(q.Get("q"), "\x00", ""), ""),
	}
	p.CityID, _ = strconv.ParseInt(q.Get("city_id"), 10, 64)
	p.Limit, _ = strconv.Atoi(q.Get("limit"))
	p.Offset, _ = strconv.Atoi(q.Get("offset"))
	return p
}

// ListClassifiedCategories — GET /classifieds/categories.
func (h *Handlers) ListClassifiedCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.Classifieds.Categories(r.Context())
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}

// ListClassifieds — GET /classifieds: лише опубліковані й непрострочені.
func (h *Handlers) ListClassifieds(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.Classifieds.ListPublic(r.Context(), middleware.UserIDFromContext(r.Context()), classifiedParams(r))
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	setClassifiedChannels(items)
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// GetClassified — GET /classifieds/{id}.
func (h *Handlers) GetClassified(w http.ResponseWriter, r *http.Request) {
	c, err := h.Classifieds.GetPublic(r.Context(), middleware.UserIDFromContext(r.Context()), urlID(r))
	if err == nil && c == nil {
		err = pgx.ErrNoRows
	}
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	items := []domain.Classified{*c}
	setClassifiedChannels(items)
	response.JSON(w, r, 200, items[0])
}

// urlID повертає 0 для некоректного id: такого запису немає.
func urlID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	return id
}

// ownClassified — оголошення в кабінеті автора: з контактами, видимістю та причиною відхилення.
type ownClassified struct {
	domain.Classified
	ContactText  string    `json:"contact_text"`
	ContactURL   string    `json:"contact_url"`
	IsVisible    bool      `json:"is_visible"`
	RejectReason string    `json:"reject_reason"`
	CreatedAt    time.Time `json:"created_at"`
}

func ownClassifieds(items []domain.Classified) []ownClassified {
	setClassifiedChannels(items)
	out := make([]ownClassified, 0, len(items))
	for _, c := range items {
		own := ownClassified{Classified: c, ContactText: c.ContactText, ContactURL: c.ContactURL, IsVisible: c.IsVisible, CreatedAt: c.CreatedAt}
		// Після правки стара причина стосується вже іншого тексту: її бачить лише модератор.
		if c.Status == domain.ClassifiedStatusRejected {
			own.RejectReason = c.RejectReason
		}
		out = append(out, own)
	}
	return out
}

// moderatedClassified — оголошення для модератора: ще й автор і версія для схвалення.
type moderatedClassified struct {
	ownClassified
	UserID      int64     `json:"user_id"`
	AuthorLogin string    `json:"author_login"`
	Revision    int       `json:"revision"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func moderatedClassifieds(items []domain.Classified) []moderatedClassified {
	out := make([]moderatedClassified, 0, len(items))
	for i, own := range ownClassifieds(items) {
		c := items[i]
		own.RejectReason = c.RejectReason
		out = append(out, moderatedClassified{ownClassified: own, UserID: c.UserID, AuthorLogin: c.AuthorLogin, Revision: c.Revision, UpdatedAt: c.UpdatedAt})
	}
	return out
}

func (h *Handlers) classifiedError(w http.ResponseWriter, r *http.Request, err error) {
	var limit *postgres.ClassifiedLimitError
	switch {
	case errors.As(err, &limit):
		wait := max(int(math.Ceil(time.Until(limit.RetryAt).Seconds())), 1)
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		response.Error(w, r, errClassifiedLimit.WithDetails(map[string]any{"limit": domain.ClassifiedDailyLimit, "retry_at": limit.RetryAt}))
	case errors.Is(err, postgres.ErrClassifiedCategory):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "category", Message: "Оберіть категорію зі списку"}}))
	case errors.Is(err, postgres.ErrClassifiedCity):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "city_id", Message: "Оберіть місто зі списку"}}))
	case errors.Is(err, postgres.ErrClassifiedStatus):
		response.Error(w, r, errClassifiedStatus)
	case errors.Is(err, postgres.ErrClassifiedRevision):
		response.Error(w, r, errClassifiedRevision)
	case errors.Is(err, postgres.ErrClassifiedOwn):
		response.Error(w, r, errClassifiedOwn)
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.serverError(w, r, "classified request failed", err, "path", r.URL.Path)
	}
}

// activeUser повертає id користувача. Заблокований акаунт може лише переглядати.
func (h *Handlers) activeUser(w http.ResponseWriter, r *http.Request) (int64, bool) {
	u, err := h.Users.GetByID(r.Context(), middleware.UserIDFromContext(r.Context()))
	switch {
	case err != nil:
		h.Log.Error("load account failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
	case u == nil:
		response.Error(w, r, apperrors.ErrUnauthorized)
	case u.Status != "ACTIVE":
		response.Error(w, r, errAccountBlocked)
	default:
		return u.ID, true
	}
	return 0, false
}

func (h *Handlers) respondOwnClassified(w http.ResponseWriter, r *http.Request, code int, userID, id int64) {
	c, err := h.Classifieds.GetOwn(r.Context(), userID, id)
	if err == nil && c == nil {
		err = pgx.ErrNoRows
	}
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, code, ownClassifieds([]domain.Classified{*c})[0])
}

func (h *Handlers) ListMyClassifieds(w http.ResponseWriter, r *http.Request) {
	items, err := h.Classifieds.ListOwn(r.Context(), middleware.UserIDFromContext(r.Context()))
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": ownClassifieds(items)})
}

func (h *Handlers) GetMyClassified(w http.ResponseWriter, r *http.Request) {
	h.respondOwnClassified(w, r, 200, middleware.UserIDFromContext(r.Context()), urlID(r))
}

type classifiedReq struct {
	Rubric         string   `json:"rubric"`
	Category       string   `json:"category"`
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Price          *float64 `json:"price"`
	Currency       string   `json:"currency"`
	CityID         int64    `json:"city_id"`
	ContactText    string   `json:"contact_text"`
	ContactURL     string   `json:"contact_url"`
	Photos         []string `json:"photos"`
	TurnstileToken string   `json:"turnstile_token"`
}

func parseClassified(req classifiedReq, photoExists func(string) bool) (postgres.ClassifiedInput, []tour.FieldError) {
	var errs []tour.FieldError
	add := func(field, message string) { errs = append(errs, tour.FieldError{Field: field, Message: message}) }
	clean := func(raw string) string { return sanitize.Text(strings.ReplaceAll(raw, "\x00", "")) }
	line := func(raw string) string { return strings.Join(strings.Fields(clean(raw)), " ") }
	in := postgres.ClassifiedInput{
		Rubric:       req.Rubric,
		CategorySlug: strings.TrimSpace(req.Category),
		Title:        line(req.Title),
		Description:  clean(req.Description),
		CityID:       req.CityID,
		ContactText:  line(req.ContactText),
		Photos:       []string{},
	}
	if !domain.ValidClassifiedRubric(in.Rubric) {
		add("rubric", "Оберіть рубрику")
	}
	if in.CategorySlug == "" {
		add("category", "Оберіть категорію")
	}
	if n := utf8.RuneCountInString(in.Title); n < 3 {
		add("title", "Вкажіть заголовок")
	} else if n > classifiedTitleMaxLen {
		add("title", "Заголовок задовгий: до 120 символів")
	}
	if in.Description == "" {
		add("description", "Додайте опис")
	} else if utf8.RuneCountInString(in.Description) > classifiedTextMaxLen {
		add("description", "Опис задовгий: до 3000 символів")
	}
	// У «Шукаю» й «Дарую» ціни немає: надіслане значення відкидаємо.
	if in.Rubric == domain.ClassifiedRubricSell {
		currency := strings.ToUpper(strings.TrimSpace(req.Currency))
		if !slices.Contains(tour.Currencies, currency) {
			add("currency", "Оберіть валюту: "+strings.Join(tour.Currencies, ", "))
		}
		in.Currency = &currency
		if req.Price == nil {
			add("price", "Вкажіть ціну")
		} else {
			price := math.Round(*req.Price*100) / 100
			if price < 0.01 || price > classifiedMaxPrice {
				add("price", "Ціна має бути більшою за нуль і не більшою за 100 000 000")
			}
			in.Price = &price
		}
	}
	if in.CityID <= 0 {
		add("city_id", "Оберіть місто")
	}
	if utf8.RuneCountInString(in.ContactText) > jobLineMaxLen || (in.ContactText != "" && jobContactKey(in.ContactText) == "") {
		add("contact_text", "Вкажіть телефон, e-mail або нікнейм Telegram з @")
	}
	link, ok := normalizeHTTPURL(req.ContactURL)
	if !ok || utf8.RuneCountInString(link) > 500 {
		add("contact_url", "Некоректне посилання: дозволені лише адреси http(s)")
	}
	in.ContactURL = link
	if ok && in.ContactText == "" && link == "" {
		add("contact_text", "Вкажіть телефон, e-mail, Telegram або посилання")
	}
	for _, key := range req.Photos {
		if !businessPhotoRe.MatchString(key) || !photoExists(key) {
			add("photos", "Фото не знайдено. Завантажте його ще раз")
			break
		}
		if !slices.Contains(in.Photos, key) {
			in.Photos = append(in.Photos, key)
		}
	}
	if len(in.Photos) > domain.ClassifiedMaxPhotos {
		add("photos", "Можна додати не більше 5 фото")
	}
	return in, errs
}

// readClassified розбирає форму; у разі помилки сам відповідає й повертає false.
func (h *Handlers) readClassified(w http.ResponseWriter, r *http.Request) (in postgres.ClassifiedInput, turnstileToken string, ok bool) {
	var req classifiedReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return in, "", false
	}
	in, errs := parseClassified(req, h.publicPhotoExists)
	if len(errs) > 0 {
		response.Error(w, r, fieldErrorsResponse(errs))
		return in, "", false
	}
	return in, req.TurnstileToken, true
}

// CreateClassified — POST /account/classifieds: завжди на модерацію.
func (h *Handlers) CreateClassified(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	in, token, ok := h.readClassified(w, r)
	if !ok || !h.verifyTurnstile(w, r, token) {
		return
	}
	id, err := h.Classifieds.Create(r.Context(), userID, in)
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	h.respondOwnClassified(w, r, http.StatusCreated, userID, id)
}

func (h *Handlers) UpdateClassified(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	id := urlID(r)
	// Чуже оголошення — 404 незалежно від того, чи правильно заповнена форма.
	if c, err := h.Classifieds.GetOwn(r.Context(), userID, id); err != nil || c == nil {
		if err == nil {
			err = pgx.ErrNoRows
		}
		h.classifiedError(w, r, err)
		return
	}
	in, _, ok := h.readClassified(w, r)
	if !ok {
		return
	}
	if err := h.Classifieds.Update(r.Context(), userID, id, in); err != nil {
		h.classifiedError(w, r, err)
		return
	}
	h.respondOwnClassified(w, r, 200, userID, id)
}

func (h *Handlers) WithdrawClassified(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	if err := h.Classifieds.Withdraw(r.Context(), userID, urlID(r)); err != nil {
		h.classifiedError(w, r, err)
		return
	}
	h.respondOwnClassified(w, r, 200, userID, urlID(r))
}

func (h *Handlers) ExtendClassified(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	if err := h.Classifieds.Extend(r.Context(), userID, urlID(r)); err != nil {
		h.classifiedError(w, r, err)
		return
	}
	h.respondOwnClassified(w, r, 200, userID, urlID(r))
}

func (h *Handlers) DeleteClassified(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	if err := h.Classifieds.Delete(r.Context(), userID, urlID(r)); err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "deleted"})
}

// UploadClassifiedMedia — POST /account/classifieds/media.
func (h *Handlers) UploadClassifiedMedia(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.activeUser(w, r); ok {
		h.uploadPhoto(w, r)
	}
}

func (h *Handlers) setRecommendation(w http.ResponseWriter, r *http.Request, on bool) {
	userID, ok := h.activeUser(w, r)
	if !ok {
		return
	}
	n, err := h.Classifieds.SetRecommendation(r.Context(), userID, urlID(r), on)
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"recommendations_count": n, "is_recommended": on})
}

func (h *Handlers) RecommendClassified(w http.ResponseWriter, r *http.Request) {
	h.setRecommendation(w, r, true)
}

func (h *Handlers) UnrecommendClassified(w http.ResponseWriter, r *http.Request) {
	h.setRecommendation(w, r, false)
}

func (h *Handlers) ModListClassifieds(w http.ResponseWriter, r *http.Request) {
	p := classifiedParams(r)
	p.Status = strings.TrimSpace(r.URL.Query().Get("status"))
	if p.Status != "" && !domain.ValidClassifiedStatus(p.Status) {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	items, total, err := h.Classifieds.ListForModeration(r.Context(), p)
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": moderatedClassifieds(items), "total": total})
}

func (h *Handlers) ModGetClassified(w http.ResponseWriter, r *http.Request) {
	c, err := h.Classifieds.GetAny(r.Context(), urlID(r))
	if err == nil && c == nil {
		err = pgx.ErrNoRows
	}
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	response.JSON(w, r, 200, moderatedClassifieds([]domain.Classified{*c})[0])
}

func (h *Handlers) ModPublishClassified(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Revision int `json:"revision"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Revision <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	h.moderateClassified(w, r, "PUBLISHED", "", func(id int64) error {
		return h.Classifieds.Publish(r.Context(), id, req.Revision)
	})
}

func (h *Handlers) ModRejectClassified(w http.ResponseWriter, r *http.Request) {
	if reason, ok := readRefusal(w, r); ok {
		h.moderateClassified(w, r, "REJECTED", reason, func(id int64) error {
			return h.Classifieds.Reject(r.Context(), id, reason)
		})
	}
}

func (h *Handlers) ModUnpublishClassified(w http.ResponseWriter, r *http.Request) {
	if reason, ok := readRefusal(w, r); ok {
		h.moderateClassified(w, r, "UNPUBLISHED", reason, func(id int64) error {
			return h.Classifieds.Unpublish(r.Context(), id, reason)
		})
	}
}

func readRefusal(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return "", false
	}
	reason := sanitize.Text(strings.ReplaceAll(req.Reason, "\x00", ""))
	if n := utf8.RuneCountInString(reason); n < 3 || n > classifiedReasonMaxLen {
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "reason", Message: "Вкажіть причину: від 3 до 500 символів"}}))
		return "", false
	}
	return reason, true
}

// moderateClassified виконує дію модератора, пише аудит і сповіщає автора.
func (h *Handlers) moderateClassified(w http.ResponseWriter, r *http.Request, event, reason string, act func(id int64) error) {
	ctx, id := r.Context(), urlID(r)
	if err := act(id); err != nil {
		h.classifiedError(w, r, err)
		return
	}
	c, err := h.Classifieds.GetAny(ctx, id)
	if err == nil && c == nil {
		err = pgx.ErrNoRows
	}
	if err != nil {
		h.classifiedError(w, r, err)
		return
	}
	actor := middleware.UserIDFromContext(ctx)
	audit, _ := json.Marshal(map[string]any{"status": c.Status, "revision": c.Revision, "reason": reason})
	if err := h.Audit.Log(ctx, &actor, "CLASSIFIED_"+event, "classified", &id, "", string(audit), middleware.ClientIP(r, h.Cfg.TrustProxy), r.UserAgent()); err != nil {
		h.Log.Error("classified audit failed", "classified_id", id, "error", err)
	}
	payload, _ := json.Marshal(map[string]any{"classified_id": id, "title": c.Title, "slug": c.Slug, "reason": reason})
	if err := h.CreateNotification(ctx, c.UserID, "CLASSIFIED_"+event, string(payload)); err != nil {
		h.Log.Error("classified notification failed", "classified_id", id, "error", err)
	}
	response.JSON(w, r, 200, moderatedClassifieds([]domain.Classified{*c})[0])
}
