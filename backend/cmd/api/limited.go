package main

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/admin/repository"
)

// Force the existing login gate closed for every non-super-admin even when
// the normal developer policy permits login. Existing sessions are checked
// separately by the API account lookup.
type ownerLoginPolicy struct{ repository.AdminRepository }

func (ownerLoginPolicy) DeveloperLoginEnabled(context.Context) (bool, error) {
	return false, nil
}

// Unset preserves the existing platform. Any supplied value must select the
// restricted profile deliberately. No per-worker production overrides.
func limitedServiceMode(requested bool) (bool, error) {
	mode, set := os.LookupEnv("SUPERSO_LIMITED_SERVICE")
	if !set && !requested {
		return false, nil
	}
	if !requested || mode != "owner-access" || os.Getenv("BIND_ADDRESS") != "127.0.0.1" ||
		os.Getenv("FUNCTIONS_CONTROL_PLANE_ENABLED") != "false" ||
		os.Getenv("FUNCTIONS_NATIVE_RUNTIME_ENABLED") != "false" ||
		os.Getenv("SUPERSO_BACKGROUND_WORKERS") != "" {
		return false, errors.New("incompatible service profile")
	}
	return true, nil
}

// Match the original request target before CORS, aliasing or route matching.
// This profile permits same-origin, query-free owner and session calls only.
func limitedSurface(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("X-Superso-Profile", "owner-access")
	switch c.Method() + " " + c.OriginalURL() {
	case "GET /health", "HEAD /health", "GET /ready", "HEAD /ready",
		"GET /api/v1/admin/setup", "POST /api/v1/admin/setup",
		"GET /api/v1/session", "GET /api/v1/website-settings/login",
		"POST /api/v1/admin/login", "GET /api/v1/admin/me",
		"POST /api/v1/admin/logout", "GET /api/v1/projects":
		return c.Next()
	default:
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"success": false, "message": "service unavailable in owner access mode"})
	}
}

func serveLimited(app *fiber.App, port string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return err
	}
	defer listener.Close()
	done := make(chan error, 1)
	go func() { done <- app.Listener(listener) }()
	select {
	case err := <-done:
		if err == nil {
			return errors.New("unexpected listener exit")
		}
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(drain); err != nil {
			return err
		}
		select {
		case err := <-done:
			return err
		case <-drain.Done():
			return drain.Err()
		}
	}
}
