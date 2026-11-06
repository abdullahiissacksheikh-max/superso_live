package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authModel "superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/dto"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	extModel "superso.io/core/internal/modules/extauth/model"
)

// UserTrackingService provides the admin dashboard with read access to
// session, device, and activity data for a given user within a project.
type UserTrackingService interface {
	GetSessions(ctx context.Context, projectID, developerID, userID uuid.UUID) ([]*extModel.AuthSession, error)
	RevokeSession(ctx context.Context, projectID, developerID, userID, sessionID uuid.UUID) error
	GetDevices(ctx context.Context, projectID, developerID, userID uuid.UUID) ([]*authModel.AuthDevice, error)
	GetActivity(ctx context.Context, projectID, developerID, userID uuid.UUID, limit, offset int) ([]*authModel.AuthActivity, int, error)
	// TrustDevice marks a device as trusted on behalf of an admin.
	TrustDevice(ctx context.Context, projectID, developerID, userID, deviceID uuid.UUID) error
	// UntrustDevice removes trust from a device on behalf of an admin.
	UntrustDevice(ctx context.Context, projectID, developerID, userID, deviceID uuid.UUID) error
	// GetUserSecurityOverride returns the active per-user security override, or nil if none.
	GetUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.UserSecurityOverrideResponse, error)
	// UpsertUserSecurityOverride creates or replaces the per-user security override.
	UpsertUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID, req *dto.UpsertUserSecurityOverrideRequest) (*dto.UserSecurityOverrideResponse, error)
	// DeleteUserSecurityOverride removes the per-user override, reverting to project defaults.
	DeleteUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID) error
}

type userTrackingService struct {
	sessionRepo     extRepo.SessionRepository
	deviceRepo      authRepo.DeviceRepository
	activityRepo    authRepo.ActivityRepository
	overrideRepo    authRepo.UserOverrideRepository
	projectRepo     projectOwnershipChecker
}

// NewUserTrackingService constructs a UserTrackingService for the admin dashboard.
func NewUserTrackingService(
	sessionRepo extRepo.SessionRepository,
	deviceRepo authRepo.DeviceRepository,
	activityRepo authRepo.ActivityRepository,
	overrideRepo authRepo.UserOverrideRepository,
	projectRepo projectOwnershipChecker,
) UserTrackingService {
	return &userTrackingService{
		sessionRepo:  sessionRepo,
		deviceRepo:   deviceRepo,
		activityRepo: activityRepo,
		overrideRepo: overrideRepo,
		projectRepo:  projectRepo,
	}
}

func (s *userTrackingService) GetSessions(ctx context.Context, projectID, developerID, userID uuid.UUID) ([]*extModel.AuthSession, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	sessions, err := s.sessionRepo.ListByUser(ctx, userID, projectID)
	if err != nil {
		return nil, fmt.Errorf("userTrackingService.GetSessions: %w", err)
	}
	return sessions, nil
}

func (s *userTrackingService) RevokeSession(ctx context.Context, projectID, developerID, userID, sessionID uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if err := s.sessionRepo.RevokeByID(ctx, sessionID, userID, projectID); err != nil {
		return fmt.Errorf("userTrackingService.RevokeSession: %w", err)
	}
	return nil
}

func (s *userTrackingService) GetDevices(ctx context.Context, projectID, developerID, userID uuid.UUID) ([]*authModel.AuthDevice, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	devices, err := s.deviceRepo.ListByUser(ctx, userID, projectID)
	if err != nil {
		return nil, fmt.Errorf("userTrackingService.GetDevices: %w", err)
	}
	return devices, nil
}

func (s *userTrackingService) GetActivity(ctx context.Context, projectID, developerID, userID uuid.UUID, limit, offset int) ([]*authModel.AuthActivity, int, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, 0, err
	}
	activities, total, err := s.activityRepo.ListByUser(ctx, userID, projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("userTrackingService.GetActivity: %w", err)
	}
	return activities, total, nil
}

func (s *userTrackingService) TrustDevice(ctx context.Context, projectID, developerID, userID, deviceID uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if err := s.deviceRepo.TrustDevice(ctx, deviceID, userID, projectID); err != nil {
		return fmt.Errorf("userTrackingService.TrustDevice: %w", err)
	}
	return nil
}

func (s *userTrackingService) UntrustDevice(ctx context.Context, projectID, developerID, userID, deviceID uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if err := s.deviceRepo.UntrustDevice(ctx, deviceID, userID, projectID); err != nil {
		return fmt.Errorf("userTrackingService.UntrustDevice: %w", err)
	}
	return nil
}

func (s *userTrackingService) GetUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID) (*dto.UserSecurityOverrideResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	o, err := s.overrideRepo.GetByUser(ctx, userID, projectID)
	if err != nil {
		return nil, fmt.Errorf("userTrackingService.GetUserSecurityOverride: %w", err)
	}
	if o == nil {
		return nil, nil
	}
	resp := dto.ToUserSecurityOverrideResponse(o)
	return &resp, nil
}

func (s *userTrackingService) UpsertUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID, req *dto.UpsertUserSecurityOverrideRequest) (*dto.UserSecurityOverrideResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	o := &authModel.UserSecurityOverride{
		UserID:                userID,
		ProjectID:             projectID,
		SessionMode:           req.SessionMode,
		SessionMaxDevices:     req.SessionMaxDevices,
		TrustedDevicesEnabled: req.TrustedDevicesEnabled,
		TrustedDevicesMax:     req.TrustedDevicesMax,
		AccessTokenMinutes:    req.AccessTokenMinutes,
		RefreshTokenDays:      req.RefreshTokenDays,
		SessionTimeoutMinutes: req.SessionTimeoutMinutes,
		AllowBypassOTP:        req.AllowBypassOTP,
		AllowMultipleSessions: req.AllowMultipleSessions,
	}

	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("userTrackingService.UpsertUserSecurityOverride: invalid expires_at: %w", err)
		}
		o.ExpiresAt = &t
	}

	result, err := s.overrideRepo.Upsert(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("userTrackingService.UpsertUserSecurityOverride: %w", err)
	}
	resp := dto.ToUserSecurityOverrideResponse(result)
	return &resp, nil
}

func (s *userTrackingService) DeleteUserSecurityOverride(ctx context.Context, projectID, developerID, userID uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if err := s.overrideRepo.Delete(ctx, userID, projectID); err != nil {
		return fmt.Errorf("userTrackingService.DeleteUserSecurityOverride: %w", err)
	}
	return nil
}
