package managementauth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// DashboardIntentGrantRequest is trusted server input, not an HTTP credential or
// authorization decision. The caller binds the matching intent in this same Tx.
// Command-derived exact scopes and intent authority belong to that caller.
type DashboardIntentGrantRequest struct {
	ProjectID         uuid.UUID
	ActorID           uuid.UUID
	DashboardIntentID uuid.UUID
	SessionVersion    int64
	Scopes            []string
}

// ValidateDashboardOwnerTx reuses the configured canonical account/project lock
// and current-owner/session check. No nontransactional owner fallback is allowed.
func (s *Service) ValidateDashboardOwnerTx(ctx context.Context, tx *sql.Tx, project, actor uuid.UUID, sessionVersion int64) error {
	if tx == nil || project == uuid.Nil || actor == uuid.Nil || sessionVersion < 0 {
		return errValidation
	}
	if s == nil || s.opt.CurrentOwnerTx == nil {
		return fail(503, "MANAGEMENT_UNAVAILABLE")
	}
	return s.opt.CurrentOwnerTx(ctx, tx, project, actor, sessionVersion)
}

func dashboardGrantScopes(r DashboardIntentGrantRequest) ([]string, error) {
	if r.ProjectID == uuid.Nil || r.ActorID == uuid.Nil || r.DashboardIntentID == uuid.Nil || r.SessionVersion < 0 {
		return nil, errValidation
	}
	return normalizeScopes(r.Scopes, false)
}

// IssueDashboardIntentGrantTx creates a private metadata handle with a fixed
// 15-minute lifetime. A random bearer is hashed and discarded; no raw bearer is
// returned. The reviewed schema requires a reciprocal intent before commit.
// This primitive alone never authorizes a coordinator operation.
func (s *Service) IssueDashboardIntentGrantTx(ctx context.Context, tx *sql.Tx, r DashboardIntentGrantRequest, rid string) (Grant, error) {
	scopes, e := dashboardGrantScopes(r)
	if e != nil {
		return Grant{}, e
	}
	if e = s.ValidateDashboardOwnerTx(ctx, tx, r.ProjectID, r.ActorID, r.SessionVersion); e != nil {
		return Grant{}, e
	}
	raw, e := secret("smg_")
	if e != nil {
		return Grant{}, e
	}
	hash := s.hash("grant", raw)
	raw = ""
	now := s.now().UTC().Truncate(time.Microsecond)
	g := Grant{ID: uuid.New(), ProjectID: r.ProjectID, ActorID: r.ActorID, SessionVersion: r.SessionVersion, Scopes: scopes, CreatedAt: now, ExpiresAt: now.Add(15 * time.Minute), ClientLabel: "dashboard intent"}
	encoded, e := json.Marshal(scopes)
	if e != nil {
		return Grant{}, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,created_at,expires_at,origin,dashboard_intent_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'dashboard_intent',$11)`, g.ID, g.ProjectID, g.ActorID, g.SessionVersion, s.opt.Audience, hash, encoded, g.ClientLabel, g.CreatedAt, g.ExpiresAt, r.DashboardIntentID)
	if e != nil {
		return Grant{}, e
	}
	if e = audit(ctx, tx, g.ProjectID, g.ActorID, g.ID, "grant.issued", rid); e != nil {
		return Grant{}, e
	}
	return g, nil
}

// FenceDashboardIntentGrantTx returns actual grant metadata only after the
// canonical owner locks and exact immutable internal binding are checked. It
// does not lock or authorize the intent: the future binding service must acquire
// its strong intent lock AFTER this grant lock and BEFORE graph/resource locks,
// enforce command-exact scopes, and fence the minimum intent/grant deadline.
func (s *Service) FenceDashboardIntentGrantTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, r DashboardIntentGrantRequest) (Grant, error) {
	scopes, e := dashboardGrantScopes(r)
	if e != nil || id == uuid.Nil {
		return Grant{}, errValidation
	}
	if e = s.ValidateDashboardOwnerTx(ctx, tx, r.ProjectID, r.ActorID, r.SessionVersion); e != nil {
		return Grant{}, e
	}
	g := Grant{ID: id}
	var encoded []byte
	e = tx.QueryRowContext(ctx, `SELECT project_id,actor_id,session_version,principal_id,scopes,expires_at,created_at,revoked_at,client_label FROM management_grants WHERE id=$1 AND project_id=$2 AND actor_id=$3 AND session_version=$4 AND audience=$5 AND origin='dashboard_intent' AND dashboard_intent_id=$6 AND principal_id IS NULL AND authorization_id IS NULL FOR SHARE`, id, r.ProjectID, r.ActorID, r.SessionVersion, s.opt.Audience, r.DashboardIntentID).Scan(&g.ProjectID, &g.ActorID, &g.SessionVersion, &g.PrincipalID, &encoded, &g.ExpiresAt, &g.CreatedAt, &g.RevokedAt, &g.ClientLabel)
	if errors.Is(e, sql.ErrNoRows) {
		return Grant{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if e != nil {
		return Grant{}, e
	}
	if g.RevokedAt != nil {
		return Grant{}, fail(401, "MANAGEMENT_REVOKED")
	}
	if !s.now().Before(g.ExpiresAt) {
		return Grant{}, fail(401, "MANAGEMENT_EXPIRED")
	}
	if json.Unmarshal(encoded, &g.Scopes) != nil {
		return Grant{}, fail(403, "INSUFFICIENT_SCOPE")
	}
	if _, e = normalizeScopes(g.Scopes, false); e != nil || !subset(scopes, g.Scopes) {
		return Grant{}, fail(403, "INSUFFICIENT_SCOPE")
	}
	return g, nil
}
