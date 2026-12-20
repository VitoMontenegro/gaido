package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

type longExcursionCandidate struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Slug            string  `json:"slug"`
	Status          string  `json:"status"`
	DurationMinutes int     `json:"duration_minutes"`
	DurationDays    int     `json:"duration_days"`
	CityName        string  `json:"city_name"`
	CountryName     string  `json:"country_name"`
	GuideID         int64   `json:"guide_id"`
	GuideName       string  `json:"guide_name"`
	PriceFrom       float64 `json:"price_from"`
	Currency        string  `json:"currency"`
	Decision        string  `json:"decision"` // "migrate" (>24h) | "review" (==24h / 1 day)
}

type excursionMigrationHistoryRow struct {
	ID                  int64      `json:"id"`
	ExcursionID         int64      `json:"excursion_id"`
	ExcursionTitle      string     `json:"excursion_title"`
	TourID              int64      `json:"tour_id"`
	TourTitle           string     `json:"tour_title"`
	TourSlug            string     `json:"tour_slug"`
	PrevExcursionStatus string     `json:"prev_excursion_status"`
	Status              string     `json:"status"`
	DurationMinutes     int        `json:"duration_minutes"`
	CreatedAt           time.Time  `json:"created_at"`
	RolledBackAt        *time.Time `json:"rolled_back_at,omitempty"`
}

// AdminLongExcursionsDryRun — пошук екскурсій тривалістю >= 24 год без змін у БД.
func (h *Handlers) AdminLongExcursionsDryRun(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT e.id, e.title, e.slug, e.status, COALESCE(e.duration_minutes, 0),
		       COALESCE(c.name, ''), COALESCE(co.name, ''),
		       e.guide_id, COALESCE(gp.display_name, ''),
		       COALESCE(e.price_from, 0), COALESCE(e.currency, 'EUR')
		FROM excursions e
		LEFT JOIN cities c ON c.id = e.city_id
		LEFT JOIN countries co ON co.id = c.country_id
		LEFT JOIN guide_profiles gp ON gp.id = e.guide_id
		WHERE COALESCE(e.duration_minutes, 0) >= 1440
		  AND e.status <> 'MOVED_TO_TOUR'
		ORDER BY e.duration_minutes DESC, e.id DESC
	`)
	if err != nil {
		h.Log.Error("long excursions dry-run", "err", err)
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer rows.Close()

	candidates := []longExcursionCandidate{}
	needsReview := []longExcursionCandidate{}
	for rows.Next() {
		var c longExcursionCandidate
		if err := rows.Scan(
			&c.ID, &c.Title, &c.Slug, &c.Status, &c.DurationMinutes,
			&c.CityName, &c.CountryName, &c.GuideID, &c.GuideName,
			&c.PriceFrom, &c.Currency,
		); err != nil {
			continue
		}
		c.DurationDays = int(math.Ceil(float64(c.DurationMinutes) / 1440.0))
		if c.DurationMinutes > 1440 {
			c.Decision = "migrate"
			candidates = append(candidates, c)
		} else {
			c.Decision = "review"
			needsReview = append(needsReview, c)
		}
	}
	response.JSON(w, r, 200, map[string]any{
		"candidates":   candidates,
		"needs_review": needsReview,
	})
}

// AdminMigrateLongExcursions — ідемпотентне перенесення обраних екскурсій у розділ «Тури»
// зі статусом «Очікує оплати / підтвердження адміністратора» (PENDING + awaiting_payment=true).
func (h *Handlers) AdminMigrateLongExcursions(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExcursionIDs []int64 `json:"excursion_ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil || len(req.ExcursionIDs) == 0 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Оберіть хоча б одну екскурсію для перенесення", 400))
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())

	type migratedResult struct {
		ExcursionID int64  `json:"excursion_id"`
		TourID      int64  `json:"tour_id"`
		Title       string `json:"title"`
		Skipped     bool   `json:"skipped,omitempty"`
	}
	results := make([]migratedResult, 0, len(req.ExcursionIDs))
	var adminSummaryLines []string

	for _, excID := range req.ExcursionIDs {
		res, guideEmail, guideName, err := h.migrateOneExcursionToTour(r.Context(), adminID, excID)
		if err != nil {
			h.Log.Error("migrate excursion to tour", "excursion_id", excID, "err", err)
			continue
		}
		results = append(results, migratedResult{
			ExcursionID: excID,
			TourID:      res.tourID,
			Title:       res.title,
			Skipped:     res.skipped,
		})
		if !res.skipped {
			adminSummaryLines = append(adminSummaryLines, fmt.Sprintf("Екскурсія #%d «%s» → Тур #%d (гід: %s)", excID, res.title, res.tourID, guideName))
			if guideEmail != "" {
				h.sendMailAsync(guideEmail, mailsvc.ExcursionMigratedGuideLetter(guideName, res.title, res.tourID), "excursion_migrated_guide")
			}
			h.auditTour(r, adminID, "EXCURSION_MIGRATED_TO_TOUR", "tour", res.tourID, fmt.Sprintf("from excursion #%d", excID))
		}
	}

	if len(adminSummaryLines) > 0 && h.Mail != nil {
		lines := append([]string(nil), adminSummaryLines...)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			ids, err := h.Users.ListAdminIDs(ctx)
			if err != nil {
				return
			}
			letter := mailsvc.ExcursionMigratedAdminSummaryLetter(lines)
			for _, id := range ids {
				if u, err := h.Users.GetByID(ctx, id); err == nil && u != nil && strings.TrimSpace(u.Email) != "" {
					_ = h.Mail.SendHTML(ctx, strings.TrimSpace(u.Email), letter.Subject, letter.Text, letter.HTML)
				}
			}
		}()
	}

	response.JSON(w, r, 200, map[string]any{"migrated": results})
}

