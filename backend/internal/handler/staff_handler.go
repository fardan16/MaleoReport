package handler

import (
	"net/http"
	"strconv"

	"maleoreport/internal/middleware"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/response"
	"maleoreport/internal/service"
)

type StaffHandler struct {
	svc service.StaffService
}

func NewStaffHandler(svc service.StaffService) *StaffHandler {
	return &StaffHandler{svc: svc}
}

func (h *StaffHandler) ListMetrics(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.ListMetrics(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar dan kinerja petugas", data)
}

func (h *StaffHandler) ListNearest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	reportID, _ := strconv.ParseInt(q.Get("report_id"), 10, 64)
	lat, _ := strconv.ParseFloat(q.Get("lat"), 64)
	lng, _ := strconv.ParseFloat(q.Get("lng"), 64)

	data, err := h.svc.ListNearest(r.Context(), reportID, lat, lng)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar petugas terdekat", data)
}

func (h *StaffHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	var req model.CreateStaffRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	data, err := h.svc.CreateStaff(r.Context(), claims.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "petugas berhasil ditambahkan", data)
}

func (h *StaffHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req model.UpdateStaffRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.UpdateStaff(r.Context(), claims.UserID, id, req); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "konfigurasi petugas diperbarui", nil)
}
