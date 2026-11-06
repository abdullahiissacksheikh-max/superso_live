package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
)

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
	p.ProjectID = projectID
	updated, err := s.repo.Update(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("otpPolicyService.Update: %w", err)
	}
	return updated, nil
}
