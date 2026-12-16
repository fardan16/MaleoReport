# MaleoReport API

Backend REST API untuk pelaporan dan pemantauan kondisi infrastruktur serta fasilitas umum di Sulawesi Tengah.

## Stack

- Go + Chi (`chi/v5`, `cors`)
- PostgreSQL 16 (`pgx/v5` + `database/sql` connection pooling)
- JWT (`golang-jwt/jwt/v5`) + `bcrypt`
- Excelize (`excelize/v2`) untuk export laporan `.xlsx`
- Docker & Docker Compose

## Menjalankan Proyek

```bash
docker compose up -d postgres
cp .env.example .env
go run ./cmd/api
```

Server berjalan di `http://localhost:8080` dan otomatis menyajikan halaman web dari `../frontend` sekaligus REST API di `/api/v1`. Skema 6 tabel dan data awal (`migrations/001` sampai `004`) dijalankan otomatis saat startup.

## Akun Demo

- Admin (`ADM-SLT-01`): `admin@maleoreport.id` / `admin123`
- Warga: `warga@maleoreport.id` / `warga123`
- 12 Tim OPD (password semua akun OPD: `petugas123`):
  - Kota Palu: `petugas.palu@maleoreport.id` (Dinas PU), `petugas.pju.palu@maleoreport.id` (Disperkim PJU), `dlh.palu@maleoreport.id` (DLH), `dispar.palu@maleoreport.id` (Dinas Pariwisata)
  - Kab. Sigi: `petugas.sigi@maleoreport.id` (Dinas PUTR), `dishub.sigi@maleoreport.id` (Dishub PJU), `dlh.sigi@maleoreport.id` (DLH), `dispar.sigi@maleoreport.id` (Dinas Pariwisata)
  - Kab. Donggala: `petugas.donggala@maleoreport.id` (Dinas PUPR), `dishub.donggala@maleoreport.id` (Dishub PJU), `dlh.donggala@maleoreport.id` (DLH), `dispar.donggala@maleoreport.id` (Dinas Pariwisata)

## Skema Tabel (6 Tabel Relasional)

1. `regencies` - 13 kabupaten/kota Sulawesi Tengah beserta kode grup dan koordinat pusat
2. `users` - akun `warga` (NIK 16 digit), `petugas` (`PTG-KODE-NN`, wilayah, bidang kategori, status aktif, lokasi, terakhir aktif), dan `admin` (`ADM-SLT-01`)
3. `categories` - kategori fasilitas umum
4. `reports` - laporan warga (kode tiket, wajib 1-3 foto & koordinat, OPD tertugas, status, rating & ulasan)
5. `report_logs` - riwayat perubahan status beserta foto dokumentasi tindak lanjut
6. `rating_appeals` - pengajuan banding rating oleh OPD (wajib alasan & 1-3 foto) dan keputusan admin

## Endpoint Utama (`/api/v1`)

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| GET | `/health` | Publik | Status server dan pool database |
| POST | `/api/v1/auth/register` | Publik | Registrasi warga (validasi struktur NIK 16 digit) |
| POST | `/api/v1/auth/login` | Publik | Login dan dapatkan JWT |
| GET/PUT | `/api/v1/auth/me` | Auth | Profil & ringkasan aktivitas pengguna |
| PUT | `/api/v1/auth/password` | Auth | Ganti password |
| GET | `/api/v1/categories`, `/regencies` | Publik | Daftar master kategori & 13 kab/kota Sulteng |
| POST/PUT/DELETE | `/api/v1/categories/{id}`, `/regencies/{id}` | Admin | Kelola master data |
| GET | `/api/v1/reports` | Publik | Daftar laporan (filter `status`, `category_id`, `regency_id`, `month`, `year`, `search`) |
| GET | `/api/v1/reports/track/{ticketCode}` | Publik | Lacak laporan, foto, lokasi, riwayat, rating & banding |
| GET | `/api/v1/reports/mine` | Auth | Laporan milik pelapor |
| GET | `/api/v1/reports/assigned` | Petugas | Daftar tugas tim OPD |
| GET | `/api/v1/reports/assigned/monthly` | Petugas | Rekap bulanan tim OPD (filter bulan & tahun) |
| GET | `/api/v1/reports/assigned/export/excel` | Petugas | Export rekap bulanan OPD ke `.xlsx` |
| POST | `/api/v1/reports` | Auth | Buat laporan (ACID, wajib 1-3 foto & koordinat) |
| PUT/DELETE | `/api/v1/reports/{id}` | Pemilik/Admin | Ubah/hapus laporan (warga hanya saat `pending`) |
| POST | `/api/v1/reports/{id}/photo` | Pemilik (`pending`) | Tambah foto bukti pelapor (maks. 3) |
| PATCH | `/api/v1/reports/{id}/status` | Petugas/Admin | Ubah status + penugasan + foto lapangan (ACID; admin dilarang unggah foto; `resolved` wajib 1-3 foto) |
| POST | `/api/v1/reports/{id}/rating` | Pelapor | Beri rating 1-5 & ulasan (bintang 1-3 wajib alasan min. 15 karakter) |
| POST | `/api/v1/reports/{id}/appeal` | Petugas | Ajukan banding rating (wajib alasan & 1-3 foto) |
| GET/POST/PATCH | `/api/v1/admin/staff` | Admin | Kinerja 12 OPD, tambah akun OPD baru, aktif/nonaktifkan |
| GET | `/api/v1/admin/staff/nearest` | Admin | Filter OPD wilayah & bidang kategori yang cocok, urut jarak terdekat (Haversine km) |
| GET/PATCH | `/api/v1/admin/appeals` | Admin | Daftar & tinjau banding rating |
| GET | `/api/v1/reports/export` | Admin | Export rekap laporan dalam format JSON |
| GET | `/api/v1/reports/export/excel` | Admin | Export rekap laporan & kinerja OPD dalam format Excel (`.xlsx`, 2 sheet) |
| GET | `/api/v1/stats` | Publik | Ringkasan jumlah laporan per status dan wilayah |

## Testing

```bash
go test ./...
# Pastikan PostgreSQL Docker aktif sebelum menjalankan integration test:
go test -tags=integration ./internal/handler -run TestLiveEndToEnd
```

Untuk uji lewat Postman, import file di folder `postman/` (`MaleoReport.postman_collection.json` dan `MaleoReport.postman_environment.json`).
