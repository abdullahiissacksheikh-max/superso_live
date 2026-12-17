package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/admin/dto"
	adminErrors "superso.io/core/internal/modules/admin/errors"
	"superso.io/core/internal/modules/admin/model"
	"superso.io/core/internal/modules/admin/repository"
	"superso.io/core/pkg/auth"
	"superso.io/core/pkg/utils"
)

// AdminService defines all business operations for the admin domain.
type AdminService interface {
	Logout(ctx context.Context, token string) error
	// Auth
	Register(ctx context.Context, req *dto.RegisterRequest) (*dto.AdminResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.AdminResponse, error)

	// Account management
	UpdateProfile(ctx context.Context, id uuid.UUID, req *dto.UpdateProfileRequest) (*dto.AdminResponse, error)
	ChangePassword(ctx context.Context, id uuid.UUID, req *dto.ChangePasswordRequest, expectedVersion int64) (*dto.ChangePasswordResponse, error)
	DeleteAccount(ctx context.Context, id uuid.UUID) error
}

type adminService struct {
	repo      repository.AdminRepository
	jwtSecret string
}

// NewAdminService constructs an AdminService with its required dependencies.
func NewAdminService(repo repository.AdminRepository, jwtSecret string) AdminService {
	return &adminService{repo: repo, jwtSecret: jwtSecret}
}

// ── Auth ──────────────────────────────────────────────────────────────────────

func (s *adminService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.AdminResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Username = strings.TrimSpace(req.Username)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Phone = strings.TrimSpace(req.Phone)

	emailExists, err := s.repo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("service.Register: checking email: %w", err)
	}
	if emailExists {
		return nil, adminErrors.ErrEmailAlreadyExists
	}

	usernameExists, err := s.repo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("service.Register: checking username: %w", err)
	}
	if usernameExists {
		return nil, adminErrors.ErrUsernameAlreadyExists
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("service.Register: hashing password: %w", err)
	}

	now := time.Now().UTC()
	admin := &model.Admin{
		ID:            uuid.New(),
		Username:      req.Username,
		Email:         req.Email,
		PasswordHash:  hash,
		FullName:      req.FullName,
		Phone:         req.Phone,
		Country:       "",
		Role:          model.RoleDeveloper,
		Status:        model.StatusActive,
		EmailVerified: false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	created, err := s.repo.Create(ctx, admin)
	if err != nil {
		return nil, err
	}

	resp := dto.ToAdminResponse(created)
	return &resp, nil
}

var ErrDeveloperLoginDisabled = errors.New(repository.DeveloperLoginDisabledMessage)

func (s *adminService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	admin, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == adminErrors.ErrAdminNotFound {
			return nil, adminErrors.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("service.Login: %w", err)
	}

	if !utils.CheckPasswordHash(req.Password, admin.PasswordHash) {
		return nil, adminErrors.ErrInvalidCredentials
	}

	if admin.DeactivatedAt != nil {
		return nil, adminErrors.ErrAdminInactive
	}
	switch admin.Status {
	case model.StatusInactive:
		return nil, adminErrors.ErrAdminInactive
	case model.StatusBanned:
		return nil, adminErrors.ErrAdminBanned
	}

	if admin.Role != model.RoleSuperAdmin {
		enabled, err := s.repo.DeveloperLoginEnabled(ctx)
		if err != nil {
			return nil, err
		}
		if !enabled {
			return nil, ErrDeveloperLoginDisabled
		}
	}
	token, err := auth.GenerateVersionedToken(admin.ID, admin.Email, string(admin.Role), admin.SessionVersion, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("service.Login: generating token: %w", err)
	}

	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go func() {
		_ = s.repo.UpdateLastLogin(context.Background(), admin.ID, time.Now().UTC())
	}()

	adminResp := dto.ToAdminResponse(admin)
	return &dto.LoginResponse{Token: token, Admin: adminResp}, nil
}

func (s *adminService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AdminResponse, error) {
	admin, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.ToAdminResponse(admin)
	return &resp, nil
}

// ── Account Management ────────────────────────────────────────────────────────

func (s *adminService) UpdateProfile(ctx context.Context, id uuid.UUID, req *dto.UpdateProfileRequest) (*dto.AdminResponse, error) {
	req.FullName = strings.TrimSpace(req.FullName)
	req.Username = strings.TrimSpace(req.Username)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Country = strings.TrimSpace(req.Country)

	// Check that the new username is not taken by a different admin.
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !strings.EqualFold(existing.Username, req.Username) {
		taken, err := s.repo.ExistsByUsername(ctx, req.Username)
		if err != nil {
			return nil, fmt.Errorf("service.UpdateProfile: checking username: %w", err)
		}
		if taken {
			return nil, adminErrors.ErrUsernameAlreadyExists
		}
	}

	updated, err := s.repo.UpdateProfile(ctx, id, req)
	if err != nil {
		return nil, err
	}

	resp := dto.ToAdminResponse(updated)
	return &resp, nil
}

func (s *adminService) ChangePassword(ctx context.Context, id uuid.UUID, req *dto.ChangePasswordRequest, expectedVersion int64) (*dto.ChangePasswordResponse, error) {
	admin, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if admin.SessionVersion != expectedVersion || !utils.CheckPasswordHash(req.CurrentPassword, admin.PasswordHash) {
		return nil, adminErrors.ErrCurrentPasswordIncorrect
	}

	newHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return nil, fmt.Errorf("service.ChangePassword: hashing password: %w", err)
	}

	if err := s.repo.UpdatePasswordIfVersion(ctx, id, newHash, expectedVersion); err != nil {
		return nil, err
	}

	// Bind to this operation's committed version only. Never adopt the version
	// of a later logout/reset/disable by re-reading after the update.
	token, err := auth.GenerateVersionedToken(admin.ID, admin.Email, string(admin.Role), expectedVersion+1, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("service.ChangePassword: generating token: %w", err)
	}

	return &dto.ChangePasswordResponse{
		Token:   token,
		Message: "password changed successfully",
	}, nil
}

func (s *adminService) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	return fmt.Errorf("self account deletion is unavailable; contact the platform owner")
}
