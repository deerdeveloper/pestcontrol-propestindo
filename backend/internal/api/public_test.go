package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/propestindo/pestcontrol/internal/auth"
)

func TestPublicAPI(t *testing.T) {
	e := newTestEnv(t)
	_, superTok := e.addUser(auth.RoleSuperAdmin)
	super := e.as(superTok)

	anon := e.as("")
	anon.json(http.MethodGet, "/api/public/v1/stats", nil, http.StatusUnauthorized, nil)

	var k struct{ ID, Key string }
	super.json(http.MethodPost, "/api/system/public-api/keys", map[string]string{"name": "WordPress"}, http.StatusCreated, &k)
	if !strings.HasPrefix(k.Key, "ppk_") {
		t.Fatalf("kunci %q", k.Key)
	}
	var stats struct {
		ActiveClients int `json:"active_clients"`
	}
	anon.json(http.MethodGet, "/api/public/v1/stats?key="+k.Key, nil, http.StatusOK, &stats)
	if stats.ActiveClients < 1 {
		t.Fatal("active_clients kosong")
	}
	for _, p := range []string{"summary", "monthly", "pests", "regions", "activity", "clients", "services"} {
		anon.json(http.MethodGet, "/api/public/v1/"+p+"?key="+k.Key, nil, http.StatusOK, nil)
	}
	// Klien hanya yang setuju ditampilkan.
	var clients []struct{ Name string }
	pubCache.reset()
	anon.json(http.MethodGet, "/api/public/v1/clients?key="+k.Key, nil, http.StatusOK, &clients)
	for _, c := range clients {
		if c.Name == "PT Uji" {
			t.Fatal("pelanggan yang tidak setuju ikut tampil")
		}
	}
	super.json(http.MethodDelete, "/api/system/public-api/keys/"+k.ID, nil, http.StatusNoContent, nil)
	anon.json(http.MethodGet, "/api/public/v1/stats?key="+k.Key, nil, http.StatusUnauthorized, nil)

	// Radius check-in
	var rad struct {
		RadiusM int `json:"radius_m"`
	}
	super.json(http.MethodPut, "/api/settings/checkin", map[string]int{"radius_m": 300}, http.StatusOK, &rad)
	if rad.RadiusM != 300 {
		t.Fatalf("radius %d", rad.RadiusM)
	}
}
