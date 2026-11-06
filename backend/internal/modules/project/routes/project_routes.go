package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/project/handler"
)

// RegisterProjectRoutes mounts all project endpoints onto the provided router.
// All routes require a valid JWT — developer identity comes from the token.
//
// NOTE: JWT is applied per-route, NOT via group.Use(), to prevent Fiber's prefix-match
// from firing JWTProtected for every /projects/:projectId/* path (notifications, media, etc.)
// that has its own module-level JWT middleware. Each module is self-contained.
func RegisterProjectRoutes(router fiber.Router, h *handler.ProjectHandler, jwtSecret string) {
	projects := router.Group("/projects")
	jwt := middleware.JWTProtected(jwtSecret)

	projects.Post("/", jwt, h.Create)
	projects.Get("/", jwt, h.List)
	projects.Get("/:id", jwt, h.GetByID)
	projects.Put("/:id", jwt, h.Update)
	projects.Put("/:id/archive", jwt, h.Archive) // legacy toggle
	projects.Post("/:id/archive", jwt, h.ArchiveExplicit)
	projects.Post("/:id/restore", jwt, h.Restore)
	projects.Delete("/:id", jwt, h.Delete)
}
