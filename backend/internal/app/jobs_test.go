package app_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/expiry"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
)

type jobItem struct {
	ID              int64             `json:"id"`
	Slug            string            `json:"slug"`
	Title           string            `json:"title"`
	Company         string            `json:"company"`
	Category        map[string]string `json:"category"`
	CitySlug        string            `json:"city_slug"`
	WorkFormat      string            `json:"work_format"`
	Status          string            `json:"status"`
	PublishedAt     time.Time         `json:"published_at"`
	ExpiresAt       time.Time         `json:"expires_at"`
	ContactChannels []string          `json:"contact_channels"`
	ContactText     string            `json:"contact_text"`
	IsVisible       bool              `json:"is_visible"`
}

type jobList struct {
	Items []jobItem `json:"items"`
	Total int       `json:"total"`
}

const ownJobsPath = "/api/v1/account/provider/jobs"

// addJob створює вакансію напряму в БД; expires — інтервал від поточного моменту.
func (e *bizEnv) addJob(providerID int64, title, category string, city int64, status, expires string) int64 {
	e.t.Helper()
	return e.id(`INSERT INTO jobs (provider_id, title, company, category_id, city_id, status, contact_text, contact_url, expires_at)
		VALUES ($1, $2, $3, (SELECT id FROM service_categories WHERE slug = $4), $5, $6, 'hr@secret.example', 'javascript:alert(1)', NOW() + $7::text::interval)
		RETURNING id`, providerID, title, e.tag, category, city, status, expires)
}

func (e *bizEnv) jobTitles(query string) string {
	e.t.Helper()
	res := smokeRequest(e.t, e.a, http.MethodGet, "/api/v1/jobs?"+query, nil, "", nil)
	if res.code != http.StatusOK {
		e.t.Fatalf("jobs %s: %d %s", query, res.code, res.body)
	}
	l := decodeJSON[jobList](e.t, res.body)
	var out []string
	for _, j := range l.Items {
		out = append(out, j.Title)
	}
	return fmt.Sprintf("%s/%d", strings.Join(out, ","), l.Total)
}

func (e *bizEnv) reveal(id int64, token string) smokeResp {
	e.t.Helper()
	return smokeRequest(e.t, e.a, http.MethodPost, "/api/v1/contacts/reveal", map[string]any{"type": "job", "id": id}, token, nil)
}

func jobBody(e *bizEnv, change map[string]any) map[string]any {
	body := map[string]any{
		"title": "Перукар", "category": "beauty", "city_id": e.cityA, "work_format": "office", "description": "Шукаємо перукаря",
		"requirements": "Досвід", "conditions": "Офіційне оформлення", "schedule_text": "Пн–Пт", "language": "Українська",
		"contact_text": "hr@secret.example",
	}
	for k, v := range change {
		body[k] = v
	}
	return body
}

