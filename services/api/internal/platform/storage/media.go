package storage

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	_ "golang.org/x/image/webp"
)

const MaxImageDimension = 4096

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(baseDir, 0o750); err != nil {
		return nil, err
	}
	return &LocalStorage{baseDir: baseDir}, nil
}

// ProcessAndSave validates actual image bytes, decodes and re-encodes to strip metadata,
// and writes to a random key outside webroot.
func (s *LocalStorage) ProcessAndSave(r io.Reader, maxBytes int64) (storageKey string, mime string, size int64, err error) {
	limited := io.LimitReader(r, maxBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return "", "", 0, err
	}
	if int64(len(raw)) > maxBytes {
		return "", "", 0, errors.New("file exceeds maximum allowed size")
	}

	detected := http.DetectContentType(raw)
	if detected != "image/jpeg" && detected != "image/png" && detected != "image/webp" {
		return "", "", 0, errors.New("unsupported image format; only JPEG, PNG, and WebP are allowed")
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", "", 0, errors.New("invalid image data")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
		return "", "", 0, errors.New("image dimensions out of bounds")
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", "", 0, errors.New("failed to decode image")
	}

	var out bytes.Buffer
	var outMime string
	var ext string
	if detected == "image/png" {
		if err := png.Encode(&out, img); err != nil {
			return "", "", 0, err
		}
		outMime = "image/png"
		ext = ".png"
	} else {
		if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 88}); err != nil {
			return "", "", 0, err
		}
		outMime = "image/jpeg"
		ext = ".jpg"
	}

	key := uuid.NewString() + ext
	fullPath := filepath.Join(s.baseDir, key)
	if err := os.WriteFile(fullPath, out.Bytes(), 0o640); err != nil {
		return "", "", 0, err
	}

	return key, outMime, int64(out.Len()), nil
}

func (s *LocalStorage) Open(storageKey string) (*os.File, error) {
	clean := filepath.Base(storageKey)
	return os.Open(filepath.Join(s.baseDir, clean))
}

func (s *LocalStorage) Delete(storageKey string) error {
	clean := filepath.Base(storageKey)
	return os.Remove(filepath.Join(s.baseDir, clean))
}
