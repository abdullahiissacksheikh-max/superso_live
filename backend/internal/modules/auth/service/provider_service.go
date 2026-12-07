package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// ProviderService manages authentication provider behavior configuration.
// Credentials are NOT managed here — they live in IntegrationService.
type ProviderService interface {
	ListProviders(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.ProviderResponse, error)
	GetProvider(ctx context.Context, projectID, developerID uuid.UUID, provider model.ProviderType) (*dto.ProviderResponse, error)
	UpsertEmailProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertEmailProviderRequest) (*dto.ProviderResponse, error)
	UpsertGoogleProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertGoogleProviderRequest) (*dto.ProviderResponse, error)
	UpsertFacebookProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertFacebookProviderRequest) (*dto.ProviderResponse, error)
	UpsertPhoneProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertPhoneProviderRequest) (*dto.ProviderResponse, error)
	// SetOAuthCallbackBase records the server's OAUTH_CALLBACK_BASE_URL, from
	// which responses report each OAuth provider's callback_url. Call once at
	// startup, before serving.
	SetOAuthCallbackBase(base string)
}

type providerService struct {
	repo         authRepo.ProviderRepository
	projectRepo  projectOwnershipChecker
	callbackBase string // validated; "" = OAuth not configured on this server
}

func (s *providerService) SetOAuthCallbackBase(base string) {
	s.callbackBase = ""
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	u, err := url.Parse(base)
	// The same rule the OAuth handler applies before it will run a flow.
	if err == nil && u.Host != "" && u.RawQuery == "" && u.Fragment == "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
		s.callbackBase = base
	}
}

// withCallback adds the read-only callback_url to Google and Facebook.
func (s *providerService) withCallback(r dto.ProviderResponse) dto.ProviderResponse {
	if r.Provider != model.ProviderGoogle && r.Provider != model.ProviderFacebook {
		return r
	}
	r.CallbackURL = &dto.OptionalString{}
	if s.callbackBase != "" {
		r.CallbackURL = &dto.OptionalString{Value: s.callbackBase + "/v1/auth/" + string(r.Provider) + "/callback", Set: true}
	}
	return r
}

// NewProviderService constructs a ProviderService.
func NewProviderService(repo authRepo.ProviderRepository, projChecker projectOwnershipChecker) ProviderService {
	return &providerService{repo: repo, projectRepo: projChecker}
}

// computeState derives the provider state from its config.
func computeState(p *model.AuthProviderConfig) model.ProviderState {
	if p.IsEnabled {
		return model.ProviderStateActive
	}
	if len(p.Config) > 0 || p.IntegrationID != nil {
		return model.ProviderStateConfigured
	}
	return model.ProviderStateNotConfigured
}

// buildDefaultProviderResponse creates a placeholder for a not-yet-configured provider.
func buildDefaultProviderResponse(projectID uuid.UUID, provider model.ProviderType) dto.ProviderResponse {
	return dto.ProviderResponse{
		ID:        uuid.Nil.String(),
		ProjectID: projectID.String(),
		Provider:  provider,
		IsEnabled: false,
		Config:    map[string]interface{}{},
		State:     model.ProviderStateNotConfigured,
	}
}

// parseIntegrationID converts *string from the request DTO to *uuid.UUID.
func parseIntegrationID(s *string) *uuid.UUID {
	if s == nil || *s == "" {
		return nil
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return nil
	}
	return &id
}

func (s *providerService) ListProviders(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	stored, err := s.repo.FindAllByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("providerService.ListProviders: %w", err)
	}

	storedMap := make(map[model.ProviderType]*model.AuthProviderConfig)
	for _, p := range stored {
		storedMap[p.Provider] = p
	}

	responses := make([]dto.ProviderResponse, 0, len(model.AllProviderTypes()))
	for _, pt := range model.AllProviderTypes() {
		if p, ok := storedMap[pt]; ok {
			p.State = computeState(p)
			responses = append(responses, s.withCallback(dto.ToProviderResponse(p)))
		} else {
			responses = append(responses, s.withCallback(buildDefaultProviderResponse(projectID, pt)))
		}
	}
	return responses, nil
}

func (s *providerService) GetProvider(ctx context.Context, projectID, developerID uuid.UUID, provider model.ProviderType) (*dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	p, err := s.repo.FindByProvider(ctx, projectID, provider)
	if err != nil {
		if err == authErrors.ErrProviderNotFound {
			r := s.withCallback(buildDefaultProviderResponse(projectID, provider))
			return &r, nil
		}
		return nil, fmt.Errorf("providerService.GetProvider: %w", err)
	}

	p.State = computeState(p)
	resp := s.withCallback(dto.ToProviderResponse(p))
	return &resp, nil
}

