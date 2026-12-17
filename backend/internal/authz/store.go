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
	{Name: "authz_003_configuration_revisions", SQL: `
CREATE TABLE project_security_revisions (
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('policy','mode')),
 name TEXT NOT NULL, revision BIGINT NOT NULL CHECK(revision>0),
 PRIMARY KEY(project_id,kind,name)
);
INSERT INTO project_security_revisions(project_id,kind,name,revision)
 SELECT project_id,'policy',name,version FROM project_policies;
INSERT INTO project_security_revisions(project_id,kind,name,revision)
 SELECT project_id,'mode',service,1 FROM project_security_settings;
`},
}

// Store persists project policies and enforcement modes.
type Store struct {
	db               *database.DB
	hooksMu          sync.RWMutex
	mutationHook     func(context.Context, *sql.Tx, uuid.UUID) error
	mutationRecorder func(context.Context, *sql.Tx, uuid.UUID, func() error) error
	policyValidator  func(context.Context, *sql.Tx, uuid.UUID, string, any) error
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
	// Bind each visible expression (including a reset default) to its durable
	// revision in one statement snapshot, even if another writer is active.
	rows, err := s.db.QueryContext(ctx, `SELECT n.name, p.expression, COALESCE(r.revision,0)
		FROM unnest($2::text[]) WITH ORDINALITY AS n(name,position)
		LEFT JOIN project_policies p ON p.project_id=$1 AND p.name=n.name
		LEFT JOIN project_security_revisions r ON r.project_id=$1 AND r.kind='policy' AND r.name=n.name
		ORDER BY n.position`, projectID, PolicyNames())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PolicyView, 0, len(Defaults))
	for rows.Next() {
		var policy PolicyView
		var raw []byte
		if err := rows.Scan(&policy.Name, &raw, &policy.Version); err != nil {
			return nil, err
		}
		if raw == nil {
			policy.IsDefault = true
			policy.Expression = Defaults[policy.Name]
		} else if err := json.Unmarshal(raw, &policy.Expression); err != nil {
			return nil, err
		}
		out = append(out, policy)
	}
	return out, rows.Err()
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

// ErrVersionConflict identifies a stale resource revision (including reset/recreate).
var ErrVersionConflict = errors.New("security configuration version conflict")
var ErrPolicyValidatorUnavailable = errors.New("transactional policy graph validation unavailable")

// SetMutationHook installs the shared configuration-head/audit adapter for legacy dashboard writes.
// The hook runs under the project graph lock, in the same transaction, before resource row locks.
func (s *Store) SetMutationHook(fn func(context.Context, *sql.Tx, uuid.UUID) error) {
	s.hooksMu.Lock()
	s.mutationHook = fn
	s.hooksMu.Unlock()
}

// SetMutationRecorder wraps legacy writes with same-transaction audit/snapshots.
// Configured at startup; the Tx APIs remain coordinator-owned and do not recurse.
func (s *Store) SetMutationRecorder(fn func(context.Context, *sql.Tx, uuid.UUID, func() error) error) {
	s.hooksMu.Lock()
	s.mutationRecorder = fn
	s.hooksMu.Unlock()
}

// SetPolicyValidator validates the complete prospective graph under the project lock.
// The callback must replace name's current expression with expr, not merely add expr to it.
func (s *Store) SetPolicyValidator(fn func(context.Context, *sql.Tx, uuid.UUID, string, any) error) {
	s.hooksMu.Lock()
	s.policyValidator = fn
	s.hooksMu.Unlock()
}

type mutationContextKey struct{}
type Mutation struct{ Actor, Action, Name string }

func MutationDetails(ctx context.Context) (Mutation, bool) {
	v, ok := ctx.Value(mutationContextKey{}).(Mutation)
	return v, ok
}

// WithMutationDetails carries server-assigned attribution, never client authority.
func WithMutationDetails(ctx context.Context, actor, action, name string) context.Context {
	return mutationContext(ctx, actor, action, name)
}
func mutationContext(ctx context.Context, actor, action, name string) context.Context {
	return context.WithValue(ctx, mutationContextKey{}, Mutation{actor, action, name})
}