type oneMigrationOut struct {
	tourID  int64
	title   string
	skipped bool
}

func (h *Handlers) migrateOneExcursionToTour(ctx context.Context, adminID, excID int64) (oneMigrationOut, string, string, error) {
	// Ідемпотентність: якщо вже перенесено, повертаємо існуючий тур.
	var existingTourID int64
	if err := h.DB.Pool.QueryRow(ctx, `
		SELECT tour_id FROM excursion_tour_migrations WHERE excursion_id = $1 AND status = 'migrated'
	`, excID).Scan(&existingTourID); err == nil && existingTourID > 0 {
		return oneMigrationOut{tourID: existingTourID, skipped: true}, "", "", nil
	}

	e, err := h.Exc.GetByID(ctx, excID)
	if err != nil || e == nil {
		return oneMigrationOut{}, "", "", fmt.Errorf("excursion not found: %d", excID)
	}
	g, err := h.Guides.GetByID(ctx, e.GuideID)
	if err != nil || g == nil {
		return oneMigrationOut{}, "", "", fmt.Errorf("guide not found: %d", e.GuideID)
	}

	// Забезпечуємо наявність профілю організатора для цього користувача.
	org, err := h.Tours.GetOrganizerByUserID(ctx, g.UserID)
	if err != nil {
		return oneMigrationOut{}, "", "", err
	}
	if org == nil {
		gid := g.ID
		newOrg := &tour.Organizer{
			UserID:   g.UserID,
			Kind:     tour.OrganizerIndividual,
			Name:     firstNonEmptyStr(g.DisplayName, g.FirstName+" "+g.LastName, "Організатор"),
			About:    g.About,
			LogoURL:  g.AvatarURL,
			Phone:    g.Phone,
			Email:    g.Email,
			Telegram: g.Telegram,
			Viber:    g.Viber,
			Whatsapp: g.Whatsapp,
			GuideID:  &gid,
		}
		if err := h.Tours.UpsertOrganizer(ctx, newOrg); err != nil {
			return oneMigrationOut{}, "", "", err
		}
		org, err = h.Tours.GetOrganizerByUserID(ctx, g.UserID)
		if err != nil || org == nil {
			return oneMigrationOut{}, "", "", fmt.Errorf("failed to create organizer")
		}
	}

	// Визначаємо країну та місто екскурсії.
	var countryID *int64
	var cityName string
	var cid int64
	if err := h.DB.Pool.QueryRow(ctx, `SELECT country_id, name FROM cities WHERE id = $1`, e.CityID).Scan(&cid, &cityName); err == nil && cid > 0 {
		countryID = &cid
	}

	days := int(math.Ceil(float64(e.DurationMinutes) / 1440.0))
	if days < tour.MinDurationDays {
		days = tour.MinDurationDays
	}
	if days > tour.MaxDurationDays {
		days = tour.MaxDurationDays
	}
	currency := strings.ToUpper(strings.TrimSpace(e.Currency))
	switch currency {
	case "EUR", "UAH", "USD", "PLN":
	default:
		currency = "EUR"
	}
	price := e.PriceFrom
	if price <= 0 {
		price = 1
	}
	maxPart := e.MaxGuests
	if maxPart < 1 {
		maxPart = 10
	}

	descHTML := e.BodyHTML
	if e.DescriptionHTML != nil && strings.TrimSpace(*e.DescriptionHTML) != "" {
		descHTML = *e.DescriptionHTML
	}
	gallery := []string{}
	if e.CoverImageURL != "" {
		gallery = append(gallery, e.CoverImageURL)
	}
	if mediaRows, err := h.DB.Pool.Query(ctx, `SELECT public_storage_key FROM media WHERE owner_type = 'EXCURSION' AND owner_id = $1 AND public_storage_key <> '' ORDER BY id ASC`, e.ID); err == nil {
		for mediaRows.Next() {
			var k string
			if mediaRows.Scan(&k) == nil && k != "" && k != e.CoverImageURL {
				gallery = append(gallery, k)
			}
		}
		mediaRows.Close()
	}

	fields := tour.Fields{
		Title:           e.Title,
		CountryID:       countryID,
		Destination:     cityName,
		DurationDays:    days,
		Price:           price,
		Currency:        currency,
		MaxParticipants: maxPart,
		CoverImageURL:   e.CoverImageURL,
		Content: tour.Content{
			StartCity:       cityName,
			EndCity:         cityName,
			Summary:         clip(e.Description, 600),
			DescriptionHTML: descHTML,
			PriceIncludes:   e.IncludedItems,
			PriceExcludes:   e.ExcludedItems,
			BookingTerms:    e.OrganizationalDetails,
			Gallery:         gallery,
		},
	}
	tour.Normalize(&fields, tourSanitizers)

	tourID, err := h.Tours.CreateTour(ctx, org.ID, fields)
	if err != nil {
		return oneMigrationOut{}, "", "", err
	}

	// Переводимо створений тур у PENDING + awaiting_payment=true (не публікуємо до оплати/підтвердження),
	// генеруємо стабільний slug для 301-редиректу.
	tourSlug := slugForTour(fields.Title, tourID)
	tx, err := h.DB.Pool.Begin(ctx)
	if err != nil {
		return oneMigrationOut{}, "", "", err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE tours SET status = 'PENDING', awaiting_payment = TRUE, slug = $2, submitted_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`, tourID, tourSlug); err != nil {
		return oneMigrationOut{}, "", "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE excursions SET status = 'MOVED_TO_TOUR', migrated_to_tour_id = $2, updated_at = NOW()
		WHERE id = $1
	`, e.ID, tourID); err != nil {
		return oneMigrationOut{}, "", "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO excursion_tour_migrations (excursion_id, tour_id, prev_excursion_status, migrated_by, status, duration_minutes)
		VALUES ($1, $2, $3, $4, 'migrated', $5)
	`, e.ID, tourID, e.Status, adminID, e.DurationMinutes); err != nil {
		return oneMigrationOut{}, "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return oneMigrationOut{}, "", "", err
	}

	guideEmail := strings.TrimSpace(g.Email)
	if guideEmail == "" {
		if u, err := h.Users.GetByID(ctx, g.UserID); err == nil && u != nil {
			guideEmail = strings.TrimSpace(u.Email)
		}
	}
	return oneMigrationOut{tourID: tourID, title: e.Title}, guideEmail, g.DisplayName, nil
}

// AdminRollbackLongExcursion — оборотний відкат перенесеної екскурсії.
func (h *Handlers) AdminRollbackLongExcursion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MigrationID int64 `json:"migration_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil || req.MigrationID <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	adminID := middleware.UserIDFromContext(r.Context())
	ctx := r.Context()

	tx, err := h.DB.Pool.Begin(ctx)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer tx.Rollback(ctx)

	var excID, tourID int64
	var prevStatus, status string
	err = tx.QueryRow(ctx, `
		SELECT excursion_id, tour_id, prev_excursion_status, status
		FROM excursion_tour_migrations WHERE id = $1 FOR UPDATE
	`, req.MigrationID).Scan(&excID, &tourID, &prevStatus, &status)
	if err != nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if status != "migrated" {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "Міграцію вже відкочено", 409))
		return
	}
	if _, err := tx.Exec(ctx, `
		UPDATE excursions SET status = $2, migrated_to_tour_id = NULL, updated_at = NOW() WHERE id = $1
	`, excID, prevStatus); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	// Якщо тур ще не опублікований — переводимо в чернетку (або видаляємо якщо немає заявок).
	_, _ = tx.Exec(ctx, `
		UPDATE tours SET status = 'DRAFT', awaiting_payment = FALSE, updated_at = NOW()
		WHERE id = $1 AND status = 'PENDING'
	`, tourID)
	if _, err := tx.Exec(ctx, `
		UPDATE excursion_tour_migrations SET status = 'rolled_back', rolled_back_at = NOW() WHERE id = $1
	`, req.MigrationID); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	h.auditTour(r, adminID, "EXCURSION_MIGRATION_ROLLBACK", "tour", tourID, fmt.Sprintf("restored excursion #%d", excID))
	response.JSON(w, r, 200, map[string]string{"status": "rolled_back"})
}

// AdminLongExcursionsHistory — журнал перенесень екскурсій у тури.
func (h *Handlers) AdminLongExcursionsHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT m.id, m.excursion_id, COALESCE(e.title, ''), m.tour_id, COALESCE(t.title, ''), COALESCE(t.slug, ''),
		       m.prev_excursion_status, m.status, m.duration_minutes, m.created_at, m.rolled_back_at
		FROM excursion_tour_migrations m
		LEFT JOIN excursions e ON e.id = m.excursion_id
		LEFT JOIN tours t ON t.id = m.tour_id
		ORDER BY m.created_at DESC
		LIMIT 200
	`)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	defer rows.Close()
	items := []excursionMigrationHistoryRow{}
	for rows.Next() {
		var row excursionMigrationHistoryRow
		if err := rows.Scan(
			&row.ID, &row.ExcursionID, &row.ExcursionTitle, &row.TourID, &row.TourTitle, &row.TourSlug,
			&row.PrevExcursionStatus, &row.Status, &row.DurationMinutes, &row.CreatedAt, &row.RolledBackAt,
		); err == nil {
			items = append(items, row)
		}
	}
	response.JSON(w, r, 200, map[string]any{"items": items})
}
