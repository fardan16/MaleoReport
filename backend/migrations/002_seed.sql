INSERT INTO regencies (code, name, type, center_lat, center_lng) VALUES
    ('PAL', 'Kota Palu', 'kota', -0.8917, 119.8707),
    ('DGL', 'Kabupaten Donggala', 'kabupaten', -0.6795, 119.7420),
    ('SGI', 'Kabupaten Sigi', 'kabupaten', -0.9850, 119.8950),
    ('PRM', 'Kabupaten Parigi Moutong', 'kabupaten', -0.8167, 120.1833),
    ('PSO', 'Kabupaten Poso', 'kabupaten', -1.3959, 120.7524),
    ('TOU', 'Kabupaten Tojo Una-Una', 'kabupaten', -0.8667, 121.5833),
    ('BGG', 'Kabupaten Banggai', 'kabupaten', -0.9516, 122.7875),
    ('BGK', 'Kabupaten Banggai Kepulauan', 'kabupaten', -1.3167, 123.2833),
    ('BGL', 'Kabupaten Banggai Laut', 'kabupaten', -1.5833, 123.5000),
    ('MRW', 'Kabupaten Morowali', 'kabupaten', -2.5500, 121.9667),
    ('MRU', 'Kabupaten Morowali Utara', 'kabupaten', -1.9833, 121.3333),
    ('TLI', 'Kabupaten Tolitoli', 'kabupaten', 1.0386, 120.8178),
    ('BUL', 'Kabupaten Buol', 'kabupaten', 1.1500, 121.4333)
ON CONFLICT (name) DO NOTHING;

INSERT INTO categories (name, description) VALUES
    ('Jalan & Jembatan', 'Jalan berlubang, aspal rusak, dan kerusakan jembatan'),
    ('Lampu Penerangan Jalan', 'PJU padam, tiang miring, atau jaringan lampu rusak'),
    ('Drainase & Banjir', 'Saluran air tersumbat, gorong-gorong rusak, dan genangan'),
    ('Fasilitas Wisata', 'Sarana umum di kawasan destinasi wisata Sulawesi Tengah'),
    ('Taman & Ruang Publik', 'Kondisi taman kota, trotoar, dan fasilitas umum lainnya')
ON CONFLICT (name) DO NOTHING;

-- Password akun demo: admin123, warga123, petugas123
INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, is_active, last_seen_at)
SELECT 'ADM-SLT-01', '7271011508900001', 'Admin Dinas Sulteng', 'admin@maleoreport.id',
       '$2a$10$4Fim4Abbr64Ja6aZ0/HoOea0I3b.P0QBMohfrGmGqik2xtskDtKU.', '08114500001',
       'admin', (SELECT id FROM regencies WHERE code = 'PAL'), TRUE, NOW()
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (nik, name, email, password_hash, phone, role, is_active, last_seen_at) VALUES
    ('7271022005980001', 'Andi Pratama', 'warga@maleoreport.id',
     '$2a$10$.OPX96O4K3WhzEXT3w/Yxu4U/GncY/nZ.CzAEaBHbcEyDxb0csFHO', '08524100002',
     'warga', TRUE, NOW() - INTERVAL '15 minutes')
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT 'PTG-PAL-01', '7271031204950001', 'Tim PUPR & Drainase Palu', 'petugas.palu@maleoreport.id',
       '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '08524100011',
       'petugas', (SELECT id FROM regencies WHERE code = 'PAL'), 'pagi', 5, TRUE, NOW() - INTERVAL '5 minutes', -0.8815, 119.8840
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT 'PTG-PAL-02', '7271032408960002', 'Tim PJU & Fasilitas Palu', 'petugas.pju.palu@maleoreport.id',
       '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '08524100014',
       'petugas', (SELECT id FROM regencies WHERE code = 'PAL'), 'sore', 5, TRUE, NOW() - INTERVAL '12 minutes', -0.8960, 119.8705
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT 'PTG-SGI-01', '7210010506940001', 'Tim Teknis Kab. Sigi', 'petugas.sigi@maleoreport.id',
       '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '08524100012',
       'petugas', (SELECT id FROM regencies WHERE code = 'SGI'), 'sore', 5, TRUE, NOW() - INTERVAL '35 minutes', -0.9850, 119.8950
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT 'PTG-DGL-01', '7203081809930001', 'Tim Dispar & Teknis Donggala', 'petugas.donggala@maleoreport.id',
       '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '08524100013',
       'petugas', (SELECT id FROM regencies WHERE code = 'DGL'), 'pagi', 5, TRUE, NOW() - INTERVAL '2 hours', -0.6795, 119.7420
