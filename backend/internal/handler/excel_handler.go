package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"maleoreport/internal/middleware"
	"maleoreport/internal/model"
	"maleoreport/internal/pkg/response"
)

func (h *ReportHandler) MonthlyAssigned(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	q := r.URL.Query()
	month, _ := strconv.Atoi(q.Get("month"))
	year, _ := strconv.Atoi(q.Get("year"))

	data, err := h.svc.MonthlyAssignedSummary(r.Context(), claims.UserID, month, year)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "rekap bulanan tim petugas", data)
}

func makeExcelHeaderStyle(f *excelize.File) int {
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0F766E"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	return style
}

func (h *ReportHandler) ExportAdminExcel(w http.ResponseWriter, r *http.Request) {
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
	staffList, err := h.svc.ListStaffMetrics(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	headerStyle := makeExcelHeaderStyle(f)

	const sheet1 = "Rekap Laporan"
	f.SetSheetName("Sheet1", sheet1)
	headers1 := []string{"Kode Tiket", "Tanggal", "Judul", "Kategori", "Kabupaten/Kota", "Alamat", "Pelapor", "Tim Petugas", "Status", "Rating", "Ulasan"}
	for i, hName := range headers1 {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet1, cell, hName)
		_ = f.SetCellStyle(sheet1, cell, cell, headerStyle)
	}
	for idx, rep := range reports {
		row := idx + 2
		ratingVal := ""
		if rep.Rating != nil {
			ratingVal = fmt.Sprintf("%d/5", *rep.Rating)
		}
		staffLabel := "-"
		if rep.AssignedStaffCode != "" {
			staffLabel = fmt.Sprintf("%s (%s)", rep.AssignedStaffCode, rep.AssignedName)
		}
		vals := []any{
			rep.TicketCode,
			rep.CreatedAt.Format("2006-01-02 15:04"),
			rep.Title,
			rep.CategoryName,
			rep.RegencyName,
			rep.Address,
			rep.ReporterName,
			staffLabel,
			rep.Status,
			ratingVal,
			rep.Feedback,
		}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet1, cell, v)
		}
	}
	_ = f.SetColWidth(sheet1, "A", "A", 18)
	_ = f.SetColWidth(sheet1, "B", "B", 18)
	_ = f.SetColWidth(sheet1, "C", "C", 34)
	_ = f.SetColWidth(sheet1, "D", "F", 24)
	_ = f.SetColWidth(sheet1, "G", "H", 24)
	_ = f.SetColWidth(sheet1, "I", "J", 14)
	_ = f.SetColWidth(sheet1, "K", "K", 36)

	const sheet2 = "Kinerja Tim"
	_, _ = f.NewSheet(sheet2)
	headers2 := []string{"ID Tim", "Nama Tim / Instansi", "Wilayah", "Status", "Total Tugas", "Diproses", "Selesai", "Ditolak", "Penyelesaian (%)", "Rating Rata-rata", "Jumlah Ulasan"}
	for i, hName := range headers2 {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet2, cell, hName)
		_ = f.SetCellStyle(sheet2, cell, cell, headerStyle)
	}
	for idx, s := range staffList {
		row := idx + 2
		statusStr := "Nonaktif"
		if s.IsActive {
			statusStr = "Aktif"
		}
		vals := []any{
			s.StaffCode, s.Name, s.RegencyName, statusStr,
			s.TotalAssigned, s.ActiveTasks, s.ResolvedTasks, s.RejectedTasks,
			s.CompletionRate, s.AvgRating, s.RatingCount,
		}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet2, cell, v)
		}
	}
	_ = f.SetColWidth(sheet2, "A", "A", 14)
	_ = f.SetColWidth(sheet2, "B", "C", 28)
	_ = f.SetColWidth(sheet2, "D", "K", 16)

	filename := fmt.Sprintf("maleoreport-rekap-%s.xlsx", time.Now().Format("20060102"))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_ = f.Write(w)
}

func (h *ReportHandler) ExportStaffMonthlyExcel(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	q := r.URL.Query()
	month, _ := strconv.Atoi(q.Get("month"))
	year, _ := strconv.Atoi(q.Get("year"))

	summary, err := h.svc.MonthlyAssignedSummary(r.Context(), claims.UserID, month, year)
	if err != nil {
		response.Error(w, err)
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Rekap Bulanan Tim"
	f.SetSheetName("Sheet1", sheet)
	headerStyle := makeExcelHeaderStyle(f)

	periode := "Semua Periode"
	if year > 0 && month > 0 {
		periode = fmt.Sprintf("%02d/%d", month, year)
	} else if year > 0 {
		periode = fmt.Sprintf("Tahun %d", year)
	}

	_ = f.SetCellValue(sheet, "A1", "Laporan Kinerja Tim Petugas MaleoReport")
	_ = f.SetCellValue(sheet, "A2", "Tim")
	_ = f.SetCellValue(sheet, "B2", fmt.Sprintf("%s - %s (%s)", summary.StaffCode, summary.StaffName, summary.RegencyName))
	_ = f.SetCellValue(sheet, "A3", "Periode")
	_ = f.SetCellValue(sheet, "B3", periode)
	_ = f.SetCellValue(sheet, "A4", "Ringkasan")
	_ = f.SetCellValue(sheet, "B4", fmt.Sprintf("Total: %d | Aktif: %d | Selesai: %d | Ditolak: %d | Penyelesaian: %.1f%% | Rating: %.1f/5 (%d ulasan)",
		summary.Total, summary.Active, summary.Resolved, summary.Rejected, summary.CompletionRate, summary.AvgRating, summary.RatingCount))

	headers := []string{"Tanggal", "Kode Tiket", "Judul", "Kategori", "Alamat", "Pelapor", "Status", "Rating", "Ulasan"}
	for i, hName := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 6)
		_ = f.SetCellValue(sheet, cell, hName)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
	}
	for idx, rep := range summary.Reports {
		row := idx + 7
		ratingVal := "-"
		if rep.Rating != nil {
			ratingVal = fmt.Sprintf("%d/5", *rep.Rating)
		}
		vals := []any{
			rep.CreatedAt.Format("2006-01-02 15:04"),
			rep.TicketCode, rep.Title, rep.CategoryName, rep.Address,
			rep.ReporterName, rep.Status, ratingVal, rep.Feedback,
		}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}
	_ = f.SetColWidth(sheet, "A", "B", 18)
	_ = f.SetColWidth(sheet, "C", "C", 34)
	_ = f.SetColWidth(sheet, "D", "F", 22)
	_ = f.SetColWidth(sheet, "G", "H", 14)
	_ = f.SetColWidth(sheet, "I", "I", 34)

	codeTag := strings.ToLower(summary.StaffCode)
	if codeTag == "" {
		codeTag = "tim"
	}
	filename := fmt.Sprintf("rekap-%s-%d-%02d.xlsx", codeTag, year, month)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_ = f.Write(w)
}
