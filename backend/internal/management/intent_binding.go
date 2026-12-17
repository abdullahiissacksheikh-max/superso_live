package management

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
)

// DashboardIntentBindings is a private server integration boundary, not a grant
// issuer or an authorization implementation. Production has no implementation by
// default. Future implementations must validate persisted internal grant origin,
// owner/session/scopes and exact immutable intent -> plan -> operation binding.
// AuthorizeTx takes lifecycle/identity/intent locks before graph/resource locks;
// FenceOperationTx takes those fences before operation locks. Checks retain the
// common coordinator expiry/lease/approval commit fences; they never replace it.
// All values are readonly and copied/checked before callback invocation.
type DashboardIntentBindings interface {
	Access(context.Context, Actor) error
	AuthorizeTx(context.Context, *sql.Tx, Actor) error
	BindPlanTx(context.Context, *sql.Tx, Actor, *Plan) error
	CheckPlanTx(context.Context, *sql.Tx, Actor, *Plan, uuid.UUID) error
	BindOperationTx(context.Context, *sql.Tx, Actor, *Plan, *Operation) error
	FenceOperationTx(context.Context, *sql.Tx, Actor, *Operation) error
	// Prior identity is structural historical evidence. Never require the old
	// expired/revoked grant to be active, or equate prior/current intent UUIDs.
	// Fresh current actor/plan must be active and explicitly approve cleanup.
	CheckRecoveryTx(context.Context, *sql.Tx, Actor, *Plan, *Operation, Actor) error
}

// SetDashboardIntentBindings is startup-only, before routes/workers are
// published. Configuring a port alone does not qualify its implementation.
func (s *Service) SetDashboardIntentBindings(bindings DashboardIntentBindings) error {
	if bindings == nil {
		return errors.New("dashboard intent bindings required")
	}
	s.intentBindings = bindings
	return nil
}
func copyIntentMarker(id *uuid.UUID) *uuid.UUID {
	if id == nil {
		return nil
	}
	copy := *id
	return &copy
}
func internalIntent(a Actor) bool { return a.DashboardIntentID != nil }
func intentDenied() error         { return fault(403, "DASHBOARD_INTENT_BINDING_REQUIRED") }
func (s *Service) intentPort(a Actor) (DashboardIntentBindings, error) {
	if !internalIntent(a) || *a.DashboardIntentID == uuid.Nil || s.intentBindings == nil || s.commitFence == nil {
		return nil, intentDenied()
	}
	return s.intentBindings, nil
}

type intentValues struct {
	Actor      Actor
	Plan       *Plan
	Operation  *Operation
	PriorActor *Actor
}

func readonlyIntentHook(a Actor, p *Plan, op *Operation, prior *Actor, hook func(Actor, *Plan, *Operation, *Actor) error) error {
	raw, e := json.Marshal(intentValues{a, p, op, prior})
	if e != nil {
		return e
	}
	var copy intentValues
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if e = decoder.Decode(&copy); e != nil {
		return e
	}
	// Impact may contain typed Core structs or raw JSON. Their JSON shape is
	// preserved by cloning, but generic map field order can differ. Compare the
	// same clone before/after the hook, retaining exact numbers and all fields.
	baseline, e := json.Marshal(copy)
	if e != nil {
		return e
	}
	if e = hook(copy.Actor, copy.Plan, copy.Operation, copy.PriorActor); e != nil {
		return e
	}
	after, e := json.Marshal(copy)
	if e != nil {
		return e
	}
	if !bytes.Equal(baseline, after) {
		return fault(409, "DASHBOARD_INTENT_BINDING_INVALID")
	}
	return nil
}
func sameIntentMarker(a, b *uuid.UUID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a != uuid.Nil && *a == *b
}
func intentActorMatches(current, stored Actor) bool {
	if !internalIntent(current) && !internalIntent(stored) {
		return true
	}
	return sameIntentMarker(current.DashboardIntentID, stored.DashboardIntentID) && current.GrantID == stored.GrantID && current.ActorID == stored.ActorID && current.ProjectID == stored.ProjectID
}
func intentPlanMatches(a Actor, p *Plan) bool {
	return p != nil && sameIntentMarker(a.DashboardIntentID, p.DashboardIntentID) && (!internalIntent(a) || (p.GrantID == a.GrantID && p.ActorID == a.ActorID && p.ProjectID == a.ProjectID))
}

