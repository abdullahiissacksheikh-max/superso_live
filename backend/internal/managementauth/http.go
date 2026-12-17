package managementauth

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/response"
)

func noStore(c *fiber.Ctx) {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")
	if c.GetRespHeader("X-Request-ID") == "" {
		c.Set("X-Request-ID", uuid.NewString())
	}
}
func requestID(c *fiber.Ctx) string { return c.GetRespHeader("X-Request-ID") }
func writeErr(c *fiber.Ctx, e error) error {
	noStore(c)
	if errors.Is(e, errValidation) {
		return response.CodedError(c, 400, "VALIDATION_FAILED", "invalid management request")
	}
	var f *failure
	if errors.As(e, &f) {
		if f.retry > 0 {
			c.Set("Retry-After", strconv.Itoa(f.retry))
		}
		return response.AuthError(c, f.status, f.code, "management request rejected", f.retry, nil)
	}
	return response.CodedError(c, 503, "MANAGEMENT_UNAVAILABLE", "management authorization unavailable")
}

// strictBody rejects duplicate keys recursively, unknown fields, trailing JSON and oversized bodies.
func strictBody(c *fiber.Ctx, v any) error {
	if len(c.Body()) == 0 || len(c.Body()) > 256*1024 {
		return errValidation
	}
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	if e := uniqueJSONDepth(dec, 0); e != nil {
		return errValidation
	}
	if _, e := dec.Token(); e != io.EOF {
		return errValidation
	}
	dec = json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if e := dec.Decode(v); e != nil {
		return errValidation
	}
	return nil
}
func uniqueJSONDepth(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errValidation
	}
	t, e := d.Token()
	if e != nil {
		return e
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			if e != nil {
				return e
			}
			s, ok := k.(string)
			if !ok || seen[s] {
				return errValidation
			}
			seen[s] = true
			if e = uniqueJSONDepth(d, depth+1); e != nil {
				return e
			}
		}
		x, e := d.Token()
		if e != nil || x != json.Delim('}') {
			return errValidation
		}
	case '[':
		for d.More() {
			if e = uniqueJSONDepth(d, depth+1); e != nil {
				return e
			}
		}
		x, e := d.Token()
		if e != nil || x != json.Delim(']') {
			return errValidation
		}
	default:
		return errValidation
	}
	return nil
}
func (s *Service) transport(c *fiber.Ctx) error {
	noStore(c)
	// Browser management SDK use and credential-bearing URL/cookie fallbacks are never supported.
	if c.Get("Origin") != "" || c.Get("Cookie") != "" || c.Get("X-API-Key") != "" || len(c.Queries()) != 0 {
		return writeErr(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
	}
	return c.Next()
}

// Require verifies project binding and explicit scopes for each request. It never accepts runtime auth.
func (s *Service) Require(scopes ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		noStore(c)
		if c.Get("Origin") != "" || c.Get("Cookie") != "" || c.Get("X-API-Key") != "" || c.Query("api_key") != "" || c.Query("access_token") != "" || c.Query("token") != "" {
			return s.reject(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer smg_") || len(strings.TrimPrefix(h, "Bearer ")) > 128 || strings.ContainsAny(strings.TrimPrefix(h, "Bearer "), " \t\r\n") {
			return s.reject(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		if e := s.limited(c.UserContext(), "management-auth", c.IP(), 300, time.Minute); e != nil {
			return writeErr(c, e)
		}
		g, e := s.authenticate(c.UserContext(), strings.TrimPrefix(h, "Bearer "), c.IP())
		if e != nil {
			return s.reject(c, e)
		}
		c.Locals(subjectKey, g)
		if raw := c.Params("projectId"); raw != "" {
			pid, e := uuid.Parse(raw)
			if e != nil || pid != g.ProjectID {
				return s.reject(c, fail(403, "PROJECT_SCOPE_DENIED"))
			}
		}
		if !subset(scopes, g.Scopes) {
			return s.reject(c, fail(403, "INSUFFICIENT_SCOPE"))
		}
		if e = s.limited(c.UserContext(), "grant-read", g.ID.String(), 120, time.Minute); e != nil {
			return s.reject(c, e)
		}
		if e = s.limited(c.UserContext(), "project-read", g.ProjectID.String(), 300, time.Minute); e != nil {
			return s.reject(c, e)
		}
		c.Locals(subjectKey, g)
		return c.Next()
	}
}
func (s *Service) RequireProject(scopes ...string) fiber.Handler { return s.Require(scopes...) }
func (s *Service) owner(recent bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		noStore(c)
		pid, e := uuid.Parse(c.Params("projectId"))
		if e != nil {
			return writeErr(c, fail(404, "RESOURCE_NOT_FOUND"))
		}
		actor, ok := c.Locals("admin_id").(uuid.UUID)
		if !ok || actor == uuid.Nil {
			return writeErr(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		version, ok := c.Locals("admin_session_version").(int64)
		if !ok {
			return writeErr(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		if !middleware.BrowserOriginAllowed(c, c.Get("Cookie") != "") {
			return writeErr(c, fail(403, "ORIGIN_DENIED"))
		}
		if recent {
			token := c.Cookies(middleware.DashboardCookieName())
			if h := c.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				token = strings.TrimPrefix(h, "Bearer ")
			}
			claims, e := pkgauth.ValidateToken(token, s.opt.JWTSecret)
			if e != nil || claims.AdminID != actor || claims.IssuedAt == nil || claims.TokenType != "access" || claims.SessionVersion != version || s.now().Before(claims.IssuedAt.Time) || s.now().Sub(claims.IssuedAt.Time) > 5*time.Minute {
				return writeErr(c, fail(403, "REAUTHENTICATION_REQUIRED"))
			}
		}
		if e = s.opt.CurrentOwner(c.UserContext(), pid, actor, version); e != nil {
			return writeErr(c, fail(404, "RESOURCE_NOT_FOUND"))
		}
		c.Locals("management_owner_project", pid)
		return c.Next()
	}
}
func ownerIDs(c *fiber.Ctx) (uuid.UUID, uuid.UUID, int64) {
	return c.Locals("management_owner_project").(uuid.UUID), c.Locals("admin_id").(uuid.UUID), c.Locals("admin_session_version").(int64)
}

// Owner is reused for plan confirmations in the configuration coordinator.
func (s *Service) Owner(recent bool) fiber.Handler { return s.owner(recent) }
func (s *Service) Register(root fiber.Router, dashboard fiber.Router) {
	b := root.Group("/v1/management")
	b.Post("/authorizations", s.transport, func(c *fiber.Ctx) error {
		var r StartRequest
		if e := strictBody(c, &r); e != nil {
			return writeErr(c, e)
		}
		out, e := s.Start(c.UserContext(), r, c.IP(), requestID(c))
		if e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 202, "authorization pending", out)
	})
	b.Post("/token", s.transport, func(c *fiber.Ctx) error {
		var r TokenRequest
		if e := strictBody(c, &r); e != nil {
			return writeErr(c, e)
		}
		out, e := s.Token(c.UserContext(), r, c.IP(), requestID(c))
		if e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 200, "management authorization granted", out)
	})
	b.Post("/revoke", s.transport, s.selfRevoke)

	d := dashboard.Group("/projects/:projectId/management", middleware.JWTProtected(s.opt.JWTSecret))
	s.registerAuthorizationView(d)
	d.Post("/authorizations/:id/confirm", s.owner(true), func(c *fiber.Ctx) error {
		pid, actor, version := ownerIDs(c)
		if e := s.limited(c.UserContext(), "owner-write", actor.String(), 10, time.Minute); e != nil {
			return writeErr(c, e)
		}
		id, e := uuid.Parse(c.Params("id"))
		if e != nil {
			return writeErr(c, errValidation)
		}
		var r ConfirmRequest
		if e = strictBody(c, &r); e != nil {
			return writeErr(c, e)
		}
		if e = s.Confirm(c.UserContext(), pid, actor, id, version, r, requestID(c)); e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 200, "authorization decision recorded", fiber.Map{"authorization_id": id, "state": map[string]string{"approve": "approved", "deny": "denied"}[r.Decision]})
	})
	d.Get("/grants", s.owner(false), s.listGrants)
	d.Delete("/grants/:id", s.owner(true), s.revokeHandler(false))
	d.Get("/principals", s.owner(false), s.listPrincipals)
	d.Post("/principals", s.owner(true), func(c *fiber.Ctx) error {
		pid, actor, version := ownerIDs(c)
		if e := s.limited(c.UserContext(), "principal-create", actor.String(), 5, time.Minute); e != nil {
			return writeErr(c, e)
		}
		var r PrincipalRequest
		if e := strictBody(c, &r); e != nil {
			return writeErr(c, e)
		}
		p, e := s.CreatePrincipal(c.UserContext(), pid, actor, version, r, requestID(c))
		if e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 201, "principal created; store secret securely", p)
	})
	d.Delete("/principals/:id", s.owner(true), s.revokeHandler(true))
}
func (s *Service) revokeHandler(principal bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pid, actor, _ := ownerIDs(c)
		if len(c.Body()) != 0 {
			return writeErr(c, errValidation)
		}
		if e := s.limited(c.UserContext(), "owner-write", actor.String(), 10, time.Minute); e != nil {
			return writeErr(c, e)
		}
		id, e := uuid.Parse(c.Params("id"))
		if e != nil {
			return writeErr(c, errValidation)
		}
		if e = s.Revoke(c.UserContext(), pid, actor, id, principal, requestID(c)); e != nil {
			return writeErr(c, e)
		}
		return response.Success(c, 200, "revoked", fiber.Map{"id": id})
	}
}

