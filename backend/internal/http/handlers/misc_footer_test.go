package handlers

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

// Значення за замовчуванням і міграція 000117 мають давати той самий футер послуг.
func TestDefaultServicesFooter_matchesMigration(t *testing.T) {
	def := defaultServicesFooter()

	sql, err := os.ReadFile("../../../migrations/000117_services_footer.sql")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?s)'\{columns\}', '(\[.*?\])'::jsonb\)`).FindSubmatch(sql)
	if match == nil {
		t.Fatal("columns JSON not found in migration")
	}
	var columns []domain.FooterColumn
	if err := json.Unmarshal(match[1], &columns); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(columns)
	got, _ := json.Marshal(def.Columns)
	if string(got) != string(want) {
		t.Fatalf("columns differ:\n default   %s\n migration %s", got, want)
	}

	for _, value := range []string{def.Email, def.Telegram, def.Description} {
		if value == "" || !regexp.MustCompile(regexp.QuoteMeta("'"+value+"'")).Match(sql) {
			t.Fatalf("value %q is empty or missing in migration", value)
		}
	}
}
