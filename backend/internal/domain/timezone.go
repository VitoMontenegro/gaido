package domain

import (
	_ "embed"
	"math"
	"strconv"
	"strings"
	"sync"
)

// timezonesTSV — опорні міста часових поясів (код країни, широта, довгота, пояс) з IANA zone.tab 2026f.
// Без America/Coyhaique (його ще не знає tzdata у Postgres 16), Europe/Simferopol і поясів анклавів,
// де час збігається з рештою країни. Косово (XK) додано вручну.
//
//go:embed timezones.tsv
var timezonesTSV string

type timezoneRef struct {
	lat, lng float64
	name     string
}

var timezonesByCountry = sync.OnceValue(func() map[string][]timezoneRef {
	out := map[string][]timezoneRef{}
	for _, line := range strings.Split(strings.TrimSpace(timezonesTSV), "\n") {
		f := strings.Split(line, "\t")
		lat, _ := strconv.ParseFloat(f[1], 64)
		lng, _ := strconv.ParseFloat(f[2], 64)
		out[f[0]] = append(out[f[0]], timezoneRef{lat, lng, f[3]})
	}
	return out
})

// CityTimezone визначає часовий пояс міста за країною; якщо поясів кілька — за найближчим опорним містом,
// тому біля меж поясів можлива похибка. Без координат береться головний пояс країни,
// для невідомої країни — UTC.
func CityTimezone(countrySlug string, lat, lng float64) string {
	refs := timezonesByCountry()[CountryCodeFromSlug(countrySlug)]
	if len(refs) == 0 {
		return "UTC"
	}
	if lat == 0 && lng == 0 {
		return refs[0].name
	}
	best, bestDist := "", math.Inf(1)
	for _, z := range refs {
		dLng := math.Abs(z.lng - lng)
		if dLng > 180 {
			dLng = 360 - dLng
		}
		dLng *= math.Cos(lat * math.Pi / 180)
		if d := (z.lat-lat)*(z.lat-lat) + dLng*dLng; d < bestDist {
			best, bestDist = z.name, d
		}
	}
	return best
}