// Signed cursors are tied to project and inventory kind; no caller-controlled SQL.
func (s *Service) cursor(pid uuid.UUID, kind string, id uuid.UUID) string {
	raw := pid.String() + ":" + kind + ":" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw)) + "." + s.hash("cursor", raw)
}
func (s *Service) page(c *fiber.Ctx, pid uuid.UUID, kind string) (uuid.UUID, int, error) {
	limit := 50
	if v := c.Query("limit"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 || n > 100 {
			return uuid.Nil, 0, errValidation
		}
		limit = n
	}
	raw := c.Query("cursor")
	if raw == "" {
		return uuid.Nil, limit, nil
	}
	p := strings.Split(raw, ".")
	if len(p) != 2 {
		return uuid.Nil, 0, errValidation
	}
	data, e := base64.RawURLEncoding.DecodeString(p[0])
	if e != nil {
		return uuid.Nil, 0, errValidation
	}
	expected := s.hash("cursor", string(data))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(p[1])) != 1 {
		return uuid.Nil, 0, errValidation
	}
	bits := strings.Split(string(data), ":")
	if len(bits) != 3 || bits[0] != pid.String() || bits[1] != kind {
		return uuid.Nil, 0, errValidation
	}
	id, e := uuid.Parse(bits[2])
	return id, limit, e
}
func (s *Service) inventoryLimit(c *fiber.Ctx, actor uuid.UUID) error {
	return s.limited(c.UserContext(), "owner-read", actor.String(), 60, time.Minute)
}
func (s *Service) listGrants(c *fiber.Ctx) error {
	pid, actor, _ := ownerIDs(c)
	if e := s.inventoryLimit(c, actor); e != nil {
		return writeErr(c, e)
	}
	after, limit, e := s.page(c, pid, "grants")
	if e != nil {
		return writeErr(c, errValidation)
	}
	rows, e := s.db.QueryContext(c.UserContext(), `SELECT id,project_id,actor_id,principal_id,scopes,client_label,expires_at,created_at,revoked_at FROM management_grants WHERE project_id=$1 AND audience=$2 AND id>$3 ORDER BY id LIMIT $4`, pid, s.opt.Audience, after, limit+1)
	if e != nil {
		return writeErr(c, e)
	}
	defer rows.Close()
	items := []Grant{}
	var next any
	for rows.Next() {
		var g Grant
		var raw []byte
		if e = rows.Scan(&g.ID, &g.ProjectID, &g.ActorID, &g.PrincipalID, &raw, &g.ClientLabel, &g.ExpiresAt, &g.CreatedAt, &g.RevokedAt); e != nil {
			return writeErr(c, e)
		}
		if e = json.Unmarshal(raw, &g.Scopes); e != nil {
			return writeErr(c, e)
		}
		if len(items) == limit {
			next = s.cursor(pid, "grants", items[len(items)-1].ID)
			break
		}
		items = append(items, g)
	}
	if e = rows.Err(); e != nil {
		return writeErr(c, e)
	}
	return response.Success(c, 200, "management grants", fiber.Map{"items": items, "next_cursor": next})
}
func (s *Service) listPrincipals(c *fiber.Ctx) error {
	pid, actor, _ := ownerIDs(c)
	if e := s.inventoryLimit(c, actor); e != nil {
		return writeErr(c, e)
	}
	after, limit, e := s.page(c, pid, "principals")
	if e != nil {
		return writeErr(c, errValidation)
	}
	rows, e := s.db.QueryContext(c.UserContext(), `SELECT id,project_id,name,scopes,allowed_ips,expires_at,created_at,revoked_at FROM management_principals WHERE project_id=$1 AND audience=$2 AND id>$3 ORDER BY id LIMIT $4`, pid, s.opt.Audience, after, limit+1)
	if e != nil {
		return writeErr(c, e)
	}
	defer rows.Close()
	items := []Principal{}
	var next any
	for rows.Next() {
		var p Principal
		var raw, ips []byte
		if e = rows.Scan(&p.ID, &p.ProjectID, &p.Name, &raw, &ips, &p.ExpiresAt, &p.CreatedAt, &p.RevokedAt); e != nil {
			return writeErr(c, e)
		}
		if json.Unmarshal(raw, &p.Scopes) != nil || json.Unmarshal(ips, &p.SourceRestrictions.AllowedIPs) != nil {
			return writeErr(c, errors.New("invalid principal record"))
		}
		if len(items) == limit {
			next = s.cursor(pid, "principals", items[len(items)-1].ID)
			break
		}
		items = append(items, p)
	}
	if e = rows.Err(); e != nil {
		return writeErr(c, e)
	}
	return response.Success(c, 200, "management principals", fiber.Map{"items": items, "next_cursor": next})
}

