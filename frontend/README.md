# MaleoReport Frontend

Antarmuka web (HTML, Tailwind CSS, Leaflet Map, Vanilla JS) yang terhubung ke MaleoReport Backend API.

## Cara Menjalankan

Frontend disajikan otomatis oleh backend di `http://localhost:8080`:

```bash
cd ../backend
go run ./cmd/api
```

Atau jalankan terpisah di port `3000` (request API otomatis diarahkan ke `http://localhost:8080`):

```bash
go run serve.go
```

Catatan: peta interaktif Leaflet menggunakan *tile* OpenStreetMap sehingga membutuhkan koneksi internet di browser untuk memuat gambar peta.

## Fitur per Role

- **Publik:** statistik laporan, filter wilayah/kategori/status/bulan/tahun dengan pagination 10 item per halaman, serta lacak tiket lengkap dengan foto bukti pelapor, foto tindak lanjut OPD, tautan Google Maps, rating, dan status banding.
- **Warga:** registrasi validasi NIK 16 digit, buat aduan (wajib 1-3 foto pratinjau satu-per-satu & pilih titik lokasi GPS/peta), kelola laporan pending, beri rating & ulasan setelah selesai/ditolak, dan profil akun.
- **Tim OPD (`petugas`):** halaman Tugas Saya (pagination 10 item), update status pengerjaan sampai selesai (wajib 1-3 foto bukti selesai), rekap bulanan + export Excel pribadi, pengajuan banding rating, dan profil kinerja.
- **Admin Dinas:** verifikasi & penugasan cerdas sesuai wilayah + bidang kategori (otomatis jika 1 OPD cocok, dropdown urut jarak terdekat jika >1 kantor), pantau kinerja & status online 12 OPD Pasigala, tambah/nonaktifkan tim OPD, tinjau banding rating, kelola master data, serta export Excel (`.xlsx`) dan JSON.