// Only explicit plan/op methods use this access boundary. Generic configuration
// inventory/history/resource/list APIs continue to reject internal actors.
func (s *Service) intentAccess(ctx context.Context, a Actor, scopes ...string) error {
	if !internalIntent(a) {
		return s.access(ctx, a, a.ProjectID, scopes...)
	}
	if e := a.check(a.ProjectID, scopes...); e != nil {
		return e
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, nil, nil, nil, func(a Actor, _ *Plan, _ *Operation, _ *Actor) error { return port.Access(ctx, a) })
}
func (s *Service) authorizeIntentTx(ctx context.Context, tx *sql.Tx, a Actor) error {
	if !internalIntent(a) {
		return nil
	}
	if e := a.check(a.ProjectID); e != nil {
		return e
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, nil, nil, nil, func(a Actor, _ *Plan, _ *Operation, _ *Actor) error { return port.AuthorizeTx(ctx, tx, a) })
}
func (s *Service) checkPlanIntentTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan, owner uuid.UUID) error {
	if !intentPlanMatches(a, p) {
		return intentDenied()
	}
	if !internalIntent(a) {
		return nil
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, p, nil, nil, func(a Actor, p *Plan, _ *Operation, _ *Actor) error { return port.CheckPlanTx(ctx, tx, a, p, owner) })
}
func (s *Service) bindPlanIntentTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan) error {
	if !intentPlanMatches(a, p) {
		return intentDenied()
	}
	if !internalIntent(a) {
		return nil
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, p, nil, nil, func(a Actor, p *Plan, _ *Operation, _ *Actor) error { return port.BindPlanTx(ctx, tx, a, p) })
}
func (s *Service) bindOperationIntentTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan, op *Operation) error {
	if !intentPlanMatches(a, p) {
		return intentDenied()
	}
	if !internalIntent(a) {
		return nil
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, p, op, nil, func(a Actor, p *Plan, op *Operation, _ *Actor) error { return port.BindOperationTx(ctx, tx, a, p, op) })
}
func (s *Service) checkOperationWithinTx(ctx context.Context, tx *sql.Tx, a Actor, op Operation) error {
	if !internalIntent(a) {
		return s.checkWithinTx(ctx, tx, a)
	}
	if e := s.authorizeIntentTx(ctx, tx, a); e != nil {
		return e
	}
	p, stored, e := loadPlan(ctx, tx, op.ProjectID, op.PlanID)
	if e != nil {
		return e
	}
	if !intentActorMatches(a, stored) {
		return intentDenied()
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return e
	}
	if e = s.loadRecoveryIntentTx(ctx, tx, a, p); e != nil {
		return e
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, nil, &op, nil, func(a Actor, _ *Plan, op *Operation, _ *Actor) error { return port.FenceOperationTx(ctx, tx, a, op) })
}
func (s *Service) checkRecoveryIntentTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan, prior Operation, priorActor Actor) error {
	if !internalIntent(a) && !internalIntent(priorActor) {
		return nil
	}
	// Mixing external/internal recovery is not an implicit private capability.
	if !internalIntent(a) || !internalIntent(priorActor) {
		return intentDenied()
	}
	oldPlan, oldActor, e := loadPlan(ctx, tx, prior.ProjectID, prior.PlanID)
	if e != nil {
		return e
	}
	if !intentActorMatches(priorActor, oldActor) || !intentPlanMatches(oldActor, oldPlan) {
		return intentDenied()
	}
	port, e := s.intentPort(a)
	if e != nil {
		return e
	}
	return readonlyIntentHook(a, p, &prior, &priorActor, func(a Actor, p *Plan, op *Operation, old *Actor) error {
		return port.CheckRecoveryTx(ctx, tx, a, p, op, *old)
	})
}
func (s *Service) loadRecoveryIntentTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan) error {
	if p.RecoveryOperationID == nil {
		return nil
	}
	var raw, actorRaw []byte
	if e := tx.QueryRowContext(ctx, `SELECT document,actor FROM management_operations WHERE project_id=$1 AND id=$2`, a.ProjectID, *p.RecoveryOperationID).Scan(&raw, &actorRaw); e != nil {
		return e
	}
	var prior Operation
	var old Actor
	if e := json.Unmarshal(raw, &prior); e != nil {
		return e
	}
	if e := json.Unmarshal(actorRaw, &old); e != nil {
		return e
	}
	return s.checkRecoveryIntentTx(ctx, tx, a, p, prior, old)
}

// NormalizeDashboardIntentCommand reuses canonical route/spec/scope derivation
// for one server-derived index write. It grants no authority and is not a route.
func NormalizeDashboardIntentCommand(command Command) (Command, error) {
	commands, e := normalizeCommands([]Command{command})
	if e != nil {
		return Command{}, e
	}
	c := commands[0]
	if !(c.Route == "/database/indexes" || strings.HasPrefix(c.Route, "/database/indexes/")) {
		return Command{}, fault(422, "CAPABILITY_UNSUPPORTED")
	}
	return c, nil
}

// GetOwnerPlan supplies the existing dashboard owner read/confirmation preview.
// Stored internal plans must pass the same private binding gate as confirmation.
func (s *Service) GetOwnerPlan(ctx context.Context, owner, project, id uuid.UUID) (*Plan, error) {
	if owner == uuid.Nil || project == uuid.Nil || id == uuid.Nil {
		return nil, ErrNotFound
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var owned bool
	if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projects WHERE id=$1 AND developer_id=$2 AND status='active')`, project, owner).Scan(&owned); e != nil {
		return nil, e
	}
	if !owned {
		return nil, ErrNotFound
	}
	p, a, e := loadPlan(ctx, tx, project, id)
	if e != nil {
		return nil, e
	}
	if e = s.authorizeIntentTx(ctx, tx, a); e != nil {
		return nil, e
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, owner); e != nil {
		return nil, e
	}
	return p, nil
}

func loadIntentOperation(ctx context.Context, tx *sql.Tx, project, id uuid.UUID) (*Operation, Actor, error) {
	var raw, actorRaw []byte
	var a Actor
	e := tx.QueryRowContext(ctx, `SELECT document,actor FROM management_operations WHERE project_id=$1 AND id=$2`, project, id).Scan(&raw, &actorRaw)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, a, ErrNotFound
	}
	if e != nil {
		return nil, a, e
	}
	var op Operation
	if e = json.Unmarshal(raw, &op); e != nil {
		return nil, a, e
	}
	if e = json.Unmarshal(actorRaw, &a); e != nil {
		return nil, a, e
	}
	p, stored, e := loadPlan(ctx, tx, project, op.PlanID)
	if e != nil {
		return nil, a, e
	}
	if !intentActorMatches(a, stored) || !intentPlanMatches(a, p) {
		return nil, a, intentDenied()
	}
	return &op, a, nil
}
