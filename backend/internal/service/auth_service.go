package service

import (
	"context"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/audit"
	"maleoreport/internal/pkg/geoutil"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/pkg/nikutil"
	"maleoreport/internal/repository"
)

type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error)
	GetProfile(ctx context.Context, userID int64) (*model.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID int64, req model.UpdateProfileRequest) (*model.ProfileResponse, error)
	ChangePassword(ctx context.Context, userID int64, req model.ChangePasswordRequest) error
	TouchLastSeen(ctx context.Context, userID int64)
}

type authService struct {
	users  repository.UserRepository
	jwtMgr *jwtutil.Manager
	audit  *audit.Logger
}

func NewAuthService(users repository.UserRepository, jwtMgr *jwtutil.Manager, auditLogger *audit.Logger) AuthService {
	return &authService{users: users, jwtMgr: jwtMgr, audit: auditLogger}
}

func (s *authService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	nik, err := nikutil.Validate(req.NIK)
	if err != nil {
		return nil, model.WrapError(model.ErrBadRequest, err.Error())
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	phone := strings.TrimSpace(req.Phone)

	if name == "" || email == "" || !strings.Contains(email, "@") {
		return nil, model.WrapError(model.ErrBadRequest, "nama dan email valid wajib diisi")
	}
	if len(req.Password) < 6 {
		return nil, model.WrapError(model.ErrBadRequest, "password minimal 6 karakter")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		NIK:            &nik,
		Name:           name,
		Email:          email,
		PasswordHash:   string(hash),
		Phone:          phone,
		Role:           model.RoleWarga,
		MaxActiveTasks: 5,
		IsActive:       true,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := s.jwtMgr.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	s.audit.Log("auth.register", user.ID, user.Email, "registrasi warga dengan NIK")
	return &model.AuthResponse{Token: token, User: *user}, nil
}

func (s *authService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		return nil, model.WrapError(model.ErrBadRequest, "email dan password wajib diisi")
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, model.WrapError(model.ErrUnauthorized, "email atau password salah")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, model.WrapError(model.ErrUnauthorized, "email atau password salah")
	}

	_ = s.users.TouchLastSeen(ctx, user.ID)
	token, err := s.jwtMgr.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	s.audit.Log("auth.login", user.ID, user.Email, "login berhasil")
	return &model.AuthResponse{Token: token, User: *user}, nil
}

func (s *authService) GetProfile(ctx context.Context, userID int64) (*model.ProfileResponse, error) {
	_ = s.users.TouchLastSeen(ctx, userID)
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	sum, err := s.users.GetProfileSummary(ctx, user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &model.ProfileResponse{User: *user, Summary: sum}, nil
}

func (s *authService) UpdateProfile(ctx context.Context, userID int64, req model.UpdateProfileRequest) (*model.ProfileResponse, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		val := strings.TrimSpace(*req.Name)
		if val == "" {
			return nil, model.WrapError(model.ErrBadRequest, "nama tidak boleh kosong")
		}
		user.Name = val
	}
	if req.Phone != nil {
		user.Phone = strings.TrimSpace(*req.Phone)
	}
	if req.IsActive != nil && user.Role == model.RolePetugas {
		user.IsActive = *req.IsActive
	}
	if req.Latitude != nil && req.Longitude != nil && user.Role == model.RolePetugas {
		if !geoutil.IsValidCoord(*req.Latitude, *req.Longitude) {
			return nil, model.WrapError(model.ErrBadRequest, "koordinat lokasi tidak valid")
		}
		user.Latitude = req.Latitude
		user.Longitude = req.Longitude
	}

	if err := s.users.UpdateProfile(ctx, user); err != nil {
		return nil, err
	}
	s.audit.Log("auth.profile_update", user.ID, user.Email, "perbarui profil")
	return s.GetProfile(ctx, userID)
}

func (s *authService) ChangePassword(ctx context.Context, userID int64, req model.ChangePasswordRequest) error {
	if len(req.NewPassword) < 6 {
		return model.WrapError(model.ErrBadRequest, "password baru minimal 6 karakter")
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return model.WrapError(model.ErrUnauthorized, "password lama tidak cocok")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	s.audit.Log("auth.password_change", user.ID, user.Email, "ganti password")
	return nil
}

func (s *authService) TouchLastSeen(ctx context.Context, userID int64) {
	_ = s.users.TouchLastSeen(ctx, userID)
}
