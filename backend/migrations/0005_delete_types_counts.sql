-- 2026-12: hapus data (pengguna, kunjungan, pelanggan), master tipe kunjungan,
-- dan jumlah temuan (angka) supaya bisa dibuat grafik per kunjungan.

-- ===== Master tipe kunjungan =====
-- visits.visit_type tetap menyimpan kode teks (kompatibel dengan aplikasi HP versi lama),
-- tapi sekarang wajib ada di tabel master ini.
CREATE TABLE visit_types (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       TEXT NOT NULL UNIQUE DEFAULT ('vt_' || substr(md5(gen_random_uuid()::text), 1, 8)),
    name_id    TEXT NOT NULL UNIQUE,
    name_en    TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 100,
    active     BOOLEAN NOT NULL DEFAULT TRUE
);
INSERT INTO visit_types (code, name_id, name_en, sort_order) VALUES
('routine_daily',      'Rutin Harian',       'Daily Routine',      5),
('routine_monthly',    'Rutin Bulanan',      'Monthly Routine',    10),
('routine_biweekly',   'Rutin Dua Mingguan', 'Bi-weekly Routine',  20),
('emergency',          'Kunjungan Darurat',  'Emergency Visit',    30),
('initial_inspection', 'Inspeksi Awal',      'Initial Inspection', 40);

ALTER TABLE visits DROP CONSTRAINT IF EXISTS visits_visit_type_check;
ALTER TABLE visits ADD CONSTRAINT visits_visit_type_fkey
    FOREIGN KEY (visit_type) REFERENCES visit_types(code) ON UPDATE CASCADE;

-- ===== Jumlah temuan (angka) =====
ALTER TABLE report_findings ADD COLUMN pest_count INT CHECK (pest_count >= 0);
ALTER TABLE report_station_checks ADD COLUMN catch_count INT CHECK (catch_count >= 0);

