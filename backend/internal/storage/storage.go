// Package storage menyimpan file (foto, tanda tangan, PDF).
//
// Dua pilihan, diatur lewat env STORAGE_DRIVER:
//   - local (bawaan): disk server, folder STORAGE_DIR.
//   - s3: object storage S3-compatible, mis. Cloudflare R2, AWS S3, Wasabi, Backblaze B2, MinIO.
//
// Di database hanya tersimpan path relatif (mis. reports/<id>/<uuid>.jpg), sama untuk kedua driver,
// jadi pindah driver cukup dengan menyalin file (lihat CopyLocal) tanpa mengubah database.
package storage

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// ErrNotFound dikembalikan Open bila file tidak ada.
var ErrNotFound = fs.ErrNotExist

type Store interface {
	Save(dir, ext string, r io.Reader) (string, error)
	Open(path string) (io.ReadCloser, error)
	// Remove menghapus file. File yang sudah tidak ada tidak dianggap error.
	Remove(path string) error
	// Describe menjelaskan lokasi penyimpanan untuk log (tanpa rahasia).
	Describe() string
}

// cleanKey menormalkan path relatif dan menolak path yang keluar dari folder penyimpanan.
func cleanKey(p string) (string, error) {
	if strings.Contains(p, "..") || strings.ContainsRune(p, 0) {
		return "", fmt.Errorf("path tidak valid: %s", p)
	}
	c := strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(p)), "/")
	if c == "" || c == "." {
		return "", fmt.Errorf("path kosong")
	}
	return c, nil
}

func newKey(dir, ext string) (string, error) {
	return cleanKey(path.Join(filepath.ToSlash(dir), uuid.NewString()+ext))
}

// ===== Disk lokal =====

type Local struct{ Root string }

func (l Local) Describe() string { return "disk lokal " + l.Root }

func (l Local) Save(dir, ext string, r io.Reader) (string, error) {
	key, err := newKey(dir, ext)
	if err != nil {
		return "", err
	}
	abs := filepath.Join(l.Root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(abs)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return "", err
	}
	return key, f.Close()
}

func (l Local) Open(p string) (io.ReadCloser, error) {
	abs, err := l.abs(p)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return f, err
}

func (l Local) Remove(p string) error {
	abs, err := l.abs(p)
	if err != nil {
		return err
	}
	if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (l Local) abs(p string) (string, error) {
	key, err := cleanKey(p)
	if err != nil {
		return "", err
	}
	return filepath.Join(l.Root, filepath.FromSlash(key)), nil
}

// Walk memanggil fn untuk setiap file di penyimpanan lokal dengan path relatifnya.
func (l Local) Walk(fn func(key, abs string) error) error {
	return filepath.WalkDir(l.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		rel, err := filepath.Rel(l.Root, p)
		if err != nil {
			return err
		}
		return fn(filepath.ToSlash(rel), p)
	})
}

// ReadAll membaca seluruh isi file dari store.
func ReadAll(s Store, p string) ([]byte, error) {
	f, err := s.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
