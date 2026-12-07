// Package service contains all business logic for the external authentication API.
// Each sub-service is independently testable and injected via ExtAuthServices.
package service

import (
	authRepo "superso.io/core/internal/modules/auth/repository"
	authSvc "superso.io/core/internal/modules/auth/service"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	"superso.io/core/pkg/event"
	"superso.io/core/pkg/policy"
)

// ExtAuthServices is the dependency-injection container for the extauth module.
// It is constructed once in main.go and passed into the route setup.
type ExtAuthServices struct {
	Email      EmailService
	Phone      PhoneService
	Session    SessionService
	User       UserService
	Tracking   TrackingService
	Security   SecurityService
	DeviceRepo authRepo.DeviceRepository // exposed for end-user device handler
}

// NewExtAuthServices wires all extauth services together.
// webhookSvc is the WebhookService from the auth module; it dispatches signed
// HTTP events to registered endpoints on every auth lifecycle event.
func NewExtAuthServices(
	userRepo authRepo.UserRepository,
	templateRepo authRepo.TemplateRepository,
	settingsRepo authRepo.SettingsRepository,
	otpRepo extRepo.OTPRepository,
	sessionRepo extRepo.SessionRepository,
	msgLogSvc authSvc.MessageLogService,
	deviceRepo authRepo.DeviceRepository,
	activityRepo authRepo.ActivityRepository,
	masterSecret string,
	policyEngine policy.Engine,
	webhookSvc authSvc.WebhookService,
	integRepo authRepo.IntegrationRepository,
	providerRepo authRepo.ProviderRepository,
	identities ...authSvc.IdentityService,
) *ExtAuthServices {
	var identity authSvc.IdentityService
	if len(identities) != 0 {
		identity = identities[0]
	}
	eventEngine := event.NewEngine(templateRepo, integRepo, msgLogSvc)
	tracking := NewTrackingService(deviceRepo, activityRepo)
	security := NewSecurityService(deviceRepo)
	sessionSvc := NewSessionService(sessionRepo, settingsRepo, masterSecret, tracking, policyEngine)
	// Unlimited access tokens are accepted only while their session is live;
	// every end-user token validator (extauth, Database SDK, Realtime REST,
	// Media) consults this verifier through JWTService.ValidateAccessToken.
	SetUnlimitedSessionVerifier(NewUnlimitedSessionVerifier(sessionRepo))

	email := NewEmailService(userRepo, settingsRepo, otpRepo, sessionSvc, eventEngine, tracking, policyEngine, webhookSvc, identity)
	phone := NewPhoneService(userRepo, otpRepo, sessionSvc, eventEngine, tracking, policyEngine, webhookSvc, providerRepo, identity)
	if throttle, ok := sessionRepo.(extRepo.LoginThrottle); ok {
		email.(*emailService).throttle = throttle
		phone.(*phoneService).throttle = throttle
	}

	return &ExtAuthServices{
		Tracking:   tracking,
		Security:   security,
		Session:    sessionSvc,
		Email:      email,
		Phone:      phone,
		User:       NewUserService(userRepo, identity),
		DeviceRepo: deviceRepo,
	}
}
