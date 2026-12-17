package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

type Service struct {
	db             *database.DB
	adapter        Adapter
	authorize      Authorize
	cursorKey      []byte
	commitFence    CommitFence
	intentBindings DashboardIntentBindings
}

func New(db *database.DB, adapter Adapter, authorize Authorize) *Service {
	return &Service{db: db, adapter: adapter, authorize: authorize, cursorKey: newCursorKey()}
}
func (s *Service) access(ctx context.Context, a Actor, p uuid.UUID, scopes ...string) error {
	if internalIntent(a) {
		return intentDenied()
	}
	if err := a.check(p, scopes...); err != nil {
		return err
	}
	if s.authorize == nil {
		return fault(503, "MANAGEMENT_UNAVAILABLE")
	}
	if err := s.authorize(ctx, a); err != nil {
		return fault(401, "MANAGEMENT_REVOKED")
	}
	return nil
}
func (s *Service) begin(ctx context.Context) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}
func head(ctx context.Context, tx *sql.Tx, p uuid.UUID, lock bool) (int64, *uuid.UUID, error) {
	if lock {
		if err := LockProject(ctx, tx, p); err != nil {
			return 0, nil, err
		}
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO management_project_heads(project_id) VALUES($1) ON CONFLICT DO NOTHING", p)
	if err != nil {
		return 0, nil, err
	}
	q := "SELECT revision,active_operation FROM management_project_heads WHERE project_id=$1"
	if lock {
		q += " FOR UPDATE"
	}
	var rev int64
	var op uuid.NullUUID
	err = tx.QueryRowContext(ctx, q, p).Scan(&rev, &op)
	if err != nil {
		return 0, nil, err
	}
	if op.Valid {
		return rev, &op.UUID, nil
	}
	return rev, nil, nil
}
func audit(ctx context.Context, tx *sql.Tx, a Actor, event string, plan, op *uuid.UUID, before, after *int64, hash, requestID string, approvers ...uuid.UUID) error {
	var approver any
	if len(approvers) > 0 {
		approver = approvers[0]
	}
	result := "success"
	if strings.HasSuffix(event, ".failed") || strings.HasSuffix(event, ".recovery_required") || strings.HasSuffix(event, ".lease_expired") {
		result = "failure"
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO management_audit(id,project_id,actor_id,grant_id,approver_id,event,plan_id,operation_id,before_revision,after_revision,digest,request_id,result) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, uuid.New(), a.ProjectID, a.ActorID, a.GrantID, approver, event, plan, op, before, after, hash, requestID, result)
	return err
}

func needsScopes(commands []Command, a Actor) error {
	for _, c := range commands {
		for _, sc := range c.RequiredScopes {
			if !a.Has(sc) {
				return fault(403, "INSUFFICIENT_SCOPE")
			}
		}
	}
	return nil
}

// Scopes are derived by Core, never trusted from client-supplied command fields.
func normalizeCommands(commands []Command) ([]Command, error) {
	if len(commands) > 100 {
		return nil, fault(400, "VALIDATION_FAILED")
	}
	ids := map[string]bool{}
	out := make([]Command, 0, len(commands))
	for i, c := range commands {
		if c.ID == "" {
			c.ID = fmt.Sprintf("command-%d", i+1)
		}
		if len(c.ID) > 128 || ids[c.ID] {
			return nil, fault(400, "VALIDATION_FAILED")
		}
		ids[c.ID] = true
		method := strings.ToUpper(c.Method)
		parts := strings.Split(strings.Trim(c.Route, "/"), "/")
		if !strings.HasPrefix(c.Route, "/") || strings.ContainsAny(c.Route, "?#%\\") || strings.Contains(c.Route, "//") {
			return nil, fault(400, "VALIDATION_FAILED")
		}
		for _, v := range parts {
			if v == "" || v == "." || v == ".." {
				return nil, fault(400, "VALIDATION_FAILED")
			}
		}
		c.Method = method
		c.Risk = "sensitive"
		c.RequiredScopes = nil
		switch {
		case len(parts) >= 2 && parts[0] == "database" && parts[1] == "collections":
			if method == "POST" && len(parts) == 2 {
				c.RequiredScopes = []string{"collections.write"}
				c.Risk = "mutation"
			} else if method == "DELETE" && len(parts) == 3 {
				c.RequiredScopes = []string{"collections.write", "resources.delete"}
			} else if method == "POST" && len(parts) == 4 && parts[3] == "restore" {
				c.RequiredScopes = []string{"collections.write", "resources.delete"}
			}
		case len(parts) >= 2 && parts[0] == "database" && parts[1] == "rules":
			switch {
			case method == "POST" && len(parts) == 2:
				c.RequiredScopes = []string{"rules.write", "rules.deploy"}
				c.Risk = "mutation"
			case method == "PUT" && len(parts) == 4 && parts[3] == "draft":
				c.RequiredScopes = []string{"rules.write"}
				c.Risk = "mutation"
			case method == "POST" && len(parts) == 4 && parts[3] == "deploy":
				c.RequiredScopes = []string{"rules.deploy"}
			case method == "POST" && len(parts) == 4 && parts[3] == "rollback":
				c.RequiredScopes = []string{"rules.write", "rules.deploy"}
			case method == "DELETE" && len(parts) == 3:
				c.RequiredScopes = []string{"rules.write", "rules.deploy", "resources.delete"}
			}
		case len(parts) >= 2 && parts[0] == "database" && parts[1] == "indexes":
			switch {
			case method == "POST" && len(parts) == 2:
				c.RequiredScopes = []string{"indexes.write"}
				c.Risk = "mutation"
			case method == "DELETE" && len(parts) == 3:
				c.RequiredScopes = []string{"indexes.write", "resources.delete"}
			case method == "POST" && len(parts) == 4 && parts[3] == "rebuild":
				c.RequiredScopes = []string{"indexes.write"}
			case method == "PATCH" && len(parts) == 4 && parts[3] == "ttl":
				c.RequiredScopes = []string{"indexes.write", "resources.delete"}
			}
		case len(parts) == 2 && parts[0] == "policies" && (method == "PUT" || method == "DELETE"):
			c.RequiredScopes = []string{"policies.write"}
			if method == "DELETE" {
				c.RequiredScopes = append(c.RequiredScopes, "resources.delete")
			}
		case len(parts) == 2 && parts[0] == "security" && parts[1] == "enforcement" && method == "PUT":
			c.RequiredScopes = []string{"security.write"}
		}
		if len(c.RequiredScopes) == 0 {
			return nil, fault(422, "CAPABILITY_UNSUPPORTED")
		}
		// Validate resource IDs before persisting a route; policy names are Core allowlisted by adapter.
		if len(parts) >= 3 && parts[0] == "database" {
			if parts[1] == "rules" && parts[2] == "default" {
			} else if _, e := uuid.Parse(parts[2]); e != nil {
				return nil, fault(400, "VALIDATION_FAILED")
			}
		}
		if len(c.Spec) == 0 {
			c.Spec = json.RawMessage(`{}`)
		}
		raw, e := canonical(c.Spec)
		if e != nil {
			return nil, e
		}
		c.Spec = raw
		// TTL activation and even paused TTL creation have explicit deletion authority.
		if parts[0] == "database" && parts[1] == "indexes" && method == "POST" && len(parts) == 2 {
			var v struct {
				IndexType string `json:"index_type"`
			}
			_ = json.Unmarshal(c.Spec, &v)
			if v.IndexType == "ttl" {
				c.RequiredScopes = append(c.RequiredScopes, "resources.delete")
				c.Risk = "destructive"
			}
		}
		out = append(out, c)
	}
	// Deterministic topological ordering; unknown dependencies and cycles fail.
	ordered := make([]Command, 0, len(out))
	done := map[string]bool{}
	for len(ordered) < len(out) {
		progress := false
		for _, c := range out {
			if done[c.ID] {
				continue
			}
			ready := true
			for _, d := range c.Dependencies {
				if !ids[d] {
					return nil, fault(400, "DEPENDENCY_CONFLICT")
				}
				if !done[d] {
					ready = false
				}
			}
			if ready {
				ordered = append(ordered, c)
				done[c.ID] = true
				progress = true
			}
		}
		if !progress {
			return nil, fault(400, "DEPENDENCY_CONFLICT")
		}
	}
	return ordered, nil
}

func (s *Service) Discover(ctx context.Context, a Actor) (*Snapshot, error) {
	if e := s.access(ctx, a, a.ProjectID, "configuration.read"); e != nil {
		return nil, e
	}
	if s.adapter == nil {
		return nil, fault(503, "MANAGEMENT_UNAVAILABLE")
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	rev, _, e := head(ctx, tx, a.ProjectID, false)
	if e != nil {
		return nil, e
	}
	raw, caps, e := s.adapter.Snapshot(ctx, tx, a.ProjectID)
	if e != nil {
		return nil, e
	}
	raw, e = canonical(raw)
	if e != nil {
		return nil, e
	}
	hash, e := digest(json.RawMessage(raw))
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return &Snapshot{"superso.infrastructure/v1", a.ProjectID, revision(rev), hash, raw, caps}, nil
}
func (s *Service) Plan(ctx context.Context, a Actor, input PlanInput, requestID string) (*Plan, error) {
	ctx = withActor(ctx, a)
	if e := s.intentAccess(ctx, a, "configuration.plan"); e != nil {
		return nil, e
	}
	if s.adapter == nil {
		return nil, fault(503, "MANAGEMENT_UNAVAILABLE")
	}
	expected, e := strconv.ParseInt(input.BaseRevision, 10, 64)
	if e != nil || expected < 0 {
		return nil, fault(400, "VALIDATION_FAILED")
	}
	if len(input.Configuration) > 0 && len(input.Commands) > 0 || len(input.Configuration) == 0 && len(input.Commands) == 0 && input.RecoveryOperationID == nil {
		return nil, fault(400, "VALIDATION_FAILED")
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = s.authorizeIntentTx(ctx, tx, a); e != nil {
		return nil, e
	}
	rev, active, e := head(ctx, tx, a.ProjectID, true)
	if e != nil {
		return nil, e
	}
	if active != nil {
		return nil, fault(409, "PROJECT_BUSY")
	}
	if rev != expected {
		return nil, fault(409, "VERSION_CONFLICT")
	}
	if input.RecoveryOperationID != nil {
		var state string
		var oldActor Actor
		var b []byte
		e = tx.QueryRowContext(ctx, "SELECT state,actor FROM management_operations WHERE project_id=$1 AND id=$2", a.ProjectID, *input.RecoveryOperationID).Scan(&state, &b)
		if errors.Is(e, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if e != nil {
			return nil, e
		}
		if e = json.Unmarshal(b, &oldActor); e != nil {
			return nil, e
		}
		if state != "failed" && state != "cancelled" && state != "recovery_required" {
			return nil, fault(409, "PROJECT_BUSY")
		}
		if oldActor.ActorID != a.ActorID || fmt.Sprint(oldActor.PrincipalID) != fmt.Sprint(a.PrincipalID) {
			return nil, fault(403, "INSUFFICIENT_SCOPE")
		}
	}
	recoveryImpact, e := s.physicalRecoveryImpact(ctx, tx, a, input)
	if e != nil {
		return nil, e
	}
	commands := input.Commands
	if len(input.Configuration) > 0 {
		commands, e = s.adapter.Plan(ctx, tx, a.ProjectID, input.Configuration)
		if e != nil {
			return nil, e
		}
	}
	commands, e = normalizeCommands(commands)
	if e != nil {
		return nil, e
	}
	if e = needsScopes(commands, a); e != nil {
		return nil, e
	}
	impact, e := s.adapter.Validate(ctx, tx, a.ProjectID, commands)
	if e != nil {
		return nil, e
	}
	if recoveryImpact != nil {
		impact["physical_recovery"] = recoveryImpact
	}
	// Adapter may discover additional required permissions (e.g. enforced→report_only).
	if weak, ok := impact["enforcement_weakening"].(bool); ok && weak && !a.Has("security.weaken") {
		return nil, fault(403, "INSUFFICIENT_SCOPE")
	}
	p := &Plan{DashboardIntentID: copyIntentMarker(a.DashboardIntentID), ID: uuid.New(), ProjectID: a.ProjectID, GrantID: a.GrantID, ActorID: a.ActorID, BaseRevision: revision(rev), Commands: commands, Impact: impact, ExpiresAt: time.Now().UTC().Add(30 * time.Minute), Status: "prepared", RecoveryOperationID: input.RecoveryOperationID}
	p.Digest, e = digest(struct {
		Project  uuid.UUID
		Revision string
		Commands []Command
		Impact   map[string]any
		Recovery *uuid.UUID
	}{p.ProjectID, p.BaseRevision, p.Commands, p.Impact, p.RecoveryOperationID})
	if e != nil {
		return nil, e
	}
	// Preserve the initial/current baseline once before any apply, including revision0.
	var hasBaseline bool
	if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM management_snapshots WHERE project_id=$1 AND revision=$2)", a.ProjectID, rev).Scan(&hasBaseline); e != nil {
		return nil, e
	}
	if !hasBaseline {
		baseline, _, err := s.adapter.Snapshot(ctx, tx, a.ProjectID)
		if err != nil {
			return nil, err
		}
		baseline, err = canonical(baseline)
		if err != nil {
			return nil, err
		}
		baseHash, err := digest(json.RawMessage(baseline))
		if err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO management_snapshots(project_id,revision,configuration,digest,operation_id)VALUES($1,$2,$3,$4,NULL)", a.ProjectID, rev, baseline, baseHash); err != nil {
			return nil, err
		}
	}
	if e = s.loadRecoveryIntentTx(ctx, tx, a, p); e != nil {
		return nil, e
	}
	if e = s.bindPlanIntentTx(ctx, tx, a, p); e != nil {
		return nil, e
	}
	b, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	actorJSON, e := json.Marshal(a)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_plans(id,project_id,grant_id,actor_id,principal_id,base_revision,digest,document,actor,expires_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, p.ID, a.ProjectID, a.GrantID, a.ActorID, a.PrincipalID, rev, p.Digest, b, actorJSON, p.ExpiresAt)
	if e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, a, "plan.prepared", &p.ID, nil, &rev, &rev, p.Digest, requestID); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return p, nil
}
func loadPlan(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, project, id uuid.UUID) (*Plan, Actor, error) {
	var p Plan
	var a Actor
	var b, c []byte
	e := q.QueryRowContext(ctx, "SELECT document,actor FROM management_plans WHERE project_id=$1 AND id=$2", project, id).Scan(&b, &c)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, a, ErrNotFound
	}
	if e != nil {
		return nil, a, e
	}
	if e = json.Unmarshal(b, &p); e != nil {
		return nil, a, e
	}
	e = json.Unmarshal(c, &a)
	return &p, a, e
}
func (s *Service) GetPlan(ctx context.Context, a Actor, id uuid.UUID) (*Plan, error) {
	if e := s.intentAccess(ctx, a, "configuration.read"); e != nil {
		return nil, e
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = s.authorizeIntentTx(ctx, tx, a); e != nil {
		return nil, e
	}
	p, stored, e := loadPlan(ctx, tx, a.ProjectID, id)
	if e != nil {
		return nil, e
	}
	if p.GrantID != a.GrantID || !intentActorMatches(a, stored) {
		return nil, ErrNotFound
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return nil, e
	}
	return p, nil
}
