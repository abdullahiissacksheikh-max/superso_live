package logger

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/pkg/response"
)

// RequestCompletion records completion only for requests explicitly opted into
// response correlation. Register once, outside recovery middleware. This is a
// diagnostic log emission, not durable delivery or audit evidence.
func RequestCompletion() fiber.Handler {
	return requestCompletion(slog.Default())
}

func requestCompletion(log *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		id := response.RequestID(c)
		if id == "" {
			return err
		}
		if err != nil {
			// The framework would otherwise finalize this after middleware
			// unwinds, leaving a misleading status in the completion record.
			if handlerErr := c.App().ErrorHandler(c, err); handlerErr != nil {
				c.Response().ResetBody()
				_ = response.Error(c, fiber.StatusInternalServerError, "Internal server error")
			}
		}
		log.Info("http_request_completed", "request_id", id, "status", c.Response().StatusCode())
		// Any returned error was handled above; do not invoke it twice.
		return nil
	}
}
