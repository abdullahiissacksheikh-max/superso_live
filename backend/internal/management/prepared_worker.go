package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type preparationContextKey struct{}
type preparationContext struct {
	service                   *Service
	project, operation, lease uuid.UUID
	tx                        *sql.Tx
}

func preparedResources(steps []Step) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, step := range steps {
		if id, e := uuid.Parse(step.ResourceID); e == nil && id != uuid.Nil && !seen[id.String()] {
			seen[id.String()] = true
			out = append(out, id.String())
		}
	}
	sort.Strings(out)
	return out
}

// preparedTx preserves identity -> operation/approval -> project/resource order.
// No second connection is used for identity checks after the transaction fence.
func (s *Service) preparedTx(ctx context.Context, project, operation, lease uuid.UUID, phase string) (*sql.Tx, Operation, Actor, *Plan, int64, time.Time, error) {
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, Operation{}, Actor{}, nil, 0, time.Time{}, e
	}
	fail := func(e error) (*sql.Tx, Operation, Actor, *Plan, int64, time.Time, error) {
		tx.Rollback()
		return nil, Operation{}, Actor{}, nil, 0, time.Time{}, e
	}
	var raw, actorRaw []byte
	if e = tx.QueryRowContext(ctx, "SELECT document,actor FROM management_operations WHERE project_id=$1 AND id=$2", project, operation).Scan(&raw, &actorRaw); e != nil {
		return fail(e)
	}
	var op Operation
	var a Actor
	if e = json.Unmarshal(raw, &op); e != nil {
		return fail(e)
	}
	if e = json.Unmarshal(actorRaw, &a); e != nil {
		return fail(e)
	}
	if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
		return fail(e)
	}
	var state, hash string
	var held, consumed uuid.NullUUID
	var expiry time.Time
	var live bool
	e = tx.QueryRowContext(ctx, `SELECT o.document,o.state,o.lease_id,o.lease_until>clock_timestamp(),a.expires_at,a.digest,a.consumed_by FROM management_operations o JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id WHERE o.project_id=$1 AND o.id=$2 FOR UPDATE OF o FOR SHARE OF a`, project, operation).Scan(&raw, &state, &held, &live, &expiry, &hash, &consumed)
	if e != nil {
		return fail(e)
	}
	if e = json.Unmarshal(raw, &op); e != nil {
		return fail(e)
	}
	if state == "cancel_requested" {
		return fail(fault(409, "OPERATION_CANCELLED"))
	}
	if state != "running" || !live || !held.Valid || held.UUID != lease || (phase != "*" && op.Phase != phase) {
		return fail(fault(409, "VERSION_CONFLICT"))
	}
	p, planActor, e := loadPlan(ctx, tx, project, op.PlanID)
	if e != nil {
		return fail(e)
	}
	if !intentActorMatches(a, planActor) || !intentPlanMatches(a, p) {
		return fail(intentDenied())
	}
	if p.GrantID != a.GrantID || p.ActorID != a.ActorID || !consumed.Valid || consumed.UUID != op.ID || hash != p.Digest {
		return fail(fault(412, "APPROVAL_INVALID"))
	}
	deadline := expiry
	for _, v := range []time.Time{p.ExpiresAt, a.ExpiresAt} {
		if v.Before(deadline) {
			deadline = v
		}
	}
	if !time.Now().Before(deadline) {
		return fail(fault(412, "APPROVAL_INVALID"))
	}
	if e = needsScopes(p.Commands, a); e != nil {
		return fail(e)
	}
	if _, ok := p.Impact["physical_recovery"]; ok && (!a.Has("indexes.write") || !a.Has("resources.delete")) {
		return fail(fault(403, "INSUFFICIENT_SCOPE"))
	}
	rev, active, e := head(ctx, tx, project, true)
	if e != nil {
		return fail(e)
	}
	expected := p.BaseRevision
	if op.Phase == "activated" {
		expected = op.ProjectRevision
	}
	if active == nil || *active != operation || revision(rev) != expected {
		return fail(fault(409, "VERSION_CONFLICT"))
	}
	return tx, op, a, p, rev, deadline, nil
}

