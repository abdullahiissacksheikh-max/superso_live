package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

type fakeIntegrations map[uuid.UUID]*model.AuthIntegration

func (f fakeIntegrations) FindByID(_ context.Context, id uuid.UUID) (*model.AuthIntegration, error) {
	if i, ok := f[id]; ok {
		return i, nil
	}
	return nil, authErrors.ErrIntegrationNotFound
}

// PLAT-02: any SMS provider of the same project can deliver an SMS template;
// other projects' integrations, other channels and malformed IDs are refused,
// and a refused save never writes the template.
func TestTemplateIntegrationSelection(t *testing.T) {
	ctx := context.Background()
	project, other, owner := uuid.New(), uuid.New(), uuid.New()
	hormuud := &model.AuthIntegration{ID: uuid.New(), ProjectID: project, Type: model.IntegrationTypeSMS, Provider: model.IntegrationProviderHormuud, Enabled: true}
	at := &model.AuthIntegration{ID: uuid.New(), ProjectID: project, Type: model.IntegrationTypeSMS, Provider: model.IntegrationProviderAfricasTalking, Enabled: true}
	disabledAT := &model.AuthIntegration{ID: uuid.New(), ProjectID: project, Type: model.IntegrationTypeSMS, Provider: model.IntegrationProviderAfricasTalking}
	resend := &model.AuthIntegration{ID: uuid.New(), ProjectID: project, Type: model.IntegrationTypeEmail, Provider: model.IntegrationProviderResend, Enabled: true}
	foreign := &model.AuthIntegration{ID: uuid.New(), ProjectID: other, Type: model.IntegrationTypeSMS, Provider: model.IntegrationProviderHormuud, Enabled: true}
	finder := fakeIntegrations{hormuud.ID: hormuud, at.ID: at, disabledAT.ID: disabledAT, resend.ID: resend, foreign.ID: foreign}

	cases := []struct {
		name string
		tt   model.TemplateType
		id   string
		ok   bool
	}{
		{"otp sms with hormuud", model.TemplateOTPSMS, hormuud.ID.String(), true},
		{"otp sms with africa's talking", model.TemplateOTPSMS, at.ID.String(), true},
		{"forgot password sms with hormuud", model.TemplateForgotPasswordSMS, hormuud.ID.String(), true},
		{"phone change sms with hormuud", model.TemplatePhoneChangeSMS, hormuud.ID.String(), true},
		{"welcome sms with hormuud", model.TemplateWelcomeSMS, hormuud.ID.String(), true},
		{"login alert sms with hormuud", model.TemplateLoginAlertSMS, hormuud.ID.String(), true},
		{"disabled integration may stay selected", model.TemplateOTPSMS, disabledAT.ID.String(), true},
		{"email template with resend", model.TemplateOTPEmail, resend.ID.String(), true},
		{"sms template with email integration", model.TemplateOTPSMS, resend.ID.String(), false},
		{"email template with sms integration", model.TemplateOTPEmail, hormuud.ID.String(), false},
		{"another project's integration", model.TemplateOTPSMS, foreign.ID.String(), false},
		{"unknown integration", model.TemplateOTPSMS, uuid.NewString(), false},
		{"malformed id", model.TemplateOTPSMS, "not-a-uuid", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &memoryTemplateRepo{rows: map[model.TemplateType]*model.AuthTemplate{}}
			svc := NewTemplateService(repo, newProjectOwnershipChecker(templateOwnerRepo{}), finder)
			id := c.id
			got, err := svc.UpsertTemplate(ctx, project, owner, c.tt, &dto.UpsertTemplateRequest{Body: "Code {{otp}} expires in {{expiry}}", Enabled: false, IntegrationID: &id})
			if c.ok {
				if err != nil || got == nil || got.IntegrationID == nil || *got.IntegrationID != c.id {
					t.Fatalf("want saved with %s, got %+v err %v", c.id, got, err)
				}
				if repo.rows[c.tt].Enabled {
					t.Fatal("saving the selection must not enable the template")
				}
				return
			}
			if !errors.Is(err, authErrors.ErrTemplateIntegration) || repo.writes != 0 {
				t.Fatalf("want ErrTemplateIntegration and no write, got err %v writes %d", err, repo.writes)
			}
		})
	}

	t.Run("empty selection means provider default", func(t *testing.T) {
		repo := &memoryTemplateRepo{rows: map[model.TemplateType]*model.AuthTemplate{}}
		svc := NewTemplateService(repo, newProjectOwnershipChecker(templateOwnerRepo{}), finder)
		empty := ""
		if _, err := svc.UpsertTemplate(ctx, project, owner, model.TemplateOTPSMS, &dto.UpsertTemplateRequest{Body: "Code {{otp}}", Enabled: true, IntegrationID: &empty}); err != nil || repo.rows[model.TemplateOTPSMS].IntegrationID != nil {
			t.Fatalf("want default (nil) integration, err %v", err)
		}
	})
}
