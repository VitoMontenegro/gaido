package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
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

var errProviderRequired = apperrors.New("PROVIDER_REQUIRED", "Спочатку додайте свій бізнес у каталог.", 403)

const (
	jobTitleMaxLen = 150
	jobTextMaxLen  = 5000
	jobLineMaxLen  = 255
	jobLangMaxLen  = 50
	jobMinTermDays = 7
)

var jobTelegramRe = regexp.MustCompile(`^@[A-Za-z0-9_]{4,32}$`)

// jobContactKey визначає канал контакту вакансії або оголошення. Порожній рядок — контакт не розпізнано.
func jobContactKey(text string) string {
	switch {
	case emailRe.MatchString(text):
		return "email"
	case businessPhoneRe.MatchString(text):
		return "phone"
	case jobTelegramRe.MatchString(text):
		return "telegram"
	}
	return ""
}

// listingContacts — контакти, вказані в самій вакансії або оголошенні.
// Посилання лише http(s): старі записи могли зберегти будь-що.
func listingContacts(text, rawURL string) map[string]string {
	out := map[string]string{}
	if link, ok := normalizeHTTPURL(rawURL); ok && link != "" {
		key := "website"
		if u, err := url.Parse(link); err == nil {
			switch strings.ToLower(strings.TrimPrefix(u.Hostname(), "www.")) {
			case "t.me", "telegram.me":
				key = "telegram"
			case "wa.me", "api.whatsapp.com":
				key = "whatsapp"
			}
		}
		out[key] = link
	}
	text = strings.TrimSpace(text)
	if key := jobContactKey(text); key != "" {
		out[key] = text
	}
	return out
}

// jobContacts — власні контакти вакансії, а якщо їх немає, контакти бізнесу.
func jobContacts(j *domain.Job) map[string]string {
	out := listingContacts(j.ContactText, j.ContactURL)
	if len(out) > 0 {
		return out
	}
	out = j.BusinessContacts.Map()
	for key, value := range out {
		value = strings.TrimSpace(value)
		if key == "website" || urlSchemeRe.MatchString(value) {
			value, _ = normalizeHTTPURL(value)
		}
		out[key] = value
	}
	return out
}

// setJobChannels показує лише ті канали, які справді видасть /contacts/reveal.
func (h *Handlers) setJobChannels(r *http.Request, items []domain.Job) {
	paymentsOn, _ := h.Settings.GetBool(r.Context(), "guide_placement_payments_enabled", false)
	for i := range items {
		items[i].ContactChannels = []string{}
		if !paymentsOn || items[i].HasSubscription {
			items[i].ContactChannels = contactChannels(jobContacts(&items[i]))
		}
	}
}

// ListJobs — GET /jobs: активні вакансії видимих бізнесів.
func (h *Handlers) ListJobs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := postgres.JobParams{CategorySlug: strings.TrimSpace(q.Get("category")), CitySlug: strings.TrimSpace(q.Get("city"))}
	p.CityID, _ = strconv.ParseInt(q.Get("city_id"), 10, 64)
	p.RegionID, _ = strconv.ParseInt(q.Get("region_id"), 10, 64)
	p.Limit, _ = strconv.Atoi(q.Get("limit"))
	p.Offset, _ = strconv.Atoi(q.Get("offset"))
	if raw := q.Get("provider"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			id = -1 // Невідомий бізнес не має показувати вакансії всіх інших.
		}
		p.ProviderID = id
	}
	items, total, err := h.Jobs.ListJobs(r.Context(), p)
	if err != nil {
		h.serverError(w, r, "list jobs failed", err)
		return
	}
	h.setJobChannels(r, items)
	response.JSON(w, r, 200, map[string]any{"items": items, "total": total})
}

// GetJob — GET /jobs/{id}.
func (h *Handlers) GetJob(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	j, err := h.Jobs.GetPublic(r.Context(), id)
	if err != nil {
		h.serverError(w, r, "get job failed", err, "job_id", id)
		return
	}
	if j == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	items := []domain.Job{*j}
	h.setJobChannels(r, items)
	response.JSON(w, r, 200, items[0])
}

// ownJob — вакансія в кабінеті власника: з контактами й ознакою видимості.
type ownJob struct {
	domain.Job
	ContactText string `json:"contact_text"`
	ContactURL  string `json:"contact_url"`
	IsVisible   bool   `json:"is_visible"`
}

