package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAuditJSONValue(t *testing.T) {
	cases := map[string]any{
		"":                  nil,
		"ivan.petrenko":     `"ivan.petrenko"`,
		"Олена Коваль":      `"Олена Коваль"`,
		"resolved":          `"resolved"`,
		`{"plan_id":3}`:     `{"plan_id":3}`,
		`{"title":"Стара"}`: `{"title":"Стара"}`,
		"true":              `true`,
		`["a","b"]`:         `["a","b"]`,
		`he said "hi"`:      `"he said \"hi\""`,
		"<b>&</b>":          `"\u003cb\u003e\u0026\u003c/b\u003e"`,
	}
	for in, want := range cases {
		got := auditJSONValue(in)
		if in == "" {
			if got != nil {
				t.Fatalf("empty input: got %#v, want nil (SQL NULL)", got)
			}
			continue
		}
		s, ok := got.(string)
		if !ok {
			t.Fatalf("input %q: got type %T", in, got)
		}
		if !json.Valid([]byte(s)) {
			t.Fatalf("input %q: result %q is not valid JSON", in, s)
		}
		if s != want {
			t.Fatalf("input %q: got %s, want %s", in, s, want)
		}
	}
}

// auditCase описывает одну запись аудита, как её формирует конкретный админский обработчик.
type auditCase struct {
	name       string // действие, как в handlers
	entityType string
	entityID   *int64
	oldVal     string
	newVal     string
	wantOld    any // nil означает SQL NULL
	wantNew    any
}

func i64(v int64) *int64 { return &v }

// Все действия, которые передают в Audit.Log простые строки (логины, роли, статусы, имена),
// а также уже сериализованный JSON. Регрессионный набор для бага с JSONB.
var auditActionCases = []auditCase{
	{"USER_DELETE", "user", i64(42), "ivan.petrenko", "", "ivan.petrenko", nil},
	{"USER_LOGIN_UPDATE", "user", i64(42), "старий_логін", "новий_логін", "старий_логін", "новий_логін"},
	{"USER_ROLE_ADD", "user", i64(42), "Олена Коваль", "guide", "Олена Коваль", "guide"},
	{"USER_ROLE_REMOVE", "user", i64(42), "Олена Коваль", "guide", "Олена Коваль", "guide"},
	{"PROFILE_SLUG_UPDATE", "guide", i64(7), "stara-ploshcha", "nova-ploshcha", "stara-ploshcha", "nova-ploshcha"},
	{"SITE_SETTING_CHANGE", "site_settings", nil, "moderation_enabled", "true", "moderation_enabled", true},
	{"SITE_SETTING_CHANGE", "site_settings", nil, "body_font", "serif", "body_font", "serif"},
	{"SITE_CONTENT_UPDATE", "site_settings", nil, "home_content", "updated", "home_content", "updated"},
	{"COMPLAINT_ADMIN_UPDATE", "complaint", i64(5), "", "resolved", nil, "resolved"},
	{"COMPLAINT_MOD_UPDATE", "complaint", i64(6), "", "rejected", nil, "rejected"},
	{"OFFERING_ADMIN_UPDATE", "offering", i64(8), "", "active", nil, "active"},
	{"OFFERING_MOD_UPDATE", "offering", i64(9), "", "hidden", nil, "hidden"},
	{"PROVIDER_ADMIN_UPDATE", "provider", i64(3), "", "approved", nil, "approved"},
	{"PROVIDER_MOD_UPDATE", "provider", i64(4), "", "pending", nil, "pending"},
	{"CARRIER_ADMIN_UPDATE", "carrier", i64(11), "Перевізник Тест", "blocked", "Перевізник Тест", "blocked"},
	{"CARRIER_BYPASS", "carrier", i64(11), "Перевізник Тест", "", "Перевізник Тест", nil},
	{"TRANSPORT_ADMIN_UPDATE", "transport_listing", i64(12), "", "approved", nil, "approved"},
	{"GUIDE_ADMIN_APPROVE", "guide", i64(13), "pending", "active", "pending", "active"},
	{"GUIDE_AVATAR_UPDATE", "guide", i64(13), "", "/uploads/avatar.webp", nil, "/uploads/avatar.webp"},
	{"GUIDE_IMPERSONATE", "guide", i64(13), "", "Гід Тест", nil, "Гід Тест"},
	{"GUIDE_DELETE", "guide", i64(13), "Гід Тест", "", "Гід Тест", nil},
	{"GUIDE_BYPASS_ACTIVATION", "guide", i64(13), "", `{"plan_id":3}`, nil, map[string]any{"plan_id": 3}},
	{"LOGIN_RATE_LIMIT_CLEAR", "auth", nil, "user@example.com", "", "user@example.com", nil},
	{"ARTICLE_UPDATE", "article", i64(20), `{"title":"Стара"}`, `{"title":"Нова"}`, map[string]any{"title": "Стара"}, map[string]any{"title": "Нова"}},
	{"ARTICLE_DELETE", "article", i64(20), `{"id":20}`, "", map[string]any{"id": 20}, nil},
	{"PLACE_PAGE_UPDATE", "place_page", i64(30), `{"slug":"a"}`, `{"slug":"b"}`, map[string]any{"slug": "a"}, map[string]any{"slug": "b"}},
	{"PLACE_PAGE_DELETE", "place_page", i64(30), `{"slug":"b"}`, "", map[string]any{"slug": "b"}, nil},
	{"AUDIT_EMPTY_VALUES", "test", nil, "", "", nil, nil},
}

