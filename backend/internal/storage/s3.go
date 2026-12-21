package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Config berisi pengaturan object storage S3-compatible.
type S3Config struct {
	Endpoint  string // mis. https://<account_id>.r2.cloudflarestorage.com, https://s3.ap-southeast-1.amazonaws.com
	Region    string // R2: auto
	Bucket    string
	AccessKey string
	SecretKey string
	Prefix    string // folder di dalam bucket, opsional (mis. propestindo/)
	PathStyle bool   // true untuk MinIO/sebagian penyedia; R2 dan AWS bisa false
}

// S3 menyimpan file di bucket S3-compatible. File tetap privat: aplikasi mengambilnya
// lewat API (dengan cek hak akses), bukan lewat URL publik bucket.
type S3 struct {
	c       *minio.Client
	bucket  string
	prefix  string
	timeout time.Duration
	// Fallback dipakai saat membaca/menghapus file lama yang belum disalin dari disk lokal.
	Fallback *Local
}

func NewS3(cfg S3Config) (*S3, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID, dan S3_SECRET_ACCESS_KEY wajib diisi untuk STORAGE_DRIVER=s3")
	}
	ep := cfg.Endpoint
	if !strings.Contains(ep, "://") {
		ep = "https://" + ep
	}
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("S3_ENDPOINT tidak valid: %q", cfg.Endpoint)
	}
	if u.Path != "" && u.Path != "/" {
		return nil, fmt.Errorf("S3_ENDPOINT cukup alamat server tanpa nama bucket/folder, mis. https://<account_id>.r2.cloudflarestorage.com")
	}
	lookup := minio.BucketLookupAuto
	if cfg.PathStyle {
		lookup = minio.BucketLookupPath
	}
	region := cfg.Region
	if region == "" {
		region = "auto"
	}
	c, err := minio.New(u.Host, &minio.Options{
		Creds:        credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:       u.Scheme == "https",
		Region:       region,
		BucketLookup: lookup,
	})
	if err != nil {
		return nil, err
	}
	prefix := strings.Trim(cfg.Prefix, "/")
	if prefix != "" {
		prefix += "/"
	}
	return &S3{c: c, bucket: cfg.Bucket, prefix: prefix, timeout: 2 * time.Minute}, nil
}

func (s *S3) Describe() string {
	return fmt.Sprintf("S3 bucket %s/%s (%s)", s.bucket, s.prefix, s.c.EndpointURL().Host)
}

func (s *S3) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), s.timeout)
}

// Check memastikan bucket bisa diakses (dipanggil saat start).
func (s *S3) Check(ctx context.Context) error {
	key := s.prefix + ".propestindo-check"
	if _, err := s.c.PutObject(ctx, s.bucket, key, strings.NewReader("ok"), 2, minio.PutObjectOptions{ContentType: "text/plain"}); err != nil {
		return fmt.Errorf("tidak bisa menulis ke bucket %s: %w", s.bucket, err)
	}
	return s.c.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

func (s *S3) Save(dir, ext string, r io.Reader) (string, error) {
	key, err := newKey(dir, ext)
	if err != nil {
		return "", err
	}
	return key, s.Put(key, r)
}

// Put menulis file dengan path relatif tertentu (dipakai juga saat menyalin dari disk lokal).
func (s *S3) Put(key string, r io.Reader) error {
	key, err := cleanKey(key)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(r) // file kecil (foto, TTD, PDF); ukuran pasti menghindari multipart
	if err != nil {
		return err
	}
	ct := mime.TypeByExtension(path.Ext(key))
	if ct == "" {
		ct = "application/octet-stream"
	}
	ctx, cancel := s.ctx()
	defer cancel()
	_, err = s.c.PutObject(ctx, s.bucket, s.prefix+key, bytes.NewReader(b), int64(len(b)), minio.PutObjectOptions{ContentType: ct})
	return err
}

// Exists memeriksa apakah file sudah ada di bucket.
func (s *S3) Exists(key string) (bool, error) {
	key, err := cleanKey(key)
	if err != nil {
		return false, err
	}
	ctx, cancel := s.ctx()
	defer cancel()
	_, err = s.c.StatObject(ctx, s.bucket, s.prefix+key, minio.StatObjectOptions{})
	if isNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func (s *S3) Open(p string) (io.ReadCloser, error) {
	key, err := cleanKey(p)
	if err != nil {
		return nil, err
	}
	ctx, cancel := s.ctx()
	defer cancel()
	obj, err := s.c.GetObject(ctx, s.bucket, s.prefix+key, minio.GetObjectOptions{})
	if err == nil {
		// GetObject malas; baca langsung supaya error (mis. tidak ada) terlihat di sini.
		var b []byte
		b, err = io.ReadAll(obj)
		obj.Close()
		if err == nil {
			return io.NopCloser(bytes.NewReader(b)), nil
		}
	}
	if isNotFound(err) {
		if s.Fallback != nil {
			return s.Fallback.Open(key)
		}
		return nil, ErrNotFound
	}
	return nil, err
}

func (s *S3) Remove(p string) error {
	key, err := cleanKey(p)
	if err != nil {
		return err
	}
	ctx, cancel := s.ctx()
	defer cancel()
	if err := s.c.RemoveObject(ctx, s.bucket, s.prefix+key, minio.RemoveObjectOptions{}); err != nil && !isNotFound(err) {
		return err
	}
	if s.Fallback != nil {
		return s.Fallback.Remove(key)
	}
	return nil
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	code := minio.ToErrorResponse(err).Code
	return code == "NoSuchKey" || code == "NotFound" || minio.ToErrorResponse(err).StatusCode == 404
}

// CopyLocal menyalin semua file dari disk lokal ke bucket (file yang sudah ada dilewati).
// Dipakai sekali saat pindah dari STORAGE_DRIVER=local ke s3.
func CopyLocal(local Local, s *S3, logf func(string, ...any)) (copied, skipped int, err error) {
	err = local.Walk(func(key, abs string) error {
		ok, err := s.Exists(key)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if ok {
			skipped++
			return nil
		}
		f, err := local.Open(key)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := s.Put(key, f); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		copied++
		if copied%50 == 0 {
			logf("  %d file tersalin...", copied)
		}
		return nil
	})
	return copied, skipped, err
}
