package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/media"
)

func picture(t *testing.T, seed int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := range 240 {
		for x := range 320 {
			v := uint8((x/40*seed*37 + y/40*seed*71) % 256)
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type fixture struct {
	dir  string
	docs []document
	refs map[string]string
	want map[string]string // public key → match
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	fx := &fixture{dir: t.TempDir(), refs: map[string]string{}, want: map[string]string{}}
	s, err := media.NewStorage(fx.dir)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	save := func(data []byte, age time.Duration) (string, string) {
		priv, pub, _, err := s.SaveUpload(bytes.NewReader(data), "", 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		// Копії документів лишилися з часів, коли на фото ставили позначку в куті.
		if err := os.WriteFile(s.PublicPath(pub), media.PublicCopyOf(data), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{s.PrivatePath(priv), s.PublicPath(pub)} {
			if err := os.Chtimes(p, old.Add(age), old.Add(age)); err != nil {
				t.Fatal(err)
			}
		}
		return priv, pub
	}
	doc := func(key string) {
		fx.docs = append(fx.docs, document{ID: int64(len(fx.docs) + 1), GuideID: 7, Key: key})
	}

	priv, pub := save([]byte("%PDF-1.4 a"), 0)
	doc(priv)
	fx.want[pub] = matchExact
	priv, pub = save(picture(t, 1), time.Minute)
	doc(priv)
	fx.want[pub] = matchExact
	// Те саме зображення, але копію зроблено іншим кодеком.
	priv, pub = save(picture(t, 2), 2*time.Minute)
	doc(priv)
	fx.want[pub] = matchSimilar
	img, _ := png.Decode(bytes.NewReader(picture(t, 2)))
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 60})
	if err := os.WriteFile(s.PublicPath(pub), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// Документ, що водночас є чиїмось фото.
	priv, pub = save(picture(t, 3), 3*time.Minute)
	doc(priv)
	fx.refs[pub] = "users.avatar_url"
	fx.want[pub] = matchExactInUse
	// Замінений документ, звичайне фото, покинуте фото, свіжий файл.
	_, pub = save([]byte("%PDF-1.4 replaced"), 4*time.Minute)
	fx.want[pub] = matchOrphanPDF
	_, pub = save(picture(t, 4), 5*time.Minute)
	fx.refs[pub] = "excursions.photos"
	_, pub = save(picture(t, 5), 6*time.Minute)
	fx.want[pub] = matchOrphanImage
	save([]byte("%PDF-1.4 fresh"), 48*time.Hour)
	doc("seed/demo/license.pdf")
	return fx
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	out := ""
	_ = filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		out += fmt.Sprintln(p, i.Size(), i.ModTime(), i.Mode())
		return nil
	})
	return out
}

func (fx *fixture) check(t *testing.T, docs []document, refs map[string]string) {
	t.Helper()
	before := snapshot(t, fx.dir)
	files, err := listPublic(fx.dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := audit(context.Background(), fx.dir, files, docs, refs, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	demo := 0
	for _, r := range rows {
		if r.PublicKey == "" {
			if r.Match != matchNoOriginal {
				t.Errorf("unexpected %+v", r)
			}
			demo++
			continue
		}
		got[r.PublicKey] = r.Match
	}
	if fmt.Sprint(got) != fmt.Sprint(fx.want) || demo != 1 {
		t.Fatalf("got  %v\nwant %v (demo %d)", got, fx.want, demo)
	}
	if snapshot(t, fx.dir) != before {
		t.Fatal("audit changed the storage")
	}
}

func TestAudit(t *testing.T) {
	fx := newFixture(t)
	fx.check(t, fx.docs, fx.refs)
}

func TestReportGuards(t *testing.T) {
	dir := t.TempDir()
	storage := filepath.Join(dir, "storage")
	if err := os.MkdirAll(filepath.Join(storage, "public"), 0o755); err != nil {
		t.Fatal(err)
	}
	if outsideStorage(filepath.Join(storage, "public", "r.csv"), storage) == nil {
		t.Fatal("report allowed inside storage")
	}
	out := filepath.Join(dir, "r.csv")
	if err := outsideStorage(out, storage); err != nil {
		t.Fatal(err)
	}
	if err := writeReport(out, nil); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(out); info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode())
	}
	if writeReport(out, nil) == nil {
		t.Fatal("report overwritten")
	}
}

// TestLoadDB потребує окремої порожньої БД з міграціями: AUDIT_TEST_DATABASE_URL.
func TestLoadDB(t *testing.T) {
	dsn := os.Getenv("AUDIT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUDIT_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	fx := newFixture(t)
	if _, err := conn.Exec(ctx, `CREATE TABLE audit_probe (a TEXT, j JSONB, arr TEXT[])`); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(ctx, `DROP TABLE audit_probe`)
	i := 0
	for key := range fx.refs {
		q := []string{`INSERT INTO audit_probe (j) VALUES (jsonb_build_object('p', '/api/v1/media/public/' || $1::text))`,
			`INSERT INTO audit_probe (arr) VALUES (ARRAY['x', $1::text])`}[i%2]
		if _, err := conn.Exec(ctx, q, key); err != nil {
			t.Fatal(err)
		}
		i++
	}
	_, refs, err := loadDB(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	fx.check(t, fx.docs, refs)
}
