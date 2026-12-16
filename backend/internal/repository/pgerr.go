package repository

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"maleoreport/internal/model"
)

func mapPGError(err error, conflictMsg string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			if conflictMsg != "" {
				return model.WrapError(model.ErrConflict, conflictMsg)
			}
			return model.ErrConflict
		case "23503":
			return model.WrapError(model.ErrBadRequest, "referensi data tidak valid atau masih digunakan")
		case "22P02", "23514":
			return model.WrapError(model.ErrBadRequest, "nilai field tidak valid")
		}
	}
	return err
}
