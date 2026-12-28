package domain

import "strings"

// countrySlugOverrides — країни, чий slug не збігається з кодом ISO 3166-1 alpha-2.
var countrySlugOverrides = map[string]string{
	"RU": "russia",
	"TR": "turkey",
	"IT": "italy",
	"GE": "georgia",
	"ES": "spain",
	"ME": "me",
	"GB": "united-kingdom",
	"US": "united-states",
	"AE": "uae",
	"KR": "south-korea",
	"KP": "north-korea",
	"CZ": "czechia",
}

// CountrySlugFromCode повертає slug країни за її кодом ISO.
func CountrySlugFromCode(code string) string {
	if s, ok := countrySlugOverrides[code]; ok {
		return s
	}
	return strings.ToLower(code)
}

// CountryCodeFromSlug повертає код ISO за slug країни або порожній рядок, якщо код невідомий.
func CountryCodeFromSlug(slug string) string {
	for code, s := range countrySlugOverrides {
		if s == slug {
			return code
		}
	}
	if len(slug) == 2 {
		return strings.ToUpper(slug)
	}
	return ""
}
