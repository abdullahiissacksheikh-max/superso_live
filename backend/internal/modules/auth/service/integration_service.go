package service

import (
	"context"
	"errors"
	"fmt"
	"superso.io/core/pkg/messaging"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	"superso.io/core/pkg/crypto"
)

// IntegrationService manages third-party service integrations.
type IntegrationService interface {
	ListIntegrations(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.IntegrationResponse, error)
	GetIntegration(ctx context.Context, projectID, developerID uuid.UUID, provider model.IntegrationProvider) (*dto.IntegrationResponse, error)
	UpsertResend(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertResendRequest) (*dto.IntegrationResponse, error)
	UpsertAfricasTalking(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertAfricasTalkingRequest) (*dto.IntegrationResponse, error)
	UpsertHormuud(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertHormuudRequest) (*dto.IntegrationResponse, error)
	VerifyHormuud(ctx context.Context, projectID, developerID uuid.UUID) (*dto.IntegrationResponse, error)
	UpsertGoogleIntegration(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertGoogleIntegrationRequest) (*dto.IntegrationResponse, error)
	UpsertFacebookIntegration(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertFacebookIntegrationRequest) (*dto.IntegrationResponse, error)
	DeleteIntegration(ctx context.Context, projectID, developerID uuid.UUID, id uuid.UUID) error
}

type integrationService struct {
	repo        authRepo.IntegrationRepository
	projectRepo projectOwnershipChecker
	encKey      []byte
}

// NewIntegrationService constructs an IntegrationService.
func NewIntegrationService(repo authRepo.IntegrationRepository, projChecker projectOwnershipChecker, encKey []byte) IntegrationService {
	return &integrationService{repo: repo, projectRepo: projChecker, encKey: encKey}
}

// safeConfig returns a copy of credentials with all _enc keys removed.
// This is the only config map ever returned to the client.
func safeConfig(creds model.IntegrationCredentials) map[string]interface{} {
	out := make(map[string]interface{}, len(creds))
	for k, v := range creds {
		if len(k) >= 4 && k[len(k)-4:] == "_enc" {
			continue // never expose encrypted values
		}
		out[k] = v
	}
	return out
}

func (s *integrationService) ListIntegrations(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	stored, err := s.repo.FindAllByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("integrationService.ListIntegrations: %w", err)
	}

	// Index stored integrations by provider.
	storedMap := make(map[model.IntegrationProvider]*model.AuthIntegration, len(stored))
	for _, i := range stored {
		storedMap[i.Provider] = i
	}

	// Return all supported providers; fill gaps with empty placeholders.
	responses := make([]dto.IntegrationResponse, 0, len(model.AllIntegrationProviders()))
	for _, p := range model.AllIntegrationProviders() {
		if i, ok := storedMap[p]; ok {
			responses = append(responses, dto.ToIntegrationResponse(i, safeConfig(i.Credentials)))
		} else {
			responses = append(responses, buildDefaultIntegrationResponse(projectID, p))
		}
	}
	return responses, nil
}

func (s *integrationService) GetIntegration(ctx context.Context, projectID, developerID uuid.UUID, provider model.IntegrationProvider) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	i, err := s.repo.FindByProvider(ctx, projectID, provider)
	if err != nil {
		if err == authErrors.ErrIntegrationNotFound {
			r := buildDefaultIntegrationResponse(projectID, provider)
			return &r, nil
		}
		return nil, fmt.Errorf("integrationService.GetIntegration: %w", err)
	}
	r := dto.ToIntegrationResponse(i, safeConfig(i.Credentials))
	return &r, nil
}

func (s *integrationService) UpsertResend(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertResendRequest) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	encAPIKey, err := crypto.Encrypt(s.encKey, req.APIKey)
	if err != nil {
		return nil, authErrors.ErrEncryptionFailed
	}

	i := &model.AuthIntegration{
		ProjectID: projectID,
		Type:      model.IntegrationTypeEmail,
		Provider:  model.IntegrationProviderResend,
		Enabled:   req.Enabled,
		Credentials: model.IntegrationCredentials{
			"api_key_enc": encAPIKey, // NEVER returned
			"from_email":  req.FromEmail,
			"reply_to":    req.ReplyTo,
		},
	}

	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.UpsertResend: %w", err)
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

func (s *integrationService) UpsertAfricasTalking(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertAfricasTalkingRequest) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	encAPIKey, err := crypto.Encrypt(s.encKey, req.APIKey)
	if err != nil {
		return nil, authErrors.ErrEncryptionFailed
	}

	i := &model.AuthIntegration{
		ProjectID: projectID,
		Type:      model.IntegrationTypeSMS,
		Provider:  model.IntegrationProviderAfricasTalking,
		Enabled:   req.Enabled,
		Credentials: model.IntegrationCredentials{
			"api_key_enc": encAPIKey, // NEVER returned
			"username":    req.Username,
			"sender_id":   req.SenderID,
		},
	}

	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.UpsertAfricasTalking: %w", err)
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

