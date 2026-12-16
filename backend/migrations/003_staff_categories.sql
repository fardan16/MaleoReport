ALTER TABLE users
ADD COLUMN IF NOT EXISTS category_ids JSONB NOT NULL DEFAULT '[]'::jsonb;

UPDATE users
SET category_ids = COALESCE(
    (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Jalan & Jembatan', 'Drainase & Banjir')),
    '[]'::jsonb
)
WHERE staff_code = 'PTG-PAL-01' AND category_ids = '[]'::jsonb;

UPDATE users
SET category_ids = COALESCE(
    (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Lampu Penerangan Jalan', 'Taman & Ruang Publik')),
    '[]'::jsonb
)
WHERE staff_code = 'PTG-PAL-02' AND category_ids = '[]'::jsonb;

UPDATE users
SET category_ids = COALESCE(
    (SELECT jsonb_agg(id ORDER BY id) FROM categories),
    '[]'::jsonb
)
WHERE staff_code = 'PTG-SGI-01' AND category_ids = '[]'::jsonb;

UPDATE users
SET category_ids = COALESCE(
    (SELECT jsonb_agg(id ORDER BY id) FROM categories WHERE name IN ('Fasilitas Wisata', 'Jalan & Jembatan', 'Taman & Ruang Publik')),
    '[]'::jsonb
)
WHERE staff_code = 'PTG-DGL-01' AND category_ids = '[]'::jsonb;
