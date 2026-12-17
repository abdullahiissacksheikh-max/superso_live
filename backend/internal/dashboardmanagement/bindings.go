package dashboardmanagement

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
)

var _ management.DashboardIntentBindings = (*Service)(nil)

func equalJSON(a, b any) bool {
	x, _, e := encode(a)
	if e != nil {
		return false
	}
	y, _, e := encode(b)
	return e == nil && bytes.Equal(x, y)
}
func sameID(a, b *uuid.UUID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
func sameScopes(a, b []string) bool {
	x := slices.Clone(a)
	y := slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}
func (s *Service) input(ctx context.Context, tx *sql.Tx, i Intent) (management.PlanInput, []string, error) {
	var in management.PlanInput
	if json.Unmarshal(i.Request, &in) != nil {
		return in, nil, denied()
	}
	_, h, e := encode(in)
	if e != nil || h != i.RequestDigest || in.BaseRevision != strconv.FormatInt(i.BaseRevision, 10) || !sameID(in.RecoveryOperationID, i.PriorRecoveryOperationID) {
		return in, nil, denied()
	}
	var command *management.Command
	if len(in.Commands) == 1 {
		command = &in.Commands[0]
	} else if len(in.Commands) > 1 {
		return in, nil, denied()
	}
	normalized, e := normalizeRequest(CreateRequest{Kind: i.Kind, Command: command, BaseRevision: in.BaseRevision, PriorRecoveryOperationID: in.RecoveryOperationID})
	if e != nil {
		return in, nil, e
	}
	b, _, _ := encode(normalized)
	a, _, _ := encode(in)
	if !bytes.Equal(a, b) {
		return in, nil, denied()
	}
	commands := in.Commands
	if in.RecoveryOperationID != nil {
		commands, e = s.priorCommands(ctx, tx, i.ProjectID, i.OwnerID, *in.RecoveryOperationID, map[uuid.UUID]bool{})
		if e != nil {
			return in, nil, e
		}
	}
	scopes := scopesFor(commands)
	if in.RecoveryOperationID != nil {
		scopes = append(scopes, "indexes.write", "resources.delete")
		slices.Sort(scopes)
		scopes = slices.Compact(scopes)
	}
	return in, scopes, nil
}

// historical reads are structural and never lock or reactivate the prior grant.
func (s *Service) priorCommands(ctx context.Context, tx *sql.Tx, project, owner, operation uuid.UUID, seen map[uuid.UUID]bool) ([]management.Command, error) {
	if seen[operation] || len(seen) >= 16 {
		return nil, denied()
	}
	seen[operation] = true
	var old Intent
	var raw, actorRaw, planRaw []byte
	e := tx.QueryRowContext(ctx, `SELECT o.document,o.actor,p.document,i.id FROM management_operations o JOIN management_plans p ON p.id=o.plan_id AND p.project_id=o.project_id JOIN management_dashboard_intents i ON i.operation_id=o.id AND i.plan_id=p.id AND i.project_id=o.project_id AND i.owner_id=o.actor_id AND i.grant_id=o.grant_id WHERE o.id=$1 AND o.project_id=$2 AND o.actor_id=$3 AND o.principal_id IS NULL`, operation, project, owner).Scan(&raw, &actorRaw, &planRaw, &old.ID)
	if e != nil {
		return nil, e
	}
	old, e = load(ctx, tx, old.ID, false)
	if e != nil {
		return nil, e
	}
	var op management.Operation
	var a management.Actor
	var p management.Plan
	if json.Unmarshal(raw, &op) != nil || json.Unmarshal(actorRaw, &a) != nil || json.Unmarshal(planRaw, &p) != nil {
		return nil, denied()
	}
	if a.PrincipalID != nil || a.DashboardIntentID == nil || *a.DashboardIntentID != old.ID || a.GrantID != old.GrantID || a.ActorID != owner || a.ProjectID != project || p.DashboardIntentID == nil || *p.DashboardIntentID != old.ID || p.GrantID != old.GrantID || p.ProjectID != project || p.ActorID != owner || old.PlanID == nil || *old.PlanID != p.ID || old.OperationID == nil || *old.OperationID != op.ID || op.ID != operation || op.ProjectID != project || op.PlanID != p.ID {
		return nil, denied()
	}
	// The reciprocal schema FK does not encode origin, so verify the old grant explicitly.
	var structural bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM management_grants WHERE id=$1 AND project_id=$2 AND actor_id=$3 AND session_version=$4 AND origin='dashboard_intent' AND dashboard_intent_id=$5 AND principal_id IS NULL AND authorization_id IS NULL)`, old.GrantID, project, owner, old.SessionVersion, old.ID).Scan(&structural)
	if e != nil {
		return nil, e
	}
	if !structural {
		return nil, denied()
	}
	var in management.PlanInput
	if json.Unmarshal(old.Request, &in) != nil {
		return nil, denied()
	}
	_, h, e := encode(in)
	if e != nil || h != old.RequestDigest || in.BaseRevision != p.BaseRevision || !sameID(in.RecoveryOperationID, p.RecoveryOperationID) || !sameID(old.PriorRecoveryOperationID, p.RecoveryOperationID) {
		return nil, denied()
	}
	if old.Kind == KindIndexRecover {
		if len(p.Commands) != 0 || len(in.Commands) != 0 || p.RecoveryOperationID == nil {
			return nil, denied()
		}
		return s.priorCommands(ctx, tx, project, owner, *p.RecoveryOperationID, seen)
	}
	if len(p.Commands) != 1 || len(in.Commands) != 1 {
		return nil, denied()
	}
	n, e := normalizeRequest(CreateRequest{Kind: old.Kind, Command: &in.Commands[0], BaseRevision: in.BaseRevision})
	if e != nil || !equalJSON(n.Commands, p.Commands) {
		return nil, denied()
	}
	return n.Commands, nil
}
func (s *Service) fence(ctx context.Context, tx *sql.Tx, initial Intent, provided *management.Actor) (Intent, management.Actor, error) {
	_, scopes, e := s.input(ctx, tx, initial)
	if e != nil {
		return initial, management.Actor{}, e
	}
	g, e := s.auth.FenceDashboardIntentGrantTx(ctx, tx, initial.GrantID, managementauth.DashboardIntentGrantRequest{ProjectID: initial.ProjectID, ActorID: initial.OwnerID, DashboardIntentID: initial.ID, SessionVersion: initial.SessionVersion, Scopes: scopes})
	if e != nil {
		return initial, management.Actor{}, e
	}
	i, e := load(ctx, tx, initial.ID, true)
	if e != nil {
		return i, management.Actor{}, e
	}
	_, expected, e := s.input(ctx, tx, i)
	if e != nil {
		return i, management.Actor{}, e
	}
	a := actor(i, g)
	if i.GrantID != initial.GrantID || i.ProjectID != initial.ProjectID || i.OwnerID != initial.OwnerID || i.SessionVersion != initial.SessionVersion || i.RequestDigest != initial.RequestDigest || i.RevokedAt != nil || i.State == StateFailed || i.State == StateRevoked || !time.Now().Before(a.ExpiresAt) || !sameScopes(expected, g.Scopes) {
		return i, a, denied()
	}
	if provided != nil {
		p := provided
		if p.DashboardIntentID == nil || *p.DashboardIntentID != i.ID || p.GrantID != a.GrantID || p.ProjectID != a.ProjectID || p.ActorID != a.ActorID || p.PrincipalID != nil || !p.ExpiresAt.Equal(a.ExpiresAt) || !sameScopes(p.Scopes, a.Scopes) {
			return i, a, denied()
		}
	}
	return i, a, nil
}
func (s *Service) fenced(ctx context.Context, tx *sql.Tx, a management.Actor) (Intent, error) {
	if tx == nil || a.DashboardIntentID == nil || *a.DashboardIntentID == uuid.Nil {
		return Intent{}, denied()
	}
	i, e := load(ctx, tx, *a.DashboardIntentID, false)
	if e != nil {
		return i, e
	}
	i, _, e = s.fence(ctx, tx, i, &a)
	return i, e
}
func (s *Service) Access(ctx context.Context, a management.Actor) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	_, e = s.fenced(ctx, tx, a)
	return e
}
func (s *Service) AuthorizeTx(ctx context.Context, tx *sql.Tx, a management.Actor) error {
	_, e := s.fenced(ctx, tx, a)
	return e
}
func (s *Service) plan(ctx context.Context, tx *sql.Tx, i Intent, p *management.Plan) error {
	if p == nil || p.ID == uuid.Nil || p.DashboardIntentID == nil || *p.DashboardIntentID != i.ID || p.ProjectID != i.ProjectID || p.ActorID != i.OwnerID || p.GrantID != i.GrantID || p.BaseRevision != strconv.FormatInt(i.BaseRevision, 10) || !sameID(p.RecoveryOperationID, i.PriorRecoveryOperationID) {
		return denied()
	}
	in, _, e := s.input(ctx, tx, i)
	if e != nil {
		return e
	}
	if !equalJSON(p.Commands, in.Commands) && !(len(p.Commands) == 0 && len(in.Commands) == 0) {
		return denied()
	}
	return nil
}
func (s *Service) BindPlanTx(ctx context.Context, tx *sql.Tx, a management.Actor, p *management.Plan) error {
	i, e := s.fenced(ctx, tx, a)
	if e != nil {
		return e
	}
	if i.State != StatePlanning || i.PlanID != nil {
		return conflict()
	}
	if e = s.plan(ctx, tx, i, p); e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, `UPDATE management_dashboard_intents SET plan_id=$2,state='planned' WHERE id=$1`, i.ID, p.ID)
	return e
}
func (s *Service) CheckPlanTx(ctx context.Context, tx *sql.Tx, a management.Actor, p *management.Plan, owner uuid.UUID) error {
	i, e := s.fenced(ctx, tx, a)
	if e != nil {
		return e
	}
	if i.PlanID == nil || p == nil || *i.PlanID != p.ID || (owner != uuid.Nil && owner != i.OwnerID) {
		return denied()
	}
	if e = s.plan(ctx, tx, i, p); e != nil {
		return e
	}
	var hash string
	e = tx.QueryRowContext(ctx, `SELECT digest FROM management_plans WHERE id=$1 AND project_id=$2 AND grant_id=$3 AND actor_id=$4`, p.ID, i.ProjectID, i.GrantID, i.OwnerID).Scan(&hash)
	if e != nil {
		return e
	}
	if hash != p.Digest {
		return denied()
	}
	return nil
}
func (s *Service) BindOperationTx(ctx context.Context, tx *sql.Tx, a management.Actor, p *management.Plan, op *management.Operation) error {
	if e := s.CheckPlanTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return e
	}
	i, e := s.fenced(ctx, tx, a)
	if e != nil {
		return e
	}
	if i.State != StatePlanned || i.OperationID != nil || op == nil || op.ID == uuid.Nil || op.State != "queued" || op.Phase != "" || op.PlanID != p.ID || op.ProjectID != i.ProjectID {
		return denied()
	}
	_, e = tx.ExecContext(ctx, `UPDATE management_dashboard_intents SET operation_id=$2,state='queued' WHERE id=$1`, i.ID, op.ID)
	return e
}
func (s *Service) FenceOperationTx(ctx context.Context, tx *sql.Tx, a management.Actor, op *management.Operation) error {
	i, e := s.fenced(ctx, tx, a)
	if e != nil {
		return e
	}
	if op == nil || i.OperationID == nil || i.PlanID == nil || *i.OperationID != op.ID || *i.PlanID != op.PlanID || op.ProjectID != i.ProjectID {
		return denied()
	}
	var valid bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM management_operations WHERE id=$1 AND plan_id=$2 AND project_id=$3 AND actor_id=$4 AND grant_id=$5 AND idempotency_key=$6 AND principal_id IS NULL)`, op.ID, op.PlanID, i.ProjectID, i.OwnerID, i.GrantID, i.ApplyIdempotencyKey).Scan(&valid)
	if e != nil {
		return e
	}
	if !valid {
		return denied()
	}
	return nil
}
func (s *Service) CheckRecoveryTx(ctx context.Context, tx *sql.Tx, a management.Actor, p *management.Plan, op *management.Operation, old management.Actor) error {
	i, e := s.fenced(ctx, tx, a)
	if e != nil {
		return e
	}
	if i.Kind != KindIndexRecover || op == nil || old.DashboardIntentID == nil || *old.DashboardIntentID == i.ID || old.PrincipalID != nil || old.ProjectID != i.ProjectID || old.ActorID != i.OwnerID || i.PriorRecoveryOperationID == nil || *i.PriorRecoveryOperationID != op.ID {
		return denied()
	}
	if e = s.plan(ctx, tx, i, p); e != nil {
		return e
	}
	prior, e := load(ctx, tx, *old.DashboardIntentID, false)
	if e != nil {
		return e
	}
	if prior.GrantID != old.GrantID || prior.OperationID == nil || *prior.OperationID != op.ID || prior.PlanID == nil || *prior.PlanID != op.PlanID || prior.OwnerID != old.ActorID || prior.ProjectID != old.ProjectID {
		return denied()
	}
	_, e = s.priorCommands(ctx, tx, i.ProjectID, i.OwnerID, op.ID, map[uuid.UUID]bool{})
	return e
}
