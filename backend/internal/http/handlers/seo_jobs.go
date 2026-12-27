package handlers

import (
	"context"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

const (
	seoVacanciesHeading     = "Вакансії в українських бізнесах"
	seoVacanciesDescription = "Вакансії від українських бізнесів за кордоном: оберіть категорію та місто й відгукніться напряму."
	seoVacanciesIntro       = "Робота в українських бізнесах поруч з вами та віддалено."
)

var jobFormatLabels = map[string]string{
	domain.JobFormatOffice: "На місці",
	domain.JobFormatRemote: "Віддалено",
	domain.JobFormatHybrid: "Гібридно",
}

// listingRefRe — «slug-id» або просто id: як jobIdFromRef і classifiedIdFromRef на клієнті.
var listingRefRe = regexp.MustCompile(`(?:^|-)([1-9]\d{0,14})$`)

// isVacancyPath — сторінки вакансій. Їх meta не кешується: вакансію закривають,
// а термін спливає, і стара відповідь показувала б її активною.
func isVacancyPath(path string) bool {
	route := strings.TrimPrefix(path, "/servis")
	return route == "/vakansii" || strings.HasPrefix(route, "/vakansii/")
}

func jobRef(j *domain.Job) string {
	return j.Slug + "-" + strconv.FormatInt(j.ID, 10)
}

// jobCandidates — обмеження за країною кандидата тим самим текстом, що й на сторінці.
func jobCandidates(j *domain.Job) string {
	if j.WorkFormat != domain.JobFormatRemote || j.CountryName == "" {
		return ""
	}
	return "кандидати з країни: " + j.CountryName
}

// jobPlace — «Берлін · Гібридно», як на сторінці вакансії.
func jobPlace(j *domain.Job) string {
	parts := make([]string, 0, 3)
	for _, v := range []string{j.CityName, jobFormatLabels[j.WorkFormat], jobCandidates(j)} {
		if v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, " · ")
}

// vacanciesMeta — список вакансій. Фільтри ?category=&city= сюди не доходять,
// тому їхній canonical — сам список. Порожній список не індексується.
func (h *Handlers) vacanciesMeta(ctx context.Context, base, defaultImage string) *SpaPageMeta {
	if h.Jobs == nil {
		return nil
	}
	items, total, err := h.Jobs.ListJobs(ctx, postgres.JobParams{Limit: postgres.JobMaxLimit})
	if err != nil {
		h.Log.Error("services meta: list jobs", "error", err)
	}
	links := make([]CrawlLink, 0, len(items))
	for i := range items {
		j := &items[i]
		links = append(links, crawlLink(j.Title+" — "+j.Company, absURL(base, "/vakansii/"+jobRef(j))))
	}
	pageURL := absURL(base, "/vakansii")
	crumbs := serviceCrumbs(base,
		[2]string{seoServicesHomeHeading, absURL(base, "/")},
		[2]string{"Вакансії", pageURL})
	body := newCrawlBody(seoVacanciesHeading, seoVacanciesIntro).
		withSection("", nil, []CrawlLink{crawlLink(seoServicesHomeHeading, absURL(base, "/"))}).
		withSection("Вакансії", nil, links)
	return (&SpaPageMeta{
		Title:       pageTitleSuffix(seoVacanciesHeading),
		Description: seoVacanciesDescription,
		Canonical:   pageURL,
		OgImage:     defaultImage,
		NoIndex:     err == nil && total == 0,
		JsonLd:      appendJsonLd(nil, buildBreadcrumbJSON(base, crumbs)),
	}).withBody(body)
}

// vacancyMeta — сторінка вакансії. Шукаємо за id: зі старим чи чужим slug
// сторінка відкривається, а canonical веде на правильну адресу.
// Прострочена, закрита чи вакансія прихованого бізнесу — nil.
func (h *Handlers) vacancyMeta(ctx context.Context, base, defaultImage, ref string) *SpaPageMeta {
	m := listingRefRe.FindStringSubmatch(ref)
	if h.Jobs == nil || m == nil {
		return nil
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	j, err := h.Jobs.GetPublic(ctx, id)
	if err != nil {
		h.Log.Error("services meta: get job", "job_id", id, "error", err)
	}
	if err != nil || j == nil {
		return nil
	}

	pageURL := absURL(base, "/vakansii/"+jobRef(j))
	title := j.Title + " — " + j.Company
	if j.CityName != "" {
		title += ", " + j.CityName
	}
	place := jobPlace(j)
	lead := j.Title + " у " + j.Company
	if place != "" {
		lead += ", " + place
	}

	paragraphs := []string{j.Company + " · " + place}
	for _, text := range []string{j.Description, j.Requirements, j.Conditions} {
		paragraphs = append(paragraphs, splitParagraphs(text)...)
	}
	businessURL := absURL(base, "/provider/"+j.Business.Slug)
	listURL := absURL(base, "/vakansii")
	crumbs := serviceCrumbs(base,
		[2]string{seoServicesHomeHeading, absURL(base, "/")},
		[2]string{"Вакансії", listURL},
		[2]string{j.Title, pageURL})
	body := newCrawlBody(j.Title, paragraphs...).withSection("", nil, []CrawlLink{
		crawlLink("Вакансії", listURL),
		crawlLink(j.Company, businessURL),
	})

	return (&SpaPageMeta{
		Title:       pageTitleSuffix(title),
		Description: seoMetaDescription(lead, j.Description),
		Canonical:   pageURL,
		OgImage:     defaultImage,
		JsonLd: appendJsonLd(nil,
			buildBreadcrumbJSON(base, crumbs),
			h.jobPostingJSON(ctx, pageURL, j),
		),
	}).withBody(body)
}

// jobPostingJSON — розмітка для Google Jobs. Лише те, що є на сторінці: без зарплати
// (вільний текст без надійної суми й періоду), типу зайнятості та контактів.
// nil, якщо бракує обовʼязкових даних: опису або країни.
func (h *Handlers) jobPostingJSON(ctx context.Context, pageURL string, j *domain.Job) map[string]any {
	description := jobDescriptionHTML(j)
	if description == "" {
		return nil
	}
	posting := map[string]any{
		"@context":           "https://schema.org",
		"@type":              "JobPosting",
		"url":                pageURL,
		"title":              j.Title,
		"description":        description,
		"datePosted":         j.PublishedAt.Format(time.RFC3339),
		"validThrough":       j.ExpiresAt.Format(time.RFC3339),
		"hiringOrganization": map[string]any{"@type": "Organization", "name": j.Company},
	}
	// Гібридна робота не є повністю віддаленою.
	remote := j.WorkFormat == domain.JobFormatRemote
	if remote {
		posting["jobLocationType"] = "TELECOMMUTE"
	}
	// Країну кандидатів задав автор: Google не потребує тоді місця роботи.
	if jobCandidates(j) != "" {
		country := countryISOFromSlug(j.CountrySlug)
		if country == "" {
			country = j.CountryName
		}
		posting["applicantLocationRequirements"] = map[string]any{"@type": "Country", "name": country}
		return posting
	}
	// Без обмеження нічого не вигадуємо: Google бере країну з міста вакансії.
	if j.CityID == nil || h.Geo == nil {
		return nil
	}
	city, err := h.Geo.GetCityByID(ctx, *j.CityID)
	if err != nil || city == nil {
		return nil
	}
	country := countryISOFromSlug(city.CountrySlug)
	if country == "" {
		return nil
	}
	posting["jobLocation"] = map[string]any{
		"@type": "Place",
		"address": map[string]any{
			"@type":           "PostalAddress",
			"addressLocality": city.Name,
			"addressCountry":  country,
		},
	}
	return posting
}

// jobDescriptionHTML — опис, вимоги, умови та графік абзацами з екрануванням.
func jobDescriptionHTML(j *domain.Job) string {
	if strings.TrimSpace(j.Description) == "" {
		return ""
	}
	var b strings.Builder
	block := func(label, text string) {
		text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
		if text == "" {
			return
		}
		b.WriteString("<p>")
		if label != "" {
			b.WriteString(label + ":<br>")
		}
		b.WriteString(strings.ReplaceAll(html.EscapeString(text), "\n", "<br>"))
		b.WriteString("</p>")
	}
	block("", j.Description)
	block("Вимоги", j.Requirements)
	block("Умови", j.Conditions)
	block("Графік", j.ScheduleText)
	if j.WorkFormat == domain.JobFormatRemote {
		note := "Віддалена робота."
		if c := jobCandidates(j); c != "" {
			note = "Віддалена робота, " + c + "."
		}
		block("", note)
	}
	return b.String()
}
