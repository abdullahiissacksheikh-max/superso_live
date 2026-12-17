package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/admin/repository"
	"superso.io/core/pkg/response"
)

func (h *DeveloperHandler) DeveloperLoginPolicy(c *fiber.Ctx) error {
	p, err := repository.ReadDeveloperLoginPolicy(c.UserContext(), h.db)
	if err != nil {
		return response.Error(c, 503, "Developer login setting unavailable")
	}
	return response.Success(c, 200, "Developer login setting", p)
}

func (h *DeveloperHandler) UpdateDeveloperLoginPolicy(c *fiber.Ctx) error {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if len(c.Body()) > 512 || strictBody(c, &req) != nil || req.Enabled == nil {
		return response.Error(c, 400, "Supply an enabled boolean")
	}
	actor, ok := c.Locals("admin_id").(uuid.UUID)
	if !ok {
		return response.Error(c, 401, "Authentication required")
	}
	p, err := repository.SetDeveloperLoginPolicy(c.UserContext(), h.db, actor, *req.Enabled)
	if err != nil {
		return response.Error(c, 503, "Developer login setting could not be saved")
	}
	return response.Success(c, 200, "Developer login setting saved", p)
}
