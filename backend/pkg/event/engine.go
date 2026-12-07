package event

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authSvc "superso.io/core/internal/modules/auth/service"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	"superso.io/core/pkg/messaging"
	tmpl "superso.io/core/pkg/template"
)

// Engine dispatches auth-triggered notifications through the template and
// messaging infrastructure. All methods are safe to call concurrently.
type Engine interface {
	// DispatchWelcome sends welcome email and/or SMS based on SendOptions.
	DispatchWelcome(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result
	// DispatchVerification sends verification email and/or SMS based on SendOptions.
	DispatchVerification(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result
	// DispatchLoginAlert sends a login alert email and/or SMS based on SendOptions.
	DispatchLoginAlert(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result
	// DispatchPasswordReset sends a password reset email and/or SMS based on SendOptions.
	DispatchPasswordReset(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result
	// DispatchOTP sends an OTP code via the specified channel. OTP delivery is
	// mandatory — this returns an error if the template is missing, disabled, or delivery fails.
	DispatchOTP(ctx context.Context, projectID uuid.UUID, channel string, templateType authModel.TemplateType, data TemplateData) error
}

type engine struct {
	templateRepo authRepo.TemplateRepository
	integRepo    authRepo.IntegrationRepository
	msgLog       authSvc.MessageLogService
}

// NewEngine constructs a synchronous event engine.
//
// integRepo is used to resolve a template's delivery integration. A template
// may pin a specific integration (t.IntegrationID) or leave it unset — the
// dashboard's Templates page calls this "— Use provider default —". Either
// way, resolveIntegration (below) is the single place that turns a template
// into a concrete, usable integration; every send path funnels through it.
func NewEngine(templateRepo authRepo.TemplateRepository, integRepo authRepo.IntegrationRepository, msgLog authSvc.MessageLogService) Engine {
	return &engine{
		templateRepo: templateRepo,
		integRepo:    integRepo,
		msgLog:       msgLog,
	}
}

// renderBody renders a template body by replacing all {{placeholder}} tokens
// with the corresponding values from data.
//
// The renderer uses pkg/template — NOT Go's text/template — because DB
// templates use mustache-style {{key}} syntax, not {{.Field}} Go syntax.
// Any placeholder whose key is missing from data.Vars() is replaced with an
// empty string; raw {{placeholder}} tokens never reach a delivery provider.
func renderBody(body string, data TemplateData) string {
	return tmpl.Render(body, data.Vars())
}

// renderSubject renders a template subject line using the same engine as renderBody.
func renderSubject(subject string, data TemplateData) string {
	return tmpl.RenderSubject(subject, data.Vars())
}

// tryGetTemplate fetches a template and returns nil if not found or not enabled.
//
// This previously also required tmplObj.IntegrationID != nil, which made
// "— Use provider default —" (the dashboard's own option for leaving a
// template's integration unset) silently disable that template's delivery
// forever, with no error anywhere — the exact mechanism behind Welcome,
// Login Alert, link-mode Verification, and Password Reset emails/SMS
// appearing to succeed (API returns 200) while nothing was ever sent.
// Integration resolution — including the "use project default" fallback —
// now happens in resolveIntegration, called from sendEmail/sendSMS/DispatchOTP.
func (e *engine) tryGetTemplate(ctx context.Context, projectID uuid.UUID, tt authModel.TemplateType) *authModel.AuthTemplate {
	tmplObj, err := e.templateRepo.FindByType(ctx, projectID, tt)
	if err != nil {
		slog.Info("event: template not found", "project", projectID, "type", tt)
		return nil
	}
	if !tmplObj.Enabled {
		slog.Info("event: template disabled", "project", projectID, "type", tt)
		return nil
	}
	slog.Info("event: template found", "project", projectID, "type", tt)
	return tmplObj
}

// resolveIntegration determines which integration actually delivers a given
// template's messages (Project → Storage-Settings-style Default Provider →
// Integration Registry, mirrored from the storage module's provider
// resolution):
//
//  1. If the template has its own IntegrationID, use it — but only if that
//     integration still exists, is enabled and belongs to this project/channel.
//     A missing or disabled pinned integration refuses delivery.
//  2. Only when unset, use the project's
//     currently enabled integration for the template's channel (email/sms).
//  3. If neither resolves, the channel is genuinely not configured for this
//     project — return ErrIntegrationNotFound so callers can surface a real
//     "no active integration" error instead of silently doing nothing or
//     panicking on a nil dereference.
//
// Every call reads Postgres fresh — nothing here is cached — so linking or
// unlinking an integration in the dashboard takes effect on the very next
// send, no server restart required.
func (e *engine) resolveIntegration(ctx context.Context, projectID uuid.UUID, t *authModel.AuthTemplate) (*authModel.AuthIntegration, error) {
	channel := authModel.TemplateChannel(t.Type)
	integType := authModel.IntegrationTypeEmail
	if channel == "sms" {
		integType = authModel.IntegrationTypeSMS
	}

	if t.IntegrationID != nil {
		integ, err := e.integRepo.FindByID(ctx, *t.IntegrationID)
		if err == nil && integ != nil && integ.Enabled && integ.ProjectID == projectID && integ.Type == integType {
			slog.Info("event: integration found", "project", projectID, "type", t.Type, "provider", integ.Provider, "source", "template")
			return integ, nil
		}
		// A pinned provider is an explicit routing choice. Never turn its
		// failure or disablement into a send through another paid provider.
		return nil, authErrors.ErrIntegrationNotFound
	}

	integ, err := e.integRepo.FindEnabledByType(ctx, projectID, integType)
	if err != nil {
		slog.Warn("event: no enabled integration configured for channel", "project", projectID, "channel", channel, "error", err)
		return nil, err
	}
	if integ == nil || !integ.Enabled || integ.ProjectID != projectID || integ.Type != integType {
		return nil, authErrors.ErrIntegrationNotFound
	}
	slog.Info("event: integration found", "project", projectID, "type", t.Type, "provider", integ.Provider, "source", "project_default")
	return integ, nil
}

// sendEmail renders and sends an email via the template's resolved integration.
// Returns true on success; errors are logged but swallowed (best-effort for non-OTP flows).
func (e *engine) sendEmail(ctx context.Context, projectID uuid.UUID, t *authModel.AuthTemplate, data TemplateData, fallbackSubject string) bool {
	integ, err := e.resolveIntegration(ctx, projectID, t)
	if err != nil {
		slog.Error("event: email not sent — no usable integration", "project", projectID, "type", t.Type, "error", err)
		return false
	}
	slog.Info("event: provider initialized", "project", projectID, "provider", integ.Provider)

	body := renderBody(t.Body, data)

	subject := fallbackSubject
	if t.Subject != nil && *t.Subject != "" {
		subject = renderSubject(*t.Subject, data)
	}

	tt := string(t.Type)
	msg := messaging.EmailMessage{
		To:      data.Email,
		Subject: subject,
		HTML:    body,
		Text:    body,
	}
	_, err = e.msgLog.SendEmail(ctx, projectID, integ.ID, msg, &tt)
	if err != nil {
		slog.Error("event: email send failed", "project", projectID, "type", t.Type, "provider", integ.Provider, "error", err)
		return false
	}
	return true
}

// sendSMS renders and sends an SMS via the template's resolved integration.
// Returns true on success; errors are logged but swallowed (best-effort for non-OTP flows).
func (e *engine) sendSMS(ctx context.Context, projectID uuid.UUID, t *authModel.AuthTemplate, data TemplateData) bool {
	integ, err := e.resolveIntegration(ctx, projectID, t)
	if err != nil {
		slog.Error("event: SMS not sent — no usable integration", "project", projectID, "type", t.Type, "error", err)
		return false
	}
	slog.Info("event: provider initialized", "project", projectID, "provider", integ.Provider)

	body := renderBody(t.Body, data)
	tt := string(t.Type)
	msg := messaging.SMSMessage{
		To:   data.Phone,
		Body: body,
	}
	_, err = e.msgLog.SendSMS(ctx, projectID, integ.ID, msg, &tt)
	if err != nil {
		slog.Error("event: SMS send failed", "project", projectID, "type", t.Type, "provider", integ.Provider, "error", err)
		return false
	}
	return true
}

// ── Dispatch methods ──────────────────────────────────────────────────────────

func (e *engine) DispatchWelcome(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result {
	var r Result

	if opts.SendWelcomeEmail && data.Email != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateWelcome); t != nil {
			r.WelcomeEmailSent = e.sendEmail(ctx, projectID, t, data, "Welcome to "+data.ProjectName)
		}
	}

	if opts.SendWelcomeSMS && data.Phone != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateWelcomeSMS); t != nil {
			r.WelcomeSmsSent = e.sendSMS(ctx, projectID, t, data)
		}
	}

	return r
}

func (e *engine) DispatchVerification(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result {
	var r Result

	if opts.SendVerificationEmail && data.Email != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateEmailVerification); t != nil {
			r.VerificationEmailSent = e.sendEmail(ctx, projectID, t, data, "Verify your email address")
		}
	}

	if opts.SendVerificationSMS && data.Phone != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateOTPSMS); t != nil {
			r.VerificationSmsSent = e.sendSMS(ctx, projectID, t, data)
		}
	}

	return r
}

