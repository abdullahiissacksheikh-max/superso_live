package main

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbrepo "superso.io/core/internal/modules/database/repository"
	"superso.io/core/pkg/response"
)

// This first-party early gate follows dashboard JWT/ownership authentication.
// Module transaction/SQL guards remain the final correctness boundary; this
// short check does not claim to lock out every later concurrent provider call.
func projectMaintenanceMutationGuard(db *database.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
			return c.Next()
		}
		raw := c.Params("projectId")
		project, e := uuid.Parse(raw)
		if e != nil {
			return response.Error(c, 400, "invalid project ID")
		}
		// A safe retry of the original project deletion must remain available.
		if c.Method() == fiber.MethodDelete && strings.TrimRight(c.Path(), "/") == "/api/v1/projects/"+raw {
			return c.Next()
		}
		tx, e := db.BeginTx(c.UserContext(), nil)
		if e != nil {
			return response.CodedError(c, 503, "PROJECT_STATE_UNAVAILABLE", "project state unavailable")
		}
		defer tx.Rollback()
		e = dbrepo.GuardProjectIndexMaintenanceTx(c.UserContext(), tx, project)
		if e != nil {
			var coded *dbErrors.DatabaseError
			if dbErrors.As(e, &coded) {
				return response.CodedError(c, coded.StatusCode, coded.Code, coded.Message)
			}
			return response.CodedError(c, 503, "PROJECT_STATE_UNAVAILABLE", "project state unavailable")
		}
		if err := tx.Rollback(); err != nil {
			return response.CodedError(c, 503, "PROJECT_STATE_UNAVAILABLE", "project state unavailable")
		}
		return c.Next()
	}
}
