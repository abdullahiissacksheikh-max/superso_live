package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"time"

	"github.com/google/uuid"
)

// RunOnce claims a durable metadata operation. A crash is recovered by the
// expiry sweep; no operation is silently replayed with an expired approval.
func (s *Service) RunOnce(ctx context.Context) (bool, error) {
	if s.adapter == nil {
		return false, fault(503, "MANAGEMENT_UNAVAILABLE")
	}
	if e := s.recoverExpired(ctx); e != nil {
		return false, e
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	var id uuid.UUID
	var b, claimActor []byte
	e = tx.QueryRowContext(ctx, "SELECT id,document,actor FROM management_operations WHERE state='queued' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1").Scan(&id, &b, &claimActor)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	var op Operation
	if e = json.Unmarshal(b, &op); e != nil {
		return false, e
	}
	op.State = "running"
	now := time.Now().UTC()
	op.StartedAt = &now
	b, e = json.Marshal(op)
	if e != nil {
		return false, e
	}
	lease := uuid.New()
	_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='running',document=$1,lease_until=now()+interval '60 seconds',lease_id=$2 WHERE id=$3 AND project_id=$4", b, lease, id, op.ProjectID)
	if e != nil {
		return false, e
	}
	var claimedBy Actor
	if e = json.Unmarshal(claimActor, &claimedBy); e != nil {
		return false, e
	}
	if e = audit(ctx, tx, claimedBy, "operation.running", &op.PlanID, &op.ID, nil, nil, "", ""); e != nil {
		return false, e
	}
	if e = tx.Commit(); e != nil {
		return false, e
	}
	prepared, prepare := s.adapter.(PreparedAdapter)
	var plan Plan
	var planRaw []byte
	if e = s.db.QueryRowContext(ctx, "SELECT document FROM management_plans WHERE project_id=$1 AND id=$2", op.ProjectID, op.PlanID).Scan(&planRaw); e == nil {
		e = json.Unmarshal(planRaw, &plan)
	}
	if e != nil {
		return true, s.failOperation(ctx, op, lease, e)
	}
	_, physicalRecovery := plan.Impact["physical_recovery"]
	if prepare && (prepared.RequiresPreparation(plan.Commands) || physicalRecovery) {
		if e = s.executePrepared(ctx, op, lease, prepared); e != nil {
			return true, s.failOperation(ctx, op, lease, e)
		}
		return true, nil
	}
	workCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if e = s.execute(workCtx, op, lease); e != nil {
		if failErr := s.failOperation(ctx, op, lease, e); failErr != nil {
			return true, failErr
		}
	}
	return true, nil
}
func (s *Service) execute(ctx context.Context, op Operation, lease uuid.UUID) error {
	tx, e := s.begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var state string
	var actorJSON []byte
	var validLease uuid.NullUUID
	var approvalExpiry time.Time
	e = tx.QueryRowContext(ctx, `SELECT o.state,o.actor,o.lease_id,a.expires_at FROM management_operations o JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id WHERE o.project_id=$1 AND o.id=$2`, op.ProjectID, op.ID).Scan(&state, &actorJSON, &validLease, &approvalExpiry)
	if e != nil {
		return e
	}
	if !validLease.Valid || validLease.UUID != lease {
		return fault(409, "VERSION_CONFLICT")
	}
	if state == "cancel_requested" {
		return fault(409, "OPERATION_CANCELLED")
	}
	if state != "running" {
		return fault(409, "VERSION_CONFLICT")
	}
	var a Actor
	if e = json.Unmarshal(actorJSON, &a); e != nil {
		return e
	}
	ctx = withActor(ctx, a)
	if e = s.intentAccess(ctx, a, "configuration.apply"); e != nil {
		return e
	}
	if !time.Now().Before(approvalExpiry) {
		return fault(412, "APPROVAL_INVALID")
	}
	p, planActor, e := loadPlan(ctx, tx, op.ProjectID, op.PlanID)
	if e != nil {
		return e
	}
	if !intentActorMatches(a, planActor) || !intentPlanMatches(a, p) {
		return intentDenied()
	}
	if !time.Now().Before(p.ExpiresAt) {
		return fault(412, "PLAN_STALE")
	}
	if e = needsScopes(p.Commands, a); e != nil {
		return e
	}
	// Acquire identity locks before graph/resource writes and their FK row locks.
	// This prevents account/project deletion cascades from inverting lock order.
	if s.commitFence != nil {
		if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
			return e
		}
	}
	// Lock operation/approval only after lifecycle identity rows. Project/account
	// deletion cascades must not wait on an operation that waits on their rows.
	e = tx.QueryRowContext(ctx, `SELECT o.state,o.lease_id,a.expires_at FROM management_operations o JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id WHERE o.project_id=$1 AND o.id=$2 FOR UPDATE OF o FOR SHARE OF a`, op.ProjectID, op.ID).Scan(&state, &validLease, &approvalExpiry)
	if e != nil {
		return e
	}
	if !validLease.Valid || validLease.UUID != lease || state != "running" {
		return fault(409, "VERSION_CONFLICT")
	}
	rev, active, e := head(ctx, tx, op.ProjectID, true)
	if e != nil {
		return e
	}
	if active == nil || *active != op.ID || revision(rev) != p.BaseRevision {
		return fault(409, "VERSION_CONFLICT")
	}
	if _, e = s.adapter.Validate(ctx, tx, op.ProjectID, p.Commands); e != nil {
		return e
	}
	steps := make([]Step, 0, len(p.Commands))
	for _, c := range p.Commands {
		if internalIntent(a) {
			if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
				return e
			}
		}
		step, e := s.adapter.Apply(ctx, tx, op.ProjectID, c)
		if e != nil {
			return e
		}
		step.ID = c.ID
		step.State = "succeeded"
		steps = append(steps, step)
	}
	// The final current identity/approval check fences revocation while work ran.
	if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
		return e
	}
	if !time.Now().Before(approvalExpiry) {
		return fault(412, "APPROVAL_INVALID")
	}
	configuration, _, e := s.adapter.Snapshot(ctx, tx, op.ProjectID)
	if e != nil {
		return e
	}
	configuration, e = canonical(configuration)
	if e != nil {
		return e
	}
	hash, e := digest(json.RawMessage(configuration))
	if e != nil {
		return e
	}
	// Final snapshot can execute nontrivial SQL: recheck only AFTER it completes.
	if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
		return e
	}
	if !time.Now().Before(approvalExpiry) {
		return fault(412, "APPROVAL_INVALID")
	}
	if s.commitFence != nil {
		if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
			return e
		}
	}
	revAfter := rev
	if len(p.Commands) > 0 {
		revAfter++
	}
	op.State = "succeeded"
	op.Steps = steps
	now := time.Now().UTC()
	op.CompletedAt = &now
	op.ProjectRevision = revision(revAfter)
	b, e := json.Marshal(op)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET revision=$1,active_operation=NULL,updated_at=now() WHERE project_id=$2 AND active_operation=$3", revAfter, op.ProjectID, op.ID)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='succeeded',document=$1,completed_at=$2,lease_until=NULL,lease_id=NULL WHERE project_id=$3 AND id=$4 AND lease_id=$5", b, now, op.ProjectID, op.ID, lease)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO management_snapshots(project_id,revision,configuration,digest,operation_id)VALUES($1,$2,$3,$4,$5) ON CONFLICT(project_id,revision) DO NOTHING", op.ProjectID, revAfter, configuration, hash, op.ID)
	if e != nil {
		return e
	}
	if e = audit(ctx, tx, a, "operation.succeeded", &op.PlanID, &op.ID, &rev, &revAfter, p.Digest, ""); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		var pg *pgconn.PgError
		if errors.As(e, &pg) && pg.Message == "MANAGEMENT_COMMIT_EXPIRED" {
			return fault(412, "APPROVAL_INVALID")
		}
		return e
	}
	return nil
}
func (s *Service) failOperation(ctx context.Context, op Operation, lease uuid.UUID, cause error) error {
	tx, e := s.begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var b, actorJSON []byte
	var currentLease uuid.NullUUID
	var state string
	e = tx.QueryRowContext(ctx, "SELECT document,actor,lease_id,state FROM management_operations WHERE project_id=$1 AND id=$2 FOR UPDATE", op.ProjectID, op.ID).Scan(&b, &actorJSON, &currentLease, &state)
	if e != nil {
		return e
	}
	if !currentLease.Valid || currentLease.UUID != lease {
		return nil
	}
	if state == "succeeded" {
		return nil
	}
	if e = json.Unmarshal(b, &op); e != nil {
		return e
	}
	op.State = "failed"
	code := safeError(cause)
	if code == "MANAGEMENT_EXPIRED" || code == "MANAGEMENT_REVOKED" || code == "APPROVAL_INVALID" || code == "PLAN_STALE" {
		op.State = "recovery_required"
	}
	if state == "cancel_requested" {
		op.State = "cancelled"
	}
	// Physical intent may have durable effects even before metadata activation.
	// Never report these steps untouched or clear their recovery obligation.
	if op.Phase != "" {
		op.State = "recovery_required"
		op.ResidualResources = preparedResources(op.Steps)
	}
	for i := range op.Steps {
		if op.Phase == "" || op.Steps[i].State == "queued" {
			op.Steps[i].State = "not_applied"
		}
		op.Steps[i].SafeError = code
	}
	now := time.Now().UTC()
	op.CompletedAt = &now
	b, e = json.Marshal(op)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state=$1,document=$2,completed_at=$3,lease_until=NULL,lease_id=NULL WHERE project_id=$4 AND id=$5 AND lease_id=$6", op.State, b, now, op.ProjectID, op.ID, lease)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1 AND active_operation=$2", op.ProjectID, op.ID)
	if e != nil {
		return e
	}
	var a Actor
	if e = json.Unmarshal(actorJSON, &a); e != nil {
		return e
	}
	if e = audit(ctx, tx, a, "operation."+op.State, &op.PlanID, &op.ID, nil, nil, "", ""); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Service) recoverExpired(ctx context.Context) error {
	tx, e := s.begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, "SELECT id,document,actor FROM management_operations WHERE state IN ('running','cancel_requested') AND lease_until<now() FOR UPDATE SKIP LOCKED")
	if e != nil {
		return e
	}
	type expired struct {
		id uuid.UUID
		op Operation
		a  Actor
	}
	var items []expired
	for rows.Next() {
		var v expired
		var b, c []byte
		if e = rows.Scan(&v.id, &b, &c); e != nil {
			rows.Close()
			return e
		}
		if e = json.Unmarshal(b, &v.op); e != nil {
			rows.Close()
			return e
		}
		if e = json.Unmarshal(c, &v.a); e != nil {
			rows.Close()
			return e
		}
		items = append(items, v)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, v := range items {
		v.op.State = "recovery_required"
		if v.op.Phase != "" {
			v.op.ResidualResources = preparedResources(v.op.Steps)
		}
		now := time.Now().UTC()
		v.op.CompletedAt = &now
		b, e := json.Marshal(v.op)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='recovery_required',document=$1,completed_at=$2,lease_until=NULL,lease_id=NULL WHERE project_id=$3 AND id=$4", b, now, v.op.ProjectID, v.id)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1 AND active_operation=$2", v.op.ProjectID, v.id)
		if e != nil {
			return e
		}
		if e = audit(ctx, tx, v.a, "operation.lease_expired", &v.op.PlanID, &v.id, nil, nil, "", ""); e != nil {
			return e
		}
	}
	return tx.Commit()
}