// VerificationURL validates a first-party URL before tooling opens it.
func VerificationURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

// Denial audit is metadata-only and best effort; a failed lookup still fails closed.
func (s *Service) reject(c *fiber.Ctx, err error) error {
	if s.db != nil && s.db.DB != nil {
		g, _ := SubjectFrom(c)
		_ = audit(c.UserContext(), s.db, g.ProjectID, g.ActorID, uuid.New(), "request.denied", requestID(c))
	}
	return writeErr(c, err)
}

// Possession permits revocation of this exact token only, including repeated/expired revocation.
// No principal, dashboard, runtime or project-policy credential can revoke through this route.
func (s *Service) selfRevoke(c *fiber.Ctx) error {
	if len(c.Body()) != 0 {
		return writeErr(c, errValidation)
	}
	h := c.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return s.reject(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
	}
	raw := strings.TrimPrefix(h, "Bearer ")
	if len(raw) > 128 || !strings.HasPrefix(raw, "smg_") || strings.ContainsAny(raw, " \t\r\n") {
		return s.reject(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
	}
	var id, pid, actor uuid.UUID
	e := s.db.QueryRowContext(c.UserContext(), `SELECT id,project_id,actor_id FROM management_grants WHERE token_hash=$1 AND audience=$2 AND origin='external' AND dashboard_intent_id IS NULL`, s.hash("grant", raw), s.opt.Audience).Scan(&id, &pid, &actor)
	if e != nil {
		return s.reject(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
	}
	if e = s.limited(c.UserContext(), "revoke", id.String(), 10, time.Minute); e != nil {
		return writeErr(c, e)
	}
	if e = s.Revoke(c.UserContext(), pid, actor, id, false, requestID(c)); e != nil {
		return writeErr(c, e)
	}
	return c.SendStatus(204)
}
