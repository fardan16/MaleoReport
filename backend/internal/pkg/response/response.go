package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"maleoreport/internal/model"
)

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func JSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, status int, message string, data any) {
	JSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "terjadi kesalahan pada server"

	switch {
	case errors.Is(err, model.ErrBadRequest):
		status = http.StatusBadRequest
		msg = err.Error()
	case errors.Is(err, model.ErrUnauthorized):
		status = http.StatusUnauthorized
		msg = err.Error()
	case errors.Is(err, model.ErrForbidden):
		status = http.StatusForbidden
		msg = err.Error()
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		msg = err.Error()
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
		msg = err.Error()
	}

	JSON(w, status, Envelope{
		Success: false,
		Message: msg,
	})
}
