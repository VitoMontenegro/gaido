// guide-doc-audit шукає в public/ копії документів гідів, створені до того, як завантаження
// стало закритим. Лише звіт: файли й БД не змінюються (зʼєднання з БД — тільки для читання).
//
//	guide-doc-audit -out /шлях/поза/storage/report.csv -code /шлях/до/репозиторію
package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "guide-doc-audit:", err)
		os.Exit(1)
	}
}

func run() error {
	out := flag.String("out", "", "файл звіту CSV (обовʼязково, поза storage; наявний не перезаписується)")
	storage := flag.String("storage", "", "тека медіа (типово MEDIA_STORAGE_PATH)")
	code := flag.String("code", "", "корінь репозиторію: ключі, згадані в коді, вважаються використаними")
	minAge := flag.Duration("min-age", time.Hour, "не вважати покинутими файли, новіші за цей час")
	flag.Parse()

	_ = godotenv.Load(".env")
	if *storage == "" {
		*storage = os.Getenv("MEDIA_STORAGE_PATH")
	}
	dsn := os.Getenv("DATABASE_URL")
	// Без типових значень: звіт по чужій БД або теці був би хибним.
	if *out == "" || *storage == "" || dsn == "" {
		return errors.New("потрібні -out, DATABASE_URL і MEDIA_STORAGE_PATH (або -storage)")
	}
	if err := outsideStorage(*out, *storage); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Файли — до знімка БД: інакше щойно завантажене фото здалося б покинутим.
	files, err := listPublic(*storage)
	if err != nil {
		return err
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return errors.New("DATABASE_URL не розібрано")
	}
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())
	docs, refs, err := loadDB(ctx, conn)
	if err != nil {
		return err
	}
	if *code != "" {
		if err := addCodeRefs(*code, refs); err != nil {
			return err
		}
	}

	rows, err := audit(ctx, *storage, files, docs, refs, time.Now().Add(-*minAge))
	if err != nil {
		return err
	}
	if err := writeReport(*out, rows); err != nil {
		return err
	}

	counts := map[string]int{}
	for _, r := range rows {
		counts[r.Match]++
	}
	fmt.Printf("файлів у public: %d, документів у БД: %d, посилань на медіа: %d\n", len(files), len(docs), len(refs))
	names := make([]string, 0, len(counts))
	for m := range counts {
		names = append(names, m)
	}
	sort.Strings(names)
	for _, m := range names {
		fmt.Printf("  %-16s %d\n", m, counts[m])
	}
	if *code == "" {
		fmt.Println("УВАГА: -code не задано, картинки з коду можуть потрапити до unreferenced_*")
	}
	fmt.Println("звіт:", *out, "(нічого не видалено)")
	return nil
}

// outsideStorage: звіт містить ключі документів, тож не має опинитися поруч із медіа.
func outsideStorage(out, storage string) error {
	dir, err := filepath.EvalSymlinks(filepath.Dir(out))
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(storage)
	if err != nil {
		return err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}
	if root, err = filepath.Abs(root); err != nil {
		return err
	}
	if rel, err := filepath.Rel(root, dir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("-out має бути поза текою медіа")
	}
	return nil
}

func writeReport(path string, rows []row) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"match", "public_key", "referenced_in", "size", "modified", "document_id", "guide_id", "private_key", "note"})
	for _, r := range rows {
		_ = w.Write([]string{r.Match, r.PublicKey, r.Referenced, num(r.Size), stamp(r.Modified), num(r.DocID), num(r.GuideID), r.PrivateKey, r.Note})
	}
	w.Flush()
	return errors.Join(w.Error(), f.Close())
}

func num(n int64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
