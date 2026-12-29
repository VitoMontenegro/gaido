package app_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/vitomonte/experts-tourister/internal/app"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

const roleTestOrigin = "http://localhost:3000"

var roleLoginSeq atomic.Int64

// roleLogin унікальний і в межах однієї секунди: таблиці тестів реєструють багато людей поспіль.
func roleLogin(prefix string) string {
	return prefix + strconv.FormatInt(time.Now().UnixNano(), 36) + "x" + strconv.FormatInt(roleLoginSeq.Add(1), 10)
}

func newRoleApp(t *testing.T) *app.App {
	t.Helper()
	cfg := testConfig()
	cfg.PublicBaseURL = roleTestOrigin
	cfg.CORSOrigins = []string{roleTestOrigin}
	cfg.OAuthGoogleEnabled, cfg.OAuthFacebookEnabled = true, true
	cfg.GoogleOAuthClientID, cfg.GoogleOAuthSecret = "test-client", "test-secret"
	cfg.FacebookAppID, cfg.FacebookAppSecret = "test-app", "test-secret"
	return newTestAppWithConfig(t, cfg)
}

func roleRegisterBody(email, section string, extra map[string]any) map[string]any {
	body := map[string]any{
		"email": email, "password": "smokepass12345", "first_name": "Smoke", "last_name": "Role",
		"accept_privacy": true, "accept_site_rules": true, "accept_placement_rules": true,
		"return_origin": roleTestOrigin + section,
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func devToken(t *testing.T, res smokeResp) string {
	t.Helper()
	out := decodeJSON[struct {
		DevToken string `json:"dev_token"`
	}](t, res.body)
	if res.code != http.StatusOK || out.DevToken == "" {
		t.Fatalf("no dev_token: %d %s", res.code, res.body)
	}
	return out.DevToken
}

// landing — адреса після підтвердження та ролі, з якими відкрилася сесія.
func landing(t *testing.T, a *app.App, res smokeResp) (path string, roles []string, token string) {
	t.Helper()
	if res.code != http.StatusFound {
		t.Fatalf("no redirect: %d %s", res.code, res.body)
	}
	path = strings.TrimPrefix(res.hdr.Get("Location"), roleTestOrigin)
	token, _ = refreshTokenWithCookies(t, a, parseSetCookies(res.hdr))
	me := smokeRequest(t, a, http.MethodGet, "/api/v1/account/me", nil, token, nil)
	roles = decodeJSON[struct {
		Roles []string `json:"roles"`
	}](t, me.body).Roles
	return path, roles, token
}

var (
	touristOnly  = []string{domain.RoleTourist}
	touristGuide = []string{domain.RoleTourist, domain.RoleGuide}
)

var registerRoleCases = []struct {
	name, section, role string
	path                string
	roles               []string
}{
	{"traveler", "/svit", "traveler", "/svit/account?entry=auth", touristOnly},
	{"passenger", "/vezu", "traveler", "/vezu/account?entry=auth", touristOnly},
	{"service user", "/servis", "traveler", "/servis/account?entry=auth", touristOnly},
	{"portal traveler", "", "traveler", "/svit/account?entry=auth", touristOnly},
	{"guide", "/svit", "guide", "/svit/account/guide/profile?entry=auth", touristGuide},
	{"organizer", "/svit", "organizer", "/svit/account/tours/profile", touristOnly},
	{"carrier", "/vezu", "carrier", "/vezu/account/carrier", touristOnly},
	{"provider", "/servis", "provider", "/servis/account/provider", touristOnly},
	{"provider from another section", "/vezu", "provider", "/servis/account/provider", touristOnly},
}

func TestRegisterRole_opensCabinet(t *testing.T) {
	a := newRoleApp(t)
	for _, tc := range registerRoleCases {
		t.Run(tc.name, func(t *testing.T) {
			email := roleLogin("role") + "@test.local"
			res := smokeRequest(t, a, http.MethodPost, "/api/v1/auth/register", roleRegisterBody(email, tc.section, map[string]any{"role": tc.role}), "", nil)
			path, roles, token := landing(t, a, smokeRequest(t, a, http.MethodGet, "/api/v1/auth/register/confirm?token="+devToken(t, res), nil, "", nil))
			if path != tc.path || !slices.Equal(roles, tc.roles) {
				t.Fatalf("got %s %v, want %s %v", path, roles, tc.path, tc.roles)
			}
			// Обрана роль не відкриває чужий кабінет: права дає лише роль у БД.
			want := http.StatusForbidden
			if tc.role == "guide" {
				want = http.StatusOK
			}
			if got := smokeRequest(t, a, http.MethodGet, "/api/v1/account/guide/dashboard", nil, token, nil); got.code != want {
				t.Fatalf("guide dashboard: %d, want %d", got.code, want)
			}
		})
	}
}

func TestRegisterRole_asGuideWorksAsBefore(t *testing.T) {
	a := newRoleApp(t)
	for _, tc := range []struct {
		section string
		asGuide bool
		path    string
		roles   []string
	}{
		{"/svit", true, "/svit/account/guide/profile", touristGuide},
		{"", true, "/account/guide/profile", touristGuide},
		{"/svit", false, "/svit/", touristOnly},
		{"/vezu", false, "/vezu/", touristOnly},
	} {
		body := roleRegisterBody(roleLogin("legacy")+"@test.local", tc.section, map[string]any{"as_guide": tc.asGuide, "accept_site_rules": !tc.asGuide})
		res := smokeRequest(t, a, http.MethodPost, "/api/v1/auth/register", body, "", nil)
		path, roles, _ := landing(t, a, smokeRequest(t, a, http.MethodGet, "/api/v1/auth/register/confirm?token="+devToken(t, res), nil, "", nil))
		if path != tc.path || !slices.Equal(roles, tc.roles) {
			t.Fatalf("section %q as_guide=%v: got %s %v", tc.section, tc.asGuide, path, roles)
		}
	}
}

func TestRegisterRole_rejectsBadInput(t *testing.T) {
	a := newRoleApp(t)
	for name, extra := range map[string]map[string]any{
		"unknown":            {"role": "admin"},
		"access role":        {"role": domain.RoleAdmin},
		"letter case":        {"role": "Guide"},
		"as_guide conflict":  {"role": "carrier", "as_guide": true},
		"guide, no rules":    {"role": "guide", "accept_placement_rules": false},
		"provider, no rules": {"role": "provider", "accept_site_rules": false},
	} {
		res := smokeRequest(t, a, http.MethodPost, "/api/v1/auth/register", roleRegisterBody(roleLogin("bad")+"@test.local", "/svit", extra), "", nil)
		if res.code != http.StatusBadRequest || !strings.Contains(string(res.body), "VALIDATION_ERROR") {
			t.Fatalf("%s: %d %s", name, res.code, res.body)
		}
	}
}

func TestRegisterRole_survivesResend(t *testing.T) {
	a := newRoleApp(t)
	email := roleLogin("resend") + "@test.local"
	register := func(role string) string {
		t.Helper()
		return devToken(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/register", roleRegisterBody(email, "/vezu", map[string]any{"role": role}), "", nil))
	}
	// Повторна реєстрація з іншою роллю замінює попередній вибір.
	register("traveler")
	first := register("carrier")
	smokeExec(t, `UPDATE email_tokens SET last_sent_at = NOW() - INTERVAL '2 minutes' WHERE email=$1`, email)
	again := devToken(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/register/resend", map[string]any{"email": email}, "", nil))
	if res := smokeRequest(t, a, http.MethodGet, "/api/v1/auth/register/confirm?token="+first, nil, "", nil); !strings.HasSuffix(res.hdr.Get("Location"), "/login?confirm=invalid") {
		t.Fatalf("old link works: %s", res.hdr.Get("Location"))
	}
	if path, _, _ := landing(t, a, smokeRequest(t, a, http.MethodGet, "/api/v1/auth/register/confirm?token="+again, nil, "", nil)); path != "/vezu/account/carrier" {
		t.Fatalf("got %s", path)
	}
}

// oauthPerson — кого «впізнає» провайдер у тесті.
type oauthPerson struct{ id, email string }

// stubOAuth відповідає замість Google і Facebook.
func stubOAuth(t *testing.T, person *oauthPerson, nonce *string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	real := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = real })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var out map[string]any
		switch r.URL.Host + r.URL.Path {
		case "oauth2.googleapis.com/token":
			tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss": "https://accounts.google.com", "aud": "test-client", "sub": person.id, "nonce": *nonce,
				"email": person.email, "email_verified": true, "hd": "test.local", "given_name": "Smoke", "family_name": "Google",
				"exp": time.Now().Add(time.Hour).Unix(),
			})
			tok.Header["kid"] = "test"
			signed, err := tok.SignedString(key)
			if err != nil {
				return nil, err
			}
			out = map[string]any{"id_token": signed}
		case "www.googleapis.com/oauth2/v1/certs":
			out = map[string]any{"test": pub}
		case "graph.facebook.com/v21.0/oauth/access_token":
			out = map[string]any{"access_token": "user"}
		case "graph.facebook.com/debug_token":
			out = map[string]any{"data": map[string]any{"app_id": "test-app", "is_valid": true}}
		case "graph.facebook.com/v21.0/me":
			out = map[string]any{"id": person.id, "email": person.email, "first_name": "Smoke", "last_name": "Facebook"}
		default:
			return real.RoundTrip(r)
		}
		raw, _ := json.Marshal(out)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(raw))), Request: r}, nil
	})
}

