package repository

import (
	"context"
	"database/sql"
	"errors"

	"maleoreport/internal/model"
)

type appealRepo struct {
	db *sql.DB
}

func NewAppealRepository(db *sql.DB) AppealRepository {
	return &appealRepo{db: db}
}

const appealSelectBase = `
	SELECT a.id, a.report_id, r.ticket_code, r.title, r.rating, COALESCE(r.feedback, ''),
	       a.staff_id, COALESCE(st.staff_code, ''), st.name,
	       a.reason, a.photos, a.status,
	       a.reviewed_by, COALESCE(rv.name, ''), COALESCE(a.admin_note, ''),
	       a.created_at, a.reviewed_at
	FROM rating_appeals a
	JOIN reports r ON r.id = a.report_id
	JOIN users st ON st.id = a.staff_id
	LEFT JOIN users rv ON rv.id = a.reviewed_by`

func scanAppeal(scan func(dest ...any) error) (*model.RatingAppeal, error) {
	var ap model.RatingAppeal
	var repRating sql.NullInt32
	var photosRaw []byte
	var reviewedBy sql.NullInt64
	var reviewedAt sql.NullTime

	err := scan(
		&ap.ID, &ap.ReportID, &ap.TicketCode, &ap.ReportTitle, &repRating, &ap.ReportNote,
		&ap.StaffID, &ap.StaffCode, &ap.StaffName,
		&ap.Reason, &photosRaw, &ap.Status,
		&reviewedBy, &ap.ReviewerName, &ap.AdminNote,
		&ap.CreatedAt, &reviewedAt,
	)
	if err != nil {
		return nil, err
	}
	if repRating.Valid {
		v := int(repRating.Int32)
		ap.ReportRating = &v
	}
	ap.Photos = decodePhotos(photosRaw)
	if reviewedBy.Valid {
		ap.ReviewedBy = &reviewedBy.Int64
	}
	if reviewedAt.Valid {
		ap.ReviewedAt = &reviewedAt.Time
	}
	return &ap, nil
}

func (r *appealRepo) Create(ctx context.Context, appeal *model.RatingAppeal) error {
	const q = `
		INSERT INTO rating_appeals (report_id, staff_id, reason, photos, status)
		VALUES ($1, $2, $3, $4::jsonb, 'pending')
		RETURNING id, status, created_at`

	err := r.db.QueryRowContext(ctx, q,
		appeal.ReportID, appeal.StaffID, appeal.Reason, string(encodePhotos(appeal.Photos)),
	).Scan(&appeal.ID, &appeal.Status, &appeal.CreatedAt)

	return mapPGError(err, "banding untuk laporan ini sudah pernah diajukan")
}

func (r *appealRepo) FindByReportID(ctx context.Context, reportID int64) (*model.RatingAppeal, error) {
	row := r.db.QueryRowContext(ctx, appealSelectBase+` WHERE a.report_id = $1`, reportID)
	ap, err := scanAppeal(row.Scan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPGError(err, "")
	}
	return ap, nil
}

func (r *appealRepo) FindAll(ctx context.Context, statusFilter string) ([]model.RatingAppeal, error) {
	q := appealSelectBase
	var args []any
	if statusFilter != "" {
		q += ` WHERE a.status = $1`
		args = append(args, statusFilter)
	}
	q += ` ORDER BY a.created_at DESC`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.RatingAppeal, 0)
	for rows.Next() {
		ap, err := scanAppeal(rows.Scan)
		if err != nil {
			return nil, err
		}
		list = append(list, *ap)
	}
	return list, rows.Err()
}

func (r *appealRepo) Review(ctx context.Context, appealID, reviewerID int64, status, adminNote string) (*model.RatingAppeal, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var curStatus string
	var reportID int64
	if err := tx.QueryRowContext(ctx, `SELECT status, report_id FROM rating_appeals WHERE id = $1 FOR UPDATE`, appealID).
		Scan(&curStatus, &reportID); err != nil {
		return nil, mapPGError(err, "")
	}
	if curStatus != model.AppealPending {
		return nil, model.WrapError(model.ErrBadRequest, "banding ini sudah pernah ditinjau")
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE rating_appeals SET status = $1, reviewed_by = $2, admin_note = $3, reviewed_at = NOW() WHERE id = $4`,
		status, reviewerID, adminNote, appealID,
	); err != nil {
		return nil, mapPGError(err, "")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByReportID(ctx, reportID)
}
