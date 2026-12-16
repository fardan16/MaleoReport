package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maleoreport/internal/model"
)

type reportRepo struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepo{db: db}
}

const reportSelectBase = `
	SELECT r.id, r.ticket_code, r.user_id, r.assigned_to,
	       COALESCE(st.staff_code, ''), COALESCE(st.name, ''),
	       r.category_id, r.regency_id,
	       r.title, r.description, r.address, r.latitude, r.longitude,
	       r.photo_path, r.photos, r.status,
	       r.rating, COALESCE(r.feedback, ''), r.rated_at, a.status,
	       r.created_at, r.updated_at,
	       u.name, c.name, reg.name
	FROM reports r
	JOIN users u ON u.id = r.user_id
	LEFT JOIN users st ON st.id = r.assigned_to
	JOIN categories c ON c.id = r.category_id
	JOIN regencies reg ON reg.id = r.regency_id
	LEFT JOIN rating_appeals a ON a.report_id = r.id`

func decodePhotos(raw []byte) []string {
	var photos []string
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &photos)
	}
	if photos == nil {
		photos = make([]string, 0)
	}
	return photos
}

func encodePhotos(photos []string) []byte {
	if photos == nil {
		photos = make([]string, 0)
	}
	raw, _ := json.Marshal(photos)
	return raw
}

func scanReport(scan func(dest ...any) error) (*model.Report, error) {
	var rep model.Report
	var assignedTo sql.NullInt64
	var photoPath, appealStatus sql.NullString
	var photosRaw []byte
	var rating sql.NullInt32
	var ratedAt sql.NullTime

	err := scan(
		&rep.ID, &rep.TicketCode, &rep.UserID, &assignedTo,
		&rep.AssignedStaffCode, &rep.AssignedName,
		&rep.CategoryID, &rep.RegencyID,
		&rep.Title, &rep.Description, &rep.Address, &rep.Latitude, &rep.Longitude,
		&photoPath, &photosRaw, &rep.Status,
		&rating, &rep.Feedback, &ratedAt, &appealStatus,
		&rep.CreatedAt, &rep.UpdatedAt,
		&rep.ReporterName, &rep.CategoryName, &rep.RegencyName,
	)
	if err != nil {
		return nil, err
	}

	if assignedTo.Valid {
		rep.AssignedTo = &assignedTo.Int64
	}
	rep.Photos = decodePhotos(photosRaw)
	if photoPath.Valid {
		rep.PhotoPath = &photoPath.String
	} else if len(rep.Photos) > 0 {
		first := rep.Photos[0]
		rep.PhotoPath = &first
	}
	if rating.Valid {
		v := int(rating.Int32)
		rep.Rating = &v
	}
	if ratedAt.Valid {
		rep.RatedAt = &ratedAt.Time
	}
	if appealStatus.Valid {
		rep.AppealStatus = &appealStatus.String
	}
	return &rep, nil
}

