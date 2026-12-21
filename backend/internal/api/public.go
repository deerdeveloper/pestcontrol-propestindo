package api

// API publik untuk situs utama (WordPress). Hanya data ringkas yang aman ditampilkan ke publik:
// angka statistik, tren bulanan, hama yang paling sering ditangani, wilayah layanan, aktivitas
// terbaru tanpa nama pelanggan, dan nama klien yang sudah setuju ditampilkan.
// Semua endpoint butuh kunci API (header X-API-Key atau ?key=) yang dibuat super admin.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/propestindo/pestcontrol/internal/auth"
	"github.com/propestindo/pestcontrol/internal/httpx"
)

const (
	settingPublicOrigins = "public_api_origins"
	settingCheckinRadius = "checkin_radius_m"
	publicCacheTTL       = 5 * time.Minute
)

func hashKey(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:])
}

// publicCache menyimpan jawaban API publik beberapa menit supaya server kecil (Orange Pi)
// tidak terbebani bila situs utama ramai.
type publicCache struct {
	mu       sync.Mutex
	entries  map[string]cacheEntry
	origins  []string
	originAt time.Time
}

type cacheEntry struct {
	body []byte
	at   time.Time
}

var pubCache = &publicCache{entries: map[string]cacheEntry{}}

func (c *publicCache) get(k string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[k]
	if !ok || time.Since(e.at) > publicCacheTTL {
		return nil, false
	}
	return e.body, true
}

func (c *publicCache) put(k string, b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[k] = cacheEntry{body: b, at: time.Now()}
}

func (c *publicCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]cacheEntry{}
	c.originAt = time.Time{}
}

// publicOrigins adalah domain situs utama yang boleh memanggil API dari browser (CORS).
// Kosong = semua domain ("*"), karena tetap butuh kunci API.
func (s *Server) publicOrigins(ctx context.Context) []string {
	pubCache.mu.Lock()
	if time.Since(pubCache.originAt) < time.Minute {
		o := pubCache.origins
		pubCache.mu.Unlock()
		return o
	}
	pubCache.mu.Unlock()
	var list []string
	var raw []byte
	if err := s.db.QueryRow(ctx, `SELECT value FROM app_settings WHERE key = $1`, settingPublicOrigins).Scan(&raw); err == nil {
		_ = json.Unmarshal(raw, &list)
	}
	pubCache.mu.Lock()
	pubCache.origins, pubCache.originAt = list, time.Now()
	pubCache.mu.Unlock()
	return list
}

// publicCORS menangani CORS untuk /api/public/ (dipanggil dari middleware cors).
func (s *Server) publicCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return
	}
	list := s.publicOrigins(r.Context())
	ok := len(list) == 0
	for _, o := range list {
		if strings.EqualFold(strings.TrimRight(o, "/"), origin) {
			ok = true
		}
	}
	if !ok {
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Add("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Headers", "X-API-Key, Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Max-Age", "86400")
}

