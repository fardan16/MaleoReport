package repository

import (
	"context"
	"database/sql"

	"maleoreport/internal/model"
)

type regencyRepo struct {
	db *sql.DB
}

func NewRegencyRepository(db *sql.DB) RegencyRepository {
	return &regencyRepo{db: db}
}

func (r *regencyRepo) FindAll(ctx context.Context) ([]model.Regency, error) {
	const q = `SELECT id, code, name, type, center_lat, center_lng, created_at FROM regencies ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Regency, 0)
	for rows.Next() {
		var reg model.Regency
		if err := rows.Scan(&reg.ID, &reg.Code, &reg.Name, &reg.Type, &reg.CenterLat, &reg.CenterLng, &reg.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, reg)
	}
	return list, rows.Err()
}

func (r *regencyRepo) FindByID(ctx context.Context, id int64) (*model.Regency, error) {
	const q = `SELECT id, code, name, type, center_lat, center_lng, created_at FROM regencies WHERE id = $1`

	var reg model.Regency
	err := r.db.QueryRowContext(ctx, q, id).Scan(&reg.ID, &reg.Code, &reg.Name, &reg.Type, &reg.CenterLat, &reg.CenterLng, &reg.CreatedAt)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return &reg, nil
}

func (r *regencyRepo) Create(ctx context.Context, reg *model.Regency) error {
	const q = `
		INSERT INTO regencies (code, name, type, center_lat, center_lng)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, q, reg.Code, reg.Name, reg.Type, reg.CenterLat, reg.CenterLng).Scan(&reg.ID, &reg.CreatedAt)
	return mapPGError(err, "kode atau nama wilayah sudah ada")
}

func (r *regencyRepo) Update(ctx context.Context, reg *model.Regency) error {
	const q = `
		UPDATE regencies SET code = $1, name = $2, type = $3, center_lat = $4, center_lng = $5
		WHERE id = $6
		RETURNING created_at`

	err := r.db.QueryRowContext(ctx, q, reg.Code, reg.Name, reg.Type, reg.CenterLat, reg.CenterLng, reg.ID).Scan(&reg.CreatedAt)
	return mapPGError(err, "kode atau nama wilayah sudah ada")
}

func (r *regencyRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM regencies WHERE id = $1`, id)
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
