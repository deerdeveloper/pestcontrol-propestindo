package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/propestindo/pestcontrol/internal/auth"
)

// addUser membuat pengguna baru dengan peran tertentu dan mengembalikan id + token login.
func (e *testEnv) addUser(role string) (string, string) {
	e.t.Helper()
	email := role + "-" + uuid.NewString()[:8] + "@test.local"
	hash, _ := auth.HashPassword("rahasia123")
	var id string
	var cid any
	if role == auth.RoleCustomer {
		cid = e.ids["customer"]
	}
	if err := e.pool.QueryRow(context.Background(), `INSERT INTO users (email, password_hash, name, role, customer_id)
		VALUES ($1, $2, 'Uji', $3, $4) RETURNING id`, email, hash, role, cid).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	var login struct{ Token string }
	saved := e.token
	e.token = ""
	e.json(http.MethodPost, "/api/auth/login", map[string]string{"email": email, "password": "rahasia123"}, http.StatusOK, &login)
	e.token = saved
	return id, login.Token
}

func (e *testEnv) as(token string) *testEnv { c := *e; c.token = token; return &c }

func TestDeleteUserRules(t *testing.T) {
	e := newTestEnv(t)
	superID, superTok := e.addUser(auth.RoleSuperAdmin)
	super2ID, _ := e.addUser(auth.RoleSuperAdmin)
	adminID, adminTok := e.addUser(auth.RoleAdmin)
	admin2ID, _ := e.addUser(auth.RoleAdmin)
	supID, _ := e.addUser(auth.RoleSupervisor)

	admin := e.as(adminTok)
	admin.json(http.MethodDelete, "/api/users/"+superID, nil, http.StatusForbidden, nil)
	admin.json(http.MethodDelete, "/api/users/"+admin2ID, nil, http.StatusForbidden, nil)
	admin.json(http.MethodDelete, "/api/users/"+adminID, nil, http.StatusBadRequest, nil)
	admin.json(http.MethodDelete, "/api/users/"+supID, nil, http.StatusOK, nil)

	// Teknisi punya kunjungan terjadwal: kunjungan dilepas, bukan ikut terhapus.
	var res struct {
		UnassignedVisits int `json:"unassigned_visits"`
	}
	admin.json(http.MethodDelete, "/api/users/"+e.ids["tech"], nil, http.StatusOK, &res)
	if res.UnassignedVisits != 1 {
		t.Fatalf("unassigned_visits %d, ingin 1", res.UnassignedVisits)
	}

	super := e.as(superTok)
	super.json(http.MethodDelete, "/api/users/"+superID, nil, http.StatusBadRequest, nil)
	super.json(http.MethodDelete, "/api/users/"+super2ID, nil, http.StatusOK, nil)
	super.json(http.MethodDelete, "/api/users/"+adminID, nil, http.StatusOK, nil)
	super.json(http.MethodDelete, "/api/users/"+adminID, nil, http.StatusNotFound, nil)

	var users []struct{ ID string }
	super.json(http.MethodGet, "/api/users", nil, http.StatusOK, &users)
	for _, u := range users {
		if u.ID == adminID || u.ID == supID {
			t.Fatalf("pengguna terhapus masih muncul di daftar")
		}
	}
}

