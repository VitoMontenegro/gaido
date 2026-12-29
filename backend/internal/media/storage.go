package media

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Storage struct {
	BasePath string
}

var allowedMIMEs = map[string]string{
	"image/jpeg":      ".jpg",
	"image/jpg":       ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

func AllowedMIME(mime string) (ext string, ok bool) {
	ext, ok = allowedMIMEs[strings.ToLower(strings.TrimSpace(mime))]
	return ext, ok
}

func NewStorage(base string) (*Storage, error) {
	dirs := []string{"private", "public"}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
			return nil, err
		}
	}
	if err := ensureCarrierDocumentsDir(base); err != nil {
		return nil, err
	}
	return &Storage{BasePath: base}, nil
}

func (s *Storage) randomKey(ext string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b) + ext
}

// SaveUpload keeps the original in private/ and a re-encoded copy in public/:
// re-encoding strips hidden photo data such as the GPS position.
func (s *Storage) SaveUpload(r io.Reader, mime string, maxBytes int64) (privateKey, publicKey string, size int64, err error) {
	return s.save(r, mime, maxBytes, true)
}

// SaveCleanImage stores a photo byte for byte, without re-encoding.
// Only readable images are accepted, since nothing else checks the content.
func (s *Storage) SaveCleanImage(r io.Reader, mime string, maxBytes int64) (publicKey string, err error) {
	_, publicKey, _, err = s.save(r, mime, maxBytes, false)
	return publicKey, err
}

func (s *Storage) save(r io.Reader, mime string, maxBytes int64, reencode bool) (privateKey, publicKey string, size int64, err error) {
	limited := io.LimitReader(r, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", "", 0, err
	}
	if int64(len(data)) > maxBytes {
		return "", "", 0, fmt.Errorf("file too large")
	}

	mime, err = DetectMIME(data, mime)
	if err != nil {
		return "", "", 0, err
	}
	ext, ok := AllowedMIME(mime)
	if !ok {
		return "", "", 0, fmt.Errorf("unsupported mime type")
	}

	// Check pixel dimensions from the header before any full decode: a small
	// file can declare e.g. 30000x30000 px and decode into gigabytes of RAM.
	decodable := true
	if strings.HasPrefix(mime, "image/") {
		cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
		if cfgErr != nil {
			decodable = false
		} else if err := checkImageDimensions(cfg.Width, cfg.Height); err != nil {
			return "", "", 0, err
		}
	}

	if !reencode && (!decodable || !strings.HasPrefix(mime, "image/")) {
		return "", "", 0, fmt.Errorf("unsupported mime type")
	}

	privateKey = s.randomKey(ext)
	publicKey = s.randomKey(ext)
	if err := os.WriteFile(filepath.Join(s.BasePath, "private", privateKey), data, 0o600); err != nil {
		return "", "", 0, err
	}

	public := data
	if reencode && decodable {
		if out, err := publicCopy(data, mime, false); err == nil {
			public = out
		}
	}
	if err := os.WriteFile(filepath.Join(s.BasePath, "public", publicKey), public, 0o644); err != nil {
		return "", "", 0, err
	}
	return privateKey, publicKey, int64(len(data)), nil
}

const (
	MaxImageSide   = 12000
	MaxImagePixels = 40_000_000 // ~160 MB as RGBA; enough for any phone photo
)

// ErrImageTooLarge is returned for images whose pixel size is unsafe to decode.
var ErrImageTooLarge = errors.New("image dimensions too large")

func checkImageDimensions(w, h int) error {
	if w <= 0 || h <= 0 || w > MaxImageSide || h > MaxImageSide || int64(w)*int64(h) > MaxImagePixels {
		return ErrImageTooLarge
	}
	return nil
}

func (s *Storage) PublicPath(key string) string {
	return s.safeFilePath("public", key)
}

func (s *Storage) PrivatePath(key string) string {
	return s.safeFilePath("private", key)
}

func (s *Storage) safeFilePath(dir, key string) string {
	if key == "" || strings.Contains(key, "..") || strings.ContainsAny(key, `/\`) {
		return ""
	}
	safe := filepath.Base(key)
	if safe == "." || safe == ".." {
		return ""
	}
	return filepath.Join(s.BasePath, dir, safe)
}

// publicCopy re-encodes an image as JPEG; other files stay as they are.
// legacyMark adds the light corner mark that uploads had before 2026-12-29:
// guide-doc-audit still has to recognise those files.
func publicCopy(data []byte, mime string, legacyMark bool) ([]byte, error) {
	if !strings.HasPrefix(mime, "image/") {
		return data, nil
	}
	img, err := decodeUploadImage(data, mime)
	if err != nil {
		return data, err
	}
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)

	if legacyMark {
		drawLegacyMark(rgba)
	}

	var buf bytes.Buffer
	if err := jpegEncode(&buf, rgba, 88); err != nil {
		return data, err
	}
	return buf.Bytes(), nil
}

func drawLegacyMark(rgba *image.RGBA) {
	bounds := rgba.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	markW, markH := min(160, w/4), min(36, h/12)
	x0 := bounds.Max.X - markW - max(12, w/80)
	y0 := bounds.Max.Y - markH - max(12, h/80)
	c := color.RGBA{R: 255, G: 255, B: 255, A: 55}
	for y := y0; y < y0+markH; y++ {
		for x := x0; x < x0+markW; x++ {
			if x >= bounds.Min.X && x < bounds.Max.X && y >= bounds.Min.Y && y < bounds.Max.Y {
				rgba.Set(x, y, blend(rgba.RGBAAt(x, y), c))
			}
		}
	}
}

func blend(base, overlay color.RGBA) color.RGBA {
	a := float64(overlay.A) / 255
	return color.RGBA{
		R: uint8(float64(base.R)*(1-a) + float64(overlay.R)*a),
		G: uint8(float64(base.G)*(1-a) + float64(overlay.G)*a),
		B: uint8(float64(base.B)*(1-a) + float64(overlay.B)*a),
		A: 255,
	}
}
