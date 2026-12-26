package handlers

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMaskContacts(t *testing.T) {
	dto := map[string]any{
		"phone": "+380501112233", "email": "", "telegram": "@secret", "display_name": "Перевізник",
		"rides": []map[string]any{{"phone": "+380509998877", "id": 1}},
	}
	maskContacts(dto)
	raw, _ := json.Marshal(dto)
	for _, secret := range []string{"+380", "@secret"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("contact leaked: %s", raw)
		}
	}
	got := dto["contact_channels"].([]string)
	if len(got) != 2 || got[0] != "phone" || got[1] != "telegram" {
		t.Fatalf("channels = %v", got)
	}
}
