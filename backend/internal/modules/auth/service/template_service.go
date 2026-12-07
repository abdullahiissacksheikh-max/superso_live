package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// TemplateService manages authentication email/SMS templates.
type TemplateService interface {
	ListTemplates(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.TemplateResponse, error)
	GetTemplate(ctx context.Context, projectID, developerID uuid.UUID, templateType model.TemplateType) (*dto.TemplateResponse, error)
	UpsertTemplate(ctx context.Context, projectID, developerID uuid.UUID, templateType model.TemplateType, req *dto.UpsertTemplateRequest) (*dto.TemplateResponse, error)
}

type templateService struct {
	repo         authRepo.TemplateRepository
	projectRepo  projectOwnershipChecker
	integrations integrationFinder
}

// integrationFinder is the part of the integration repository the template
// service needs to validate a template's selected delivery integration.
type integrationFinder interface {
	FindByID(ctx context.Context, id uuid.UUID) (*model.AuthIntegration, error)
}

// NewTemplateService constructs a TemplateService.
func NewTemplateService(repo authRepo.TemplateRepository, projChecker projectOwnershipChecker, integrations integrationFinder) TemplateService {
	return &templateService{repo: repo, projectRepo: projChecker, integrations: integrations}
}

// defaultTemplateBody returns a sensible default body for each template type.
func defaultTemplateBody(t model.TemplateType) string {
	switch t {
	case model.TemplateEmailVerification:
		return "Hi {{name}},\n\nYour verification code is:\n\n{{otp}}\n\nThis code expires in {{expiry}}.\n\nIf you did not create this account, ignore this email.\n\n— Superso"
	case model.TemplatePasswordReset:
		return "Hi {{name}},\n\nYour password reset code is:\n\n{{otp}}\n\nThis code expires in {{expiry}}.\n\nIf you did not request a password reset, ignore this email.\n\n— Superso"
	case model.TemplateEmailChange:
		return "Hi {{name}},\n\nYour email address has been changed to {{new_email}}.\n\nIf you did not make this change, please contact support immediately.\n\nThanks,\nThe Team"
	case model.TemplateWelcome:
		return "Hi {{name}},\n\nWelcome! Your account has been created successfully.\n\nThanks,\nThe Team"
	case model.TemplateLoginAlert:
		return "Hi {{name}},\n\nA new sign-in was detected on your account from {{ip}} at {{time}}.\n\nIf this was not you, please reset your password immediately.\n\nThanks,\nThe Team"
	case model.TemplateOTPEmail:
		// {{expiry}} already renders a full phrase (e.g. "10 minutes") — see
		// emailService.otpExpiry — so no unit is appended here.
		return "Hi {{name}},\n\nYour one-time password is: {{otp}}\n\nThis code expires in {{expiry}}. Do not share it with anyone.\n\nThanks,\nThe Team"
	case model.TemplateOTPSMS:
		return "Your verification code is {{otp}}. Expires in {{expiry}}. Do not share."
	case model.TemplateForgotPasswordSMS:
		return "Superso: Use code {{otp}} to reset your password. This code expires in {{expiry}}. Do not share it."
	case model.TemplatePhoneChangeSMS:
		return "Superso: Use code {{otp}} to confirm your phone number change. Expires in {{expiry}}. If you did not request this, secure your account."
	case model.TemplateWelcomeSMS:
		return "Welcome to Superso, {{name}}! Your account is ready. We're glad to have you with us."
	case model.TemplateLoginAlertSMS:
		return "Superso security alert: A new sign-in was detected on your account. If this wasn't you, secure your account immediately."
	default:
		return ""
	}
}

// defaultSubject returns a default email subject for each template type.
func defaultSubject(t model.TemplateType) *string {
	if model.TemplateChannel(t) == "sms" {
		return nil
	}
	var s string
	switch t {
	case model.TemplateEmailVerification:
		s = "Verify your email"
	case model.TemplatePasswordReset:
		s = "Reset your password"
	case model.TemplateEmailChange:
		s = "Your email address has been changed"
	case model.TemplateWelcome:
		s = "Welcome!"
	case model.TemplateLoginAlert:
		s = "New sign-in detected"
	case model.TemplateOTPEmail:
		s = "Your verification code"
	default:
		s = string(t)
	}
	return &s
}

