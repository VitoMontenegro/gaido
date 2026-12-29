package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
)

// SaveGuideDocument зберігає документ гіда лише в private/ і повертає MIME, визначений за вмістом.
// Копія в public/ не створюється: її можна було б відкрити без входу.
func (s *Storage) SaveGuideDocument(r io.Reader, maxBytes int64) (key, mime string, size int64, err error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return "", "", 0, err
	}
	if int64(len(data)) > maxBytes {
		return "", "", 0, fmt.Errorf("file too large")
	}
	if mime, err = DetectMIME(data, ""); err != nil {
		return "", "", 0, err
	}
	if strings.HasPrefix(mime, "image/") {
		// Як і в SaveUpload, нечитабельний заголовок не є причиною відмови.
		if cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data)); cfgErr == nil {
			if err := checkImageDimensions(cfg.Width, cfg.Height); err != nil {
				return "", "", 0, err
			}
		}
	}
	ext, _ := AllowedMIME(mime)
	key = s.randomKey(ext)
	path := s.PrivatePath(key)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		_ = os.Remove(path)
		return "", "", 0, err
	}
	return key, mime, int64(len(data)), nil
}

// OpenGuideDocument відкриває документ і визначає MIME за вмістом:
// у старих записах БД лежить тип, який надіслав браузер.
func (s *Storage) OpenGuideDocument(key string) (f *os.File, mime string, err error) {
	path := s.PrivatePath(key)
	if path == "" {
		return nil, "", os.ErrNotExist
	}
	if f, err = os.Open(path); err != nil {
		return nil, "", err
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		_ = f.Close()
		return nil, "", err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		_ = f.Close()
		return nil, "", err
	}
	if mime, err = DetectMIME(head[:n], ""); err != nil {
		mime = "application/octet-stream"
	}
	return f, mime, nil
}

// RemoveGuideDocument стирає файл; відсутній файл або демо-ключ без файлу — не помилка.
func (s *Storage) RemoveGuideDocument(key string) error {
	path := s.PrivatePath(key)
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// PublicCopyOf повторює копію, яку SaveUpload клав у public/ до 2026-12-29, ще зі світлою
// позначкою в куті: документи потрапляли туди лише тоді. На диск нічого не пише;
// потрібна для пошуку старих публічних копій документів (cmd/guide-doc-audit).
func PublicCopyOf(data []byte) []byte {
	mime, err := DetectMIME(data, "")
	if err != nil {
		return data
	}
	if strings.HasPrefix(mime, "image/") {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || checkImageDimensions(cfg.Width, cfg.Height) != nil {
			return data
		}
	}
	out, err := publicCopy(data, mime, true)
	if err != nil {
		return data
	}
	return out
}
