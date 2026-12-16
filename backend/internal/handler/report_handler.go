package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"maleoreport/internal/middleware"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/response"
	"maleoreport/internal/service"
)

type ReportHandler struct {
	svc       service.ReportService
	uploadDir string
	exportDir string
}

func NewReportHandler(svc service.ReportService, uploadDir, exportDir string) *ReportHandler {
	return &ReportHandler{
		svc:       svc,
		uploadDir: uploadDir,
		exportDir: exportDir,
	}
}

func (h *ReportHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := model.ReportFilter{
		Status: strings.TrimSpace(q.Get("status")),
		Search: strings.TrimSpace(q.Get("search")),
	}
	if v, err := strconv.ParseInt(q.Get("category_id"), 10, 64); err == nil && v > 0 {
		filter.CategoryID = v
	}
	if v, err := strconv.ParseInt(q.Get("regency_id"), 10, 64); err == nil && v > 0 {
		filter.RegencyID = v
	}
	if v, err := strconv.Atoi(q.Get("month")); err == nil && v >= 1 && v <= 12 {
		filter.Month = v
	}
	if v, err := strconv.Atoi(q.Get("year")); err == nil && v >= 2000 {
		filter.Year = v
	}

	data, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar laporan", data)
}

func (h *ReportHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	q := r.URL.Query()
	filter := model.ReportFilter{
		UserID: claims.UserID,
		Status: strings.TrimSpace(q.Get("status")),
		Search: strings.TrimSpace(q.Get("search")),
	}
	if v, err := strconv.ParseInt(q.Get("category_id"), 10, 64); err == nil && v > 0 {
		filter.CategoryID = v
	}
	if v, err := strconv.ParseInt(q.Get("regency_id"), 10, 64); err == nil && v > 0 {
		filter.RegencyID = v
	}
	if v, err := strconv.Atoi(q.Get("month")); err == nil && v >= 1 && v <= 12 {
		filter.Month = v
	}
	if v, err := strconv.Atoi(q.Get("year")); err == nil && v >= 2000 {
		filter.Year = v
	}
	data, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar laporan saya", data)
}

func (h *ReportHandler) ListAssigned(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	filter := model.ReportFilter{
		AssignedTo: claims.UserID,
		Status:     strings.TrimSpace(r.URL.Query().Get("status")),
	}
	data, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar tugas petugas", data)
}

func (h *ReportHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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
	response.Success(w, http.StatusOK, "detail laporan", data)
}

func (h *ReportHandler) TrackByCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "ticketCode")
	data, err := h.svc.TrackByCode(r.Context(), code)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "hasil pelacakan tiket", data)
}

func (h *ReportHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	var req model.CreateReportRequest
	var uploaded []string

	if isMultipart(r) {
		photos, err := saveUploadedPhotos(w, r, h.uploadDir, "rep", model.MaxPhotosPerUpload)
		if err != nil {
			response.Error(w, err)
			return
		}
		uploaded = photos

		catID, _ := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
		regID, _ := strconv.ParseInt(r.FormValue("regency_id"), 10, 64)
		lat, _ := strconv.ParseFloat(r.FormValue("latitude"), 64)
		lng, _ := strconv.ParseFloat(r.FormValue("longitude"), 64)

		req = model.CreateReportRequest{
			CategoryID:  catID,
			RegencyID:   regID,
			Title:       r.FormValue("title"),
			Description: r.FormValue("description"),
			Address:     r.FormValue("address"),
			Latitude:    lat,
			Longitude:   lng,
			Photos:      photos,
		}
	} else {
		if err := decodeJSON(r, &req); err != nil {
			response.Error(w, err)
			return
		}
	}

	data, err := h.svc.Create(r.Context(), claims.UserID, req)
	if err != nil {
		cleanupPublicPhotos(h.uploadDir, uploaded)
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "laporan berhasil dibuat", data)
}

func (h *ReportHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req model.UpdateReportRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.Update(r.Context(), id, claims.UserID, claims.Role, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "laporan diperbarui", data)
}

