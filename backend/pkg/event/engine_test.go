package event

import (
	"context"
	"errors"
	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
	"testing"
)

type routingRepository struct {
	repository.IntegrationRepository
	pinned        *model.AuthIntegration
	fallback      *model.AuthIntegration
	fallbackCalls int
}

func (r *routingRepository) FindByID(context.Context, uuid.UUID) (*model.AuthIntegration, error) {
	return r.pinned, nil
}
func (r *routingRepository) FindEnabledByType(context.Context, uuid.UUID, model.IntegrationType) (*model.AuthIntegration, error) {
	r.fallbackCalls++
	return r.fallback, nil
}
func TestExplicitRoutingNeverFallsBackOrCrossesProjects(t *testing.T) {
	project, id := uuid.New(), uuid.New()
	for _, c := range []struct {
		name   string
		pinned *model.AuthIntegration
	}{
		{"missing", nil},
		{"disabled", &model.AuthIntegration{ProjectID: project, Type: model.IntegrationTypeSMS}},
		{"foreign", &model.AuthIntegration{ProjectID: uuid.New(), Type: model.IntegrationTypeSMS, Enabled: true}},
		{"wrong channel", &model.AuthIntegration{ProjectID: project, Type: model.IntegrationTypeEmail, Enabled: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &routingRepository{pinned: c.pinned, fallback: &model.AuthIntegration{ProjectID: project, Type: model.IntegrationTypeSMS, Enabled: true}}
			e := engine{integRepo: r}
			if _, err := e.resolveIntegration(context.Background(), project, &model.AuthTemplate{Type: model.TemplateOTPSMS, IntegrationID: &id}); !errors.Is(err, authErrors.ErrIntegrationNotFound) {
				t.Fatalf("invalid pin allowed: %v", err)
			}
			if r.fallbackCalls != 0 {
				t.Fatal("explicit provider silently fell back")
			}
		})
	}
}
