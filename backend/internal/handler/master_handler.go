package handler

import (
	"net/http"

	"maleoreport/internal/middleware"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/response"
	"maleoreport/internal/service"
)

type CategoryHandler struct {
	svc service.CategoryService
}

func NewCategoryHandler(svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.List(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar kategori", data)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "detail kategori", data)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	var req model.CategoryRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.Create(r.Context(), claims.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "kategori ditambahkan", data)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req model.CategoryRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.Update(r.Context(), claims.UserID, id, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "kategori diperbarui", data)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), claims.UserID, id); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "kategori dihapus", nil)
}

type RegencyHandler struct {
	svc service.RegencyService
}

func NewRegencyHandler(svc service.RegencyService) *RegencyHandler {
	return &RegencyHandler{svc: svc}
}

func (h *RegencyHandler) List(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.List(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar wilayah Sulawesi Tengah", data)
}

func (h *RegencyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "detail wilayah", data)
}

func (h *RegencyHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	var req model.RegencyRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.Create(r.Context(), claims.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "wilayah ditambahkan", data)
}

func (h *RegencyHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req model.RegencyRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.Update(r.Context(), claims.UserID, id, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "wilayah diperbarui", data)
}

func (h *RegencyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), claims.UserID, id); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "wilayah dihapus", nil)
}
