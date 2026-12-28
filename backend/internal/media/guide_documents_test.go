package media

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveGuideDocument_privateOnly(t *testing.T) {
	s, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	for wantMIME, data := range map[string][]byte{"application/pdf": []byte("%PDF-1.4\nліцензія"), "image/png": img.Bytes()} {
		key, mime, size, err := s.SaveGuideDocument(bytes.NewReader(data), 1<<20)
		if err != nil || mime != wantMIME || size != int64(len(data)) {
			t.Fatalf("save %s: mime=%q size=%d err=%v", wantMIME, mime, size, err)
		}
		if pub, _ := os.ReadDir(filepath.Join(s.BasePath, "public")); len(pub) != 0 {
			t.Fatalf("public copy created: %v", pub)
		}
		info, err := os.Stat(s.PrivatePath(key))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("private file: %v, %v", info, err)
		}
		f, mime, err := s.OpenGuideDocument(key)
		if err != nil || mime != wantMIME {
			t.Fatalf("open: mime=%q err=%v", mime, err)
		}
		got, _ := io.ReadAll(f)
		_ = f.Close()
		if !bytes.Equal(got, data) {
			t.Fatal("content changed")
		}
		// Повторне видалення — не помилка.
		for range 2 {
			if err := s.RemoveGuideDocument(key); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := os.Stat(s.PrivatePath(key)); !os.IsNotExist(err) {
			t.Fatalf("file still exists: %v", err)
		}
	}
}

func TestSaveGuideDocument_rejects(t *testing.T) {
	s, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for data, max := range map[string]int64{"<html></html>": 1024, "%PDF-1.4 long": 5} {
		if _, _, _, err := s.SaveGuideDocument(strings.NewReader(data), max); err == nil {
			t.Fatalf("%q accepted", data)
		}
	}
	for _, dir := range []string{"private", "public"} {
		if files, _ := os.ReadDir(filepath.Join(s.BasePath, dir)); len(files) != 0 {
			t.Fatalf("%s: %v", dir, files)
		}
	}
	// Демо-ключ зі слешем не веде до файлу.
	if err := s.RemoveGuideDocument("seed/demo/license.pdf"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.OpenGuideDocument("../private/x.pdf"); !os.IsNotExist(err) {
		t.Fatalf("traversal: %v", err)
	}
}

func TestSaveUpload_stillWritesPublicCopy(t *testing.T) {
	s, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	priv, pub, _, err := s.SaveUpload(&img, "image/png", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{s.PrivatePath(priv), s.PublicPath(pub)} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
}
