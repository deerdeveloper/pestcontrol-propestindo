/// Label cadangan tipe kunjungan. Nama utama diambil dari data master di server
/// (`visit_type_name`), jadi tipe baru seperti "Rutin Harian" tampil tanpa update aplikasi.
const visitTypes = {
  'routine_daily': 'Rutin Harian',
  'routine_monthly': 'Rutin Bulanan',
  'routine_biweekly': 'Rutin Dua Mingguan',
  'emergency': 'Kunjungan Darurat',
  'initial_inspection': 'Inspeksi Awal',
};
const visitStatus = {
  'scheduled': 'Terjadwal',
  'in_progress': 'Sedang dikerjakan',
  'pending_review': 'Menunggu review',
  'revision': 'Perlu revisi',
  'published': 'Terbit',
  'cancelled': 'Dibatalkan',
};
const levels = {'none': 'Nihil', 'low': 'Rendah', 'medium': 'Sedang', 'high': 'Tinggi'};
const categories = {
  'sanitation': 'Sanitasi',
  'exclusion': 'Penutupan Akses',
  'storage': 'Penyimpanan',
  'habitual': 'Kebiasaan',
};
const stationStatus = {'ok': 'OK', 'check': 'Periksa', 'replace': 'Ganti'};
const consumption = {'none': 'Tidak ada aktivitas', 'partial': 'Dimakan sebagian', 'total': 'Habis total'};

/// Nama tipe kunjungan dari data kunjungan (API) dengan cadangan label bawaan.
String visitTypeName(Map v) => (v['visit_type_name'] as String?) ?? visitTypes[v['visit_type']] ?? (v['visit_type'] as String? ?? '-');