// LockPolicyProject uses the same key as rule/configuration graph writers.
func LockPolicyProject(ctx context.Context, tx *sql.Tx, projectID uuid.UUID) error {
	if tx == nil {
		return errors.New("transaction required")
	}
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "superso:project-graph:"+projectID.String())
	return err
}
func (s *Store) inMutation(ctx context.Context, pid uuid.UUID, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = LockPolicyProject(ctx, tx, pid); err != nil {
		return err
	}
	s.hooksMu.RLock()
	hook := s.mutationHook
	recorder := s.mutationRecorder
	s.hooksMu.RUnlock()
	if hook != nil {
		if err = hook(ctx, tx, pid); err != nil {
			return err
		}
	}
	if recorder != nil {
		err = recorder(ctx, tx, pid, func() error { return fn(tx) })
	} else {
		err = fn(tx)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
func validPolicy(name string, expr any) (*Expr, error) {
	if _, ok := Defaults[name]; !ok {
		return nil, ErrUnknownPolicy
	}
	e, err := Parse(expr)
	if err != nil {
		return nil, err
	}
	if e.UsesOwnership() {
		return nil, fmt.Errorf("%w: owner/owner_field have no meaning for %s", ErrInvalid, name)
	}
	return e, nil
}
func (s *Store) validatePolicyTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, name string, expr any, e *Expr) error {
	s.hooksMu.RLock()
	validator := s.policyValidator
	s.hooksMu.RUnlock()
	if validator != nil {
		return validator(ctx, tx, pid, name, expr)
	}
	if len(e.RoleCollections()) > 0 {
		return ErrPolicyValidatorUnavailable
	}
	return nil
}
func securityVersion(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, pid uuid.UUID, kind, name string) (int64, error) {
	var v int64
	err := q.QueryRowContext(ctx, `SELECT revision FROM project_security_revisions WHERE project_id=$1 AND kind=$2 AND name=$3`, pid, kind, name).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}
func bumpSecurityVersion(ctx context.Context, tx *sql.Tx, pid uuid.UUID, kind, name string, current int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO project_security_revisions(project_id,kind,name,revision) VALUES($1,$2,$3,$4) ON CONFLICT(project_id,kind,name) DO UPDATE SET revision=EXCLUDED.revision`, pid, kind, name, current+1)
	return err
}
func (s *Store) PolicyVersion(ctx context.Context, pid uuid.UUID, name string) (int64, error) {
	if _, ok := Defaults[name]; !ok {
		return 0, ErrUnknownPolicy
	}
	return securityVersion(ctx, s.db, pid, "policy", name)
}
func (s *Store) ModeVersion(ctx context.Context, pid uuid.UUID, service string) (int64, error) {
	if err := validMode(service, ModeEnforced); err != nil {
		return 0, err
	}
	return securityVersion(ctx, s.db, pid, "mode", service)
}
func (s *Store) PolicyVersionTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, name string) (int64, error) {
	if _, ok := Defaults[name]; !ok {
		return 0, ErrUnknownPolicy
	}
	return securityVersion(ctx, tx, pid, "policy", name)
}
func (s *Store) ModeVersionTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, service string) (int64, error) {
	if err := validMode(service, ModeEnforced); err != nil {
		return 0, err
	}
	return securityVersion(ctx, tx, pid, "mode", service)
}

// Legacy setters preserve signatures; managed callers use Tx variants and own their single head/audit update.
func (s *Store) SetPolicy(ctx context.Context, pid uuid.UUID, name string, expr interface{}, actor string) error {
	return s.SetPolicyCAS(ctx, pid, name, expr, actor, nil)
}
func (s *Store) SetPolicyCAS(ctx context.Context, pid uuid.UUID, name string, expr interface{}, actor string, expected *int64) error {
	if _, err := validPolicy(name, expr); err != nil {
		return err
	}
	ctx = mutationContext(ctx, actor, "policy.update", name)
	return s.inMutation(ctx, pid, func(tx *sql.Tx) error { return s.SetPolicyTx(ctx, tx, pid, name, expr, actor, expected) })
}
func (s *Store) SetPolicyTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, name string, expr interface{}, actor string, expected *int64) error {
	e, err := validPolicy(name, expr)
	if err != nil {
		return err
	}
	if err = LockPolicyProject(ctx, tx, pid); err != nil {
		return err
	}
	current, err := securityVersion(ctx, tx, pid, "policy", name)
	if err != nil {
		return err
	}
	if expected != nil && *expected != current {
		return ErrVersionConflict
	}
	if err = s.validatePolicyTx(ctx, tx, pid, name, expr, e); err != nil {
		return err
	}
	raw, err := json.Marshal(expr)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_policies(project_id,name,expression,updated_by,version) VALUES($1,$2,$3,$4,$5) ON CONFLICT(project_id,name) DO UPDATE SET expression=EXCLUDED.expression,updated_by=EXCLUDED.updated_by,version=EXCLUDED.version,updated_at=NOW()`, pid, name, raw, actor, current+1)
	if err != nil {
		return err
	}
	return bumpSecurityVersion(ctx, tx, pid, "policy", name, current)
}
func (s *Store) DeletePolicy(ctx context.Context, pid uuid.UUID, name string) error {
	return s.DeletePolicyCAS(ctx, pid, name, nil)
}
func (s *Store) DeletePolicyCAS(ctx context.Context, pid uuid.UUID, name string, expected *int64, actor ...string) error {
	if _, ok := Defaults[name]; !ok {
		return ErrUnknownPolicy
	}
	who := ""
	if len(actor) > 0 {
		who = actor[0]
	}
	ctx = mutationContext(ctx, who, "policy.reset", name)
	return s.inMutation(ctx, pid, func(tx *sql.Tx) error { return s.DeletePolicyTx(ctx, tx, pid, name, expected) })
}
func (s *Store) DeletePolicyTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, name string, expected *int64) error {
	def, ok := Defaults[name]
	if !ok {
		return ErrUnknownPolicy
	}
	if err := LockPolicyProject(ctx, tx, pid); err != nil {
		return err
	}
	current, err := securityVersion(ctx, tx, pid, "policy", name)
	if err != nil {
		return err
	}
	if expected != nil && *expected != current {
		return ErrVersionConflict
	}
	e, err := validPolicy(name, def)
	if err != nil {
		return err
	}
	if err = s.validatePolicyTx(ctx, tx, pid, name, def, e); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM project_policies WHERE project_id=$1 AND name=$2`, pid, name); err != nil {
		return err
	}
	return bumpSecurityVersion(ctx, tx, pid, "policy", name, current)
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

// VersionedMode pairs the visible mode with the revision required for an owner edit.
type VersionedMode struct {
	Mode    string `json:"mode"`
	Version int64  `json:"version,string"`
}

func (s *Store) VersionedModes(ctx context.Context, pid uuid.UUID) (map[string]VersionedMode, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT n.service, COALESCE(m.mode,'enforced'), COALESCE(r.revision,0)
		FROM unnest($2::text[]) AS n(service)
		LEFT JOIN project_security_settings m ON m.project_id=$1 AND m.service=n.service
		LEFT JOIN project_security_revisions r ON r.project_id=$1 AND r.kind='mode' AND r.name=n.service`,
		pid, []string{ServiceNotifications, ServiceStorage, ServiceAI})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]VersionedMode, 3)
	for rows.Next() {
		var service string
		var view VersionedMode
		if err := rows.Scan(&service, &view.Mode, &view.Version); err != nil {
			return nil, err
		}
		out[service] = view
	}
	return out, rows.Err()
}

