package api

import (
	"context"

	"github.com/propestindo/pestcontrol/internal/auth"
	"github.com/propestindo/pestcontrol/internal/httpx"
)

// regionScope mengembalikan daftar wilayah yang boleh dilihat pengguna.
// nil berarti tanpa batas (semua wilayah): admin, super admin, dan supervisor tanpa wilayah.
// Supervisor yang diberi wilayah hanya melihat lokasi (dan kunjungannya) di wilayah tersebut;
// lokasi yang belum diberi wilayah tidak terlihat olehnya.
func (s *Server) regionScope(ctx context.Context, u auth.User) ([]string, error) {
	if !u.Is(auth.RoleSupervisor) {
		return nil, nil
	}
	var ids []string
	err := s.db.QueryRow(ctx, `SELECT coalesce(array_agg(region_id::text), '{}') FROM user_regions WHERE user_id::text = $1`, u.ID).Scan(&ids)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return ids, nil
}

// inScope: apakah lokasi di wilayah regionID boleh dilihat pengguna.
func (s *Server) inScope(ctx context.Context, u auth.User, regionID *string) (bool, error) {
	scope, err := s.regionScope(ctx, u)
	if err != nil || scope == nil {
		return err == nil, err
	}
	if regionID == nil {
		return false, nil
	}
	for _, id := range scope {
		if id == *regionID {
			return true, nil
		}
	}
	return false, nil
}

// checkSiteScope memastikan lokasi berada di wilayah pengguna (untuk membuat/mengubah kunjungan).
func (s *Server) checkSiteScope(ctx context.Context, u auth.User, siteID *string) error {
	if siteID == nil {
		return nil
	}
	var region *string
	if err := s.db.QueryRow(ctx, `SELECT region_id::text FROM sites WHERE id::text = $1`, *siteID).Scan(&region); err != nil {
		return err
	}
	ok, err := s.inScope(ctx, u, region)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.E(403, "lokasi ini di luar wilayah Anda")
	}
	return nil
}

// canSee = canView ditambah pembatasan wilayah supervisor.
func (s *Server) canSee(ctx context.Context, u auth.User, v visitInfo) (bool, error) {
	if !canView(u, v) {
		return false, nil
	}
	return s.inScope(ctx, u, v.RegionID)
}
