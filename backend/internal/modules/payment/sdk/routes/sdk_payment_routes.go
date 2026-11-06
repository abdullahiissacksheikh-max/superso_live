// Package sdkpaymentroutes registers all SDK-facing Payment Gateway endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
//
// Route table (all at /v1/payment/*):
//
//	GET    /gateway                      — active gateway config for external SDKs (no secrets)
//	POST   /purchase                     — charge customer wallet (EVC/ZAAD/eDahab/Sahal)
//	POST   /reversal                     — reverse a purchase within 24 hours
//	POST   /refund                       — full or partial refund via HPP
//	POST   /preauthorize                 — reserve funds without deducting
//	POST   /commit                       — capture a preauthorized hold
//	POST   /cancel                       — release a preauthorized hold
//	POST   /hpp/purchase                 — create Hosted Payment Page session
//	GET    /transaction/:id              — retrieve transaction by internal ID
//	GET    /status                       — live status lookup (?reference_id= or ?transaction_id=)
package sdkpaymentroutes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	paymenthandler "superso.io/core/internal/modules/payment/handler"
	paymentservice "superso.io/core/internal/modules/payment/service"
)

// RegisterPaymentSDKRoutes mounts all external SDK payment routes under /v1/payment/.
//
// stripeGw is optional. Pass the *stripeservice.StripeService (which implements
// paymenthandler.StripeGatewayProvider) so that GET /gateway can discover Stripe gateways
// in addition to WaafiPay. Pass nil to disable Stripe discovery.
func RegisterPaymentSDKRoutes(
	root fiber.Router,
	svc paymentservice.PaymentService,
	akRepo apiKeyRepo.APIKeyRepository,
	stripeGw paymenthandler.StripeGatewayProvider,
) {
	inner := paymenthandler.NewPaymentHandler(svc)
	h := paymenthandler.NewSDKPaymentHandler(inner, stripeGw)

	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "write") }

	p := root.Group("/v1/payment")

	// Gateway discovery — read the active gateway config (no secrets ever exposed)
	p.Get("/gateway", readKey(), h.GetGatewayConfig)

	// Direct API operations (write — deduct / mutate funds)
	p.Post("/purchase",     writeKey(), h.Purchase)
	p.Post("/reversal",     writeKey(), h.Reversal)
	p.Post("/refund",       writeKey(), h.Refund)
	p.Post("/preauthorize", writeKey(), h.Preauthorize)
	p.Post("/commit",       writeKey(), h.Commit)
	p.Post("/cancel",       writeKey(), h.CancelHold)

	// HPP
	p.Post("/hpp/purchase", writeKey(), h.HPPPurchase)

	// Read operations
	p.Get("/transaction/:id", readKey(), h.GetTransaction)
	p.Get("/status",          readKey(), h.GetStatus)
}
