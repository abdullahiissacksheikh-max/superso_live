package managementauth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type queryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func nullableID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}
func audit(ctx context.Context, tx queryer, pid, actor, subject uuid.UUID, action, rid string) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO management_identity_audit(id,project_id,actor_id,subject_id,action,request_id) VALUES($1,$2,$3,$4,$5,$6)`, uuid.New(), nullableID(pid), nullableID(actor), subject, action, rid)
	return e
}
func (s *Service) limited(ctx context.Context, kind, key string, max int, window time.Duration) error {
	var n int
	now := s.now()
	start := now.Truncate(window)
	// Hash network and credential identifiers before retaining rate buckets.
	bucket := kind + ":" + s.hash("limit", key)
	e := s.db.QueryRowContext(ctx, `INSERT INTO management_identity_limits(bucket,window_start,count) VALUES($1,$2,1) ON CONFLICT(bucket) DO UPDATE SET window_start=EXCLUDED.window_start,count=CASE WHEN management_identity_limits.window_start=EXCLUDED.window_start THEN management_identity_limits.count+1 ELSE 1 END RETURNING count`, bucket, start).Scan(&n)
	if e != nil {
		return e
	}
	if n > max {
		return &failure{429, "RATE_LIMITED", int(window.Seconds())}
	}
	return nil
}

type StartRequest struct {
	ProjectID       uuid.UUID `json:"project_id"`
	RequestedScopes []string  `json:"requested_scopes"`
	ClientLabel     string    `json:"client_label"`
	CodeChallenge   string    `json:"code_challenge"`
}
type StartResponse struct {
	AuthorizationID uuid.UUID `json:"authorization_id"`
	DeviceCode      string    `json:"device_code"`
	UserCode        string    `json:"user_code"`
	VerificationURI string    `json:"verification_uri"`
	ExpiresAt       time.Time `json:"expires_at"`
	Interval        int       `json:"interval"`
}

func (s *Service) Start(ctx context.Context, r StartRequest, ip, rid string) (StartResponse, error) {
	scopes, e := normalizeScopes(r.RequestedScopes, false)
	if e != nil || r.ProjectID == uuid.Nil || !validLabel(r.ClientLabel) || !validChallenge(r.CodeChallenge) {
		return StartResponse{}, errValidation
	}
	if e = s.limited(ctx, "start", ip, 5, time.Minute); e != nil {
		return StartResponse{}, e
	}
	device, e := secret("smd_")
	if e != nil {
		return StartResponse{}, e
	}
	userRaw, e := secret("")
	if e != nil {
		return StartResponse{}, e
	}
	user := strings.ToUpper(userRaw[:12])
	id := uuid.New()
	expires := s.now().Add(10 * time.Minute)
	raw, _ := json.Marshal(scopes)
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return StartResponse{}, e
	}
	defer tx.Rollback()
	// Serialize pending checks per IP, including concurrent requests.
	iphash := s.hash("ip", ip)
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "management-device:"+iphash); e != nil {
		return StartResponse{}, e
	}
	var count int
	e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM management_authorizations WHERE ip_hash=$1 AND state='pending' AND expires_at>$2`, iphash, s.now()).Scan(&count)
	if e != nil {
		return StartResponse{}, e
	}
	if count >= 5 {
		return StartResponse{}, &failure{429, "QUOTA_EXCEEDED", 60}
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_authorizations(id,project_id,audience,device_hash,user_hash,challenge,client_label,scopes,state,ip_hash,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'pending',$9,$10)`, id, r.ProjectID, s.opt.Audience, s.hash("device", device), s.hash("user", user), r.CodeChallenge, r.ClientLabel, raw, iphash, expires)
	if e != nil {
		return StartResponse{}, e
	}
	// Do not disclose or FK-check an arbitrary unauthenticated project ID.
	if e = audit(ctx, tx, uuid.Nil, uuid.Nil, id, "authorization.started", rid); e != nil {
		return StartResponse{}, e
	}
	if e = tx.Commit(); e != nil {
		return StartResponse{}, e
	}
	return StartResponse{id, device, user, strings.TrimRight(s.opt.DashboardBaseURL, "/") + "/dashboard/management/authorize?authorization_id=" + id.String() + "&project_id=" + r.ProjectID.String(), expires, 5}, nil
}

type ConfirmRequest struct {
	UserCode   string   `json:"user_code"`
	Scopes     []string `json:"scopes"`
	TTLSeconds int      `json:"ttl_seconds"`
	Decision   string   `json:"decision"`
}

func (s *Service) Confirm(ctx context.Context, pid, actor, id uuid.UUID, version int64, r ConfirmRequest, rid string) error {
	if r.Decision != "approve" && r.Decision != "deny" {
		return errValidation
	}
	if r.TTLSeconds == 0 {
		r.TTLSeconds = 900
	}
	if r.TTLSeconds < 1 || r.TTLSeconds > 3600 {
		return errValidation
	}
	if e := s.opt.CurrentOwner(ctx, pid, actor, version); e != nil {
		return fail(403, "PROJECT_SCOPE_DENIED")
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var project uuid.UUID
	var state, userHash string
	var raw []byte
	var expiry time.Time
	e = tx.QueryRowContext(ctx, `SELECT project_id,state,user_hash,scopes,expires_at FROM management_authorizations WHERE id=$1 AND audience=$2 FOR UPDATE`, id, s.opt.Audience).Scan(&project, &state, &userHash, &raw, &expiry)
	if errors.Is(e, sql.ErrNoRows) {
		return fail(404, "RESOURCE_NOT_FOUND")
	}
	if e != nil {
		return e
	}
	if project != pid {
		return fail(404, "RESOURCE_NOT_FOUND")
	}
	if state != "pending" || !s.now().Before(expiry) {
		return fail(409, "AUTHORIZATION_INVALID")
	}
	got := s.hash("user", r.UserCode)
	if subtle.ConstantTimeCompare([]byte(got), []byte(userHash)) != 1 {
		return fail(403, "AUTHORIZATION_DENIED")
	}
	var requested []string
	if e = json.Unmarshal(raw, &requested); e != nil {
		return e
	}
	selected := requested
	if len(r.Scopes) > 0 {
		selected, e = normalizeScopes(r.Scopes, false)
		if e != nil || !subset(selected, requested) {
			return errValidation
		}
	}
	next := "approved"
	if r.Decision == "deny" {
		next = "denied"
	}
	raw, _ = json.Marshal(selected)
	_, e = tx.ExecContext(ctx, `UPDATE management_authorizations SET state=$2,actor_id=$3,session_version=$4,ttl_seconds=$5,scopes=$6 WHERE id=$1`, id, next, actor, version, r.TTLSeconds, raw)
	if e != nil {
		return e
	}
	if e = audit(ctx, tx, pid, actor, id, "authorization."+next, rid); e != nil {
		return e
	}
	return tx.Commit()
}

type TokenRequest struct {
	GrantType    string    `json:"grant_type"`
	DeviceCode   string    `json:"device_code,omitempty"`
	CodeVerifier string    `json:"code_verifier,omitempty"`
	PrincipalID  uuid.UUID `json:"principal_id,omitempty"`
	ClientSecret string    `json:"client_secret,omitempty"`
	Scopes       []string  `json:"scopes,omitempty"`
}
type TokenResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	ProjectID   uuid.UUID `json:"project_id"`
	Scopes      []string  `json:"scopes"`
}

func (s *Service) Token(ctx context.Context, r TokenRequest, ip, rid string) (TokenResponse, error) {
	if e := s.limited(ctx, "token", ip, 30, time.Minute); e != nil {
		return TokenResponse{}, e
	}
	switch r.GrantType {
	case "device":
		if r.ClientSecret != "" || r.PrincipalID != uuid.Nil || len(r.Scopes) > 0 || !validVerifier(r.CodeVerifier) || len(r.DeviceCode) > 128 || !strings.HasPrefix(r.DeviceCode, "smd_") {
			return TokenResponse{}, errValidation
		}
		return s.deviceToken(ctx, r, rid)
	case "client_credentials":
		if r.DeviceCode != "" || r.CodeVerifier != "" || r.PrincipalID == uuid.Nil || len(r.ClientSecret) > 128 || !strings.HasPrefix(r.ClientSecret, "smp_") {
			return TokenResponse{}, errValidation
		}
		return s.principalToken(ctx, r, ip, rid)
	default:
		return TokenResponse{}, errValidation
	}
}
func (s *Service) deviceToken(ctx context.Context, r TokenRequest, rid string) (TokenResponse, error) {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return TokenResponse{}, e
	}
	defer tx.Rollback()
	var id, pid uuid.UUID
	var actor uuid.NullUUID
	var version sql.NullInt64
	var ttl int
	var state, ch, label string
	var raw []byte
	var expires time.Time
	var polled sql.NullTime
	e = tx.QueryRowContext(ctx, `SELECT id,project_id,actor_id,session_version,ttl_seconds,state,challenge,client_label,scopes,expires_at,last_polled_at FROM management_authorizations WHERE device_hash=$1 AND audience=$2 FOR UPDATE`, s.hash("device", r.DeviceCode), s.opt.Audience).Scan(&id, &pid, &actor, &version, &ttl, &state, &ch, &label, &raw, &expires, &polled)
	if errors.Is(e, sql.ErrNoRows) {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if e != nil {
		return TokenResponse{}, e
	}
	if !s.now().Before(expires) {
		return TokenResponse{}, fail(400, "expired_token")
	}
	if subtle.ConstantTimeCompare([]byte(challenge(r.CodeVerifier)), []byte(ch)) != 1 {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if state == "denied" {
		return TokenResponse{}, fail(400, "access_denied")
	}
	if state == "redeemed" {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if polled.Valid && s.now().Sub(polled.Time) < 5*time.Second {
		return TokenResponse{}, &failure{429, "slow_down", 5}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE management_authorizations SET last_polled_at=$2 WHERE id=$1`, id, s.now()); e != nil {
		return TokenResponse{}, e
	}
	if state == "pending" {
		if e = tx.Commit(); e != nil {
			return TokenResponse{}, e
		}
		return TokenResponse{}, fail(400, "authorization_pending")
	}
	if state != "approved" || !actor.Valid || !version.Valid {
		return TokenResponse{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if e = s.opt.CurrentOwner(ctx, pid, actor.UUID, version.Int64); e != nil {
		return TokenResponse{}, fail(403, "PROJECT_SCOPE_DENIED")
	}
	var scopes []string
	if e = json.Unmarshal(raw, &scopes); e != nil {
		return TokenResponse{}, e
	}
	token, e := s.issue(ctx, tx, Grant{ID: uuid.New(), ProjectID: pid, ActorID: actor.UUID, SessionVersion: version.Int64, Scopes: scopes, ExpiresAt: s.now().Add(time.Duration(ttl) * time.Second), ClientLabel: label}, &id, rid)
	if e != nil {
		return TokenResponse{}, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE management_authorizations SET state='redeemed' WHERE id=$1`, id); e != nil {
		return TokenResponse{}, e
	}
	if e = tx.Commit(); e != nil {
		return TokenResponse{}, e
	}
	return token, nil
}
func (s *Service) issue(ctx context.Context, tx *sql.Tx, g Grant, authorization *uuid.UUID, rid string) (TokenResponse, error) {
	raw, e := secret("smg_")
	if e != nil {
		return TokenResponse{}, e
	}
	scopes, _ := json.Marshal(g.Scopes)
	_, e = tx.ExecContext(ctx, `INSERT INTO management_grants(id,project_id,actor_id,session_version,principal_id,authorization_id,audience,token_hash,scopes,client_label,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, g.ID, g.ProjectID, g.ActorID, g.SessionVersion, g.PrincipalID, authorization, s.opt.Audience, s.hash("grant", raw), scopes, g.ClientLabel, g.ExpiresAt)
	if e != nil {
		return TokenResponse{}, e
	}
	if e = audit(ctx, tx, g.ProjectID, g.ActorID, g.ID, "grant.issued", rid); e != nil {
		return TokenResponse{}, e
	}
	return TokenResponse{raw, "Bearer", g.ExpiresAt, g.ProjectID, g.Scopes}, nil
}
func (s *Service) authenticate(ctx context.Context, raw, ip string) (Grant, error) {
	if len(raw) > 128 || !strings.HasPrefix(raw, "smg_") {
		return Grant{}, fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	var g Grant
	var scopes []byte
	e := s.db.QueryRowContext(ctx, `SELECT id,project_id,actor_id,session_version,principal_id,scopes,client_label,expires_at,created_at,revoked_at FROM management_grants WHERE token_hash=$1 AND audience=$2 AND origin='external' AND dashboard_intent_id IS NULL`, s.hash("grant", raw), s.opt.Audience).Scan(&g.ID, &g.ProjectID, &g.ActorID, &g.SessionVersion, &g.PrincipalID, &scopes, &g.ClientLabel, &g.ExpiresAt, &g.CreatedAt, &g.RevokedAt)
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
	if e = json.Unmarshal(scopes, &g.Scopes); e != nil {
		return Grant{}, e
	}
	if g.PrincipalID != nil {
		var expiry time.Time
		var revoked sql.NullTime
		var allowed []byte
		var principalScopes []byte
		e = s.db.QueryRowContext(ctx, `SELECT expires_at,revoked_at,allowed_ips,scopes FROM management_principals WHERE id=$1 AND project_id=$2 AND actor_id=$3 AND session_version=$4 AND audience=$5`, *g.PrincipalID, g.ProjectID, g.ActorID, g.SessionVersion, s.opt.Audience).Scan(&expiry, &revoked, &allowed, &principalScopes)
		if errors.Is(e, sql.ErrNoRows) {
			return Grant{}, fail(401, "MANAGEMENT_REVOKED")
		}
		if e != nil {
			return Grant{}, e
		}
		if revoked.Valid {
			return Grant{}, fail(401, "MANAGEMENT_REVOKED")
		}
		if !s.now().Before(expiry) {
			return Grant{}, fail(401, "MANAGEMENT_EXPIRED")
		}
		var ips, ceiling []string
		if json.Unmarshal(allowed, &ips) != nil || json.Unmarshal(principalScopes, &ceiling) != nil {
			return Grant{}, fmt.Errorf("invalid principal record")
		}
		if !ipAllowed(ips, ip) || !subset(g.Scopes, ceiling) {
			return Grant{}, fail(403, "INSUFFICIENT_SCOPE")
		}
	}
	if e = s.opt.CurrentOwner(ctx, g.ProjectID, g.ActorID, g.SessionVersion); e != nil {
		return Grant{}, fail(401, "MANAGEMENT_REVOKED")
	}
	return g, nil
}

// CheckGrant revalidates persisted identity before a coordinator starts work.
func (s *Service) CheckGrant(ctx context.Context, id uuid.UUID) error {
	var g Grant
	var revoked sql.NullTime
	var expiry time.Time
	e := s.db.QueryRowContext(ctx, `SELECT project_id,actor_id,session_version,principal_id,expires_at,revoked_at FROM management_grants WHERE id=$1 AND audience=$2 AND origin='external' AND dashboard_intent_id IS NULL`, id, s.opt.Audience).Scan(&g.ProjectID, &g.ActorID, &g.SessionVersion, &g.PrincipalID, &expiry, &revoked)
	if e != nil {
		return fail(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if revoked.Valid || !s.now().Before(expiry) {
		return fail(401, "MANAGEMENT_REVOKED")
	}
	if g.PrincipalID != nil {
		var ok bool
		e = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM management_principals WHERE id=$1 AND project_id=$2 AND revoked_at IS NULL AND expires_at>$3 AND audience=$4)`, *g.PrincipalID, g.ProjectID, s.now(), s.opt.Audience).Scan(&ok)
		if e != nil || !ok {
			return fail(401, "MANAGEMENT_REVOKED")
		}
	}
	return s.opt.CurrentOwner(ctx, g.ProjectID, g.ActorID, g.SessionVersion)
}
