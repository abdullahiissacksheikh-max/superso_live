// Package service provides the complete Authentication module business logic.
//
// Architecture:
//
//	AuthServices (umbrella)
//	  ├── IntegrationService — Third-party credentials (Resend, Africa's Talking, Google, Facebook)
//	  ├── ProviderService    — Auth provider behavior config (references integrations for credentials)
//	  ├── UserService        — End-user management (list, create, disable, reset password, delete)
//	  ├── TemplateService    — Email/SMS template management
//	  ├── SettingsService    — Per-project JWT/password/rate-limit settings
//	  └── UsageService       — Aggregated usage metrics
//
// Integration credentials (API keys, OAuth secrets) are AES-256-GCM encrypted before storage
// using a key derived from the application's JWT_SECRET. They are NEVER returned in API responses.
package service

import (
	"superso.io/core/internal/modules/auth/credit"
	"superso.io/core/internal/database"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	projectRepo "superso.io/core/internal/modules/project/repository"
	"superso.io/core/pkg/crypto"
)

// AuthServices is a container for all authentication sub-services.
// Wire this in main.go and pass sub-services to each handler.
type AuthServices struct {
	Integration         IntegrationService
	Provider            ProviderService
	User                UserService
	Identity            IdentityService
	Template            TemplateService
	Settings            SettingsService
	SecurityPolicy      SecurityPolicyService
	OTPPolicy           OTPPolicyService
	NotificationPolicy  NotificationPolicyService
	WebhookAdmin        WebhookAdminService
	Webhook             WebhookService
	Usage               UsageService
	MessageLog          MessageLogService
	UserTracking        UserTrackingService
}

// NewAuthServices constructs all auth services with shared dependencies.
//
//   - db:          shared database connection
//   - pRepo:       project repository — used for project ownership validation
//   - sessionRepo: extauth session repository — used by UserTrackingService to list/revoke sessions
//   - jwtSecret:   application JWT secret — used to derive the AES-256 encryption key
func NewAuthServices(
	db *database.DB,
	pRepo projectRepo.ProjectRepository,
	sessionRepo extRepo.SessionRepository,
	jwtSecret string,
) *AuthServices {
	encKey := crypto.DeriveKey(jwtSecret)
	checker := newProjectOwnershipChecker(pRepo)

	integrationRepo       := authRepo.NewIntegrationRepository(db)
	providerRepo          := authRepo.NewProviderRepository(db)
	userRepo              := authRepo.NewUserRepository(db)
	identitySvc           := NewIdentityService(authRepo.NewIdentityFieldRepository(db), checker)
	templateRepo          := authRepo.NewTemplateRepository(db)
	settingsRepo          := authRepo.NewSettingsRepository(db)
	securityPolicyRepo    := authRepo.NewSecurityPolicyRepository(db)
	otpPolicyRepo         := authRepo.NewOTPPolicyRepository(db)
	notifPolicyRepo       := authRepo.NewNotificationPolicyRepository(db)
	webhookRepo           := authRepo.NewWebhookRepository(db)
	messageLogRepo        := authRepo.NewMessageLogRepository(db)
	deviceRepo            := authRepo.NewDeviceRepository(db)
	activityRepo          := authRepo.NewActivityRepository(db)
	overrideRepo          := authRepo.NewUserOverrideRepository(db)

	return &AuthServices{
		Integration:        NewIntegrationService(integrationRepo, checker, encKey),
		Provider:           NewProviderService(providerRepo, checker),
		User:               NewUserService(userRepo, checker, identitySvc, sessionRepo),
		Identity:           identitySvc,
		Template:           NewTemplateService(templateRepo, checker, integrationRepo),
		Settings:           NewSettingsService(settingsRepo, checker),
		SecurityPolicy:     NewSecurityPolicyService(securityPolicyRepo, checker),
		OTPPolicy:          NewOTPPolicyService(otpPolicyRepo, checker),
		NotificationPolicy: NewNotificationPolicyService(notifPolicyRepo, checker),
		WebhookAdmin:       NewWebhookAdminService(webhookRepo, checker, encKey),
		Webhook:            NewWebhookService(webhookRepo, jwtSecret),
		Usage:              NewUsageService(db, checker),
		MessageLog:         NewMessageLogService(messageLogRepo, integrationRepo, checker, encKey, credit.NewGate(db)),
		UserTracking:       NewUserTrackingService(sessionRepo, deviceRepo, activityRepo, overrideRepo, checker),
	}
}
