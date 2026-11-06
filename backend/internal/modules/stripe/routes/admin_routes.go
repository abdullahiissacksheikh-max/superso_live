// Package stripeadminroutes registers all admin dashboard REST API routes for the Stripe module.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/stripe/
//
// Route table:
//
//	POST   /gateway                         — create or update Stripe gateway credentials
//	GET    /gateway                         — get gateway config (credentials redacted)
//	PATCH  /gateway/status                  — enable or disable the gateway
//	GET    /gateway/health                  — validate stored keys vs. environment (sandbox/production)
//
//	GET    /payment-intents                 — list all PaymentIntents
//	GET    /payment-intents/:piId           — get a single PaymentIntent
//
//	GET    /customers                       — list all Customers
//	GET    /customers/:customerId           — get a single Customer
//
//	GET    /setup-intents                   — list all SetupIntents
//	GET    /setup-intents/:siId             — get a single SetupIntent
//
//	GET    /checkout-sessions               — list all Checkout Sessions
//	GET    /checkout-sessions/:csId         — get a single Checkout Session
//
//	GET    /refunds                         — list all Refunds
package stripeadminroutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	stripehandler "superso.io/core/internal/modules/stripe/handler"
	stripeservice "superso.io/core/internal/modules/stripe/service"
)

// RegisterStripeAdminRoutes mounts all Stripe admin routes under /api/v1/projects/:projectId/stripe/.
func RegisterStripeAdminRoutes(api fiber.Router, svc *stripeservice.StripeService, jwtSecret string) {
	h := stripehandler.NewAdminStripeHandler(svc)

	g := api.Group("/projects/:projectId/stripe")
	g.Use(middleware.JWTProtected(jwtSecret))

	// Gateway configuration
	g.Post("/gateway", h.SaveGateway)
	g.Get("/gateway", h.GetGateway)
	g.Patch("/gateway/status", h.UpdateGatewayStatus)
	g.Get("/gateway/health", h.CheckGatewayHealth)

	// PaymentIntents
	g.Get("/payment-intents", h.ListPaymentIntents)
	g.Get("/payment-intents/:piId", h.GetPaymentIntent)

	// Customers
	g.Get("/customers", h.ListCustomers)
	g.Get("/customers/:customerId", h.GetCustomer)

	// SetupIntents
	g.Get("/setup-intents", h.ListSetupIntents)
	g.Get("/setup-intents/:siId", h.GetSetupIntent)

	// Checkout Sessions
	g.Get("/checkout-sessions", h.ListCheckoutSessions)
	g.Get("/checkout-sessions/:csId", h.GetCheckoutSession)

	// Refunds
	g.Get("/refunds", h.ListRefunds)
}
