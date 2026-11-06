package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authDTO "superso.io/core/internal/modules/auth/dto"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
)

// UserService handles user management operations exposed via the external API.
type UserService interface {
	// GetByID returns a single user by ID (scoped to project).
	GetByID(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error)
	// List returns a paginated list of users for the project.
	List(ctx context.Context, projectID uuid.UUID, q *extDto.ListUsersQuery) ([]*authModel.AuthUser, int, error)
	// UpdateProfile patches profile fields for the authenticated end user.
	UpdateProfile(ctx context.Context, userID, projectID uuid.UUID, req *extDto.UpdateProfileRequest) (*authModel.AuthUser, error)
	// UpdateUser patches profile fields for any user (admin-level external API).
	UpdateUser(ctx context.Context, id, projectID uuid.UUID, req *extDto.UpdateUserRequest) (*authModel.AuthUser, error)
	// Disable disables a user account.
	Disable(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error)
	// Enable re-enables a user account.
	Enable(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error)
	// Delete soft-deletes a user account and revokes all sessions.
	Delete(ctx context.Context, id, projectID uuid.UUID, sessionSvc SessionService) error
}

type userService struct {
	userRepo authRepo.UserRepository
}

// NewUserService constructs a UserService.
func NewUserService(userRepo authRepo.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetByID(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error) {
	user, err := s.userRepo.FindByID(ctx, id, projectID)
	if err != nil {
		return nil, extErrors.ErrUserNotFound
	}
	return user, nil
}

func (s *userService) List(ctx context.Context, projectID uuid.UUID, q *extDto.ListUsersQuery) ([]*authModel.AuthUser, int, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	page := q.Page
	if page < 1 {
		page = 1
	}

	params := authDTO.ListUsersParams{
		Search:   q.Search,
		Provider: q.Provider,
		Status:   q.Status,
		Page:     page,
		Limit:    limit,
	}

	users, total, err := s.userRepo.FindAllByProject(ctx, projectID, params)
	if err != nil {
		return nil, 0, fmt.Errorf("userService.List: %w", err)
	}
	return users, total, nil
}

func (s *userService) UpdateProfile(ctx context.Context, userID, projectID uuid.UUID, req *extDto.UpdateProfileRequest) (*authModel.AuthUser, error) {
	user, err := s.userRepo.FindByID(ctx, userID, projectID)
	if err != nil {
		return nil, extErrors.ErrUserNotFound
	}

	fullName := user.FullName
	if req.FullName != nil {
		fullName = *req.FullName
	}

	if err := s.userRepo.UpdateProfile(ctx, userID, projectID, fullName, req.Username, req.AvatarURL, req.Country, req.Timezone); err != nil {
		return nil, fmt.Errorf("userService.UpdateProfile: %w", err)
	}

	return s.userRepo.FindByID(ctx, userID, projectID)
}

func (s *userService) UpdateUser(ctx context.Context, id, projectID uuid.UUID, req *extDto.UpdateUserRequest) (*authModel.AuthUser, error) {
	user, err := s.userRepo.FindByID(ctx, id, projectID)
	if err != nil {
		return nil, extErrors.ErrUserNotFound
	}

	fullName := user.FullName
	if req.FullName != nil {
		fullName = *req.FullName
	}

	if err := s.userRepo.UpdateProfile(ctx, id, projectID, fullName, req.Username, req.AvatarURL, req.Country, req.Timezone); err != nil {
		return nil, fmt.Errorf("userService.UpdateUser: %w", err)
	}

	return s.userRepo.FindByID(ctx, id, projectID)
}

func (s *userService) Disable(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error) {
	u, err := s.userRepo.SetDisabled(ctx, id, projectID, true)
	if err != nil {
		return nil, extErrors.ErrUserNotFound
	}
	return u, nil
}

func (s *userService) Enable(ctx context.Context, id, projectID uuid.UUID) (*authModel.AuthUser, error) {
	u, err := s.userRepo.SetDisabled(ctx, id, projectID, false)
	if err != nil {
		return nil, extErrors.ErrUserNotFound
	}
	return u, nil
}

func (s *userService) Delete(ctx context.Context, id, projectID uuid.UUID, sessionSvc SessionService) error {
	// Revoke all sessions first.
	_ = sessionSvc.RevokeAll(ctx, id, projectID)

	if err := s.userRepo.Delete(ctx, id, projectID); err != nil {
		return extErrors.ErrUserNotFound
	}
	return nil
}
