package service

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/pkg/geoutil"
	"maleoreport/internal/repository"
)

type ReportService interface {
	List(ctx context.Context, filter model.ReportFilter) ([]model.Report, error)
	GetByID(ctx context.Context, id int64) (*model.ReportDetail, error)
	TrackByCode(ctx context.Context, code string) (*model.ReportDetail, error)
	Create(ctx context.Context, userID int64, req model.CreateReportRequest) (*model.Report, error)
	Update(ctx context.Context, reportID, actorID int64, actorRole string, req model.UpdateReportRequest) (*model.Report, error)
	UpdateStatus(ctx context.Context, reportID, actorID int64, actorRole string, req model.UpdateStatusRequest) (*model.ReportDetail, error)
	CanUploadPhoto(ctx context.Context, reportID, actorID int64, actorRole string) (*model.Report, error)
	AttachPhoto(ctx context.Context, reportID, actorID int64, photoPath string) (*model.Report, error)
	RateReport(ctx context.Context, reportID, userID int64, req model.RateReportRequest) (*model.ReportDetail, error)
	SubmitAppeal(ctx context.Context, reportID, staffID int64, req model.CreateAppealRequest) (*model.RatingAppeal, error)
	ListAppeals(ctx context.Context, statusFilter string) ([]model.RatingAppeal, error)
	ReviewAppeal(ctx context.Context, appealID, adminID int64, req model.ReviewAppealRequest) (*model.RatingAppeal, error)
	Delete(ctx context.Context, reportID, actorID int64, actorRole string) error
	Stats(ctx context.Context) (*model.StatsSummary, error)
	MonthlyAssignedSummary(ctx context.Context, staffID int64, month, year int) (*model.MonthlyStaffReport, error)
	ListStaffMetrics(ctx context.Context) ([]model.StaffMetrics, error)
}

type reportService struct {
	repo    repository.ReportRepository
	appeals repository.AppealRepository
	users   repository.UserRepository
	audit   *audit.Logger
}

func NewReportService(repo repository.ReportRepository, appeals repository.AppealRepository, users repository.UserRepository, auditLogger *audit.Logger) ReportService {
	return &reportService{repo: repo, appeals: appeals, users: users, audit: auditLogger}
}

func (s *reportService) List(ctx context.Context, filter model.ReportFilter) ([]model.Report, error) {
	if filter.Status != "" && !model.IsValidStatus(filter.Status) {
		return nil, model.WrapError(model.ErrBadRequest, "filter status tidak valid")
	}
	return s.repo.FindAll(ctx, filter)
}

func (s *reportService) buildDetail(ctx context.Context, rep *model.Report) (*model.ReportDetail, error) {
	logs, err := s.repo.FindLogsByReportID(ctx, rep.ID)
	if err != nil {
		return nil, err
	}
	var appeal *model.RatingAppeal
	if s.appeals != nil {
		appeal, err = s.appeals.FindByReportID(ctx, rep.ID)
		if err != nil {
			return nil, err
		}
	}
	return &model.ReportDetail{Report: *rep, Logs: logs, Appeal: appeal}, nil
}

func (s *reportService) GetByID(ctx context.Context, id int64) (*model.ReportDetail, error) {
	rep, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.buildDetail(ctx, rep)
}

func (s *reportService) TrackByCode(ctx context.Context, code string) (*model.ReportDetail, error) {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	if normalized == "" {
		return nil, model.WrapError(model.ErrBadRequest, "kode tiket wajib diisi")
	}

	rep, err := s.repo.FindByTicketCode(ctx, normalized)
	if err != nil {
		return nil, err
	}
	return s.buildDetail(ctx, rep)
}

