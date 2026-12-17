package managementauth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

type AuthorizationView struct {
	ID          uuid.UUID `json:"authorization_id"`
	ProjectID   uuid.UUID `json:"project_id"`
	ClientLabel string    `json:"client_label"`
	Scopes      []string  `json:"requested_scopes"`
	State       string    `json:"state"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// AuthorizationView returns no device/user secret or hash. The owner must read
// the actual server request before confirming the code supplied by their tool.
func (s *Service) AuthorizationView(ctx context.Context, pid, actor, id uuid.UUID, version int64) (AuthorizationView, error) {
	var out AuthorizationView
	if e := s.opt.CurrentOwner(ctx, pid, actor, version); e != nil {
		return out, fail(404, "RESOURCE_NOT_FOUND")
	}
	var raw []byte
	e := s.db.QueryRowContext(ctx, `SELECT id,project_id,client_label,scopes,state,expires_at FROM management_authorizations WHERE project_id=$1 AND id=$2 AND audience=$3`, pid, id, s.opt.Audience).Scan(&out.ID, &out.ProjectID, &out.ClientLabel, &raw, &out.State, &out.ExpiresAt)
	if errors.Is(e, sql.ErrNoRows) {
		return out, fail(404, "RESOURCE_NOT_FOUND")
	}
	if e != nil {
		return out, e
	}
	e = json.Unmarshal(raw, &out.Scopes)
	return out, e
}
func (s *Service) registerAuthorizationView(d fiber.Router) {
	d.Get("/authorizations/:id", s.owner(false), func(c *fiber.Ctx) error {
		pid, actor, version := ownerIDs(c)
		if e := s.inventoryLimit(c, actor); e != nil {
			return writeErr(c, e)
		}
		id, e := uuid.Parse(c.Params("id"))
		if e != nil {
			return writeErr(c, errValidation)
		}
		out, e := s.AuthorizationView(c.UserContext(), pid, actor, id, version)
		if e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 200, "", out)
	})
}
