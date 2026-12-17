// Package nativeauth adapts existing Core API-key and application-user identity.
// It issues no token, reads no raw credential, and supplies no runtime proof.
package nativeauth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extmiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/security"
)

// Resolver must run after native APIKeyMiddleware with the operation's exact
// scope and OptionalUserAuthMiddleware. Request JSON/headers cannot select a
// project, key identity, owner, environment or arbitrary application subject.
type Resolver struct{ DB *sql.DB }

func (s Resolver) Resolve(c *fiber.Ctx, operation string) (execution.Principal, error) {
	var out execution.Principal
	if s.DB == nil {
		return out, execution.ErrUnavailable
	}
	key := extmiddleware.GetAPIKey(c)
	project := extmiddleware.GetProjectID(c)
	write := operation == "A01" || operation == "A04"
	if operation != "A01" && operation != "A02" && operation != "A03" && operation != "A04" {
		return out, execution.ErrDenied
	}
	if key == nil || key.ID == uuid.Nil || project == uuid.Nil || project != key.ProjectID || !key.IsActive || !key.ProjectActive || !security.ApplicationScope(key.Permissions, write) {
		return out, execution.ErrDenied
	}
	subject, _ := c.Locals(extmiddleware.LocalUserID).(string)
	if subject != "" {
		id, e := uuid.Parse(subject)
		if e != nil || id == uuid.Nil {
			return out, execution.ErrDenied
		}
	} else if !key.TrustedServer {
		return out, execution.ErrDenied
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 3*time.Second)
	defer cancel()
	var environment string
	e := s.DB.QueryRowContext(ctx, `SELECT environment::text FROM projects WHERE id=$1 AND status='active' AND NOT is_archived`, project).Scan(&environment)
	if errors.Is(e, sql.ErrNoRows) {
		return out, execution.ErrDenied
	}
	if e != nil {
		return out, execution.ErrUnavailable
	}
	if environment != "development" && environment != "production" {
		return out, execution.ErrDenied
	}
	return execution.Principal{ProjectID: project, KeyID: key.ID, Environment: environment, SubjectID: subject}, nil
}

// Qualifier verifies signed artifacts, readiness, currently qualified workers,
// pinned resource policy and usable grants/secrets. There is no default adapter.
type Qualifier interface {
	Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error
}
type Authority struct{ Qualifier Qualifier }

func (a Authority) Authorize(ctx context.Context, tx *sql.Tx, p execution.Principal, operation string) error {
	if tx == nil || p.ProjectID == uuid.Nil {
		return execution.ErrDenied
	}
	write := operation == "admit" || operation == "cancel" || operation == "invoke-status"
	if operation != "admit" && operation != "cancel" && operation != "status" && operation != "invoke-status" {
		return execution.ErrDenied
	}
	if p.OwnerID != uuid.Nil {
		if p.KeyID != uuid.Nil || p.SubjectID != "" {
			return execution.ErrDenied
		}
		var allowed bool
		e := tx.QueryRowContext(ctx, `SELECT a.status='active' FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.id=$1 AND p.developer_id=$2 AND p.environment::text=$3 FOR SHARE OF p,a`, p.ProjectID, p.OwnerID, p.Environment).Scan(&allowed)
		if e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return execution.ErrDenied
			}
			return execution.ErrUnavailable
		}
		if !allowed {
			return execution.ErrDenied
		}
		return nil
	}
	if p.KeyID == uuid.Nil {
		return execution.ErrDenied
	}
	var raw []byte
	var trusted bool
	e := tx.QueryRowContext(ctx, `SELECT permissions,trusted_server FROM api_keys WHERE id=$1 AND project_id=$2 AND is_active AND (expires_at IS NULL OR expires_at>clock_timestamp()) FOR SHARE`, p.KeyID, p.ProjectID).Scan(&raw, &trusted)
	var scopes []string
	if e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			return execution.ErrDenied
		}
		return execution.ErrUnavailable
	}
	if json.Unmarshal(raw, &scopes) != nil {
		return execution.ErrUnavailable
	}
	if !security.ApplicationScope(scopes, write) {
		return execution.ErrDenied
	}
	if p.SubjectID == "" {
		if !trusted {
			return execution.ErrDenied
		}
		return nil
	}
	subject, e := uuid.Parse(p.SubjectID)
	if e != nil || subject == uuid.Nil {
		return execution.ErrDenied
	}
	var active bool
	e = tx.QueryRowContext(ctx, `SELECT NOT disabled AND deleted_at IS NULL FROM auth_users WHERE id=$1 AND project_id=$2 FOR SHARE`, subject, p.ProjectID).Scan(&active)
	if e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			return execution.ErrDenied
		}
		return execution.ErrUnavailable
	}
	if !active {
		return execution.ErrDenied
	}
	return nil
}
func (a Authority) Qualify(ctx context.Context, tx *sql.Tx, p execution.Principal, d execution.DeploymentAuthority) error {
	if a.Qualifier == nil {
		return execution.ErrUnavailable
	}
	return a.Qualifier.Qualify(ctx, tx, p, d)
}
