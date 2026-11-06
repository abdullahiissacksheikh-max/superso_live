package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/auth/handler"
	"superso.io/core/internal/modules/auth/service"
)

// RegisterAuthRoutes mounts all authentication module routes under:
//
//	/api/v1/projects/:projectId/auth/
//
// All routes are JWT-protected using the developer's platform JWT.
func RegisterAuthRoutes(router fiber.Router, svcs *service.AuthServices, jwtSecret string) {
	integrationH := handler.NewIntegrationHandler(svcs.Integration)
	providerH    := handler.NewProviderHandler(svcs.Provider)
	userH        := handler.NewUserHandler(svcs.User, svcs.UserTracking)
	templateH    := handler.NewTemplateHandler(svcs.Template)
	settingsH    := handler.NewSettingsHandler(svcs.Settings)
	securityPolH := handler.NewSecurityPolicyHandler(svcs.SecurityPolicy)
	otpPolH      := handler.NewOTPPolicyHandler(svcs.OTPPolicy)
	notifPolH    := handler.NewNotificationPolicyHandler(svcs.NotificationPolicy)
	webhookH     := handler.NewWebhookHandler(svcs.WebhookAdmin)
	usageH       := handler.NewUsageHandler(svcs.Usage)
	messageLogH  := handler.NewMessageLogHandler(svcs.MessageLog)

	auth := router.Group("/projects/:projectId/auth")
	auth.Use(middleware.JWTProtected(jwtSecret))

	// ── Integrations ──────────────────────────────────────────────────────────
	integrations := auth.Group("/integrations")
	integrations.Get("/", integrationH.ListIntegrations)
	integrations.Get("/:provider", integrationH.GetIntegration)
	integrations.Put("/resend", integrationH.UpsertResend)
	integrations.Put("/africastalking", integrationH.UpsertAfricasTalking)
	integrations.Put("/hormuud", integrationH.UpsertHormuud)
	integrations.Put("/google", integrationH.UpsertGoogleIntegration)
	integrations.Put("/facebook", integrationH.UpsertFacebookIntegration)
	integrations.Delete("/:id", integrationH.DeleteIntegration)

	// ── Providers ─────────────────────────────────────────────────────────────
	providers := auth.Group("/providers")
	providers.Get("/", providerH.ListProviders)
	providers.Get("/:provider", providerH.GetProvider)
	providers.Put("/email", providerH.UpsertEmailProvider)
	providers.Put("/google", providerH.UpsertGoogleProvider)
	providers.Put("/facebook", providerH.UpsertFacebookProvider)
	providers.Put("/phone", providerH.UpsertPhoneProvider)

	// ── Users ─────────────────────────────────────────────────────────────────
	users := auth.Group("/users")
	users.Get("/", userH.ListUsers)
	users.Post("/", userH.CreateUser)
	users.Get("/:userId", userH.GetUser)
	users.Post("/:userId/disable", userH.DisableUser)
	users.Post("/:userId/enable", userH.EnableUser)
	users.Post("/:userId/reset-password", userH.ResetPassword)
	users.Delete("/:userId", userH.DeleteUser)
	// Tracking sub-routes
	users.Get("/:userId/sessions", userH.GetUserSessions)
	users.Delete("/:userId/sessions/:sessionId", userH.RevokeUserSession)
	users.Get("/:userId/devices", userH.GetUserDevices)
	users.Post("/:userId/devices/:deviceId/trust", userH.TrustUserDevice)
	users.Delete("/:userId/devices/:deviceId/trust", userH.UntrustUserDevice)
	users.Get("/:userId/activity", userH.GetUserActivity)
	// Per-user security override
	users.Get("/:userId/security", userH.GetUserSecurityOverride)
	users.Put("/:userId/security", userH.UpsertUserSecurityOverride)
	users.Delete("/:userId/security", userH.DeleteUserSecurityOverride)

	// ── Templates ─────────────────────────────────────────────────────────────
	templates := auth.Group("/templates")
	templates.Get("/", templateH.ListTemplates)
	templates.Get("/:type", templateH.GetTemplate)
	templates.Put("/:type", templateH.UpsertTemplate)

	// ── Message Logs ──────────────────────────────────────────────────────────
	auth.Get("/message-logs", messageLogH.ListLogs)

	// ── Usage ─────────────────────────────────────────────────────────────────
	auth.Get("/usage", usageH.GetUsage)

	// ── Settings ──────────────────────────────────────────────────────────────
	settings := auth.Group("/settings")
	settings.Get("/", settingsH.GetSettings)
	settings.Put("/", settingsH.UpdateSettings)
	// Security Policy
	settings.Get("/security", securityPolH.GetSecurityPolicy)
	settings.Put("/security", securityPolH.UpdateSecurityPolicy)
	// OTP Policy
	settings.Get("/otp", otpPolH.GetOTPPolicy)
	settings.Put("/otp", otpPolH.UpdateOTPPolicy)
	// Notification Policy Center
	settings.Get("/notifications", notifPolH.ListNotificationPolicies)
	settings.Get("/notifications/:event", notifPolH.GetNotificationPolicy)
	settings.Put("/notifications/:event", notifPolH.UpdateNotificationPolicy)

	// ── Webhooks ──────────────────────────────────────────────────────────────
	webhooks := auth.Group("/webhooks")
	webhooks.Get("/", webhookH.ListWebhooks)
	webhooks.Post("/", webhookH.CreateWebhook)
	webhooks.Get("/:webhookId", webhookH.GetWebhook)
	webhooks.Put("/:webhookId", webhookH.UpdateWebhook)
	webhooks.Delete("/:webhookId", webhookH.DeleteWebhook)
	webhooks.Get("/:webhookId/deliveries", webhookH.ListWebhookDeliveries)
}
