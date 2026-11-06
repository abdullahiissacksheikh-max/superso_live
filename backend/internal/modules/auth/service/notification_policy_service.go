package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
)

// NotificationPolicyService manages project-level notification policies.
type NotificationPolicyService interface {
	// ListAll returns all notification policy rows for the project, filling in
	// defaults for event types not yet explicitly configured.
	ListAll(ctx context.Context, projectID, developerID uuid.UUID) ([]*model.NotificationPolicy, error)
	// GetByEvent returns the policy for a single event type.
	GetByEvent(ctx context.Context, projectID, developerID uuid.UUID, eventType string) (*model.NotificationPolicy, error)
	// Update creates or updates the policy for a single event type.
	Update(ctx context.Context, projectID, developerID uuid.UUID, p *model.NotificationPolicy) (*model.NotificationPolicy, error)
}

type notificationPolicyService struct {
	repo    repository.NotificationPolicyRepository
	checker projectOwnershipChecker
}

// NewNotificationPolicyService constructs a NotificationPolicyService.
func NewNotificationPolicyService(repo repository.NotificationPolicyRepository, checker projectOwnershipChecker) NotificationPolicyService {
	return &notificationPolicyService{repo: repo, checker: checker}
}

// ListAll returns all notification policies, merging in defaults for event
// types not yet stored in the database.
func (s *notificationPolicyService) ListAll(ctx context.Context, projectID, developerID uuid.UUID) ([]*model.NotificationPolicy, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	stored, err := s.repo.ListAll(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("notifPolicyService.ListAll: %w", err)
	}

	// Index stored rows by event_type.
	byEvent := make(map[string]*model.NotificationPolicy, len(stored))
	for _, p := range stored {
		byEvent[p.EventType] = p
	}

	// Return one row per canonical event, using defaults for any missing rows.
	defaults := model.DefaultNotificationPolicies(projectID)
	defaultByEvent := make(map[string]*model.NotificationPolicy, len(defaults))
	for _, d := range defaults {
		defaultByEvent[d.EventType] = d
	}

	result := make([]*model.NotificationPolicy, 0, len(model.AllNotificationEvents))
	for _, event := range model.AllNotificationEvents {
		if p, ok := byEvent[event]; ok {
			result = append(result, p)
		} else if d, ok := defaultByEvent[event]; ok {
			result = append(result, d)
		}
	}
	return result, nil
}

func (s *notificationPolicyService) GetByEvent(ctx context.Context, projectID, developerID uuid.UUID, eventType string) (*model.NotificationPolicy, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	p, err := s.repo.GetByEvent(ctx, projectID, eventType)
	if err != nil {
		// Return a default row for this event type if not found.
		defaults := model.DefaultNotificationPolicies(projectID)
		for _, d := range defaults {
			if d.EventType == eventType {
				return d, nil
			}
		}
		return nil, fmt.Errorf("notifPolicyService.GetByEvent: unknown event type %q", eventType)
	}
	return p, nil
}

func (s *notificationPolicyService) Update(ctx context.Context, projectID, developerID uuid.UUID, p *model.NotificationPolicy) (*model.NotificationPolicy, error) {
	if err := s.checker.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	p.ProjectID = projectID
	updated, err := s.repo.Upsert(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("notifPolicyService.Update: %w", err)
	}
	return updated, nil
}
