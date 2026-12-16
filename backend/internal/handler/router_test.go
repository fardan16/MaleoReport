package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/service"
)

type stubCategorySvc struct {
	items []model.Category
}

func (s *stubCategorySvc) List(ctx context.Context) ([]model.Category, error) {
	return s.items, nil
}
func (s *stubCategorySvc) GetByID(ctx context.Context, id int64) (*model.Category, error) {
	for _, c := range s.items {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, model.ErrNotFound
}
func (s *stubCategorySvc) Create(ctx context.Context, actorID int64, req model.CategoryRequest) (*model.Category, error) {
	c := model.Category{ID: int64(len(s.items) + 1), Name: req.Name, Description: req.Description}
	s.items = append(s.items, c)
	return &c, nil
}
func (s *stubCategorySvc) Update(ctx context.Context, actorID, id int64, req model.CategoryRequest) (*model.Category, error) {
	return &model.Category{ID: id, Name: req.Name, Description: req.Description}, nil
}
func (s *stubCategorySvc) Delete(ctx context.Context, actorID, id int64) error { return nil }

var _ service.CategoryService = (*stubCategorySvc)(nil)

func TestRouterAuthAndRoleGuard(t *testing.T) {
	jwtMgr := jwtutil.NewManager("test-secret", time.Hour)
	catSvc := &stubCategorySvc{
		items: []model.Category{{ID: 1, Name: "Jalan & Jembatan"}},
	}

	r := NewRouter(RouterDeps{
		JWTMgr:   jwtMgr,
		Category: NewCategoryHandler(catSvc),
		Regency:  NewRegencyHandler(nil),
		Auth:     NewAuthHandler(nil),
		Report:   NewReportHandler(nil, t.TempDir(), t.TempDir()),
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /categories: got %d, want 200", rec.Code)
	}

	body, _ := json.Marshal(model.CategoryRequest{Name: "Air Bersih"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/categories", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /categories without token: got %d, want 401", rec.Code)
	}

	wargaToken, _ := jwtMgr.Generate(2, "warga@maleoreport.id", model.RoleWarga)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/categories", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+wargaToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /categories as warga: got %d, want 403", rec.Code)
	}

	adminToken, _ := jwtMgr.Generate(1, "admin@maleoreport.id", model.RoleAdmin)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/categories", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /categories as admin: got %d, want 201", rec.Code)
	}
}