func TestJobs_publicList(t *testing.T) {
	e := newBizEnv(t, nil)
	a, _ := e.add(bizSpec{"a", "verified", "beauty", e.cityA, false})
	b, bOffering := e.add(bizSpec{"b", "moderation", "health", e.cityB, false})
	a1 := e.addJob(a, "a1", "beauty", e.cityA, "published", "10 days")
	e.addJob(a, "a2", "health", e.cityB, "published", "10 days")
	b1 := e.addJob(b, "b1", "health", e.cityB, "published", "10 days")
	overdue := e.addJob(a, "overdue", "beauty", e.cityA, "published", "-1 minute")
	closed := e.addJob(a, "closed", "beauty", e.cityA, "closed", "10 days")
	e.addJob(a, "archived", "beauty", e.cityA, "archived", "-1 day")
	e.exec(`UPDATE jobs SET published_at = NOW() + id * INTERVAL '1 millisecond' WHERE company = $1`, e.tag)

	region := fmt.Sprintf("region_id=%d", e.region)
	for query, want := range map[string]string{
		region:                             "b1,a2,a1/3",
		region + "&limit=2":                "b1,a2/3",
		region + "&limit=2&offset=2":       "a1/3",
		region + "&offset=9":               "/3",
		region + "&category=health":        "b1,a2/2",
		region + "&category=nope":          "/0",
		"city=" + e.slugB:                  "b1,a2/2",
		fmt.Sprintf("city_id=%d", e.cityA): "a1/1",
		"city=nope":                        "/0",
		fmt.Sprintf("provider=%d", a):      "a2,a1/2",
		"provider=abc":                     "/0",
		fmt.Sprintf("provider=%d&category=health&city=%s", a, e.slugB): "a2/1",
	} {
		if got := e.jobTitles(query); got != want {
			t.Errorf("%s: got %q, want %q", query, got, want)
		}
	}
	// Лічильник і фільтр каталогу теж ураховують термін.
	if it := e.list("jobs=1&city=" + e.slugA).Items; len(it) != 1 || it[0].JobsCount != 2 {
		t.Errorf("catalog jobs: %+v", it)
	}

	get := func(id int64) smokeResp {
		return smokeRequest(t, e.a, http.MethodGet, fmt.Sprintf("/api/v1/jobs/%d", id), nil, "", nil)
	}
	res := get(a1)
	j := decodeJSON[jobItem](t, res.body)
	if res.code != 200 || j.Slug != "a1" || j.Category["slug"] != "beauty" || !slices.Equal(j.ContactChannels, []string{"email"}) {
		t.Fatalf("job: %d %s", res.code, res.body)
	}
	for _, body := range []string{string(res.body), string(smokeRequest(t, e.a, http.MethodGet, "/api/v1/jobs?"+region, nil, "", nil).body)} {
		for _, secret := range []string{"secret.example", "javascript", "+4930111222", "secretnick", "contact_text", "contact_url"} {
			if strings.Contains(body, secret) {
				t.Fatalf("contacts leaked (%s): %s", secret, body)
			}
		}
	}
	for _, id := range []int64{overdue, closed, 1 << 50} {
		if c, rc := get(id).code, e.reveal(id, "").code; c != 404 || rc != 404 {
			t.Errorf("hidden job %d: get %d, reveal %d", id, c, rc)
		}
	}

	// Вакансія зникає разом із бізнесом.
	hide := func(name, off, on string, id int64) {
		e.exec(off, id)
		if c, rc := get(b1).code, e.reveal(b1, "").code; c != 404 || rc != 404 || e.jobTitles(fmt.Sprintf("provider=%d", b)) != "/0" {
			t.Errorf("%s: get %d, reveal %d", name, c, rc)
		}
		e.exec(on, id)
	}
	hide("blocked", `UPDATE providers SET status='blocked' WHERE id=$1`, `UPDATE providers SET status='moderation' WHERE id=$1`, b)
	hide("offering", `UPDATE service_offerings SET status='rejected' WHERE id=$1`, `UPDATE service_offerings SET status='published' WHERE id=$1`, bOffering)
	hide("deleted", `UPDATE users SET deleted_at=NOW() WHERE id=(SELECT user_id FROM providers WHERE id=$1)`,
		`UPDATE users SET deleted_at=NULL WHERE id=(SELECT user_id FROM providers WHERE id=$1)`, b)
	if get(b1).code != 200 {
		t.Error("job must be visible again")
	}
}

func TestJobs_reveal(t *testing.T) {
	e := newBizEnv(t, nil)
	p, _ := e.add(bizSpec{"a", "verified", "beauty", e.cityA, false})
	id := e.addJob(p, "job", "beauty", e.cityA, "published", "10 days")
	contacts := func() map[string]string {
		res := e.reveal(id, "")
		if res.code != 200 {
			t.Fatalf("reveal: %d %s", res.code, res.body)
		}
		return decodeJSON[map[string]string](t, res.body)
	}
	// javascript: у старому записі не віддається.
	if c := contacts(); len(c) != 1 || c["email"] != "hr@secret.example" {
		t.Errorf("own contacts: %v", c)
	}
	e.exec(`UPDATE jobs SET contact_text='', contact_url='https://t.me/hr' WHERE id=$1`, id)
	if c := contacts(); len(c) != 1 || c["telegram"] != "https://t.me/hr" {
		t.Errorf("link: %v", c)
	}
	// Без власних контактів — контакти бізнесу, теж лише http(s).
	e.exec(`UPDATE jobs SET contact_url='' WHERE id=$1`, id)
	e.exec(`UPDATE providers SET website='javascript:alert(1)', facebook='data:text/html,x' WHERE id=$1`, p)
	if c := contacts(); len(c) != 2 || c["phone"] != "+4930111222" || c["telegram"] != "@secretnick" {
		t.Errorf("business contacts: %v", c)
	}
}