func (s *providerService) UpsertEmailProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertEmailProviderRequest) (*dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	cfg := &model.AuthProviderConfig{
		ProjectID: projectID,
		Provider:  model.ProviderEmail,
		IsEnabled: req.IsEnabled,
		Config: model.ProviderConfigMap{
			"require_email_verification": req.RequireEmailVerification,
			"allow_registration":         req.AllowRegistration,
			"allow_login":                req.AllowLogin,
			"min_password_length":        req.MinPasswordLength,
			"password_policy":            req.PasswordPolicy,
			"allow_password_reset":       req.AllowPasswordReset,
		},
		IntegrationID: parseIntegrationID(req.IntegrationID),
	}

	saved, err := s.repo.UpsertGuarded(ctx, cfg, req.ConfirmLockout)
	if err != nil {
		return nil, fmt.Errorf("providerService.UpsertEmailProvider: %w", err)
	}
	saved.State = computeState(saved)
	resp := s.withCallback(dto.ToProviderResponse(saved))
	return &resp, nil
}

// oauthConfig merges the OAuth settings of a request into the stored ones.
func (s *providerService) oauthConfig(ctx context.Context, projectID uuid.UUID, provider model.ProviderType, urls *[]string, allowRegistration *bool) (model.ProviderConfigMap, error) {
	config := model.ProviderConfigMap{}
	if existing, err := s.repo.FindByProvider(ctx, projectID, provider); err == nil {
		for k, v := range existing.Config {
			config[k] = v
		}
	} else if !errors.Is(err, authErrors.ErrProviderNotFound) {
		return nil, err
	}
	if urls != nil {
		if len(*urls) > 20 {
			return nil, authErrors.ErrInvalidRedirectURL
		}
		for _, u := range *urls {
			if !model.ValidRedirectURL(u) {
				return nil, authErrors.ErrInvalidRedirectURL
			}
		}
		config["redirect_urls"] = *urls
	}
	if allowRegistration != nil {
		config["allow_registration"] = *allowRegistration
	}
	return config, nil
}

func (s *providerService) UpsertGoogleProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertGoogleProviderRequest) (*dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	config, err := s.oauthConfig(ctx, projectID, model.ProviderGoogle, req.RedirectURLs, req.AllowRegistration)
	if err != nil {
		return nil, err
	}
	cfg := &model.AuthProviderConfig{
		ProjectID:     projectID,
		Provider:      model.ProviderGoogle,
		IsEnabled:     req.IsEnabled,
		Config:        config,
		IntegrationID: parseIntegrationID(req.IntegrationID),
	}

	saved, err := s.repo.UpsertGuarded(ctx, cfg, req.ConfirmLockout)
	if err != nil {
		return nil, fmt.Errorf("providerService.UpsertGoogleProvider: %w", err)
	}
	saved.State = computeState(saved)
	resp := s.withCallback(dto.ToProviderResponse(saved))
	return &resp, nil
}

func (s *providerService) UpsertFacebookProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertFacebookProviderRequest) (*dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	config, err := s.oauthConfig(ctx, projectID, model.ProviderFacebook, req.RedirectURLs, req.AllowRegistration)
	if err != nil {
		return nil, err
	}
	cfg := &model.AuthProviderConfig{
		ProjectID:     projectID,
		Provider:      model.ProviderFacebook,
		IsEnabled:     req.IsEnabled,
		Config:        config,
		IntegrationID: parseIntegrationID(req.IntegrationID),
	}

	saved, err := s.repo.UpsertGuarded(ctx, cfg, req.ConfirmLockout)
	if err != nil {
		return nil, fmt.Errorf("providerService.UpsertFacebookProvider: %w", err)
	}
	saved.State = computeState(saved)
	resp := s.withCallback(dto.ToProviderResponse(saved))
	return &resp, nil
}

func (s *providerService) UpsertPhoneProvider(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertPhoneProviderRequest) (*dto.ProviderResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	allowRegistration := true
	if req.AllowRegistration != nil {
		allowRegistration = *req.AllowRegistration
	}
	cfg := &model.AuthProviderConfig{
		ProjectID: projectID,
		Provider:  model.ProviderPhone,
		IsEnabled: req.IsEnabled,
		Config: model.ProviderConfigMap{
			"otp_length":         req.OTPLength,
			"otp_expiry":         req.OTPExpiry,
			"allow_registration": allowRegistration,
		},
		IntegrationID: parseIntegrationID(req.IntegrationID),
	}

	saved, err := s.repo.UpsertGuarded(ctx, cfg, req.ConfirmLockout)
	if err != nil {
		return nil, fmt.Errorf("providerService.UpsertPhoneProvider: %w", err)
	}
	saved.State = computeState(saved)
	resp := s.withCallback(dto.ToProviderResponse(saved))
	return &resp, nil
}