func (s *reportService) Create(ctx context.Context, userID int64, req model.CreateReportRequest) (*model.Report, error) {
	title := strings.TrimSpace(req.Title)
	desc := strings.TrimSpace(req.Description)
	addr := strings.TrimSpace(req.Address)

	if req.CategoryID <= 0 || req.RegencyID <= 0 {
		return nil, model.WrapError(model.ErrBadRequest, "kategori dan wilayah wajib dipilih")
	}
	if title == "" || desc == "" || addr == "" {
		return nil, model.WrapError(model.ErrBadRequest, "judul, deskripsi, dan alamat wajib diisi")
	}
	if !geoutil.IsValidCoord(req.Latitude, req.Longitude) {
		return nil, model.WrapError(model.ErrBadRequest, "lokasi GPS/peta wajib disertakan")
	}
	if len(req.Photos) < 1 || len(req.Photos) > model.MaxPhotosPerUpload {
		return nil, model.WrapErrorf(model.ErrBadRequest, "pelapor wajib mengunggah minimal 1 dan maksimal %d foto bukti", model.MaxPhotosPerUpload)
	}

	rep := &model.Report{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		RegencyID:   req.RegencyID,
		Title:       title,
		Description: desc,
		Address:     addr,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Photos:      req.Photos,
	}

	if err := s.repo.CreateWithInitialLog(ctx, rep, "Laporan dibuat oleh warga"); err != nil {
		return nil, err
	}

	full, err := s.repo.FindByID(ctx, rep.ID)
	if err != nil {
		return rep, nil
	}

	s.audit.Log("report.create", userID, full.TicketCode, full.Title)
	return full, nil
}

