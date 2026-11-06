package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// SecurityPolicyService manages per-project security policy configuration.
type SecurityPolicyService interface {
	// GetPolicy returns the project's security policy, creating defaults on first access.
	GetPolicy(ctx context.Context, projectID, developerID uuid.UUID) (*dto.SecurityPolicyResponse, error)
	// UpdatePolicy replaces the project's security policy.
	UpdatePolicy(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpdateSecurityPolicyRequest) (*dto.SecurityPolicyResponse, error)
}

type securityPolicyService struct {
	repo        authRepo.SecurityPolicyRepository
	projectRepo projectOwnershipChecker
}

// NewSecurityPolicyService constructs a SecurityPolicyService.
func NewSecurityPolicyService(repo authRepo.SecurityPolicyRepository, projChecker projectOwnershipChecker) SecurityPolicyService {
	return &securityPolicyService{repo: repo, projectRepo: projChecker}
}

func (s *securityPolicyService) GetPolicy(ctx context.Context, projectID, developerID uuid.UUID) (*dto.SecurityPolicyResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	p, err := s.repo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("securityPolicyService.GetPolicy: %w", err)
	}
	resp := dto.ToSecurityPolicyResponse(p)
	return &resp, nil
}

func (s *securityPolicyService) UpdatePolicy(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpdateSecurityPolicyRequest) (*dto.SecurityPolicyResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	// Ensure row exists before updating.
	if _, err := s.repo.GetOrCreate(ctx, projectID); err != nil {
		return nil, fmt.Errorf("securityPolicyService.UpdatePolicy: ensure: %w", err)
	}

	// Apply safe defaults for values that cannot be zero.
	if req.SessionMode == "" {
		req.SessionMode = string(model.SessionModeUnlimited)
	}
	if req.SessionLimitBehavior == "" {
		req.SessionLimitBehavior = string(model.SessionLimitReject)
	}
	if req.SessionLimitMessage == "" {
		req.SessionLimitMessage = "Maximum devices reached."
	}
	if req.TrustedDeviceLifetime == "" {
		req.TrustedDeviceLifetime = string(model.TrustedDevice30Days)
	}
	if req.ImpossibleTravelWindowMinutes == 0 {
		req.ImpossibleTravelWindowMinutes = 90
	}

	p := &model.SecurityPolicy{
		ProjectID:            projectID,
		SessionMode:          model.SessionMode(req.SessionMode),
		SessionMaxDevices:    req.SessionMaxDevices,
		SessionLimitBehavior: model.SessionLimitBehavior(req.SessionLimitBehavior),
		SessionLimitMessage:  req.SessionLimitMessage,

		PwdChangeLogoutOthers:  req.PwdChangeLogoutOthers,
		PwdChangeLogoutAll:     req.PwdChangeLogoutAll,
		PwdChangeRevokeTokens:  req.PwdChangeRevokeTokens,
		PwdChangeRemoveTrusted: req.PwdChangeRemoveTrusted,
		PwdChangeRequireLogin:  req.PwdChangeRequireLogin,
		PwdChangeSendEmail:     req.PwdChangeSendEmail,
		PwdChangeSendSMS:       req.PwdChangeSendSMS,
		PwdChangeLogEvent:      req.PwdChangeLogEvent,

		TrustedDevicesEnabled:        req.TrustedDevicesEnabled,
		TrustedDevicesMax:            req.TrustedDevicesMax,
		TrustedDeviceLifetime:        model.TrustedDeviceLifetime(req.TrustedDeviceLifetime),
		TrustedDeviceRequireOTPNew:   req.TrustedDeviceRequireOTPNew,
		TrustedDeviceSkipOTPTrusted:  req.TrustedDeviceSkipOTPTrusted,
		TrustedDeviceRequirePassword: req.TrustedDeviceRequirePassword,
		TrustedDeviceAllowRemove:     req.TrustedDeviceAllowRemove,
		TrustedDeviceAllowRename:     req.TrustedDeviceAllowRename,
		TrustedDeviceAdminRevoke:     req.TrustedDeviceAdminRevoke,

		FingerprintEnabled:         req.FingerprintEnabled,
		FingerprintStoreIP:         req.FingerprintStoreIP,
		FingerprintStoreLocation:   req.FingerprintStoreLocation,
		FingerprintStoreSDK:        req.FingerprintStoreSDK,
		FingerprintSurvivesRefresh: req.FingerprintSurvivesRefresh,

		NewDeviceSendEmail:     req.NewDeviceSendEmail,
		NewDeviceSendSMS:       req.NewDeviceSendSMS,
		NewDeviceLogEvent:      req.NewDeviceLogEvent,
		NewDeviceMarkUntrusted: req.NewDeviceMarkUntrusted,

		ImpossibleTravelEnabled:       req.ImpossibleTravelEnabled,
		ImpossibleTravelWindowMinutes: req.ImpossibleTravelWindowMinutes,
		ImpossibleTravelSendEmail:     req.ImpossibleTravelSendEmail,
		ImpossibleTravelSendSMS:       req.ImpossibleTravelSendSMS,
		ImpossibleTravelRequireOTP:    req.ImpossibleTravelRequireOTP,
		ImpossibleTravelRequireReauth: req.ImpossibleTravelRequireReauth,

		RiskEngineEnabled:  req.RiskEngineEnabled,
		RiskHighRequireOTP: req.RiskHighRequireOTP,
		RiskHighNotifyUser: req.RiskHighNotifyUser,
		RiskHighLogEvent:   req.RiskHighLogEvent,

		LoginAlertEmail:       req.LoginAlertEmail,
		LoginAlertSMS:         req.LoginAlertSMS,
		LoginAlertTrustedOnly: req.LoginAlertTrustedOnly,

		RefreshTokenRotation:             req.RefreshTokenRotation,
		RefreshTokenReuseIntervalSeconds: req.RefreshTokenReuseIntervalSeconds,
	}

	updated, err := s.repo.Update(ctx, projectID, p)
	if err != nil {
		return nil, fmt.Errorf("securityPolicyService.UpdatePolicy: %w", err)
	}
	resp := dto.ToSecurityPolicyResponse(updated)
	return &resp, nil
}

// ensure time is referenced (used in model zero-value check)
var _ = time.Now
