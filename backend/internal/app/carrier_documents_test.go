package app_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type docsEnv struct {
	*scheduleEnv
	dir   string
	admin string
}

func newDocsEnv(t *testing.T) *docsEnv {
	base := t.TempDir()
	t.Setenv("MEDIA_STORAGE_PATH", base)
	e := &docsEnv{scheduleEnv: newScheduleEnv(t), dir: filepath.Join(base, "carrier-documents")}
	id, token := e.author(98, "Адмін", "Тест")
	e.exec(`UPDATE users SET roles = '{ROLE_ADMIN}' WHERE id = $1`, id)
	e.admin = token
	e.exec(`UPDATE carrier_profiles SET website_slug = 'docs-' || provider_id WHERE provider_id = $1`, e.provider)
	return e
}

func (e *docsEnv) put(docType string, data []byte, token string) smokeResp {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "мій паспорт.pdf")
	_, _ = fw.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/account/carrier/documents/"+docType, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.a.Router().ServeHTTP(rec, req)
	return smokeResp{code: rec.Code, body: rec.Body.Bytes(), hdr: rec.Header()}
}

func (e *docsEnv) del(docType string) smokeResp {
	e.t.Helper()
	return e.app(http.MethodDelete, "/api/v1/account/carrier/documents/"+docType, nil, e.token)
}

func (e *docsEnv) files() []string {
	e.t.Helper()
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		e.t.Fatal(err)
	}
	out := []string{}
	for _, f := range entries {
		out = append(out, f.Name())
	}
	return out
}

func (e *docsEnv) wantFiles(n int) {
	e.t.Helper()
	if got := e.files(); len(got) != n {
		e.t.Fatalf("files = %v, want %d", got, n)
	}
}

// badge перевіряє ознаку в усіх публічних відповідях і в кабінеті.
func (e *docsEnv) badge(ride int64, want bool) {
	e.t.Helper()
	flag := fmt.Sprintf(`"documents_complete":%v`, want)
	for _, path := range []string{
		fmt.Sprintf("/api/v1/transport/search?from_city_id=%d&to_city_id=%d&date=%s", e.lviv, e.budapest, e.date(1)),
		fmt.Sprintf("/api/v1/transport/rides?from_city_id=%d&to_city_id=%d", e.kyiv, e.at),
		fmt.Sprintf("/api/v1/transport/rides/%d", ride),
		"/api/v1/carriers?limit=100",
		fmt.Sprintf("/api/v1/carriers/docs-%d", e.provider),
	} {
		res := e.app(http.MethodGet, path, nil, "")
		e.want(res, 200, flag)
		for _, secret := range []string{"passport", "documents_status", "uploaded_at"} {
			if strings.Contains(string(res.body), secret) {
				e.t.Fatalf("%s leaks %s: %s", path, secret, res.body)
			}
		}
	}
	e.want(e.app(http.MethodGet, "/api/v1/account/carrier", nil, e.token), 200, flag)
	e.want(e.app(http.MethodGet, "/api/v1/account/carrier/documents", nil, e.token), 200, fmt.Sprintf(`"complete":%v`, want))
}

func testPDF(s string) []byte { return []byte("%PDF-1.4\n" + s) }

func TestCarrierDocumentsBadge(t *testing.T) {
	e := newDocsEnv(t)
	ride := e.create(e.control())
	e.badge(ride, false)

	for _, c := range []struct {
		status string
		docs   []string
	}{
		{"private", []string{"passport", "vehicle_registration"}},
		{"fop", []string{"fop_registration"}},
		{"company", []string{"company_registration", "transport_license"}},
	} {
		e.want(e.profile(obj{"display_name": "West Line", "carrier_type": c.status}), 200, "")
		for _, d := range c.docs {
			e.badge(ride, false)
			e.want(e.put(d, testPDF(d), e.token), 200, `"uploaded":true`)
		}
		e.badge(ride, true)
	}
	e.wantFiles(5)

	// Видалення обовʼязкового файлу знімає значок, повернення статусу — відновлює за збереженим комплектом.
	e.want(e.del("transport_license"), 200, `"complete":false`)
	e.wantFiles(4)
	e.badge(ride, false)
	e.want(e.del("transport_license"), 404, "")
	e.want(e.profile(obj{"display_name": "West Line", "carrier_type": "fop"}), 200, "")
	e.badge(ride, true)
	// Заміна лишає один файл і значок.
	before := e.files()
	e.want(e.put("fop_registration", testPDF("new"), e.token), 200, `"complete":true`)
	e.wantFiles(4)
	if strings.Join(before, " ") == strings.Join(e.files(), " ") {
		t.Fatal("file was not replaced")
	}
	// Документ іншого статусу можна видалити, але не завантажити.
	e.want(e.put("passport", testPDF("x"), e.token), 400, "DOCUMENT_NOT_REQUIRED")
	e.want(e.del("passport"), 200, `"complete":true`)
	e.wantFiles(3)
}

