CREATE TABLE IF NOT EXISTS regencies (
    id         BIGSERIAL PRIMARY KEY,
    code       VARCHAR(10) NOT NULL UNIQUE,
    name       VARCHAR(80) NOT NULL UNIQUE,
    type       VARCHAR(20) NOT NULL CHECK (type IN ('kota', 'kabupaten')),
    center_lat DOUBLE PRECISION NOT NULL DEFAULT -0.8917,
    center_lng DOUBLE PRECISION NOT NULL DEFAULT 119.8707,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id               BIGSERIAL PRIMARY KEY,
    staff_code       VARCHAR(25) UNIQUE,
    nik              VARCHAR(16) UNIQUE,
    name             VARCHAR(100) NOT NULL,
    email            VARCHAR(120) NOT NULL UNIQUE,
    password_hash    TEXT NOT NULL,
    phone            VARCHAR(25) DEFAULT '',
    role             VARCHAR(20) NOT NULL DEFAULT 'warga'
                     CHECK (role IN ('warga', 'petugas', 'admin')),
    regency_id       BIGINT REFERENCES regencies(id) ON DELETE SET NULL,
    shift            VARCHAR(20) CHECK (shift IS NULL OR shift IN ('pagi', 'sore', 'malam')),
    max_active_tasks INT NOT NULL DEFAULT 5 CHECK (max_active_tasks > 0),
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at     TIMESTAMPTZ,
    latitude         DOUBLE PRECISION,
    longitude        DOUBLE PRECISION,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS categories (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(80) NOT NULL UNIQUE,
    description TEXT DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reports (
    id          BIGSERIAL PRIMARY KEY,
    ticket_code VARCHAR(30) NOT NULL UNIQUE,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    assigned_to BIGINT REFERENCES users(id) ON DELETE SET NULL,
    category_id BIGINT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    regency_id  BIGINT NOT NULL REFERENCES regencies(id) ON DELETE RESTRICT,
    title       VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    address     VARCHAR(255) NOT NULL,
    latitude    DOUBLE PRECISION NOT NULL,
    longitude   DOUBLE PRECISION NOT NULL,
    photo_path  TEXT,
    photos      JSONB NOT NULL DEFAULT '[]'::jsonb,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'verified', 'in_progress', 'resolved', 'rejected')),
    rating      SMALLINT CHECK (rating IS NULL OR rating BETWEEN 1 AND 5),
    feedback    TEXT DEFAULT '',
    rated_at    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS report_logs (
    id         BIGSERIAL PRIMARY KEY,
    report_id  BIGINT NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
    changed_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    old_status VARCHAR(20),
    new_status VARCHAR(20) NOT NULL
               CHECK (new_status IN ('pending', 'verified', 'in_progress', 'resolved', 'rejected')),
    note       TEXT DEFAULT '',
    photos     JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rating_appeals (
    id          BIGSERIAL PRIMARY KEY,
    report_id   BIGINT NOT NULL UNIQUE REFERENCES reports(id) ON DELETE CASCADE,
    staff_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason      TEXT NOT NULL,
    photos      JSONB NOT NULL DEFAULT '[]'::jsonb,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'approved', 'rejected')),
    reviewed_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    admin_note  TEXT DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_role           ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_regency        ON users(regency_id);
CREATE INDEX IF NOT EXISTS idx_reports_status       ON reports(status);
CREATE INDEX IF NOT EXISTS idx_reports_regency      ON reports(regency_id);
CREATE INDEX IF NOT EXISTS idx_reports_category     ON reports(category_id);
CREATE INDEX IF NOT EXISTS idx_reports_user         ON reports(user_id);
CREATE INDEX IF NOT EXISTS idx_reports_assigned     ON reports(assigned_to);
CREATE INDEX IF NOT EXISTS idx_report_logs_report   ON report_logs(report_id);
CREATE INDEX IF NOT EXISTS idx_appeals_status       ON rating_appeals(status);
CREATE INDEX IF NOT EXISTS idx_appeals_staff        ON rating_appeals(staff_id);