-- ===== Hapus pengguna =====
-- Pengguna dihapus secara "soft delete" (deleted_at) supaya laporan lama tetap utuh
-- (nama teknisi, penerbit laporan). Email dibebaskan agar bisa dipakai lagi.
ALTER TABLE users ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE audit_logs DROP CONSTRAINT IF EXISTS audit_logs_user_id_fkey;
ALTER TABLE audit_logs ADD CONSTRAINT audit_logs_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE app_settings DROP CONSTRAINT IF EXISTS app_settings_updated_by_fkey;
ALTER TABLE app_settings ADD CONSTRAINT app_settings_updated_by_fkey
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE visit_reports DROP CONSTRAINT IF EXISTS visit_reports_published_by_fkey;
ALTER TABLE visit_reports ADD CONSTRAINT visit_reports_published_by_fkey
    FOREIGN KEY (published_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE visits DROP CONSTRAINT IF EXISTS visits_technician_id_fkey;
ALTER TABLE visits ADD CONSTRAINT visits_technician_id_fkey
    FOREIGN KEY (technician_id) REFERENCES users(id) ON DELETE SET NULL;

-- report_document: nama tipe kunjungan dari master, jumlah temuan, jumlah tangkapan.
CREATE OR REPLACE FUNCTION report_document(p_visit_id UUID) RETURNS JSONB
LANGUAGE sql STABLE AS $$
SELECT jsonb_build_object(
  'visit', jsonb_build_object(
      'id', v.id, 'visit_type', v.visit_type,
      'visit_type_name', coalesce(vt.name_id, v.visit_type), 'visit_type_name_en', coalesce(vt.name_en, v.visit_type),
      'scheduled_date', v.scheduled_date,
      'status', v.status, 'notes', v.notes, 'technician_id', v.technician_id),
  'customer', jsonb_build_object('id', c.id, 'name', c.name),
  'site', jsonb_build_object('id', s.id, 'name', s.name, 'address', s.address,
      'latitude', s.latitude, 'longitude', s.longitude),
  'technician', CASE WHEN u.id IS NULL THEN NULL ELSE
      jsonb_build_object('id', u.id, 'name', u.name, 'code', u.technician_code) END,
  'pic', (SELECT jsonb_build_object('name', sc.name, 'phone', sc.phone, 'email', sc.email)
          FROM site_contacts sc WHERE sc.site_id = s.id ORDER BY sc.is_primary DESC, sc.name LIMIT 1),
  'report', CASE WHEN r.id IS NULL THEN NULL ELSE jsonb_build_object(
      'id', r.id, 'report_no', r.report_no, 'started_at', r.started_at, 'finished_at', r.finished_at,
      'checkin_lat', r.checkin_lat, 'checkin_lng', r.checkin_lng, 'pic_name', r.pic_name,
      'general_notes', r.general_notes, 'review_notes', r.review_notes,
      'submitted_at', r.submitted_at, 'published_at', r.published_at, 'has_pdf', r.pdf_path IS NOT NULL,
      'findings', (SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', f.id, 'pest_type_id', f.pest_type_id, 'pest_name_id', p.name_id, 'pest_name_en', p.name_en,
            'pest_icon', p.icon, 'area_id', f.area_id, 'area_name', coalesce(a.name, f.area_text),
            'area_text', f.area_text, 'level', f.level, 'pest_count', f.pest_count, 'is_active', f.is_active, 'remarks', f.remarks,
            'attachments', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', at.id, 'caption', at.caption)
                             ORDER BY at.created_at), '[]') FROM attachments at
                             WHERE at.owner_type = 'finding' AND at.owner_id = f.id)
          ) ORDER BY f.sort_order), '[]')
          FROM report_findings f JOIN pest_types p ON p.id = f.pest_type_id
          LEFT JOIN areas a ON a.id = f.area_id WHERE f.report_id = r.id),
      'treatments', (SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', t.id, 'method_id', t.method_id, 'method_name_id', m.name_id, 'method_name_en', m.name_en,
            'area_id', t.area_id, 'area_name', coalesce(a.name, t.area_text), 'area_text', t.area_text,
            'chemical_id', t.chemical_id, 'chemical_name', ch.trade_name, 'active_ingredient', ch.active_ingredient,
            'dose_text', t.dose_text, 'quantity_used', t.quantity_used, 'equipment', t.equipment
          ) ORDER BY t.sort_order), '[]')
          FROM report_treatments t JOIN treatment_methods m ON m.id = t.method_id
          LEFT JOIN areas a ON a.id = t.area_id LEFT JOIN chemicals ch ON ch.id = t.chemical_id
          WHERE t.report_id = r.id),
      'recommendations', (SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', rc.id, 'category', rc.category, 'risk_finding', rc.risk_finding,
            'recommendation', rc.recommendation, 'customer_status', rc.customer_status,
            'customer_note', rc.customer_note,
            'attachments', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', at.id, 'caption', at.caption)
                             ORDER BY at.created_at), '[]') FROM attachments at
                             WHERE at.owner_type = 'recommendation' AND at.owner_id = rc.id)
          ) ORDER BY rc.sort_order), '[]')
          FROM report_recommendations rc WHERE rc.report_id = r.id),
      'station_checks', (SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', sc.id, 'station_id', sc.station_id, 'station_code', st.code, 'equipment_type', et.name,
            'area_name', a.name, 'status', sc.status, 'bait_consumption', sc.bait_consumption, 'catch_count', sc.catch_count, 'finding', sc.finding
          ) ORDER BY st.code), '[]')
          FROM report_station_checks sc JOIN stations st ON st.id = sc.station_id
          JOIN equipment_types et ON et.id = st.equipment_type_id LEFT JOIN areas a ON a.id = st.area_id
          WHERE sc.report_id = r.id),
      'attachments', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', at.id, 'caption', at.caption)
                       ORDER BY at.created_at), '[]') FROM attachments at
                       WHERE at.report_id = r.id AND at.owner_type = 'report'),
      'signatures', (SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', sg.id, 'signer_role', sg.signer_role, 'signer_name', sg.signer_name, 'signed_at', sg.signed_at
          )), '[]') FROM signatures sg WHERE sg.report_id = r.id)
  ) END
)
FROM visits v
JOIN sites s ON s.id = v.site_id
JOIN customers c ON c.id = s.customer_id
LEFT JOIN users u ON u.id = v.technician_id
LEFT JOIN visit_types vt ON vt.code = v.visit_type
LEFT JOIN visit_reports r ON r.visit_id = v.id
WHERE v.id = p_visit_id
$$;
