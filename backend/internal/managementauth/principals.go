package managementauth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type SourceRestrictions struct {
	AllowedIPs []string `json:"allowed_ips"`
}
type PrincipalRequest struct {
	Name               string              `json:"name"`
	Scopes             []string            `json:"scopes"`
	ExpiresAt          time.Time           `json:"expires_at"`
	SourceRestrictions *SourceRestrictions `json:"source_restrictions,omitempty"`
}
type Principal struct {
	ID                 uuid.UUID          `json:"id"`
	ProjectID          uuid.UUID          `json:"project_id"`
	Name               string             `json:"name"`
	Scopes             []string           `json:"scopes"`
	ExpiresAt          time.Time          `json:"expires_at"`
	RevokedAt          *time.Time         `json:"revoked_at,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	SourceRestrictions SourceRestrictions `json:"source_restrictions"`
	ClientSecret       string             `json:"client_secret,omitempty"`
}

func (s *Service) CreatePrincipal(ctx context.Context, pid, actor uuid.UUID, version int64, r PrincipalRequest, rid string) (Principal, error) {
	scopes, e := normalizeScopes(r.Scopes, true)
	if e != nil || !validLabel(r.Name) || !r.ExpiresAt.After(s.now()) || r.ExpiresAt.After(s.now().Add(30*24*time.Hour)) {
		return Principal{}, errValidation
	}
	ips := []string{}
	if r.SourceRestrictions != nil {
		ips, e = normalizeIPs(r.SourceRestrictions.AllowedIPs)
		if e != nil {
			return Principal{}, e
		}
	}
	if e = s.opt.CurrentOwner(ctx, pid, actor, version); e != nil {
		return Principal{}, fail(403, "PROJECT_SCOPE_DENIED")
	}
	raw, e := secret("smp_")
	if e != nil {
		return Principal{}, e
	}
	id := uuid.New()
	scopesRaw, _ := json.Marshal(scopes)
	ipsRaw, _ := json.Marshal(ips)
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return Principal{}, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "management-principals:"+pid.String()); e != nil {
		return Principal{}, e
	}
	var n int
	e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM management_principals WHERE project_id=$1 AND revoked_at IS NULL AND expires_at>$2`, pid, s.now()).Scan(&n)
	if e != nil {
		return Principal{}, e
	}
	if n >= 10 {
		return Principal{}, fail(429, "QUOTA_EXCEEDED")
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_principals(id,project_id,actor_id,session_version,audience,name,secret_hash,scopes,allowed_ips,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, pid, actor, version, s.opt.Audience, r.Name, s.hash("principal", raw), scopesRaw, ipsRaw, r.ExpiresAt)
	if e != nil {
		return Principal{}, e
	}
	if e = audit(ctx, tx, pid, actor, id, "principal.created", rid); e != nil {
		return Principal{}, e
	}
	if e = tx.Commit(); e != nil {
		return Principal{}, e
	}
	return Principal{ID: id, ProjectID: pid, Name: r.Name, Scopes: scopes, ExpiresAt: r.ExpiresAt, CreatedAt: s.now(), SourceRestrictions: SourceRestrictions{ips}, ClientSecret: raw}, nil
}
func (s *Service) principalToken(ctx context.Context, r TokenRequest, ip, rid string) (TokenResponse, error) {
	requested, e := normalizeScopes(r.Scopes, true)
	if e != nil {
		return TokenResponse{}, errValidation
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return TokenResponse{}, e
	}
	defer tx.Rollback()
	var pid, actor uuid.UUID
	var version int64
	var stored string
	var raw, allowed []byte
	var expiry time.Time
	var revoked sql.NullTime
	e = tx.QueryRowContext(ctx, `SELECT project_id,actor_id,session_version,secret_hash,scopes,allowed_ips,expires_at,revoked_at FROM management_principals WHERE id=$1 AND audience=$2 FOR UPDATE`, r.PrincipalID, s.opt.Audience).Scan(&pid, &actor, &version, &stored, &raw, &allowed, &expiry, &revoked)
	if errors.Is(e, sql.ErrNoRows) {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if e != nil {
		return TokenResponse{}, e
	}
	if subtle.ConstantTimeCompare([]byte(s.hash("principal", r.ClientSecret)), []byte(stored)) != 1 {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if revoked.Valid {
		return TokenResponse{}, fail(401, "MANAGEMENT_REVOKED")
	}
	if !s.now().Before(expiry) {
		return TokenResponse{}, fail(401, "MANAGEMENT_EXPIRED")
	}
	var scopes, ips []string
	if e = json.Unmarshal(raw, &scopes); e != nil {
		return TokenResponse{}, e
	}
	if e = json.Unmarshal(allowed, &ips); e != nil {
		return TokenResponse{}, e
	}
	if !subset(requested, scopes) || !ipAllowed(ips, ip) {
		return TokenResponse{}, fail(403, "INSUFFICIENT_SCOPE")
	}
	if e = s.opt.CurrentOwner(ctx, pid, actor, version); e != nil {
		return TokenResponse{}, fail(401, "MANAGEMENT_REVOKED")
	}
	end := s.now().Add(15 * time.Minute)
	if expiry.Before(end) {
		end = expiry
	}
	out, e := s.issue(ctx, tx, Grant{ID: uuid.New(), ProjectID: pid, ActorID: actor, SessionVersion: version, PrincipalID: &r.PrincipalID, Scopes: requested, ExpiresAt: end, ClientLabel: "CI principal"}, nil, rid)
	if e != nil {
		return TokenResponse{}, e
	}
	if e = tx.Commit(); e != nil {
		return TokenResponse{}, e
	}
	return out, nil
}
func (s *Service) Revoke(ctx context.Context, pid, actor, id uuid.UUID, principal bool, rid string) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	table := "management_grants"
	action := "grant.revoked"
	if principal {
		table = "management_principals"
		action = "principal.revoked"
	}
	// The only interpolated identifier comes from this fixed allowlist.
	result, e := tx.ExecContext(ctx, `UPDATE `+table+` SET revoked_at=COALESCE(revoked_at,$3) WHERE id=$1 AND project_id=$2 AND audience=$4`, id, pid, s.now(), s.opt.Audience)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n == 0 {
		return fail(404, "RESOURCE_NOT_FOUND")
	}
	if principal {
		if _, e = tx.ExecContext(ctx, `UPDATE management_grants SET revoked_at=COALESCE(revoked_at,$2) WHERE principal_id=$1 AND project_id=$3`, id, s.now(), pid); e != nil {
			return e
		}
	}
	if e = audit(ctx, tx, pid, actor, id, action, rid); e != nil {
		return e
	}
	return tx.Commit()
}
