package app_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vitomonte/experts-tourister/internal/auth"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
)

func refreshCookie(t *testing.T, cookies []*http.Cookie) *http.Cookie {
	t.Helper()
	for _, c := range cookies {
		if c.Name == "refresh_token" && c.Value != "" {
			return c
		}
	}
	t.Fatal("no refresh_token cookie")
	return nil
}

func canRefresh(t *testing.T, res smokeResp) bool {
	t.Helper()
	if res.code != http.StatusOK {
		t.Fatalf("refresh: %d %s", res.code, res.body)
	}
	return decodeJSON[struct {
		AccessToken string `json:"access_token"`
	}](t, res.body).AccessToken != ""
}

// ageRefreshToken makes the token two days old, so the next refresh replaces it.
func ageRefreshToken(t *testing.T, c *http.Cookie) {
	t.Helper()
	smokeExec(t, `UPDATE refresh_tokens SET expires_at = expires_at - INTERVAL '2 days' WHERE token_hash=$1`, auth.HashToken(c.Value))
}

// A fresh cookie is not replaced: a reload that aborts the response has nothing to lose.
func TestRefresh_freshTokenIsKept(t *testing.T) {
	a := newTestApp(t)
	_, cookies := registerUser(t, a, uniqueLogin("keep"), false)
	shared := []*http.Cookie{refreshCookie(t, cookies)}
	for i := range 40 {
		res := smokeRequest(t, a, http.MethodPost, "/api/v1/auth/refresh", nil, "", shared)
		if !canRefresh(t, res) {
			t.Fatalf("refresh %d: %s", i, res.body)
		}
		if got := parseSetCookies(res.hdr); len(got) != 0 {
			t.Fatalf("refresh %d replaced a fresh cookie: %v", i, got)
		}
	}
}

// Tabs opened together send the same cookie: none of them may end the session.
func TestRefresh_parallelTabsKeepSession(t *testing.T) {
	a := newTestApp(t)
	_, cookies := registerUser(t, a, uniqueLogin("tabs"), false)
	shared := []*http.Cookie{refreshCookie(t, cookies)}
	ageRefreshToken(t, shared[0])

	results := make([]smokeResp, 6)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = smokeRequest(t, a, http.MethodPost, "/api/v1/auth/refresh", nil, "", shared)
		}()
	}
	wg.Wait()
	for i, res := range results {
		if !canRefresh(t, res) {
			t.Fatalf("tab %d logged out: %s", i, res.body)
		}
		// The browser keeps whichever cookie arrives last, so each must work.
		next := []*http.Cookie{refreshCookie(t, parseSetCookies(res.hdr))}
		if !canRefresh(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/refresh", nil, "", next)) {
			t.Fatalf("cookie of tab %d does not work", i)
		}
	}
}

func TestRefresh_rotatedTokenExpires(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	db, err := pgxpool.New(ctx, testConfig().DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	_, cookies := registerUser(t, a, uniqueLogin("grace"), false)
	old := refreshCookie(t, cookies)
	ageRefreshToken(t, old)
	hash := auth.HashToken(old.Value)
	expiry := func() (userID int64, exp time.Time) {
		t.Helper()
		if err := db.QueryRow(ctx, `SELECT user_id, expires_at FROM refresh_tokens WHERE token_hash=$1`, hash).Scan(&userID, &exp); err != nil {
			t.Fatal(err)
		}
		return userID, exp
	}

	_, fresh := refreshTokenWithCookies(t, a, []*http.Cookie{old})
	userID, first := expiry()
	if left := time.Until(first); left <= 0 || left > postgres.RefreshTokenGrace {
		t.Fatalf("rotated token lives %v", left)
	}
	refreshTokenWithCookies(t, a, []*http.Cookie{old})
	if _, second := expiry(); !second.Equal(first) {
		t.Fatalf("reuse moved expiry %v -> %v", first, second)
	}

	if _, err := db.Exec(ctx, `UPDATE refresh_tokens SET expires_at = NOW() - INTERVAL '1 second' WHERE token_hash=$1`, hash); err != nil {
		t.Fatal(err)
	}
	if canRefresh(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/refresh", nil, "", []*http.Cookie{old})) {
		t.Fatal("expired token accepted")
	}
	// Expired tokens are removed when the next one is replaced.
	ageRefreshToken(t, refreshCookie(t, fresh))
	refreshTokenWithCookies(t, a, []*http.Cookie{refreshCookie(t, fresh)})
	var expired int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM refresh_tokens WHERE user_id=$1 AND expires_at < NOW()`, userID).Scan(&expired); err != nil {
		t.Fatal(err)
	}
	if expired != 0 {
		t.Fatalf("%d expired tokens left", expired)
	}
}

// Logout ends this session at once, other devices stay signed in.
func TestRefresh_logoutClosesRotatedTokens(t *testing.T) {
	a := newTestApp(t)
	login := uniqueLogin("logout")
	_, cookies := registerUser(t, a, login, false)
	_, device := loginUser(t, a, login+"@test.local", "smokepass12345")
	old := refreshCookie(t, cookies)
	ageRefreshToken(t, old)
	_, next := refreshTokenWithCookies(t, a, []*http.Cookie{old})
	current := refreshCookie(t, next)

	if res := smokeRequest(t, a, http.MethodPost, "/api/v1/auth/logout", nil, "", []*http.Cookie{current}); res.code != http.StatusOK {
		t.Fatalf("logout: %d %s", res.code, res.body)
	}
	for name, c := range map[string]*http.Cookie{"rotated": old, "current": current} {
		if canRefresh(t, smokeRequest(t, a, http.MethodPost, "/api/v1/auth/refresh", nil, "", []*http.Cookie{c})) {
			t.Fatalf("%s token works after logout", name)
		}
	}
	refreshTokenWithCookies(t, a, []*http.Cookie{refreshCookie(t, device)})
}
