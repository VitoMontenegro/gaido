package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/media"
)

// Значення стовпця match.
const (
	matchExact       = "exact"              // байт у байт копія документа, ніде не використовується
	matchExactInUse  = "exact_in_use"       // те саме, але на файл є посилання: вирішує людина
	matchSimilar     = "similar"            // схоже зображення (інший водяний знак або кодек)
	matchTime        = "same_time"          // збігся лише час запису
	matchOrphanPDF   = "unreferenced_pdf"   // PDF без посилань: імовірно, вже замінений документ
	matchOrphanImage = "unreferenced_image" // зображення без посилань: документ або старе фото
	matchNotFound    = "no_copy_found"      // документ є, копії не знайдено
	matchNoOriginal  = "no_original"        // запис у БД є, закритого файлу немає
)

const (
	pairWindow     = 2 * time.Second // SaveUpload писав обидва файли поспіль
	similarMaxDiff = 12.0            // середня різниця яскравості, 0–255
)

var mediaKey = regexp.MustCompile(`[0-9a-f]{32}\.[a-z0-9]{3,4}`)

type document struct {
	ID, GuideID int64
	Key         string
}

type publicFile struct {
	Key      string
	Size     int64
	Modified time.Time
}

type row struct {
	Match, PublicKey, Referenced string
	Size                         int64
	Modified                     time.Time
	DocID, GuideID               int64
	PrivateKey, Note             string
}

func listPublic(storage string) ([]publicFile, error) {
	entries, err := os.ReadDir(filepath.Join(storage, "public"))
	if err != nil {
		return nil, err
	}
	var out []publicFile
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, publicFile{e.Name(), info.Size(), info.ModTime()})
	}
	return out, nil
}

