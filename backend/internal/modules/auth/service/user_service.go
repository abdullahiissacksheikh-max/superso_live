package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// UserService manages end users of the authentication system.
type UserService interface {
	CreateUser(ctx context.Context, projectID, developerID uuid.UUID, req *dto.CreateUserRequest) (*dto.AuthUserResponse, error)
	ListUsers(ctx context.Context, projectID, developerID uuid.UUID, params dto.ListUsersParams) (*dto.ListUsersResponse, error)
	GetUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error)
	DisableUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error)
	EnableUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error)
	ResetPassword(ctx context.Context, projectID, developerID, userID uuid.UUID, newPassword string) error
	DeleteUser(ctx context.Context, projectID, developerID, userID uuid.UUID) error
	SetRole(ctx context.Context, projectID, developerID, userID uuid.UUID, role string) (*dto.AuthUserResponse, error)
	UpdateMetadata(ctx context.Context, projectID, developerID, userID uuid.UUID, metadata map[string]interface{}) (*dto.AuthUserResponse, error)
}

type userService struct {
	repo        authRepo.UserRepository
	projectRepo projectOwnershipChecker
	identity    IdentityService
	sessions    sessionRevoker
}

// sessionRevoker ends an end user's sessions.
type sessionRevoker interface {
	DeleteAllForUser(ctx context.Context, userID, projectID uuid.UUID) error
}

// NewUserService constructs a UserService.
func NewUserService(repo authRepo.UserRepository, projChecker projectOwnershipChecker, identity IdentityService, sessions ...sessionRevoker) UserService {
	s := &userService{repo: repo, projectRepo: projChecker, identity: identity}
	if len(sessions) != 0 {
		s.sessions = sessions[0]
	}
	return s
}

func (s *userService) CreateUser(ctx context.Context, projectID, developerID uuid.UUID, req *dto.CreateUserRequest) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	// Validate provider
	provider := strings.TrimSpace(req.Provider)
	if provider == "" {
		provider = "email"
	}

	u := &model.AuthUser{
		ProjectID: projectID,
		PublicID:  model.GeneratePublicID(),
		FullName:  strings.TrimSpace(req.FullName),
		Provider:  provider,
		Verified:  req.Verified,
		Disabled:  !req.Active,
	}
	metadata, err := s.identity.ValidateCreate(ctx, projectID, req.Metadata, true)
	if err != nil {
		return nil, err
	}
	u.Metadata = metadata

	// Optional fields
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		e := strings.TrimSpace(*req.Email)
		u.Email = &e
	}
	if req.Phone != nil && strings.TrimSpace(*req.Phone) != "" {
		p := strings.TrimSpace(*req.Phone)
		u.Phone = &p
	}
	if strings.TrimSpace(req.Username) != "" {
		uname := strings.TrimSpace(req.Username)
		u.Username = &uname
	}

	// Hash password if provided
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("userService.CreateUser: hash: %w", err)
		}
		u.PasswordHash = string(hash)
	}

	saved, err := s.repo.Create(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("userService.CreateUser: %w", err)
	}
	resp := dto.ToAuthUserResponse(saved)
	return &resp, nil
}

func (s *userService) SetRole(ctx context.Context, projectID, developerID, userID uuid.UUID, role string) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	role = strings.TrimSpace(role)
	if !identityKeyPattern.MatchString(role) {
		return nil, fmt.Errorf("%w: invalid role", ErrInvalidIdentityFields)
	}
	u, err := s.repo.SetRole(ctx, userID, projectID, developerID, role)
	if err != nil {
		return nil, err
	}
	resp := dto.ToAuthUserResponse(u)
	return &resp, nil
}

func (s *userService) UpdateMetadata(ctx context.Context, projectID, developerID, userID uuid.UUID, metadata map[string]interface{}) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	patch, err := s.identity.ValidatePatch(ctx, projectID, metadata, true)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.MergeMetadata(ctx, userID, projectID, patch)
	if err != nil {
		return nil, err
	}
	resp := dto.ToAuthUserResponse(u)
	return &resp, nil
}

func (s *userService) ListUsers(ctx context.Context, projectID, developerID uuid.UUID, params dto.ListUsersParams) (*dto.ListUsersResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	users, total, err := s.repo.FindAllByProject(ctx, projectID, params)
	if err != nil {
		return nil, fmt.Errorf("userService.ListUsers: %w", err)
	}

	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	totalPages := (total + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}

	responses := make([]dto.AuthUserResponse, len(users))
	for i, u := range users {
		responses[i] = dto.ToAuthUserResponse(u)
	}

	return &dto.ListUsersResponse{
		Users:      responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *userService) GetUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	u, err := s.repo.FindByID(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToAuthUserResponse(u)
	return &resp, nil
}

func (s *userService) DisableUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	u, err := s.repo.FindByID(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	if u.Disabled {
		return nil, authErrors.ErrUserAlreadyDisabled
	}
	updated, err := s.repo.SetDisabled(ctx, userID, projectID, true)
	if err != nil {
		return nil, fmt.Errorf("userService.DisableUser: %w", err)
	}
	resp := dto.ToAuthUserResponse(updated)
	return &resp, nil
}

func (s *userService) EnableUser(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.AuthUserResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	u, err := s.repo.FindByID(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	if !u.Disabled {
		return nil, authErrors.ErrUserAlreadyEnabled
	}
	updated, err := s.repo.SetDisabled(ctx, userID, projectID, false)
	if err != nil {
		return nil, fmt.Errorf("userService.EnableUser: %w", err)
	}
	resp := dto.ToAuthUserResponse(updated)
	return &resp, nil
}

func (s *userService) ResetPassword(ctx context.Context, projectID, developerID, userID uuid.UUID, newPassword string) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if _, err := s.repo.FindByID(ctx, userID, projectID); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("userService.ResetPassword: hash: %w", err)
	}
	if err := s.repo.ResetPassword(ctx, userID, projectID, string(hash)); err != nil {
		return err
	}
	// A reset ends every session; failure is reported so the admin can retry.
	if s.sessions != nil {
		if err := s.sessions.DeleteAllForUser(ctx, userID, projectID); err != nil {
			return fmt.Errorf("userService.ResetPassword: revoke sessions: %w", err)
		}
	}
	return nil
}

func (s *userService) DeleteUser(ctx context.Context, projectID, developerID, userID uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, userID, projectID)
}
