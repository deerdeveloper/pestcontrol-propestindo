# API publik untuk situs utama (WordPress)

API ini dipakai situs utama perusahaan (dibuat vendor lain dengan WordPress) untuk menampilkan
aktivitas layanan dari sistem laporan kunjungan, misalnya angka statistik, grafik kunjungan per bulan,
hama yang paling sering ditangani, dan daftar pekerjaan terbaru.

## Data apa saja yang dibagikan

Prinsipnya hanya data ringkasan yang aman ditampilkan ke publik.

| Endpoint | Isi | Cocok untuk |
| --- | --- | --- |
| `GET /summary` | Gabungan stats, monthly (12 bulan), top_pests (5), regions, clients | Satu panggilan untuk seluruh halaman |
| `GET /stats` | Angka total: kunjungan selesai, tahun ini, bulan ini, terjadwal 30 hari, klien aktif, lokasi aktif, teknisi, wilayah, temuan hama, alat monitoring, tahun berdiri | Counter "angka kami" |
| `GET /monthly?limit=12` | Jumlah kunjungan selesai per bulan (maks 36 bulan) | Grafik batang/garis |
| `GET /pests?limit=10` | Hama yang paling sering ditemukan 12 bulan terakhir (jumlah temuan dan total ekor) | Grafik/daftar hama |
| `GET /regions` | Wilayah layanan + jumlah lokasi aktif dan kunjungan selesai | Peta/daftar area layanan |
| `GET /activity?limit=10` | Pekerjaan terbaru TANPA nama pelanggan/alamat: tanggal, wilayah, jenis bangunan, tipe kunjungan, hama, metode (maks 50) | Feed "pekerjaan terbaru" |
| `GET /clients` | Nama pelanggan yang diizinkan tampil + jenis bangunannya | Logo/daftar klien |
| `GET /services` | Tipe kunjungan, metode pengendalian, jenis hama yang dilayani | Halaman layanan |

Yang **tidak pernah** dikirim: nama/alamat/kontak pelanggan (kecuali pelanggan yang dicentang
"Tampilkan di situs utama"), nama teknisi, foto, tanda tangan, PDF laporan, koordinat lokasi.

Pelanggan baru muncul di `/clients` hanya kalau admin menyalakan **Tampilkan di situs utama**
di form pelanggan (Pelanggan & lokasi → ubah pelanggan). Bawaannya mati.

Semua endpoint hanya membaca data laporan yang sudah **terbit**. Hasilnya di-cache 5 menit di server.

## Alamat dan kunci

- Alamat dasar: `https://<domain-server>/api/public/v1`
- Kunci API dibuat oleh super admin di menu **Sistem & update → Integrasi situs utama → Buat kunci API**.
  Kunci hanya ditampilkan sekali; simpan di WordPress. Kunci bisa dicabut kapan saja dari menu yang sama.
- Kirim kunci di header `X-API-Key: ppk_...` (disarankan) atau parameter `?key=ppk_...`.
- Tanpa kunci atau kunci dicabut → `401`.

### CORS

Jika situs memanggil API langsung dari browser (JavaScript), isi domain situs di
**Domain yang boleh memanggil dari browser** (mis. `https://propestindo.co.id`). Kosong = semua domain boleh.
Namun **disarankan memanggil dari server WordPress (PHP)** supaya kunci tidak terlihat oleh pengunjung.

## Contoh respons

`GET /stats`

```json
{
  "since_year": 1995, "years_experience": 31,
  "visits_completed": 1250, "visits_completed_this_year": 410, "visits_completed_this_month": 38,
  "visits_scheduled_next_30_days": 64,
  "active_clients": 42, "active_sites": 57, "technicians": 12, "regions": 2,
  "pests_found": 3120, "stations_monitored": 860,
  "treatments_done": 980, "recommendations_done": 210,
  "updated_at": "2026-12-21T05:52:53+00:00"
}
```

`GET /activity?limit=2`

```json
[
  {"date": "2026-12-07", "region": "Cirebon", "building_type": "Pabrik", "visit_type": "Rutin Bulanan",
   "pests": ["Kecoa", "Lalat", "Tikus"], "methods": ["Spraying"]},
  {"date": "2026-11-23", "region": "Bekasi", "building_type": "Restoran", "visit_type": "Rutin Harian",
   "pests": ["Kecoa"], "methods": []}
]
```

`GET /pests?limit=3`

```json
[
  {"name_id": "Kecoa", "name_en": "Cockroach", "pest_group": "Serangga merayap", "findings": 5, "total_count": 33},
  {"name_id": "Tikus", "name_en": "Rodent", "pest_group": "Rodensia", "findings": 5, "total_count": 13}
]
```

## Contoh WordPress (shortcode PHP)

Tempel di plugin kecil atau `functions.php` tema anak. Simpan kunci di `wp-config.php`:

```php
define('PROPESTINDO_API', 'https://domain-server/api/public/v1');
define('PROPESTINDO_KEY', 'ppk_xxxxxxxxxxxxxxxxxxxxxxxx');
```

```php
<?php
// Ambil data dari API Propestindo, di-cache 10 menit di WordPress.
function propestindo_api($path) {
    $cache = 'ppi_' . md5($path);
    $data = get_transient($cache);
    if ($data !== false) return $data;
    $res = wp_remote_get(PROPESTINDO_API . $path, [
        'timeout' => 8,
        'headers' => ['X-API-Key' => PROPESTINDO_KEY],
    ]);
    if (is_wp_error($res) || wp_remote_retrieve_response_code($res) !== 200) return null;
    $data = json_decode(wp_remote_retrieve_body($res), true);
    set_transient($cache, $data, 10 * MINUTE_IN_SECONDS);
    return $data;
}

// [propestindo_stats] → angka ringkasan
add_shortcode('propestindo_stats', function () {
    $s = propestindo_api('/stats');
    if (!$s) return '';
    $items = [
        'Tahun pengalaman'   => $s['years_experience'],
        'Kunjungan selesai'  => $s['visits_completed'],
        'Klien aktif'        => $s['active_clients'],
        'Lokasi dilayani'    => $s['active_sites'],
    ];
    $html = '<div class="ppi-stats">';
    foreach ($items as $label => $n) {
        $html .= '<div><strong>' . esc_html(number_format_i18n($n)) . '</strong><span>' . esc_html($label) . '</span></div>';
    }
    return $html . '</div>';
});

// [propestindo_activity limit="5"] → daftar pekerjaan terbaru (tanpa nama pelanggan)
add_shortcode('propestindo_activity', function ($atts) {
    $a = shortcode_atts(['limit' => 5], $atts);
    $rows = propestindo_api('/activity?limit=' . intval($a['limit']));
    if (!$rows) return '';
    $html = '<ul class="ppi-activity">';
    foreach ($rows as $r) {
        $html .= '<li><b>' . esc_html(date_i18n('j M Y', strtotime($r['date']))) . '</b> · '
            . esc_html($r['visit_type']) . ' di ' . esc_html($r['building_type'] ?: 'lokasi klien')
            . ($r['region'] ? ', ' . esc_html($r['region']) : '')
            . ($r['pests'] ? ' — ' . esc_html(implode(', ', $r['pests'])) : '') . '</li>';
    }
    return $html . '</ul>';
});
```

Untuk grafik, ambil `/monthly` lalu kirim ke library chart (mis. Chart.js) lewat `wp_localize_script`,
atau panggil `/summary` sekali dan pakai semua bagiannya.

## Contoh cURL

```bash
curl -H "X-API-Key: ppk_xxx" https://domain-server/api/public/v1/summary
```
