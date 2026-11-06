package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// SettingsService manages per-project authentication settings.
type SettingsService interface {
	GetSettings(ctx context.Context, projectID, developerID uuid.UUID) (*dto.SettingsResponse, error)
	UpdateSettings(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpdateSettingsRequest) (*dto.SettingsResponse, error)
}

type settingsService struct {
	repo        authRepo.SettingsRepository
	projectRepo projectOwnershipChecker
}

// NewSettingsService constructs a SettingsService.
func NewSettingsService(repo authRepo.SettingsRepository, projChecker projectOwnershipChecker) SettingsService {
	return &settingsService{repo: repo, projectRepo: projChecker}
}

func (s *settingsService) GetSettings(ctx context.Context, projectID, developerID uuid.UUID) (*dto.SettingsResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	settings, err := s.repo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("settingsService.GetSettings: %w", err)
	}
	resp := dto.ToSettingsResponse(settings)
	return &resp, nil
}

func (s *settingsService) UpdateSettings(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpdateSettingsRequest) (*dto.SettingsResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	// Ensure the settings row exists, and capture its current value. Fields
	// not part of UpdateSettingsRequest (VerificationMethod,
	// VerificationCallbackURL — deprecated, see model.AuthSettings) must be
	// carried forward from the existing row rather than left at their Go
	// zero value, otherwise Update below would write "" for
	// verification_method, which violates the
	// auth_settings_verification_method_check CHECK constraint
	// (verification_method IN ('otp', 'link')) and the whole update fails.
	existing, err := s.repo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("settingsService.UpdateSettings: ensure row: %w", err)
	}

	origins := req.AllowedOrigins
	if origins == nil {
		origins = []string{}
	}

	// Every numeric field: an omitted (nil) value keeps what is persisted.
	// An explicit 0 is kept as 0 — for the duration fields that is
	// "unlimited" (see dto.UpdateSettingsRequest).
	keep := func(v *int, current int) int {
		if v == nil {
			return current
		}
		return *v
	}

	// Access-token expiry is stored twice: the minutes value the API talks in
	// (0 = unlimited) and the mode column the issuance path reads. They are
	// written together so the two can never disagree. A request that only
	// sends the legacy mode still works: 'unlimited' sets 0 minutes, and
	// 'finite' restores the last positive value (or the default).
	jwtMinutes := keep(req.JWTExpirationMinutes, jwtMinutesOf(existing))
	if req.JWTExpirationMinutes == nil && req.AccessTokenExpiryMode != "" {
		switch req.AccessTokenExpiryMode {
		case model.AccessTokenExpiryUnlimited:
			jwtMinutes = 0
		case model.AccessTokenExpiryFinite:
			if jwtMinutes = existing.JWTExpirationMinutes; jwtMinutes == 0 {
				jwtMinutes = model.DefaultSettings(projectID).JWTExpirationMinutes
			}
		}
	}
	mode := model.AccessTokenExpiryFinite
	if jwtMinutes == 0 {
		mode = model.AccessTokenExpiryUnlimited
	}

	updated, err := s.repo.Update(ctx, projectID, &model.AuthSettings{
		ProjectID:                projectID,
		AccessTokenExpiryMode:    mode,
		JWTExpirationMinutes:     jwtMinutes,
		RefreshTokenDays:         keep(req.RefreshTokenDays, existing.RefreshTokenDays),
		RequireEmailVerification: req.RequireEmailVerification,
		RequirePhoneVerification: req.RequirePhoneVerification,
		MinPasswordLength:        keep(req.MinPasswordLength, existing.MinPasswordLength),
		PasswordPolicy:           req.PasswordPolicy,
		AllowPasswordReset:       req.AllowPasswordReset,
		SessionTimeoutMinutes:    keep(req.SessionTimeoutMinutes, existing.SessionTimeoutMinutes),
		RateLimitAttempts:        keep(req.RateLimitAttempts, existing.RateLimitAttempts),
		AllowedOrigins:           origins,
		VerificationMethod:       existing.VerificationMethod,
		VerificationCallbackURL:  existing.VerificationCallbackURL,
	})
	if err != nil {
		return nil, fmt.Errorf("settingsService.UpdateSettings: %w", err)
	}

	resp := dto.ToSettingsResponse(updated)
	return &resp, nil
}

// jwtMinutesOf reports a stored row's access-token expiry the way the API
// expresses it: 0 when unlimited, including for rows written before 0 became
// the stored form (those kept their last finite value next to the mode).
func jwtMinutesOf(s *model.AuthSettings) int {
	if s.AccessTokenExpiryMode == model.AccessTokenExpiryUnlimited {
		return 0
	}
	return s.JWTExpirationMinutes
}
