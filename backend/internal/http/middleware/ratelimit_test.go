package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestAuthRateLimit_blocksAfterMax(t *testing.T) {
	limit := AuthRateLimit(3, time.Minute, false)
	h := limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ip := "203.0.113.10"
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: status %d", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestAuthRateLimit_getRedirectsInsteadOfJSON(t *testing.T) {
	limit := AuthRateLimit(1, time.Minute, false)
	h := limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	ip := "203.0.113.40"
	okReq := httptest.NewRequest(http.MethodGet, "/auth/oauth/google/callback", nil)
	okReq.RemoteAddr = ip + ":1234"
	okRec := httptest.NewRecorder()
	h.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("first GET: status %d", okRec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/oauth/google/callback", nil)
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d body %s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/login?oauth=rate" {
		t.Fatalf("location %q", loc)
	}
}

func TestAuthRateLimit_separateIPs(t *testing.T) {
	limit := AuthRateLimit(1, time.Minute, false)
	h := limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, ip := range []string{"203.0.113.1", "203.0.113.2"} {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("ip %s: status %d", ip, rec.Code)
		}
	}
}

func TestClientIP_trustProxy(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.50, 10.0.0.2")

	if got := ClientIP(req, false); got != "10.0.0.1" {
		t.Fatalf("without trust: got %q", got)
	}
	// Left-most XFF entry is client-controlled; the right-most is our proxy's.
	if got := ClientIP(req, true); got != "10.0.0.2" {
		t.Fatalf("with trust (xff): got %q", got)
	}
	req.Header.Set("X-Real-IP", "198.51.100.7")
	if got := ClientIP(req, true); got != "198.51.100.7" {
		t.Fatalf("with trust (x-real-ip): got %q", got)
	}
}

func TestClientIP_spoofedForwardedForIgnored(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	// Client sends a fake XFF; nginx appends the real address.
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.9")
	req.Header.Set("X-Real-IP", "203.0.113.9")
	if got := ClientIP(req, true); got != "203.0.113.9" {
		t.Fatalf("got %q, want real client 203.0.113.9", got)
	}
	req.Header.Set("X-Real-IP", "not-an-ip")
	if got := ClientIP(req, true); got != "203.0.113.9" {
		t.Fatalf("invalid X-Real-IP: got %q", got)
	}
}

func TestLoginRateLimitBlocked_afterFailures(t *testing.T) {
	ResetLoginLimitersForTest()
	defer ResetLoginLimitersForTest()

	attacker := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	attacker.RemoteAddr = "198.51.100.1:1234"
	for i := 0; i < 5; i++ {
		RecordFailedLogin(attacker, "victim", false)
	}
	if blocked, ra := LoginRateLimitBlocked(attacker, "victim", false); !blocked || ra <= 0 {
		t.Fatal("same IP + login should be blocked after 5 failures")
	}

	// The real owner from another IP must not be locked out by someone else.
	owner := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	owner.RemoteAddr = "203.0.113.200:1234"
	if blocked, _ := LoginRateLimitBlocked(owner, "victim", false); blocked {
		t.Fatal("other IP must not be locked out by 5 failures")
	}
}

func TestLoginRateLimitBlocked_distributedGuessing(t *testing.T) {
	ResetLoginLimitersForTest()
	defer ResetLoginLimitersForTest()

	for i := 0; i < 30; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = "198.51.100." + itoa(i+1) + ":1234"
		RecordFailedLogin(req, "victim", false)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "198.51.100.99:1234"
	if blocked, _ := LoginRateLimitBlocked(req, "victim", false); !blocked {
		t.Fatal("30 failures across IPs should block the login")
	}
}

func TestLoginRateLimitBlocked_successDoesNotBlock(t *testing.T) {
	ResetLoginLimitersForTest()
	defer ResetLoginLimitersForTest()

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "203.0.113.77:1234"
	for i := 0; i < 20; i++ {
		blocked, _ := LoginRateLimitBlocked(req, "user", false)
		if blocked {
			t.Fatalf("successful login path should not be blocked on attempt %d", i+1)
		}
	}
}

func TestClearLoginRateLimit(t *testing.T) {
	ResetLoginLimitersForTest()
	defer ResetLoginLimitersForTest()

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "203.0.113.88:1234"
	for i := 0; i < 5; i++ {
		RecordFailedLogin(req, "blocked_user", false)
	}
	blocked, _ := LoginRateLimitBlocked(req, "blocked_user", false)
	if !blocked {
		t.Fatal("expected login to be blocked")
	}

	if !ClearLoginRateLimit("blocked_user") {
		t.Fatal("expected clear to remove login key")
	}
	blocked, _ = LoginRateLimitBlocked(req, "blocked_user", false)
	if blocked {
		t.Fatal("expected login to be unblocked after clear")
	}
}

func TestClearIPRateLimit(t *testing.T) {
	ResetLoginLimitersForTest()
	defer ResetLoginLimitersForTest()

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "203.0.113.99:1234"
	for i := 0; i < 10; i++ {
		RecordFailedLogin(req, "user"+strconv.Itoa(i), false)
	}
	blocked, _ := LoginRateLimitBlocked(req, "another", false)
	if !blocked {
		t.Fatal("expected IP to be blocked")
	}

	if !ClearIPRateLimit("203.0.113.99") {
		t.Fatal("expected clear to remove IP key")
	}
	blocked, _ = LoginRateLimitBlocked(req, "another", false)
	if blocked {
		t.Fatal("expected IP to be unblocked after clear")
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func TestTargetLimiter_countsDistinctTargets(t *testing.T) {
	l := newTargetLimiter(2, time.Hour)
	now := time.Now()
	for _, target := range []string{"guide:1", "guide:1", "guide:2", "guide:1"} {
		if ok, _ := l.allow("ip", target, now); !ok {
			t.Fatalf("%s must be allowed", target)
		}
	}
	if ok, retry := l.allow("ip", "guide:3", now); ok || retry <= 0 {
		t.Fatalf("third target: ok=%v retry=%d", ok, retry)
	}
	if ok, _ := l.allow("ip", "guide:2", now); !ok {
		t.Fatal("already opened contact must stay available")
	}
	if ok, _ := l.allow("other", "guide:3", now); !ok {
		t.Fatal("limit must be per IP")
	}
	if ok, _ := l.allow("ip", "guide:3", now.Add(61*time.Minute)); !ok {
		t.Fatal("limit must reset after the window")
	}
}

// Guests share an IP with signed-in users and must not use up their limit.
func TestOnlyWithCookie(t *testing.T) {
	h := OnlyWithCookie("refresh_token", AuthRateLimit(2, time.Minute, false))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	send := func(cookie string) int {
		req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := range 5 {
		if code := send(""); code != http.StatusOK {
			t.Fatalf("guest request %d: %d", i, code)
		}
	}
	for i, want := range []int{200, 200, 429} {
		if code := send("token"); code != want {
			t.Fatalf("request %d with cookie: %d, want %d", i, code, want)
		}
	}
	if code := send(""); code != http.StatusOK {
		t.Fatalf("guest blocked by others: %d", code)
	}
}
