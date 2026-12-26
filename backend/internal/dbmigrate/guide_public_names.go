package dbmigrate

import (
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

func init() {
	goose.AddNamedMigration("000099_guide_public_names.go", upGuidePublicNames, downGuidePublicNames)
}

type nameRow struct {
	id                         int64
	first, last, display, slug string
	kind, public               string
}

// upGuidePublicNames ховає прізвища гідів і приватних організаторів: публічне імʼя
// «Катерина Г.» та адреса «kateryna-1234». Стара адреса лишається у profile_slug_aliases,
// тому відразу дає 301 на нову.
func upGuidePublicNames(tx *sql.Tx) error {
	if _, err := tx.Exec(`
		ALTER TABLE guide_profiles ADD COLUMN IF NOT EXISTS public_name VARCHAR(255) NOT NULL DEFAULT '';
		ALTER TABLE tour_organizers ADD COLUMN IF NOT EXISTS public_name VARCHAR(255) NOT NULL DEFAULT '';
	`); err != nil {
		return err
	}

	return refreshPublicNames(tx, false)
}

// refreshPublicNames перераховує публічні імена й адреси. З onlyChanged адреса
// змінюється лише там, де змінилося саме публічне імʼя.
func refreshPublicNames(tx *sql.Tx, onlyChanged bool) error {
	guides, err := readNames(tx, `
		SELECT gp.id,
			COALESCE(NULLIF(btrim(gp.first_name), ''), u.first_name, ''),
			COALESCE(NULLIF(btrim(gp.last_name), ''), u.last_name, ''),
			COALESCE(gp.display_name, ''), COALESCE(gp.website_slug, ''), '', gp.public_name
		FROM guide_profiles gp JOIN users u ON u.id = gp.user_id
		ORDER BY gp.id`)
	if err != nil {
		return err
	}
	for _, g := range guides {
		name := identity.PublicName(g.first, g.last, g.display)
		if onlyChanged && name == g.public {
			continue
		}
		slug, err := freeGuideSlug(tx, identity.GuideSlug(g.first, g.last, g.display, g.id), g.id)
		if err != nil {
			return err
		}
		if g.slug != "" && g.slug != slug {
			if _, err := tx.Exec(`
				INSERT INTO profile_slug_aliases (space, slug, profile_id, is_current)
				VALUES ('guide', $1, $2, FALSE)
				ON CONFLICT (space, slug) DO NOTHING`, g.slug, g.id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE profile_slug_aliases SET is_current = FALSE WHERE space = 'guide' AND profile_id = $1`, g.id); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT INTO profile_slug_aliases (space, slug, profile_id, is_current)
			VALUES ('guide', $1, $2, TRUE)
			ON CONFLICT (space, slug) DO UPDATE SET is_current = TRUE`, slug, g.id); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE guide_profiles SET public_name = $2, website_slug = $3 WHERE id = $1`,
			g.id, name, slug); err != nil {
			return err
		}
	}

	organizers, err := readNames(tx, `
		SELECT o.id, COALESCE(u.first_name, ''), COALESCE(u.last_name, ''), o.name, '', o.kind, o.public_name
		FROM tour_organizers o JOIN users u ON u.id = o.user_id
		ORDER BY o.id`)
	if err != nil {
		return err
	}
	for _, o := range organizers {
		name := o.display
		if o.kind == "individual" {
			name = identity.PublicName(o.first, o.last, o.display)
		}
		if _, err := tx.Exec(`UPDATE tour_organizers SET public_name = $2 WHERE id = $1`, o.id, name); err != nil {
			return err
		}
	}
	return nil
}

func readNames(tx *sql.Tx, query string) ([]nameRow, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []nameRow
	for rows.Next() {
		var n nameRow
		if err := rows.Scan(&n.id, &n.first, &n.last, &n.display, &n.slug, &n.kind, &n.public); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// freeGuideSlug додає суфікс, якщо таку саму адресу вже мав інший гід.
func freeGuideSlug(tx *sql.Tx, base string, id int64) (string, error) {
	slug := base
	for i := 2; ; i++ {
		var taken bool
		if err := tx.QueryRow(`
			SELECT EXISTS (SELECT 1 FROM guide_profiles WHERE website_slug = $1 AND id <> $2)
				OR EXISTS (SELECT 1 FROM profile_slug_aliases WHERE space = 'guide' AND slug = $1 AND profile_id <> $2)`,
			slug, id).Scan(&taken); err != nil {
			return "", err
		}
		if !taken {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

// downGuidePublicNames прибирає лише колонки: нові адреси вже могли розійтися, тож лишаються чинними.
func downGuidePublicNames(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE guide_profiles DROP COLUMN IF EXISTS public_name;
		ALTER TABLE tour_organizers DROP COLUMN IF EXISTS public_name;
	`)
	return err
}