func (s *integrationService) UpsertHormuud(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertHormuudRequest) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	existing, findErr := s.repo.FindByProvider(ctx, projectID, model.IntegrationProviderHormuud)
	if findErr != nil && !errors.Is(findErr, authErrors.ErrIntegrationNotFound) {
		return nil, fmt.Errorf("integrationService.UpsertHormuud: %w", findErr)
	}
	var encPassword string
	var err error
	if req.Password != "" {
		if encPassword, err = crypto.Encrypt(s.encKey, req.Password); err != nil {
			return nil, authErrors.ErrEncryptionFailed
		}
	} else if existing != nil {
		encPassword, _ = existing.Credentials["password_enc"].(string)
	}
	if encPassword == "" {
		return nil, authErrors.ErrPasswordRequired
	}

	authType := req.AuthType
	if authType == "" {
		authType = string(model.HormuudAuthBearer)
	}
	validity := req.DefaultValidity
	if validity <= 0 {
		validity = 3600
	}

	i := &model.AuthIntegration{
		ProjectID: projectID,
		Type:      model.IntegrationTypeSMS,
		Provider:  model.IntegrationProviderHormuud,
		Enabled:   req.Enabled,
		Credentials: model.IntegrationCredentials{
			"username":     req.Username,
			"password_enc": encPassword, // NEVER returned
			"sender_id":    req.SenderID,
			"auth_type":    authType,
			"validity":     validity,
		},
	}

	// Enabling requires the credentials to pass verification first. On failure
	// the configuration is still saved, disabled, so nothing has to be re-entered.
	var verifyErr error
	if req.Enabled {
		verifyErr = s.verifyHormuud(ctx, i)
		if verifyErr != nil {
			i.Enabled = false
		}
	}
	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.UpsertHormuud: %w", err)
	}
	if verifyErr != nil {
		return nil, fmt.Errorf("%w: %s", authErrors.ErrProviderVerificationFailed, verifyErr.Error())
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

// verifyHormuud checks the stored credentials against the Hormuud token
// endpoint (no SMS is sent) and records the outcome on i. Basic auth has no
// documented check without sending, so it is recorded as unverified.
func (s *integrationService) verifyHormuud(ctx context.Context, i *model.AuthIntegration) error {
	adapter, err := messaging.NewSMSProvider(model.IntegrationProviderHormuud, i.Credentials, s.encKey)
	if err != nil {
		return err
	}
	h, ok := adapter.(*messaging.HormuudAdapter)
	if !ok {
		return errors.New("unexpected Hormuud adapter")
	}
	vctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	err = h.VerifyCredentials(vctx)
	result := "verified"
	switch {
	case err == nil:
	case errors.Is(err, messaging.ErrHormuudVerifyUnsupported):
		result, err = "unverifiable_basic_auth", nil
	case errors.Is(err, messaging.ErrHormuudAuthFailed):
		result = "authentication_failed"
	default:
		result = "gateway_unreachable"
	}
	i.Credentials["verification"] = result
	i.Credentials["verified_at"] = time.Now().UTC().Format(time.RFC3339)
	return err
}

// VerifyHormuud re-checks the saved credentials and records the result.
func (s *integrationService) VerifyHormuud(ctx context.Context, projectID, developerID uuid.UUID) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	i, err := s.repo.FindByProvider(ctx, projectID, model.IntegrationProviderHormuud)
	if err != nil {
		return nil, err
	}
	verifyErr := s.verifyHormuud(ctx, i)
	if verifyErr != nil {
		i.Enabled = false
	}
	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.VerifyHormuud: %w", err)
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

func (s *integrationService) UpsertGoogleIntegration(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertGoogleIntegrationRequest) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	encSecret, err := crypto.Encrypt(s.encKey, req.ClientSecret)
	if err != nil {
		return nil, authErrors.ErrEncryptionFailed
	}

	i := &model.AuthIntegration{
		ProjectID: projectID,
		Type:      model.IntegrationTypeOAuth,
		Provider:  model.IntegrationProviderGoogle,
		Enabled:   req.Enabled,
		Credentials: model.IntegrationCredentials{
			"client_id":         req.ClientID,
			"client_secret_enc": encSecret, // NEVER returned
		},
	}

	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.UpsertGoogleIntegration: %w", err)
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

func (s *integrationService) UpsertFacebookIntegration(ctx context.Context, projectID, developerID uuid.UUID, req *dto.UpsertFacebookIntegrationRequest) (*dto.IntegrationResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	encSecret, err := crypto.Encrypt(s.encKey, req.AppSecret)
	if err != nil {
		return nil, authErrors.ErrEncryptionFailed
	}

	i := &model.AuthIntegration{
		ProjectID: projectID,
		Type:      model.IntegrationTypeOAuth,
		Provider:  model.IntegrationProviderFacebook,
		Enabled:   req.Enabled,
		Credentials: model.IntegrationCredentials{
			"app_id":         req.AppID,
			"app_secret_enc": encSecret, // NEVER returned
		},
	}

	saved, err := s.repo.Upsert(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("integrationService.UpsertFacebookIntegration: %w", err)
	}
	r := dto.ToIntegrationResponse(saved, safeConfig(saved.Credentials))
	return &r, nil
}

func (s *integrationService) DeleteIntegration(ctx context.Context, projectID, developerID uuid.UUID, id uuid.UUID) error {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id, projectID)
}

// buildDefaultIntegrationResponse creates a placeholder for an unconfigured integration.
func buildDefaultIntegrationResponse(projectID uuid.UUID, provider model.IntegrationProvider) dto.IntegrationResponse {
	return dto.IntegrationResponse{
		ID:        uuid.Nil.String(),
		ProjectID: projectID.String(),
		Type:      model.IntegrationTypeForProvider(provider),
		Provider:  provider,
		Config:    map[string]interface{}{},
		Enabled:   false,
	}
}
