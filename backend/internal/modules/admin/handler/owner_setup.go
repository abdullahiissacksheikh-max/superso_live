package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/dto"
	"superso.io/core/internal/modules/admin/repository"
	"superso.io/core/internal/modules/admin/validator"
	"superso.io/core/pkg/response"
	"superso.io/core/pkg/utils"
)

// RegisterOwnerSetup installs only the first-owner endpoints, before the
// authenticated /admin group. Configuration is a digest, not the owner code.
func RegisterOwnerSetup(router fiber.Router, db *database.DB, configuredDigest string) error {
	digest, err := hex.DecodeString(configuredDigest)
	if configuredDigest != "" && (err != nil || len(digest) != sha256.Size) {
		return errors.New("SUPER_ADMIN_SETUP_SHA256 must be a 64-character hexadecimal SHA-256 digest")
	}
	setup := router.Group("/admin/setup", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.Next()
	})
	setup.Get("/", func(c *fiber.Ctx) error {
		closed, err := repository.OwnerSetupClosed(c.UserContext(), db)
		if err != nil {
			return response.Error(c, 503, "Setup status unavailable")
		}
		available := !closed && len(digest) != 0
		reason := "not_configured"
		if closed {
			reason = "complete"
		} else if available {
			reason = "ready"
		}
		return response.Success(c, 200, "Setup status", fiber.Map{"available": available, "reason": reason})
	})
	setup.Post("/", func(c *fiber.Ctx) error {
		if len(digest) == 0 {
			return response.Error(c, 404, "Setup is unavailable")
		}
		if !middleware.BrowserOriginAllowed(c, false) {
			return response.Error(c, 403, "browser origin denied")
		}
		var req struct {
			dto.RegisterRequest
			Code string `json:"setup_code"`
		}
		if len(c.Body()) > 4096 || strictBody(c, &req) != nil {
			return response.Error(c, 400, "Invalid setup request")
		}
		proof, err := hex.DecodeString(req.Code)
		hash := sha256.Sum256([]byte(req.Code))
		if err != nil || len(proof) != 32 || subtle.ConstantTimeCompare(hash[:], digest) != 1 {
			return response.Error(c, 403, "Setup authorization denied")
		}
		closed, err := repository.OwnerSetupClosed(c.UserContext(), db)
		if err != nil {
			return response.Error(c, 503, "Setup status unavailable")
		}
		if closed {
			return response.Error(c, 409, "Setup is closed")
		}
		if len(validator.ValidateRegister(&req.RegisterRequest)) != 0 {
			return response.Error(c, 422, "Check name, username, email, phone and matching passwords (8–72 bytes)")
		}
		passwordHash, err := utils.HashPassword(req.Password)
		if err != nil {
			return response.Error(c, 500, "Setup could not be completed")
		}
		err = repository.CreateFirstOwner(c.UserContext(), db, req.RegisterRequest, passwordHash)
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, repository.ErrOwnerSetupClosed):
			return response.Error(c, 409, "Setup is closed")
		case errors.As(err, &pgErr) && pgErr.Code == "23505":
			return response.Error(c, 409, "Choose an unused email and username; existing accounts cannot be promoted")
		case err != nil:
			return response.Error(c, 500, "Setup could not be completed")
		default:
			return response.Success(c, 201, "Super Admin created. Sign in to continue.", nil)
		}
	})
	return nil
}
