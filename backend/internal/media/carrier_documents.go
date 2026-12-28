package media

import (
	"bytes"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
)

// Документи перевізників лежать окремо від public/: копії там не створюються,
// а публічний обробник медіа цієї теки не бачить.
const carrierDocumentsDir = "carrier-documents"

var ErrDocumentUnreadable = errors.New("document is unreadable")

// NewCarrierDocumentKey перевіряє вміст файлу й повертає випадковий ключ та справжній MIME.
func (s *Storage) NewCarrierDocumentKey(data []byte) (key, mime string, err error) {
	if mime, err = DetectMIME(data, ""); err != nil {
		return "", "", err
	}
	if strings.HasPrefix(mime, "image/") {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", "", ErrDocumentUnreadable
		}
		if err := checkImageDimensions(cfg.Width, cfg.Height); err != nil {
			return "", "", err
		}
	}
	ext, _ := AllowedMIME(mime)
	return s.randomKey(ext), mime, nil
}

func (s *Storage) WriteCarrierDocument(key string, data []byte) error {
	path := s.safeFilePath(carrierDocumentsDir, key)
	if path == "" {
		return os.ErrInvalid
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

func (s *Storage) OpenCarrierDocument(key string) (*os.File, error) {
	path := s.safeFilePath(carrierDocumentsDir, key)
	if path == "" {
		return nil, os.ErrNotExist
	}
	return os.Open(path)
}

// RemoveCarrierDocument стирає файл; відсутній файл — не помилка.
func (s *Storage) RemoveCarrierDocument(key string) error {
	path := s.safeFilePath(carrierDocumentsDir, key)
	if path == "" {
		return os.ErrInvalid
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func ensureCarrierDocumentsDir(base string) error {
	dir := filepath.Join(base, carrierDocumentsDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Тека могла існувати з ширшими правами.
	return os.Chmod(dir, 0o700)
}
