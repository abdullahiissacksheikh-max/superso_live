package routes

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/apikey/handler"
)

// RegisterAPIKeyRoutes mounts all API key endpoints under the given router.
// Routes are nested under /projects/:projectId/api-keys.
// Every route is protected by JWT authentication.
func RegisterAPIKeyRoutes(router fiber.Router, h *handler.APIKeyHandler, jwtSecret string) {
	keys := router.Group("/projects/:projectId/api-keys")
	keys.Use(func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodPost && strings.HasSuffix(c.Path(), "/copy") {
			c.Set(fiber.HeaderCacheControl, "no-store")
			c.Set("Pragma", "no-cache")
		}
		return c.Next()
	})
	keys.Use(middleware.JWTProtected(jwtSecret))

	keys.Post("/", h.Create)
	keys.Post("/:id/copy", h.Copy)
	keys.Get("/", h.List)
	keys.Get("/:id", h.GetByID)
	keys.Put("/:id", h.Update)
	keys.Put("/:id/rotate", h.Rotate)
	keys.Put("/:id/status", h.SetStatus)
	keys.Delete("/:id", h.Delete)
}