func (s *Service) preparationContext(ctx context.Context, tx *sql.Tx, op Operation, lease uuid.UUID, a Actor) context.Context {
	return context.WithValue(withActor(ctx, a), preparationContextKey{}, preparationContext{s, op.ProjectID, op.ID, lease, tx})
}

// AuthorizePreparation is installed on the existing physical index service.
// It accepts only an active coordinator execution context, never an SDK actor
// alone. During activation the existing transaction is used to avoid lock cycles.
func (s *Service) AuthorizePreparation(ctx context.Context, project, operation uuid.UUID) error {
	binding, ok := ctx.Value(preparationContextKey{}).(preparationContext)
	if !ok || binding.service != s || binding.project != project || binding.operation != operation {
		return fault(403, "MANAGEMENT_FORBIDDEN")
	}
	if binding.tx != nil {
		a, ok := ActorFromContext(ctx)
		if !ok {
			return fault(401, "MANAGEMENT_UNAUTHENTICATED")
		}
		op, stored, e := loadIntentOperation(ctx, binding.tx, project, operation)
		if e != nil {
			return e
		}
		if !intentActorMatches(a, stored) {
			return intentDenied()
		}
		if e = s.checkOperationWithinTx(ctx, binding.tx, a, *op); e != nil {
			return e
		}
		var valid bool
		e = binding.tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM management_operations o JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id JOIN management_plans p ON p.id=o.plan_id AND p.project_id=o.project_id WHERE o.project_id=$1 AND o.id=$2 AND o.lease_id=$3 AND o.state='running' AND o.lease_until>clock_timestamp() AND a.consumed_by=o.id AND a.digest=p.digest AND LEAST(a.expires_at,p.expires_at,(o.actor->>'expires_at')::timestamptz)>clock_timestamp())`, project, operation, binding.lease).Scan(&valid)
		if e != nil {
			return e
		}
		if !valid {
			return fault(412, "APPROVAL_INVALID")
		}
		return nil
	}
	tx, _, _, _, _, _, e := s.preparedTx(ctx, project, operation, binding.lease, "staged")
	if e != nil {
		return e
	}
	return tx.Rollback()
}

func writePrepared(ctx context.Context, tx *sql.Tx, op Operation, lease uuid.UUID) error {
	raw, e := json.Marshal(op)
	if e != nil {
		return e
	}
	result, e := tx.ExecContext(ctx, `UPDATE management_operations SET document=$1 WHERE project_id=$2 AND id=$3 AND lease_id=$4 AND state='running' AND lease_until>clock_timestamp()`, raw, op.ProjectID, op.ID, lease)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return fault(409, "VERSION_CONFLICT")
	}
	return nil
}
func commitPrepared(tx *sql.Tx) error {
	e := tx.Commit()
	var pg *pgconn.PgError
	if errors.As(e, &pg) && pg.Message == "MANAGEMENT_COMMIT_EXPIRED" {
		return fault(412, "APPROVAL_INVALID")
	}
	return e
}

func (s *Service) executePrepared(ctx context.Context, claimed Operation, lease uuid.UUID, adapter PreparedAdapter) error {
	// A fresh approved recovery operation is cleanup-only; commands are planned
	// after recovery against the actual resulting catalog, never blindly replayed.
	if recovered, e := s.recoverPrepared(ctx, claimed, lease, adapter); e != nil || recovered {
		return e
	}
	tx, op, a, p, _, deadline, e := s.preparedTx(ctx, claimed.ProjectID, claimed.ID, lease, "")
	if e != nil {
		return e
	}
	defer tx.Rollback()
	workCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	stageCtx := s.preparationContext(workCtx, tx, op, lease, a)
	if _, e = s.adapter.Validate(stageCtx, tx, op.ProjectID, p.Commands); e != nil {
		return e
	}
	staged, e := adapter.Stage(stageCtx, tx, op.ProjectID, op.ID, p.Commands)
	if e != nil {
		return e
	}
	byID := map[string]Step{}
	for _, step := range staged {
		if _, exists := byID[step.ID]; exists {
			return fault(409, "INDEX_PREPARATION_REQUIRED")
		}
		byID[step.ID] = step
	}
	ordered := make([]Step, 0, len(p.Commands))
	for _, command := range p.Commands {
		step, ok := byID[command.ID]
		if !ok {
			step = Step{ID: command.ID, State: "queued"}
		} else {
			delete(byID, command.ID)
		}
		ordered = append(ordered, step)
	}
	if len(byID) != 0 {
		return fault(409, "INDEX_PREPARATION_REQUIRED")
	}
	op.Steps = ordered
	op.Phase = "staged"
	op.ResidualResources = preparedResources(staged)
	if e = writePrepared(workCtx, tx, op, lease); e != nil {
		return e
	}
	if e = audit(workCtx, tx, a, "operation.staged", &p.ID, &op.ID, nil, nil, p.Digest, ""); e != nil {
		return e
	}
	if e = commitPrepared(tx); e != nil {
		return e
	}
	// The coordinator lease covers the whole operation, independently of each
	// native physical job's own lease. Loss cancels the DDL context immediately.
	leasedCtx, cancelLease := context.WithCancelCause(workCtx)
	defer cancelLease(nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-leasedCtx.Done():
				return
			case <-ticker.C:
				renewCtx, stop := context.WithTimeout(leasedCtx, 2*time.Second)
				err := s.renewPrepared(renewCtx, op, lease)
				stop()
				if err != nil {
					cancelLease(err)
					return
				}
			}
		}
	}()
	defer func() { cancelLease(nil); <-done }()
	buildCtx := s.preparationContext(leasedCtx, nil, op, lease, a)
	if e = adapter.Prepare(buildCtx, op.ProjectID, op.ID); e != nil {
		if cause := context.Cause(leasedCtx); cause != nil {
			return cause
		}
		return e
	}
	if e = context.Cause(leasedCtx); e != nil {
		return e
	}
	if e = s.activatePrepared(leasedCtx, op, lease, adapter); e != nil {
		return e
	}
	// Cancellation or expiry after activation does not pretend metadata rolled
	// back. The failure path retains activated steps and exact recovery resources.
	if e = s.checkRetirement(leasedCtx, op, lease); e != nil {
		return e
	}
	if e = adapter.Retire(buildCtx, op.ProjectID, op.ID); e != nil {
		if cause := context.Cause(leasedCtx); cause != nil {
			return cause
		}
		return e
	}
	if e = context.Cause(leasedCtx); e != nil {
		return e
	}
	return s.finishPrepared(leasedCtx, op, lease, adapter)
}

func (s *Service) renewPrepared(ctx context.Context, op Operation, lease uuid.UUID) error {
	tx, _, _, _, _, _, e := s.preparedTx(ctx, op.ProjectID, op.ID, lease, "*")
	if e != nil {
		return e
	}
	defer tx.Rollback()
	_, e = tx.ExecContext(ctx, `UPDATE management_operations SET lease_until=clock_timestamp()+interval '60 seconds' WHERE project_id=$1 AND id=$2 AND lease_id=$3 AND state='running'`, op.ProjectID, op.ID, lease)
	if e != nil {
		return e
	}
	return commitPrepared(tx)
}
func (s *Service) checkRetirement(ctx context.Context, op Operation, lease uuid.UUID) error {
	tx, _, _, _, _, _, e := s.preparedTx(ctx, op.ProjectID, op.ID, lease, "activated")
	if e != nil {
		return e
	}
	return tx.Rollback()
}

func (s *Service) preparedSnapshot(ctx context.Context, tx *sql.Tx, op Operation, rev int64, force bool) (int64, error) {
	raw, _, e := s.adapter.Snapshot(ctx, tx, op.ProjectID)
	if e != nil {
		return 0, e
	}
	raw, e = canonical(raw)
	if e != nil {
		return 0, e
	}
	hash, e := digest(json.RawMessage(raw))
	if e != nil {
		return 0, e
	}
	var previous string
	e = tx.QueryRowContext(ctx, "SELECT digest FROM management_snapshots WHERE project_id=$1 AND revision=$2", op.ProjectID, rev).Scan(&previous)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return 0, e
	}
	if !force && e == nil && previous == hash {
		return rev, nil
	}
	rev++
	_, e = tx.ExecContext(ctx, "INSERT INTO management_snapshots(project_id,revision,configuration,digest,operation_id)VALUES($1,$2,$3,$4,$5)", op.ProjectID, rev, raw, hash, op.ID)
	if e != nil {
		return 0, e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET revision=$1,updated_at=now() WHERE project_id=$2 AND active_operation=$3", rev, op.ProjectID, op.ID)
	return rev, e
}
func (s *Service) activatePrepared(ctx context.Context, op Operation, lease uuid.UUID, adapter PreparedAdapter) error {
	tx, current, a, p, rev, _, e := s.preparedTx(ctx, op.ProjectID, op.ID, lease, "staged")
	if e != nil {
		return e
	}
	defer tx.Rollback()
	applyCtx := s.preparationContext(ctx, tx, current, lease, a)
	steps, e := adapter.Activate(applyCtx, tx, op.ProjectID, op.ID, p.Commands, current.Steps)
	if e != nil {
		return e
	}
	for i := range steps {
		steps[i].State = "activated"
	}
	current.Steps = steps
	current.Phase = "activated"
	current.ResidualResources = preparedResources(steps)
	after, e := s.preparedSnapshot(applyCtx, tx, current, rev, len(p.Commands) > 0)
	if e != nil {
		return e
	}
	current.ProjectRevision = revision(after)
	if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
		return e
	}
	if e = writePrepared(ctx, tx, current, lease); e != nil {
		return e
	}
	if e = audit(ctx, tx, a, "operation.activated", &p.ID, &op.ID, &rev, &after, p.Digest, ""); e != nil {
		return e
	}
	return commitPrepared(tx)
}
func (s *Service) finishPrepared(ctx context.Context, op Operation, lease uuid.UUID, adapter PreparedAdapter) error {
	tx, current, a, p, rev, _, e := s.preparedTx(ctx, op.ProjectID, op.ID, lease, "activated")
	if e != nil {
		return e
	}
	defer tx.Rollback()
	finishCtx := s.preparationContext(ctx, tx, current, lease, a)
	steps, e := adapter.Finalize(finishCtx, tx, op.ProjectID, op.ID, p.Commands, current.Steps)
	if e != nil {
		return e
	}
	after, e := s.preparedSnapshot(finishCtx, tx, current, rev, false)
	if e != nil {
		return e
	}
	for i := range steps {
		steps[i].State = "succeeded"
	}
	current.Steps = steps
	current.Phase = "retired"
	current.State = "succeeded"
	current.ResidualResources = []string{}
	current.ProjectRevision = revision(after)
	now := time.Now().UTC()
	current.CompletedAt = &now
	if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
		return e
	}
	raw, e := json.Marshal(current)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='succeeded',document=$1,completed_at=$2,lease_until=NULL,lease_id=NULL WHERE project_id=$3 AND id=$4 AND lease_id=$5", raw, now, op.ProjectID, op.ID, lease)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1 AND active_operation=$2", op.ProjectID, op.ID)
	if e != nil {
		return e
	}
	if e = audit(ctx, tx, a, "operation.succeeded", &p.ID, &op.ID, &rev, &after, p.Digest, ""); e != nil {
		return e
	}
	return commitPrepared(tx)
}
