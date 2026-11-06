package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
	"superso.io/core/pkg/crypto"
)

// WebhookAdminService manages webhook endpoints for the admin dashboard.
// It is distinct from WebhookService (which dispatches events). This service
// handles CRUD operations on webhook configuration.
//
// Webhook signing secrets are AES-256-GCM encrypted at rest.
// They are NEVER returned to the client after creation.
type WebhookAdminService interface {
	// List returns all webhooks for the project (secrets redacted).
	List(ctx context.Context, projectID, developerID uuid.UUID) ([]*model.AuthWebhook, error)
	// Get returns one webhook by ID (secret redacted).
	Get(ctx context.Context, id, projectID, developerID uuid.UUID) (*model.AuthWebhook, error)
	// Create inserts a new webhook, encrypting the provided plaintext secret.
	Create(ctx context.Context, projectID, developerID uuid.UUID, url, secret, description string, events []string) (*model.AuthWebhook, error)
	// Update modifies an existing webhook.
	// If newSecret is non-empty, it replaces the stored secret (re-encrypted at rest).
	Update(ctx context.Context, id, projectID, developerID uuid.UUID, url, newSecret, description string, events []string, enabled bool) (*model.AuthWebhook, error)
	// Delete removes a webhook.
	Delete(ctx context.Context, id, projectID, developerID uuid.UUID) error
	// ListDeliveries returns recent delivery logs for a webhook (no auth check — delivery IDs are opaque).
	ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]*model.WebhookDelivery, error)
}

type webhookAdminService struct {
	repo    repository.WebhookRepository
	encKey  []byte
	checker projectOwnershipChecker
}

// NewWebhookAdminService constructs a WebhookAdminService.
func NewWebhookAdminService(repo repository.WebhookRepository, checker projectOwnershipChecker, encKey []byte) WebhookAdminService {
	return &webhookAdminService{
		repo:    repo,
		encKey:  encKey,
		checker: checker,
	}
}

func (s *webhookAdminService) List(ctx context.Context, projectID, developerID uuid.UUID) ([]*model.AuthWebhook, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	result, err := s.repo.List(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.List: %w", err)
	}
	// Clear secrets — never returned to client.
	for _, w := range result {
		w.Secret = ""
	}
	return result, nil
}

func (s *webhookAdminService) Get(ctx context.Context, id, projectID, developerID uuid.UUID) (*model.AuthWebhook, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	w, err := s.repo.Get(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.Get: %w", err)
	}
	w.Secret = "" // never returned to client
	return w, nil
}

func (s *webhookAdminService) Create(ctx context.Context, projectID, developerID uuid.UUID, url, secret, description string, events []string) (*model.AuthWebhook, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	encSecret, err := crypto.Encrypt(s.encKey, secret)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.Create encrypt: %w", err)
	}
	w := &model.AuthWebhook{
		ProjectID:   projectID,
		URL:         url,
		Secret:      encSecret,
		Events:      events,
		Enabled:     true,
		Description: description,
	}
	created, err := s.repo.Create(ctx, w)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.Create: %w", err)
	}
	created.Secret = "" // never returned to client
	return created, nil
}

func (s *webhookAdminService) Update(ctx context.Context, id, projectID, developerID uuid.UUID, url, newSecret, description string, events []string, enabled bool) (*model.AuthWebhook, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	// Fetch current record to preserve existing secret if not changed.
	current, err := s.repo.Get(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.Update fetch: %w", err)
	}

	encSecret := current.Secret // preserve existing encrypted secret by default
	if newSecret != "" {
		encSecret, err = crypto.Encrypt(s.encKey, newSecret)
		if err != nil {
			return nil, fmt.Errorf("webhookAdminService.Update encrypt: %w", err)
		}
	}

	current.URL         = url
	current.Secret      = encSecret
	current.Description = description
	current.Events      = events
	current.Enabled     = enabled

	updated, err := s.repo.Update(ctx, current)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.Update: %w", err)
	}
	updated.Secret = "" // never returned to client
	return updated, nil
}

func (s *webhookAdminService) Delete(ctx context.Context, id, projectID, developerID uuid.UUID) error {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id, projectID); err != nil {
		return fmt.Errorf("webhookAdminService.Delete: %w", err)
	}
	return nil
}

func (s *webhookAdminService) ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]*model.WebhookDelivery, error) {
	result, err := s.repo.ListDeliveries(ctx, webhookID, limit)
	if err != nil {
		return nil, fmt.Errorf("webhookAdminService.ListDeliveries: %w", err)
	}
	return result, nil
}