func (r *reportRepo) FindAll(ctx context.Context, filter model.ReportFilter) ([]model.Report, error) {
	var conds []string
	var args []any

	if filter.Status != "" {
		args = append(args, filter.Status)
		conds = append(conds, fmt.Sprintf("r.status = $%d", len(args)))
	}
	if filter.CategoryID > 0 {
		args = append(args, filter.CategoryID)
		conds = append(conds, fmt.Sprintf("r.category_id = $%d", len(args)))
	}
	if filter.RegencyID > 0 {
		args = append(args, filter.RegencyID)
		conds = append(conds, fmt.Sprintf("r.regency_id = $%d", len(args)))
	}
	if filter.UserID > 0 {
		args = append(args, filter.UserID)
		conds = append(conds, fmt.Sprintf("r.user_id = $%d", len(args)))
	}
	if filter.AssignedTo > 0 {
		args = append(args, filter.AssignedTo)
		conds = append(conds, fmt.Sprintf("r.assigned_to = $%d", len(args)))
	}
	if filter.Month >= 1 && filter.Month <= 12 {
		args = append(args, filter.Month)
		conds = append(conds, fmt.Sprintf("EXTRACT(MONTH FROM r.created_at) = $%d", len(args)))
	}
	if filter.Year >= 2000 {
		args = append(args, filter.Year)
		conds = append(conds, fmt.Sprintf("EXTRACT(YEAR FROM r.created_at) = $%d", len(args)))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		idx := len(args)
		conds = append(conds, fmt.Sprintf(
			"(r.title ILIKE $%d OR r.description ILIKE $%d OR r.address ILIKE $%d OR r.ticket_code ILIKE $%d)",
			idx, idx, idx, idx,
		))
	}

	q := reportSelectBase
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY r.created_at DESC"

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Report, 0)
	for rows.Next() {
		rep, err := scanReport(rows.Scan)
		if err != nil {
			return nil, err
		}
		list = append(list, *rep)
	}
	return list, rows.Err()
}

func (r *reportRepo) FindByID(ctx context.Context, id int64) (*model.Report, error) {
	row := r.db.QueryRowContext(ctx, reportSelectBase+" WHERE r.id = $1", id)
	rep, err := scanReport(row.Scan)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return rep, nil
}

func (r *reportRepo) FindByTicketCode(ctx context.Context, code string) (*model.Report, error) {
	row := r.db.QueryRowContext(ctx, reportSelectBase+" WHERE r.ticket_code = $1", code)
	rep, err := scanReport(row.Scan)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return rep, nil
}

func (r *reportRepo) FindLogsByReportID(ctx context.Context, reportID int64) ([]model.ReportLog, error) {
	const q = `
		SELECT l.id, l.report_id, l.changed_by, u.name, u.role, l.old_status, l.new_status, l.note, l.photos, l.created_at
		FROM report_logs l
		JOIN users u ON u.id = l.changed_by
		WHERE l.report_id = $1
		ORDER BY l.created_at ASC, l.id ASC`

	rows, err := r.db.QueryContext(ctx, q, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]model.ReportLog, 0)
	for rows.Next() {
		var item model.ReportLog
		var oldStatus sql.NullString
		var photosRaw []byte
		if err := rows.Scan(
			&item.ID, &item.ReportID, &item.ChangedBy, &item.ChangedByName, &item.ChangedByRole,
			&oldStatus, &item.NewStatus, &item.Note, &photosRaw, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		if oldStatus.Valid {
			item.OldStatus = &oldStatus.String
		}
		item.Photos = decodePhotos(photosRaw)
		logs = append(logs, item)
	}
	return logs, rows.Err()
}

// Transaksi ACID: simpan laporan dan log awal bersamaan.
func (r *reportRepo) CreateWithInitialLog(ctx context.Context, report *model.Report, note string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var nextID int64
	if err := tx.QueryRowContext(ctx, `SELECT nextval(pg_get_serial_sequence('reports', 'id'))`).Scan(&nextID); err != nil {
		return err
	}

	report.ID = nextID
	report.TicketCode = fmt.Sprintf("MLR-%d-%04d", time.Now().Year(), nextID)
	report.Status = model.StatusPending
	if len(report.Photos) > 0 {
		first := report.Photos[0]
		report.PhotoPath = &first
	}
	photosJSON := encodePhotos(report.Photos)

	const insertReport = `
		INSERT INTO reports (id, ticket_code, user_id, category_id, regency_id, title, description, address, latitude, longitude, photo_path, photos, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13)
		RETURNING created_at, updated_at`

	err = tx.QueryRowContext(ctx, insertReport,
		report.ID, report.TicketCode, report.UserID, report.CategoryID, report.RegencyID,
		report.Title, report.Description, report.Address, report.Latitude, report.Longitude,
		report.PhotoPath, string(photosJSON), report.Status,
	).Scan(&report.CreatedAt, &report.UpdatedAt)
	if err != nil {
		return mapPGError(err, "kode tiket bentrok")
	}

	const insertLog = `
		INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos)
		VALUES ($1, $2, NULL, $3, $4, $5::jsonb)`

	if _, err := tx.ExecContext(ctx, insertLog, report.ID, report.UserID, report.Status, note, string(photosJSON)); err != nil {
		return mapPGError(err, "")
	}

	return tx.Commit()
}

