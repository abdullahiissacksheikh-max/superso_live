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
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extHandler "superso.io/core/internal/modules/extauth/handler"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// RegisterExtAuthRoutes mounts all /v1/* routes on the given Fiber app.
// apiKeyRepo is used by the API key middleware; masterSecret is used by the JWT middleware.
func RegisterExtAuthRoutes(app *fiber.App, svcs *extSvc.ExtAuthServices, apiKeyRepo apiKeyRepo.APIKeyRepository, providerRepo authRepo.ProviderRepository, masterSecret string, oauth ...*extHandler.OAuthHandler) {
	// ── Handlers ──────────────────────────────────────────────────────────────
	emailH := extHandler.NewEmailHandler(svcs.Email)
	phoneH := extHandler.NewPhoneHandler(svcs.Phone)
	commonH := extHandler.NewCommonHandler(svcs.Session, svcs.User)
	userH := extHandler.NewUserHandler(svcs.User, svcs.Session)
	// Without configured dependencies the OAuth handler fails closed (503).
	oauthH := extHandler.NewOAuthHandler(extHandler.OAuthDeps{Providers: providerRepo, Sessions: svcs.Session, MasterSecret: masterSecret})
	if len(oauth) > 0 && oauth[0] != nil {
		oauthH = oauth[0]
	}
	deviceH := extHandler.NewDeviceHandler(svcs.DeviceRepo, svcs.Tracking)

	// ── Middleware factories ───────────────────────────────────────────────────
	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "write") }
	deleteKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(apiKeyRepo, "delete") }
	// userJWT must run after an API key middleware (which sets project_id in locals).
	userJWT := extMiddleware.UserAuthMiddleware(masterSecret)
	// deviceActivity updates device last_seen after authenticated requests (best-effort).
	deviceActivity := extMiddleware.DeviceActivityMiddleware(svcs.Tracking)
	emailPolicy := func(op extMiddleware.ProviderOperation) fiber.Handler {
		return extMiddleware.ProviderPolicy(providerRepo, authModel.ProviderEmail, op)
	}
	phonePolicy := func(op extMiddleware.ProviderOperation) fiber.Handler {
		return extMiddleware.ProviderPolicy(providerRepo, authModel.ProviderPhone, op)
	}
	googlePolicy := extMiddleware.ProviderPolicy(providerRepo, authModel.ProviderGoogle, extMiddleware.ProviderLogin)
	facebookPolicy := extMiddleware.ProviderPolicy(providerRepo, authModel.ProviderFacebook, extMiddleware.ProviderLogin)

	// ── /v1/auth ──────────────────────────────────────────────────────────────
	auth := app.Group("/v1/auth")

	// Global shortcuts (delegate to email service)
	auth.Post("/register", writeKey(), emailPolicy(extMiddleware.ProviderRegister), emailH.Register)
	auth.Post("/login", writeKey(), emailPolicy(extMiddleware.ProviderLogin), emailH.Login)
	auth.Post("/logout", writeKey(), commonH.Logout)
	auth.Post("/refresh", readKey(), commonH.Refresh)
	// These three require a valid user JWT in addition to the API key.
	// DeviceActivityMiddleware runs after the handler to bump last_seen in the background.
	auth.Get("/me", readKey(), userJWT, deviceActivity, commonH.Me)
	auth.Patch("/profile", writeKey(), userJWT, deviceActivity, commonH.UpdateProfile)
	auth.Delete("/account", deleteKey(), userJWT, deviceActivity, commonH.DeleteAccount)

	// Email sub-routes
	email := auth.Group("/email")
	email.Post("/register", writeKey(), emailPolicy(extMiddleware.ProviderRegister), emailH.Register)
	email.Post("/login", writeKey(), emailPolicy(extMiddleware.ProviderLogin), emailH.Login)
	email.Post("/send-verification", writeKey(), emailPolicy(extMiddleware.ProviderOTP), emailH.SendVerification)
	email.Post("/verify", writeKey(), emailPolicy(extMiddleware.ProviderOTP), emailH.VerifyEmail)
	email.Post("/change", writeKey(), userJWT, emailPolicy(extMiddleware.ProviderOTP), deviceActivity, emailH.SendEmailChange)
	email.Post("/confirm-change", writeKey(), userJWT, emailPolicy(extMiddleware.ProviderOTP), deviceActivity, emailH.ConfirmEmailChange)
	email.Post("/forgot-password", writeKey(), emailPolicy(extMiddleware.ProviderRecovery), emailH.ForgotPassword)
	email.Post("/reset-password", writeKey(), emailPolicy(extMiddleware.ProviderRecovery), emailH.ResetPassword)
	email.Post("/send-otp", writeKey(), emailPolicy(extMiddleware.ProviderOTP), emailH.SendEmailOTP)
	email.Post("/verify-otp", writeKey(), emailPolicy(extMiddleware.ProviderOTP), emailH.VerifyEmailOTP)

	// Phone sub-routes
	phone := auth.Group("/phone")
	phone.Post("/send-otp", writeKey(), phonePolicy(extMiddleware.ProviderOTP), phoneH.SendOTP)
	phone.Post("/verify-otp", writeKey(), phonePolicy(extMiddleware.ProviderOTP), phoneH.VerifyOTP)
	phone.Post("/login", writeKey(), phonePolicy(extMiddleware.ProviderLogin), phoneH.Login)
	phone.Post("/change", writeKey(), userJWT, phonePolicy(extMiddleware.ProviderOTP), deviceActivity, phoneH.ChangePhone)
	phone.Post("/confirm-change", writeKey(), userJWT, phonePolicy(extMiddleware.ProviderOTP), deviceActivity, phoneH.ConfirmPhoneChange)

	// OAuth handoff (ADR-0003). start/complete need the project key; the two
	// browser navigations cannot send one. A request that does carry a key is
	// still held to the key and provider policy.
	for name, policy := range map[string]fiber.Handler{"google": googlePolicy, "facebook": facebookPolicy} {
		auth.Post("/"+name+"/start", writeKey(), policy, oauthH.Start(name))
		auth.Post("/"+name+"/complete", writeKey(), policy, oauthH.Complete(name))
		for path, handler := range map[string]fiber.Handler{"/" + name: oauthH.Redirect(name), "/" + name + "/callback": oauthH.Callback(name)} {
			public := handler
			auth.Get(path, func(c *fiber.Ctx) error {
				if c.Get("X-API-Key") == "" {
					return public(c)
				}
				return c.Next()
			}, readKey(), policy, handler)
		}
	}

	// Device management (end-user facing)
	auth.Get("/devices", readKey(), userJWT, deviceH.ListDevices)
	auth.Post("/devices/:id/trust", writeKey(), userJWT, deviceH.TrustDevice)
	auth.Delete("/devices/:id/trust", deleteKey(), userJWT, deviceH.UntrustDevice)

	// ── /v1/users ─────────────────────────────────────────────────────────────
	users := app.Group("/v1/users")
	privilegedUsers := extMiddleware.PrivilegedUserKey()

	users.Get("/", readKey(), privilegedUsers, userH.List)
	users.Post("/disable", writeKey(), privilegedUsers, userH.Disable)
	users.Post("/enable", writeKey(), privilegedUsers, userH.Enable)
	users.Get("/:id", readKey(), privilegedUsers, userH.GetByID)
	users.Patch("/:id", writeKey(), privilegedUsers, userH.Update)
	users.Delete("/:id", deleteKey(), privilegedUsers, userH.Delete)
}
