package postgres

import (
	"context"
	"errors"
	"github.com/vitomonte/experts-tourister/internal/geocode"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/locale"
)

type GeoRepo struct{ db *DB }

func NewGeoRepo(db *DB) *GeoRepo { return &GeoRepo{db: db} }

func (r *GeoRepo) PublishedExcursionStats(ctx context.Context) (*domain.ExcursionStats, error) {
	var stats domain.ExcursionStats
	err := r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT e.id), COUNT(DISTINCT c.id), COUNT(DISTINCT c.country_id)
		FROM excursions e
		LEFT JOIN cities c ON c.id = e.city_id
		WHERE e.status = $1
	`, domain.ExcursionPublished).Scan(&stats.Excursions, &stats.Cities, &stats.Countries)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

type Country struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type CountryAdmin struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	CoverImageURL string `json:"cover_image_url"`
}

type CountryWithGuideCount struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	GuideCount int    `json:"guide_count"`
}

type Region struct {
	ID        int64  `json:"id"`
	CountryID int64  `json:"country_id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
}

type City struct {
	ID          int64   `json:"id"`
	CountryID   int64   `json:"country_id"`
	RegionID    int64   `json:"region_id"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	CountrySlug string  `json:"country_slug,omitempty"`
	Timezone    string  `json:"timezone,omitempty"` // лише у GetCityByID
}

type MapPoint struct {
	ID          int64   `json:"id"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	CountrySlug string  `json:"country_slug"`
	CountryName string  `json:"country_name"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

type CountryCatalogCity struct {
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	ExcursionCount int    `json:"excursion_count"`
	CoverImageURL  string `json:"cover_image_url,omitempty"`
}

type CountryCatalog struct {
	Slug           string               `json:"slug"`
	Name           string               `json:"name"`
	CityCount      int                  `json:"city_count"`
	ExcursionCount int                  `json:"excursion_count"`
	CoverImageURL  string               `json:"cover_image_url,omitempty"`
	Cities         []CountryCatalogCity `json:"cities"`
}

type CityNameSyncRow struct {
	ID          int64
	Name        string
	Slug        string
	CountrySlug string
	Latitude    float64
	Longitude   float64
}

func (r *GeoRepo) GetCountryBySlug(ctx context.Context, slug string) (*Country, error) {
	row := r.db.Pool.QueryRow(ctx, `SELECT id, slug, name, is_active FROM countries WHERE slug=$1 AND is_active=true`, slug)
	var c Country
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (r *GeoRepo) GetCountryByID(ctx context.Context, id int64) (*Country, error) {
	row := r.db.Pool.QueryRow(ctx, `SELECT id, slug, name, is_active FROM countries WHERE id=$1 AND is_active=true`, id)
	var c Country
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (r *GeoRepo) ListCountriesAdmin(ctx context.Context) ([]CountryAdmin, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, slug, name, COALESCE(cover_image_url, '')
		FROM countries
		WHERE is_active = true
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CountryAdmin, 0)
	for rows.Next() {
		var c CountryAdmin
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.CoverImageURL); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	locale.SortByName(out, func(c CountryAdmin) string { return c.Name })
	return out, nil
}

func (r *GeoRepo) UpdateCountryCover(ctx context.Context, id int64, cover string) (bool, error) {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE countries SET cover_image_url = $2, updated_at = NOW()
		WHERE id = $1 AND is_active = true
	`, id, strings.TrimSpace(cover))
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *GeoRepo) ListCountries(ctx context.Context) ([]Country, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT id, slug, name, is_active FROM countries WHERE is_active=true ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Country
	for rows.Next() {
		var c Country
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GeoRepo) ListCountriesWithGuideCount(ctx context.Context) ([]CountryWithGuideCount, error) {
	rows, err := r.db.Pool.Query(ctx, `
		WITH catalog_country_guides AS (`+catalogCountryGuidesUnion+`)
		SELECT co.id, co.slug, co.name, COUNT(DISTINCT ccg.guide_id)::int
		FROM countries co
		JOIN catalog_country_guides ccg ON ccg.country_id = co.id
		JOIN guide_profiles gp ON gp.id = ccg.guide_id AND gp.status = $1 AND `+GuideHasPublicContactSQL("gp")+`
		WHERE co.is_active = true
		GROUP BY co.id, co.slug, co.name
		HAVING COUNT(DISTINCT ccg.guide_id) > 0
		ORDER BY co.id
	`, domain.GuideStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CountryWithGuideCount, 0)
	for rows.Next() {
		var c CountryWithGuideCount
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.GuideCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	locale.SortByName(out, func(c CountryWithGuideCount) string { return c.Name })
	return out, nil
}

func (r *GeoRepo) ListCountriesWithExcursions(ctx context.Context) ([]Country, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT DISTINCT co.id, co.slug, co.name, co.is_active
		FROM countries co
		JOIN cities c ON c.country_id = co.id AND c.is_active = true
		JOIN excursions e ON e.city_id = c.id AND e.status = $1
		JOIN guide_profiles g ON g.id = e.guide_id AND g.status = $2
		WHERE co.is_active = true AND co.slug <> ''
		ORDER BY co.name
	`, domain.ExcursionPublished, domain.GuideStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Country, 0)
	for rows.Next() {
		var c Country
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GeoRepo) ListCities(ctx context.Context) ([]City, error) {
	rows, err := r.db.Pool.Query(ctx, `SELECT id, country_id, region_id, slug, name, COALESCE(latitude,0), COALESCE(longitude,0) FROM cities WHERE is_active=true ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []City
	for rows.Next() {
		var c City
		if err := rows.Scan(&c.ID, &c.CountryID, &c.RegionID, &c.Slug, &c.Name, &c.Latitude, &c.Longitude); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GeoRepo) GetCityBySlug(ctx context.Context, slug string) (*City, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT c.id, c.country_id, c.region_id, c.slug, c.name, COALESCE(c.latitude,0), COALESCE(c.longitude,0), co.slug
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		WHERE c.slug=$1 AND c.is_active=true
	`, slug)
	var c City
	err := row.Scan(&c.ID, &c.CountryID, &c.RegionID, &c.Slug, &c.Name, &c.Latitude, &c.Longitude, &c.CountrySlug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (r *GeoRepo) GetCityByID(ctx context.Context, id int64) (*City, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT c.id, c.country_id, c.region_id, c.slug, c.name, COALESCE(c.latitude,0), COALESCE(c.longitude,0), co.slug, c.timezone
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		WHERE c.id=$1 AND c.is_active=true
	`, id)
	var c City
	err := row.Scan(&c.ID, &c.CountryID, &c.RegionID, &c.Slug, &c.Name, &c.Latitude, &c.Longitude, &c.CountrySlug, &c.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (r *GeoRepo) ListCitiesByCountry(ctx context.Context, countrySlug string) ([]City, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT c.id, c.country_id, c.region_id, c.slug, c.name, COALESCE(c.latitude,0), COALESCE(c.longitude,0), co.slug
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		WHERE co.slug=$1 AND c.is_active=true AND co.is_active=true
		AND c.latitude IS NOT NULL AND c.longitude IS NOT NULL
		  AND c.latitude <> 0 AND c.longitude <> 0
		ORDER BY c.name
	`, countrySlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []City
	for rows.Next() {
		var c City
		if err := rows.Scan(&c.ID, &c.CountryID, &c.RegionID, &c.Slug, &c.Name, &c.Latitude, &c.Longitude, &c.CountrySlug); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListCountryCatalog returns countries that appear on the public map:
// active cities with coordinates and at least one published excursion.
func (r *GeoRepo) ListCountryCatalog(ctx context.Context) ([]CountryCatalog, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT co.slug, co.name, COALESCE(NULLIF(BTRIM(co.cover_image_url), ''), ''),
			c.slug, c.name, COUNT(DISTINCT e.id)::int,
			COALESCE(MAX(NULLIF(BTRIM(e.cover_image_url), '')), '')
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		JOIN excursions e ON e.city_id = c.id
		JOIN guide_profiles g ON g.id = e.guide_id
		WHERE c.is_active = true
		  AND c.latitude IS NOT NULL AND c.longitude IS NOT NULL
		  AND c.latitude <> 0 AND c.longitude <> 0
		  AND e.status = $1
		  AND g.status = $2
		GROUP BY co.id, co.slug, co.name, co.cover_image_url, c.id, c.slug, c.name
		ORDER BY co.name, c.name
	`, domain.ExcursionPublished, domain.GuideStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CountryCatalog, 0)
	index := map[string]int{}
	for rows.Next() {
		var countrySlug, countryName, countryCover, citySlug, cityName, cover string
		var excursionCount int
		if err := rows.Scan(&countrySlug, &countryName, &countryCover, &citySlug, &cityName, &excursionCount, &cover); err != nil {
			return nil, err
		}
		i, ok := index[countrySlug]
		if !ok {
			i = len(out)
			index[countrySlug] = i
			out = append(out, CountryCatalog{
				Slug:          countrySlug,
				Name:          countryName,
				CoverImageURL: countryCover,
				Cities:        []CountryCatalogCity{},
			})
		}
		out[i].Cities = append(out[i].Cities, CountryCatalogCity{
			Slug:           citySlug,
			Name:           cityName,
			ExcursionCount: excursionCount,
			CoverImageURL:  cover,
		})
		out[i].CityCount++
		out[i].ExcursionCount += excursionCount
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].CoverImageURL == "" {
			best := -1
			for _, city := range out[i].Cities {
				if city.CoverImageURL != "" && city.ExcursionCount > best {
					best = city.ExcursionCount
					out[i].CoverImageURL = city.CoverImageURL
				}
			}
		}
		if out[i].CoverImageURL != "" {
			for j := range out[i].Cities {
				if out[i].Cities[j].CoverImageURL == "" {
					out[i].Cities[j].CoverImageURL = out[i].CoverImageURL
				}
			}
		}
		locale.SortByName(out[i].Cities, func(c CountryCatalogCity) string { return c.Name })
	}
	locale.SortByName(out, func(c CountryCatalog) string { return c.Name })
	return out, nil
}

func (r *GeoRepo) ListMapPoints(ctx context.Context) ([]MapPoint, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT DISTINCT c.id, c.slug, c.name, co.slug, co.name, c.latitude, c.longitude
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		JOIN excursions e ON e.city_id = c.id
		JOIN guide_profiles g ON g.id = e.guide_id
		WHERE c.is_active=true
		  AND c.latitude IS NOT NULL AND c.longitude IS NOT NULL
		  AND c.latitude <> 0 AND c.longitude <> 0
		  AND e.status = $1
		  AND g.status = $2
		ORDER BY co.name, c.name
	`, domain.ExcursionPublished, domain.GuideStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MapPoint
	for rows.Next() {
		var p MapPoint
		if err := rows.Scan(&p.ID, &p.Slug, &p.Name, &p.CountrySlug, &p.CountryName, &p.Lat, &p.Lng); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *GeoRepo) ListCitiesForNameSync(ctx context.Context) ([]CityNameSyncRow, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT c.id, c.name, c.slug, co.slug, COALESCE(c.latitude, 0), COALESCE(c.longitude, 0)
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		WHERE c.is_active = true AND co.is_active = true
		ORDER BY c.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CityNameSyncRow
	for rows.Next() {
		var row CityNameSyncRow
		if err := rows.Scan(&row.ID, &row.Name, &row.Slug, &row.CountrySlug, &row.Latitude, &row.Longitude); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *GeoRepo) CreateCountry(ctx context.Context, slug, name string) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	err := r.db.Pool.QueryRow(ctx, `INSERT INTO countries (slug, name) VALUES ($1,$2) RETURNING id`, slug, name).Scan(&id)
	return id, err
}

func (r *GeoRepo) CreateRegion(ctx context.Context, countryID int64, slug, name string) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	err := r.db.Pool.QueryRow(ctx, `INSERT INTO regions (country_id, slug, name) VALUES ($1,$2,$3) RETURNING id`, countryID, slug, name).Scan(&id)
	return id, err
}

// cityTimezone — пояс нового міста: за ним рахується місцевий час зупинок рейсів.
func (r *GeoRepo) cityTimezone(ctx context.Context, countryID int64, lat, lng float64) (string, error) {
	var slug string
	if err := r.db.Pool.QueryRow(ctx, `SELECT slug FROM countries WHERE id=$1`, countryID).Scan(&slug); err != nil {
		return "", err
	}
	return domain.CityTimezone(slug, lat, lng), nil
}

func (r *GeoRepo) CreateCity(ctx context.Context, countryID, regionID int64, slug, name string, lat, lng float64) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	timezone, err := r.cityTimezone(ctx, countryID, lat, lng)
	if err != nil {
		return 0, err
	}
	err = r.db.Pool.QueryRow(ctx, `INSERT INTO cities (country_id, region_id, slug, name, latitude, longitude, timezone) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, countryID, regionID, slug, name, lat, lng, timezone).Scan(&id)
	return id, err
}

func (r *GeoRepo) UpdateCityCoords(ctx context.Context, cityID int64, lat, lng float64) error {
	if lat == 0 && lng == 0 {
		return nil
	}
	var countrySlug string
	err := r.db.Pool.QueryRow(ctx, `
		UPDATE cities c SET latitude=$2, longitude=$3, updated_at=NOW()
		FROM countries co
		WHERE c.id=$1 AND co.id = c.country_id
			AND (c.latitude IS NULL OR c.longitude IS NULL OR c.latitude=0 OR c.longitude=0)
		RETURNING co.slug
	`, cityID, lat, lng).Scan(&countrySlug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// Без координат міг стояти головний пояс країни; вказаний вручну не змінюється.
	_, err = r.db.Pool.Exec(ctx, `UPDATE cities SET timezone=$2 WHERE id=$1 AND timezone IN ('UTC', $3)`,
		cityID, domain.CityTimezone(countrySlug, lat, lng), domain.CityTimezone(countrySlug, 0, 0))
	return err
}

func (r *GeoRepo) UpdateCityName(ctx context.Context, cityID int64, name string) error {
	name = geocode.PlainG(strings.TrimSpace(name))
	if cityID <= 0 || name == "" {
		return nil
	}
	_, err := r.db.Pool.Exec(ctx, `UPDATE cities SET name=$2, updated_at=NOW() WHERE id=$1`, cityID, name)
	return err
}

func (r *GeoRepo) EnsureCountry(ctx context.Context, slug, name string) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO countries (slug, name) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, updated_at = NOW()
		RETURNING id
	`, slug, name).Scan(&id)
	return id, err
}

func (r *GeoRepo) EnsureRegion(ctx context.Context, countryID int64, slug, name string) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO regions (country_id, slug, name) VALUES ($1, $2, $3)
		ON CONFLICT (country_id, slug) DO UPDATE SET name = EXCLUDED.name, updated_at = NOW()
		RETURNING id
	`, countryID, slug, name).Scan(&id)
	return id, err
}

