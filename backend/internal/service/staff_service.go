package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/pkg/geoutil"
	"maleoreport/internal/repository"
)

type StaffService interface {
	ListMetrics(ctx context.Context) ([]model.StaffMetrics, error)
	ListNearest(ctx context.Context, reportID int64, lat, lng float64) ([]model.StaffMetrics, error)
	CreateStaff(ctx context.Context, adminID int64, req model.CreateStaffRequest) (*model.User, error)
	UpdateStaff(ctx context.Context, adminID, staffID int64, req model.UpdateStaffRequest) error
}

type staffService struct {
	users     repository.UserRepository
	regencies repository.RegencyRepository
	reports   repository.ReportRepository
	audit     *audit.Logger
}

func NewStaffService(users repository.UserRepository, regencies repository.RegencyRepository, reports repository.ReportRepository, auditLogger *audit.Logger) StaffService {
	return &staffService{users: users, regencies: regencies, reports: reports, audit: auditLogger}
}

func (s *staffService) ListMetrics(ctx context.Context) ([]model.StaffMetrics, error) {
	return s.users.ListStaffMetrics(ctx)
}

func containsInt64(list []int64, target int64) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func (s *staffService) ListNearest(ctx context.Context, reportID int64, lat, lng float64) ([]model.StaffMetrics, error) {
	var targetRegencyID, targetCategoryID int64
	if reportID > 0 {
		rep, err := s.reports.FindByID(ctx, reportID)
		if err != nil {
			return nil, err
		}
		lat = rep.Latitude
		lng = rep.Longitude
		targetRegencyID = rep.RegencyID
		targetCategoryID = rep.CategoryID
	}

	if !geoutil.IsValidCoord(lat, lng) {
		return nil, model.WrapError(model.ErrBadRequest, "koordinat acuan tidak valid")
	}

	allStaff, err := s.users.ListStaffMetrics(ctx)
	if err != nil {
		return nil, err
	}

	sameRegency := make([]model.StaffMetrics, 0, len(allStaff))
	matched := make([]model.StaffMetrics, 0, len(allStaff))
	hasActiveMatch := false

	for _, st := range allStaff {
		if targetRegencyID > 0 && (st.RegencyID == nil || *st.RegencyID != targetRegencyID) {
			continue
		}
		if st.Latitude != nil && st.Longitude != nil {
			d := geoutil.HaversineKM(lat, lng, *st.Latitude, *st.Longitude)
			st.DistanceKM = &d
		}
		if targetCategoryID > 0 && containsInt64(st.CategoryIDs, targetCategoryID) {
			st.MatchedCategory = true
			if st.IsActive {
				hasActiveMatch = true
			}
			matched = append(matched, st)
		}
		sameRegency = append(sameRegency, st)
	}

	// Prioritaskan tim yang bidang kategorinya cocok; fallback ke seluruh tim wilayah jika belum ada tim khusus.
	staff := sameRegency
	if hasActiveMatch {
		staff = matched
	}

	sort.SliceStable(staff, func(i, j int) bool {
		if staff[i].IsActive != staff[j].IsActive {
			return staff[i].IsActive
		}
		if staff[i].DistanceKM == nil {
			return false
		}
		if staff[j].DistanceKM == nil {
			return true
		}
		return *staff[i].DistanceKM < *staff[j].DistanceKM
	})

	return staff, nil
}

func (s *staffService) CreateStaff(ctx context.Context, adminID int64, req model.CreateStaffRequest) (*model.User, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if name == "" || email == "" || !strings.Contains(email, "@") {
		return nil, model.WrapError(model.ErrBadRequest, "nama tim dan email valid wajib diisi")
	}
	if len(req.Password) < 6 {
		return nil, model.WrapError(model.ErrBadRequest, "password minimal 6 karakter")
	}
	if req.RegencyID <= 0 {
		return nil, model.WrapError(model.ErrBadRequest, "wilayah kerja tim wajib dipilih")
	}

	cleanCats := make([]int64, 0, len(req.CategoryIDs))
	seenCat := make(map[int64]bool)
	for _, cid := range req.CategoryIDs {
		if cid > 0 && !seenCat[cid] {
			seenCat[cid] = true
			cleanCats = append(cleanCats, cid)
		}
	}
	if len(cleanCats) == 0 {
		return nil, model.WrapError(model.ErrBadRequest, "pilih minimal 1 bidang kategori yang ditangani tim")
	}

	reg, err := s.regencies.FindByID(ctx, req.RegencyID)
	if err != nil {
		return nil, model.WrapError(model.ErrBadRequest, "wilayah kerja tidak ditemukan")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	lat, lng := reg.CenterLat, reg.CenterLng
	if req.Latitude != nil && req.Longitude != nil && geoutil.IsValidCoord(*req.Latitude, *req.Longitude) {
		lat, lng = *req.Latitude, *req.Longitude
	}

	staff := &model.User{
		Name:           name,
		Email:          email,
		PasswordHash:   string(hash),
		Phone:          strings.TrimSpace(req.Phone),
		Role:           model.RolePetugas,
		RegencyID:      &reg.ID,
		RegencyName:    reg.Name,
		RegencyCode:    reg.Code,
		CategoryIDs:    cleanCats,
		MaxActiveTasks: 9999,
		IsActive:       true,
		Latitude:       &lat,
		Longitude:      &lng,
	}

	if err := s.users.CreateStaffAutoCode(ctx, staff, reg.Code); err != nil {
		return nil, err
	}

	code := ""
	if staff.StaffCode != nil {
		code = *staff.StaffCode
	}
	s.audit.Log("staff.create", adminID, code, staff.Name)
	return staff, nil
}

func (s *staffService) UpdateStaff(ctx context.Context, adminID, staffID int64, req model.UpdateStaffRequest) error {
	if req.Shift != nil {
		val := strings.ToLower(strings.TrimSpace(*req.Shift))
		if !model.IsValidShift(val) {
			return model.WrapError(model.ErrBadRequest, "shift harus pagi, sore, atau malam")
		}
		req.Shift = &val
	}
	if req.MaxActiveTasks != nil && *req.MaxActiveTasks <= 0 {
		return model.WrapError(model.ErrBadRequest, "maksimal tugas aktif minimal 1")
	}
	if err := s.users.UpdateStaffConfig(ctx, staffID, req); err != nil {
		return err
	}
	s.audit.Log("staff.update", adminID, fmt.Sprintf("staff:%d", staffID), "perbarui konfigurasi petugas")
	return nil
}
