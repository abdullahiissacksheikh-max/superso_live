// Package paymentroutes registers all admin dashboard REST API routes for the Payment Gateways module.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/payment/
//
// Route table:
//
//	POST   /gateway                         — create or update WaafiPay gateway configuration
//	GET    /gateway                         — get gateway configuration (credentials redacted)
//	GET    /gateways                        — list all configured gateways
//	PATCH  /gateway/status                  — enable or disable the gateway
//	GET    /gateway/health                  — run connectivity health check
//	DELETE /gateway                         — delete gateway configuration
//
//	GET    /transactions                    — list transactions (filter: operation, status)
//	GET    /transactions/:transactionId     — get single transaction
//
//	GET    /logs                            — outbound API audit log
//	GET    /analytics                       — aggregated payment analytics
package paymentroutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	paymenthandler "superso.io/core/internal/modules/payment/handler"
	paymentservice "superso.io/core/internal/modules/payment/service"
)

// RegisterPaymentAdminRoutes mounts all admin payment routes under /api/v1/projects/:projectId/payment/.
func RegisterPaymentAdminRoutes(api fiber.Router, svc paymentservice.PaymentService, jwtSecret string) {
	h := paymenthandler.NewPaymentHandler(svc)

	p := api.Group("/projects/:projectId/payment")
	p.Use(middleware.JWTProtected(jwtSecret))

	// Gateway configuration
	p.Post("/gateway", h.SaveGateway)
	p.Get("/gateway", h.GetGateway)
	p.Get("/gateways", h.ListGateways)
	p.Patch("/gateway/status", h.UpdateGatewayStatus)
	p.Get("/gateway/health", h.CheckGatewayHealth)
	p.Delete("/gateway", h.DeleteGateway)
	p.Get("/gateway/callback-hosts", h.GetCallbackHosts)
	p.Put("/gateway/callback-hosts", h.SetCallbackHosts)

	// Transactions
	p.Get("/transactions", h.ListTransactions)
	p.Get("/transactions/:transactionId", h.GetTransaction)

	// Logs & Analytics
	p.Get("/logs", h.ListLogs)
	p.Get("/analytics", h.GetAnalytics)
}