// requireAPIKey memeriksa kunci API situs utama.
func (s *Server) requireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.URL.Query().Get("key")
		}
		var id string
		if key != "" {
			_ = s.db.QueryRow(r.Context(), `UPDATE public_api_keys SET last_used_at = now()
				WHERE key_hash = $1 AND revoked_at IS NULL RETURNING id`, hashKey(key)).Scan(&id)
		}
		if id == "" {
			httpx.JSON(w, http.StatusUnauthorized, httpx.E(0, "kunci API tidak valid atau sudah dicabut"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// cachedJSON menjalankan query yang menghasilkan JSON, dengan cache.
func (s *Server) cachedJSON(w http.ResponseWriter, r *http.Request, key, sql string, args ...any) error {
	b, ok := pubCache.get(key)
	if !ok {
		if err := s.db.QueryRow(r.Context(), sql, args...).Scan(&b); err != nil {
			return err
		}
		pubCache.put(key, b)
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	httpx.RawJSON(w, http.StatusOK, b)
	return nil
}

func limitParam(r *http.Request, def, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// Laporan yang dihitung sebagai "pekerjaan selesai" adalah laporan yang sudah terbit.
const publicStatsSQL = `SELECT jsonb_build_object(
	'since_year', 1995,
	'years_experience', extract(year FROM current_date)::int - 1995,
	'visits_completed', (SELECT count(*) FROM visits WHERE status = 'published'),
	'visits_completed_this_year', (SELECT count(*) FROM visits WHERE status = 'published' AND date_trunc('year', scheduled_date) = date_trunc('year', current_date)),
	'visits_completed_this_month', (SELECT count(*) FROM visits WHERE status = 'published' AND date_trunc('month', scheduled_date) = date_trunc('month', current_date)),
	'visits_scheduled_next_30_days', (SELECT count(*) FROM visits WHERE status IN ('scheduled','in_progress') AND scheduled_date BETWEEN current_date AND current_date + 30),
	'active_clients', (SELECT count(*) FROM customers WHERE active),
	'active_sites', (SELECT count(*) FROM sites WHERE active),
	'technicians', (SELECT count(*) FROM users WHERE role = 'technician' AND active AND deleted_at IS NULL),
	'regions', (SELECT count(*) FROM regions WHERE active),
	'stations_monitored', (SELECT count(*) FROM stations WHERE active),
	'treatments_done', (SELECT count(*) FROM report_treatments t JOIN visit_reports r ON r.id = t.report_id JOIN visits v ON v.id = r.visit_id WHERE v.status = 'published'),
	'pests_found', (SELECT coalesce(sum(f.pest_count), 0) FROM report_findings f JOIN visit_reports r ON r.id = f.report_id JOIN visits v ON v.id = r.visit_id WHERE v.status = 'published'),
	'recommendations_done', (SELECT count(*) FROM report_recommendations rc JOIN visit_reports r ON r.id = rc.report_id JOIN visits v ON v.id = r.visit_id WHERE v.status = 'published' AND rc.customer_status = 'done'),
	'updated_at', now()
)`

func (s *Server) publicStats(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "stats", publicStatsSQL)
}

// publicMonthly: jumlah kunjungan selesai per bulan, 12 bulan terakhir (untuk grafik).
func (s *Server) publicMonthly(w http.ResponseWriter, r *http.Request) error {
	months := limitParam(r, 12, 36)
	return s.cachedJSON(w, r, "monthly:"+strconv.Itoa(months), `
		SELECT coalesce(jsonb_agg(jsonb_build_object('month', to_char(m, 'YYYY-MM'), 'visits_completed', coalesce(n, 0)) ORDER BY m), '[]')
		FROM generate_series(date_trunc('month', current_date) - make_interval(months => $1::int - 1), date_trunc('month', current_date), '1 month') m
		LEFT JOIN (SELECT date_trunc('month', scheduled_date) mm, count(*) n FROM visits WHERE status = 'published' GROUP BY 1) x ON x.mm = m`, months)
}

// publicPests: hama yang paling sering ditangani (12 bulan terakhir).
func (s *Server) publicPests(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "pests", `
		SELECT coalesce(jsonb_agg(x ORDER BY x.findings DESC), '[]') FROM (
			SELECT p.name_id, p.name_en, p.pest_group, count(*) AS findings, coalesce(sum(f.pest_count), 0) AS total_count
			FROM report_findings f JOIN pest_types p ON p.id = f.pest_type_id
			JOIN visit_reports r ON r.id = f.report_id JOIN visits v ON v.id = r.visit_id
			WHERE v.status = 'published' AND v.scheduled_date >= current_date - 365 AND f.level <> 'none'
			GROUP BY p.name_id, p.name_en, p.pest_group) x`)
}

// publicRegions: wilayah layanan dan jumlah lokasi aktif di tiap wilayah.
func (s *Server) publicRegions(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "regions", `
		SELECT coalesce(jsonb_agg(x ORDER BY x.name), '[]') FROM (
			SELECT g.name, (SELECT count(*) FROM sites s WHERE s.region_id = g.id AND s.active) AS active_sites,
			       (SELECT count(*) FROM visits v JOIN sites s ON s.id = v.site_id WHERE s.region_id = g.id AND v.status = 'published') AS visits_completed
			FROM regions g WHERE g.active) x`)
}

// publicActivity: pekerjaan yang baru selesai, tanpa nama pelanggan atau alamat.
// Hanya tanggal, wilayah, jenis bangunan, tipe kunjungan, hama, dan metode.
func (s *Server) publicActivity(w http.ResponseWriter, r *http.Request) error {
	n := limitParam(r, 10, 50)
	return s.cachedJSON(w, r, "activity:"+strconv.Itoa(n), `
		SELECT coalesce(jsonb_agg(x ORDER BY x.date DESC), '[]') FROM (
			SELECT v.scheduled_date AS date, g.name AS region, b.name AS building_type,
			       coalesce(vt.name_id, v.visit_type) AS visit_type,
			       (SELECT coalesce(jsonb_agg(DISTINCT p.name_id), '[]') FROM report_findings f JOIN pest_types p ON p.id = f.pest_type_id
			        WHERE f.report_id = r.id AND f.level <> 'none') AS pests,
			       (SELECT coalesce(jsonb_agg(DISTINCT m.name_id), '[]') FROM report_treatments t JOIN treatment_methods m ON m.id = t.method_id
			        WHERE t.report_id = r.id) AS methods
			FROM visits v JOIN visit_reports r ON r.visit_id = v.id JOIN sites s ON s.id = v.site_id
			LEFT JOIN regions g ON g.id = s.region_id LEFT JOIN building_types b ON b.id = s.building_type_id
			LEFT JOIN visit_types vt ON vt.code = v.visit_type
			WHERE v.status = 'published' ORDER BY v.scheduled_date DESC, r.published_at DESC LIMIT $1) x`, n)
}

// publicClients: nama pelanggan yang setuju ditampilkan di situs utama.
func (s *Server) publicClients(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "clients", `
		SELECT coalesce(jsonb_agg(jsonb_build_object('name', c.name,
			'building_types', (SELECT coalesce(jsonb_agg(DISTINCT b.name), '[]') FROM sites s JOIN building_types b ON b.id = s.building_type_id WHERE s.customer_id = c.id))
			ORDER BY c.name), '[]')
		FROM customers c WHERE c.active AND c.show_on_website`)
}

// publicServices: tipe kunjungan, metode pengendalian, dan jenis hama yang dilayani.
func (s *Server) publicServices(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "services", `SELECT jsonb_build_object(
		'visit_types', (SELECT coalesce(jsonb_agg(jsonb_build_object('name_id', name_id, 'name_en', name_en) ORDER BY sort_order, name_id), '[]') FROM visit_types WHERE active),
		'treatment_methods', (SELECT coalesce(jsonb_agg(jsonb_build_object('name_id', name_id, 'name_en', name_en) ORDER BY name_id), '[]') FROM treatment_methods WHERE active),
		'pest_types', (SELECT coalesce(jsonb_agg(jsonb_build_object('name_id', name_id, 'name_en', name_en, 'group', pest_group) ORDER BY name_id), '[]') FROM pest_types WHERE active))`)
}