// loadDB читає документи й усі ключі медіа, згадані в будь-якому текстовому чи JSON-стовпці.
func loadDB(ctx context.Context, conn *pgx.Conn) ([]document, map[string]string, error) {
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(context.Background())

	rows, err := tx.Query(ctx, `SELECT id, guide_id, storage_key FROM guide_documents ORDER BY id`)
	if err != nil {
		return nil, nil, err
	}
	docs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (d document, err error) {
		return d, r.Scan(&d.ID, &d.GuideID, &d.Key)
	})
	if err != nil {
		return nil, nil, err
	}

	rows, err = tx.Query(ctx, `
		SELECT c.table_schema, c.table_name, c.column_name
		FROM information_schema.columns c
		JOIN information_schema.tables t USING (table_schema, table_name)
		WHERE t.table_type = 'BASE TABLE' AND c.table_schema NOT IN ('pg_catalog', 'information_schema')
		  AND (c.data_type IN ('text', 'character varying', 'character', 'json', 'jsonb', 'ARRAY', 'USER-DEFINED'))
		  AND c.udt_name NOT IN ('geometry', 'geography', 'raster')
		ORDER BY 1, 2, 3`)
	if err != nil {
		return nil, nil, err
	}
	type column struct{ Schema, Table, Name string }
	cols, err := pgx.CollectRows(rows, pgx.RowToStructByPos[column])
	if err != nil {
		return nil, nil, err
	}
	refs := map[string]string{}
	for _, c := range cols {
		name := pgx.Identifier{c.Name}.Sanitize()
		rows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT DISTINCT m[1] FROM %s, LATERAL regexp_matches(%s::text, '([0-9a-f]{32}\.[a-z0-9]{3,4})', 'g') m`,
			pgx.Identifier{c.Schema, c.Table}.Sanitize(), name))
		if err != nil {
			return nil, nil, fmt.Errorf("%s.%s: %w", c.Table, c.Name, err)
		}
		keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, nil, fmt.Errorf("%s.%s: %w", c.Table, c.Name, err)
		}
		for _, k := range keys {
			addRef(refs, k, c.Table+"."+c.Name)
		}
	}
	return docs, refs, nil
}

func addRef(refs map[string]string, key, where string) {
	if refs[key] != "" {
		where = refs[key] + "; " + where
	}
	refs[key] = where
}

func addCodeRefs(root string, refs map[string]string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".next", "dist", ".git", ".local", "storage", "coverage":
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".go", ".ts", ".tsx", ".js", ".mjs", ".css", ".html", ".json", ".sql", ".md", ".conf", ".sh", ".yml":
		default:
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		seen := map[string]bool{}
		for _, k := range mediaKey.FindAllString(string(data), -1) {
			if !seen[k] {
				seen[k] = true
				addRef(refs, k, rel)
			}
		}
		return nil
	})
}

func audit(ctx context.Context, storage string, files []publicFile, docs []document, refs map[string]string, orphanBefore time.Time) ([]row, error) {
	store := &media.Storage{BasePath: storage}
	bySize := map[int64][]publicFile{}
	for _, f := range files {
		bySize[f.Size] = append(bySize[f.Size], f)
	}
	hashes := map[string][32]byte{}
	dims := map[string]image.Point{}
	var out []row
	reported := map[string]bool{}
	add := func(match string, f publicFile, d document, note string) {
		out = append(out, row{match, f.Key, refs[f.Key], f.Size, f.Modified, d.ID, d.GuideID, d.Key, note})
		reported[f.Key] = true
	}

	type pending struct {
		doc      document
		modified time.Time
	}
	var images []pending
	for _, d := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		none := row{Match: matchNoOriginal, DocID: d.ID, GuideID: d.GuideID, PrivateKey: d.Key}
		path := store.PrivatePath(d.Key)
		if path == "" {
			none.Note = "демо-ключ"
			out = append(out, none)
			continue
		}
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			out = append(out, none)
			continue
		}
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		expected := media.PublicCopyOf(data)
		found := false
		variants := [][]byte{expected}
		if !bytes.Equal(expected, data) {
			variants = append(variants, data) // без водяного знака, якщо накласти його не вдалося
		}
		for _, v := range variants {
			sum := sha256.Sum256(v)
			for _, f := range bySize[int64(len(v))] {
				h, ok := hashes[f.Key]
				if !ok {
					if h, err = hashFile(store.PublicPath(f.Key)); err != nil {
						return nil, err
					}
					hashes[f.Key] = h
				}
				if h != sum {
					continue
				}
				found = true
				if refs[f.Key] != "" {
					add(matchExactInUse, f, d, "")
				} else {
					add(matchExact, f, d, "")
				}
			}
		}
		if found {
			continue
		}
		if bytes.HasPrefix(data, []byte("%PDF-")) {
			none.Match = matchNotFound
			out = append(out, none)
			continue
		}
		images = append(images, pending{d, info.ModTime()})
	}

	// Точного збігу немає: шукаємо схоже зображення тих самих розмірів серед файлів без посилань.
	for _, p := range images {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(store.PrivatePath(p.doc.Key))
		if err != nil {
			return nil, err
		}
		want, wantErr := thumb(media.PublicCopyOf(data))
		found := false
		for _, f := range files {
			if refs[f.Key] != "" || reported[f.Key] || !isImage(f.Key) {
				continue
			}
			near := f.Modified.Sub(p.modified).Abs() <= pairWindow
			if wantErr == nil {
				size, ok := dims[f.Key]
				if !ok {
					size = dimensions(store.PublicPath(f.Key))
					dims[f.Key] = size
				}
				if size == want.size {
					raw, err := os.ReadFile(store.PublicPath(f.Key))
					if err != nil {
						return nil, err
					}
					if got, err := thumb(raw); err == nil {
						if diff := want.diff(got); diff <= similarMaxDiff {
							add(matchSimilar, f, p.doc, fmt.Sprintf("різниця %.1f, час збігається: %v", diff, near))
							found = true
							continue
						}
					}
				}
			}
			if near {
				add(matchTime, f, p.doc, "порівняти очима")
				found = true
			}
		}
		if !found {
			out = append(out, row{Match: matchNotFound, DocID: p.doc.ID, GuideID: p.doc.GuideID, PrivateKey: p.doc.Key})
		}
	}

	for _, f := range files {
		if reported[f.Key] || refs[f.Key] != "" || f.Modified.After(orphanBefore) {
			continue
		}
		switch {
		case strings.HasSuffix(f.Key, ".pdf"):
			add(matchOrphanPDF, f, document{}, "")
		case isImage(f.Key):
			add(matchOrphanImage, f, document{}, "")
		}
	}
	return out, nil
}

func isImage(key string) bool {
	switch filepath.Ext(key) {
	case ".jpg", ".png", ".webp":
		return mediaKey.MatchString(key)
	}
	return false
}

func hashFile(path string) (sum [32]byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return sum, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return sum, err
	}
	return [32]byte(h.Sum(nil)), nil
}

func dimensions(path string) image.Point {
	f, err := os.Open(path)
	if err != nil {
		return image.Point{}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return image.Point{}
	}
	return image.Pt(cfg.Width, cfg.Height)
}

const grid = 32

type thumbnail struct {
	size image.Point
	luma [grid * grid]float64
}

// thumb зводить зображення до сітки середніх яскравостей.
func thumb(data []byte) (t thumbnail, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return t, err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > media.MaxImageSide || cfg.Height > media.MaxImageSide || cfg.Width*cfg.Height > media.MaxImagePixels {
		return t, media.ErrImageTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return t, err
	}
	b := img.Bounds()
	t.size = b.Size()
	const samples = 4 // точок на бік клітинки
	for i := range t.luma {
		for s := range samples * samples {
			x := b.Min.X + ((i%grid)*samples+s%samples)*b.Dx()/(grid*samples)
			y := b.Min.Y + ((i/grid)*samples+s/samples)*b.Dy()/(grid*samples)
			r, g, bl, _ := img.At(x, y).RGBA()
			t.luma[i] += (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)) / 257 / (samples * samples)
		}
	}
	return t, nil
}

func (t thumbnail) diff(o thumbnail) float64 {
	sum := 0.0
	for i := range t.luma {
		sum += max(t.luma[i]-o.luma[i], o.luma[i]-t.luma[i])
	}
	return sum / float64(len(t.luma))
}
