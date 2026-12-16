package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/nikutil"
)

func encodeInt64List(ids []int64) []byte {
	if len(ids) == 0 {
		return []byte("[]")
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return []byte("[]")
	}
	return b
}

func decodeInt64List(raw []byte) []int64 {
	if len(raw) == 0 {
		return []int64{}
	}
	var out []int64
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return []int64{}
	}
	return out
}

func decodeStringList(raw []byte) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db: db}
}

const userSelectBase = `
	SELECT u.id, u.staff_code, u.nik, u.name, u.email, u.password_hash, u.phone, u.role,
	       u.regency_id, COALESCE(reg.name, ''), COALESCE(reg.code, ''),
	       u.category_ids,
	       COALESCE((SELECT jsonb_agg(c.name ORDER BY c.name) FROM categories c WHERE u.category_ids @> to_jsonb(c.id)), '[]'::jsonb),
	       u.shift, u.max_active_tasks, u.is_active, u.last_seen_at,
	       u.latitude, u.longitude, u.created_at
	FROM users u
	LEFT JOIN regencies reg ON reg.id = u.regency_id`

func scanUser(scan func(dest ...any) error) (*model.User, error) {
	var u model.User
	var staffCode, nik, shift sql.NullString
	var regID sql.NullInt64
	var catIDsRaw, catNamesRaw []byte
	var lastSeen sql.NullTime
	var lat, lng sql.NullFloat64

	err := scan(
		&u.ID, &staffCode, &nik, &u.Name, &u.Email, &u.PasswordHash, &u.Phone, &u.Role,
		&regID, &u.RegencyName, &u.RegencyCode,
		&catIDsRaw, &catNamesRaw,
		&shift, &u.MaxActiveTasks, &u.IsActive, &lastSeen,
		&lat, &lng, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	u.CategoryIDs = decodeInt64List(catIDsRaw)
	u.CategoryNames = decodeStringList(catNamesRaw)

	if staffCode.Valid {
		u.StaffCode = &staffCode.String
	}
	if nik.Valid {
		u.NIK = &nik.String
		u.NIKMasked = nikutil.Mask(nik.String)
		u.NIKProvince = nikutil.ProvinceName(nik.String)
	}
	if regID.Valid {
		u.RegencyID = &regID.Int64
	}
	if shift.Valid {
		u.Shift = &shift.String
	}
	if lastSeen.Valid {
		u.LastSeenAt = &lastSeen.Time
	}
	if lat.Valid {
		u.Latitude = &lat.Float64
	}
	if lng.Valid {
		u.Longitude = &lng.Float64
	}

	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	const q = `
		INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), $12, $13)
		RETURNING id, created_at, last_seen_at`

	maxTasks := user.MaxActiveTasks
	if maxTasks <= 0 {
		maxTasks = 5
	}

	var lastSeen sql.NullTime
	err := r.db.QueryRowContext(ctx, q,
		user.StaffCode, user.NIK, user.Name, user.Email, user.PasswordHash, user.Phone, user.Role,
		user.RegencyID, user.Shift, maxTasks, user.IsActive, user.Latitude, user.Longitude,
	).Scan(&user.ID, &user.CreatedAt, &lastSeen)
	if err != nil {
		return mapPGError(err, "email atau NIK sudah terdaftar")
	}
	if lastSeen.Valid {
		user.LastSeenAt = &lastSeen.Time
	}
	if user.NIK != nil {
		user.NIKMasked = nikutil.Mask(*user.NIK)
		user.NIKProvince = nikutil.ProvinceName(*user.NIK)
	}
	return nil
}

func (r *userRepo) CreateStaffAutoCode(ctx context.Context, user *model.User, regencyCode string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	prefix := fmt.Sprintf("PTG-%s-", strings.ToUpper(strings.TrimSpace(regencyCode)))
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE staff_code LIKE $1`, prefix+"%").Scan(&count); err != nil {
		return err
	}

	code := fmt.Sprintf("%s%02d", prefix, count+1)
	user.StaffCode = &code
	if user.MaxActiveTasks <= 0 {
		user.MaxActiveTasks = 5
	}

	const q = `
		INSERT INTO users (staff_code, nik, name, email, password_hash, phone, role, regency_id, category_ids, shift, max_active_tasks, is_active, last_seen_at, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6, 'petugas', $7, $8::jsonb, $9, $10, $11, NOW(), $12, $13)
		RETURNING id, created_at, last_seen_at`

	var lastSeen sql.NullTime
	err = tx.QueryRowContext(ctx, q,
		user.StaffCode, user.NIK, user.Name, user.Email, user.PasswordHash, user.Phone,
		user.RegencyID, string(encodeInt64List(user.CategoryIDs)), user.Shift, user.MaxActiveTasks, user.IsActive, user.Latitude, user.Longitude,
	).Scan(&user.ID, &user.CreatedAt, &lastSeen)
	if err != nil {
		return mapPGError(err, "email, NIK, atau kode petugas sudah terdaftar")
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	if lastSeen.Valid {
		user.LastSeenAt = &lastSeen.Time
	}
	return nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	row := r.db.QueryRowContext(ctx, userSelectBase+` WHERE u.email = $1`, email)
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
	row := r.db.QueryRowContext(ctx, userSelectBase+` WHERE u.id = $1`, id)
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return u, nil
}

func (r *userRepo) UpdateProfile(ctx context.Context, user *model.User) error {
	const q = `
		UPDATE users
		SET name = $1, phone = $2, is_active = $3, latitude = $4, longitude = $5, last_seen_at = NOW()
		WHERE id = $6`

	res, err := r.db.ExecContext(ctx, q, user.Name, user.Phone, user.IsActive, user.Latitude, user.Longitude, user.ID)
	if err != nil {
		return mapPGError(err, "")
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *userRepo) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID)
	if err != nil {
		return mapPGError(err, "")
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *userRepo) TouchLastSeen(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET last_seen_at = NOW() WHERE id = $1`, userID)
	return err
}

