-- 2026-12: API publik untuk situs utama (WordPress) dan pengaturan radius check-in.

-- Kunci API untuk situs utama. Yang disimpan hanya hash SHA-256; kunci asli ditampilkan sekali saat dibuat.
CREATE TABLE public_api_keys (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL,
    key_hash     TEXT NOT NULL UNIQUE,
    prefix       TEXT NOT NULL,
    created_by   UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ
);

-- Pelanggan yang setuju namanya ditampilkan di situs utama (daftar klien). Bawaan: tidak.
ALTER TABLE customers ADD COLUMN show_on_website BOOLEAN NOT NULL DEFAULT FALSE;

-- Jarak dua titik GPS dalam meter (rumus haversine). NULL bila salah satu titik kosong.
CREATE OR REPLACE FUNCTION geo_distance_m(lat1 DOUBLE PRECISION, lng1 DOUBLE PRECISION, lat2 DOUBLE PRECISION, lng2 DOUBLE PRECISION)
RETURNS DOUBLE PRECISION LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN lat1 IS NULL OR lng1 IS NULL OR lat2 IS NULL OR lng2 IS NULL THEN NULL ELSE
    2 * 6371000 * asin(sqrt(power(sin(radians(lat2 - lat1) / 2), 2)
      + cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2))) END
$$;