func (e *engine) DispatchLoginAlert(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result {
	var r Result

	if opts.SendLoginAlertEmail && data.Email != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateLoginAlert); t != nil {
			r.LoginAlertEmailSent = e.sendEmail(ctx, projectID, t, data, "New sign-in to your account")
		}
	}

	if opts.SendLoginAlertSMS && data.Phone != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateLoginAlertSMS); t != nil {
			r.LoginAlertSmsSent = e.sendSMS(ctx, projectID, t, data)
		}
	}

	return r
}

func (e *engine) DispatchPasswordReset(ctx context.Context, projectID uuid.UUID, opts SendOptions, data TemplateData) Result {
	var r Result

	if opts.SendPasswordResetEmail && data.Email != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplatePasswordReset); t != nil {
			r.PasswordResetEmailSent = e.sendEmail(ctx, projectID, t, data, "Reset your password")
		}
	}

	if opts.SendPasswordResetSMS && data.Phone != "" {
		if t := e.tryGetTemplate(ctx, projectID, authModel.TemplateForgotPasswordSMS); t != nil {
			r.PasswordResetSmsSent = e.sendSMS(ctx, projectID, t, data)
		}
	}

	return r
}

// DispatchOTP sends an OTP code via the specified channel. Unlike the
// best-effort Dispatch* methods above, OTP delivery is mandatory — every
// failure mode here returns one of the structured extauth/errors.AuthError
// sentinels (ErrTemplateNotConfigured, ErrIntegrationNotConfigured,
// ErrDeliveryFailed) instead of an ad-hoc fmt.Errorf string. This matters
// because handler.domainError can only map errors it recognizes to a
// meaningful HTTP status; a plain fmt.Errorf fell through to a bare
// "an internal error occurred" 500 for every one of these cases (missing
// template, disabled template, no integration, unresolved placeholder,
// wrong channel, or a real provider failure) — which is exactly the 500
// reported for POST /v1/auth/phone/change.
func (e *engine) DispatchOTP(ctx context.Context, projectID uuid.UUID, channel string, templateType authModel.TemplateType, data TemplateData) error {
	slog.Info("event: OTP dispatch requested", "project", projectID, "channel", channel, "template_type", templateType)

	t, err := e.templateRepo.FindByType(ctx, projectID, templateType)
	if err != nil {
		slog.Error("event: OTP template not found", "project", projectID, "template_type", templateType, "error", err)
		return fmt.Errorf("event.DispatchOTP: %w: template %q not found for project", extErrors.ErrTemplateNotConfigured, templateType)
	}
	if !t.Enabled {
		slog.Error("event: OTP template disabled", "project", projectID, "template_type", templateType)
		return fmt.Errorf("event.DispatchOTP: %w: template %q is disabled for this project", extErrors.ErrTemplateNotConfigured, templateType)
	}
	slog.Info("event: template found", "project", projectID, "template_type", templateType)

	integ, err := e.resolveIntegration(ctx, projectID, t)
	if err != nil {
		slog.Error("event: OTP integration not configured", "project", projectID, "template_type", templateType, "channel", channel, "error", err)
		return fmt.Errorf("event.DispatchOTP: %w: no active %s integration for this project", extErrors.ErrIntegrationNotConfigured, channel)
	}
	slog.Info("event: integration found", "project", projectID, "template_type", templateType, "provider", integ.Provider, "integration", integ.ID)
	slog.Info("event: provider initialized", "project", projectID, "provider", integ.Provider)

	// Render the body — all {{placeholder}} tokens are substituted before delivery.
	// OTP delivery is mandatory, so we check for unresolved placeholders and
	// return an error rather than sending a broken message to the end user.
	vars := data.Vars()
	if tmpl.HasUnresolved(t.Body, vars) {
		missing := tmpl.UnresolvedList(t.Body, vars)
		slog.Error("event: OTP template has unresolved placeholders", "project", projectID, "template_type", templateType, "missing", missing)
		return fmt.Errorf("event.DispatchOTP: %w: template %q has unresolved placeholders: %v", extErrors.ErrTemplateNotConfigured, templateType, missing)
	}
	body := tmpl.Render(t.Body, vars)
	tt := string(templateType)

	switch channel {
	case "sms":
		if data.Phone == "" {
			return fmt.Errorf("event.DispatchOTP: %w: phone number is required for SMS OTP", extErrors.ErrDeliveryFailed)
		}
		msg := messaging.SMSMessage{To: data.Phone, Body: body}
		slog.Info("event: SMS queued", "project", projectID, "template_type", templateType, "provider", integ.Provider)
		_, err = e.msgLog.SendSMS(ctx, projectID, integ.ID, msg, &tt)

	case "email":
		if data.Email == "" {
			return fmt.Errorf("event.DispatchOTP: %w: email address is required for email OTP", extErrors.ErrDeliveryFailed)
		}
		subject := "Your verification code"
		if t.Subject != nil && *t.Subject != "" {
			subject = renderSubject(*t.Subject, data)
		}
		msg := messaging.EmailMessage{To: data.Email, Subject: subject, HTML: body, Text: body}
		slog.Info("event: email queued", "project", projectID, "template_type", templateType, "provider", integ.Provider)
		_, err = e.msgLog.SendEmail(ctx, projectID, integ.ID, msg, &tt)

	default:
		return fmt.Errorf("event.DispatchOTP: %w: unsupported channel %q", extErrors.ErrDeliveryFailed, channel)
	}

	if err != nil {
		slog.Error("event: OTP send failed", "project", projectID, "template_type", templateType, "channel", channel, "provider", integ.Provider, "integration", integ.ID, "error", err)
		return fmt.Errorf("event.DispatchOTP: %w: %v", extErrors.ErrDeliveryFailed, err)
	}
	slog.Info("event: OTP sent — database updated", "project", projectID, "template_type", templateType, "channel", channel, "provider", integ.Provider)
	return nil
}