func (h *ReportHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req model.UpdateStatusRequest
	var uploaded []string

	if isMultipart(r) {
		photos, err := saveUploadedPhotos(w, r, h.uploadDir, "log", model.MaxPhotosPerUpload)
		if err != nil {
			response.Error(w, err)
			return
		}
		uploaded = photos

		var assignedPtr *int64
		if rawAssigned := strings.TrimSpace(r.FormValue("assigned_to")); rawAssigned != "" {
			if v, err := strconv.ParseInt(rawAssigned, 10, 64); err == nil && v > 0 {
				assignedPtr = &v
			}
		}

		req = model.UpdateStatusRequest{
			Status:     r.FormValue("status"),
			Note:       r.FormValue("note"),
			AssignedTo: assignedPtr,
			Photos:     photos,
		}
	} else {
		if err := decodeJSON(r, &req); err != nil {
			response.Error(w, err)
			return
		}
	}

	data, err := h.svc.UpdateStatus(r.Context(), id, claims.UserID, claims.Role, req)
	if err != nil {
		cleanupPublicPhotos(h.uploadDir, uploaded)
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "status laporan diperbarui", data)
}

func (h *ReportHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	rep, err := h.svc.CanUploadPhoto(r.Context(), id, claims.UserID, claims.Role)
	if err != nil {
		response.Error(w, err)
		return
	}

	remaining := model.MaxPhotosPerUpload - len(rep.Photos)
	photos, err := saveUploadedPhotos(w, r, h.uploadDir, strings.ToLower(rep.TicketCode), remaining)
	if err != nil {
		response.Error(w, err)
		return
	}
	if len(photos) == 0 {
		response.Error(w, model.WrapError(model.ErrBadRequest, "field file 'photo' atau 'photos' wajib diunggah"))
		return
	}

	var updated *model.Report
	for _, p := range photos {
		updated, err = h.svc.AttachPhoto(r.Context(), id, claims.UserID, p)
		if err != nil {
			cleanupPublicPhotos(h.uploadDir, photos)
			response.Error(w, err)
			return
		}
	}
	response.Success(w, http.StatusOK, "foto bukti berhasil diunggah", updated)
}

func (h *ReportHandler) Rate(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req model.RateReportRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.RateReport(r.Context(), id, claims.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "rating dan ulasan tersimpan", data)
}

func (h *ReportHandler) SubmitAppeal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req model.CreateAppealRequest
	var uploaded []string

	if isMultipart(r) {
		photos, err := saveUploadedPhotos(w, r, h.uploadDir, "appeal", model.MaxPhotosPerUpload)
		if err != nil {
			response.Error(w, err)
			return
		}
		uploaded = photos
		req = model.CreateAppealRequest{
			Reason: r.FormValue("reason"),
			Photos: photos,
		}
	} else {
		if err := decodeJSON(r, &req); err != nil {
			response.Error(w, err)
			return
		}
	}

	data, err := h.svc.SubmitAppeal(r.Context(), id, claims.UserID, req)
	if err != nil {
		cleanupPublicPhotos(h.uploadDir, uploaded)
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "pengajuan banding dikirim", data)
}

func (h *ReportHandler) ListAppeals(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	data, err := h.svc.ListAppeals(r.Context(), status)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "daftar banding rating", data)
}

func (h *ReportHandler) ReviewAppeal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	appealID, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req model.ReviewAppealRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}
	data, err := h.svc.ReviewAppeal(r.Context(), appealID, claims.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "banding telah ditinjau", data)
}

func (h *ReportHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := parseID(r, "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), id, claims.UserID, claims.Role); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "laporan dihapus", nil)
}

func (h *ReportHandler) ExportJSON(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := model.ReportFilter{
		Status: strings.TrimSpace(q.Get("status")),
		Search: strings.TrimSpace(q.Get("search")),
	}
	if v, err := strconv.ParseInt(q.Get("category_id"), 10, 64); err == nil && v > 0 {
		filter.CategoryID = v
	}
	if v, err := strconv.ParseInt(q.Get("regency_id"), 10, 64); err == nil && v > 0 {
		filter.RegencyID = v
	}
	if v, err := strconv.Atoi(q.Get("month")); err == nil && v >= 1 && v <= 12 {
		filter.Month = v
	}
	if v, err := strconv.Atoi(q.Get("year")); err == nil && v >= 2000 {
		filter.Year = v
	}

	reports, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}

	payload := struct {
		ExportedAt time.Time      `json:"exported_at"`
		Total      int            `json:"total"`
		Reports    []model.Report `json:"reports"`
	}{
		ExportedAt: time.Now().UTC(),
		Total:      len(reports),
		Reports:    reports,
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		response.Error(w, err)
		return
	}

	if err := os.MkdirAll(h.exportDir, 0o755); err == nil {
		_ = os.WriteFile(filepath.Join(h.exportDir, "export-latest.json"), raw, 0o644)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="maleoreport-export.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (h *ReportHandler) Stats(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.Stats(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "statistik laporan", data)
}
