package dbmigrate

import (
	"database/sql"

	"github.com/pressly/goose/v3"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

func init() {
	goose.AddNamedMigration("000108_city_timezones.go", upCityTimezones, downCityTimezones)
}

// upCityTimezones заповнює cities.timezone: досі в усіх міст стояло значення за замовчуванням 'UTC'.
// Пояси, вказані вручну, не змінюються.
func upCityTimezones(tx *sql.Tx) error {
	rows, err := tx.Query(`
		SELECT c.id, co.slug, COALESCE(c.latitude, 0), COALESCE(c.longitude, 0)
		FROM cities c JOIN countries co ON co.id = c.country_id
		WHERE c.timezone IN ('UTC', '')`)
	if err != nil {
		return err
	}
	defer rows.Close()
	byZone := map[string][]int64{}
	for rows.Next() {
		var id int64
		var slug string
		var lat, lng float64
		if err := rows.Scan(&id, &slug, &lat, &lng); err != nil {
			return err
		}
		zone := domain.CityTimezone(slug, lat, lng)
		byZone[zone] = append(byZone[zone], id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for zone, ids := range byZone {
		if _, err := tx.Exec(`UPDATE cities SET timezone = $1 WHERE id = ANY($2)`, zone, ids); err != nil {
			return err
		}
	}
	return nil
}

func downCityTimezones(tx *sql.Tx) error {
	_, err := tx.Exec(`UPDATE cities SET timezone = 'UTC'`)
	return err
}
