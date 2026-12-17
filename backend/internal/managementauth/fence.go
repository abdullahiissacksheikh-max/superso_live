package managementauth

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
)

// FenceGrantTx is a Core commit boundary, never public token acquisition.
// Lock order: account/project (CurrentOwnerTx), principal, grant. In particular
// principal revocation updates principal BEFORE its grants: invert that order
// here and an otherwise legitimate concurrent revoke can deadlock the worker.
func (s *Service) FenceGrantTx(ctx context.Context, tx *sql.Tx, id, project, actor uuid.UUID, scopes []string) error {
	if s.opt.CurrentOwnerTx == nil {
		return fail(503, "MANAGEMENT_UNAVAILABLE")
	}
	read := func(lock bool) (Grant, error) {
		var g Grant
		var raw []byte
		query := `SELECT project_id,actor_id,session_version,principal_id,scopes,expires_at,revoked_at FROM management_grants WHERE id=$1 AND audience=$2 AND origin='external' AND dashboard_intent_id IS NULL`
		if lock {
			query += " FOR SHARE"
		}
		e := tx.QueryRowContext(ctx, query, id, s.opt.Audience).Scan(&g.ProjectID, &g.ActorID, &g.SessionVersion, &g.PrincipalID, &raw, &g.ExpiresAt, &g.RevokedAt)
		if e != nil || g.ProjectID != project || g.ActorID != actor || g.RevokedAt != nil || !s.now().Before(g.ExpiresAt) {
			return g, fail(401, "MANAGEMENT_REVOKED")
		}
		if json.Unmarshal(raw, &g.Scopes) != nil || !subset(scopes, g.Scopes) {
			return g, fail(403, "INSUFFICIENT_SCOPE")
		}
		return g, nil
	}
	before, e := read(false)
	if e != nil {
		return e
	}
	// Callback must acquire account then project row locks and verify current
	// owner/session/status. No grant lock is held while waiting for lifecycle rows.
	if e = s.opt.CurrentOwnerTx(ctx, tx, project, actor, before.SessionVersion); e != nil {
		return e
	}
	if before.PrincipalID != nil {
		var expiry sql.NullTime
		var revoked sql.NullTime
		var raw []byte
		e = tx.QueryRowContext(ctx, `SELECT expires_at,revoked_at,scopes FROM management_principals WHERE id=$1 AND project_id=$2 AND actor_id=$3 AND session_version=$4 AND audience=$5 FOR SHARE`, *before.PrincipalID, project, actor, before.SessionVersion, s.opt.Audience).Scan(&expiry, &revoked, &raw)
		var ceiling []string
		if e != nil || !expiry.Valid || revoked.Valid || !s.now().Before(expiry.Time) {
			return fail(401, "MANAGEMENT_REVOKED")
		}
		if json.Unmarshal(raw, &ceiling) != nil || !subset(before.Scopes, ceiling) {
			return fail(403, "INSUFFICIENT_SCOPE")
		}
	}
	after, e := read(true)
	if e != nil {
		return e
	}
	samePrincipal := after.PrincipalID == nil && before.PrincipalID == nil
	if after.PrincipalID != nil && before.PrincipalID != nil {
		samePrincipal = *after.PrincipalID == *before.PrincipalID
	}
	if after.SessionVersion != before.SessionVersion || !samePrincipal {
		return fail(401, "MANAGEMENT_REVOKED")
	}
	return nil
}
