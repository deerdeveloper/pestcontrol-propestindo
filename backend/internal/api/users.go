package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/propestindo/pestcontrol/internal/auth"
	"github.com/propestindo/pestcontrol/internal/httpx"
)

const userCols = `id, email, name, phone, role, technician_code, customer_id, active, created_at,
	(SELECT coalesce(array_agg(ur.region_id), '{}') FROM user_regions ur WHERE ur.user_id = id) AS region_ids`

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var u auth.User
	var hash string
	var cid *string
	var active bool
	err := s.db.QueryRow(r.Context(), `SELECT id, role, customer_id, password_hash, active FROM users WHERE lower(email) = lower($1)`,
		strings.TrimSpace(in.Email)).Scan(&u.ID, &u.Role, &cid, &hash, &active)
	if err != nil || !active || !auth.CheckPassword(hash, in.Password) {
		return httpx.E(http.StatusUnauthorized, "email atau password salah")
	}
	if cid != nil {
		u.CustomerID = *cid
	}
	token, exp, err := s.auth.Issue(u)
	if err != nil {
		return err
	}
	var profile []byte
	if err := s.db.QueryRow(r.Context(), `SELECT to_jsonb(t) FROM (SELECT `+userCols+` FROM users WHERE id=$1) t`, u.ID).Scan(&profile); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"token": token, "expires_at": exp, "user": rawJSON(profile)})
	return nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	u := auth.FromContext(r.Context())
	var out []byte
	err := s.db.QueryRow(r.Context(), `SELECT to_jsonb(t) || jsonb_build_object('customer_name', c.name)
		FROM (SELECT `+userCols+` FROM users WHERE id=$1) t LEFT JOIN customers c ON c.id = t.customer_id`, u.ID).Scan(&out)
	if err != nil {
		return err
	}
	httpx.RawJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	// Supervisor perlu daftar teknisi untuk menjadwalkan kunjungan, tapi tidak boleh melihat akun lain.
	if !auth.FromContext(r.Context()).Is(auth.RoleSuperAdmin, auth.RoleAdmin) && r.URL.Query().Get("role") != auth.RoleTechnician {
		return httpx.ErrForbidden
	}
	var out []byte
	err := s.db.QueryRow(r.Context(), `SELECT coalesce(jsonb_agg(to_jsonb(t) ORDER BY t.name), '[]') FROM (
		SELECT `+userCols+` FROM users WHERE deleted_at IS NULL AND ($1 = '' OR role = $1) AND ($2 = '' OR customer_id::text = $2)) t`,
		r.URL.Query().Get("role"), r.URL.Query().Get("customer_id")).Scan(&out)
	if err != nil {
		return err
	}
	httpx.RawJSON(w, http.StatusOK, out)
	return nil
}

type userInput struct {
	Email          *string `json:"email"`
	Password       *string `json:"password"`
	Name           *string `json:"name"`
	Phone          *string `json:"phone"`
	Role           *string `json:"role"`
	TechnicianCode *string `json:"technician_code"`
	CustomerID     *string `json:"customer_id"`
	Active         *bool   `json:"active"`
	// RegionIDs hanya untuk supervisor: kosong = semua wilayah. nil = tidak diubah.
	RegionIDs *[]string `json:"region_ids"`
}

// setRegions menyimpan wilayah supervisor. Peran selain supervisor selalu tanpa wilayah.
func setRegions(ctx context.Context, tx pgx.Tx, userID string, in userInput) error {
	var role string
	if err := tx.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, userID).Scan(&role); err != nil {
		return err
	}
	if role != auth.RoleSupervisor {
		_, err := tx.Exec(ctx, `DELETE FROM user_regions WHERE user_id = $1`, userID)
		return err
	}
	if in.RegionIDs == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_regions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO user_regions (user_id, region_id) SELECT $1, unnest($2::uuid[]) ON CONFLICT DO NOTHING`,
		userID, *in.RegionIDs)
	return err
}

func (s *Server) writeUser(w http.ResponseWriter, ctx context.Context, tx pgx.Tx, id string, status int) error {
	var out []byte
	if err := tx.QueryRow(ctx, `SELECT to_jsonb(t) FROM (SELECT `+userCols+` FROM users WHERE id = $1) t`, id).Scan(&out); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	httpx.RawJSON(w, status, out)
	return nil
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Email == nil || in.Name == nil || in.Role == nil || in.Password == nil || len(*in.Password) < 8 {
		return httpx.E(http.StatusBadRequest, "email, nama, peran, dan password (minimal 8 karakter) wajib diisi")
	}
	if *in.Role == auth.RoleSuperAdmin && !auth.FromContext(r.Context()).Is(auth.RoleSuperAdmin) {
		return httpx.ErrForbidden
	}
	hash, err := auth.HashPassword(*in.Password)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO users (email, password_hash, name, phone, role, technician_code, customer_id)
		VALUES (lower($1), $2, $3, $4, $5, $6, $7) RETURNING id`,
		*in.Email, hash, *in.Name, in.Phone, *in.Role, in.TechnicianCode, in.CustomerID).Scan(&id)
	if err != nil {
		return err
	}
	if err := setRegions(r.Context(), tx, id, in); err != nil {
		return err
	}
	return s.writeUser(w, r.Context(), tx, id, http.StatusCreated)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Role != nil && *in.Role == auth.RoleSuperAdmin && !auth.FromContext(r.Context()).Is(auth.RoleSuperAdmin) {
		return httpx.ErrForbidden
	}
	var hash *string
	if in.Password != nil {
		if len(*in.Password) < 8 {
			return httpx.E(http.StatusBadRequest, "password minimal 8 karakter")
		}
		h, err := auth.HashPassword(*in.Password)
		if err != nil {
			return err
		}
		hash = &h
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `UPDATE users SET
		email = coalesce(lower($2), email), password_hash = coalesce($3, password_hash), name = coalesce($4, name),
		phone = coalesce($5, phone), role = coalesce($6, role), technician_code = coalesce($7, technician_code),
		customer_id = coalesce($8, customer_id), active = coalesce($9, active), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL RETURNING id`,
		chi.URLParam(r, "id"), in.Email, hash, in.Name, in.Phone, in.Role, in.TechnicianCode, in.CustomerID, in.Active).Scan(&id)
	if err != nil {
		return err
	}
	if err := setRegions(r.Context(), tx, id, in); err != nil {
		return err
	}
	return s.writeUser(w, r.Context(), tx, id, http.StatusOK)
}
