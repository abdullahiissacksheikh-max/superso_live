package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/handler"
)

func RegisterDeveloperRoutes(router fiber.Router, db *database.DB, secret string) {
	h := handler.NewDeveloperHandler(db, secret)
	r := router.Group("/admin/developers", middleware.JWTProtected(secret), middleware.SuperAdminOnly)
	r.Get("/stats", h.Stats)
	settings := router.Group("/admin/developer-login", middleware.JWTProtected(secret), middleware.SuperAdminOnly)
	settings.Get("/", h.DeveloperLoginPolicy)
	settings.Put("/", h.UpdateDeveloperLoginPolicy)
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/:id", h.Detail)
	r.Put("/:id", h.Edit)
	r.Put("/:id/status", h.Status)
	r.Delete("/:id", h.Deactivate)
	r.Get("/:id/audit", h.Audit)
	r.Post("/:id/reset-password", h.ResetPassword)
}
