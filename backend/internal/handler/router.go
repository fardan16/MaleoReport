package handler

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"maleoreport/internal/middleware"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/pkg/response"
)

type RouterDeps struct {
	DB          *sql.DB
	JWTMgr      *jwtutil.Manager
	OnSeen      func(context.Context, int64)
	UploadDir   string
	FrontendDir string
	Auth        *AuthHandler
	Category    *CategoryHandler
	Regency     *RegencyHandler
	Report      *ReportHandler
	Staff       *StaffHandler
}

func NewRouter(d RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Disposition"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if err := d.DB.PingContext(ctx); err != nil {
			response.JSON(w, http.StatusServiceUnavailable, response.Envelope{
				Success: false,
				Message: "database tidak terhubung",
			})
			return
		}
		stats := d.DB.Stats()
		response.Success(w, http.StatusOK, "MaleoReport API aktif", map[string]any{
			"status":          "ok",
			"db_open_conns":   stats.OpenConnections,
			"db_idle_conns":   stats.Idle,
			"db_in_use_conns": stats.InUse,
		})
	})

	fileServer := http.StripPrefix("/uploads/", http.FileServer(http.Dir(d.UploadDir)))
	r.Handle("/uploads/*", fileServer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", d.Auth.Register)
			r.Post("/login", d.Auth.Login)
			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(d.JWTMgr, d.OnSeen))
				r.Get("/me", d.Auth.Me)
				r.Put("/me", d.Auth.UpdateMe)
				r.Put("/password", d.Auth.ChangePassword)
			})
		})

		r.Get("/stats", d.Report.Stats)
		r.Get("/categories", d.Category.List)
		r.Get("/categories/{id}", d.Category.GetByID)
		r.Get("/regencies", d.Regency.List)
		r.Get("/regencies/{id}", d.Regency.GetByID)
		r.Get("/reports", d.Report.List)
		r.Get("/reports/track/{ticketCode}", d.Report.TrackByCode)
		r.Get("/reports/{id}", d.Report.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(d.JWTMgr, d.OnSeen))

			r.Get("/reports/mine", d.Report.ListMine)
			r.Post("/reports", d.Report.Create)
			r.Put("/reports/{id}", d.Report.Update)
			r.Post("/reports/{id}/photo", d.Report.UploadPhoto)
			r.Post("/reports/{id}/rating", d.Report.Rate)
			r.Delete("/reports/{id}", d.Report.Delete)

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(model.RolePetugas))
				r.Get("/reports/assigned", d.Report.ListAssigned)
				r.Get("/reports/assigned/monthly", d.Report.MonthlyAssigned)
				r.Get("/reports/assigned/export/excel", d.Report.ExportStaffMonthlyExcel)
				r.Post("/reports/{id}/appeal", d.Report.SubmitAppeal)
			})

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(model.RolePetugas, model.RoleAdmin))
				r.Patch("/reports/{id}/status", d.Report.UpdateStatus)
			})

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(model.RoleAdmin))

				r.Post("/categories", d.Category.Create)
				r.Put("/categories/{id}", d.Category.Update)
				r.Delete("/categories/{id}", d.Category.Delete)

				r.Post("/regencies", d.Regency.Create)
				r.Put("/regencies/{id}", d.Regency.Update)
				r.Delete("/regencies/{id}", d.Regency.Delete)

				r.Get("/reports/export", d.Report.ExportJSON)
				r.Get("/reports/export/excel", d.Report.ExportAdminExcel)

				if d.Staff != nil {
					r.Get("/admin/staff", d.Staff.ListMetrics)
					r.Get("/admin/staff/nearest", d.Staff.ListNearest)
					r.Post("/admin/staff", d.Staff.Create)
					r.Patch("/admin/staff/{id}", d.Staff.Update)
				}

				r.Get("/admin/appeals", d.Report.ListAppeals)
				r.Patch("/admin/appeals/{id}", d.Report.ReviewAppeal)
			})
		})
	})

	// Sajikan frontend pada port yang sama jika folder tersedia
	if d.FrontendDir != "" {
		if info, err := os.Stat(d.FrontendDir); err == nil && info.IsDir() {
			feServer := http.FileServer(http.Dir(d.FrontendDir))
			r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
				if strings.HasPrefix(req.URL.Path, "/api/") || strings.HasPrefix(req.URL.Path, "/uploads/") {
					http.NotFound(w, req)
					return
				}
				target := filepath.Join(d.FrontendDir, filepath.Clean(req.URL.Path))
				if st, err := os.Stat(target); err != nil || st.IsDir() {
					http.ServeFile(w, req, filepath.Join(d.FrontendDir, "index.html"))
					return
				}
				feServer.ServeHTTP(w, req)
			})
		}
	}

	return r
}
