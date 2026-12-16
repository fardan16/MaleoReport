# MaleoReport

Portal pengaduan infrastruktur dan fasilitas umum untuk wilayah Sulawesi Tengah. Proyek ini terdiri dari backend REST API (`backend/`) dan antarmuka web (`frontend/`).

## Tech Stack

- **Backend:** Go, Chi (`chi/v5`), PostgreSQL 16 (`pgx/v5`), JWT (`jwt/v5`), `bcrypt`, Excelize (`excelize/v2`)
- **Frontend:** HTML5, Tailwind CSS, Vanilla JS, Leaflet + OpenStreetMap
- **Infrastruktur & Testing:** Docker Compose, Go Integration Test, Postman

## Fitur Utama

- **Publik:** pantau statistik aduan, filter laporan (status, wilayah, kategori, bulan, tahun), pagination 10 data per halaman, dan lacak tiket beserta foto bukti & riwayat status.
- **Warga:** registrasi wajib NIK 16 digit valid, kirim aduan dengan titik lokasi peta/GPS + 1–3 foto bukti, beri rating 1–5 & ulasan setelah penanganan selesai/ditolak.
- **Admin Dinas:** verifikasi aduan (tanpa mengubah foto bukti pelapor), penyaluran cerdas sesuai wilayah & bidang kategori (otomatis jika 1 OPD cocok, pilihan urut jarak terdekat Haversine jika >1 kantor), pantau kinerja & status online 12 OPD Pasigala, tinjau banding rating, kelola master data, serta export Excel (`.xlsx`) dan JSON.
- **Tim OPD:** tangani tugas wilayah & bidangnya, unggah foto bukti penyelesaian, lihat rekap bulanan + export Excel pribadi, serta ajukan banding rating ke Admin.

## Prasyarat

- Go `1.22+`
- Docker Desktop / Docker Compose

## Struktur Proyek

```text
MaleoReport/
├── backend/     # REST API, migrasi SQL, koleksi Postman (lihat backend/README.md)
└── frontend/    # Web client HTML/JS/Tailwind/Leaflet (lihat frontend/README.md)
```

Dokumentasi detail:
- [Dokumentasi Backend & Daftar Endpoint API](backend/README.md)
- [Dokumentasi Frontend](frontend/README.md)

## Menjalankan Proyek

1. Clone repository ini:

```bash
git clone https://github.com/fardan16/MaleoReport.git
cd MaleoReport
```

2. Jalankan PostgreSQL melalui Docker:

```bash
cd backend
docker compose up -d postgres
```

3. Salin konfigurasi environment dan jalankan server:

```bash
cp .env.example .env    # Windows CMD: copy .env.example .env
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`, melayani REST API di `/api/v1` sekaligus halaman web dari `../frontend`. Migrasi skema (6 tabel relasional) serta data awal 13 kabupaten/kota Sulawesi Tengah dan 12 OPD wilayah Pasigala (Kota Palu, Kab. Sigi, Kab. Donggala) dijalankan otomatis saat startup.

## Panduan Mencoba Aplikasi (`http://localhost:8080`)

1. **Publik & Lacak Tiket:** Buka `http://localhost:8080`, lihat daftar aduan/filter, lalu coba menu **Lacak Tiket** dengan kode `MLR-2026-0001` atau `MLR-2026-0004`.
2. **Warga:** Klik **Masuk**, pilih tombol demo **Warga** (atau daftar baru dengan NIK 16 digit), lalu buka **Buat Aduan** — pilih kategori, wilayah, titik lokasi di peta, unggah 1–3 foto, dan kirim.
3. **Admin Dinas:** Keluar lalu masuk sebagai **Admin** (`ADM-SLT-01`). Buka **Panel Admin** → klik **Kelola** pada laporan berstatus *Menunggu* (misal `MLR-2026-0003`) untuk melihat penugasan otomatis sesuai wilayah & bidang kategori, lalu simpan keputusan.
4. **Tim OPD:** Keluar lalu masuk sebagai **Petugas (OPD)** (`petugas.palu@maleoreport.id` / `petugas123`). Buka **Tugas Saya**, ubah status ke *Dikerjakan* lalu *Selesai* (wajib unggah foto bukti), dan cek tab **Rekap Bulanan** + **Export Excel**.

## Reset Database ke Kondisi Awal

Jika ingin membersihkan seluruh data uji coba dan kembali ke data bawaan:

```bash
cd backend
docker compose down -v
docker compose up -d postgres
go run ./cmd/api
```

## Akun Demo

- Admin (`ADM-SLT-01`): `admin@maleoreport.id` / `admin123`
- Warga: `warga@maleoreport.id` / `warga123`
- Tim OPD (12 instansi di Palu, Sigi, Donggala — contoh `PTG-PAL-01` Dinas PU Kota Palu): `petugas.palu@maleoreport.id` / `petugas123`

## Pengujian

```bash
cd backend
go test ./...
go test -tags=integration ./internal/handler -run TestLiveEndToEnd
```

Untuk pengujian API lewat Postman, import `backend/postman/MaleoReport.postman_collection.json` dan `backend/postman/MaleoReport.postman_environment.json`.