ON CONFLICT (email) DO NOTHING;

INSERT INTO reports (ticket_code, user_id, assigned_to, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status)
SELECT
    'MLR-2026-0001',
    (SELECT id FROM users WHERE email = 'warga@maleoreport.id'),
    (SELECT id FROM users WHERE staff_code = 'PTG-PAL-02'),
    (SELECT id FROM categories WHERE name = 'Lampu Penerangan Jalan'),
    (SELECT id FROM regencies WHERE code = 'PAL'),
    'Lampu PJU Padam di Jalur Pantai Talise',
    'Beberapa titik lampu penerangan jalan di sepanjang trotoar Pantai Talise mati sejak 3 hari lalu sehingga gelap di malam hari.',
    'Jl. Cut Mutia, Kawasan Pantai Talise, Palu Timur',
    -0.8832, 119.8756,
    '/uploads/seed-talise-pju.png',
    '["/uploads/seed-talise-pju.png"]'::jsonb,
    'in_progress'
ON CONFLICT (ticket_code) DO NOTHING;

INSERT INTO reports (ticket_code, user_id, assigned_to, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status)
SELECT
    'MLR-2026-0002',
    (SELECT id FROM users WHERE email = 'warga@maleoreport.id'),
    (SELECT id FROM users WHERE staff_code = 'PTG-DGL-01'),
    (SELECT id FROM categories WHERE name = 'Fasilitas Wisata'),
    (SELECT id FROM regencies WHERE code = 'DGL'),
    'Papan Penunjuk Arah Pusat Laut Rusak',
    'Papan penunjuk arah menuju kawasan wisata Pusat Laut miring dan tulisannya pudar sehingga pengunjung kesulitan.',
    'Desa Limboro, Kecamatan Banawa Tengah',
    -0.7475, 119.7215,
    '/uploads/seed-pusatlaut-sign.png',
    '["/uploads/seed-pusatlaut-sign.png"]'::jsonb,
    'verified'
ON CONFLICT (ticket_code) DO NOTHING;

INSERT INTO reports (ticket_code, user_id, assigned_to, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status)
SELECT
    'MLR-2026-0003',
    (SELECT id FROM users WHERE email = 'warga@maleoreport.id'),
    NULL,
    (SELECT id FROM categories WHERE name = 'Drainase & Banjir'),
    (SELECT id FROM regencies WHERE code = 'PAL'),
    'Saluran Drainase Tersumbat di Jl. Soekarno Hatta',
    'Drainase dekat persimpangan tertutup sedimen pasir, air meluap ke badan jalan saat hujan deras.',
    'Jl. Soekarno Hatta, Mantikulore, Kota Palu',
    -0.8781, 119.8876,
    '/uploads/seed-drainase-palu.png',
    '["/uploads/seed-drainase-palu.png"]'::jsonb,
    'pending'
ON CONFLICT (ticket_code) DO NOTHING;