func validMode(service, mode string) error {
	switch service {
	case ServiceNotifications, ServiceStorage, ServiceAI:
	default:
		return fmt.Errorf("unknown service %q", service)
	}
	if mode != ModeEnforced && mode != ModeReportOnly {
		return fmt.Errorf("unknown mode %q", mode)
	}
	return nil
}

// SetMode switches only the three existing services, retaining no-row=enforced behavior.
func (s *Store) SetMode(ctx context.Context, pid uuid.UUID, service, mode string) error {
	return s.SetModeCAS(ctx, pid, service, mode, nil)
}
func (s *Store) SetModeCAS(ctx context.Context, pid uuid.UUID, service, mode string, expected *int64, actor ...string) error {
	if err := validMode(service, mode); err != nil {
		return err
	}
	who := ""
	if len(actor) > 0 {
		who = actor[0]
	}
	ctx = mutationContext(ctx, who, "enforcement.update", service)
	return s.inMutation(ctx, pid, func(tx *sql.Tx) error { return s.SetModeTx(ctx, tx, pid, service, mode, expected) })
}
func (s *Store) SetModeTx(ctx context.Context, tx *sql.Tx, pid uuid.UUID, service, mode string, expected *int64) error {
	if err := validMode(service, mode); err != nil {
		return err
	}
	if err := LockPolicyProject(ctx, tx, pid); err != nil {
		return err
	}
	current, err := securityVersion(ctx, tx, pid, "mode", service)
	if err != nil {
		return err
	}
	if expected != nil && *expected != current {
		return ErrVersionConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_security_settings(project_id,service,mode,enforced_at) VALUES($1,$2,$3,CASE WHEN $3='enforced' THEN NOW() END) ON CONFLICT(project_id,service) DO UPDATE SET mode=EXCLUDED.mode,enforced_at=CASE WHEN EXCLUDED.mode='enforced' THEN COALESCE(project_security_settings.enforced_at,NOW()) ELSE NULL END,updated_at=NOW()`, pid, service, mode)
	if err != nil {
		return err
	}
	return bumpSecurityVersion(ctx, tx, pid, "mode", service, current)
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
		// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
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
