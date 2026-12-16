package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data sudah ada")
	ErrBadRequest   = errors.New("permintaan tidak valid")
	ErrUnauthorized = errors.New("tidak terautentikasi")
	ErrForbidden    = errors.New("akses ditolak")
)

type AppError struct {
	Base    error
	Message string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Base.Error()
}

func (e *AppError) Unwrap() error {
	return e.Base
}

func WrapError(base error, msg string) error {
	return &AppError{Base: base, Message: msg}
}

func WrapErrorf(base error, format string, args ...any) error {
	return &AppError{Base: base, Message: fmt.Sprintf(format, args...)}
}
