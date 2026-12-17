package api

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

func (h *Handlers) deliverLive(c *fiber.Ctx, lease *model.LiveViewerLease) error {
	file := c.Query("live")
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := h.svcs.LiveStream(c.UserContext(), lease, file)
		if err == nil {
			if c.Method() == fiber.MethodGet && h.svcs.AccountLivePayload(c.UserContext(), lease.ProjectID, len(data)) != nil {
				return c.SendStatus(fiber.StatusServiceUnavailable)
			}
			if strings.HasSuffix(file, ".ts") {
				c.Set("Content-Type", "video/mp2t")
			} else {
				c.Set("Content-Type", "application/vnd.apple.mpegurl")
			}
			return c.Send(data)
		}
		if errors.Is(err, service.ErrLiveDenied) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		if !errors.Is(err, engine.ErrLivePending) {
			return c.SendStatus(fiber.StatusNotFound)
		}
		if time.Now().After(deadline) {
			c.Set("Retry-After", "1")
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		time.Sleep(500 * time.Millisecond)
		lease, err = h.svcs.GetViewerLeaseByToken(c.UserContext(), lease.LeaseToken)
		if err != nil {
			return c.SendStatus(fiber.StatusUnauthorized)
		}
	}
}
