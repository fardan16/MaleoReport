package repository

import (
	"context"
	"database/sql"

	"maleoreport/internal/model"
)

type categoryRepo struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepo{db: db}
}

func (r *categoryRepo) FindAll(ctx context.Context) ([]model.Category, error) {
	const q = `SELECT id, name, description, created_at FROM categories ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Category, 0)
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *categoryRepo) FindByID(ctx context.Context, id int64) (*model.Category, error) {
	const q = `SELECT id, name, description, created_at FROM categories WHERE id = $1`

	var c model.Category
	err := r.db.QueryRowContext(ctx, q, id).Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt)
	if err != nil {
		return nil, mapPGError(err, "")
	}
	return &c, nil
}

func (r *categoryRepo) Create(ctx context.Context, cat *model.Category) error {
	const q = `
		INSERT INTO categories (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, q, cat.Name, cat.Description).Scan(&cat.ID, &cat.CreatedAt)
	return mapPGError(err, "nama kategori sudah ada")
}

func (r *categoryRepo) Update(ctx context.Context, cat *model.Category) error {
	const q = `
		UPDATE categories SET name = $1, description = $2
		WHERE id = $3
		RETURNING created_at`

	err := r.db.QueryRowContext(ctx, q, cat.Name, cat.Description, cat.ID).Scan(&cat.CreatedAt)
	return mapPGError(err, "nama kategori sudah ada")
}

func (r *categoryRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM categories WHERE id = $1`, id)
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
