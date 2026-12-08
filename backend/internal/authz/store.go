package authz

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
)

// Named service policies (project_policies). Core defines the names of the
// operations it protects, never the roles that satisfy them.
const (
	PolicyUsersRead         = "users.read"
	PolicyUsersCreate       = "users.create"
	PolicyUsersUpdate       = "users.update"
	PolicyUsersDisable      = "users.disable"
	PolicyUsersDelete       = "users.delete"
	PolicyNotificationsSend = "notifications.send"
	PolicyStorageManage     = "storage.manage"
	PolicyStorageWrite      = "storage.write"
	PolicyAIChat            = "ai.chat"
	PolicyDatabaseManage    = "database.manage"
	PolicyPaymentsMerchant  = "payments.merchant"
)

// Services with an enforcement mode.
const (
	ServiceNotifications = "notifications"
	ServiceStorage       = "storage"
	ServiceAI            = "ai"
)

// Enforcement modes.
const (
	ModeEnforced   = "enforced"
	ModeReportOnly = "report_only"
)

// Defaults apply when a project has not set a policy: deny, except AI chat
// (any signed-in user) and storage writes (any signed-in user).
var Defaults = map[string]interface{}{
	PolicyUsersRead:         false,
	PolicyUsersCreate:       false,
	PolicyUsersUpdate:       false,
	PolicyUsersDisable:      false,
	PolicyUsersDelete:       false,
	PolicyNotificationsSend: false,
	PolicyStorageManage:     false,
	PolicyStorageWrite:      "auth",
	PolicyAIChat:            "auth",
	PolicyDatabaseManage:    false,
	PolicyPaymentsMerchant:  false,
}

// PolicyService maps a policy name to its service for the enforcement
// mode ("" = always enforced).
func PolicyService(name string) string {
	switch {
	case strings.HasPrefix(name, "notifications."):
		return ServiceNotifications
	case strings.HasPrefix(name, "storage."):
		return ServiceStorage
	case strings.HasPrefix(name, "ai."):
		return ServiceAI
	}
	return ""
}

// ErrUnknownPolicy reports a policy name Core does not define.
var ErrUnknownPolicy = errors.New("unknown policy name")

// Migrations (C1/C2 of the plan): additive. Existing projects start in
// report-only mode for the services whose public-key behaviour changes;
// projects created later have no row and are enforced.
var Migrations = []migrations.Migration{
	{Name: "authz_001_policies", SQL: `
CREATE TABLE IF NOT EXISTS project_policies (
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  expression JSONB NOT NULL,
  version    INT NOT NULL DEFAULT 1,
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (project_id, name)
);
CREATE TABLE IF NOT EXISTS project_security_settings (
  project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  service     TEXT NOT NULL,
  mode        TEXT NOT NULL CHECK (mode IN ('report_only','enforced')),
  enforced_at TIMESTAMPTZ,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (project_id, service)
);
INSERT INTO project_security_settings (project_id, service, mode)
SELECT p.id, s.service, 'report_only'
FROM projects p CROSS JOIN (VALUES ('notifications'), ('storage'), ('ai')) AS s(service)
ON CONFLICT (project_id, service) DO NOTHING;
`},
	// Daily would-deny counters for report-only mode (owner evidence before
	// switching a service to enforced). Counts only, no request data.
	{Name: "authz_002_would_deny", SQL: `
CREATE TABLE IF NOT EXISTS project_policy_would_deny (
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  policy     TEXT NOT NULL,
  day        DATE NOT NULL,
  count      BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (project_id, policy, day)
);
`},
}

// Store persists project policies and enforcement modes.
type Store struct {
	db *database.DB
}

// NewStore returns a Store.
func NewStore(db *database.DB) *Store { return &Store{db: db} }

// Policy returns the project's expression for name, or the default.
func (s *Store) Policy(ctx context.Context, projectID uuid.UUID, name string) (interface{}, error) {
	def, known := Defaults[name]
	if !known {
		return nil, ErrUnknownPolicy
	}
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT expression FROM project_policies WHERE project_id = $1 AND name = $2`, projectID, name).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	if err != nil {
		return nil, err
	}
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// PolicyView is one policy as shown to the owner.
type PolicyView struct {
	Name       string      `json:"name"`
	Expression interface{} `json:"expression"`
	IsDefault  bool        `json:"is_default"`
	Version    int         `json:"version"`
}

// Policies returns every known policy (set or default).
func (s *Store) Policies(ctx context.Context, projectID uuid.UUID) ([]PolicyView, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, expression, version FROM project_policies WHERE project_id = $1`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]PolicyView{}
	for rows.Next() {
		var name string
		var raw []byte
		var ver int
		if err := rows.Scan(&name, &raw, &ver); err != nil {
			return nil, err
		}
		var v interface{}
		_ = json.Unmarshal(raw, &v)
		set[name] = PolicyView{Name: name, Expression: v, Version: ver}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]PolicyView, 0, len(Defaults))
	for _, name := range PolicyNames() {
		if v, ok := set[name]; ok {
			out = append(out, v)
		} else {
			out = append(out, PolicyView{Name: name, Expression: Defaults[name], IsDefault: true})
		}
	}
	return out, nil
}