var nonceRe = regexp.MustCompile(`nonce=([0-9a-f]+)`)

func TestOAuthRole_opensCabinet(t *testing.T) {
	a := newRoleApp(t)
	var person oauthPerson
	var nonce string
	stubOAuth(t, &person, &nonce)

	start := func(provider, section, role string) smokeResp {
		t.Helper()
		q := url.Values{"return_origin": {roleTestOrigin + section}, "accept_privacy": {"1"}, "accept_site_rules": {"1"}, "accept_placement_rules": {"1"}}
		if role != "" {
			q.Set("role", role)
		}
		return smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/"+provider+"/start?"+q.Encode(), nil, "", nil)
	}
	login := func(provider, section, role string) smokeResp {
		t.Helper()
		res := start(provider, section, role)
		if m := nonceRe.FindSubmatch(res.body); m != nil {
			nonce = string(m[1])
		}
		for _, c := range parseSetCookies(res.hdr) {
			if c.Name == "oauth_tx" {
				return smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/"+provider+"/callback?code=x&state="+c.Value, nil, "", []*http.Cookie{c})
			}
		}
		t.Fatalf("no oauth_tx: %d %s", res.code, res.body)
		return smokeResp{}
	}

	for _, provider := range []string{"google", "facebook"} {
		for _, tc := range registerRoleCases {
			t.Run(provider+" "+tc.name, func(t *testing.T) {
				id := roleLogin("oa")
				person = oauthPerson{id: id, email: id + "@test.local"}
				path, roles, _ := landing(t, a, login(provider, tc.section, tc.role))
				if path != tc.path || !slices.Equal(roles, tc.roles) {
					t.Fatalf("got %s %v, want %s %v", path, roles, tc.path, tc.roles)
				}
			})
		}
	}

	t.Run("facebook without email keeps role", func(t *testing.T) {
		id := roleLogin("noemail")
		person = oauthPerson{id: id}
		res := login("facebook", "/svit", "guide")
		if got := res.hdr.Get("Location"); got != roleTestOrigin+"/svit/login?oauth=email" {
			t.Fatalf("got %s", got)
		}
		tok := devToken(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/oauth/complete", map[string]any{"email": id + "@test.local"}, "", parseSetCookies(res.hdr)))
		path, roles, _ := landing(t, a, smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/complete?token="+tok, nil, "", nil))
		if path != "/svit/account/guide/profile?entry=auth" || !slices.Equal(roles, touristGuide) {
			t.Fatalf("got %s %v", path, roles)
		}
	})

	t.Run("repeated login", func(t *testing.T) {
		id := roleLogin("again")
		person = oauthPerson{id: id, email: id + "@test.local"}
		if path, _, _ := landing(t, a, login("google", "/svit", "")); path != "/svit/" {
			t.Fatalf("plain login: %s", path)
		}
		// Наявний акаунт ролі гіда не отримує: її дасть збереження профілю.
		path, roles, token := landing(t, a, login("google", "/svit", "guide"))
		if path != "/svit/account/guide/profile?entry=auth" || !slices.Equal(roles, touristOnly) {
			t.Fatalf("tourist as guide: %s %v", path, roles)
		}
		if res := smokeRequest(t, a, http.MethodPut, "/api/v1/account/guide/profile", map[string]any{"display_name": "Smoke Guide"}, token, nil); res.code != http.StatusOK {
			t.Fatalf("save profile: %d %s", res.code, res.body)
		}
		// Той самий токен доступу вже відкриває кабінет: ролі читаються з БД.
		if res := smokeRequest(t, a, http.MethodGet, "/api/v1/account/guide/dashboard", nil, token, nil); res.code != http.StatusOK {
			t.Fatalf("dashboard: %d %s", res.code, res.body)
		}
		for _, tc := range []struct{ section, role, path string }{
			{"/svit", "guide", "/svit/account/guide"},
			{"/svit", "", "/svit/account?entry=auth"},
			{"/vezu", "", "/vezu/"},
			{"", "", "/"},
		} {
			if path, _, _ := landing(t, a, login("google", tc.section, tc.role)); path != tc.path {
				t.Fatalf("section %q role %q: %s, want %s", tc.section, tc.role, path, tc.path)
			}
		}
	})

	t.Run("bad role", func(t *testing.T) {
		if res := start("google", "/svit", "admin"); res.hdr.Get("Location") != roleTestOrigin+"/svit/login?oauth=invalid" {
			t.Fatalf("unknown role: %d %s", res.code, res.hdr.Get("Location"))
		}
		res := smokeRequest(t, a, http.MethodGet, "/api/v1/auth/oauth/google/start?role=guide&accept_privacy=1&accept_site_rules=1", nil, "", nil)
		if !strings.HasSuffix(res.hdr.Get("Location"), "/login?oauth=invalid") {
			t.Fatalf("guide without placement rules: %d %s", res.code, res.hdr.Get("Location"))
		}
	})
}
