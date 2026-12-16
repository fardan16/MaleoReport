package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"maleoreport/internal/config"
	"maleoreport/internal/database"
	"maleoreport/internal/handler"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/repository"
	"maleoreport/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	migCtx, cancelMig := context.WithTimeout(context.Background(), 15*time.Second)
	if err := database.RunMigrations(migCtx, db, "migrations"); err != nil {
		cancelMig()
		log.Fatalf("migration failed: %v", err)
	}
	cancelMig()

	auditLogger, err := audit.NewLogger(cfg.LogFile, 128)
	if err != nil {
		log.Fatalf("audit logger init failed: %v", err)
	}
	defer auditLogger.Close()

	jwtMgr := jwtutil.NewManager(cfg.JWTSecret, cfg.JWTExpire)

	userRepo := repository.NewUserRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	regRepo := repository.NewRegencyRepository(db)
	repRepo := repository.NewReportRepository(db)
	appealRepo := repository.NewAppealRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtMgr, auditLogger)
	catSvc := service.NewCategoryService(catRepo, auditLogger)
	regSvc := service.NewRegencyService(regRepo, auditLogger)
	repSvc := service.NewReportService(repRepo, appealRepo, userRepo, auditLogger)
	staffSvc := service.NewStaffService(userRepo, regRepo, repRepo, auditLogger)

	router := handler.NewRouter(handler.RouterDeps{
		DB:          db,
		JWTMgr:      jwtMgr,
		OnSeen:      authSvc.TouchLastSeen,
		UploadDir:   cfg.UploadDir,
		FrontendDir: cfg.FrontendDir,
		Auth:        handler.NewAuthHandler(authSvc),
		Category:    handler.NewCategoryHandler(catSvc),
		Regency:     handler.NewRegencyHandler(regSvc),
		Report:      handler.NewReportHandler(repSvc, cfg.UploadDir, filepath.Dir(cfg.LogFile)),
		Staff:       handler.NewStaffHandler(staffSvc),
	})

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("MaleoReport API running on http://localhost:%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
