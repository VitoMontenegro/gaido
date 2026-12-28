package domain

import "testing"

func TestCityTimezone(t *testing.T) {
	for _, c := range []struct {
		slug     string
		lat, lng float64
		want     string
	}{
		{"ua", 49.84, 24.03, "Europe/Kyiv"},
		{"ua", 44.95, 34.1, "Europe/Kyiv"},
		{"hu", 47.5, 19.04, "Europe/Budapest"},
		{"czechia", 50.08, 14.43, "Europe/Prague"},
		{"xk", 42.66, 21.16, "Europe/Belgrade"},
		{"es", 36.72, -4.42, "Europe/Madrid"},
		{"es", 28.46, -16.25, "Atlantic/Canary"},
		{"united-states", 34.05, -118.24, "America/Los_Angeles"},
		{"united-states", 0, 0, "America/New_York"},
		{"nowhere", 1, 1, "UTC"},
	} {
		if got := CityTimezone(c.slug, c.lat, c.lng); got != c.want {
			t.Errorf("CityTimezone(%s, %v, %v) = %s, want %s", c.slug, c.lat, c.lng, got, c.want)
		}
	}
}
