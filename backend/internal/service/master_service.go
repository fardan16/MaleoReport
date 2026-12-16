package service

import (
	"context"
	"fmt"
	"strings"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/repository"
)

type CategoryService interface {
	List(ctx context.Context) ([]model.Category, error)
	GetByID(ctx context.Context, id int64) (*model.Category, error)
	Create(ctx context.Context, actorID int64, req model.CategoryRequest) (*model.Category, error)
	Update(ctx context.Context, actorID, id int64, req model.CategoryRequest) (*model.Category, error)
	Delete(ctx context.Context, actorID, id int64) error
}

type categoryService struct {
	repo  repository.CategoryRepository
	audit *audit.Logger
}

func NewCategoryService(repo repository.CategoryRepository, auditLogger *audit.Logger) CategoryService {
	return &categoryService{repo: repo, audit: auditLogger}
}

func (s *categoryService) List(ctx context.Context) ([]model.Category, error) {
	return s.repo.FindAll(ctx)
}

func (s *categoryService) GetByID(ctx context.Context, id int64) (*model.Category, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *categoryService) Create(ctx context.Context, actorID int64, req model.CategoryRequest) (*model.Category, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, model.WrapError(model.ErrBadRequest, "nama kategori wajib diisi")
	}

	cat := &model.Category{
		Name:        name,
		Description: strings.TrimSpace(req.Description),
	}
	if err := s.repo.Create(ctx, cat); err != nil {
		return nil, err
	}

	s.audit.Log("category.create", actorID, fmt.Sprintf("category:%d", cat.ID), cat.Name)
	return cat, nil
}

func (s *categoryService) Update(ctx context.Context, actorID, id int64, req model.CategoryRequest) (*model.Category, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, model.WrapError(model.ErrBadRequest, "nama kategori wajib diisi")
	}

	cat := &model.Category{
		ID:          id,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
	}
	if err := s.repo.Update(ctx, cat); err != nil {
		return nil, err
	}

	s.audit.Log("category.update", actorID, fmt.Sprintf("category:%d", id), cat.Name)
	return cat, nil
}

func (s *categoryService) Delete(ctx context.Context, actorID, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit.Log("category.delete", actorID, fmt.Sprintf("category:%d", id), "hapus kategori")
	return nil
}

type RegencyService interface {
	List(ctx context.Context) ([]model.Regency, error)
	GetByID(ctx context.Context, id int64) (*model.Regency, error)
	Create(ctx context.Context, actorID int64, req model.RegencyRequest) (*model.Regency, error)
	Update(ctx context.Context, actorID, id int64, req model.RegencyRequest) (*model.Regency, error)
	Delete(ctx context.Context, actorID, id int64) error
}

type regencyService struct {
	repo  repository.RegencyRepository
	audit *audit.Logger
}

func NewRegencyService(repo repository.RegencyRepository, auditLogger *audit.Logger) RegencyService {
	return &regencyService{repo: repo, audit: auditLogger}
}

func (s *regencyService) List(ctx context.Context) ([]model.Regency, error) {
	return s.repo.FindAll(ctx)
}

func (s *regencyService) GetByID(ctx context.Context, id int64) (*model.Regency, error) {
	return s.repo.FindByID(ctx, id)
}

func normalizeRegencyCode(code, name string) string {
	c := strings.ToUpper(strings.TrimSpace(code))
	if c != "" {
		return c
	}
	cleaned := strings.ToUpper(strings.TrimSpace(name))
	cleaned = strings.TrimPrefix(cleaned, "KOTA ")
	cleaned = strings.TrimPrefix(cleaned, "KABUPATEN ")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if len(cleaned) >= 3 {
		return cleaned[:3]
	}
	return cleaned
}

func (s *regencyService) Create(ctx context.Context, actorID int64, req model.RegencyRequest) (*model.Regency, error) {
	name := strings.TrimSpace(req.Name)
	regType := strings.ToLower(strings.TrimSpace(req.Type))
	if name == "" || (regType != "kota" && regType != "kabupaten") {
		return nil, model.WrapError(model.ErrBadRequest, "nama wilayah wajib diisi dan tipe harus 'kota' atau 'kabupaten'")
	}

	code := normalizeRegencyCode(req.Code, name)
	lat, lng := req.CenterLat, req.CenterLng
	if lat == 0 && lng == 0 {
		lat, lng = -0.8917, 119.8707
	}

	reg := &model.Regency{Code: code, Name: name, Type: regType, CenterLat: lat, CenterLng: lng}
	if err := s.repo.Create(ctx, reg); err != nil {
		return nil, err
	}

	s.audit.Log("regency.create", actorID, fmt.Sprintf("regency:%d", reg.ID), reg.Name)
	return reg, nil
}

func (s *regencyService) Update(ctx context.Context, actorID, id int64, req model.RegencyRequest) (*model.Regency, error) {
	name := strings.TrimSpace(req.Name)
	regType := strings.ToLower(strings.TrimSpace(req.Type))
	if name == "" || (regType != "kota" && regType != "kabupaten") {
		return nil, model.WrapError(model.ErrBadRequest, "nama wilayah wajib diisi dan tipe harus 'kota' atau 'kabupaten'")
	}

	code := normalizeRegencyCode(req.Code, name)
	lat, lng := req.CenterLat, req.CenterLng
	if lat == 0 && lng == 0 {
		lat, lng = -0.8917, 119.8707
	}

	reg := &model.Regency{ID: id, Code: code, Name: name, Type: regType, CenterLat: lat, CenterLng: lng}
	if err := s.repo.Update(ctx, reg); err != nil {
		return nil, err
	}

	s.audit.Log("regency.update", actorID, fmt.Sprintf("regency:%d", id), reg.Name)
	return reg, nil
}

func (s *regencyService) Delete(ctx context.Context, actorID, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit.Log("regency.delete", actorID, fmt.Sprintf("regency:%d", id), "hapus wilayah")
	return nil
}
