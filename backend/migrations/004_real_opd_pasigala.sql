-- Password seluruh akun OPD demo: petugas123

UPDATE users
SET name = 'Dinas PU Kota Palu',
    nik = NULL,
    shift = NULL,
    max_active_tasks = 9999,
    latitude = -0.8895,
    longitude = 119.8780,
    category_ids = COALESCE(
        (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Jalan & Jembatan', 'Drainase & Banjir')),
        '[]'::jsonb
    )
WHERE staff_code = 'PTG-PAL-01';

UPDATE users
SET name = 'Disperkim Kota Palu (PJU)',
    nik = NULL,
    shift = NULL,
    max_active_tasks = 9999,
    latitude = -0.8960,
    longitude = 119.8705,
    category_ids = COALESCE(
        (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Lampu Penerangan Jalan')),
        '[]'::jsonb
    )
WHERE staff_code = 'PTG-PAL-02';

UPDATE users
SET name = 'Dinas PUTR Kab. Sigi',
    nik = NULL,
    shift = NULL,
    max_active_tasks = 9999,
    latitude = -0.9850,
    longitude = 119.8950,
    category_ids = COALESCE(
        (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Jalan & Jembatan', 'Drainase & Banjir')),
        '[]'::jsonb
    )
WHERE staff_code = 'PTG-SGI-01';

UPDATE users
SET name = 'Dinas PUPR Kab. Donggala',
    nik = NULL,
    shift = NULL,
    max_active_tasks = 9999,
    latitude = -0.6795,
    longitude = 119.7420,
    category_ids = COALESCE(
        (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Jalan & Jembatan', 'Drainase & Banjir')),
        '[]'::jsonb
    )
WHERE staff_code = 'PTG-DGL-01';

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-PAL-03', 'DLH Kota Palu (Pertamanan)', 'dlh.palu@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0451-421003',
    'petugas', (SELECT id FROM regencies WHERE code = 'PAL'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Taman & Ruang Publik')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '18 minutes', -0.8982, 119.8832
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-PAL-04', 'Dinas Pariwisata Kota Palu', 'dispar.palu@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0451-421004',
    'petugas', (SELECT id FROM regencies WHERE code = 'PAL'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Fasilitas Wisata')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '40 minutes', -0.8842, 119.8748
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-SGI-02', 'Dishub Kab. Sigi (PJU)', 'dishub.sigi@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0451-481002',
    'petugas', (SELECT id FROM regencies WHERE code = 'SGI'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Lampu Penerangan Jalan')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '25 minutes', -0.9790, 119.8915
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-SGI-03', 'DLH Kab. Sigi', 'dlh.sigi@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0451-481003',
    'petugas', (SELECT id FROM regencies WHERE code = 'SGI'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Taman & Ruang Publik')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '1 hour', -0.9912, 119.8980
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-SGI-04', 'Dinas Pariwisata Kab. Sigi', 'dispar.sigi@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0451-481004',
    'petugas', (SELECT id FROM regencies WHERE code = 'SGI'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Fasilitas Wisata')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '2 hours', -0.9885, 119.9040
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-DGL-02', 'Dishub Kab. Donggala (PJU)', 'dishub.donggala@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0457-71002',
    'petugas', (SELECT id FROM regencies WHERE code = 'DGL'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Lampu Penerangan Jalan')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '30 minutes', -0.6810, 119.7445
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-DGL-03', 'DLH Kab. Donggala', 'dlh.donggala@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0457-71003',
    'petugas', (SELECT id FROM regencies WHERE code = 'DGL'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Taman & Ruang Publik')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '1 hour', -0.6775, 119.7400
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (staff_code, name, email, password_hash, phone, role, regency_id, category_ids, max_active_tasks, is_active, last_seen_at, latitude, longitude)
SELECT
    'PTG-DGL-04', 'Dinas Pariwisata Kab. Donggala', 'dispar.donggala@maleoreport.id',
    '$2a$10$zBxz7r5YgCdnCF/8GF0q5eoshcMhzlVPFi3CEtsPateHfbqjuiK6a', '0457-71004',
    'petugas', (SELECT id FROM regencies WHERE code = 'DGL'),
    COALESCE((SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Fasilitas Wisata')), '[]'::jsonb),
    9999, TRUE, NOW() - INTERVAL '45 minutes', -0.6742, 119.7385
ON CONFLICT (email) DO NOTHING;

UPDATE reports
SET assigned_to = (SELECT id FROM users WHERE staff_code = 'PTG-DGL-04')
WHERE ticket_code = 'MLR-2026-0002'
  AND EXISTS (SELECT 1 FROM users WHERE staff_code = 'PTG-DGL-04');

UPDATE reports
SET assigned_to = (SELECT id FROM users WHERE staff_code = 'PTG-PAL-03')
WHERE ticket_code = 'MLR-2026-0004'
  AND EXISTS (SELECT 1 FROM users WHERE staff_code = 'PTG-PAL-03');