func (h *Handlers) ownJobs(r *http.Request, items []domain.Job) []ownJob {
	h.setJobChannels(r, items)
	out := make([]ownJob, 0, len(items))
	for _, j := range items {
		out = append(out, ownJob{Job: j, ContactText: j.ContactText, ContactURL: j.ContactURL, IsVisible: j.IsVisible})
	}
	return out
}

// jobProvider повертає бізнес поточного користувача. Заблокований може лише переглядати.
func (h *Handlers) jobProvider(w http.ResponseWriter, r *http.Request, write bool) (int64, bool) {
	userID := middleware.UserIDFromContext(r.Context())
	if h.rejectIfRoleRevoked(w, r, userID, domain.RoleProvider) {
		return 0, false
	}
	p, err := h.Providers.GetProviderByUserID(r.Context(), userID)
	switch {
	case err != nil:
		response.Error(w, r, apperrors.ErrInternal)
	case p == nil || !roleProvider(r.Context()):
		response.Error(w, r, errProviderRequired)
	case write && p.Status == domain.ProviderStatusBlocked:
		response.Error(w, r, errProviderBlocked)
	default:
		return p.ID, true
	}
	return 0, false
}

func (h *Handlers) respondOwnJob(w http.ResponseWriter, r *http.Request, code int, providerID, id int64) {
	j, err := h.Jobs.GetByProvider(r.Context(), providerID, id)
	if err != nil {
		h.serverError(w, r, "get own job failed", err, "job_id", id)
		return
	}
	if j == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, code, h.ownJobs(r, []domain.Job{*j})[0])
}

func (h *Handlers) ListProviderJobs(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.jobProvider(w, r, false)
	if !ok {
		return
	}
	items, err := h.Jobs.ListByProvider(r.Context(), providerID)
	if err != nil {
		h.serverError(w, r, "list own jobs failed", err, "provider_id", providerID)
		return
	}
	response.JSON(w, r, 200, map[string]any{"items": h.ownJobs(r, items)})
}

func (h *Handlers) GetProviderJob(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.jobProvider(w, r, false)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	h.respondOwnJob(w, r, 200, providerID, id)
}

