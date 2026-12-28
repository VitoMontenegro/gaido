package app_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Скасований вхід через Google повертає в розділ, з якого його почали.
func TestOAuthCancelKeepsSection(t *testing.T) {
	cfg := testConfig()
	cfg.OAuthGoogleEnabled = true
	cfg.GoogleOAuthClientID, cfg.GoogleOAuthSecret = "test-client", "test-secret"
	cfg.PublicBaseURL = "http://localhost:3000"
	a := newTestAppWithConfig(t, cfg)

	start := func(section string) *http.Cookie {
		t.Helper()
		res := smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/google/start?return_origin="+url.QueryEscape("http://localhost:3000"+section), nil, "", nil)
		for _, c := range (&http.Response{Header: res.hdr}).Cookies() {
			if c.Name == "oauth_tx" && c.Value != "" {
				return c
			}
		}
		t.Fatalf("no oauth_tx cookie: %d %s", res.code, res.body)
		return nil
	}
	cancel := func(state string, cookies ...*http.Cookie) string {
		t.Helper()
		res := smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/google/callback?error=access_denied&state="+state, nil, "", cookies)
		return strings.TrimPrefix(res.hdr.Get("Location"), "http://localhost:3000")
	}

	for _, section := range []string{"", "/svit", "/servis", "/vezu"} {
		c := start(section)
		if got := cancel(c.Value, c); got != section+"/login?oauth=cancelled" {
			t.Fatalf("section %q: %s", section, got)
		}
	}
	// Чужий або відсутній cookie — загальна сторінка входу.
	c := start("/vezu")
	for _, got := range []string{cancel(c.Value), cancel(c.Value, start("/svit")), cancel("", c)} {
		if got != "/login?oauth=cancelled" {
			t.Fatalf("got %s", got)
		}
	}
}
