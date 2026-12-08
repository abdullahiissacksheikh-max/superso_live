// Package stripesdkroutes registers all external SDK Stripe endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
//
// Route table (all at /v1/stripe/*):
//
//	POST   /payment-intents                 — create PaymentIntent, returns client_secret for Flutter
//	GET    /payment-intents/:piId           — get PaymentIntent by Stripe ID
//	POST   /payment-intents/:piId/capture   — capture a manually-authorized PaymentIntent
//	POST   /payment-intents/:piId/cancel    — cancel an uncaptured PaymentIntent
//
//	POST   /customers                       — create a Stripe Customer
//	GET    /customers/:customerId           — get Customer by Stripe customer ID
//
//	POST   /setup-intents                   — create SetupIntent, returns client_secret for Flutter
//
//	POST   /checkout-sessions               — create Checkout Session, returns hosted URL
//
//	POST   /refund                          — issue full or partial refund
package stripesdkroutes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	paymenthandler "superso.io/core/internal/modules/payment/handler"
	stripehandler "superso.io/core/internal/modules/stripe/handler"
	stripeservice "superso.io/core/internal/modules/stripe/service"
)

// RegisterStripeSDKRoutes mounts all external SDK Stripe routes.
func RegisterStripeSDKRoutes(
	app *fiber.App,
	svc *stripeservice.StripeService,
	akRepo apiKeyRepo.APIKeyRepository,
	masterSecret string,
) {
	h := stripehandler.NewSDKStripeHandler(svc)

	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "write") }

	// ARCH-07: optional end-user token (ownership); merchant-side mutations
	// need the payments:server scope.
	optUser := paymenthandler.OptionalPayer(masterSecret)
	server := paymenthandler.RequirePaymentServer()

	// Signed Stripe webhooks (public: Stripe cannot send an API key).
	app.Post("/v1/stripe/webhook/:projectId", h.Webhook)

	s := app.Group("/v1/stripe")

	// PaymentIntents
	s.Post("/payment-intents", writeKey(), optUser, h.CreatePaymentIntent)
	s.Get("/payment-intents/:piId", readKey(), optUser, h.GetPaymentIntent)
	s.Post("/payment-intents/:piId/capture", writeKey(), optUser, server, h.CapturePaymentIntent)
	s.Post("/payment-intents/:piId/cancel", writeKey(), optUser, server, h.CancelPaymentIntent)

	// Customers
	s.Post("/customers", writeKey(), optUser, h.CreateCustomer)
	s.Get("/customers/:customerId", readKey(), optUser, h.GetCustomer)

	// SetupIntents
	s.Post("/setup-intents", writeKey(), h.CreateSetupIntent)

	// Checkout Sessions
	s.Post("/checkout-sessions", writeKey(), h.CreateCheckoutSession)

	// Refunds
	s.Post("/refund", writeKey(), optUser, server, h.Refund)
}
