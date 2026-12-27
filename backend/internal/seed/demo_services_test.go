package seed

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

// Набор демо-бізнесів не лежить у БД: перевіряємо склад без підключення до бази.
func TestDemoBusinessSpecs_composition(t *testing.T) {
	if got := len(demoBusinessSpecs); got != 8 {
		t.Fatalf("want 8 demo businesses, got %d", got)
	}

	slugs := map[string]bool{}
	categories := map[string]bool{}
	cities := map[string]bool{}
	visibility := map[string]int{}
	statuses := map[string]int{}
	withPhotos, withoutPhotos, online := 0, 0, 0

	disabled := map[string]bool{"tech": true, "jobs": true}
	for _, b := range demoBusinessSpecs {
		if slugs[b.Slug] {
			t.Errorf("duplicate slug %q", b.Slug)
		}
		slugs[b.Slug] = true
		if b.Name == "" || b.Description == "" || b.OfferingTitle == "" {
			t.Errorf("%s: name, description and offering title are required", b.Slug)
		}
		if disabled[b.Category] {
			t.Errorf("%s: category %q is disabled by migration 000101", b.Slug, b.Category)
		}
		categories[b.Category] = true
		statuses[b.Status]++

		if b.City == "" {
			online++
			if !containsString(b.Formats, "online") {
				t.Errorf("%s: business without city must be online", b.Slug)
			}
		} else {
			cities[b.City] = true
			if b.Visibility == "" {
				t.Errorf("%s: business with city needs an address visibility", b.Slug)
			}
			visibility[b.Visibility]++
		}

		if len(b.Photos) > 0 {
			withPhotos++
		} else {
			withoutPhotos++
		}

		if !strings.HasSuffix("demo-"+b.Slug+demoBusinessEmailDomain, "@example.com") || !strings.Contains(b.Phone, "000") {
			t.Errorf("%s: demo contacts must be test values", b.Slug)
		}
	}

	if len(categories) != 8 {
		t.Errorf("want 8 distinct categories, got %d", len(categories))
	}
	if len(cities) != 7 {
		t.Errorf("want 7 distinct cities plus one online business, got %d", len(cities))
	}
	if online != 1 {
		t.Errorf("want exactly one online business without address, got %d", online)
	}
	if statuses[domain.ProviderStatusVerified] == 0 || statuses[domain.ProviderStatusModeration] == 0 {
		t.Errorf("want both verified and moderation businesses, got %v", statuses)
	}
	for _, v := range []string{domain.AddressExact, domain.AddressDistrict, domain.AddressApproximate, domain.AddressHidden} {
		if visibility[v] == 0 {
			t.Errorf("want at least one business with address visibility %q", v)
		}
	}
	if withPhotos == 0 || withoutPhotos == 0 {
		t.Errorf("want businesses both with and without photos, got %d with, %d without", withPhotos, withoutPhotos)
	}
}

