// Package routes registers all external authentication API routes under /v1/.
//
// Route layout:
//
//	POST /v1/auth/register                   (write)
//	POST /v1/auth/login                      (write)  — alias: delegates to email handler
//	POST /v1/auth/logout                     (write)
//	POST /v1/auth/refresh                    (read)
//	GET  /v1/auth/me                         (read,  requires access token)
//	PATCH /v1/auth/profile                   (write, requires access token)
//	DELETE /v1/auth/account                  (delete,requires access token)
//
//	POST /v1/auth/email/register             (write)
//	POST /v1/auth/email/login                (write)
//	POST /v1/auth/email/send-verification    (write)  — sends an OTP
//	POST /v1/auth/email/verify               (write)  — verifies the OTP
//	POST /v1/auth/email/change               (write, requires access token)
//	POST /v1/auth/email/confirm-change       (write, requires access token)
//	POST /v1/auth/email/forgot-password      (write)
//	POST /v1/auth/email/reset-password       (write)
//	POST /v1/auth/email/send-otp             (write)
//	POST /v1/auth/email/verify-otp           (write)
//
//	POST /v1/auth/phone/send-otp             (write)
//	POST /v1/auth/phone/verify-otp           (write)
//	POST /v1/auth/phone/login                (write)
//	POST /v1/auth/phone/change               (write, requires access token)
//	POST /v1/auth/phone/confirm-change       (write, requires access token)
//
//	GET  /v1/auth/google                     (read)
//	GET  /v1/auth/google/callback            (read)
//	GET  /v1/auth/facebook                   (read)
//	GET  /v1/auth/facebook/callback          (read)
//
//	GET    /v1/auth/devices                  (read,  requires access token)
//	POST   /v1/auth/devices/:id/trust        (write, requires access token)
//	DELETE /v1/auth/devices/:id/trust        (delete,requires access token)
//
//	GET    /v1/users                         (read)
//	GET    /v1/users/:id                     (read)
//	PATCH  /v1/users/:id                     (write)
//	DELETE /v1/users/:id                     (delete)
//	POST   /v1/users/disable                 (write)
//	POST   /v1/users/enable                  (write)
package routes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extHandler "superso.io/core/internal/modules/extauth/handler"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// RegisterExtAuthRoutes mounts all /v1/* routes on the given Fiber app.
// apiKeyRepo is used by the API key middleware; masterSecret is used by the JWT middleware.
func RegisterExtAuthRoutes(app *fiber.App, svcs *extSvc.ExtAuthServices, apiKeyRepo apiKeyRepo.APIKeyRepository, masterSecret string) {
	// ── Handlers ──────────────────────────────────────────────────────────────
	emailH := extHandler.NewEmailHandler(svcs.Email)
	phoneH := extHandler.NewPhoneHandler(svcs.Phone)
	commonH := extHandler.NewCommonHandler(svcs.Session, svcs.User)
	userH := extHandler.NewUserHandler(svcs.User, svcs.Session)
	oauthH := extHandler.NewOAuthHandler()
	deviceH := extHandler.NewDeviceHandler(svcs.DeviceRepo, svcs.Tracking)

	// ── Middleware factories ───────────────────────────────────────────────────
	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "write") }
	deleteKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "delete") }
	// userJWT must run after an API key middleware (which sets project_id in locals).
	userJWT := extMiddleware.UserAuthMiddleware(masterSecret)
	// deviceActivity updates device last_seen after authenticated requests (best-effort).
	deviceActivity := extMiddleware.DeviceActivityMiddleware(svcs.Tracking)

	// ── /v1/auth ──────────────────────────────────────────────────────────────
	auth := app.Group("/v1/auth")

	// Global shortcuts (delegate to email service)
	auth.Post("/register", writeKey(), emailH.Register)
	auth.Post("/login", writeKey(), emailH.Login)
	auth.Post("/logout", writeKey(), commonH.Logout)
	auth.Post("/refresh", readKey(), commonH.Refresh)
	// These three require a valid user JWT in addition to the API key.
	// DeviceActivityMiddleware runs after the handler to bump last_seen in the background.
	auth.Get("/me", readKey(), userJWT, deviceActivity, commonH.Me)
	auth.Patch("/profile", writeKey(), userJWT, deviceActivity, commonH.UpdateProfile)
	auth.Delete("/account", deleteKey(), userJWT, deviceActivity, commonH.DeleteAccount)

	// Email sub-routes
	email := auth.Group("/email")
	email.Post("/register", writeKey(), emailH.Register)
	email.Post("/login", writeKey(), emailH.Login)
	email.Post("/send-verification", writeKey(), emailH.SendVerification)
	email.Post("/verify", writeKey(), emailH.VerifyEmail)
	email.Post("/change", writeKey(), userJWT, deviceActivity, emailH.SendEmailChange)
	email.Post("/confirm-change", writeKey(), userJWT, deviceActivity, emailH.ConfirmEmailChange)
	email.Post("/forgot-password", writeKey(), emailH.ForgotPassword)
	email.Post("/reset-password", writeKey(), emailH.ResetPassword)
	email.Post("/send-otp", writeKey(), emailH.SendEmailOTP)
	email.Post("/verify-otp", writeKey(), emailH.VerifyEmailOTP)

	// Phone sub-routes
	phone := auth.Group("/phone")
	phone.Post("/send-otp", writeKey(), phoneH.SendOTP)
	phone.Post("/verify-otp", writeKey(), phoneH.VerifyOTP)
	phone.Post("/login", writeKey(), phoneH.Login)
	phone.Post("/change", writeKey(), userJWT, deviceActivity, phoneH.ChangePhone)
	phone.Post("/confirm-change", writeKey(), userJWT, deviceActivity, phoneH.ConfirmPhoneChange)

	// OAuth (stubs)
	auth.Get("/google", readKey(), oauthH.GoogleLogin)
	auth.Get("/google/callback", readKey(), oauthH.GoogleCallback)
	auth.Get("/facebook", readKey(), oauthH.FacebookLogin)
	auth.Get("/facebook/callback", readKey(), oauthH.FacebookCallback)

	// Device management (end-user facing)
	auth.Get("/devices", readKey(), userJWT, deviceH.ListDevices)
	auth.Post("/devices/:id/trust", writeKey(), userJWT, deviceH.TrustDevice)
	auth.Delete("/devices/:id/trust", deleteKey(), userJWT, deviceH.UntrustDevice)

	// ── /v1/users ─────────────────────────────────────────────────────────────
	users := app.Group("/v1/users")

	users.Get("/", readKey(), userH.List)
	users.Post("/disable", writeKey(), userH.Disable)
	users.Post("/enable", writeKey(), userH.Enable)
	users.Get("/:id", readKey(), userH.GetByID)
	users.Patch("/:id", writeKey(), userH.Update)
	users.Delete("/:id", deleteKey(), userH.Delete)
}
