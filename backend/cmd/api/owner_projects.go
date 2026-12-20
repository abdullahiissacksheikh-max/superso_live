package main

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Both markers are mandatory. The closed profile cannot provision accounts,
// accept remote listeners, enable providers or select background workers.
func ownerProjectsMode() bool {
	return ownerProjectsProfile(false)
}
func ownerProjectsProfile(projectAPI bool) bool {
	profile := "owner-projects"
	if projectAPI {
		profile = "owner-project-api"
		if h := os.Getenv("TRUSTED_PROXY_HEADER"); (h != "" && h != "X-Real-IP") || os.Getenv("TRUSTED_PROXIES") != "127.0.0.1" {
			return false
		}
	}
	return os.Getenv("SUPERSO_LIMITED_SERVICE") == profile &&
		os.Getenv("BIND_ADDRESS") == "127.0.0.1" &&
		os.Getenv("FUNCTIONS_CONTROL_PLANE_ENABLED") == "false" &&
		os.Getenv("FUNCTIONS_NATIVE_RUNTIME_ENABLED") == "false" &&
		os.Getenv("SUPERSO_STORAGE_ENABLED") == "false" &&
		os.Getenv("SUPER_ADMIN_SETUP_SHA256") == "" &&
		os.Getenv("SUPERSO_BACKGROUND_WORKERS") == ""
}

func projectTarget(method, target string) bool {
	switch method + " " + target {
	case "GET /health", "HEAD /health", "GET /ready", "HEAD /ready",
		"GET /api/v1/session", "GET /api/v1/website-settings/login", "GET /api/v1/admin/me",
		"POST /api/v1/admin/login", "POST /api/v1/admin/logout",
		"GET /api/v1/projects", "POST /api/v1/projects":
		return true
	}
	tail, ok := strings.CutPrefix(target, "/api/v1/projects/")
	if !ok || len(tail) < 36 {
		return false
	}
	id, err := uuid.Parse(tail[:36])
	if err != nil || id == uuid.Nil || id.String() != tail[:36] {
		return false
	}
	switch tail[36:] {
	case "":
		return method == "GET" || method == "PUT" || method == "DELETE"
	case "/archive", "/restore":
		return method == "POST"
	}
	return false
}
func ownerProjectsSurface(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("X-Superso-Profile", "owner-projects")
	if projectTarget(c.Method(), c.OriginalURL()) {
		return c.Next()
	}
	return c.SendStatus(fiber.StatusNotFound)
}
