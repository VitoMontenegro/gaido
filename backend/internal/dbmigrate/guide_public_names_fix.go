package dbmigrate

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigration("000100_guide_public_names_fix.go", upGuidePublicNamesFix, downGuidePublicNamesFix)
}

// upGuidePublicNamesFix виправляє імена, де прізвище лишилося видимим: переплутані місцями
// імʼя та прізвище, прізвища з кількох слів, акаунти з іншим імʼям.
func upGuidePublicNamesFix(tx *sql.Tx) error {
	return refreshPublicNames(tx, true)
}

func downGuidePublicNamesFix(*sql.Tx) error { return nil }
