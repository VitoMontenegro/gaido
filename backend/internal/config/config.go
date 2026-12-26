package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv                string
	HTTPAddr              string
	CORSOrigins           []string
	PublicBaseURL         string
	DatabaseURL           string
	RedisURL              string
	RedisSessionURL       string
	RedisSignalURL        string
	JWTAccessSecret       string
	JWTRefreshSecret      string
	JWTAccessTTL          time.Duration
	JWTRefreshTTL         time.Duration
	PaymentStubEnabled    bool
	MediaStoragePath      string
	MediaMaxUploadBytes   int64
	SeedDemoData          bool
	TrustProxy            bool
	StaticDir             string
	StaticRoot            string
	StaticHostMap         map[string]string
	DeployEnabled         bool
	DeployScript          string
	DeployLog             string
	DeployAPILog          string
	DeployAppSlug         string
	GitBranch             string
	TelegramEnabled       bool
	TelegramBotToken      string
	TelegramBotUsername   string
	TelegramGroupChatID   int64
	TelegramWebhookSecret string
	GeocodeUserAgent      string
	CookieDomain          string
	NewsEnabled           bool
	NewsInterval          time.Duration
	NewsMaxPerCycle       int
	NewsMaxPerDay         int
	NewsFeedURLs          []string
	OpenAIAPIKey          string
	OpenAIModel           string
	AIAPIKey              string
	AIBaseURL             string
	AIModel               string
	OAuthGoogleEnabled    bool
	OAuthFacebookEnabled  bool
	GoogleOAuthClientID   string
	GoogleOAuthSecret     string
	FacebookAppID         string
	FacebookAppSecret     string
	OAuthRedirectBase     string
	TurnstileSecretKey    string
	TurnstileVerifyURL    string // лише для тестів; порожньо = адреса Cloudflare
	// SiteIndexable is true unless SITE_INDEXABLE is explicitly false.
	// Zero value is false — tests that expect indexing must set it true; Load() defaults true.
	SiteIndexable bool
}

