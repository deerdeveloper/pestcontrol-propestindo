-- 2026-12: wilayah. Lokasi pelanggan bisa diberi wilayah, dan supervisor bisa dibatasi ke
-- satu atau beberapa wilayah. Supervisor tanpa wilayah tetap melihat semua data.
CREATE TABLE regions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Wilayah yang masih dipakai lokasi atau supervisor tidak bisa dihapus (RESTRICT),
-- supaya supervisor tidak tiba-tiba melihat semua data.
ALTER TABLE sites ADD COLUMN region_id UUID REFERENCES regions(id) ON DELETE RESTRICT;
CREATE INDEX ON sites(region_id);

CREATE TABLE user_regions (
    user_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    region_id UUID NOT NULL REFERENCES regions(id) ON DELETE RESTRICT,
    PRIMARY KEY (user_id, region_id)
);
