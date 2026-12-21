package storage

import (
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

func fakeS3(t *testing.T) *S3 {
	t.Helper()
	be := s3mem.New()
	if err := be.CreateBucket("propestindo"); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(gofakes3.New(be).Server())
	t.Cleanup(ts.Close)
	s, err := NewS3(S3Config{Endpoint: ts.URL, Bucket: "propestindo", AccessKey: "k", SecretKey: "s", Prefix: "/app/", PathStyle: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestS3SaveOpenRemove(t *testing.T) {
	s := fakeS3(t)
	if err := s.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	key, err := s.Save("reports/abc", ".jpg", strings.NewReader("foto"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "reports/abc/") || !strings.HasSuffix(key, ".jpg") {
		t.Fatalf("key %q", key)
	}
	b, err := ReadAll(s, key)
	if err != nil || string(b) != "foto" {
		t.Fatalf("baca: %q %v", b, err)
	}
	if err := s.Remove(key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("setelah hapus: %v", err)
	}
	if err := s.Remove(key); err != nil {
		t.Fatalf("hapus file yang tidak ada bukan error: %v", err)
	}
	if _, err := s.Open("../etc/passwd"); err == nil {
		t.Fatal("path keluar folder harus ditolak")
	}
}

func TestS3FallbackAndCopyLocal(t *testing.T) {
	s := fakeS3(t)
	dir := t.TempDir()
	local := Local{Root: dir}
	os.MkdirAll(filepath.Join(dir, "pdf"), 0o755)
	os.WriteFile(filepath.Join(dir, "pdf", "lama.pdf"), []byte("pdf lama"), 0o644)
	os.WriteFile(filepath.Join(dir, ".gitkeep"), nil, 0o644)

	// Sebelum disalin: dibaca dari disk lewat fallback.
	if _, err := s.Open("pdf/lama.pdf"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tanpa fallback harus tidak ada: %v", err)
	}
	s.Fallback = &local
	if b, err := ReadAll(s, "pdf/lama.pdf"); err != nil || string(b) != "pdf lama" {
		t.Fatalf("fallback: %q %v", b, err)
	}

	n, skip, err := CopyLocal(local, s, t.Logf)
	if err != nil || n != 1 || skip != 0 {
		t.Fatalf("copy: %d %d %v", n, skip, err)
	}
	if ok, _ := s.Exists("pdf/lama.pdf"); !ok {
		t.Fatal("file harus ada di bucket")
	}
	if n, skip, _ = CopyLocal(local, s, t.Logf); n != 0 || skip != 1 {
		t.Fatalf("salin ulang harus dilewati: %d %d", n, skip)
	}
	s.Fallback = nil
	f, err := s.Open("pdf/lama.pdf")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	if string(b) != "pdf lama" {
		t.Fatalf("isi %q", b)
	}
}

func TestNewS3Validation(t *testing.T) {
	if _, err := NewS3(S3Config{Endpoint: "https://x.r2.cloudflarestorage.com/bucket", Bucket: "b", AccessKey: "k", SecretKey: "s"}); err == nil {
		t.Fatal("endpoint dengan nama bucket harus ditolak")
	}
	if _, err := NewS3(S3Config{Endpoint: "x.r2.cloudflarestorage.com", Bucket: "b"}); err == nil {
		t.Fatal("kunci kosong harus ditolak")
	}
	if _, err := NewS3(S3Config{Endpoint: "abc.r2.cloudflarestorage.com", Bucket: "b", AccessKey: "k", SecretKey: "s"}); err != nil {
		t.Fatal(err)
	}
}
