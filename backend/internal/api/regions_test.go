package api

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/propestindo/pestcontrol/internal/auth"
)

func TestSupervisorRegions(t *testing.T) {
	e := newTestEnv(t)
	_, adminTok := e.addUser(auth.RoleAdmin)
	admin := e.as(adminTok)

	// Dua wilayah; lokasi uji masuk wilayah A, lokasi kedua di wilayah B.
	var regA, regB struct{ ID string }
	admin.json(http.MethodPost, "/api/master/regions", map[string]any{"name": "Cirebon " + uuid.NewString()[:4]}, http.StatusCreated, &regA)
	admin.json(http.MethodPost, "/api/master/regions", map[string]any{"name": "Bekasi " + uuid.NewString()[:4]}, http.StatusCreated, &regB)
	admin.json(http.MethodPatch, "/api/master/sites/"+e.ids["site"], map[string]any{"region_id": regA.ID}, http.StatusOK, nil)
	var siteB struct{ ID string }
	admin.json(http.MethodPost, "/api/master/sites", map[string]any{"customer_id": e.ids["customer"], "name": "Lokasi B", "address": "Jl. B", "region_id": regB.ID}, http.StatusCreated, &siteB)
	var visitB struct{ Visit struct{ ID string } }
	admin.json(http.MethodPost, "/api/visits", map[string]any{"site_id": siteB.ID, "visit_type": "routine_monthly", "scheduled_date": "2026-12-21"}, http.StatusCreated, &visitB)

	// Supervisor wilayah A
	supID, supTok := e.addUser(auth.RoleSupervisor)
	var u struct {
		RegionIDs []string `json:"region_ids"`
	}
	admin.json(http.MethodPatch, "/api/users/"+supID, map[string]any{"region_ids": []string{regA.ID}}, http.StatusOK, &u)
	if len(u.RegionIDs) != 1 {
		t.Fatalf("region_ids %v", u.RegionIDs)
	}
	sup := e.as(supTok)
	var list []struct{ ID string }
	sup.json(http.MethodGet, "/api/visits", nil, http.StatusOK, &list)
	if len(list) != 1 || list[0].ID != e.visit {
		t.Fatalf("supervisor wilayah A melihat %d kunjungan", len(list))
	}
	sup.json(http.MethodGet, "/api/users?role=technician", nil, http.StatusOK, nil)
	sup.json(http.MethodGet, "/api/users", nil, http.StatusForbidden, nil)
	sup.json(http.MethodGet, "/api/visits/"+visitB.Visit.ID, nil, http.StatusNotFound, nil)
	sup.json(http.MethodPatch, "/api/visits/"+visitB.Visit.ID, map[string]any{"notes": "x"}, http.StatusNotFound, nil)
	sup.json(http.MethodPost, "/api/visits", map[string]any{"site_id": siteB.ID, "visit_type": "routine_monthly", "scheduled_date": "2026-12-21"}, http.StatusForbidden, nil)
	sup.json(http.MethodGet, "/api/master/sites/"+siteB.ID, nil, http.StatusNotFound, nil)
	var sites []struct{ ID string }
	sup.json(http.MethodGet, "/api/master/sites", nil, http.StatusOK, &sites)
	if len(sites) != 1 {
		t.Fatalf("supervisor melihat %d lokasi", len(sites))
	}

	// Wilayah yang masih dipakai tidak bisa dihapus.
	admin.json(http.MethodDelete, "/api/master/regions/"+regA.ID, nil, http.StatusConflict, nil)

	// Tanpa wilayah = lihat semua.
	admin.json(http.MethodPatch, "/api/users/"+supID, map[string]any{"region_ids": []string{}}, http.StatusOK, nil)
	sup.json(http.MethodGet, "/api/visits?customer_id="+e.ids["customer"], nil, http.StatusOK, &list)
	if len(list) != 2 {
		t.Fatalf("supervisor tanpa wilayah melihat %d kunjungan, ingin 2", len(list))
	}
}
