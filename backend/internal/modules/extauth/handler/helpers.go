package handler

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authSvc "superso.io/core/internal/modules/auth/service"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	"superso.io/core/pkg/event"
)

// ok sends a 200 response with the standard envelope.
func ok(c *fiber.Ctx, message string, data interface{}, meta *event.Result) error {
	return c.Status(fiber.StatusOK).JSON(extDto.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// created sends a 201 response.
func created(c *fiber.Ctx, message string, data interface{}, meta *event.Result) error {
	return c.Status(fiber.StatusCreated).JSON(extDto.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func badRequest(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusBadRequest).JSON(extDto.APIResponse{
		Success: false,
		Message: message,
	})
}

func unauthorized(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(extDto.APIResponse{
		Success: false,
		Message: message,
	})
}

func notFound(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusNotFound).JSON(extDto.APIResponse{
		Success: false,
		Message: message,
	})
}

// internalError returns the generic 500 envelope to the client but — unlike
// the previous version of this function — always logs the real error and a
// stack-identifying call site server-side first. Previously `err` was
// accepted as a parameter and silently discarded, so any failure that fell
// through to this branch left zero trace anywhere: not in the response, not
// in the logs. That blind spot is what made the phone/change 500 (and every
// other notification-pipeline failure) unreportable without direct code
// reading.
func internalError(c *fiber.Ctx, err error) error {
	slog.Error("extauth: unhandled error reached the API boundary",
		"path", c.Path(), "method", c.Method(), "error", err)
	return c.Status(fiber.StatusInternalServerError).JSON(extDto.APIResponse{
		Success: false,
		Message: "an internal error occurred",
	})
}

// domainError maps known domain errors to HTTP status codes.
// It first checks for typed *AuthError (policy engine errors, rate limits,
// device limits, messaging-pipeline failures) and falls back to sentinel
// matching for standard auth errors.
//
// Sentinel matching uses errors.Is, not `==`/switch-case equality. Nearly
// every service method in this module wraps its sentinel with
// fmt.Errorf("...: %w", err) for context (e.g. "phoneService.ChangePhone
// create OTP: %w") — under `==` comparison a wrapped error can never equal
// its own unwrapped sentinel, so every wrapped sentinel silently fell
// through to internalError's bare 500 regardless of how specific the
// original error was. errors.Is correctly unwraps the chain.
func domainError(c *fiber.Ctx, err error) error {
	// ── Typed AuthError (policy engine, rate limits, messaging pipeline, etc.) ──
	if ae, ok := extErrors.IsAuthError(err); ok {
		switch ae.Code {
		case extErrors.CodeInvalidOTPPurpose:
			return c.Status(fiber.StatusBadRequest).JSON(extDto.APIResponse{Success: false, Message: ae.Message, Error: ae.Code})
		case extErrors.CodeReauthenticationRequired, extErrors.CodeRegistrationDisabled, extErrors.CodePhoneNotVerified:
			return c.Status(fiber.StatusForbidden).JSON(extDto.APIResponse{Success: false, Message: ae.Message, Error: ae.Code})
		case extErrors.CodeOTPCooldown, extErrors.CodeOTPRateLimit, extErrors.CodeOTPLocked, extErrors.CodeLoginRateLimit:
			resp := extDto.APIResponse{
				Success: false,
				Message: ae.Message,
				Error:   ae.Code,
			}
			if ae.RetryAfter > 0 {
				resp.RetryAfter = ae.RetryAfter
				c.Set(fiber.HeaderRetryAfter, strconv.Itoa(ae.RetryAfter))
			}
			return c.Status(fiber.StatusTooManyRequests).JSON(resp)

		case extErrors.CodeDeviceLimitReached:
			return c.Status(fiber.StatusForbidden).JSON(extDto.APIResponse{
				Success: false,
				Message: ae.Message,
				Error:   ae.Code,
			})

		case extErrors.CodeHighRiskLogin, extErrors.CodeImpossibleTravel:
			return c.Status(fiber.StatusForbidden).JSON(extDto.APIResponse{
				Success: false,
				Message: ae.Message,
				Error:   ae.Code,
			})

		case extErrors.CodeOTPProviderMissing,
			extErrors.CodeTemplateNotConfigured,
			extErrors.CodeIntegrationNotConfigured:
			// The notification pipeline has no usable template/integration
			// for this project — a configuration gap, not a client error.
			slog.Warn("extauth: notification not configured", "path", c.Path(), "code", ae.Code, "error", err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(extDto.APIResponse{
				Success: false, Message: ae.Message, Error: ae.Code,
			})

		case extErrors.CodeDeliveryFailed:
			// Template and integration resolved fine, but the upstream
			// provider (Resend, Africa's Talking, ...) rejected or failed
			// the send. This is a dependency failure, not the caller's fault.
			slog.Error("extauth: upstream provider delivery failed", "path", c.Path(), "error", err)
			return c.Status(fiber.StatusBadGateway).JSON(extDto.APIResponse{
				Success: false, Message: ae.Message, Error: ae.Code,
			})
		}
	}

	// ── auth-module sentinels (integration/template repository, messaging) ────
	switch {
	case errors.Is(err, extErrors.ErrPasswordPolicy):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: err.Error(), Error: "PASSWORD_POLICY"})
	case errors.Is(err, authSvc.ErrInvalidMetadata):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: "invalid profile metadata", Error: "INVALID_METADATA"})
	case errors.Is(err, authErrors.ErrIntegrationNotFound):
		slog.Warn("extauth: integration not found", "path", c.Path(), "error", err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(extDto.APIResponse{
			Success: false, Message: "No active integration is configured for this project", Error: extErrors.CodeIntegrationNotConfigured,
		})
	case errors.Is(err, authErrors.ErrTemplateNotFound):
		slog.Warn("extauth: template not found", "path", c.Path(), "error", err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(extDto.APIResponse{
			Success: false, Message: "This notification template is not configured for this project", Error: extErrors.CodeTemplateNotConfigured,
		})
	case errors.Is(err, authErrors.ErrMessagingSendFailed):
		slog.Error("extauth: message delivery failed", "path", c.Path(), "error", err)
		return c.Status(fiber.StatusBadGateway).JSON(extDto.APIResponse{
			Success: false, Message: "The message could not be delivered by the configured provider", Error: extErrors.CodeDeliveryFailed,
		})
	}

	// ── extauth sentinel matching (errors.Is unwraps any fmt.Errorf(%w) wrapping) ──
	switch {
	case errors.Is(err, extErrors.ErrInvalidCredentials),
		errors.Is(err, extErrors.ErrOTPInvalid):
		return c.Status(fiber.StatusUnauthorized).JSON(extDto.APIResponse{Success: false, Message: err.Error()})

	case errors.Is(err, extErrors.ErrAccountDisabled):
		return c.Status(fiber.StatusForbidden).JSON(extDto.APIResponse{Success: false, Message: err.Error()})

	case errors.Is(err, authErrors.ErrUserAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(extDto.APIResponse{Success: false, Message: "An account with this email or phone already exists"})
	case errors.Is(err, authErrors.ErrInvalidPhoneFormat):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: err.Error(), Error: "INVALID_PHONE_FORMAT"})

	case errors.Is(err, extErrors.ErrEmailAlreadyExists),
		errors.Is(err, extErrors.ErrPhoneAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(extDto.APIResponse{Success: false, Message: err.Error()})

	case errors.Is(err, extErrors.ErrOTPNotFound),
		errors.Is(err, extErrors.ErrOTPExpired),
		errors.Is(err, extErrors.ErrOTPMaxAttempts),
		errors.Is(err, extErrors.ErrSessionNotFound),
		errors.Is(err, extErrors.ErrSessionExpired),
		errors.Is(err, extErrors.ErrAccountNotFound),
		errors.Is(err, extErrors.ErrUserNotFound):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: err.Error()})

	case errors.Is(err, extErrors.ErrOTPProviderMissing),
		errors.Is(err, extErrors.ErrEmailNotEnabled),
		errors.Is(err, extErrors.ErrPhoneNotEnabled):
		return c.Status(fiber.StatusServiceUnavailable).JSON(extDto.APIResponse{Success: false, Message: err.Error()})

	default:
		return internalError(c, err)
	}
}

// clientIP extracts the real client IP (respects X-Forwarded-For).
func clientIP(c *fiber.Ctx) string {
	return strings.Clone(c.IP())
}

// clientUA extracts the User-Agent header.
func clientUA(c *fiber.Ctx) string {
	return strings.Clone(c.Get("User-Agent"))
}