// Kecualikan rating yang bandingnya disetujui admin.
func (r *userRepo) ListStaffMetrics(ctx context.Context) ([]model.StaffMetrics, error) {
	const q = `
		SELECT
			u.id,
			COALESCE(u.staff_code, ''),
			u.name,
			u.email,
			u.phone,
			u.regency_id,
			COALESCE(reg.code, ''),
			COALESCE(reg.name, ''),
			u.category_ids,
			COALESCE((SELECT jsonb_agg(c.name ORDER BY c.name) FROM categories c WHERE u.category_ids @> to_jsonb(c.id)), '[]'::jsonb),
			COALESCE(u.shift, 'pagi'),
			u.max_active_tasks,
			u.is_active,
			u.last_seen_at,
			COALESCE(u.latitude, reg.center_lat),
			COALESCE(u.longitude, reg.center_lng),
			COUNT(r.id) AS total_assigned,
			COUNT(r.id) FILTER (WHERE r.status IN ('verified', 'in_progress')) AS active_tasks,
			COUNT(r.id) FILTER (WHERE r.status = 'resolved') AS resolved_tasks,
			COUNT(r.id) FILTER (WHERE r.status = 'rejected') AS rejected_tasks,
			COALESCE(AVG(r.rating) FILTER (WHERE r.rating IS NOT NULL AND COALESCE(a.status, '') <> 'approved'), 0) AS avg_rating,
			COUNT(r.rating) FILTER (WHERE r.rating IS NOT NULL AND COALESCE(a.status, '') <> 'approved') AS rating_count
		FROM users u
		LEFT JOIN regencies reg ON reg.id = u.regency_id
		LEFT JOIN reports r ON r.assigned_to = u.id
		LEFT JOIN rating_appeals a ON a.report_id = r.id
		WHERE u.role = 'petugas'
		GROUP BY u.id, reg.code, reg.name, reg.center_lat, reg.center_lng
		ORDER BY u.is_active DESC, u.staff_code ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.StaffMetrics, 0)
	for rows.Next() {
		var s model.StaffMetrics
		var regID sql.NullInt64
		var catIDsRaw, catNamesRaw []byte
		var lastSeen sql.NullTime
		var lat, lng sql.NullFloat64

		if err := rows.Scan(
			&s.ID, &s.StaffCode, &s.Name, &s.Email, &s.Phone,
			&regID, &s.RegencyCode, &s.RegencyName,
			&catIDsRaw, &catNamesRaw,
			&s.Shift, &s.MaxActiveTasks, &s.IsActive, &lastSeen,
			&lat, &lng,
			&s.TotalAssigned, &s.ActiveTasks, &s.ResolvedTasks, &s.RejectedTasks,
			&s.AvgRating, &s.RatingCount,
		); err != nil {
			return nil, err
		}

		s.CategoryIDs = decodeInt64List(catIDsRaw)
		s.CategoryNames = decodeStringList(catNamesRaw)

		if regID.Valid {
			s.RegencyID = &regID.Int64
		}
		if lastSeen.Valid {
			s.LastSeenAt = &lastSeen.Time
		}
		if lat.Valid {
			s.Latitude = &lat.Float64
		}
		if lng.Valid {
			s.Longitude = &lng.Float64
		}
		if s.TotalAssigned > 0 {
			s.CompletionRate = math.Round((float64(s.ResolvedTasks)/float64(s.TotalAssigned))*1000) / 10
		}
		s.AvgRating = math.Round(s.AvgRating*10) / 10
		s.IsFull = s.ActiveTasks >= s.MaxActiveTasks
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *userRepo) UpdateStaffConfig(ctx context.Context, staffID int64, req model.UpdateStaffRequest) error {
	var sets []string
	var args []any

	if req.RegencyID != nil {
		args = append(args, *req.RegencyID)
		sets = append(sets, fmt.Sprintf("regency_id = $%d", len(args)))
	}
	if req.CategoryIDs != nil {
		args = append(args, string(encodeInt64List(*req.CategoryIDs)))
		sets = append(sets, fmt.Sprintf("category_ids = $%d::jsonb", len(args)))
	}
	if req.Shift != nil {
		args = append(args, *req.Shift)
		sets = append(sets, fmt.Sprintf("shift = $%d", len(args)))
	}
	if req.MaxActiveTasks != nil {
		args = append(args, *req.MaxActiveTasks)
		sets = append(sets, fmt.Sprintf("max_active_tasks = $%d", len(args)))
	}
	if req.IsActive != nil {
		args = append(args, *req.IsActive)
		sets = append(sets, fmt.Sprintf("is_active = $%d", len(args)))
	}
	if req.Latitude != nil {
		args = append(args, *req.Latitude)
		sets = append(sets, fmt.Sprintf("latitude = $%d", len(args)))
	}
	if req.Longitude != nil {
		args = append(args, *req.Longitude)
		sets = append(sets, fmt.Sprintf("longitude = $%d", len(args)))
	}
	if len(sets) == 0 {
		return nil
	}

	args = append(args, staffID)
	q := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d AND role = 'petugas'", strings.Join(sets, ", "), len(args))
	res, err := r.db.ExecContext(ctx, q, args...)
	if err != nil {
		return mapPGError(err, "")
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *userRepo) GetProfileSummary(ctx context.Context, userID int64, role string) (model.ProfileSummary, error) {
	var sum model.ProfileSummary

	switch role {
	case model.RoleWarga:
		_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reports WHERE user_id = $1`, userID).Scan(&sum.ReportsSubmitted)
	case model.RoleAdmin:
		_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM report_logs WHERE changed_by = $1`, userID).Scan(&sum.AdminActions)
		_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'petugas' AND is_active = TRUE`).Scan(&sum.ActiveStaffCount)
	case model.RolePetugas:
		const q = `
			SELECT
				COUNT(r.id),
				COUNT(r.id) FILTER (WHERE r.status IN ('verified', 'in_progress')),
				COUNT(r.id) FILTER (WHERE r.status = 'resolved'),
				COUNT(r.id) FILTER (WHERE r.status = 'rejected'),
				COALESCE(AVG(r.rating) FILTER (WHERE r.rating IS NOT NULL AND COALESCE(a.status, '') <> 'approved'), 0),
				COUNT(r.rating) FILTER (WHERE r.rating IS NOT NULL AND COALESCE(a.status, '') <> 'approved')
			FROM reports r
			LEFT JOIN rating_appeals a ON a.report_id = r.id
			WHERE r.assigned_to = $1`
		_ = r.db.QueryRowContext(ctx, q, userID).Scan(
			&sum.TotalAssigned, &sum.ActiveTasks, &sum.ResolvedTasks, &sum.RejectedTasks, &sum.AvgRating, &sum.RatingCount,
		)
		if sum.TotalAssigned > 0 {
			sum.CompletionRate = math.Round((float64(sum.ResolvedTasks)/float64(sum.TotalAssigned))*1000) / 10
		}
		sum.AvgRating = math.Round(sum.AvgRating*10) / 10
	}

	return sum, nil
}