// publicSummary menggabungkan semuanya dalam satu panggilan (paling mudah untuk WordPress).
func (s *Server) publicSummary(w http.ResponseWriter, r *http.Request) error {
	return s.cachedJSON(w, r, "summary", `SELECT jsonb_build_object(
		'stats', (`+publicStatsSQL+`),
		'monthly', (SELECT coalesce(jsonb_agg(jsonb_build_object('month', to_char(m, 'YYYY-MM'), 'visits_completed', coalesce(n, 0)) ORDER BY m), '[]')
			FROM generate_series(date_trunc('month', current_date) - interval '11 months', date_trunc('month', current_date), '1 month') m
			LEFT JOIN (SELECT date_trunc('month', scheduled_date) mm, count(*) n FROM visits WHERE status = 'published' GROUP BY 1) x ON x.mm = m),
		'top_pests', (SELECT coalesce(jsonb_agg(x ORDER BY x.findings DESC), '[]') FROM (
			SELECT p.name_id, p.name_en, count(*) AS findings FROM report_findings f JOIN pest_types p ON p.id = f.pest_type_id
			JOIN visit_reports r ON r.id = f.report_id JOIN visits v ON v.id = r.visit_id
			WHERE v.status = 'published' AND v.scheduled_date >= current_date - 365 AND f.level <> 'none'
			GROUP BY p.name_id, p.name_en ORDER BY count(*) DESC LIMIT 5) x),
		'regions', (SELECT coalesce(jsonb_agg(name ORDER BY name), '[]') FROM regions WHERE active),
		'clients', (SELECT coalesce(jsonb_agg(name ORDER BY name), '[]') FROM customers WHERE active AND show_on_website))`)
}