// TestAuditLogEveryAdminAction записывает каждое действие в отдельную временную БД
// (копию схемы, не рабочую) и проверяет, что строка появилась и JSONB-значения валидны.
// Нужен TEST_DATABASE_URL с правами CREATE DATABASE, например на локальный postgres.
func TestAuditLogEveryAdminAction(t *testing.T) {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("TEST_DATABASE_URL не задан, пропускаем тест аудита на БД")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	adminPool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer adminPool.Close()

	dbName := fmt.Sprintf("audit_test_%d", time.Now().UnixNano())
	if _, err := adminPool.Exec(ctx, fmt.Sprintf(`CREATE DATABASE "%s"`, dbName)); err != nil {
		t.Fatalf("create temp database: %v", err)
	}
	defer func() {
		_, _ = adminPool.Exec(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS "%s" WITH (FORCE)`, dbName))
	}()

	cfg := adminPool.Config()
	cfg.ConnConfig.Database = dbName
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect temp database: %v", err)
	}
	defer pool.Close()

	// Схема audit_logs берётся из миграции 000013 (секция Up). users — минимальная заглушка для FK.
	ddl := auditMigrationUp(t)
	if _, err := pool.Exec(ctx, `CREATE TABLE users (id BIGSERIAL PRIMARY KEY); INSERT INTO users DEFAULT VALUES;`); err != nil {
		t.Fatalf("create users stub: %v", err)
	}
	if _, err := pool.Exec(ctx, ddl); err != nil {
		t.Fatalf("apply audit migration: %v", err)
	}

	repo := &AuditRepo{db: &DB{Pool: pool}}
	actor := int64(1)

	for _, tc := range auditActionCases {
		var before int64
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if err := repo.Log(ctx, &actor, tc.name, tc.entityType, tc.entityID, tc.oldVal, tc.newVal, "127.0.0.1", "test"); err != nil {
			t.Errorf("%s: Log returned error: %v", tc.name, err)
			continue
		}
		var after int64
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if after != before+1 {
			t.Errorf("%s: row count %d → %d, want +1", tc.name, before, after)
			continue
		}

		var action string
		var oldText, newText *string
		err := pool.QueryRow(ctx, `SELECT action, old_value::text, new_value::text FROM audit_logs ORDER BY id DESC LIMIT 1`).
			Scan(&action, &oldText, &newText)
		if err != nil {
			t.Fatalf("%s: read back: %v", tc.name, err)
		}
		if action != tc.name {
			t.Errorf("%s: stored action %q", tc.name, action)
		}
		assertAuditJSON(t, tc.name+" old_value", oldText, tc.wantOld)
		assertAuditJSON(t, tc.name+" new_value", newText, tc.wantNew)
	}
}

// TestAuditLogReturnsInsertError проверяет, что ошибка вставки не теряется:
// Log возвращает её (и пишет в slog), а не молча возвращает nil.
func TestAuditLogReturnsInsertError(t *testing.T) {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	adminPool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer adminPool.Close()
	dbName := fmt.Sprintf("audit_test_err_%d", time.Now().UnixNano())
	if _, err := adminPool.Exec(ctx, fmt.Sprintf(`CREATE DATABASE "%s"`, dbName)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = adminPool.Exec(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS "%s" WITH (FORCE)`, dbName))
	}()
	cfg := adminPool.Config()
	cfg.ConnConfig.Database = dbName
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `CREATE TABLE users (id BIGSERIAL PRIMARY KEY);`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, auditMigrationUp(t)); err != nil {
		t.Fatal(err)
	}

	repo := &AuditRepo{db: &DB{Pool: pool}}
	tooLong := strings.Repeat("A", 101) // action VARCHAR(100)
	if err := repo.Log(ctx, nil, tooLong, "test", nil, "", "", "", ""); err == nil {
		t.Fatal("Log must return the insert error, got nil")
	}
}

func assertAuditJSON(t *testing.T, label string, stored *string, want any) {
	t.Helper()
	if want == nil {
		if stored != nil {
			t.Errorf("%s: got %s, want SQL NULL", label, *stored)
		}
		return
	}
	if stored == nil {
		t.Errorf("%s: got SQL NULL, want %#v", label, want)
		return
	}
	var got any
	if err := json.Unmarshal([]byte(*stored), &got); err != nil {
		t.Errorf("%s: stored value %q is not valid JSON: %v", label, *stored, err)
		return
	}
	// Нормализуем ожидаемое значение тем же путём JSON.
	wantRaw, _ := json.Marshal(want)
	var wantNorm any
	_ = json.Unmarshal(wantRaw, &wantNorm)
	if !reflect.DeepEqual(got, wantNorm) {
		t.Errorf("%s: got %#v, want %#v", label, got, wantNorm)
	}
}

// auditMigrationUp возвращает секцию Up миграции 000013_audit.sql без goose-маркеров.
func auditMigrationUp(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../migrations/000013_audit.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, _, found := strings.Cut(string(raw), "-- +goose Down")
	if !found {
		t.Fatal("migration has no goose Down marker")
	}
	_, upSQL, _ := strings.Cut(up, "-- +goose Up")
	return upSQL
}
