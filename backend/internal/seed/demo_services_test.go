package seed

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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
			if !key.MatchString(demoPhotoKey(name)) {
				t.Errorf("%s: bad photo key %q", b.Slug, demoPhotoKey(name))
			}
		}
	}
}