// ===== Pengelolaan kunci API & domain (super admin) =====

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) error {
	var out []byte
	err := s.db.QueryRow(r.Context(), `SELECT jsonb_build_object(
		'keys', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', id, 'name', name, 'prefix', prefix, 'created_at', created_at,
			'last_used_at', last_used_at) ORDER BY created_at DESC), '[]') FROM public_api_keys WHERE revoked_at IS NULL),
		'origins', coalesce((SELECT value FROM app_settings WHERE key = $1), '[]'))`, settingPublicOrigins).Scan(&out)
	if err != nil {
		return err
	}
	httpx.RawJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return httpx.E(http.StatusBadRequest, "nama kunci wajib diisi, mis. Situs utama WordPress")
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	key := "ppk_" + hex.EncodeToString(b)
	var id string
	if err := s.db.QueryRow(r.Context(), `INSERT INTO public_api_keys (name, key_hash, prefix, created_by) VALUES ($1, $2, $3, $4) RETURNING id`,
		in.Name, hashKey(key), key[:10], auth.FromContext(r.Context()).ID).Scan(&id); err != nil {
		return err
	}
	s.audit(r, "create", "public_api_keys", id, map[string]string{"name": in.Name})
	// Kunci asli hanya dikirim sekali ini.
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id, "name": in.Name, "key": key})
	return nil
}

func (s *Server) revokeAPIKey(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	tag, err := s.db.Exec(r.Context(), `UPDATE public_api_keys SET revoked_at = now() WHERE id::text = $1 AND revoked_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	s.audit(r, "revoke", "public_api_keys", id, nil)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) saveSetting(r *http.Request, key string, v any) error {
	b, _ := json.Marshal(v)
	_, err := s.db.Exec(r.Context(), `INSERT INTO app_settings (key, value, updated_by, updated_at) VALUES ($1, $2, $3, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		key, b, auth.FromContext(r.Context()).ID)
	return err
}

func (s *Server) savePublicOrigins(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Origins []string `json:"origins"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var clean []string
	for _, o := range in.Origins {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o == "" {
			continue
		}
		if !strings.HasPrefix(o, "http://") && !strings.HasPrefix(o, "https://") {
			return httpx.E(http.StatusBadRequest, "domain harus diawali https:// atau http://, mis. https://propestindo.co.id")
		}
		clean = append(clean, o)
	}
	if clean == nil {
		clean = []string{}
	}
	if err := s.saveSetting(r, settingPublicOrigins, clean); err != nil {
		return err
	}
	pubCache.reset()
	s.audit(r, "update_settings", "public_api", "", clean)
	return s.listAPIKeys(w, r)
}

// ===== Radius check-in =====

const defaultCheckinRadius = 200

func (s *Server) checkinRadius(ctx context.Context) int {
	var n int
	if err := s.db.QueryRow(ctx, `SELECT (value #>> '{}')::int FROM app_settings WHERE key = $1`, settingCheckinRadius).Scan(&n); err != nil || n <= 0 {
		return defaultCheckinRadius
	}
	return n
}

func (s *Server) getCheckinSettings(w http.ResponseWriter, r *http.Request) error {
	httpx.JSON(w, http.StatusOK, map[string]int{"radius_m": s.checkinRadius(r.Context())})
	return nil
}

func (s *Server) saveCheckinSettings(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RadiusM int `json:"radius_m"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.RadiusM < 10 || in.RadiusM > 50000 {
		return httpx.E(http.StatusBadRequest, "radius harus antara 10 dan 50.000 meter")
	}
	if err := s.saveSetting(r, settingCheckinRadius, in.RadiusM); err != nil {
		return err
	}
	s.audit(r, "update_settings", "checkin", "", in)
	return s.getCheckinSettings(w, r)
}
