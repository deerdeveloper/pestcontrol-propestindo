# Penyimpanan file: disk lokal atau S3 / Cloudflare R2

Foto temuan, tanda tangan, dan PDF laporan bisa disimpan di:

| `STORAGE_DRIVER` | Lokasi | Catatan |
| --- | --- | --- |
| `local` (bawaan) | Folder `STORAGE_DIR` di server | Paling sederhana; ikut backup disk server |
| `s3` | Bucket S3-compatible: **Cloudflare R2**, AWS S3, Wasabi, Backblaze B2, DigitalOcean Spaces, MinIO, IDCloudHost, dll. | Disk server tidak penuh, file aman bila server rusak |

File di bucket tetap **privat**. Aplikasi mengambilnya lewat API dengan cek hak akses
(pelanggan hanya bisa melihat laporannya sendiri), jadi bucket **jangan** dibuat publik.

## Pengaturan (file env, mis. `/etc/propestindo/propestindo.env`)

```env
STORAGE_DRIVER=s3
S3_ENDPOINT=https://<account_id>.r2.cloudflarestorage.com
S3_REGION=auto
S3_BUCKET=propestindo
S3_ACCESS_KEY_ID=xxxxxxxx
S3_SECRET_ACCESS_KEY=xxxxxxxx
# opsional
S3_PREFIX=            # folder di dalam bucket, mis. produksi/
S3_PATH_STYLE=false   # true untuk MinIO / penyedia yang butuh path-style
STORAGE_DIR=/var/lib/propestindo/storage   # tetap diisi: file lama dibaca dari sini sampai disalin
```

Contoh endpoint lain:

- AWS S3: `S3_ENDPOINT=https://s3.ap-southeast-3.amazonaws.com`, `S3_REGION=ap-southeast-3`
- MinIO sendiri: `S3_ENDPOINT=http://192.168.1.10:9000`, `S3_REGION=us-east-1`, `S3_PATH_STYLE=true`
- Wasabi: `S3_ENDPOINT=https://s3.ap-southeast-1.wasabisys.com`, `S3_REGION=ap-southeast-1`

Saat start, server mencoba menulis dan menghapus file uji kecil di bucket. Kalau kunci atau
nama bucket salah, server berhenti dengan pesan yang jelas di log (`journalctl -u propestindo`).

## Membuat bucket di Cloudflare R2

1. Dashboard Cloudflare → **R2 Object Storage** → **Create bucket**, mis. `propestindo`
   (lokasi: Asia-Pacific). Biarkan akses publik **mati**.
2. R2 → **Manage API tokens** → **Create API token**, izin **Object Read & Write**,
   batasi ke bucket `propestindo`.
3. Salin **Access Key ID**, **Secret Access Key**, dan endpoint
   `https://<account_id>.r2.cloudflarestorage.com` ke file env di atas.

## Pindah dari disk lokal ke R2/S3 (server yang sudah berjalan)

1. Isi pengaturan `S3_*` dan ubah `STORAGE_DRIVER=s3` di file env.
2. Salin file lama ke bucket (aman diulang; file yang sudah ada dilewati):

   ```bash
   sudo -u propestindo bash -c 'set -a; . /etc/propestindo/propestindo.env; /opt/propestindo/bin/pestcontrol-api -copy-storage'
   ```

3. Restart service: `sudo systemctl restart propestindo`.

Database tidak perlu diubah karena path file sama untuk kedua driver. Selama masa pindah,
file yang belum ada di bucket otomatis dibaca dari `STORAGE_DIR`. Setelah salin selesai dan
semua foto/PDF terbuka normal, folder lama boleh diarsipkan.

Untuk kembali ke disk lokal, salin isi bucket ke `STORAGE_DIR` (mis. dengan `rclone`) lalu set
`STORAGE_DRIVER=local`.