func (r *reportRepo) Update(ctx context.Context, report *model.Report) error {
	const q = `
		UPDATE reports
		SET category_id = $1, regency_id = $2, title = $3, description = $4, address = $5,
		    latitude = $6, longitude = $7, updated_at = NOW()
		WHERE id = $8
		RETURNING updated_at`

	err := r.db.QueryRowContext(ctx, q,
		report.CategoryID, report.RegencyID, report.Title, report.Description, report.Address,
		report.Latitude, report.Longitude, report.ID,
	).Scan(&report.UpdatedAt)

	return mapPGError(err, "")
}

// Transaksi ACID dengan row lock (FOR UPDATE) agar transisi status tidak bentrok.
func (r *reportRepo) UpdateStatusWithLog(ctx context.Context, reportID, changedBy int64, actorRole, nextStatus, note string, assignedTo *int64, photos []string) (*model.Report, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var current model.Report
	var curAssigned sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT id, status, assigned_to, regency_id FROM reports WHERE id = $1 FOR UPDATE`, reportID).
		Scan(&current.ID, &current.Status, &curAssigned, &current.RegencyID)
	if err != nil {
		return nil, mapPGError(err, "")
	}

	if !current.CanTransitionTo(nextStatus) {
		return nil, model.WrapErrorf(model.ErrBadRequest, "status tidak dapat diubah dari %s ke %s", current.Status, nextStatus)
	}

	if actorRole == model.RolePetugas {
		if !curAssigned.Valid || curAssigned.Int64 != changedBy {
			return nil, model.WrapError(model.ErrForbidden, "laporan ini tidak ditugaskan kepada Anda")
		}
		if nextStatus != model.StatusInProgress && nextStatus != model.StatusResolved {
			return nil, model.WrapError(model.ErrForbidden, "petugas hanya dapat mengubah status ke dikerjakan atau selesai")
		}
	}

	var finalAssigned any = curAssigned
	if nextStatus == model.StatusVerified {
		if actorRole != model.RoleAdmin {
			return nil, model.WrapError(model.ErrForbidden, "hanya admin yang dapat memverifikasi dan menugaskan petugas")
		}
		if assignedTo == nil || *assignedTo <= 0 {
			return nil, model.WrapError(model.ErrBadRequest, "petugas penanggung jawab wajib dipilih saat verifikasi")
		}

		var staffActive bool
		var staffRegID sql.NullInt64
		err := tx.QueryRowContext(ctx,
			`SELECT is_active, regency_id FROM users WHERE id = $1 AND role = 'petugas' FOR UPDATE`,
			*assignedTo,
		).Scan(&staffActive, &staffRegID)
		if err != nil {
			return nil, model.WrapError(model.ErrBadRequest, "tim petugas tidak ditemukan")
		}
		if !staffRegID.Valid || staffRegID.Int64 != current.RegencyID {
			return nil, model.WrapError(model.ErrBadRequest, "tim petugas harus berasal dari wilayah kabupaten/kota yang sama dengan laporan")
		}
		if !staffActive {
			return nil, model.WrapError(model.ErrBadRequest, "tim petugas sedang nonaktif dan tidak dapat ditugaskan")
		}
		finalAssigned = *assignedTo
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE reports SET status = $1, assigned_to = $2, updated_at = NOW() WHERE id = $3`,
		nextStatus, finalAssigned, reportID,
	); err != nil {
		return nil, mapPGError(err, "")
	}

	photosJSON := encodePhotos(photos)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO report_logs (report_id, changed_by, old_status, new_status, note, photos) VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		reportID, changedBy, current.Status, nextStatus, note, string(photosJSON),
	); err != nil {
		return nil, mapPGError(err, "")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByID(ctx, reportID)
}

