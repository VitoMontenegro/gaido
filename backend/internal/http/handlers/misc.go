package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/sanitize"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

type registerReq struct {
	Email                string `json:"email"`
	Login                string `json:"login"`
	Password             string `json:"password"`
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name"`
	AsGuide              bool   `json:"as_guide"`
	Role                 string `json:"role"`
	AcceptPrivacy        bool   `json:"accept_privacy"`
	AcceptSiteRules      bool   `json:"accept_site_rules"`
	AcceptPlacementRules bool   `json:"accept_placement_rules"`
	ReturnOrigin         string `json:"return_origin"`
}
type loginReq struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func paginate(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func paginateAdmin(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	return postgres.ClampAdminPage(limit, offset)
}

func adminListQuery(r *http.Request) postgres.AdminListQuery {
	limit, offset := paginateAdmin(r)
	order := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order")))
	return postgres.AdminListQuery{
		Status:      strings.TrimSpace(r.URL.Query().Get("status")),
		Q:           strings.TrimSpace(r.URL.Query().Get("q")),
		CountrySlug: strings.TrimSpace(r.URL.Query().Get("country_slug")),
		OrderAsc:    order == "asc",
		Limit:       limit,
		Offset:      offset,
	}
}

func hasRole(ctx context.Context, role string) bool {
	roles, _ := ctx.Value(middleware.RolesKey).([]string)
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}
func subExpires(sub *domain.GuideSubscription) *time.Time {
	if sub == nil {
		return nil
	}
	return sub.ExpiresAt
}
func featuredExpires(fp *domain.FeaturedPlacement) *time.Time {
	if fp == nil {
		return nil
	}
	return &fp.ExpiresAt
}

var _ = io.Discard

type articleRequest struct {
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Excerpt       string `json:"excerpt"`
	BodyHTML      string `json:"body_html"`
	CoverImageURL string `json:"cover_image_url"`
	Status        string `json:"status"`
}

func (req *articleRequest) normalize() postgres.ArticleInput {
	title := strings.TrimSpace(req.Title)
	return postgres.ArticleInput{
		Slug:          guidesvc.ArticleSlug(req.Slug, title),
		Title:         title,
		Excerpt:       strings.TrimSpace(req.Excerpt),
		BodyHTML:      sanitize.HTML(req.BodyHTML),
		CoverImageURL: strings.TrimSpace(req.CoverImageURL),
		Status:        postgres.NormalizeArticleStatus(req.Status),
	}
}

var (
	deployMu      sync.Mutex
	deployRunning bool
	deployStatus  = "idle"
	deployApp     string
	deployStarted time.Time
	deployEnded   time.Time
	deployExit    int
)

type deployStartRequest struct {
	Confirm string `json:"confirm"`
	App     string `json:"app"`
}
type deployStatusFile struct {
	Status     string  `json:"status"`
	App        string  `json:"app"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
	ExitCode   int     `json:"exit_code"`
}

func (h *Handlers) AdminStartDeploy(w http.ResponseWriter, r *http.Request) {
	if !h.Cfg.DeployEnabled {
		response.Error(w, r, apperrors.New("DEPLOY_DISABLED", "Deploy is disabled on this server", 503))
		return
	}
	if h.Cfg.DeployScript == "" {
		response.Error(w, r, apperrors.New("DEPLOY_MISCONFIGURED", "DEPLOY_SCRIPT is not set", 503))
		return
	}

	var req deployStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if req.Confirm != "DEPLOY" {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "confirm must be DEPLOY", 400))
		return
	}
	if req.App == "" || req.App != h.Cfg.DeployAppSlug {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}

	if st := h.ReadDeployStatusFile(); st != nil && st.Status == "running" {
		response.Error(w, r, apperrors.New("DEPLOY_IN_PROGRESS", "Deploy already running", 409))
		return
	}

	deployMu.Lock()
	if deployRunning {
		deployMu.Unlock()
		response.Error(w, r, apperrors.New("DEPLOY_IN_PROGRESS", "Deploy already running", 409))
		return
	}
	deployRunning = true
	deployStatus = "running"
	deployApp = req.App
	deployStarted = time.Now().UTC()
	deployEnded = time.Time{}
	deployExit = -1
	deployMu.Unlock()

	go h.RunDeployScript()

	response.JSON(w, r, 202, map[string]any{
		"status":  "running",
		"app":     req.App,
		"message": "Deploy started",
	})
}
func repoFromDeployScript(script string) string {
	if script == "" {
		return ""
	}
	// .../repo/deploy/deploy.sh → .../repo
	return filepath.Clean(filepath.Join(filepath.Dir(script), ".."))
}
func gitHeadInfo(repo, fallbackBranch string) (branch, commit, message string) {
	if repo == "" {
		return fallbackBranch, "", ""
	}
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		return fallbackBranch, "", ""
	}
	branch = strings.TrimSpace(runGit(repo, "rev-parse", "--abbrev-ref", "HEAD"))
	if branch == "" || branch == "HEAD" {
		branch = fallbackBranch
	}
	commit = strings.TrimSpace(runGit(repo, "rev-parse", "--short", "HEAD"))
	message = strings.TrimSpace(runGit(repo, "log", "-1", "--pretty=%s"))
	return branch, commit, message
}
func runGit(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}
func tailFile(path string, maxLines int) string {
	content, _, _ := tailFileMeta(path, maxLines)
	return content
}

func tailFileMeta(path string, maxLines int) (content string, totalLines int, truncated bool) {
	if path == "" {
		return "", 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, false
	}
	if len(data) == 0 {
		return "", 0, false
	}
	lines := strings.Split(string(data), "\n")
	totalLines = len(lines)
	if lines[len(lines)-1] == "" {
		totalLines--
	}
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
		truncated = true
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n"), totalLines, truncated
}

func countNonEmptyLines(content string) int {
	if content == "" {
		return 0
	}
	return len(strings.Split(content, "\n"))
}
func appendDeployLog(path, msg string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(msg)
	return err
}
func formatTimeISO(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.Format(time.RFC3339)
}

const (
	keyHomeContent      = "home_content"
	keyPortalHubContent = "portal_hub_content"
	keyFooterContent    = "footer_content"
	keyFooterTransport  = "footer_transport"
	keyFooterServices   = "footer_services"
	keyLegalContent     = "legal_content"
	keyAboutContent     = "about_content"
)

func defaultHomeContent() domain.HomeContent {
	return domain.HomeContent{
		HeroTitle:      "",
		HeroSubtitle:   "Авторські маршрути від місцевих гідів — обирайте програму та звʼязуйтеся напряму",
		SEOTitle:       seoHomeTitle,
		SEODescription: seoHomeDescription,
		SEOImageURL:    "d2b27d81f09874a08b4dc3293fe67f2e.webp",
		CategoryTiles: []domain.HomeCategoryTile{
			{Label: "Пошук", URL: "/search", ImageURL: "/images/home/search.jpg"},
			{Label: "Країни", URL: "/countries", ImageURL: "/images/home/map.jpg"},
			{Label: "Гіди", URL: "/guides", ImageURL: "/images/home/guides.jpg"},
			{Label: "Журнал", URL: "/journal", ImageURL: "/images/home/journal.jpg"},
		},
		AboutTitle:       "Про нас",
		AboutText:        "Зв'язок з гідом без посередників.\n\nЖиві історії від місцевих.",
		AboutImageURL:    "/images/home/about.jpg",
		AboutButtonLabel: "Дізнатися більше",
		AboutButtonURL:   "/about",
		Cta: domain.HomeCta{
			Title:          "Зʼявились питання?",
			Text:           "Звʼяжіться з нами — відповімо протягом 60 хвилин у робочий час",
			Schedule:       "Пн–Нд 09:00 – 18:00",
			PrimaryLabel:   "Знайти екскурсію",
			PrimaryURL:     "/search",
			SecondaryLabel: "Стати гідом",
			SecondaryURL:   "/register/guide",
		},
		StatsTitle: "З нами подорожують мільйони",
		Stats: []domain.HomeStat{
			{Value: "2 млн+", Label: "мандрівників"},
			{Value: "5000+", Label: "гідів"},
			{Value: "800+", Label: "міст"},
		},
		Benefits: []domain.HomeBenefit{
			{Title: "Прямий контакт", Text: "Зв'язок з гідом без посередників"},
			{Title: "Авторські маршрути", Text: "Живі історії від місцевих"},
		},
		FAQ: []domain.HomeFAQ{
			{Question: "Як забронювати?", Answer: "Напишіть гіду через контакти в профілі."},
		},
	}
}
func mergeHomeContent(stored domain.HomeContent) domain.HomeContent {
	def := defaultHomeContent()
	if stored.SEOTitle == "" || stored.SEOTitle == legacyHomeSEOTitle {
		stored.SEOTitle = def.SEOTitle
	}
	if stored.SEODescription == "" || stored.SEODescription == legacyHomeSEODescription {
		stored.SEODescription = stored.HeroSubtitle
		if stored.SEODescription == "" || stored.SEODescription == legacyHomeSEODescription {
			stored.SEODescription = def.SEODescription
		}
	}
	if stored.SEOImageURL == "" {
		stored.SEOImageURL = def.SEOImageURL
	}
	if len(stored.CategoryTiles) == 0 {
		stored.CategoryTiles = def.CategoryTiles
	} else {
		hasJournal := false
		for _, tile := range stored.CategoryTiles {
			if tile.URL == "/journal" {
				hasJournal = true
				break
			}
		}
		if !hasJournal {
			stored.CategoryTiles = append(stored.CategoryTiles, domain.HomeCategoryTile{
				Label: "Журнал", URL: "/journal", ImageURL: "/images/home/journal.jpg",
			})
		}
	}
	if stored.AboutTitle == "" {
		stored.AboutTitle = def.AboutTitle
	}
	if stored.AboutText == "" {
		benefits := stored.Benefits
		if len(benefits) == 0 {
			benefits = def.Benefits
		}
		var parts []string
		for _, b := range benefits {
			if t := strings.TrimSpace(b.Text); t != "" {
				parts = append(parts, t)
			}
		}
		if len(parts) > 0 {
			stored.AboutText = strings.Join(parts, "\n\n")
		} else {
			stored.AboutText = def.AboutText
		}
	}
	if stored.AboutImageURL == "" {
		stored.AboutImageURL = def.AboutImageURL
	}
	if stored.AboutButtonLabel == "" {
		stored.AboutButtonLabel = def.AboutButtonLabel
	}
	if stored.AboutButtonURL == "" {
		stored.AboutButtonURL = def.AboutButtonURL
	}
	if stored.Cta.Title == "" {
		stored.Cta = def.Cta
	}
	if stored.StatsTitle == "" {
		stored.StatsTitle = def.StatsTitle
	}
	if len(stored.Stats) == 0 {
		stored.Stats = def.Stats
	}
	if len(stored.Benefits) == 0 {
		stored.Benefits = def.Benefits
	}
	if len(stored.FAQ) == 0 {
		stored.FAQ = def.FAQ
	}
	return stored
}

func defaultPortalHubContent() domain.PortalHubContent {
	return domain.PortalHubContent{
		Title: seoPortalHomeTitle,
		Lead:  seoPortalHomeLead,
		Cards: []domain.PortalHubCard{
			{
				ID:       "guides",
				Title:    "Гіди та екскурсії",
				ImageURL: "/images/home/guides.jpg",
				Text:     portalHubGuidesText,
			},
			{
				ID:       "transport",
				Title:    "Перевезення",
				ImageURL: "/images/home/transport.jpg",
				Text:     portalHubTransportText,
			},
			{
				ID:       "services",
				Title:    "Послуги",
				ImageURL: "/images/home/services.jpg",
				Text:     portalHubServicesText,
			},
		},
	}
}

func mergePortalHubContent(stored domain.PortalHubContent) domain.PortalHubContent {
	def := defaultPortalHubContent()
	if strings.TrimSpace(stored.Title) == "" {
		stored.Title = def.Title
	}
	if strings.TrimSpace(stored.Lead) == "" {
		stored.Lead = def.Lead
	}
	byID := map[string]domain.PortalHubCard{}
	for _, card := range stored.Cards {
		if card.ID != "" {
			byID[card.ID] = card
		}
	}
	out := make([]domain.PortalHubCard, 0, len(def.Cards))
	for _, card := range def.Cards {
		if found, ok := byID[card.ID]; ok {
			if strings.TrimSpace(found.Title) != "" {
				card.Title = found.Title
			}
			if strings.TrimSpace(found.Text) != "" {
				card.Text = found.Text
			}
			if strings.TrimSpace(found.ImageURL) != "" {
				card.ImageURL = found.ImageURL
			}
		}
		out = append(out, card)
	}
	stored.Cards = out
	return stored
}

func defaultFooterContent() domain.FooterContent {
	return domain.FooterContent{
		Phone:       "+380 44 000 00 00",
		Email:       "hello@gaido.example",
		Description: "Каталог гідів та авторських екскурсій. Прямий контакт без посередників.",
		Copyright:   "Gaido UA",
	}
}

func defaultTransportFooter() domain.FooterContent {
	return domain.FooterContent{
		Description: "Каталог українських перевізників та автобусні квитки.",
		Email:       "helpgaido@gmail.com",
		Telegram:    "gaido_ua_bot",
		Copyright:   "Gaido UA",
		Columns: []domain.FooterColumn{
			{Title: "Пасажирам", Links: []domain.FooterLink{
				{Label: "Пошук рейсів", URL: "/search"},
				{Label: "Напрямки", URL: "/cities"},
				{Label: "Мої бронювання", URL: "/account/bookings"},
			}},
			{Title: "Перевізникам", Links: []domain.FooterLink{
				{Label: "Стати перевізником", URL: "/register/driver"},
				{Label: "Кабінет перевізника", URL: "/account/rides"},
				{Label: "Підписка", URL: "/account/carrier/billing"},
			}},
			{Title: "Правова інформація", Links: []domain.FooterLink{
				{Label: "Конфіденційність", URL: "/legal/privacy"},
				{Label: "Правила сайту", URL: "/legal/site-rules"},
			}},
		},
	}
}

func defaultServicesFooter() domain.FooterContent {
	return domain.FooterContent{
		Description: "Каталог україномовних спеціалістів, бізнесів та послуг за кордоном.",
		Email:       "helpgaido@gmail.com",
		Telegram:    "gaido_ua_bot",
		Copyright:   "Gaido UA",
		Columns: []domain.FooterColumn{
			{Title: "Сервіси", Links: []domain.FooterLink{
				{Label: "Каталог сервісів", URL: "/katalog"},
				{Label: "Вакансії", URL: "/vakansii"},
				{Label: "Форум", URL: "/forum"},
			}},
			{Title: "Фахівцям", Links: []domain.FooterLink{
				{Label: "Додати сервіс", URL: "/account/provider"},
				{Label: "Мої оголошення", URL: "/account/ogoloshennia"},
				{Label: "Правила форуму", URL: "/forum/pravyla"},
			}},
			{Title: "Правова інформація", Links: []domain.FooterLink{
				{Label: "Конфіденційність", URL: "/legal/privacy"},
				{Label: "Правила сайту", URL: "/legal/site-rules"},
				{Label: "Правила розміщення", URL: "/legal/placement-rules"},
			}},
		},
	}
}
func defaultLegalContent() domain.LegalContent {
	return domain.LegalContent{
		PrivacyPolicy:  domain.LegalPage{Title: "Політика конфіденційності", BodyHTML: ""},
		SiteRules:      domain.LegalPage{Title: "Правила сайту", BodyHTML: ""},
		PlacementRules: domain.LegalPage{Title: "Правила розміщення", BodyHTML: ""},
	}
}

func defaultAboutContent() domain.AboutPageContent {
	return domain.AboutPageContent{
		HeroEyebrow: "Про Gaido",
		HeroTitle:   "Будь своїм серед своїх",
		HeroLead:    "Каталог українських гідів та авторських екскурсій — щоб легко знайти своїх у будь-якому місті світу.",
		Story: []string{
			"Gaido — інформаційна платформа для українців за кордоном: гіди, екскурсії та прямий контакт без посередників.",
			"Українці сьогодні живуть у різних країнах, відкривають власні справи, працюють, подорожують і будують нове життя. І де б ми не опинилися, нам важливо мати поруч своїх.",
			"Для мандрівників — щоб подорожі ставали цікавішими: знайти людину, яка знає місто, допоможе його відкрити й розповість про місця рідною мовою.",
			"Неважливо, чи ви живете за кордоном уже давно, чи приїхали лише на кілька днів — Gaido допомагає знайти гіда й звʼязатися з ним безпосередньо.",
		},
		Belief:        "Ми віримо, що де б не жили українці, вони не повинні почуватися чужими. Нас багато, і ми можемо бути ближчими одне до одного.",
		AudienceTitle: "Для кого Gaido",
		AudienceLead:  "Gaido створена для українців у всьому світі — незалежно від того, де вони живуть, працюють, подорожують чи лише тимчасово перебувають.",
		Audience: []domain.AboutAudienceItem{
			{Title: "Для мандрівників", Description: "Щоб подорожі ставали цікавішими та теплішими — з гідами, маршрутами та рідною мовою."},
			{Title: "Для тих, хто живе за кордоном", Description: "Для українців, які вже давно оселилися за кордоном або щойно приїхали і шукають своїх."},
			{Title: "Для гідів", Description: "Щоб українські гіди були помітними й знаходили мандрівників, яким близька рідна мова."},
			{Title: "Для тих, хто шукає екскурсії", Description: "Авторські маршрути від місцевих — оберіть програму та звʼяжіться напряму."},
		},
		Disclaimer: "Gaido не надає екскурсійних послуг. Ми є інформаційною платформою, яка допомагає знайти гіда чи екскурсію і звʼязатися з автором безпосередньо.",
		Mission:    "Ми створюємо простір, де українці можуть бути помітними, знаходити одне одного та залишатися частиною своєї спільноти.",
		Tagline:    "Гайдамо мандрувати, дізнаватись, знайомитись, обʼєднуватись!",
		Closing:    "Будь своїм серед своїх — де б ти не був.",
	}
}