type jobReq struct {
	Title        string `json:"title"`
	Category     string `json:"category"`
	WorkFormat   string `json:"work_format"`
	CityID       *int64 `json:"city_id"`
	CountryID    *int64 `json:"country_id"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Conditions   string `json:"conditions"`
	ScheduleText string `json:"schedule_text"`
	SalaryText   string `json:"salary_text"`
	Language     string `json:"language"`
	ContactText  string `json:"contact_text"`
	ContactURL   string `json:"contact_url"`
	TermDays     *int   `json:"term_days"`
}

func parseJob(req jobReq) (postgres.JobInput, []tour.FieldError) {
	var errs []tour.FieldError
	add := func(field, message string) { errs = append(errs, tour.FieldError{Field: field, Message: message}) }
	text := func(field, raw string, maxLen int) string {
		s := sanitize.Text(strings.ReplaceAll(raw, "\x00", ""))
		if maxLen < jobTextMaxLen {
			s = strings.Join(strings.Fields(s), " ")
		}
		if utf8.RuneCountInString(s) > maxLen {
			add(field, "Текст задовгий: до "+strconv.Itoa(maxLen)+" символів")
		}
		return s
	}
	in := postgres.JobInput{
		Title:        text("title", req.Title, jobTitleMaxLen),
		CategorySlug: strings.TrimSpace(req.Category),
		WorkFormat:   req.WorkFormat,
		CityID:       req.CityID,
		CountryID:    req.CountryID,
		Description:  text("description", req.Description, jobTextMaxLen),
		Requirements: text("requirements", req.Requirements, jobTextMaxLen),
		Conditions:   text("conditions", req.Conditions, jobTextMaxLen),
		ScheduleText: text("schedule_text", req.ScheduleText, jobLineMaxLen),
		SalaryText:   text("salary_text", req.SalaryText, jobLineMaxLen),
		Language:     text("language", req.Language, jobLangMaxLen),
		ContactText:  text("contact_text", req.ContactText, jobLineMaxLen),
	}
	if utf8.RuneCountInString(in.Title) < 3 {
		add("title", "Вкажіть посаду")
	}
	if in.CategorySlug == "" {
		add("category", "Оберіть категорію")
	}
	if in.Description == "" {
		add("description", "Опишіть вакансію")
	}
	switch in.WorkFormat {
	case "":
		in.WorkFormat = domain.JobFormatOffice
	case domain.JobFormatOffice, domain.JobFormatRemote, domain.JobFormatHybrid:
	default:
		add("work_format", "Невідомий формат роботи")
	}
	if in.CityID != nil && *in.CityID <= 0 {
		in.CityID = nil
	}
	// Країна кандидатів має сенс лише для віддаленої роботи.
	if in.WorkFormat != domain.JobFormatRemote || (in.CountryID != nil && *in.CountryID <= 0) {
		in.CountryID = nil
	}
	if in.CityID == nil && in.WorkFormat != domain.JobFormatRemote {
		add("city_id", "Оберіть місто або позначте віддалену роботу")
	}
	if in.ContactText != "" && jobContactKey(in.ContactText) == "" {
		add("contact_text", "Вкажіть телефон, e-mail або нікнейм Telegram з @")
	}
	link, ok := normalizeHTTPURL(req.ContactURL)
	if !ok || utf8.RuneCountInString(link) > 500 {
		add("contact_url", "Некоректне посилання: дозволені лише адреси http(s)")
	}
	in.ContactURL = link
	if req.TermDays != nil {
		in.TermDays = *req.TermDays
		if in.TermDays < jobMinTermDays || in.TermDays > domain.ListingTermDays {
			add("term_days", "Термін має бути від 7 до 30 днів")
		}
	}
	return in, errs
}

// readJob розбирає форму; у разі помилки сам відповідає й повертає false.
func readJob(w http.ResponseWriter, r *http.Request) (postgres.JobInput, bool) {
	var req jobReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return postgres.JobInput{}, false
	}
	in, errs := parseJob(req)
	if len(errs) > 0 {
		response.Error(w, r, fieldErrorsResponse(errs))
		return in, false
	}
	return in, true
}

func (h *Handlers) jobWriteError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, postgres.ErrJobCategory):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "category", Message: "Оберіть категорію зі списку"}}))
	case errors.Is(err, postgres.ErrJobCity):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "city_id", Message: "Оберіть місто зі списку"}}))
	case errors.Is(err, postgres.ErrJobCountry):
		response.Error(w, r, fieldErrorsResponse([]tour.FieldError{{Field: "country_id", Message: "Оберіть країну зі списку"}}))
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, r, apperrors.ErrNotFound)
	default:
		h.Log.Error("job write failed", "error", err)
		response.Error(w, r, apperrors.ErrInternal)
	}
}

func (h *Handlers) CreateProviderJob(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.jobProvider(w, r, true)
	if !ok {
		return
	}
	in, ok := readJob(w, r)
	if !ok {
		return
	}
	id, err := h.Jobs.Create(r.Context(), providerID, in)
	if err != nil {
		h.jobWriteError(w, r, err)
		return
	}
	h.respondOwnJob(w, r, http.StatusCreated, providerID, id)
}

func (h *Handlers) UpdateProviderJob(w http.ResponseWriter, r *http.Request) {
	providerID, ok := h.jobProvider(w, r, true)
	if !ok {
		return
	}
	in, ok := readJob(w, r)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Jobs.Update(r.Context(), providerID, id, in); err != nil {
		h.jobWriteError(w, r, err)
		return
	}
	h.respondOwnJob(w, r, 200, providerID, id)
}

// jobAction виконує дію без тіла запиту. false — відповідь із помилкою вже надіслано.
func (h *Handlers) jobAction(w http.ResponseWriter, r *http.Request, act func(ctx context.Context, providerID, id int64) error) (providerID, id int64, ok bool) {
	providerID, ok = h.jobProvider(w, r, true)
	if !ok {
		return 0, 0, false
	}
	id, _ = strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := act(r.Context(), providerID, id); err != nil {
		h.jobWriteError(w, r, err)
		return 0, 0, false
	}
	return providerID, id, true
}

func (h *Handlers) CloseProviderJob(w http.ResponseWriter, r *http.Request) {
	if providerID, id, ok := h.jobAction(w, r, h.Jobs.Close); ok {
		h.respondOwnJob(w, r, 200, providerID, id)
	}
}

func (h *Handlers) ExtendProviderJob(w http.ResponseWriter, r *http.Request) {
	if providerID, id, ok := h.jobAction(w, r, h.Jobs.Extend); ok {
		h.respondOwnJob(w, r, 200, providerID, id)
	}
}

func (h *Handlers) DeleteProviderJob(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.jobAction(w, r, h.Jobs.Delete); ok {
		response.JSON(w, r, 200, map[string]string{"status": "deleted"})
	}
}