func TestJobs_cabinet(t *testing.T) {
	e := newBizEnv(t, nil)
	token, _ := registerUser(t, e.a, e.tag+"u", false)
	call := func(token, method, path string, body any) smokeResp {
		return smokeRequest(t, e.a, method, ownJobsPath+path, body, token, nil)
	}
	if res := call("", http.MethodPost, "", jobBody(e, nil)); res.code != 401 {
		t.Fatalf("guest: %d", res.code)
	}
	if res := call(token, http.MethodPost, "", jobBody(e, nil)); res.code != 403 || !strings.Contains(string(res.body), "PROVIDER_REQUIRED") {
		t.Fatalf("no business: %d %s", res.code, res.body)
	}
	provider := decodeJSON[struct {
		ID int64 `json:"id"`
	}](t, e.submit(token, nil).body).ID
	t.Cleanup(func() { _, _ = e.db.Exec(context.Background(), `DELETE FROM jobs WHERE provider_id = $1`, provider) })

	for field, bad := range map[string]map[string]any{
		"title": {"title": " "}, "category": {"category": "tech"}, "city_id": {"city_id": nil}, "description": {"description": ""},
		"work_format": {"work_format": "moon"}, "contact_text": {"contact_text": "пишіть у чат"},
		"contact_url": {"contact_url": "javascript:alert(1)"}, "term_days": {"term_days": 365},
	} {
		if res := call(token, http.MethodPost, "", jobBody(e, bad)); res.code != 400 || !strings.Contains(string(res.body), `"field":"`+field+`"`) {
			t.Errorf("%s: %d %s", field, res.code, res.body)
		}
	}
	if res := call(token, http.MethodPost, "", jobBody(e, map[string]any{"city_id": 1 << 40})); res.code != 400 {
		t.Errorf("unknown city: %d", res.code)
	}

	// Країна кандидатів: невідому відхиляємо, для роботи не віддалено — відкидаємо.
	unknown := map[string]any{"work_format": "remote", "city_id": nil, "country_id": 1 << 40}
	if res := call(token, http.MethodPost, "", jobBody(e, unknown)); res.code != 400 || !strings.Contains(string(res.body), `"field":"country_id"`) {
		t.Errorf("unknown country: %d %s", res.code, res.body)
	}

	res := call(token, http.MethodPost, "", jobBody(e, map[string]any{"country_id": 1 << 40}))
	if strings.Contains(string(res.body), `"country_id"`) {
		t.Errorf("office job must not keep a candidate country: %s", res.body)
	}
	j := decodeJSON[jobItem](t, res.body)
	if res.code != 201 || j.Status != "published" || !j.IsVisible || j.Company != e.tag+" Салон" || j.CitySlug != e.slugA ||
		j.ContactText != "hr@secret.example" || !near(j.ExpiresAt, 30) {
		t.Fatalf("create: %d %s", res.code, res.body)
	}
	path := fmt.Sprintf("/%d", j.ID)

	// Чужий власник бачить 404 і нічого не змінює.
	other, _ := registerUser(t, e.a, e.tag+"o", false)
	if res := e.submit(other, map[string]any{"name": e.tag + " Інший"}); res.code != 201 {
		t.Fatalf("other: %d %s", res.code, res.body)
	}
	for _, c := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, path, nil}, {http.MethodPut, path, jobBody(e, map[string]any{"title": "Чужа"})},
		{http.MethodPost, path + "/close", nil}, {http.MethodPost, path + "/extend", nil}, {http.MethodDelete, path, nil},
	} {
		if res := call(other, c.method, c.path, c.body); res.code != 404 {
			t.Errorf("foreign %s %s: %d", c.method, c.path, res.code)
		}
	}
	if l := decodeJSON[jobList](t, call(other, http.MethodGet, "", nil).body); len(l.Items) != 0 {
		t.Errorf("foreign list: %+v", l)
	}

	// Правка без term_days не чіпає термін, із ним — рахує від сьогодні й скидає нагадування.
	e.exec(`UPDATE jobs SET expires_at = NOW() + INTERVAL '2 days', reminded_at = NOW() WHERE id = $1`, j.ID)
	res = call(token, http.MethodPut, path, jobBody(e, map[string]any{"title": "Колорист", "work_format": "remote", "city_id": nil}))
	if j = decodeJSON[jobItem](t, res.body); res.code != 200 || j.Title != "Колорист" || j.CitySlug != "" || !near(j.ExpiresAt, 2) {
		t.Fatalf("update: %d %s", res.code, res.body)
	}
	reminded := func() bool {
		return e.id(`SELECT COUNT(*) FROM jobs WHERE id = $1 AND reminded_at IS NOT NULL`, j.ID) == 1
	}
	if !reminded() {
		t.Error("edit without a term must keep the reminder mark")
	}
	j = decodeJSON[jobItem](t, call(token, http.MethodPut, path, jobBody(e, map[string]any{"term_days": 14})).body)
	if !near(j.ExpiresAt, 14) || reminded() {
		t.Errorf("term: %+v", j)
	}

	// Закриття, повернення продовженням, продовження простроченої.
	if j = decodeJSON[jobItem](t, call(token, http.MethodPost, path+"/close", nil).body); j.Status != "closed" || j.IsVisible {
		t.Errorf("close: %+v", j)
	}
	published := j.PublishedAt
	e.exec(`UPDATE jobs SET reminded_at = NOW() WHERE id = $1`, j.ID)
	j = decodeJSON[jobItem](t, call(token, http.MethodPost, path+"/extend", nil).body)
	if j.Status != "published" || !j.IsVisible || !near(j.ExpiresAt, 30) || !j.PublishedAt.Equal(published) || reminded() {
		t.Errorf("extend closed: %+v", j)
	}
	e.exec(`UPDATE jobs SET expires_at = NOW() - INTERVAL '1 hour' WHERE id = $1`, j.ID)
	if j = decodeJSON[jobItem](t, call(token, http.MethodGet, path, nil).body); j.Status != "archived" || j.IsVisible {
		t.Errorf("overdue: %+v", j)
	}
	j = decodeJSON[jobItem](t, call(token, http.MethodPost, path+"/extend", nil).body)
	if j.Status != "published" || !near(j.ExpiresAt, 30) || !j.PublishedAt.After(published) {
		t.Errorf("extend overdue: %+v", j)
	}

	// Заблокований лише переглядає.
	e.exec(`UPDATE providers SET status = 'blocked' WHERE id = $1`, provider)
	for _, c := range [][2]string{{http.MethodPost, ""}, {http.MethodPut, path}, {http.MethodDelete, path}, {http.MethodPost, path + "/extend"}, {http.MethodPost, path + "/close"}} {
		if res := call(token, c[0], c[1], jobBody(e, nil)); res.code != 403 || !strings.Contains(string(res.body), "PROVIDER_BLOCKED") {
			t.Errorf("blocked %v: %d %s", c, res.code, res.body)
		}
	}
	if res := call(token, http.MethodGet, "", nil); res.code != 200 || len(decodeJSON[jobList](t, res.body).Items) != 1 {
		t.Errorf("blocked list: %d", res.code)
	}
	if e.reveal(j.ID, token).code != 404 {
		t.Error("blocked owner must not reveal contacts")
	}
	e.exec(`UPDATE providers SET status = 'moderation' WHERE id = $1`, provider)

	if res := call(token, http.MethodDelete, path, nil); res.code != 200 || call(token, http.MethodGet, path, nil).code != 404 {
		t.Errorf("delete: %d %s", res.code, res.body)
	}
	e.exec(`UPDATE users SET roles = array_remove(roles, 'ROLE_PROVIDER'), revoked_roles = '{ROLE_PROVIDER}' WHERE id = (SELECT user_id FROM providers WHERE id = $1)`, provider)
	if res := call(token, http.MethodPost, "", jobBody(e, nil)); res.code != 403 || !strings.Contains(string(res.body), "ROLE_REVOKED") {
		t.Errorf("revoked: %d %s", res.code, res.body)
	}
}

