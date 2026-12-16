package repository

import (
	"context"

	"maleoreport/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	CreateStaffAutoCode(ctx context.Context, user *model.User, regencyCode string) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
	UpdateProfile(ctx context.Context, user *model.User) error
	UpdatePassword(ctx context.Context, userID int64, hash string) error
	TouchLastSeen(ctx context.Context, userID int64) error
	ListStaffMetrics(ctx context.Context) ([]model.StaffMetrics, error)
	UpdateStaffConfig(ctx context.Context, staffID int64, req model.UpdateStaffRequest) error
	GetProfileSummary(ctx context.Context, userID int64, role string) (model.ProfileSummary, error)
}

type CategoryRepository interface {
	FindAll(ctx context.Context) ([]model.Category, error)
	FindByID(ctx context.Context, id int64) (*model.Category, error)
	Create(ctx context.Context, cat *model.Category) error
	Update(ctx context.Context, cat *model.Category) error
	Delete(ctx context.Context, id int64) error
}

type RegencyRepository interface {
	FindAll(ctx context.Context) ([]model.Regency, error)
	FindByID(ctx context.Context, id int64) (*model.Regency, error)
	Create(ctx context.Context, reg *model.Regency) error
	Update(ctx context.Context, reg *model.Regency) error
	Delete(ctx context.Context, id int64) error
}

type ReportRepository interface {
	FindAll(ctx context.Context, filter model.ReportFilter) ([]model.Report, error)
	FindByID(ctx context.Context, id int64) (*model.Report, error)
	FindByTicketCode(ctx context.Context, code string) (*model.Report, error)
	FindLogsByReportID(ctx context.Context, reportID int64) ([]model.ReportLog, error)
	CreateWithInitialLog(ctx context.Context, report *model.Report, note string) error
	Update(ctx context.Context, report *model.Report) error
	UpdateStatusWithLog(ctx context.Context, reportID, changedBy int64, actorRole, nextStatus, note string, assignedTo *int64, photos []string) (*model.Report, error)
	AppendPhoto(ctx context.Context, reportID int64, photoPath string, maxPhotos int) error
	SubmitRating(ctx context.Context, reportID, userID int64, rating int, feedback string) (*model.Report, error)
	Delete(ctx context.Context, id int64) error
	GetStats(ctx context.Context) (*model.StatsSummary, error)
}

type AppealRepository interface {
	Create(ctx context.Context, appeal *model.RatingAppeal) error
	FindByReportID(ctx context.Context, reportID int64) (*model.RatingAppeal, error)
	FindAll(ctx context.Context, statusFilter string) ([]model.RatingAppeal, error)
	Review(ctx context.Context, appealID, reviewerID int64, status, adminNote string) (*model.RatingAppeal, error)
}
