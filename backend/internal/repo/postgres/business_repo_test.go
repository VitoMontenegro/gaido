package postgres

import (
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

func TestPlaceBusinessMapPointHidesAddress(t *testing.T) {
	const address = "Hauptstrasse 1"
	cases := []struct {
		visibility, district, label, precision string
		lat                                    float64
	}{
		{domain.AddressExact, "Mitte", address, domain.MapPrecisionExact, 52.5},
		{domain.AddressDistrict, "Mitte", "Mitte", domain.MapPrecisionApproximate, 52.5 + publicCoordsOffset},
		{domain.AddressApproximate, "", "Берлін", domain.MapPrecisionApproximate, 52.5 + publicCoordsOffset},
		{domain.AddressHidden, "Mitte", "Берлін", domain.MapPrecisionCity, 52.1},
		{"unknown", "", "Берлін", domain.MapPrecisionApproximate, 52.5 + publicCoordsOffset},
	}
	for _, tc := range cases {
		m := domain.BusinessMapPoint{CityName: "Берлін"}
		sp := domain.ServicePoint{ID: 7, Label: address, District: tc.district, AddressVisibility: tc.visibility, Latitude: 52.5, Longitude: 13.4}
		if !placeBusinessMapPoint(&m, sp, 52.1, 13.1) {
			t.Fatalf("%s: point dropped", tc.visibility)
		}
		if m.Lat != tc.lat || m.Label != tc.label || m.Precision != tc.precision {
			t.Errorf("%s: got %+v", tc.visibility, m)
		}
	}
	var m domain.BusinessMapPoint
	if placeBusinessMapPoint(&m, domain.ServicePoint{}, 0, 0) {
		t.Error("business without coordinates must not be on the map")
	}
}

func TestBusinessParamsNormalize(t *testing.T) {
	lat := 1.0
	p := BusinessParams{Limit: 500, Offset: -3, RadiusKm: 9999, Lat: &lat, CityID: 4, CitySlug: "berlin"}
	p.normalize()
	if p.Limit != BusinessMaxLimit || p.Offset != 0 || p.RadiusKm != businessMaxRadiusKm || p.Lat != nil || p.CitySlug != "" {
		t.Fatalf("got %+v", p)
	}
	p = BusinessParams{}
	p.normalize()
	if p.Limit != BusinessDefaultLimit {
		t.Fatalf("default limit = %d", p.Limit)
	}
	if got := businessSearchPatterns("50%_"); got[0] != `%50\%\_%` {
		t.Fatalf("wildcards are not escaped: %v", got)
	}
}