func near(at time.Time, days int) bool {
	return time.Until(at.Add(-time.Duration(days)*24*time.Hour)).Abs() < time.Minute
}

func TestJobs_expiry(t *testing.T) {
	e := newBizEnv(t, nil)
	p, _ := e.add(bizSpec{"a", "moderation", "beauty", e.cityA, false})
	blocked, _ := e.add(bizSpec{"b", "blocked", "beauty", e.cityA, false})
	soon1 := e.addJob(p, "soon1", "beauty", e.cityA, "published", "1 day")
	e.addJob(p, "soon2", "beauty", e.cityA, "published", "71 hours")
	e.addJob(p, "later", "beauty", e.cityA, "published", "73 hours")
	e.addJob(p, "closed", "beauty", e.cityA, "closed", "1 day")
	overdue := e.addJob(p, "overdue", "beauty", e.cityA, "published", "-1 hour")
	e.addJob(blocked, "blocked", "beauty", e.cityA, "published", "1 day")

	var mu sync.Mutex
	mails := map[string]int{}
	var mailErr error
	db, err := postgres.Connect(context.Background(), testConfig().DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	// Кожен виклик — окремий екземпляр застосунку.
	run := func() {
		jobs := postgres.NewJobRepo(db)
		(&expiry.Service{
			Log: slog.New(slog.DiscardHandler),
			Kinds: []expiry.Kind{{Name: "jobs", Claim: jobs.ClaimExpiryReminder, Archive: jobs.ArchiveExpired,
				Letter: func(m domain.ExpiryReminder) mailsvc.Letter {
					return mailsvc.JobExpiringLetter("", m.FirstName, m.Title, m.ExpiresAt)
				}}},
			Notified: func(context.Context, int64) {},
			SendMail: func(_ context.Context, to string, l mailsvc.Letter) error {
				mu.Lock()
				defer mu.Unlock()
				if strings.HasPrefix(to, e.tag) {
					mails[l.Subject]++
				}
				return mailErr
			},
		}).Run(context.Background())
	}
	notes := func(title string) int64 {
		return e.id(`SELECT COUNT(*) FROM notifications n JOIN providers p ON p.user_id = n.user_id
			WHERE p.id IN ($1, $2) AND n.type = 'JOB_EXPIRING' AND n.payload->>'title' = $3`, p, blocked, title)
	}
	subject := func(title string) string { return "Термін вакансії «" + title + "» спливає" }

	// Збій пошти: кожна вакансія отримує рівно одне сповіщення й не більше одного листа.
	mailErr = errors.New("smtp is down")
	run()
	if n := len(mails); n > 1 {
		t.Errorf("after a mail failure the pass must stop, letters: %v", mails)
	}
	for range 5 {
		run()
	}
	mailErr = nil
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(run)
	}
	wg.Wait()
	for _, title := range []string{"soon1", "soon2"} {
		if n := notes(title); n != 1 || mails[subject(title)] != 1 {
			t.Errorf("%s: notifications %d, letters %d", title, n, mails[subject(title)])
		}
	}
	if len(mails) != 2 || notes("later")+notes("closed")+notes("overdue")+notes("blocked") != 0 {
		t.Errorf("unexpected reminders: %v", mails)
	}
	if n := e.id(`SELECT COUNT(*) FROM jobs WHERE id = $1 AND status = 'archived'`, overdue); n != 1 {
		t.Error("overdue job must be archived")
	}
	if n := e.id(`SELECT COUNT(*) FROM jobs WHERE company = $1 AND status = 'published'`, e.tag); n != 4 {
		t.Errorf("published = %d", n)
	}

	// Паралельні проходи на свіжому наборі.
	for i := range 20 {
		e.addJob(p, fmt.Sprintf("par%d", i), "beauty", e.cityA, "published", "1 day")
	}
	for range 8 {
		wg.Go(run)
	}
	wg.Wait()
	for i := range 20 {
		title := fmt.Sprintf("par%d", i)
		if n := notes(title); n != 1 || mails[subject(title)] != 1 {
			t.Errorf("%s: notifications %d, letters %d", title, n, mails[subject(title)])
		}
	}

	// Після продовження — новий термін і одне нове нагадування.
	jobs := postgres.NewJobRepo(db)
	if err := jobs.Extend(context.Background(), p, soon1); err != nil {
		t.Fatal(err)
	}
	run()
	if notes("soon1") != 1 {
		t.Error("extended job must not be reminded yet")
	}
	e.exec(`UPDATE jobs SET expires_at = NOW() + INTERVAL '1 day' WHERE id = $1`, soon1)
	run()
	run()
	if notes("soon1") != 2 || mails[subject("soon1")] != 2 {
		t.Errorf("new term: %d, %v", notes("soon1"), mails)
	}
}