func TestDemoBusinessSpecs_jobs(t *testing.T) {
	formats := map[string]bool{}
	count := 0
	for _, b := range demoBusinessSpecs {
		j := b.Job
		if j == nil {
			continue
		}
		count++
		formats[j.Format] = true
		if j.Title == "" || j.Description == "" {
			t.Errorf("%s: job title and description are required", b.Slug)
		}
		if j.Format != domain.JobFormatRemote && b.City == "" {
			t.Errorf("%s: a job on site needs a city", b.Slug)
		}
		if (j.Country != "") != (j.Format == domain.JobFormatRemote) {
			t.Errorf("%s: only the remote demo job names a candidate country", b.Slug)
		}
		text := strings.Join([]string{j.Title, j.Description, j.Requirements, j.Conditions}, " ")
		if strings.ContainsAny(text, "@+") || strings.Contains(text, "http") {
			t.Errorf("%s: job text must not carry contacts", b.Slug)
		}
	}
	if count != 2 {
		t.Errorf("want vacancies for two demo businesses, got %d", count)
	}
	if !formats[domain.JobFormatOffice] || !formats[domain.JobFormatRemote] {
		t.Errorf("want an on-site and a remote vacancy, got %v", formats)
	}
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// Ключі демо-фото мають проходити ту саму перевірку, що й ключі з форми бізнесу.
func TestDemoBusinessSpecs_photos(t *testing.T) {
	key := regexp.MustCompile(`^[0-9a-f]{32}\.jpg$`)
	for _, b := range demoBusinessSpecs {
		for _, name := range b.Photos {
			// Тест запускається з internal/seed, а сид — з backend/.
			if _, err := os.Stat(filepath.Join("..", "..", demoBusinessPhotoDir, name)); err != nil {
				t.Errorf("%s: %v", b.Slug, err)
			}
			if !key.MatchString(demoPhotoKey(demoBusinessMarker, name)) {
				t.Errorf("%s: bad photo key %q", b.Slug, demoPhotoKey(demoBusinessMarker, name))
			}
		}
	}
}

// Набір із шести демо-оголошень форуму: по 2 на рубрику, авторі — демо-бізнеси, без чужих контактів.
func TestDemoClassifiedSpecs_composition(t *testing.T) {
	if got := len(demoClassifiedSpecs); got != 6 {
		t.Fatalf("want 6 demo classifieds, got %d", got)
	}

	// Ті самі slug, що в міграції 000103 (classified_categories).
	knownCategories := map[string]bool{"kids": true, "clothes": true, "furniture": true, "electronics": true,
		"auto": true, "housing": true, "services": true, "home": true, "other": true}
	businesses := map[string]bool{}
	for _, b := range demoBusinessSpecs {
		businesses[b.Slug] = true
	}

	rubrics := map[string]int{}
	cities := map[string]bool{}
	categories := map[string]bool{}
	withPhotos, withoutPhotos := 0, 0
	dates := map[int]bool{}
	titles := map[string]bool{}
	apostrophe := regexp.MustCompile(`['’` + "`" + `]`)
	cyrillicNotUkrainian := regexp.MustCompile(`[ыэёъЫЭЁЪ]`)
	phone := regexp.MustCompile(`^\+\d{2,3} 000 000 02\d\d$`)
	email := regexp.MustCompile(`^demo-[a-z-]+@example\.com$`)

	for _, c := range demoClassifiedSpecs {
		if titles[c.Title] {
			t.Errorf("duplicate title %q", c.Title)
		}
		titles[c.Title] = true
		rubrics[c.Rubric]++
		if !domain.ValidClassifiedRubric(c.Rubric) {
			t.Errorf("%q: unknown rubric %q", c.Title, c.Rubric)
		}
		if !businesses[c.Author] {
			t.Errorf("%q: author %q must be a demo business owner (biz-demo-<slug>)", c.Title, c.Author)
		}
		if !knownCategories[c.Category] {
			t.Errorf("%q: unknown category %q", c.Title, c.Category)
		}
		categories[c.Category] = true
		cities[c.City] = true

		if n := utf8.RuneCountInString(c.Title); n < 3 || n > 120 {
			t.Errorf("%q: title length %d out of 3–120", c.Title, n)
		}
		if c.Description == "" || utf8.RuneCountInString(c.Description) > 3000 {
			t.Errorf("%q: description is empty or too long", c.Title)
		}
		for _, text := range []string{c.Title, c.Description} {
			if apostrophe.MatchString(text) {
				t.Errorf("%q: use ʼ (U+02BC) as the apostrophe, not ASCII or typographic quotes", c.Title)
			}
			if cyrillicNotUkrainian.MatchString(text) {
				t.Errorf("%q: Russian-only letter in Ukrainian text", c.Title)
			}
			if strings.ContainsAny(text, "@+") || strings.Contains(text, "http") {
				t.Errorf("%q: text must not carry contacts", c.Title)
			}
		}

		if c.Rubric == domain.ClassifiedRubricSell {
			if c.Price <= 0 {
				t.Errorf("%q: sell needs a positive price", c.Title)
			}
		}

		// Без ніків: вигаданий @нікнейм у Telegram може належати справжній людині.
		if !(phone.MatchString(c.Contact) || email.MatchString(c.Contact)) {
			t.Errorf("%q: contact %q must be a test value (+XX 000 000 02XX, demo-…@example.com)", c.Title, c.Contact)
		}

		if c.DaysAgo < 0 || c.DaysAgo > 30 {
			t.Errorf("%q: DaysAgo %d out of 0–30 (expires_at must stay in the future)", c.Title, c.DaysAgo)
		}
		dates[c.DaysAgo] = true

		if len(c.Photos) > 0 {
			withPhotos++
		} else {
			withoutPhotos++
		}
	}

	for _, r := range []string{domain.ClassifiedRubricSeek, domain.ClassifiedRubricGive, domain.ClassifiedRubricSell} {
		if rubrics[r] != 2 {
			t.Errorf("want 2 classifieds in rubric %q, got %d", r, rubrics[r])
		}
	}
	if len(categories) < 4 {
		t.Errorf("want at least 4 distinct categories, got %d", len(categories))
	}
	if len(cities) < 4 {
		t.Errorf("want at least 4 distinct cities, got %d", len(cities))
	}
	if len(dates) < 3 {
		t.Errorf("want at least 3 different publication dates, got %d", len(dates))
	}
	if withPhotos != 3 || withoutPhotos != 3 {
		t.Errorf("want 3 classifieds with photos and 3 without, got %d and %d", withPhotos, withoutPhotos)
	}
}

// Фото оголошень мають окрему мітку: ключ не збігається з ключем фото бізнесу з тим самим файлом.
func TestDemoClassifiedSpecs_photos(t *testing.T) {
	key := regexp.MustCompile(`^[0-9a-f]{32}\.jpg$`)
	for _, c := range demoClassifiedSpecs {
		for _, name := range c.Photos {
			if _, err := os.Stat(filepath.Join("..", "..", demoBusinessPhotoDir, name)); err != nil {
				t.Errorf("%q: %v", c.Title, err)
			}
			k := demoPhotoKey(demoClassifiedMarker, name)
			if !key.MatchString(k) {
				t.Errorf("%q: bad photo key %q", c.Title, k)
			}
			if k == demoPhotoKey(demoBusinessMarker, name) {
				t.Errorf("%q: classified photo key collides with a business photo key", c.Title)
			}
		}
	}
}
