package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
)

var ErrInvalidOTPPolicy = errors.New("invalid OTP policy")

// ValidateOTPPolicy rejects values that would silently turn a project limit
// into a fallback default or create an unbounded send/verification path.
func ValidateOTPPolicy(p *model.OTPPolicy) error {
	if p == nil || p.OTPLength < 4 || p.OTPLength > 8 ||
		(p.OTPFormat != model.OTPFormatNumeric && p.OTPFormat != model.OTPFormatAlphanumeric && p.OTPFormat != model.OTPFormatAlpha) ||
		p.OTPExpiryMinutes < 1 || p.OTPExpiryMinutes > 60 ||
		p.MaxVerificationAttempts < 1 || p.MaxVerificationAttempts > 20 ||
		p.LockDurationMinutes < 1 || p.LockDurationMinutes > 1440 ||
		p.PermanentLockThreshold < 1 || p.PermanentLockThreshold > 20 ||
		p.MinResendIntervalSeconds < 1 || p.MinResendIntervalSeconds > 3600 ||
		p.MaxPerMinute < 1 || p.MaxPerMinute > 100 ||
		p.MaxPerHour < 1 || p.MaxPerHour > 1000 ||
		p.MaxPerDay < 1 || p.MaxPerDay > 10000 ||
		p.MaxPerIPPerHour < 1 || p.MaxPerIPPerHour > 1000 ||
		p.MaxPerEmailPerHour < 1 || p.MaxPerEmailPerHour > 1000 ||
		p.MaxPerPhonePerHour < 1 || p.MaxPerPhonePerHour > 1000 ||
		p.MaxPerDevicePerHour < 1 || p.MaxPerDevicePerHour > 1000 {
		return ErrInvalidOTPPolicy
	}
	if e := p.EmailPolicy; e != nil {
		if e.ProjectHourCap < 0 || e.ProjectDayCap < 0 || e.ProjectMonthCap < 0 || e.ProjectHourCap > 1000000 || e.ProjectDayCap > 1000000 || e.ProjectMonthCap > 1000000 {
			return ErrInvalidOTPPolicy
		}
		if e.ExpiryMinutes < 1 || e.ExpiryMinutes > 60 ||
			e.MaxVerificationAttempts < 1 || e.MaxVerificationAttempts > 20 ||
			e.LockDurationMinutes < 1 || e.LockDurationMinutes > 1440 ||
			e.MinResendIntervalSeconds < 1 || e.MinResendIntervalSeconds > 3600 ||
			e.MaxPerMinute < 1 || e.MaxPerMinute > 100 ||
			e.MaxPerHour < 1 || e.MaxPerHour > 1000 ||
			e.MaxPerDay < 1 || e.MaxPerDay > 10000 ||
			e.MaxPerIPPerHour < 1 || e.MaxPerIPPerHour > 1000 ||
			e.MaxPerEmailPerHour < 1 || e.MaxPerEmailPerHour > 1000 ||
			e.MaxPerDevicePerHour < 1 || e.MaxPerDevicePerHour > 1000 {
			return ErrInvalidOTPPolicy
		}
	}
	return nil
}

// OTPPolicyService manages the project-level OTP policy.
type OTPPolicyService interface {
	// Get returns the OTP policy for the project, creating defaults if absent.
	Get(ctx context.Context, projectID, developerID uuid.UUID) (*model.OTPPolicy, error)
	// Update persists changes to the OTP policy.
	Update(ctx context.Context, projectID, developerID uuid.UUID, p *model.OTPPolicy) (*model.OTPPolicy, error)
}

type otpPolicyService struct {
	repo    repository.OTPPolicyRepository
	checker projectOwnershipChecker
}

// NewOTPPolicyService constructs an OTPPolicyService.
func NewOTPPolicyService(repo repository.OTPPolicyRepository, checker projectOwnershipChecker) OTPPolicyService {
	return &otpPolicyService{repo: repo, checker: checker}
}

func (s *otpPolicyService) Get(ctx context.Context, projectID, developerID uuid.UUID) (*model.OTPPolicy, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	p, err := s.repo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("otpPolicyService.Get: %w", err)
	}
	return p, nil
}

func (s *otpPolicyService) Update(ctx context.Context, projectID, developerID uuid.UUID, p *model.OTPPolicy) (*model.OTPPolicy, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	if err := ValidateOTPPolicy(p); err != nil {
		return nil, err
	}
	p.ProjectID = projectID
	updated, err := s.repo.Update(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("otpPolicyService.Update: %w", err)
	}
	return updated, nil
}
