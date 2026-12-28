package domain

import "testing"

func TestCountryCodeFromSlug(t *testing.T) {
	for slug, want := range map[string]string{
		"pl": "PL", "de": "DE", "czechia": "CZ", "united-kingdom": "GB", "me": "ME", "narnia": "", "": "",
	} {
		if got := CountryCodeFromSlug(slug); got != want {
			t.Errorf("%q: got %q, want %q", slug, got, want)
		}
	}
}
