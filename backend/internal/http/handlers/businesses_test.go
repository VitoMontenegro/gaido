package handlers

import (
	"strings"
	"testing"
)

func TestNormalizeHTTPURL(t *testing.T) {
	ok := map[string]string{
		"":                          "",
		"example.com":               "https://example.com",
		"//example.com/a":           "https://example.com/a",
		"example.com:8080/a":        "https://example.com:8080/a",
		"http://example.com/?q=1#x": "http://example.com/?q=1#x",
		" https://example.com ":     "https://example.com",
	}
	for in, want := range ok {
		if got, valid := normalizeHTTPURL(in); !valid || got != want {
			t.Errorf("%q: got %q %v, want %q", in, got, valid, want)
		}
	}
	for _, in := range []string{
		"javascript:alert(1)", "JavaScript://example.com/%0aalert(1)", "data:text/html,x", "ftp://example.com",
		"https://", "https://user:pass@example.com", "localhost", `https://example.com/"onclick=x`, "два слова",
	} {
		if got, valid := normalizeHTTPURL(in); valid {
			t.Errorf("%q must be rejected, got %q", in, got)
		}
	}
}

func TestParseBusinessSubmit(t *testing.T) {
	city := int64(1)
	photo := func(i int) string { return strings.Repeat("0", 31) + string("0123456789abcdef"[i]) + ".jpg" }
	valid := func() businessSubmitReq {
		return businessSubmitReq{Name: " Салон  <b>Краса</b> ", Category: "beauty", CityID: &city, Phone: "+49 30 123456"}
	}
	in, errs := parseBusinessSubmit(valid(), func(string) bool { return true })
	if len(errs) != 0 || in.Name != "Салон Краса" || len(in.Formats) != 1 || in.Formats[0] != "on_site" {
		t.Fatalf("valid form: %+v %v", in, errs)
	}

	nine := make([]string, 9)
	for i := range nine {
		nine[i] = photo(i)
	}
	cases := []struct {
		field  string
		change func(*businessSubmitReq)
	}{
		{"name", func(r *businessSubmitReq) { r.Name = "<i></i>" }},
		{"name", func(r *businessSubmitReq) { r.Name = strings.Repeat("я", 121) }},
		{"category", func(r *businessSubmitReq) { r.Category = "" }},
		{"city_id", func(r *businessSubmitReq) { r.CityID = nil }},
		{"formats", func(r *businessSubmitReq) { r.Formats = []string{"space"} }},
		{"contacts", func(r *businessSubmitReq) { r.Phone = "" }},
		{"phone", func(r *businessSubmitReq) { r.Phone = "call me" }},
		{"email", func(r *businessSubmitReq) { r.Email = "x" }},
		{"website", func(r *businessSubmitReq) { r.Website = "javascript:alert(1)" }},
		{"instagram", func(r *businessSubmitReq) { r.Instagram = "javascript:alert(1)" }},
		{"viber", func(r *businessSubmitReq) { r.Viber = "viber://chat?number=1" }},
		{"photos", func(r *businessSubmitReq) { r.Photos = []string{"../secret.jpg"} }},
		{"photos", func(r *businessSubmitReq) { r.Photos = []string{"https://evil.example/a.jpg"} }},
		{"photos", func(r *businessSubmitReq) { r.Photos = nine }},
	}
	for _, tc := range cases {
		req := valid()
		tc.change(&req)
		_, errs := parseBusinessSubmit(req, func(string) bool { return true })
		if len(errs) != 1 || errs[0].Field != tc.field {
			t.Errorf("%s: got %v", tc.field, errs)
		}
	}

	online := valid()
	online.CityID, online.Formats = nil, []string{"online", "online"}
	online.Photos = []string{photo(1), photo(1), photo(2)}
	in, errs = parseBusinessSubmit(online, func(string) bool { return true })
	if len(errs) != 0 || len(in.Formats) != 1 || len(in.Photos) != 2 {
		t.Fatalf("online without city: %+v %v", in, errs)
	}
	if _, errs = parseBusinessSubmit(online, func(string) bool { return false }); len(errs) != 1 || errs[0].Field != "photos" {
		t.Fatalf("missing photo file: %v", errs)
	}
}
