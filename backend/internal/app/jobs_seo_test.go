package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestServicesSEO_vacancies(t *testing.T) {
	e := newSEOEnv(t)
	// Країна з двобуквеним кодом, щоб адреса потрапила в розмітку.
	country := e.id(`SELECT country_id FROM cities WHERE id = $1`, e.cityA)
	code := e.id(`SELECT COUNT(*) FROM countries WHERE slug = 'qx'`)
	if code == 0 {
		e.exec(`UPDATE countries SET slug = 'qx' WHERE id = $1`, country)
	}
	p, _ := e.add(bizSpec{"Салон", "moderation", "beauty", e.cityA, false})
	office := e.addJob(p, "Manicure", "beauty", e.cityA, "published", "10 days")
	e.exec(`UPDATE jobs SET description = 'Перший <b>рядок</b>' || E'\n' || 'другий', requirements = 'Досвід',
		salary_text = '3200 EUR', work_format = 'office', contact_url = '' WHERE id = $1`, office)
	remote := e.addJob(p, "Operator", "beauty", e.cityA, "published", "10 days")
	e.exec(`UPDATE jobs SET description = 'Опис', work_format = 'remote' WHERE id = $1`, remote)
	noCity := e.addJob(p, "Writer", "beauty", e.cityA, "published", "10 days")
	e.exec(`UPDATE jobs SET description = 'Опис', work_format = 'remote', city_id = NULL WHERE id = $1`, noCity)

	officePath := fmt.Sprintf("/servis/vakansii/manicure-%d", office)
	sitemap := func() string {
		return string(smokeRequest(t, e.a, http.MethodGet, "/sitemap.xml", nil, "", nil).body)
	}

	list, raw := e.page("/servis/vakansii")
	if !list.Found || list.NoIndex || list.Canonical != seoBase+"/vakansii" || list.CrawlBody.H1 == "" ||
		len(list.CrawlBody.Paragraphs) == 0 || jsonLD(t, list)["BreadcrumbList"] == nil || jsonLD(t, list)["JobPosting"] != nil {
		t.Fatalf("list: %s", raw)
	}
	if !strings.Contains(raw, strings.TrimPrefix(officePath, "/servis")) {
		t.Errorf("list must link to the vacancy: %s", raw)
	}

	page, raw := e.page(officePath)
	posting := jsonLD(t, page)["JobPosting"]
	if !page.Found || page.NoIndex || page.Canonical != "https://seo.test"+officePath || page.CrawlBody.H1 != "Manicure" || posting == nil {
		t.Fatalf("job: %s", raw)
	}
	for _, field := range []string{"title", "description", "datePosted", "validThrough", "hiringOrganization", "jobLocation"} {
		if posting[field] == nil {
			t.Errorf("JobPosting misses %s", field)
		}
	}
	for _, field := range []string{"baseSalary", "jobLocationType", "employmentType"} {
		if posting[field] != nil {
			t.Errorf("JobPosting must not have %s", field)
		}
	}
	if d := posting["description"].(string); d != "<p>Перший &lt;b&gt;рядок&lt;/b&gt;<br>другий</p><p>Вимоги:<br>Досвід</p>" {
		t.Errorf("description: %q", d)
	}
	for _, secret := range []string{"secret.example", "+4930111222", "secretnick", "3200"} {
		if strings.Contains(raw, secret) {
			t.Errorf("leaked %s: %s", secret, raw)
		}
	}
	// Старий slug відкривається, але canonical веде на правильну адресу.
	for _, ref := range []string{fmt.Sprint(office), fmt.Sprintf("old-name-%d", office)} {
		if wrong, _ := e.page("/servis/vakansii/" + ref); wrong.Canonical != page.Canonical {
			t.Errorf("%s: canonical %q", ref, wrong.Canonical)
		}
	}

	if p, raw := e.page(fmt.Sprintf("/servis/vakansii/operator-%d", remote)); jsonLD(t, p)["JobPosting"]["jobLocationType"] != "TELECOMMUTE" {
		t.Errorf("remote: %s", raw)
	}
	// Без міста немає країни, яку вимагає Google: сторінка є, розмітки немає.
	if p, raw := e.page(fmt.Sprintf("/servis/vakansii/writer-%d", noCity)); !p.Found || p.NoIndex || jsonLD(t, p)["JobPosting"] != nil {
		t.Errorf("remote without city: %s", raw)
	}

	xml := sitemap()
	for _, loc := range []string{"/vakansii<", strings.TrimPrefix(officePath, "/servis") + "<"} {
		if !strings.Contains(xml, seoBase+loc) {
			t.Errorf("sitemap misses %s", loc)
		}
	}

	// З країною кандидатів розмітка є й без міста.
	e.exec(`UPDATE jobs SET country_id = $2 WHERE id = $1`, noCity, country)
	p2, raw2 := e.page(fmt.Sprintf("/servis/vakansii/writer-%d", noCity))
	posting2 := jsonLD(t, p2)["JobPosting"]
	where, _ := posting2["applicantLocationRequirements"].(map[string]any)
	if posting2["jobLocationType"] != "TELECOMMUTE" || posting2["jobLocation"] != nil || where["@type"] != "Country" || where["name"] == "" {
		t.Errorf("candidate country: %s", raw2)
	}
	if d, _ := posting2["description"].(string); !strings.Contains(d, "кандидати з країни: Тест") {
		t.Errorf("country must be in the description: %q", d)
	}

	// Відповідь не кешується: щойно термін спливає, сторінки немає.
	gone := func(name, change, restore string, id int64) {
		e.exec(change, id)
		page, raw := e.page(officePath)
		if page.Found || !page.NoIndex || len(page.JsonLd) != 0 {
			t.Errorf("%s: %s", name, raw)
		}
		if strings.Contains(sitemap(), strings.TrimPrefix(officePath, "/servis")+"<") {
			t.Errorf("%s: still in sitemap", name)
		}
		e.exec(restore, id)
		if page, raw := e.page(officePath); !page.Found {
			t.Errorf("%s restored: %s", name, raw)
		}
	}
	gone("expired", `UPDATE jobs SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`,
		`UPDATE jobs SET expires_at = NOW() + INTERVAL '1 day' WHERE id = $1`, office)
	gone("closed", `UPDATE jobs SET status = 'closed' WHERE id = $1`, `UPDATE jobs SET status = 'published' WHERE id = $1`, office)
	gone("hidden business", `UPDATE providers SET status = 'blocked' WHERE id = $1`,
		`UPDATE providers SET status = 'moderation' WHERE id = $1`, p)

	res := smokeRequest(t, e.a, http.MethodGet, "/api/v1/seo/page-meta?host=gaido-ua.com&path=%2Fservis%2Fvakansii", nil, "", nil)
	if got := res.hdr.Get("Cache-Control"); got != "no-store" {
		t.Errorf("cache-control %q", got)
	}
}
