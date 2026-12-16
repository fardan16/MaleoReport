package model

import "time"

const (
	RoleWarga   = "warga"
	RolePetugas = "petugas"
	RoleAdmin   = "admin"

	StatusPending    = "pending"
	StatusVerified   = "verified"
	StatusInProgress = "in_progress"
	StatusResolved   = "resolved"
	StatusRejected   = "rejected"

	AppealPending  = "pending"
	AppealApproved = "approved"
	AppealRejected = "rejected"

	MaxPhotosPerUpload = 3
)

var ValidStatuses = [5]string{
	StatusPending,
	StatusVerified,
	StatusInProgress,
	StatusResolved,
	StatusRejected,
}

var ValidShifts = [3]string{"pagi", "sore", "malam"}

func IsValidStatus(status string) bool {
	for _, s := range ValidStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func IsValidShift(shift string) bool {
	for _, s := range ValidShifts {
		if s == shift {
			return true
		}
	}
	return false
}

type User struct {
	ID             int64      `json:"id"`
	StaffCode      *string    `json:"staff_code,omitempty"`
	NIK            *string    `json:"-"`
	NIKMasked      string     `json:"nik_masked,omitempty"`
	NIKProvince    string     `json:"nik_province,omitempty"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	PasswordHash   string     `json:"-"`
	Phone          string     `json:"phone"`
	Role           string     `json:"role"`
	RegencyID      *int64     `json:"regency_id,omitempty"`
	RegencyName    string     `json:"regency_name,omitempty"`
	RegencyCode    string     `json:"regency_code,omitempty"`
	CategoryIDs    []int64    `json:"category_ids,omitempty"`
	CategoryNames  []string   `json:"category_names,omitempty"`
	Shift          *string    `json:"shift,omitempty"`
	MaxActiveTasks int        `json:"max_active_tasks"`
	IsActive       bool       `json:"is_active"`
	LastSeenAt     *time.Time `json:"last_seen_at,omitempty"`
	Latitude       *float64   `json:"latitude,omitempty"`
	Longitude      *float64   `json:"longitude,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type ProfileSummary struct {
	ReportsSubmitted int     `json:"reports_submitted,omitempty"`
	AdminActions     int     `json:"admin_actions,omitempty"`
	ActiveStaffCount int     `json:"active_staff_count,omitempty"`
	TotalAssigned    int     `json:"total_assigned,omitempty"`
	ActiveTasks      int     `json:"active_tasks,omitempty"`
	ResolvedTasks    int     `json:"resolved_tasks,omitempty"`
	RejectedTasks    int     `json:"rejected_tasks,omitempty"`
	CompletionRate   float64 `json:"completion_rate,omitempty"`
	AvgRating        float64 `json:"avg_rating,omitempty"`
	RatingCount      int     `json:"rating_count,omitempty"`
}

type ProfileResponse struct {
	User
	Summary ProfileSummary `json:"summary"`
}

type StaffMetrics struct {
	ID             int64      `json:"id"`
	StaffCode      string     `json:"staff_code"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	RegencyID       *int64     `json:"regency_id,omitempty"`
	RegencyCode     string     `json:"regency_code,omitempty"`
	RegencyName     string     `json:"regency_name,omitempty"`
	CategoryIDs     []int64    `json:"category_ids"`
	CategoryNames   []string   `json:"category_names"`
	MatchedCategory bool       `json:"matched_category"`
	Shift           string     `json:"shift"`
	MaxActiveTasks int        `json:"max_active_tasks"`
	IsActive       bool       `json:"is_active"`
	LastSeenAt     *time.Time `json:"last_seen_at,omitempty"`
	Latitude       *float64   `json:"latitude,omitempty"`
	Longitude      *float64   `json:"longitude,omitempty"`
	TotalAssigned  int        `json:"total_assigned"`
	ActiveTasks    int        `json:"active_tasks"`
	ResolvedTasks  int        `json:"resolved_tasks"`
	RejectedTasks  int        `json:"rejected_tasks"`
	CompletionRate float64    `json:"completion_rate"`
	AvgRating      float64    `json:"avg_rating"`
	RatingCount    int        `json:"rating_count"`
	IsFull         bool       `json:"is_full"`
	DistanceKM     *float64   `json:"distance_km,omitempty"`
}

type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Regency struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CenterLat float64   `json:"center_lat"`
	CenterLng float64   `json:"center_lng"`
	CreatedAt time.Time `json:"created_at"`
}

type Report struct {
	ID                int64      `json:"id"`
	TicketCode        string     `json:"ticket_code"`
	UserID            int64      `json:"user_id"`
	AssignedTo        *int64     `json:"assigned_to,omitempty"`
	AssignedStaffCode string     `json:"assigned_staff_code,omitempty"`
	AssignedName      string     `json:"assigned_name,omitempty"`
	CategoryID        int64      `json:"category_id"`
	RegencyID         int64      `json:"regency_id"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Address           string     `json:"address"`
	Latitude          float64    `json:"latitude"`
	Longitude         float64    `json:"longitude"`
	PhotoPath         *string    `json:"photo_path,omitempty"`
	Photos            []string   `json:"photos"`
	Status            string     `json:"status"`
	Rating            *int       `json:"rating,omitempty"`
	Feedback          string     `json:"feedback,omitempty"`
	RatedAt           *time.Time `json:"rated_at,omitempty"`
	AppealStatus      *string    `json:"appeal_status,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	ReporterName      string     `json:"reporter_name,omitempty"`
	CategoryName      string     `json:"category_name,omitempty"`
	RegencyName       string     `json:"regency_name,omitempty"`
}

func (r *Report) CanTransitionTo(next string) bool {
	if !IsValidStatus(next) || r.Status == next {
		return false
	}

	switch r.Status {
	case StatusPending:
		return next == StatusVerified || next == StatusRejected
	case StatusVerified:
		return next == StatusInProgress || next == StatusRejected
	case StatusInProgress:
		return next == StatusResolved || next == StatusRejected
	default:
		return false
	}
}

type ReportLog struct {
	ID            int64     `json:"id"`
	ReportID      int64     `json:"report_id"`
	ChangedBy     int64     `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name,omitempty"`
	ChangedByRole string    `json:"changed_by_role,omitempty"`
	OldStatus     *string   `json:"old_status,omitempty"`
	NewStatus     string    `json:"new_status"`
	Note          string    `json:"note"`
	Photos        []string  `json:"photos"`
	CreatedAt     time.Time `json:"created_at"`
}

type RatingAppeal struct {
	ID           int64      `json:"id"`
	ReportID     int64      `json:"report_id"`
	TicketCode   string     `json:"ticket_code,omitempty"`
	ReportTitle  string     `json:"report_title,omitempty"`
	ReportRating *int       `json:"report_rating,omitempty"`
	ReportNote   string     `json:"report_feedback,omitempty"`
	StaffID      int64      `json:"staff_id"`
	StaffCode    string     `json:"staff_code,omitempty"`
	StaffName    string     `json:"staff_name,omitempty"`
	Reason       string     `json:"reason"`
	Photos       []string   `json:"photos"`
	Status       string     `json:"status"`
	ReviewedBy   *int64     `json:"reviewed_by,omitempty"`
	ReviewerName string     `json:"reviewer_name,omitempty"`
	AdminNote    string     `json:"admin_note,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
}

type ReportDetail struct {
	Report
	Logs   []ReportLog   `json:"logs"`
	Appeal *RatingAppeal `json:"appeal,omitempty"`
}

type RegencyStat struct {
	RegencyID   int64  `json:"regency_id"`
	RegencyName string `json:"regency_name"`
	Total       int    `json:"total"`
}

type StatsSummary struct {
	Total     int            `json:"total"`
	ByStatus  map[string]int `json:"by_status"`
	ByRegency []RegencyStat  `json:"by_regency"`
}

type RegisterRequest struct {
	NIK      string `json:"nik"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateProfileRequest struct {
	Name      *string  `json:"name"`
	Phone     *string  `json:"phone"`
	IsActive  *bool    `json:"is_active"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type CreateStaffRequest struct {
	NIK            string   `json:"nik"`
	Name           string   `json:"name"`
	Email          string   `json:"email"`
	Password       string   `json:"password"`
	Phone          string   `json:"phone"`
	RegencyID      int64    `json:"regency_id"`
	CategoryIDs    []int64  `json:"category_ids"`
	Shift          string   `json:"shift"`
	MaxActiveTasks int      `json:"max_active_tasks"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
}

type UpdateStaffRequest struct {
	RegencyID      *int64   `json:"regency_id"`
	CategoryIDs    *[]int64 `json:"category_ids"`
	Shift          *string  `json:"shift"`
	MaxActiveTasks *int     `json:"max_active_tasks"`
	IsActive       *bool    `json:"is_active"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type RegencyRequest struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	CenterLat float64 `json:"center_lat"`
	CenterLng float64 `json:"center_lng"`
}

type CreateReportRequest struct {
	CategoryID  int64    `json:"category_id"`
	RegencyID   int64    `json:"regency_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Address     string   `json:"address"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	Photos      []string `json:"photos"`
}

type UpdateReportRequest struct {
	CategoryID  *int64   `json:"category_id"`
	RegencyID   *int64   `json:"regency_id"`
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	Address     *string  `json:"address"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
}

type UpdateStatusRequest struct {
	Status     string   `json:"status"`
	Note       string   `json:"note"`
	AssignedTo *int64   `json:"assigned_to"`
	Photos     []string `json:"photos"`
}

type RateReportRequest struct {
	Rating   int    `json:"rating"`
	Feedback string `json:"feedback"`
}

type CreateAppealRequest struct {
	Reason string   `json:"reason"`
	Photos []string `json:"photos"`
}

type ReviewAppealRequest struct {
	Status    string `json:"status"`
	AdminNote string `json:"admin_note"`
}

type ReportFilter struct {
	Status     string
	CategoryID int64
	RegencyID  int64
	UserID     int64
	AssignedTo int64
	Search     string
	Month      int
	Year       int
}

type MonthlyStaffReport struct {
	Month          int      `json:"month"`
	Year           int      `json:"year"`
	StaffCode      string   `json:"staff_code"`
	StaffName      string   `json:"staff_name"`
	RegencyName    string   `json:"regency_name"`
	Total          int      `json:"total"`
	Active         int      `json:"active"`
	Resolved       int      `json:"resolved"`
	Rejected       int      `json:"rejected"`
	CompletionRate float64  `json:"completion_rate"`
	AvgRating      float64  `json:"avg_rating"`
	RatingCount    int      `json:"rating_count"`
	Reports        []Report `json:"reports"`
}
