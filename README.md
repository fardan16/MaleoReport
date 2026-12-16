# MaleoReport

Portal pengaduan infrastruktur dan fasilitas umum untuk wilayah Sulawesi Tengah. Proyek ini terdiri dari backend REST API (`backend/`) dan antarmuka web (`frontend/`).

## Struktur Proyek

```text
MaleoReport/
├── backend/     # REST API (Go, Chi, PostgreSQL, JWT, Excelize, Docker, Postman)
└── frontend/    # Web client (HTML, Tailwind CSS, Vanilla JS, Leaflet Map)
```

## Menjalankan Proyek

1. Jalankan PostgreSQL melalui Docker:

```bash
cd backend
docker compose up -d postgres
```

2. Salin konfigurasi environment dan jalankan server:

```bash
cp .env.example .env
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`, melayani REST API di `/api/v1` sekaligus halaman web dari `../frontend`. Migrasi skema (6 tabel relasional) serta data awal 13 kabupaten/kota Sulawesi Tengah dan 12 OPD wilayah Pasigala (Kota Palu, Kab. Sigi, Kab. Donggala) dijalankan otomatis saat startup.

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
