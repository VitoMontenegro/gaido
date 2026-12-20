package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/http/response"
)

func isLikelyBotUA(ua string) bool {
	s := strings.ToLower(ua)
	if s == "" {
		return false
	}
	for _, tok := range []string{"bot", "crawler", "spider", "slurp", "lighthouse", "headless", "ahrefs", "semrush", "yandex", "bingpreview", "facebookexternalhit"} {
		if strings.Contains(s, tok) {
			return true
		}
	}
	return false
}

func isAdminOrStaffContext(r *http.Request) bool {
	return internalFunnelViewer(r.Context(), 0, 0)
}

type catalogEventReq struct {
	EventType  string `json:"event_type"`
	CountryID  *int64 `json:"country_id"`
	CityID     *int64 `json:"city_id"`
	GuideID    *int64 `json:"guide_id"`
	SessionKey string `json:"session_key"`
}

// TrackCatalogEvent фіксує перегляди та кліки по країнах, містах і картках гідів.
// Трафік адмінів, модераторів, impersonation-сесій і ботів повністю ігнорується.
func (h *Handlers) TrackCatalogEvent(w http.ResponseWriter, r *http.Request) {
	if isAdminOrStaffContext(r) || isLikelyBotUA(r.UserAgent()) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var req catalogEventReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	switch req.EventType {
	case "country_view", "city_view", "country_click", "city_click", "guide_card_click":
	default:
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	session := strings.TrimSpace(req.SessionKey)
	if utf8.RuneCountInString(session) > 64 {
		session = session[:64]
	}
	// Унікалізуємо перегляди сторінки країни/міста в межах однієї сесії за добу.
	if (req.EventType == "country_view" || req.EventType == "city_view") && session != "" {
		var exists int
		err := h.DB.Pool.QueryRow(r.Context(), `
			SELECT 1 FROM catalog_click_events
			WHERE event_type = $1
			  AND COALESCE(country_id, 0) = COALESCE($2, 0)
			  AND COALESCE(city_id, 0) = COALESCE($3, 0)
			  AND session_key = $4
			  AND (timezone('UTC', created_at))::date = (timezone('UTC', NOW()))::date
			LIMIT 1
		`, req.EventType, req.CountryID, req.CityID, session).Scan(&exists)
		if err == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	_, _ = h.DB.Pool.Exec(r.Context(), `
		INSERT INTO catalog_click_events (event_type, country_id, city_id, guide_id, session_key)
		VALUES ($1, $2, $3, $4, $5)
	`, req.EventType, req.CountryID, req.CityID, req.GuideID, session)
	w.WriteHeader(http.StatusNoContent)
}

type countryRankRow struct {
	CountryID      int64  `json:"country_id"`
	CountrySlug    string `json:"country_slug"`
	CountryName    string `json:"country_name"`
	Views          int    `json:"views"`
	Clicks         int    `json:"clicks"`
	UniqueSessions int    `json:"unique_sessions"`
	TotalActions   int    `json:"total_actions"`
}

type cityRankRow struct {
	CityID         int64  `json:"city_id"`
	CitySlug       string `json:"city_slug"`
	CityName       string `json:"city_name"`
	CountryName    string `json:"country_name"`
	Views          int    `json:"views"`
	Clicks         int    `json:"clicks"`
	UniqueSessions int    `json:"unique_sessions"`
	TotalActions   int    `json:"total_actions"`
}

type guideRankRow struct {
	GuideID        int64  `json:"guide_id"`
	DisplayName    string `json:"display_name"`
	Slug           string `json:"slug"`
	ProfileViews   int    `json:"profile_views"`
	ExcursionViews int    `json:"excursion_views"`
	CardClicks     int    `json:"card_clicks"`
	ContactClicks  int    `json:"contact_clicks"`
	Inquiries      int    `json:"inquiries"`
	TotalClicks    int    `json:"total_clicks"`
}

// AdminAnalyticsRankings — зведені рейтинги країн, міст і гідів для адміністратора.
func (h *Handlers) AdminAnalyticsRankings(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	switch days {
	case 7, 28, 90, 365:
	default:
		days = 28
	}
	now := time.Now().UTC()
	since := now.AddDate(0, 0, -days)

	countries := []countryRankRow{}
	if rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT co.id, co.slug, co.name,
		       COUNT(*) FILTER (WHERE e.event_type = 'country_view') AS views,
		       COUNT(*) FILTER (WHERE e.event_type IN ('country_click', 'city_click', 'guide_card_click')) AS clicks,
		       COUNT(DISTINCT NULLIF(e.session_key, '')) AS uniq
		FROM catalog_click_events e
		JOIN countries co ON co.id = e.country_id
		WHERE e.created_at >= $1
		GROUP BY co.id, co.slug, co.name
		ORDER BY (COUNT(*)) DESC, views DESC
		LIMIT 50
	`, since); err == nil {
		for rows.Next() {
			var row countryRankRow
			if rows.Scan(&row.CountryID, &row.CountrySlug, &row.CountryName, &row.Views, &row.Clicks, &row.UniqueSessions) == nil {
				row.TotalActions = row.Views + row.Clicks
				countries = append(countries, row)
			}
		}
		rows.Close()
	}

	cities := []cityRankRow{}
	if rows, err := h.DB.Pool.Query(r.Context(), `
		SELECT c.id, c.slug, c.name, COALESCE(co.name, ''),
		       COUNT(*) FILTER (WHERE e.event_type = 'city_view') AS views,
		       COUNT(*) FILTER (WHERE e.event_type IN ('city_click', 'guide_card_click')) AS clicks,
		       COUNT(DISTINCT NULLIF(e.session_key, '')) AS uniq
		FROM catalog_click_events e
		JOIN cities c ON c.id = e.city_id
		LEFT JOIN countries co ON co.id = c.country_id
		WHERE e.created_at >= $1
		GROUP BY c.id, c.slug, c.name, co.name
		ORDER BY (COUNT(*)) DESC, views DESC
		LIMIT 50
	`, since); err == nil {
		for rows.Next() {
			var row cityRankRow
			if rows.Scan(&row.CityID, &row.CitySlug, &row.CityName, &row.CountryName, &row.Views, &row.Clicks, &row.UniqueSessions) == nil {
				row.TotalActions = row.Views + row.Clicks
				cities = append(cities, row)
			}
		}
		rows.Close()
	}

	guides := []guideRankRow{}
	if rows, err := h.DB.Pool.Query(r.Context(), `
		WITH funnel AS (
			SELECT guide_id,
			       COUNT(*) FILTER (WHERE event_type = 'profile_view') AS profile_views,
			       COUNT(*) FILTER (WHERE event_type = 'excursion_view') AS excursion_views,
			       COUNT(*) FILTER (WHERE event_type = 'contact_click') AS contact_clicks
			FROM guide_funnel_events
			WHERE created_at >= $1
			GROUP BY guide_id
		),
		cards AS (
			SELECT guide_id, COUNT(*) AS card_clicks
			FROM catalog_click_events
			WHERE created_at >= $1 AND event_type = 'guide_card_click' AND guide_id IS NOT NULL
			GROUP BY guide_id
		),
		inqs AS (
			SELECT guide_id, COUNT(*) AS inquiries
			FROM inquiries
			WHERE created_at >= $1
			GROUP BY guide_id
		)
		SELECT gp.id, gp.display_name, gp.website_slug,
		       COALESCE(f.profile_views, 0),
		       COALESCE(f.excursion_views, 0),
		       COALESCE(c.card_clicks, 0),
		       COALESCE(f.contact_clicks, 0),
		       COALESCE(i.inquiries, 0)
		FROM guide_profiles gp
		LEFT JOIN funnel f ON f.guide_id = gp.id
		LEFT JOIN cards c ON c.guide_id = gp.id
		LEFT JOIN inqs i ON i.guide_id = gp.id
		WHERE COALESCE(f.profile_views, 0) + COALESCE(f.excursion_views, 0) + COALESCE(c.card_clicks, 0) + COALESCE(f.contact_clicks, 0) + COALESCE(i.inquiries, 0) > 0
		ORDER BY (COALESCE(f.contact_clicks, 0) + COALESCE(c.card_clicks, 0)) DESC,
		         (COALESCE(f.profile_views, 0) + COALESCE(f.excursion_views, 0)) DESC
		LIMIT 50
	`, since); err == nil {
		for rows.Next() {
			var row guideRankRow
			if rows.Scan(
				&row.GuideID, &row.DisplayName, &row.Slug,
				&row.ProfileViews, &row.ExcursionViews, &row.CardClicks, &row.ContactClicks, &row.Inquiries,
			) == nil {
				row.TotalClicks = row.CardClicks + row.ContactClicks
				guides = append(guides, row)
			}
		}
		rows.Close()
	}

	var totalCountryViews, totalCityViews, totalGuideClicks, totalProfileViews int
	for _, c := range countries {
		totalCountryViews += c.Views
	}
	for _, c := range cities {
		totalCityViews += c.Views
	}
	for _, g := range guides {
		totalGuideClicks += g.TotalClicks
		totalProfileViews += g.ProfileViews + g.ExcursionViews
	}

	response.JSON(w, r, 200, map[string]any{
		"days": days,
		"from": since.Format("2006-01-02"),
		"to":   now.Format("2006-01-02"),
		"summary": map[string]int{
			"country_views":       totalCountryViews,
			"city_views":          totalCityViews,
			"guide_profile_views": totalProfileViews,
			"guide_clicks":        totalGuideClicks,
		},
		"countries": countries,
		"cities":    cities,
		"guides":    guides,
	})
}
