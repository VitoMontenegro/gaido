package app_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGuideDocumentsArePrivate(t *testing.T) {
	base := t.TempDir()
	t.Setenv("MEDIA_STORAGE_PATH", base)
	cfg := testConfig()
	a := newTestAppWithConfig(t, cfg)
	ctx := context.Background()
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	login := uniqueLogin("gdoc")
	token, _ := registerUser(t, a, login, true)
	adminLogin := uniqueLogin("gdocadm")
	admin, _ := registerUser(t, a, adminLogin, false)
	emails := []string{login + "@test.local", adminLogin + "@test.local"}
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM audit_logs WHERE actor_id IN (SELECT id FROM users WHERE email = ANY($1))`, emails)
		_, _ = db.Exec(ctx, `DELETE FROM users WHERE email = ANY($1)`, emails)
	})
	if _, err := db.Exec(ctx, `UPDATE users SET roles = '{ROLE_ADMIN}' WHERE email = $1`, emails[1]); err != nil {
		t.Fatal(err)
	}

	upload := func(docType string, data []byte) {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("type", docType)
		// Браузер може назвати будь-який тип — у БД має потрапити справжній.
		fw, _ := mw.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="file"; filename="license.pdf"`},
			"Content-Type":        {"text/html"},
		})
		_, _ = fw.Write(data)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/account/guide/documents", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		a.Router().ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("upload: %d %s", rec.Code, rec.Body)
		}
	}
	// stored перевіряє, що лишився рівно один документ, і повертає його id та ключ.
	stored := func() (id int64, key string) {
		t.Helper()
		var n int
		var mime string
		if err := db.QueryRow(ctx, `
			SELECT COUNT(*) OVER (), d.id, d.storage_key, d.mime_type FROM guide_documents d
			JOIN guide_profiles g ON g.id = d.guide_id JOIN users u ON u.id = g.user_id
			WHERE u.email = $1`, emails[0]).Scan(&n, &id, &key, &mime); err != nil {
			t.Fatal(err)
		}
		if n != 1 || mime != "application/pdf" {
			t.Fatalf("documents = %d, mime = %q", n, mime)
		}
		if pub, err := os.ReadDir(filepath.Join(base, "public")); err != nil || len(pub) != 0 {
			t.Fatalf("public: %v, %v", pub, err)
		}
		priv, err := os.ReadDir(filepath.Join(base, "private"))
		if err != nil || len(priv) != 1 || priv[0].Name() != key {
			t.Fatalf("private: %v, %v; want only %s", priv, err, key)
		}
		return id, key
	}

	upload("GUIDE_LICENSE", testPDF("one"))
	_, first := stored()
	upload("GUIDE_LICENSE", testPDF("two"))
	if _, second := stored(); second == first {
		t.Fatal("document was not replaced")
	}
	upload("ENTERTAINER_LICENSE", testPDF("three"))
	id, key := stored()

	// У старих записах може лежати довільний тип: перегляд визначає його за вмістом.
	if _, err := db.Exec(ctx, `UPDATE guide_documents SET mime_type = 'text/html' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/admin/guides/documents/%d", id)
	got := smokeRequest(t, a, http.MethodGet, path, nil, admin, nil)
	if got.code != 200 || !bytes.Equal(got.body, testPDF("three")) || got.hdr.Get("Content-Type") != "application/pdf" ||
		got.hdr.Get("Cache-Control") != "private, no-store" || got.hdr.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("admin view: %d %v %s", got.code, got.hdr, got.body)
	}
	if res := smokeRequest(t, a, http.MethodGet, path, nil, token, nil); res.code != 403 {
		t.Fatalf("guide opened the admin view: %d", res.code)
	}
	if res := smokeRequest(t, a, http.MethodGet, "/api/v1/media/public/"+key, nil, "", nil); res.code != 404 {
		t.Fatalf("public media: %d", res.code)
	}
}
