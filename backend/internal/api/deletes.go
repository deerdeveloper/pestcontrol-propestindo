package api

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/propestindo/pestcontrol/internal/auth"
	"github.com/propestindo/pestcontrol/internal/httpx"
)

// roleRank dipakai untuk aturan hapus pengguna: makin tinggi makin berkuasa.
var roleRank = map[string]int{
	auth.RoleSuperAdmin: 4, auth.RoleAdmin: 3, auth.RoleSupervisor: 2, auth.RoleTechnician: 1, auth.RoleCustomer: 1,
}

// canDeleteUser: super admin boleh menghapus siapa saja (termasuk super admin lain),
// admin hanya pengguna di bawah levelnya. Tidak ada yang boleh menghapus akunnya sendiri.
func canDeleteUser(actor auth.User, targetID, targetRole string) bool {
	if actor.ID == targetID {
		return false
	}
	if actor.Is(auth.RoleSuperAdmin) {
		return true
	}
	return roleRank[actor.Role] > roleRank[targetRole]
}

// deleteUser menghapus akun. Akun tidak dihapus fisik (soft delete) supaya laporan lama
// tetap menampilkan nama teknisi/penerbit. Akun langsung tidak bisa login, hilang dari
// daftar, dan emailnya bisa dipakai lagi untuk akun baru. Kunjungan yang belum selesai
// milik teknisi tersebut dilepas (belum ditugaskan) supaya bisa ditugaskan ke teknisi lain.
func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	actor := auth.FromContext(r.Context())
	var role, email, name string
	err := s.db.QueryRow(r.Context(), `SELECT role, email, name FROM users WHERE id::text = $1 AND deleted_at IS NULL`, id).
		Scan(&role, &email, &name)
	if err != nil {
		return err
	}
	if actor.ID == id {
		return httpx.E(http.StatusBadRequest, "Anda tidak bisa menghapus akun Anda sendiri")
	}
	if !canDeleteUser(actor, id, role) {
		return httpx.E(http.StatusForbidden, "Anda hanya bisa menghapus pengguna dengan level di bawah Anda")
	}

	tx, err := s.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `UPDATE users SET deleted_at = now(), active = false, technician_code = NULL,
		email = 'deleted+' || id::text || '@deleted.invalid', updated_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	tag, err := tx.Exec(r.Context(), `UPDATE visits SET technician_id = NULL, updated_at = now()
		WHERE technician_id = $1 AND status IN ('scheduled','in_progress','revision')`, id)
	if err != nil {
		return err
	}
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	s.audit(r, "delete", "users", id, map[string]any{"email": email, "name": name, "role": role, "unassigned_visits": tag.RowsAffected()})
	httpx.JSON(w, http.StatusOK, map[string]any{"deleted": true, "unassigned_visits": tag.RowsAffected()})
	return nil
}

// deleteVisit menghapus kunjungan beserta laporannya, foto, tanda tangan, dan PDF.
// Alasan penghapusan wajib diisi dan disimpan di audit log bersama salinan isi laporan.
func (s *Server) deleteVisit(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if len([]rune(in.Reason)) < 5 {
		return httpx.E(http.StatusBadRequest, "alasan penghapusan wajib diisi (minimal 5 karakter)")
	}
	id := chi.URLParam(r, "id")
	var doc []byte
	if err := s.db.QueryRow(r.Context(), `SELECT report_document(id) FROM visits WHERE id::text = $1`, id).Scan(&doc); err != nil {
		return err
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	files, err := visitFiles(r.Context(), tx, `v.id::text = $1`, id)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(r.Context(), `DELETE FROM visits WHERE id::text = $1`, id); err != nil {
		return err
	}
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	s.removeFiles(files)
	s.audit(r, "delete", "visits", id, map[string]any{"reason": in.Reason, "document": rawJSON(doc)})
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// visitFiles mengumpulkan path file (foto, tanda tangan, PDF) dari kunjungan yang cocok dengan kondisi `where`
// (alias tabel kunjungan: v, lokasi: s).
func visitFiles(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT f.path FROM visits v JOIN sites s ON s.id = v.site_id JOIN visit_reports r ON r.visit_id = v.id,
		LATERAL (SELECT r.pdf_path AS path
		         UNION ALL SELECT a.file_path FROM attachments a WHERE a.report_id = r.id
		         UNION ALL SELECT g.file_path FROM signatures g WHERE g.report_id = r.id) f
		WHERE f.path IS NOT NULL AND `+where, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Server) removeFiles(paths []string) {
	for _, p := range paths {
		if err := s.store.Remove(p); err != nil {
			log.Printf("hapus file %s gagal: %v", p, err)
		}
	}
}

