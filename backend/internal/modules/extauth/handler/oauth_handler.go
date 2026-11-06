package handler

import (
	"github.com/gofiber/fiber/v2"
)

// OAuthHandler handles OAuth provider callbacks.
// Google and Facebook OAuth are stubbed — full implementation requires
// OAuth2 provider configuration and redirect URI setup.
type OAuthHandler struct{}

// NewOAuthHandler constructs an OAuthHandler.
func NewOAuthHandler() *OAuthHandler {
	return &OAuthHandler{}
}

// GoogleLogin initiates Google OAuth flow.
// GET /v1/auth/google
func (h *OAuthHandler) GoogleLogin(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"success": false,
		"message": "Google OAuth is not yet configured for this project. Please set up the Google integration first.",
	})
}

// GoogleCallback handles the Google OAuth callback.
// GET /v1/auth/google/callback
func (h *OAuthHandler) GoogleCallback(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"success": false,
		"message": "Google OAuth callback not yet implemented.",
	})
}

// FacebookLogin initiates Facebook OAuth flow.
// GET /v1/auth/facebook
func (h *OAuthHandler) FacebookLogin(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"success": false,
		"message": "Facebook OAuth is not yet configured for this project. Please set up the Facebook integration first.",
	})
}

// FacebookCallback handles the Facebook OAuth callback.
// GET /v1/auth/facebook/callback
func (h *OAuthHandler) FacebookCallback(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"success": false,
		"message": "Facebook OAuth callback not yet implemented.",
	})
}