// Expressions returns the project's stored service-policy expressions
// (defaults contain no role references, so they are omitted).
func (s *Store) Expressions(ctx context.Context, projectID uuid.UUID) ([]interface{}, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT expression FROM project_policies WHERE project_id = $1`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []interface{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var v interface{}
		if json.Unmarshal(raw, &v) == nil {
			out = append(out, v)
		}
	}
	return out, rows.Err()
}

// PolicyNames lists the known policies in a stable order.
func PolicyNames() []string {
	return []string{
		PolicyUsersRead, PolicyUsersCreate, PolicyUsersUpdate, PolicyUsersDisable, PolicyUsersDelete,
		PolicyNotificationsSend, PolicyStorageWrite, PolicyStorageManage, PolicyAIChat,
		PolicyDatabaseManage, PolicyPaymentsMerchant,
	}
}

// SetPolicy validates and stores an expression. Ownership forms are
// rejected: service policies have no resource document.
func (s *Store) SetPolicy(ctx context.Context, projectID uuid.UUID, name string, expr interface{}, updatedBy string) error {
	if _, known := Defaults[name]; !known {
		return ErrUnknownPolicy
	}
	e, err := Parse(expr)
	if err != nil {
		return err
	}
	if e.UsesOwnership() {
		return fmt.Errorf("%w: owner/owner_field have no meaning for %s", ErrInvalid, name)
	}
	raw, err := json.Marshal(expr)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO project_policies (project_id, name, expression, updated_by) VALUES ($1,$2,$3,$4)
		ON CONFLICT (project_id, name) DO UPDATE SET expression = EXCLUDED.expression, version = project_policies.version + 1,
		updated_by = EXCLUDED.updated_by, updated_at = NOW()`, projectID, name, raw, updatedBy)
	return err
}

// DeletePolicy restores the default.
func (s *Store) DeletePolicy(ctx context.Context, projectID uuid.UUID, name string) error {
	if _, known := Defaults[name]; !known {
		return ErrUnknownPolicy
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM project_policies WHERE project_id = $1 AND name = $2`, projectID, name)
	return err
}

// Mode returns the enforcement mode of a service (no row = enforced).
func (s *Store) Mode(ctx context.Context, projectID uuid.UUID, service string) (string, error) {
	if service == "" {
		return ModeEnforced, nil
	}
	var mode string
	err := s.db.QueryRowContext(ctx, `SELECT mode FROM project_security_settings WHERE project_id = $1 AND service = $2`, projectID, service).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return ModeEnforced, nil
	}
	if err != nil {
		return "", err
	}
	return mode, nil
}

// Modes returns the mode of every service with a transition.
func (s *Store) Modes(ctx context.Context, projectID uuid.UUID) (map[string]string, error) {
	out := map[string]string{}
	for _, svc := range []string{ServiceNotifications, ServiceStorage, ServiceAI} {
		m, err := s.Mode(ctx, projectID, svc)
		if err != nil {
			return nil, err
		}
		out[svc] = m
	}
	return out, nil
}

// SetMode switches a service between report-only and enforced.
func (s *Store) SetMode(ctx context.Context, projectID uuid.UUID, service, mode string) error {
	switch service {
	case ServiceNotifications, ServiceStorage, ServiceAI:
	default:
		return fmt.Errorf("unknown service %q", service)
	}
	if mode != ModeEnforced && mode != ModeReportOnly {
		return fmt.Errorf("unknown mode %q", mode)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO project_security_settings (project_id, service, mode, enforced_at) VALUES ($1,$2,$3, CASE WHEN $3 = 'enforced' THEN NOW() END)
		ON CONFLICT (project_id, service) DO UPDATE SET mode = EXCLUDED.mode,
		enforced_at = CASE WHEN EXCLUDED.mode = 'enforced' THEN COALESCE(project_security_settings.enforced_at, NOW()) ELSE NULL END,
		updated_at = NOW()`, projectID, service, mode)
	return err
}

// Decision is the outcome of a service policy check.
type Decision struct {
	Allowed    bool // the request may proceed
	PolicyDeny bool // the policy itself denied (Allowed may still be true in report-only)
	ReportOnly bool
}

// Checker evaluates named policies with role lookups.
type Checker struct {
	Store *Store
	Roles RoleSource
}

