package handlers

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

func (h *Handlers) RobotsTxt(w http.ResponseWriter, r *http.Request) {
	base := h.publicBaseURL()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if !h.Cfg.SiteIndexable {
		_, _ = fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	lines := []string{
		"User-agent: *",
		"Allow: /",
	}
	private := []string{
		"/account",
		"/login",
		"/register",
		"/forgot-password",
		"/reset-password",
		"/admin",
		"/moderator",
		"/downloads",
		"/favorites",
	}
	for _, prefix := range []string{"", "/svit", "/servis", "/vezu"} {
		for _, path := range private {
			// Префікс /servis/account закрив би й категорію /servis/accounting.
			if prefix == "/servis" && path == "/account" {
				lines = append(lines, "Disallow: /servis/account$", "Disallow: /servis/account/", "Disallow: /servis/account?")
				continue
			}
			lines = append(lines, "Disallow: "+prefix+path)
		}
		lines = append(lines, "Disallow: "+prefix+"/search?")
	}
	lines = append(lines,
		"Disallow: /ukrainians-in/",
		"Disallow: /svit/ukrainians-in/",
		fmt.Sprintf("Sitemap: %s/sitemap.xml", base),
	)
	_, _ = fmt.Fprint(w, strings.Join(lines, "\n")+"\n")
}

func (h *Handlers) SitemapXML(w http.ResponseWriter, r *http.Request) {
	if !h.Cfg.SiteIndexable {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	base := h.publicBaseURL() + "/svit"
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	writeURL := func(loc string, lastmod string) {
		b.WriteString("<url><loc>")
		b.WriteString(xmlEscape(loc))
		b.WriteString("</loc>")
		if lastmod != "" {
			b.WriteString("<lastmod>")
			b.WriteString(xmlEscape(lastmod))
			b.WriteString("</lastmod>")
		}
		b.WriteString("</url>")
	}

	today := time.Now().UTC().Format("2006-01-02")
	for _, loc := range sitemapHubLocations(h.publicBaseURL()) {
		writeURL(loc, today)
	}
	for _, path := range []string{"/", "/countries", "/guides", "/journal", "/forums", "/about"} {
		writeURL(base+path, today)
	}
	writeURL(strings.TrimRight(h.publicBaseURL(), "/")+"/news", today)
	if h.Carriers != nil {
		// Порожня сторінка відгуків має noindex, тому без відгуків її тут немає.
		if _, total, err := h.Carriers.ListTransportReviews(ctx, 0, 1, 0); err != nil {
			h.Log.Error("sitemap: transport reviews", "error", err)
		} else if total > 0 {
			writeURL(strings.TrimRight(h.publicBaseURL(), "/")+"/vezu/reviews", today)
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT co.slug, COALESCE(MAX(e.updated_at), NOW())::date
		FROM countries co
		JOIN cities c ON c.country_id = co.id AND c.is_active = true
		JOIN excursions e ON e.city_id = c.id AND e.status = 'PUBLISHED'
		JOIN guide_profiles g ON g.id = e.guide_id AND g.status = 'ACTIVE'
		WHERE co.is_active = true AND co.slug <> ''
		GROUP BY co.id, co.slug
		ORDER BY co.slug
		LIMIT 500
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(base+"/countries/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT c.slug, COALESCE(MAX(e.updated_at), NOW())::date
		FROM cities c
		JOIN excursions e ON e.city_id = c.id AND e.status = 'PUBLISHED'
		JOIN guide_profiles g ON g.id = e.guide_id AND g.status = 'ACTIVE'
		WHERE c.is_active = true AND c.slug <> ''
		GROUP BY c.id, c.slug
		ORDER BY c.slug
		LIMIT 5000
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(base+"/city/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT website_slug, COALESCE(updated_at, created_at)::date
		FROM guide_profiles
		WHERE status = 'ACTIVE' AND website_slug <> '' AND `+postgres.GuideHasPublicContactSQL("")+`
		ORDER BY id
		LIMIT 5000
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(base+"/guide/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT e.slug, COALESCE(e.updated_at, NOW())::date
		FROM excursions e
		JOIN guide_profiles g ON g.id = e.guide_id
		WHERE e.status = 'PUBLISHED' AND g.status = 'ACTIVE' AND e.slug <> ''
		ORDER BY e.id
		LIMIT 5000
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(base+"/excursion/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT slug, COALESCE(published_at, updated_at, created_at)::date
		FROM articles WHERE status = 'PUBLISHED' AND kind = 'journal' AND slug <> ''
		ORDER BY id LIMIT 2000
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(base+"/journal/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if rows, err := h.DB.Pool.Query(ctx, `
		SELECT slug, COALESCE(published_at, updated_at, created_at)::date
		FROM articles WHERE status = 'PUBLISHED' AND kind = 'news' AND slug <> ''
		ORDER BY id LIMIT 2000
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var lastmod time.Time
			if rows.Scan(&slug, &lastmod) == nil && slug != "" {
				writeURL(strings.TrimRight(h.publicBaseURL(), "/")+"/news/"+slug, lastmod.Format("2006-01-02"))
			}
		}
	}

	if h.Forums != nil {
		if slugs, err := h.Forums.ListPublicSlugs(ctx); err == nil {
			for _, slug := range slugs {
				if slug != "" {
					writeURL(base+"/forums/"+slug, today)
				}
			}
		}
	}

	h.writeTourSitemap(ctx, base, today, writeURL)
	h.writeServicesSitemap(ctx, strings.TrimRight(h.publicBaseURL(), "/")+"/servis", today, writeURL)

	for _, slug := range []string{"privacy", "site-rules", "placement-rules"} {
		writeURL(base+"/legal/"+slug, today)
	}

	b.WriteString(`</urlset>`)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(b.String()))
}

// writeServicesSitemap — категорії, вакансії, оголошення, відгуки, каталог, непорожні групи
// й пари з містом та бізнеси.
func (h *Handlers) writeServicesSitemap(ctx context.Context, base, today string, writeURL func(loc, lastmod string)) {
	if h.Providers != nil {
		if cats, err := h.Providers.ListCategories(ctx); err == nil {
			for _, c := range cats {
				writeURL(base+"/"+c.Slug, today)
			}
		}
	}
	if h.Jobs != nil {
		if jobs, err := h.Jobs.ListSitemapJobs(ctx, 5000); err != nil {
			h.Log.Error("sitemap: jobs", "error", err)
		} else if len(jobs) > 0 {
			writeURL(base+"/vakansii", today)
			for _, j := range jobs {
				writeURL(base+"/vakansii/"+j.Slug+"-"+strconv.FormatInt(j.ID, 10), j.UpdatedAt.Format("2006-01-02"))
			}
		}
	}
	if h.Classifieds != nil {
		writeURL(base+"/forum/pravyla", today)
		if ads, err := h.Classifieds.ListSitemap(ctx, 5000); err != nil {
			h.Log.Error("sitemap: classifieds", "error", err)
		} else if len(ads) > 0 {
			writeURL(base+forumHome.path, today)
			// Порожня рубрика має noindex, тому її тут немає.
			for _, page := range forumRubrics {
				if slices.ContainsFunc(ads, func(c postgres.ClassifiedSitemapEntry) bool { return c.Rubric == page.rubric }) {
					writeURL(base+page.path, today)
				}
			}
			for _, c := range ads {
				writeURL(base+"/forum/ogoloshennia/"+c.Slug+"-"+strconv.FormatInt(c.ID, 10), c.UpdatedAt.Format("2006-01-02"))
			}
		}
	}
	if h.ServiceReviews != nil {
		if _, total, err := h.ServiceReviews.ListPublished(ctx, 0, 1, 0); err != nil {
			h.Log.Error("sitemap: service reviews", "error", err)
		} else if total > 0 {
			writeURL(base+"/vidhuky", today)
		}
	}
	if h.Businesses == nil {
		return
	}
	writeURL(base+"/katalog", today)
	// Порожня група має noindex, тому її тут немає.
	for _, g := range h.serviceGroupPages(ctx) {
		if g.Count > 0 {
			writeURL(base+g.Path, today)
		}
	}
	if pairs, err := h.Businesses.ListCategoryCities(ctx, "", 10000); err != nil {
		h.Log.Error("sitemap: service cities", "error", err)
	} else {
		for _, p := range pairs {
			writeURL(base+"/"+p.CategorySlug+"/"+p.CitySlug, p.UpdatedAt.Format("2006-01-02"))
		}
	}
	if items, err := h.Businesses.ListSitemapBusinesses(ctx, 20000); err != nil {
		h.Log.Error("sitemap: businesses", "error", err)
	} else {
		for _, b := range items {
			writeURL(base+"/provider/"+b.Slug, b.UpdatedAt.Format("2006-01-02"))
		}
	}
}

func sitemapHubLocations(apex string) []string {
	apex = strings.TrimRight(apex, "/")
	return []string{apex + "/", apex + "/vezu/", apex + "/servis/"}
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		`&`, "&amp;",
		`<`, "&lt;",
		`>`, "&gt;",
		`"`, "&quot;",
		`'`, "&apos;",
	)
	return r.Replace(s)
}