func TestCarrierDocumentsAccess(t *testing.T) {
	e := newDocsEnv(t)
	content := testPDF("секрет")
	res := e.put("passport", content, e.token)
	e.want(res, 200, `"type":"passport"`)
	if strings.Contains(string(res.body), `"id"`) || strings.Contains(string(res.body), ".pdf") {
		t.Fatalf("owner response exposes the file: %s", res.body)
	}
	info, err := os.Stat(e.dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode = %v, %v", info.Mode(), err)
	}
	key := e.files()[0]
	if info, _ = os.Stat(filepath.Join(e.dir, key)); info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %v", info.Mode())
	}
	// Копії у відкритому сховищі немає.
	if pub, _ := os.ReadDir(filepath.Join(e.dir, "..", "public")); len(pub) != 0 {
		t.Fatalf("public copy: %v", pub)
	}
	for _, p := range []string{key, "..%2fcarrier-documents%2f" + key, "../carrier-documents/" + key} {
		if got := e.app(http.MethodGet, "/api/v1/media/public/"+p, nil, ""); got.code == 200 {
			t.Fatalf("public media serves %s", p)
		}
	}

	id := e.id(`SELECT id FROM carrier_documents WHERE provider_id = $1`, e.provider)
	file := fmt.Sprintf("/api/v1/admin/carriers/documents/%d/file", id)
	list := fmt.Sprintf("/api/v1/admin/carriers/%d/documents", e.provider)
	_, passenger := e.author(2, "Пасажир", "Тест")
	for _, path := range []string{file, list} {
		e.want(e.app(http.MethodGet, path, nil, ""), 401, "")
		for _, token := range []string{e.token, passenger, e.mod} {
			e.want(e.app(http.MethodGet, path, nil, token), 403, "")
			if got := e.app(http.MethodGet, path+"?access_token="+token, nil, ""); got.code != 403 {
				t.Fatalf("direct link: %d", got.code)
			}
		}
	}
	e.want(e.app(http.MethodGet, list, nil, e.admin), 200, fmt.Sprintf(`"id":%d`, id))
	got := e.app(http.MethodGet, file, nil, e.admin)
	if got.code != 200 || !bytes.Equal(got.body, content) || got.hdr.Get("Cache-Control") != "private, no-store" ||
		got.hdr.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(got.hdr.Get("Content-Disposition"), "attachment") {
		t.Fatalf("admin file: %d %v", got.code, got.hdr)
	}
	if n := e.id(`SELECT COUNT(*) FROM audit_logs WHERE action = 'CARRIER_DOCUMENT_VIEW' AND entity_id = $1`, e.provider); n != 1 {
		t.Fatalf("view audit = %d", n)
	}

	// Без профілю перевізника й без входу завантажити не можна.
	e.want(e.put("passport", content, ""), 401, "")
	e.want(e.put("passport", content, passenger), 403, "CARRIER_PROFILE_REQUIRED")
	e.want(e.app(http.MethodDelete, "/api/v1/account/carrier/documents/passport", nil, passenger), 403, "")

	// Права читаються з БД: колишній адміністратор файл не відкриє.
	e.exec(`UPDATE users SET roles = '{ROLE_TOURIST}' WHERE email LIKE 'rv98_' || $1 || '@%'`, fmt.Sprint(e.provider))
	e.want(e.app(http.MethodGet, file, nil, e.admin), 403, "")
}

func TestCarrierDocumentsValidation(t *testing.T) {
	e := newDocsEnv(t)
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	e.want(e.put("passport", img.Bytes(), e.token), 200, `"mime_type":"image/png"`)

	e.want(e.put("passport", []byte("<html><script>1</script>"), e.token), 400, "DOCUMENT_INVALID")
	e.want(e.put("passport", nil, e.token), 400, "DOCUMENT_INVALID")
	e.want(e.put("passport", []byte{0xFF, 0xD8, 0xFF, 1, 2, 3}, e.token), 400, "прочитати")
	e.want(e.put("passport", testPDF(strings.Repeat("x", 10<<20)), e.token), 400, "DOCUMENT_TOO_LARGE")
	e.want(e.put("passport", testPDF(strings.Repeat("x", 12<<20)), e.token), 400, "DOCUMENT_TOO_LARGE")
	e.want(e.put("other", testPDF(""), e.token), 404, "")
	e.wantFiles(1)
	e.one("image/png", `SELECT mime_type FROM carrier_documents WHERE provider_id = $1`, e.provider)
}

func TestCarrierDocumentsRemovedWithUser(t *testing.T) {
	e := newDocsEnv(t)
	e.want(e.put("passport", testPDF("1"), e.token), 200, "")
	// Обірване завантаження: файл є, запису немає, строк вийшов.
	if err := os.WriteFile(filepath.Join(e.dir, "orphan.pdf"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.exec(`INSERT INTO carrier_document_deletions (storage_key, not_before) VALUES ('orphan.pdf', NOW() - INTERVAL '1 minute')`)
	uid := e.id(`SELECT user_id FROM providers WHERE id = $1`, e.provider)
	e.want(e.app(http.MethodDelete, fmt.Sprintf("/api/v1/admin/users/%d", uid), nil, e.admin), 200, "")
	e.wantFiles(0)
	if n := e.id(`SELECT COUNT(*) FROM carrier_documents WHERE provider_id = $1`, e.provider); n != 0 {
		t.Fatalf("documents left: %d", n)
	}
}