// Check evaluates policy name for the subject. Trusted callers are decided
// by the caller and never reach here. In report-only mode a denial is
// logged and the request proceeds.
func (c *Checker) Check(ctx context.Context, projectID uuid.UUID, name string, s Subject) (Decision, error) {
	raw, err := c.Store.Policy(ctx, projectID, name)
	if err != nil {
		return Decision{}, err
	}
	ok, err := NewEvaluator(c.Roles, projectID).Allow(ctx, MustParseOrDeny(raw), s, nil)
	if err != nil {
		slog.Warn("authz: policy evaluation error (denied)", "project_id", projectID, "policy", name, "error", err)
		ok = false
	}
	if ok {
		return Decision{Allowed: true}, nil
	}
	mode, merr := c.Store.Mode(ctx, projectID, PolicyService(name))
	if merr != nil {
		return Decision{}, merr
	}
	if mode == ModeReportOnly {
		slog.Warn("authz: policy would deny (report-only)", "project_id", projectID, "policy", name, "signed_in", s.UserID != "")
		c.Store.recordWouldDeny(ctx, projectID, name)
		return Decision{Allowed: true, PolicyDeny: true, ReportOnly: true}, nil
	}
	return Decision{PolicyDeny: true}, nil
}

// Would-deny counts are aggregated in memory and flushed in batches, so a
// flood of denied requests costs a map increment, not a contended row
// upsert per request (closure review M1). Counts are best effort: at most
// one flush interval is lost on a crash.
type wouldDenyKey struct {
	store     *Store
	projectID uuid.UUID
	policy    string
	day       string
}

const wouldDenyFlushEvery = 10 * time.Second

var wouldDenyBuf = struct {
	sync.Mutex
	m       map[wouldDenyKey]int64
	started bool
}{m: map[wouldDenyKey]int64{}}

// recordWouldDeny counts a report-only denial (best effort; never blocks).
func (s *Store) recordWouldDeny(_ context.Context, projectID uuid.UUID, policy string) {
	if s == nil || s.db == nil {
		return
	}
	k := wouldDenyKey{store: s, projectID: projectID, policy: policy, day: time.Now().UTC().Format("2006-01-02")}
	wouldDenyBuf.Lock()
	if len(wouldDenyBuf.m) < 100000 { // bound memory between flushes
		wouldDenyBuf.m[k]++
	}
	if !wouldDenyBuf.started {
		wouldDenyBuf.started = true
		go func() {
			for range time.Tick(wouldDenyFlushEvery) {
				FlushWouldDeny(context.Background())
			}
		}()
	}
	wouldDenyBuf.Unlock()
}

// FlushWouldDeny writes all buffered would-deny counts.
func FlushWouldDeny(ctx context.Context) { flushWouldDeny(ctx, nil) }

// flushWouldDeny writes buffered counts (only, when non-nil, the project's)
// with a detached, bounded context; failed entries go back to the buffer.
func flushWouldDeny(_ context.Context, only *uuid.UUID) {
	wouldDenyBuf.Lock()
	batch := map[wouldDenyKey]int64{}
	for k, n := range wouldDenyBuf.m {
		if only == nil || k.projectID == *only {
			batch[k] = n
			delete(wouldDenyBuf.m, k)
		}
	}
	wouldDenyBuf.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for k, n := range batch {
		if _, err := k.store.db.ExecContext(ctx, `INSERT INTO project_policy_would_deny (project_id, policy, day, count) VALUES ($1,$2,$3::date,$4)
			ON CONFLICT (project_id, policy, day) DO UPDATE SET count = project_policy_would_deny.count + EXCLUDED.count`, k.projectID, k.policy, k.day, n); err != nil {
			slog.Warn("authz: would-deny counter flush", "error", err)
			wouldDenyBuf.Lock()
			wouldDenyBuf.m[k] += n
			wouldDenyBuf.Unlock()
		}
	}
}

// RecordWouldDeny counts a report-only denial decided outside Checker (inbox
// and user-data guards).
func RecordWouldDeny(ctx context.Context, projectID uuid.UUID, policy string) {
	if c := Default(); c != nil {
		c.Store.recordWouldDeny(ctx, projectID, policy)
	}
}

// WouldDenyCount is one policy's report-only denials over a period.
type WouldDenyCount struct {
	Policy string `json:"policy"`
	Count  int64  `json:"count"`
}

// WouldDeny returns report-only denial counts per policy for the last days.
func (s *Store) WouldDeny(ctx context.Context, projectID uuid.UUID, days int) ([]WouldDenyCount, error) {
	if days <= 0 || days > 90 {
		days = 7
	}
	flushWouldDeny(ctx, &projectID)
	rows, err := s.db.QueryContext(ctx, `SELECT policy, SUM(count) FROM project_policy_would_deny
		WHERE project_id = $1 AND day > (NOW() AT TIME ZONE 'UTC')::date - $2::int GROUP BY policy ORDER BY policy`, projectID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WouldDenyCount{}
	for rows.Next() {
		var w WouldDenyCount
		if err := rows.Scan(&w.Policy, &w.Count); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