// deleteCustomerData dipanggil sebelum pelanggan dihapus: semua kunjungan di lokasi pelanggan
// ikut dihapus (beserta laporannya). Lokasi, area, stasiun, kontak, dan akun portal terhapus
// otomatis oleh ON DELETE CASCADE.
func deleteCustomerData(ctx context.Context, tx pgx.Tx, id string) ([]string, error) {
	files, err := visitFiles(ctx, tx, `s.customer_id::text = $1`, id)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `DELETE FROM visits WHERE site_id IN (SELECT id FROM sites WHERE customer_id::text = $1)`, id)
	return files, err
}

// deleteSiteData sama seperti deleteCustomerData, untuk satu lokasi.
func deleteSiteData(ctx context.Context, tx pgx.Tx, id string) ([]string, error) {
	files, err := visitFiles(ctx, tx, `v.site_id::text = $1`, id)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `DELETE FROM visits WHERE site_id::text = $1`, id)
	return files, err
}

// deleteImpact menghitung data yang ikut terhapus bila pelanggan/lokasi dihapus,
// untuk ditampilkan di dialog konfirmasi.
func (s *Server) deleteImpact(w http.ResponseWriter, r *http.Request) error {
	res := chi.URLParam(r, "resource")
	id := chi.URLParam(r, "id")
	var where string
	switch res {
	case "customers":
		where = `s.customer_id::text = $1`
	case "sites":
		where = `s.id::text = $1`
	default:
		return httpx.ErrNotFound
	}
	var out []byte
	err := s.db.QueryRow(r.Context(), `SELECT jsonb_build_object(
		'sites', (SELECT count(*) FROM sites s WHERE `+where+`),
		'visits', (SELECT count(*) FROM visits v JOIN sites s ON s.id = v.site_id WHERE `+where+`),
		'reports', (SELECT count(*) FROM visits v JOIN sites s ON s.id = v.site_id WHERE v.status = 'published' AND `+where+`),
		'users', (SELECT count(*) FROM users u WHERE u.deleted_at IS NULL AND $2 = 'customers' AND u.customer_id::text = $1))`,
		id, res).Scan(&out)
	if err != nil {
		return err
	}
	httpx.RawJSON(w, http.StatusOK, out)
	return nil
}

// siteTrend menghasilkan data grafik jumlah temuan per kunjungan (kunjungan ke-1, ke-2, dst)
// untuk satu lokasi. Staf melihat laporan yang sudah dikirim/terbit; pelanggan hanya yang terbit
// dan hanya lokasinya sendiri.
func (s *Server) siteTrend(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromContext(r.Context())
	siteID := r.URL.Query().Get("site_id")
	if siteID == "" {
		return httpx.E(http.StatusBadRequest, "site_id wajib diisi")
	}
	statuses := []string{"pending_review", "revision", "published"}
	if !u.Is(auth.RoleCustomer) {
		if err := s.checkSiteScope(r.Context(), u, &siteID); err != nil {
			return err
		}
	}
	if u.Is(auth.RoleCustomer) {
		statuses = []string{"published"}
		var ok bool
		if err := s.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM sites WHERE id::text = $1 AND customer_id::text = $2)`,
			siteID, u.CustomerID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.ErrNotFound
		}
	}
	var out []byte
	err := s.db.QueryRow(r.Context(), `
		WITH vs AS (
			SELECT v.id, v.scheduled_date, r.id AS report_id, r.report_no,
			       row_number() OVER (ORDER BY v.scheduled_date, r.started_at, v.id) AS seq
			FROM visits v JOIN visit_reports r ON r.visit_id = v.id
			WHERE v.site_id::text = $1 AND v.status = ANY($2) AND ($3 = '' OR v.scheduled_date >= $3::date)
		)
		SELECT jsonb_build_object(
			'visits', (SELECT coalesce(jsonb_agg(jsonb_build_object(
				'seq', vs.seq, 'visit_id', vs.id, 'date', vs.scheduled_date, 'report_no', vs.report_no,
				'findings_total', (SELECT coalesce(sum(f.pest_count), 0) FROM report_findings f WHERE f.report_id = vs.report_id),
				'catch_total', (SELECT coalesce(sum(c.catch_count), 0) FROM report_station_checks c WHERE c.report_id = vs.report_id),
				'by_pest', (SELECT coalesce(jsonb_object_agg(x.name, x.n), '{}') FROM (
					SELECT p.name_id AS name, sum(coalesce(f.pest_count, 0)) AS n FROM report_findings f
					JOIN pest_types p ON p.id = f.pest_type_id WHERE f.report_id = vs.report_id GROUP BY p.name_id) x)
			) ORDER BY vs.seq), '[]') FROM vs)
		)`, siteID, statuses, r.URL.Query().Get("from")).Scan(&out)
	if err != nil {
		return err
	}
	httpx.RawJSON(w, http.StatusOK, out)
	return nil
}