func (r *GeoRepo) EnsureCity(ctx context.Context, countryID, regionID int64, slug, name string, lat, lng float64) (int64, error) {
	name = geocode.PlainG(strings.TrimSpace(name))
	var id int64
	timezone, err := r.cityTimezone(ctx, countryID, lat, lng)
	if err != nil {
		return 0, err
	}
	err = r.db.Pool.QueryRow(ctx, `
		INSERT INTO cities (country_id, region_id, slug, name, latitude, longitude, timezone)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (region_id, slug) DO UPDATE SET
			name = EXCLUDED.name,
			latitude = CASE WHEN EXCLUDED.latitude <> 0 THEN EXCLUDED.latitude ELSE cities.latitude END,
			longitude = CASE WHEN EXCLUDED.longitude <> 0 THEN EXCLUDED.longitude ELSE cities.longitude END,
			timezone = CASE WHEN cities.timezone = 'UTC' THEN EXCLUDED.timezone ELSE cities.timezone END,
			updated_at = NOW()
		RETURNING id
	`, countryID, regionID, slug, name, lat, lng, timezone).Scan(&id)
	return id, err
}

func (r *GeoRepo) FindCityInCountry(ctx context.Context, countryID int64, name, slug string) (*City, error) {
	name = strings.TrimSpace(name)
	row := r.db.Pool.QueryRow(ctx, `
		SELECT c.id, c.country_id, c.region_id, c.slug, c.name, COALESCE(c.latitude,0), COALESCE(c.longitude,0), co.slug
		FROM cities c
		JOIN countries co ON co.id = c.country_id
		WHERE c.country_id = $1 AND c.is_active = true
		  AND (
		    lower(trim(c.name)) = lower(trim($2))
		    OR lower(c.slug) = lower($3)
		  )
		ORDER BY c.id
		LIMIT 1
	`, countryID, name, slug)
	var c City
	err := row.Scan(&c.ID, &c.CountryID, &c.RegionID, &c.Slug, &c.Name, &c.Latitude, &c.Longitude, &c.CountrySlug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

// ResolveOrCreateCity повертає існуюче місто за назвою/slug у країні або створює нове.
func (r *GeoRepo) ResolveOrCreateCity(ctx context.Context, countryID, regionID int64, slug, name string, lat, lng float64) (id int64, created bool, err error) {
	if existing, err := r.FindCityInCountry(ctx, countryID, name, slug); err != nil {
		return 0, false, err
	} else if existing != nil {
		return existing.ID, false, nil
	}
	id, err = r.EnsureCity(ctx, countryID, regionID, slug, name, lat, lng)
	return id, true, err
}