func (s *templateService) ListTemplates(ctx context.Context, projectID, developerID uuid.UUID) ([]dto.TemplateResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	stored, err := s.repo.FindAllByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("templateService.ListTemplates: %w", err)
	}

	storedMap := make(map[model.TemplateType]*model.AuthTemplate)
	for _, t := range stored {
		storedMap[t.Type] = t
	}

	// Return every template type, falling back to defaults for uncustomized ones.
	responses := make([]dto.TemplateResponse, 0, len(model.AllTemplateTypes()))
	for _, tt := range model.AllTemplateTypes() {
		if t, ok := storedMap[tt]; ok {
			responses = append(responses, dto.ToTemplateResponse(t))
		} else {
			// Return an ephemeral default — not persisted until the user saves it.
			sub := defaultSubject(tt)
			responses = append(responses, dto.TemplateResponse{
				ID:        uuid.Nil.String(),
				ProjectID: projectID.String(),
				Type:      tt,
				Label:     model.TemplateLabel(tt),
				Channel:   model.TemplateChannel(tt),
				Subject:   sub,
				Body:      defaultTemplateBody(tt),
				IsCustom:  false,
			})
		}
	}
	return responses, nil
}

func (s *templateService) GetTemplate(ctx context.Context, projectID, developerID uuid.UUID, templateType model.TemplateType) (*dto.TemplateResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	t, err := s.repo.FindByType(ctx, projectID, templateType)
	if err != nil {
		if err == authErrors.ErrTemplateNotFound {
			// Return ephemeral default.
			sub := defaultSubject(templateType)
			resp := dto.TemplateResponse{
				ID:        uuid.Nil.String(),
				ProjectID: projectID.String(),
				Type:      templateType,
				Label:     model.TemplateLabel(templateType),
				Channel:   model.TemplateChannel(templateType),
				Subject:   sub,
				Body:      defaultTemplateBody(templateType),
				IsCustom:  false,
			}
			return &resp, nil
		}
		return nil, fmt.Errorf("templateService.GetTemplate: %w", err)
	}

	resp := dto.ToTemplateResponse(t)
	return &resp, nil
}

func (s *templateService) UpsertTemplate(ctx context.Context, projectID, developerID uuid.UUID, templateType model.TemplateType, req *dto.UpsertTemplateRequest) (*dto.TemplateResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	tmpl := &model.AuthTemplate{
		ProjectID: projectID,
		Type:      templateType,
		Subject:   req.Subject,
		Body:      req.Body,
		IsCustom:  true,
		Enabled:   req.Enabled,
	}

	if req.IntegrationID != nil && *req.IntegrationID != "" {
		id, err := s.templateIntegration(ctx, projectID, templateType, *req.IntegrationID)
		if err != nil {
			return nil, err
		}
		tmpl.IntegrationID = &id
	}

	saved, err := s.repo.Upsert(ctx, tmpl)
	if err != nil {
		return nil, fmt.Errorf("templateService.UpsertTemplate: %w", err)
	}

	resp := dto.ToTemplateResponse(saved)
	return &resp, nil
}

// templateIntegration validates the integration a template is pinned to: it
// must belong to this project and deliver on the template's channel (any SMS
// provider for an SMS template, e.g. Hormuud or Africa's Talking). A disabled
// integration may stay selected; delivery through it is refused at send time
// without falling back to another provider.
func (s *templateService) templateIntegration(ctx context.Context, projectID uuid.UUID, templateType model.TemplateType, raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || s.integrations == nil {
		return uuid.Nil, authErrors.ErrTemplateIntegration
	}
	integ, err := s.integrations.FindByID(ctx, id)
	if errors.Is(err, authErrors.ErrIntegrationNotFound) || (err == nil && integ == nil) {
		return uuid.Nil, authErrors.ErrTemplateIntegration
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("templateService.templateIntegration: %w", err)
	}
	want := model.IntegrationTypeEmail
	if model.TemplateChannel(templateType) == "sms" {
		want = model.IntegrationTypeSMS
	}
	if integ.ProjectID != projectID || integ.Type != want {
		return uuid.Nil, authErrors.ErrTemplateIntegration
	}
	return id, nil
}
