package main

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

func databaseReadiness(ping func(context.Context) error) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "database": "unavailable"})
		}
		return c.JSON(fiber.Map{"status": "ok", "database": "ok"})
	}
}
