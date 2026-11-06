package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/handler"
)

// RegisterAdminRoutes mounts all admin endpoints onto the provided router.
func RegisterAdminRoutes(router fiber.Router, h *handler.AdminHandler, jwtSecret string) {
	admin := router.Group("/admin")
	admin.Use(func(c *fiber.Ctx) error { c.Set(fiber.HeaderCacheControl, "no-store"); return c.Next() })

	// ── Public ────────────────────────────────────────────────
	admin.Post("/register", func(c *fiber.Ctx) error {
		return c.Status(403).JSON(fiber.Map{"success": false, "message": "public developer registration is disabled; contact the platform owner"})
	})
	admin.Post("/login", h.Login)
	admin.Post("/logout", h.Logout)

	// ── Protected (JWT required) ───────────────────────────────
	protected := admin.Use(middleware.JWTProtected(jwtSecret))
	protected.Get("/me", h.Me)
	protected.Put("/profile", h.UpdateProfile)
	protected.Put("/password", h.ChangePassword)
	protected.Delete("/account", h.DeleteAccount)
}
