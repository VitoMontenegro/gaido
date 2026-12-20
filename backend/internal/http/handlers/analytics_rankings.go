package handlers

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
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

type geoCacheEntry struct {
	country string
	city    string
	ts      time.Time
}

var (
	visitorGeoCache sync.Map
	geoHTTPClient   = &http.Client{Timeout: 2 * time.Second}
)

func extractClientIP(r *http.Request) string {
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return ip.String()
		}
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if ip := net.ParseIP(p); ip != nil && !isPrivateOrLoopback(ip) {
				return ip.String()
			}
		}
		if ip := net.ParseIP(strings.TrimSpace(parts[0])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		if ip := net.ParseIP(host); ip != nil {
			return ip.String()
		}
	}
	if ip := net.ParseIP(strings.TrimSpace(r.RemoteAddr)); ip != nil {
		return ip.String()
	}
	return ""
}

func isPrivateOrLoopback(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func extractVisitorGeo(r *http.Request) (ipStr, country, city string, needsLookup bool) {
	ipStr = extractClientIP(r)
	country = strings.TrimSpace(r.Header.Get("CF-IPCountry"))
	if country == "" || country == "XX" || country == "T1" {
		country = strings.TrimSpace(r.Header.Get("X-Geo-Country"))
	}
	city = strings.TrimSpace(r.Header.Get("CF-IPCity"))
	if city == "" {
		city = strings.TrimSpace(r.Header.Get("X-Geo-City"))
	}
	if len(country) > 64 {
		country = country[:64]
	}
	if len(city) > 96 {
		city = city[:96]
	}
	if country != "" || ipStr == "" {
		return ipStr, country, city, false
	}
	ip := net.ParseIP(ipStr)
	if ip == nil || isPrivateOrLoopback(ip) {
		return ipStr, "", "", false
	}
	if v, ok := visitorGeoCache.Load(ipStr); ok {
		entry := v.(geoCacheEntry)
		if time.Since(entry.ts) < 24*time.Hour {
			return ipStr, entry.country, entry.city, false
		}
	}
	return ipStr, "", "", true
}

func (h *Handlers) enrichVisitorGeoAsync(table string, rowID int64, ipStr string) {
	if rowID <= 0 || ipStr == "" {
		return
	}
	if table != "catalog_click_events" && table != "guide_funnel_events" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://ip-api.com/json/"+ipStr+"?fields=status,country,city", nil)
		if err != nil {
			return
		}
		resp, err := geoHTTPClient.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		var res struct {
			Status  string `json:"status"`
			Country string `json:"country"`
			City    string `json:"city"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil || res.Status != "success" {
			return
		}
		country := strings.TrimSpace(res.Country)
		city := strings.TrimSpace(res.City)
		if len(country) > 64 {
			country = country[:64]
		}
		if len(city) > 96 {
			city = city[:96]
		}
		visitorGeoCache.Store(ipStr, geoCacheEntry{country: country, city: city, ts: time.Now()})
		if country == "" && city == "" {
			return
		}
		if table == "catalog_click_events" {
			_, _ = h.DB.Pool.Exec(ctx, `UPDATE catalog_click_events SET visitor_country=$1, visitor_city=$2 WHERE id=$3`, country, city, rowID)
		} else {
			_, _ = h.DB.Pool.Exec(ctx, `UPDATE guide_funnel_events SET visitor_country=$1, visitor_city=$2 WHERE id=$3`, country, city, rowID)
		}
	}()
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
	vIP, vCountry, vCity, needsLookup := extractVisitorGeo(r)
	var id int64
	if err := h.DB.Pool.QueryRow(r.Context(), `
		INSERT INTO catalog_click_events (event_type, country_id, city_id, guide_id, session_key, visitor_country, visitor_city, visitor_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, req.EventType, req.CountryID, req.CityID, req.GuideID, session, vCountry, vCity, vIP).Scan(&id); err == nil && id > 0 && needsLookup {
		h.enrichVisitorGeoAsync("catalog_click_events", id, vIP)
	}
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
	CountryID      int64  `json:"country_id"`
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
	CityName       string `json:"city_name"`
	CountryName    string `json:"country_name"`
	ProfileViews   int    `json:"profile_views"`
	ExcursionViews int    `json:"excursion_views"`
	CardClicks     int    `json:"card_clicks"`
	ContactClicks  int    `json:"contact_clicks"`
	Inquiries      int    `json:"inquiries"`
	TotalClicks    int    `json:"total_clicks"`
}

// AdminAnalyticsRankings — зведені рейтинги країн, міст і гідів для адміністратора.
// Включає як прямі події каталогу (catalog_click_events), так і історичні події по гідах/екскурсіях
// (guide_funnel_events), з повним виключенням адмінів, модераторів і переглядів власним гідом.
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
		WITH primary_city AS (
			SELECT DISTINCT ON (guide_id) guide_id, city_id
			FROM guide_cities
			WHERE is_active
			ORDER BY guide_id, is_primary DESC, id ASC
		),
		real_funnel AS (
			SELECT e.event_type, e.session_key,
			       COALESCE(c_ex.country_id, c_gc.country_id, gp.country_id) AS country_id
			FROM guide_funnel_events e
			JOIN guide_profiles gp ON gp.id = e.guide_id
			LEFT JOIN users u ON u.id = e.user_id
			LEFT JOIN excursions ex ON ex.id = e.excursion_id
			LEFT JOIN cities c_ex ON c_ex.id = ex.city_id
			LEFT JOIN primary_city pc ON pc.guide_id = gp.id
			LEFT JOIN cities c_gc ON c_gc.id = pc.city_id
			WHERE e.created_at >= $1
			  AND NOT (
			      (e.user_id IS NOT NULL AND e.user_id = gp.user_id)
			      OR COALESCE('ROLE_ADMIN' = ANY(u.roles), false)
			      OR COALESCE('ROLE_MODERATOR' = ANY(u.roles), false)
			  )
		),
		all_events AS (
			SELECT e.country_id,
			       CASE WHEN e.event_type = 'country_view' THEN 1 ELSE 0 END AS is_view,
			       CASE WHEN e.event_type IN ('country_click', 'city_click', 'guide_card_click') THEN 1 ELSE 0 END AS is_click,
			       e.session_key
			FROM catalog_click_events e
			WHERE e.created_at >= $1 AND e.country_id IS NOT NULL
			UNION ALL
			SELECT rf.country_id,
			       CASE WHEN rf.event_type IN ('profile_view', 'excursion_view') THEN 1 ELSE 0 END AS is_view,
			       CASE WHEN rf.event_type = 'contact_click' THEN 1 ELSE 0 END AS is_click,
			       rf.session_key
			FROM real_funnel rf
			WHERE rf.country_id IS NOT NULL
		)
		SELECT co.id, co.slug, co.name,
		       COALESCE(SUM(a.is_view), 0)::int AS views,
		       COALESCE(SUM(a.is_click), 0)::int AS clicks,
		       COUNT(DISTINCT NULLIF(a.session_key, ''))::int AS uniq
		FROM all_events a
		JOIN countries co ON co.id = a.country_id
		GROUP BY co.id, co.slug, co.name
		ORDER BY (COALESCE(SUM(a.is_view), 0) + COALESCE(SUM(a.is_click), 0)) DESC, views DESC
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
		WITH primary_city AS (
			SELECT DISTINCT ON (guide_id) guide_id, city_id
			FROM guide_cities
			WHERE is_active
			ORDER BY guide_id, is_primary DESC, id ASC
		),
		real_funnel AS (
			SELECT e.event_type, e.session_key,
			       COALESCE(ex.city_id, pc.city_id) AS city_id
			FROM guide_funnel_events e
			JOIN guide_profiles gp ON gp.id = e.guide_id
			LEFT JOIN users u ON u.id = e.user_id
			LEFT JOIN excursions ex ON ex.id = e.excursion_id
			LEFT JOIN primary_city pc ON pc.guide_id = gp.id
			WHERE e.created_at >= $1
			  AND NOT (
			      (e.user_id IS NOT NULL AND e.user_id = gp.user_id)
			      OR COALESCE('ROLE_ADMIN' = ANY(u.roles), false)
			      OR COALESCE('ROLE_MODERATOR' = ANY(u.roles), false)
			  )
		),
		all_events AS (
			SELECT e.city_id,
			       CASE WHEN e.event_type = 'city_view' THEN 1 ELSE 0 END AS is_view,
			       CASE WHEN e.event_type IN ('city_click', 'guide_card_click') THEN 1 ELSE 0 END AS is_click,
			       e.session_key
			FROM catalog_click_events e
			WHERE e.created_at >= $1 AND e.city_id IS NOT NULL
			UNION ALL
			SELECT rf.city_id,
			       CASE WHEN rf.event_type IN ('profile_view', 'excursion_view') THEN 1 ELSE 0 END AS is_view,
			       CASE WHEN rf.event_type = 'contact_click' THEN 1 ELSE 0 END AS is_click,
			       rf.session_key
			FROM real_funnel rf
			WHERE rf.city_id IS NOT NULL
		)
		SELECT c.id, c.slug, c.name, COALESCE(co.id, 0), COALESCE(co.name, ''),
		       COALESCE(SUM(a.is_view), 0)::int AS views,
		       COALESCE(SUM(a.is_click), 0)::int AS clicks,
		       COUNT(DISTINCT NULLIF(a.session_key, ''))::int AS uniq
		FROM all_events a
		JOIN cities c ON c.id = a.city_id
		LEFT JOIN countries co ON co.id = c.country_id
		GROUP BY c.id, c.slug, c.name, co.id, co.name
		ORDER BY (COALESCE(SUM(a.is_view), 0) + COALESCE(SUM(a.is_click), 0)) DESC, views DESC
		LIMIT 50
	`, since); err == nil {
		for rows.Next() {
			var row cityRankRow
			if rows.Scan(&row.CityID, &row.CitySlug, &row.CityName, &row.CountryID, &row.CountryName, &row.Views, &row.Clicks, &row.UniqueSessions) == nil {
				row.TotalActions = row.Views + row.Clicks
				cities = append(cities, row)
			}
		}
		rows.Close()
	}

	guides := []guideRankRow{}
	if rows, err := h.DB.Pool.Query(r.Context(), `
		WITH primary_city AS (
			SELECT DISTINCT ON (guide_id) guide_id, city_id
			FROM guide_cities
			WHERE is_active
			ORDER BY guide_id, is_primary DESC, id ASC
		),
		funnel AS (
			SELECT e.guide_id,
			       COUNT(*) FILTER (WHERE e.event_type = 'profile_view') AS profile_views,
			       COUNT(*) FILTER (WHERE e.event_type = 'excursion_view') AS excursion_views,
			       COUNT(*) FILTER (WHERE e.event_type = 'contact_click') AS contact_clicks
			FROM guide_funnel_events e
			JOIN guide_profiles gp ON gp.id = e.guide_id
			LEFT JOIN users u ON u.id = e.user_id
			WHERE e.created_at >= $1
			  AND NOT (
			      (e.user_id IS NOT NULL AND e.user_id = gp.user_id)
			      OR COALESCE('ROLE_ADMIN' = ANY(u.roles), false)
			      OR COALESCE('ROLE_MODERATOR' = ANY(u.roles), false)
			  )
			GROUP BY e.guide_id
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
		       COALESCE(c.name, ''), COALESCE(co.name, ''),
		       COALESCE(f.profile_views, 0),
		       COALESCE(f.excursion_views, 0),
		       COALESCE(cd.card_clicks, 0),
		       COALESCE(f.contact_clicks, 0),
		       COALESCE(i.inquiries, 0)
		FROM guide_profiles gp
		LEFT JOIN primary_city pc ON pc.guide_id = gp.id
		LEFT JOIN cities c ON c.id = pc.city_id
		LEFT JOIN countries co ON co.id = COALESCE(c.country_id, gp.country_id)
		LEFT JOIN funnel f ON f.guide_id = gp.id
		LEFT JOIN cards cd ON cd.guide_id = gp.id
		LEFT JOIN inqs i ON i.guide_id = gp.id
		WHERE COALESCE(f.profile_views, 0) + COALESCE(f.excursion_views, 0) + COALESCE(cd.card_clicks, 0) + COALESCE(f.contact_clicks, 0) + COALESCE(i.inquiries, 0) > 0
		ORDER BY (COALESCE(f.contact_clicks, 0) + COALESCE(cd.card_clicks, 0)) DESC,
		         (COALESCE(f.profile_views, 0) + COALESCE(f.excursion_views, 0)) DESC
		LIMIT 50
	`, since); err == nil {
		for rows.Next() {
			var row guideRankRow
			if rows.Scan(
				&row.GuideID, &row.DisplayName, &row.Slug,
				&row.CityName, &row.CountryName,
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

type analyticsEventRow struct {
	ID             int64  `json:"id"`
	Source         string `json:"source"`
	EventType      string `json:"event_type"`
	ContactType    string `json:"contact_type"`
	CreatedAt      string `json:"created_at"`
	CountryID      int64  `json:"country_id"`
	CountryName    string `json:"country_name"`
	CountrySlug    string `json:"country_slug"`
	CityID         int64  `json:"city_id"`
	CityName       string `json:"city_name"`
	CitySlug       string `json:"city_slug"`
	GuideID        int64  `json:"guide_id"`
	GuideName      string `json:"guide_name"`
	GuideSlug      string `json:"guide_slug"`
	ExcursionTitle string `json:"excursion_title"`
	ExcursionSlug  string `json:"excursion_slug"`
	VisitorCountry string `json:"visitor_country"`
	VisitorCity    string `json:"visitor_city"`
}

// AdminAnalyticsEvents — деталізований журнал реальних переглядів і кліків із геолокацією відвідувача.
func (h *Handlers) AdminAnalyticsEvents(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	switch days {
	case 7, 28, 90, 365:
	default:
		days = 28
	}
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	countryID, _ := strconv.ParseInt(r.URL.Query().Get("country_id"), 10, 64)
	cityID, _ := strconv.ParseInt(r.URL.Query().Get("city_id"), 10, 64)
	guideID, _ := strconv.ParseInt(r.URL.Query().Get("guide_id"), 10, 64)
	since := time.Now().UTC().AddDate(0, 0, -days)

	items := []analyticsEventRow{}
	rows, err := h.DB.Pool.Query(r.Context(), `
		WITH primary_city AS (
			SELECT DISTINCT ON (guide_id) guide_id, city_id
			FROM guide_cities
			WHERE is_active
			ORDER BY guide_id, is_primary DESC, id ASC
		),
		combined AS (
			SELECT e.id,
			       'catalog'::text AS source,
			       e.event_type,
			       ''::text AS contact_type,
			       e.created_at,
			       COALESCE(co.id, 0) AS country_id,
			       COALESCE(co.name, '') AS country_name,
			       COALESCE(co.slug, '') AS country_slug,
			       COALESCE(c.id, 0) AS city_id,
			       COALESCE(c.name, '') AS city_name,
			       COALESCE(c.slug, '') AS city_slug,
			       COALESCE(gp.id, 0) AS guide_id,
			       COALESCE(gp.display_name, '') AS guide_name,
			       COALESCE(gp.website_slug, '') AS guide_slug,
			       ''::text AS excursion_title,
			       ''::text AS excursion_slug,
			       COALESCE(e.visitor_country, '') AS visitor_country,
			       COALESCE(e.visitor_city, '') AS visitor_city
			FROM catalog_click_events e
			LEFT JOIN cities c ON c.id = e.city_id
			LEFT JOIN countries co ON co.id = COALESCE(e.country_id, c.country_id)
			LEFT JOIN guide_profiles gp ON gp.id = e.guide_id
			WHERE e.created_at >= $1
			UNION ALL
			SELECT e.id,
			       'guide'::text AS source,
			       e.event_type,
			       COALESCE(e.contact_type, '') AS contact_type,
			       e.created_at,
			       COALESCE(co.id, 0) AS country_id,
			       COALESCE(co.name, '') AS country_name,
			       COALESCE(co.slug, '') AS country_slug,
			       COALESCE(c.id, 0) AS city_id,
			       COALESCE(c.name, '') AS city_name,
			       COALESCE(c.slug, '') AS city_slug,
			       gp.id AS guide_id,
			       gp.display_name AS guide_name,
			       gp.website_slug AS guide_slug,
			       COALESCE(ex.title, '') AS excursion_title,
			       COALESCE(ex.slug, '') AS excursion_slug,
			       COALESCE(e.visitor_country, '') AS visitor_country,
			       COALESCE(e.visitor_city, '') AS visitor_city
			FROM guide_funnel_events e
			JOIN guide_profiles gp ON gp.id = e.guide_id
			LEFT JOIN users u ON u.id = e.user_id
			LEFT JOIN excursions ex ON ex.id = e.excursion_id
			LEFT JOIN primary_city pc ON pc.guide_id = gp.id
			LEFT JOIN cities c ON c.id = COALESCE(ex.city_id, pc.city_id)
			LEFT JOIN countries co ON co.id = COALESCE(c.country_id, gp.country_id)
			WHERE e.created_at >= $1
			  AND NOT (
			      (e.user_id IS NOT NULL AND e.user_id = gp.user_id)
			      OR COALESCE('ROLE_ADMIN' = ANY(u.roles), false)
			      OR COALESCE('ROLE_MODERATOR' = ANY(u.roles), false)
			  )
		)
		SELECT id, source, event_type, contact_type, created_at,
		       country_id, country_name, country_slug,
		       city_id, city_name, city_slug,
		       guide_id, guide_name, guide_slug,
		       excursion_title, excursion_slug,
		       visitor_country, visitor_city
		FROM combined
		WHERE ($2::bigint = 0 OR country_id = $2)
		  AND ($3::bigint = 0 OR city_id = $3)
		  AND ($4::bigint = 0 OR guide_id = $4)
		  AND (
		      $5 = '' OR $5 = 'all'
		      OR ($5 = 'countries' AND country_id > 0)
		      OR ($5 = 'cities' AND city_id > 0)
		      OR ($5 = 'guides' AND guide_id > 0)
		      OR ($5 = 'clicks' AND event_type IN ('contact_click', 'guide_card_click', 'country_click', 'city_click'))
		  )
		ORDER BY created_at DESC
		LIMIT 150
	`, since, countryID, cityID, guideID, scope)
	if err == nil {
		for rows.Next() {
			var row analyticsEventRow
			var ts time.Time
			if rows.Scan(
				&row.ID, &row.Source, &row.EventType, &row.ContactType, &ts,
				&row.CountryID, &row.CountryName, &row.CountrySlug,
				&row.CityID, &row.CityName, &row.CitySlug,
				&row.GuideID, &row.GuideName, &row.GuideSlug,
				&row.ExcursionTitle, &row.ExcursionSlug,
				&row.VisitorCountry, &row.VisitorCity,
			) == nil {
				row.CreatedAt = ts.UTC().Format(time.RFC3339)
				items = append(items, row)
			}
		}
		rows.Close()
	}

	response.JSON(w, r, 200, map[string]any{
		"items": items,
	})
}