INSERT INTO reports (ticket_code, user_id, assigned_to, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status, rating, feedback, rated_at)
SELECT
    'MLR-2026-0004',
    (SELECT id FROM users WHERE email = 'warga@maleoreport.id'),
    (SELECT id FROM users WHERE staff_code = 'PTG-PAL-01'),
    (SELECT id FROM categories WHERE name = 'Taman & Ruang Publik'),
    (SELECT id FROM regencies WHERE code = 'PAL'),
    'Bangku Taman Lapangan Vatulemo Lepas',
    'Dua bangku taman di sisi timur Lapangan Vatulemo bautnya lepas sehingga rawan membahayakan pengunjung.',
    'Jl. Balai Kota, Lapangan Vatulemo, Kota Palu',
    -0.8965, 119.8825,
    '/uploads/seed-drainase-palu.png',
    '["/uploads/seed-drainase-palu.png"]'::jsonb,
    'resolved',
    5,
    'Tim cepat tanggap dan bangku taman sudah kokoh kembali.',
    NOW() - INTERVAL '1 day'
ON CONFLICT (ticket_code) DO NOTHING;

INSERT INTO reports (ticket_code, user_id, assigned_to, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status)
SELECT
    'MLR-2026-0005',
    (SELECT id FROM users WHERE email = 'warga@maleoreport.id'),
    (SELECT id FROM users WHERE staff_code = 'PTG-PAL-01'),
    (SELECT id FROM categories WHERE name = 'Jalan & Jembatan'),
    (SELECT id FROM regencies WHERE code = 'PAL'),
    'Aspal Retak di Jl. Dewi Sartika',
    'Retakan aspal cukup lebar di dekat jembatan kecil sehingga mengganggu kendaraan roda dua.',
    'Jl. Dewi Sartika, Palu Selatan',
    -0.9102, 119.8788,
    '/uploads/seed-drainase-palu.png',
    '["/uploads/seed-drainase-palu.png"]'::jsonb,
    'in_progress'
ON CONFLICT (ticket_code) DO NOTHING;

INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos)
SELECT r.id, r.user_id, NULL, 'pending', 'Laporan dibuat oleh warga', r.photos
FROM reports r
WHERE r.ticket_code IN ('MLR-2026-0001', 'MLR-2026-0002', 'MLR-2026-0003', 'MLR-2026-0004', 'MLR-2026-0005')
  AND NOT EXISTS (
      SELECT 1 FROM report_logs l WHERE l.report_id = r.id AND l.new_status = 'pending'
  );

INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos)
SELECT r.id, (SELECT id FROM users WHERE email = 'admin@maleoreport.id'), 'pending', 'verified',
       'Laporan terverifikasi dan disalurkan ke tim teknis wilayah setempat', '[]'::jsonb
FROM reports r
WHERE r.ticket_code IN ('MLR-2026-0001', 'MLR-2026-0002', 'MLR-2026-0004', 'MLR-2026-0005')
  AND NOT EXISTS (
      SELECT 1 FROM report_logs l WHERE l.report_id = r.id AND l.new_status = 'verified'
  );

INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos)
SELECT r.id, r.assigned_to, 'verified', 'in_progress',
       'Tim lapangan mulai melakukan penanganan di lokasi', '["/uploads/seed-talise-progress.png"]'::jsonb
FROM reports r
WHERE r.ticket_code IN ('MLR-2026-0001', 'MLR-2026-0004', 'MLR-2026-0005')
  AND NOT EXISTS (
      SELECT 1 FROM report_logs l WHERE l.report_id = r.id AND l.new_status = 'in_progress'
  );

INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos)
SELECT r.id, r.assigned_to, 'in_progress', 'resolved',
       'Perbaikan selesai, baut bangku taman sudah diganti dan dicek aman', '["/uploads/seed-talise-progress.png"]'::jsonb
FROM reports r
WHERE r.ticket_code = 'MLR-2026-0004'
  AND NOT EXISTS (
      SELECT 1 FROM report_logs l WHERE l.report_id = r.id AND l.new_status = 'resolved'
  );

SELECT setval(
    pg_get_serial_sequence('reports', 'id'),
    GREATEST(COALESCE((SELECT MAX(id) FROM reports), 1), 1)
);
