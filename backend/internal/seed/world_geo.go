package seed

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/vitomonte/experts-tourister/internal/domain"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
)

//go:embed data/countries.json
var mledozeCountriesJSON []byte

//go:embed data/countries_uk.json
var countriesUKJSON []byte

type mledozeCountry struct {
	CCA2    string    `json:"cca2"`
	Capital []string  `json:"capital"`
	LatLng  []float64 `json:"latlng"`
	Name    struct {
		Common string `json:"common"`
	} `json:"name"`
	Translations struct {
		Ukr struct {
			Common string `json:"common"`
		} `json:"ukr"`
		Rus struct {
			Common string `json:"common"`
		} `json:"rus"`
	} `json:"translations"`
}

var excludedCountryCodes = map[string]bool{
	"RU": true,
}

func countrySlug(cca2 string) string {
	return domain.CountrySlugFromCode(cca2)
}

func (s *Seeder) ensureWorldGeo(ctx context.Context) error {
	var items []mledozeCountry
	if err := json.Unmarshal(mledozeCountriesJSON, &items); err != nil {
		return err
	}

	for _, item := range items {
		if excludedCountryCodes[item.CCA2] {
			continue
		}
		slug := countrySlug(item.CCA2)
		name := countryNameUK(slug, item.CCA2, item.Translations.Ukr.Common)
		if name == "" {
			continue
		}

		countryID, err := s.Geo.EnsureCountry(ctx, slug, name)
		if err != nil {
			return err
		}

		var cityCount int
		if err := s.DB.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM cities WHERE country_id=$1`, countryID).Scan(&cityCount); err != nil {
			return err
		}
		if cityCount > 0 {
			continue
		}

		regionID, err := s.Geo.EnsureRegion(ctx, countryID, "main", name)
		if err != nil {
			return err
		}

		if len(item.Capital) == 0 {
			continue
		}

		capitalName := item.Capital[0]
		lat, lng := 0.0, 0.0
		if len(item.LatLng) >= 2 {
			lat, lng = item.LatLng[0], item.LatLng[1]
		}
		_, err = s.Geo.EnsureCity(ctx, countryID, regionID, guidesvc.CitySlug(capitalName), capitalName, lat, lng)
		if err != nil {
			return err
		}
	}
	return nil
}