func (r *reportRepo) AppendPhoto(ctx context.Context, reportID int64, photoPath string, maxPhotos int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var photosRaw []byte
	var existingFirst sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT photos, photo_path FROM reports WHERE id = $1 FOR UPDATE`, reportID).
		Scan(&photosRaw, &existingFirst); err != nil {
		return mapPGError(err, "")
	}

	photos := decodePhotos(photosRaw)
	if len(photos) >= maxPhotos {
		return model.WrapErrorf(model.ErrBadRequest, "maksimal %d foto bukti pelapor", maxPhotos)
	}
	photos = append(photos, photoPath)

	first := photos[0]
	if existingFirst.Valid && existingFirst.String != "" {
		first = existingFirst.String
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE reports SET photos = $1::jsonb, photo_path = $2, updated_at = NOW() WHERE id = $3`,
		string(encodePhotos(photos)), first, reportID,
	); err != nil {
		return mapPGError(err, "")
	}
	return tx.Commit()
}

func (r *reportRepo) SubmitRating(ctx context.Context, reportID, userID int64, rating int, feedback string) (*model.Report, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var ownerID int64
	var status string
	var existingRating sql.NullInt32
	if err := tx.QueryRowContext(ctx, `SELECT user_id, status, rating FROM reports WHERE id = $1 FOR UPDATE`, reportID).
		Scan(&ownerID, &status, &existingRating); err != nil {
		return nil, mapPGError(err, "")
	}

	if ownerID != userID {
		return nil, model.WrapError(model.ErrForbidden, "hanya pelapor asli yang dapat memberi rating")
	}
	if status != model.StatusResolved && status != model.StatusRejected {
		return nil, model.WrapError(model.ErrBadRequest, "rating hanya dapat diberikan setelah laporan selesai atau ditolak")
	}
	if existingRating.Valid {
		return nil, model.WrapError(model.ErrConflict, "rating untuk laporan ini sudah pernah dikirim")
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE reports SET rating = $1, feedback = $2, rated_at = NOW(), updated_at = NOW() WHERE id = $3`,
		rating, feedback, reportID,
	); err != nil {
		return nil, mapPGError(err, "")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByID(ctx, reportID)
}

func (r *reportRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM reports WHERE id = $1`, id)
	if err != nil {
		return mapPGError(err, "")
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *reportRepo) GetStats(ctx context.Context) (*model.StatsSummary, error) {
	summary := &model.StatsSummary{
		ByStatus:  make(map[string]int, len(model.ValidStatuses)),
		ByRegency: make([]model.RegencyStat, 0),
	}
	for _, s := range model.ValidStatuses {
		summary.ByStatus[s] = 0
	}

	rows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM reports GROUP BY status`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			rows.Close()
			return nil, err
		}
		summary.ByStatus[status] = count
		summary.Total += count
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	regRows, err := r.db.QueryContext(ctx, `
		SELECT reg.id, reg.name, COUNT(r.id) AS total
		FROM regencies reg
		LEFT JOIN reports r ON r.regency_id = reg.id
		GROUP BY reg.id, reg.name
		HAVING COUNT(r.id) > 0
		ORDER BY total DESC, reg.name ASC`)
	if err != nil {
		return nil, err
	}
	defer regRows.Close()

	for regRows.Next() {
		var rs model.RegencyStat
		if err := regRows.Scan(&rs.RegencyID, &rs.RegencyName, &rs.Total); err != nil {
			return nil, err
		}
		summary.ByRegency = append(summary.ByRegency, rs)
	}
	return summary, regRows.Err()
}
