//go:build integration

package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"maleoreport/internal/config"
	"maleoreport/internal/database"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/repository"
	"maleoreport/internal/service"
)

func TestLiveEndToEnd(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := database.RunMigrations(ctx, db, "migrations"); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "activity.log")
	uploadDir := filepath.Join(tmpDir, "uploads")
	exportDir := filepath.Join(tmpDir, "exports")

	auditLogger, err := audit.NewLogger(logPath, 64)
	if err != nil {
		t.Fatalf("audit logger: %v", err)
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

	router := NewRouter(RouterDeps{
		DB:        db,
		JWTMgr:    jwtMgr,
		UploadDir: uploadDir,
		Auth:      NewAuthHandler(authSvc),
		Category:  NewCategoryHandler(catSvc),
		Regency:   NewRegencyHandler(regSvc),
		Report:    NewReportHandler(repSvc, uploadDir, exportDir),
		Staff:     NewStaffHandler(staffSvc),
	})

	srv := httptest.NewServer(router)
	defer srv.Close()

	client := srv.Client()
	pngBytes, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")

	doJSON := func(method, path, token string, body any) (int, map[string]any) {
		var reader io.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		}
		req, _ := http.NewRequest(method, srv.URL+path, reader)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	doMultipart := func(method, path, token string, fields map[string]string, fileCount int) (int, map[string]any) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for k, v := range fields {
			_ = mw.WriteField(k, v)
		}
		for i := 0; i < fileCount; i++ {
			fw, _ := mw.CreateFormFile("photos", fmt.Sprintf("bukti-%d.png", i+1))
			_, _ = fw.Write(pngBytes)
		}
		mw.Close()

		req, _ := http.NewRequest(method, srv.URL+path, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	if code, res := doJSON(http.MethodGet, "/health", "", nil); code != 200 || res["success"] != true {
		t.Fatalf("health gagal: %d", code)
	}

	if code, _ := doJSON(http.MethodPost, "/api/v1/auth/register", "", model.RegisterRequest{
		NIK: "12345", Name: "Salah", Email: "salah@example.com", Password: "password123",
	}); code != 400 {
		t.Fatalf("NIK salah seharusnya 400, dapat %d", code)
	}

	uniqSuffix := fmt.Sprintf("%04d", time.Now().UnixNano()%8999+1000)
	regEmail := fmt.Sprintf("warga-%s@example.com", uniqSuffix)
	code, regRes := doJSON(http.MethodPost, "/api/v1/auth/register", "", model.RegisterRequest{
		NIK: "727102150599" + uniqSuffix, Name: "Rizky Palu", Email: regEmail, Password: "password123", Phone: "085241112233",
	})
	if code != 201 {
		t.Fatalf("register dengan NIK valid gagal: %d %v", code, regRes)
	}
	regUserID := int64(regRes["data"].(map[string]any)["user"].(map[string]any)["id"].(float64))
	defer db.Exec(`DELETE FROM users WHERE id = $1`, regUserID)

	_, wLogin := doJSON(http.MethodPost, "/api/v1/auth/login", "", model.LoginRequest{Email: "warga@maleoreport.id", Password: "warga123"})
	_, pLogin := doJSON(http.MethodPost, "/api/v1/auth/login", "", model.LoginRequest{Email: "petugas.palu@maleoreport.id", Password: "petugas123"})
	_, aLogin := doJSON(http.MethodPost, "/api/v1/auth/login", "", model.LoginRequest{Email: "admin@maleoreport.id", Password: "admin123"})

	wToken := wLogin["data"].(map[string]any)["token"].(string)
	pToken := pLogin["data"].(map[string]any)["token"].(string)
	aToken := aLogin["data"].(map[string]any)["token"].(string)
	petugasID := int64(pLogin["data"].(map[string]any)["user"].(map[string]any)["id"].(float64))

	if code, _ := doJSON(http.MethodGet, "/api/v1/auth/me", aToken, nil); code != 200 {
		t.Fatalf("profil admin gagal: %d", code)
	}
	if code, _ := doJSON(http.MethodGet, "/api/v1/auth/me", pToken, nil); code != 200 {
		t.Fatalf("profil petugas gagal: %d", code)
	}

	if code, _ := doMultipart(http.MethodPost, "/api/v1/reports", wToken, map[string]string{
		"category_id": "1", "regency_id": "1", "title": "Tanpa Foto",
		"description": "Seharusnya ditolak", "address": "Palu", "latitude": "-0.89", "longitude": "119.87",
	}, 0); code != 400 {
		t.Fatalf("laporan tanpa foto seharusnya 400, dapat %d", code)
	}

	code, repCreated := doMultipart(http.MethodPost, "/api/v1/reports", wToken, map[string]string{
		"category_id": "1", "regency_id": "1", "title": "Jalan Berlubang Uji 3 Role",
		"description": "Pengujian alur lengkap warga-admin-petugas", "address": "Jl. Moh Yamin, Palu",
		"latitude": "-0.8920", "longitude": "119.8710",
	}, 2)
	if code != 201 {
		t.Fatalf("buat laporan gagal: %d %v", code, repCreated)
	}
	repData := repCreated["data"].(map[string]any)
	repID := int64(repData["id"].(float64))
	ticket := repData["ticket_code"].(string)
	defer doJSON(http.MethodDelete, fmt.Sprintf("/api/v1/reports/%d", repID), aToken, nil)

	code, nearestRes := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/admin/staff/nearest?report_id=%d", repID), aToken, nil)
	if code != 200 {
		t.Fatalf("nearest staff gagal: %d", code)
	}
	staffList := nearestRes["data"].([]any)
	if len(staffList) != 1 {
		t.Fatalf("seharusnya hanya 1 tim Palu bidang Jalan & Jembatan, dapat %d", len(staffList))
	}
	firstStaff := staffList[0].(map[string]any)
	if firstStaff["staff_code"].(string) != "PTG-PAL-01" || firstStaff["matched_category"] != true {
		t.Fatalf("tim hasil filter kategori tidak sesuai: %v", firstStaff)
	}

	if code, _ := doMultipart(http.MethodPost, fmt.Sprintf("/api/v1/reports/%d/photo", repID), aToken, nil, 1); code != 403 {
		t.Fatalf("admin tambah foto pelapor seharusnya 403, dapat %d", code)
	}
	if code, _ := doMultipart(http.MethodPatch, fmt.Sprintf("/api/v1/reports/%d/status", repID), aToken, map[string]string{
		"status": "verified", "note": "Coba kirim foto oleh admin",
		"assigned_to": fmt.Sprintf("%d", petugasID),
	}, 1); code != 403 {
		t.Fatalf("admin verifikasi dengan foto seharusnya 403, dapat %d", code)
	}
	if code, _ := doMultipart(http.MethodPatch, fmt.Sprintf("/api/v1/reports/%d/status", repID), aToken, map[string]string{
		"status": "verified", "note": "Terverifikasi, tugaskan ke petugas Palu",
		"assigned_to": fmt.Sprintf("%d", petugasID),
	}, 0); code != 200 {
		t.Fatalf("admin verify tanpa foto gagal: %d", code)
	}

	if code, _ := doJSON(http.MethodGet, "/api/v1/reports/assigned", pToken, nil); code != 200 {
		t.Fatalf("list assigned gagal: %d", code)
	}
	if code, _ := doMultipart(http.MethodPatch, fmt.Sprintf("/api/v1/reports/%d/status", repID), pToken, map[string]string{
		"status": "in_progress", "note": "Tim sedang menuju lokasi",
	}, 0); code != 200 {
		t.Fatalf("petugas in_progress gagal: %d", code)
	}
	if code, _ := doMultipart(http.MethodPatch, fmt.Sprintf("/api/v1/reports/%d/status", repID), pToken, map[string]string{
		"status": "resolved", "note": "Selesai tanpa foto",
	}, 0); code != 400 {
		t.Fatalf("resolved tanpa foto seharusnya 400, dapat %d", code)
	}
	if code, _ := doMultipart(http.MethodPatch, fmt.Sprintf("/api/v1/reports/%d/status", repID), pToken, map[string]string{
		"status": "resolved", "note": "Perbaikan jalan selesai dan dirapikan",
	}, 2); code != 200 {
		t.Fatalf("petugas resolved dengan foto gagal: %d", code)
	}

	if code, _ := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/reports/%d/rating", repID), wToken, model.RateReportRequest{
		Rating: 2, Feedback: "jelek",
	}); code != 400 {
		t.Fatalf("rating rendah tanpa alasan cukup seharusnya 400, dapat %d", code)
	}
	if code, _ := doJSON(http.MethodPost, fmt.Sprintf("/api/v1/reports/%d/rating", repID), wToken, model.RateReportRequest{
		Rating: 2, Feedback: "Tambalan aspal di sisi kiri masih kurang rata menurut warga sekitar.",
	}); code != 200 {
		t.Fatalf("submit rating gagal: %d", code)
	}

	if code, _ := doMultipart(http.MethodPost, fmt.Sprintf("/api/v1/reports/%d/appeal", repID), pToken, map[string]string{
		"reason": "Pekerjaan sudah sesuai standar dinas dan dokumentasi lengkap.",
	}, 0); code != 400 {
		t.Fatalf("banding tanpa foto seharusnya 400, dapat %d", code)
	}
	code, apRes := doMultipart(http.MethodPost, fmt.Sprintf("/api/v1/reports/%d/appeal", repID), pToken, map[string]string{
		"reason": "Hasil pengaspalan sudah dicek pengawas lapangan dan sesuai spesifikasi teknis.",
	}, 1)
	if code != 201 {
		t.Fatalf("submit banding gagal: %d %v", code, apRes)
	}
	appealID := int64(apRes["data"].(map[string]any)["id"].(float64))

	if code, _ := doJSON(http.MethodGet, "/api/v1/admin/appeals", aToken, nil); code != 200 {
		t.Fatalf("list appeals gagal: %d", code)
	}
	if code, _ := doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/admin/appeals/%d", appealID), aToken, model.ReviewAppealRequest{
		Status: "approved", AdminNote: "Bukti foto pekerjaan jelas dan memenuhi standar",
	}); code != 200 {
		t.Fatalf("review appeal gagal: %d", code)
	}

	code, trackRes := doJSON(http.MethodGet, "/api/v1/reports/track/"+ticket, "", nil)
	if code != 200 {
		t.Fatalf("track gagal: %d", code)
	}
	trackData := trackRes["data"].(map[string]any)
	if len(trackData["photos"].([]any)) != 2 || len(trackData["logs"].([]any)) != 4 || trackData["appeal"] == nil {
		t.Fatalf("data track tidak lengkap: photos=%d logs=%d appeal=%v",
			len(trackData["photos"].([]any)), len(trackData["logs"].([]any)), trackData["appeal"])
	}

	if code, _ := doJSON(http.MethodGet, "/api/v1/admin/staff", aToken, nil); code != 200 {
		t.Fatalf("list staff metrics gagal: %d", code)
	}

	if code, _ := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/reports/assigned/monthly?month=%d&year=%d", int(time.Now().Month()), time.Now().Year()), pToken, nil); code != 200 {
		t.Fatalf("monthly staff report gagal: %d", code)
	}
	for _, tc := range []struct {
		url   string
		token string
	}{
		{"/api/v1/reports/export/excel", aToken},
		{fmt.Sprintf("/api/v1/reports/assigned/export/excel?month=%d&year=%d", int(time.Now().Month()), time.Now().Year()), pToken},
	} {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+tc.url, nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("export excel %s gagal: err=%v resp=%v", tc.url, err, resp)
		}
		head := make([]byte, 2)
		_, _ = io.ReadFull(resp.Body, head)
		resp.Body.Close()
		if string(head) != "PK" {
			t.Fatalf("file excel %s tidak valid (header=%q)", tc.url, string(head))
		}
	}
}