func (s *reportService) Update(ctx context.Context, reportID, actorID int64, actorRole string, req model.UpdateReportRequest) (*model.Report, error) {
	existing, err := s.repo.FindByID(ctx, reportID)
	if err != nil {
		return nil, err
	}

	if actorRole != model.RoleAdmin {
		if existing.UserID != actorID {
			return nil, model.WrapError(model.ErrForbidden, "hanya pelapor atau admin yang dapat mengubah laporan ini")
		}
		if existing.Status != model.StatusPending {
			return nil, model.WrapError(model.ErrForbidden, "laporan yang sudah diproses tidak dapat diubah")
		}
	}

	if req.CategoryID != nil {
		if *req.CategoryID <= 0 {
			return nil, model.WrapError(model.ErrBadRequest, "category_id tidak valid")
		}
		existing.CategoryID = *req.CategoryID
	}
	if req.RegencyID != nil {
		if *req.RegencyID <= 0 {
			return nil, model.WrapError(model.ErrBadRequest, "regency_id tidak valid")
		}
		existing.RegencyID = *req.RegencyID
	}
	if req.Title != nil {
		val := strings.TrimSpace(*req.Title)
		if val == "" {
			return nil, model.WrapError(model.ErrBadRequest, "judul tidak boleh kosong")
		}
		existing.Title = val
	}
	if req.Description != nil {
		val := strings.TrimSpace(*req.Description)
		if val == "" {
			return nil, model.WrapError(model.ErrBadRequest, "deskripsi tidak boleh kosong")
		}
		existing.Description = val
	}
	if req.Address != nil {
		val := strings.TrimSpace(*req.Address)
		if val == "" {
			return nil, model.WrapError(model.ErrBadRequest, "alamat tidak boleh kosong")
		}
		existing.Address = val
	}
	if req.Latitude != nil && req.Longitude != nil {
		if !geoutil.IsValidCoord(*req.Latitude, *req.Longitude) {
			return nil, model.WrapError(model.ErrBadRequest, "koordinat lokasi tidak valid")
		}
		existing.Latitude = *req.Latitude
		existing.Longitude = *req.Longitude
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	updated, err := s.repo.FindByID(ctx, existing.ID)
	if err != nil {
		return existing, nil
	}

	s.audit.Log("report.update", actorID, updated.TicketCode, updated.Title)
	return updated, nil
}

func (s *reportService) UpdateStatus(ctx context.Context, reportID, actorID int64, actorRole string, req model.UpdateStatusRequest) (*model.ReportDetail, error) {
	nextStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if !model.IsValidStatus(nextStatus) {
		return nil, model.WrapError(model.ErrBadRequest, "status tidak valid")
	}
	if len(req.Photos) > model.MaxPhotosPerUpload {
		return nil, model.WrapErrorf(model.ErrBadRequest, "maksimal %d foto per pembaruan status", model.MaxPhotosPerUpload)
	}
	// Admin hanya memverifikasi dan menyalurkan laporan, tidak mengunggah foto lapangan
	if actorRole == model.RoleAdmin && len(req.Photos) > 0 {
		return nil, model.WrapError(model.ErrForbidden, "admin tidak dapat mengunggah foto pada tindak lanjut laporan")
	}
	// Wajib minimal 1 foto bukti saat menandai laporan selesai
	if nextStatus == model.StatusResolved && len(req.Photos) < 1 {
		return nil, model.WrapError(model.ErrBadRequest, "foto bukti penyelesaian wajib diunggah (minimal 1 foto)")
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = fmt.Sprintf("Status diperbarui menjadi %s", nextStatus)
	}

	updated, err := s.repo.UpdateStatusWithLog(ctx, reportID, actorID, actorRole, nextStatus, note, req.AssignedTo, req.Photos)
	if err != nil {
		return nil, err
	}

	s.audit.Log("report.status", actorID, updated.TicketCode, fmt.Sprintf("status -> %s", nextStatus))
	return s.buildDetail(ctx, updated)
}

func (s *reportService) CanUploadPhoto(ctx context.Context, reportID, actorID int64, actorRole string) (*model.Report, error) {
	rep, err := s.repo.FindByID(ctx, reportID)
	if err != nil {
		return nil, err
	}
	if actorRole == model.RoleAdmin || rep.UserID != actorID {
		return nil, model.WrapError(model.ErrForbidden, "hanya warga pelapor yang dapat menambah foto bukti awal")
	}
	if rep.Status != model.StatusPending {
		return nil, model.WrapError(model.ErrForbidden, "foto bukti awal hanya dapat ditambah saat status laporan masih menunggu")
	}
	if len(rep.Photos) >= model.MaxPhotosPerUpload {
		return nil, model.WrapErrorf(model.ErrBadRequest, "batas maksimal %d foto pelapor telah tercapai", model.MaxPhotosPerUpload)
	}
	return rep, nil
}

func (s *reportService) AttachPhoto(ctx context.Context, reportID, actorID int64, photoPath string) (*model.Report, error) {
	if err := s.repo.AppendPhoto(ctx, reportID, photoPath, model.MaxPhotosPerUpload); err != nil {
		return nil, err
	}
	rep, err := s.repo.FindByID(ctx, reportID)
	if err != nil {
		return nil, err
	}
	s.audit.Log("report.photo", actorID, rep.TicketCode, photoPath)
	return rep, nil
}

func (s *reportService) RateReport(ctx context.Context, reportID, userID int64, req model.RateReportRequest) (*model.ReportDetail, error) {
	if req.Rating < 1 || req.Rating > 5 {
		return nil, model.WrapError(model.ErrBadRequest, "rating harus bernilai antara 1 sampai 5")
	}

	feedback := strings.TrimSpace(req.Feedback)
	if req.Rating <= 3 && len(feedback) < 15 {
		return nil, model.WrapError(model.ErrBadRequest, "alasan wajib diisi minimal 15 karakter untuk rating 1-3 bintang")
	}

	updated, err := s.repo.SubmitRating(ctx, reportID, userID, req.Rating, feedback)
	if err != nil {
		return nil, err
	}

	s.audit.Log("report.rating", userID, updated.TicketCode, fmt.Sprintf("rating=%d", req.Rating))
	return s.buildDetail(ctx, updated)
}

func (s *reportService) SubmitAppeal(ctx context.Context, reportID, staffID int64, req model.CreateAppealRequest) (*model.RatingAppeal, error) {
	rep, err := s.repo.FindByID(ctx, reportID)
	if err != nil {
		return nil, err
	}
	if rep.AssignedTo == nil || *rep.AssignedTo != staffID {
		return nil, model.WrapError(model.ErrForbidden, "hanya petugas penanggung jawab yang dapat mengajukan banding")
	}
	if rep.Rating == nil {
		return nil, model.WrapError(model.ErrBadRequest, "banding hanya dapat diajukan setelah laporan diberi rating")
	}

	reason := strings.TrimSpace(req.Reason)
	if len(reason) < 15 {
		return nil, model.WrapError(model.ErrBadRequest, "alasan banding wajib diisi minimal 15 karakter")
	}
	if len(req.Photos) < 1 || len(req.Photos) > model.MaxPhotosPerUpload {
		return nil, model.WrapErrorf(model.ErrBadRequest, "banding wajib melampirkan minimal 1 dan maksimal %d foto bukti", model.MaxPhotosPerUpload)
	}

	appeal := &model.RatingAppeal{
		ReportID: reportID,
		StaffID:  staffID,
		Reason:   reason,
		Photos:   req.Photos,
	}
	if err := s.appeals.Create(ctx, appeal); err != nil {
		return nil, err
	}

	full, err := s.appeals.FindByReportID(ctx, reportID)
	if err != nil || full == nil {
		return appeal, nil
	}

	s.audit.Log("appeal.create", staffID, rep.TicketCode, "pengajuan banding rating")
	return full, nil
}

func (s *reportService) ListAppeals(ctx context.Context, statusFilter string) ([]model.RatingAppeal, error) {
	if statusFilter != "" && statusFilter != model.AppealPending && statusFilter != model.AppealApproved && statusFilter != model.AppealRejected {
		return nil, model.WrapError(model.ErrBadRequest, "filter status banding tidak valid")
	}
	return s.appeals.FindAll(ctx, statusFilter)
}

func (s *reportService) ReviewAppeal(ctx context.Context, appealID, adminID int64, req model.ReviewAppealRequest) (*model.RatingAppeal, error) {
	decision := strings.ToLower(strings.TrimSpace(req.Status))
	if decision != model.AppealApproved && decision != model.AppealRejected {
		return nil, model.WrapError(model.ErrBadRequest, "keputusan banding harus 'approved' atau 'rejected'")
	}

	note := strings.TrimSpace(req.AdminNote)
	if note == "" {
		note = fmt.Sprintf("Banding %s oleh admin", decision)
	}

	reviewed, err := s.appeals.Review(ctx, appealID, adminID, decision, note)
	if err != nil {
		return nil, err
	}
	s.audit.Log("appeal.review", adminID, fmt.Sprintf("appeal:%d", appealID), decision)
	return reviewed, nil
}

func (s *reportService) Delete(ctx context.Context, reportID, actorID int64, actorRole string) error {
	existing, err := s.repo.FindByID(ctx, reportID)
	if err != nil {
		return err
	}

	if actorRole != model.RoleAdmin {
		if existing.UserID != actorID {
			return model.WrapError(model.ErrForbidden, "hanya pelapor atau admin yang dapat menghapus laporan ini")
		}
		if existing.Status != model.StatusPending {
			return model.WrapError(model.ErrForbidden, "laporan yang sudah diproses tidak dapat dihapus")
		}
	}

	if err := s.repo.Delete(ctx, reportID); err != nil {
		return err
	}
	for _, p := range existing.Photos {
		base := filepath.Base(p)
		if !strings.HasPrefix(base, "seed-") {
			_ = os.Remove(strings.TrimPrefix(p, "/"))
		}
	}

	s.audit.Log("report.delete", actorID, existing.TicketCode, existing.Title)
	return nil
}

func (s *reportService) Stats(ctx context.Context) (*model.StatsSummary, error) {
	return s.repo.GetStats(ctx)
}

func (s *reportService) ListStaffMetrics(ctx context.Context) ([]model.StaffMetrics, error) {
	return s.users.ListStaffMetrics(ctx)
}

func (s *reportService) MonthlyAssignedSummary(ctx context.Context, staffID int64, month, year int) (*model.MonthlyStaffReport, error) {
	user, err := s.users.FindByID(ctx, staffID)
	if err != nil {
		return nil, err
	}

	reports, err := s.repo.FindAll(ctx, model.ReportFilter{
		AssignedTo: staffID,
		Month:      month,
		Year:       year,
	})
	if err != nil {
		return nil, err
	}

	code := ""
	if user.StaffCode != nil {
		code = *user.StaffCode
	}

	res := &model.MonthlyStaffReport{
		Month:       month,
		Year:        year,
		StaffCode:   code,
		StaffName:   user.Name,
		RegencyName: user.RegencyName,
		Total:       len(reports),
		Reports:     reports,
	}

	var ratingSum int
	for _, r := range reports {
		switch r.Status {
		case model.StatusVerified, model.StatusInProgress:
			res.Active++
		case model.StatusResolved:
			res.Resolved++
		case model.StatusRejected:
			res.Rejected++
		}
		if r.Rating != nil && (r.AppealStatus == nil || *r.AppealStatus != model.AppealApproved) {
			ratingSum += *r.Rating
			res.RatingCount++
		}
	}

	if res.Total > 0 {
		res.CompletionRate = math.Round((float64(res.Resolved)/float64(res.Total))*1000) / 10
	}
	if res.RatingCount > 0 {
		res.AvgRating = math.Round((float64(ratingSum)/float64(res.RatingCount))*10) / 10
	}
	return res, nil
}