func TestDeleteVisitNeedsReason(t *testing.T) {
	e := newTestEnv(t)
	base := "/api/visits/" + e.visit
	e.json(http.MethodPost, base+"/start", map[string]any{}, http.StatusOK, nil)
	e.upload(base+"/signatures", map[string]string{"signer_role": "technician", "signer_name": "Teknisi"}, http.StatusCreated)
	e.json(http.MethodDelete, base, map[string]string{"reason": "salah input"}, http.StatusForbidden, nil) // teknisi tidak boleh

	_, adminTok := e.addUser(auth.RoleAdmin)
	admin := e.as(adminTok)
	admin.json(http.MethodDelete, base, map[string]string{"reason": " "}, http.StatusBadRequest, nil)
	admin.json(http.MethodDelete, base, map[string]string{"reason": "jadwal dobel, salah input"}, http.StatusNoContent, nil)
	admin.json(http.MethodGet, base, nil, http.StatusNotFound, nil)
	var n int
	e.pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_logs WHERE entity = 'visits' AND action = 'delete'
		AND entity_id = $1 AND detail->>'reason' = 'jadwal dobel, salah input'`, e.visit).Scan(&n)
	if n != 1 {
		t.Fatal("alasan hapus tidak tercatat di audit log")
	}
}

func TestDeleteCustomerWithVisits(t *testing.T) {
	e := newTestEnv(t)
	base := "/api/visits/" + e.visit
	e.json(http.MethodPost, base+"/start", map[string]any{}, http.StatusOK, nil)
	e.json(http.MethodPut, base+"/report", map[string]any{"findings": []any{}}, http.StatusOK, nil)
	e.addUser(auth.RoleCustomer)

	_, adminTok := e.addUser(auth.RoleAdmin)
	admin := e.as(adminTok)
	var impact struct{ Visits, Users int }
	admin.json(http.MethodGet, "/api/master/customers/"+e.ids["customer"]+"/delete-impact", nil, http.StatusOK, &impact)
	if impact.Visits != 1 || impact.Users != 1 {
		t.Fatalf("dampak hapus %+v", impact)
	}
	admin.json(http.MethodDelete, "/api/master/customers/"+e.ids["customer"], nil, http.StatusNoContent, nil)
	admin.json(http.MethodGet, base, nil, http.StatusNotFound, nil)
}

func TestVisitTypesMasterAndCounts(t *testing.T) {
	e := newTestEnv(t)
	_, adminTok := e.addUser(auth.RoleAdmin)
	admin := e.as(adminTok)
	var vt struct{ Code string }
	admin.json(http.MethodPost, "/api/master/visit-types", map[string]any{"name_id": "Rutin Mingguan Uji " + uuid.NewString()[:4], "name_en": "Weekly"}, http.StatusCreated, &vt)
	if vt.Code == "" {
		t.Fatal("kode tipe kosong")
	}
	var doc struct {
		Visit struct {
			ID   string
			Name string `json:"visit_type_name"`
		}
	}
	admin.json(http.MethodPost, "/api/visits", map[string]any{"site_id": e.ids["site"], "visit_type": "routine_daily", "scheduled_date": "2026-12-21"}, http.StatusCreated, &doc)
	if doc.Visit.Name != "Rutin Harian" {
		t.Fatalf("nama tipe %q", doc.Visit.Name)
	}
	admin.json(http.MethodPost, "/api/visits", map[string]any{"site_id": e.ids["site"], "visit_type": "tidak_ada", "scheduled_date": "2026-12-21"}, http.StatusBadRequest, nil)

	// Jumlah temuan tersimpan dan muncul di grafik tren.
	base := "/api/visits/" + e.visit
	var pest string
	e.pool.QueryRow(context.Background(), `SELECT id FROM pest_types LIMIT 1`).Scan(&pest)
	e.json(http.MethodPost, base+"/start", map[string]any{}, http.StatusOK, nil)
	e.json(http.MethodPut, base+"/report", map[string]any{"findings": []any{
		map[string]any{"pest_type_id": pest, "level": "low", "pest_count": 7},
		map[string]any{"pest_type_id": pest, "level": "low", "pest_count": 3},
	}}, http.StatusOK, nil)
	e.upload(base+"/signatures", map[string]string{"signer_role": "technician", "signer_name": "Teknisi"}, http.StatusCreated)
	e.json(http.MethodPost, base+"/submit", nil, http.StatusOK, nil)
	var trend struct {
		Visits []struct {
			Seq           int
			FindingsTotal int `json:"findings_total"`
		}
	}
	admin.json(http.MethodGet, "/api/trend?site_id="+e.ids["site"], nil, http.StatusOK, &trend)
	if len(trend.Visits) != 1 || trend.Visits[0].FindingsTotal != 10 || trend.Visits[0].Seq != 1 {
		t.Fatalf("tren %+v", trend)
	}
}