func Load() Config {
	return Config{
		// Fail closed: an unset APP_ENV means production, so a missing line in
		// .env never turns on dev secrets, payment stubs or dev_token responses.
		AppEnv:                getEnv("APP_ENV", "production"),
		HTTPAddr:              getEnv("HTTP_ADDR", ":8081"),
		CORSOrigins:           splitCSV(getEnv("CORS_ORIGINS", "http://localhost:5173")),
		PublicBaseURL:         getEnv("PUBLIC_BASE_URL", "http://localhost:5173"),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://tourister:tourister@localhost:5433/tourister?sslmode=disable"),
		RedisURL:              getEnv("REDIS_URL", "redis://localhost:6380/0"),
		RedisSessionURL:       getEnv("REDIS_SESSION_URL", "redis://localhost:6380/1"),
		RedisSignalURL:        getEnv("REDIS_SIGNAL_URL", "redis://localhost:6380/2"),
		JWTAccessSecret:       getEnv("JWT_ACCESS_SECRET", "dev-access-secret-min-32-characters!!"),
		JWTRefreshSecret:      getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret-min-32-characters!"),
		JWTAccessTTL:          parseDuration(getEnv("JWT_ACCESS_TTL", "15m"), 15*time.Minute),
		JWTRefreshTTL:         parseDuration(getEnv("JWT_REFRESH_TTL", "720h"), 720*time.Hour),
		PaymentStubEnabled:    getEnv("PAYMENT_STUB_ENABLED", "false") == "true",
		MediaStoragePath:      getEnv("MEDIA_STORAGE_PATH", "./storage"),
		MediaMaxUploadBytes:   int64(getEnvInt("MEDIA_MAX_UPLOAD_MB", 10)) * 1024 * 1024,
		SeedDemoData:          seedDemoDataEnabled(getEnv("APP_ENV", "production"), getEnv("SEED_DEMO_DATA", "")),
		TrustProxy:            getEnv("TRUST_PROXY", "false") == "true",
		StaticDir:             getEnv("STATIC_DIR", "../apps/portal/dist"),
		StaticRoot:            getEnv("STATIC_ROOT", ""),
		StaticHostMap:         parseHostMap(getEnv("STATIC_HOST_MAP", "")),
		DeployEnabled:         getEnv("DEPLOY_ENABLED", "false") == "true",
		DeployScript:          getEnv("DEPLOY_SCRIPT", ""),
		DeployLog:             getEnv("DEPLOY_LOG", ""),
		DeployAPILog:          getEnv("API_LOG", ""),
		DeployAppSlug:         getEnv("DEPLOY_APP_SLUG", "web-prod-2026"),
		GitBranch:             getEnv("GIT_BRANCH", "main"),
		TelegramEnabled:       getEnv("TELEGRAM_ENABLED", "false") == "true",
		TelegramBotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramBotUsername:   getEnv("TELEGRAM_BOT_USERNAME", ""),
		TelegramGroupChatID:   int64(getEnvInt("TELEGRAM_GROUP_CHAT_ID", 0)),
		TelegramWebhookSecret: getEnv("TELEGRAM_WEBHOOK_SECRET", ""),
		GeocodeUserAgent:      getEnv("GEOCODE_USER_AGENT", "Gaido (+https://gaido-ua.com)"),
		CookieDomain:          getEnv("COOKIE_DOMAIN", ""),
		NewsEnabled:           getEnv("NEWS_ENABLED", "false") == "true",
		NewsInterval:          parseDuration(getEnv("NEWS_INTERVAL", "30m"), 30*time.Minute),
		NewsMaxPerCycle:       getEnvInt("NEWS_MAX_PER_CYCLE", 3),
		NewsMaxPerDay:         getEnvInt("NEWS_MAX_PER_DAY", 3),
		NewsFeedURLs:          splitCSVTrim(getEnv("NEWS_FEED_URLS", "")),
		OpenAIAPIKey:          getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:           getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		AIAPIKey:              getEnv("AI_API_KEY", getEnv("OPENAI_API_KEY", "")),
		AIBaseURL:             getEnv("AI_BASE_URL", "https://api.openai.com/v1"),
		AIModel:               getEnv("AI_MODEL", getEnv("OPENAI_MODEL", "gpt-4o-mini")),
		OAuthGoogleEnabled:    getEnv("OAUTH_GOOGLE_ENABLED", "false") == "true",
		OAuthFacebookEnabled:  getEnv("OAUTH_FACEBOOK_ENABLED", "false") == "true",
		GoogleOAuthClientID:   getEnv("GOOGLE_OAUTH_CLIENT_ID", ""),
		GoogleOAuthSecret:     getEnv("GOOGLE_OAUTH_CLIENT_SECRET", ""),
		FacebookAppID:         getEnv("FACEBOOK_APP_ID", ""),
		FacebookAppSecret:     getEnv("FACEBOOK_APP_SECRET", ""),
		OAuthRedirectBase:     getEnv("OAUTH_REDIRECT_BASE", ""),
		TurnstileSecretKey:    getEnv("TURNSTILE_SECRET_KEY", ""),
		SiteIndexable:         envBoolDefaultTrue("SITE_INDEXABLE"),
	}
}

// envBoolDefaultTrue is true unless the env var is an explicit false (false/0/no/off).
func envBoolDefaultTrue(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "false", "0", "no", "off":
		return false
	default:
		return true
	}
}

// IsDevelopment reports a local/test environment. Anything else is treated
// as production by security-sensitive code (dev tokens, cookies, stubs).
func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development" || c.AppEnv == "test"
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func parseDuration(s string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return d
}

func splitCSVTrim(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitCSV(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			part := s[start:i]
			if part != "" {
				out = append(out, part)
			}
			start = i + 1
		}
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

func seedDemoDataEnabled(appEnv, explicit string) bool {
	if appEnv == "production" {
		return false
	}
	return explicit == "true"
}

func parseHostMap(raw string) map[string]string {
	defaults := map[string]string{
		"gaido-ua.com":         "portal",
		"www.gaido-ua.com":     "portal",
		"staging.gaido-ua.com": "portal",
		"svit.gaido-ua.com":    "svit",
		"servis.gaido-ua.com":  "servis",
		"vezu.gaido-ua.com":    "vezu",
		"localhost":            "portal",
		"127.0.0.1":            "portal",
	}
	if raw == "" {
		return defaults
	}
	out := make(map[string]string, len(defaults)+4)
	for k, v := range defaults {
		out[k] = v
	}
	for _, pair := range splitCSV(raw) {
		host, sub, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		host = strings.ToLower(strings.TrimSpace(host))
		sub = strings.TrimSpace(sub)
		if host != "" && sub != "" {
			out[host] = sub
		}
	}
	return out
}
