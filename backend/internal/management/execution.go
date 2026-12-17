package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ConfirmOwner must only be called after recent dashboard authentication/CSRF.
// It additionally verifies ownership from Core's authoritative project table.
func (s *Service) ConfirmOwner(ctx context.Context, owner, project, planID uuid.UUID, hash, expected, requestID string) (*Approval, error) {
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var valid bool
	e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM projects WHERE id=$1 AND developer_id=$2 AND status='active')", project, owner).Scan(&valid)
	if e != nil {
		return nil, e
	}
	if !valid {
		return nil, ErrNotFound
	}
	p, a, e := loadPlan(ctx, tx, project, planID)
	if e != nil {
		return nil, e
	}
	if e = s.intentAccess(ctx, a, "configuration.plan"); e != nil {
		return nil, e
	}
	if e = s.authorizeIntentTx(ctx, tx, a); e != nil {
		return nil, e
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, owner); e != nil {
		return nil, e
	}
	if p.Digest != hash || p.BaseRevision != expected || !time.Now().Before(p.ExpiresAt) {
		return nil, fault(412, "PLAN_STALE")
	}
	if e = needsScopes(p.Commands, a); e != nil {
		return nil, e
	}
	rev, active, e := head(ctx, tx, project, true)
	if e != nil {
		return nil, e
	}
	if active != nil {
		return nil, fault(409, "PROJECT_BUSY")
	}
	if revision(rev) != expected {
		return nil, fault(409, "VERSION_CONFLICT")
	}
	// CI cannot self-authorize deletion or weakening; owner approval alone cannot
	// silently extend the principal's immutable ceiling.
	if a.PrincipalID != nil {
		for _, c := range p.Commands {
			for _, v := range c.RequiredScopes {
				if v == "resources.delete" || v == "security.weaken" {
					return nil, fault(403, "INSUFFICIENT_SCOPE")
				}
			}
		}
	}
	var existing []byte
	e = tx.QueryRowContext(ctx, "SELECT json_build_object('id',id,'plan_id',plan_id,'digest',digest,'actor',approver_id,'approved_scopes',scopes,'expires_at',expires_at,'receipt_id',receipt_id) FROM management_approvals WHERE project_id=$1 AND plan_id=$2", project, planID).Scan(&existing)
	if e == nil {
		var result Approval
		if e = json.Unmarshal(existing, &result); e != nil {
			return nil, e
		}
		return &result, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	until := time.Now().UTC().Add(10 * time.Minute)
	if p.ExpiresAt.Before(until) {
		until = p.ExpiresAt
	}
	if a.ExpiresAt.Before(until) {
		until = a.ExpiresAt
	}
	approval := &Approval{uuid.New(), planID, hash, owner, a.Scopes, until, uuid.New()}
	scopes, e := json.Marshal(a.Scopes)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_approvals(id,project_id,plan_id,grant_id,approver_id,receipt_id,digest,scopes,expires_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, approval.ID, project, planID, a.GrantID, owner, approval.ReceiptID, hash, scopes, until)
	if e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, a, "plan.owner_confirmed", &planID, nil, &rev, &rev, hash, requestID, owner); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return approval, nil
}
func (s *Service) GetApproval(ctx context.Context, a Actor, planID uuid.UUID) (*Approval, error) {
	if e := s.intentAccess(ctx, a, "configuration.read", "configuration.apply"); e != nil {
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
	p, stored, e := loadPlan(ctx, tx, a.ProjectID, planID)
	if e != nil {
		return nil, e
	}
	if p.GrantID != a.GrantID || !intentActorMatches(a, stored) {
		return nil, ErrNotFound
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return nil, e
	}
	var v Approval
	var scopes []byte
	e = tx.QueryRowContext(ctx, `SELECT id,plan_id,digest,approver_id,scopes,expires_at,receipt_id FROM management_approvals WHERE project_id=$1 AND plan_id=$2 AND grant_id=$3`, a.ProjectID, planID, a.GrantID).Scan(&v.ID, &v.PlanID, &v.Digest, &v.ActorID, &scopes, &v.ExpiresAt, &v.ReceiptID)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(scopes, &v.ApprovedScopes); e != nil {
		return nil, e
	}
	return &v, nil
}
func (s *Service) Apply(ctx context.Context, a Actor, planID, approvalID, key uuid.UUID, expected, requestID string) (*Operation, error) {
	if e := s.intentAccess(ctx, a, "configuration.apply"); e != nil {
		return nil, e
	}
	if key == uuid.Nil {
		return nil, fault(428, "PRECONDITION_REQUIRED")
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = s.authorizeIntentTx(ctx, tx, a); e != nil {
		return nil, e
	}
	requestHash, e := digest(struct{ Plan, Approval uuid.UUID }{planID, approvalID})
	if e != nil {
		return nil, e
	}
	var prior, priorActorRaw []byte
	var priorHash string
	e = tx.QueryRowContext(ctx, "SELECT request_digest,document,actor FROM management_operations WHERE project_id=$1 AND actor_id=$2 AND idempotency_key=$3", a.ProjectID, a.ActorID, key).Scan(&priorHash, &prior, &priorActorRaw)
	if e == nil {
		if priorHash != requestHash {
			return nil, fault(409, "IDEMPOTENCY_CONFLICT")
		}
		var op Operation
		e = json.Unmarshal(prior, &op)
		if e != nil {
			return nil, e
		}
		var stored Actor
		if e = json.Unmarshal(priorActorRaw, &stored); e != nil {
			return nil, e
		}
		if !intentActorMatches(a, stored) {
			return nil, ErrNotFound
		}
		if internalIntent(a) {
			if e = s.checkOperationWithinTx(ctx, tx, a, op); e != nil {
				return nil, e
			}
		}
		return &op, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	p, storedPlanActor, e := loadPlan(ctx, tx, a.ProjectID, planID)
	if e != nil {
		return nil, e
	}
	if !intentActorMatches(a, storedPlanActor) {
		return nil, ErrNotFound
	}
	if e = s.checkPlanIntentTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return nil, e
	}
	if e = s.loadRecoveryIntentTx(ctx, tx, a, p); e != nil {
		return nil, e
	}
	rev, active, e := head(ctx, tx, a.ProjectID, true)
	if e != nil {
		return nil, e
	}
	if active != nil {
		return nil, fault(409, "PROJECT_BUSY")
	}
	if expected != revision(rev) {
		return nil, fault(409, "VERSION_CONFLICT")
	}
	currentRecovery, e := s.physicalRecoveryImpact(ctx, tx, a, PlanInput{Commands: p.Commands, BaseRevision: p.BaseRevision, RecoveryOperationID: p.RecoveryOperationID})
	if e != nil {
		return nil, e
	}
	if currentRecovery != nil {
		approvedHash, err := digest(p.Impact["physical_recovery"])
		if err != nil {
			return nil, err
		}
		currentHash, err := digest(currentRecovery)
		if err != nil {
			return nil, err
		}
		if approvedHash != currentHash {
			return nil, fault(412, "PLAN_STALE")
		}
	}
	if p.GrantID != a.GrantID || p.ActorID != a.ActorID {
		return nil, ErrNotFound
	}
	if !time.Now().Before(p.ExpiresAt) || p.BaseRevision != revision(rev) {
		return nil, fault(412, "PLAN_STALE")
	}
	if e = needsScopes(p.Commands, a); e != nil {
		return nil, e
	}
	if weak, ok := p.Impact["enforcement_weakening"].(bool); ok && weak && !a.Has("security.weaken") {
		return nil, fault(403, "INSUFFICIENT_SCOPE")
	}
	if _, physical := p.Impact["physical_recovery"]; physical && (!a.Has("indexes.write") || !a.Has("resources.delete")) {
		return nil, fault(403, "INSUFFICIENT_SCOPE")
	}
	var hash string
	var expiry time.Time
	var consumed uuid.NullUUID
	e = tx.QueryRowContext(ctx, "SELECT digest,expires_at,consumed_by FROM management_approvals WHERE project_id=$1 AND id=$2 AND plan_id=$3 AND grant_id=$4 FOR UPDATE", a.ProjectID, approvalID, planID, a.GrantID).Scan(&hash, &expiry, &consumed)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, fault(412, "APPROVAL_INVALID")
	}
	if e != nil {
		return nil, e
	}
	if consumed.Valid || hash != p.Digest || !time.Now().Before(expiry) {
		return nil, fault(412, "APPROVAL_INVALID")
	}
	op := &Operation{ID: uuid.New(), PlanID: planID, ProjectID: a.ProjectID, State: "queued", Steps: []Step{}, ResidualResources: []string{}, ProjectRevision: revision(rev)}
	for _, c := range p.Commands {
		op.Steps = append(op.Steps, Step{ID: c.ID, State: "queued"})
	}
	if e = s.bindOperationIntentTx(ctx, tx, a, p, op); e != nil {
		return nil, e
	}
	b, e := json.Marshal(op)
	if e != nil {
		return nil, e
	}
	actorJSON, e := json.Marshal(a)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO management_operations(id,project_id,plan_id,approval_id,grant_id,actor_id,principal_id,idempotency_key,request_digest,state,document,actor)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'queued',$10,$11)`, op.ID, a.ProjectID, planID, approvalID, a.GrantID, a.ActorID, a.PrincipalID, key, requestHash, b, actorJSON)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_approvals SET consumed_by=$1 WHERE project_id=$2 AND id=$3", op.ID, a.ProjectID, approvalID)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=$1 WHERE project_id=$2", op.ID, a.ProjectID)
	if e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, a, "operation.queued", &planID, &op.ID, &rev, &rev, p.Digest, requestID); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return op, nil
}
func (s *Service) GetOperation(ctx context.Context, a Actor, id uuid.UUID) (*Operation, error) {
	if e := s.intentAccess(ctx, a, "operations.read"); e != nil {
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
	op, stored, e := loadIntentOperation(ctx, tx, a.ProjectID, id)
	if e != nil {
		return nil, e
	}
	if !intentActorMatches(a, stored) {
		return nil, ErrNotFound
	}
	if internalIntent(a) {
		if e = s.checkOperationWithinTx(ctx, tx, a, *op); e != nil {
			return nil, e
		}
	}
	return op, nil
}
func (s *Service) Cancel(ctx context.Context, a Actor, id uuid.UUID, requestID string) (*Operation, error) {
	if e := s.intentAccess(ctx, a, "operations.cancel", "configuration.apply"); e != nil {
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
	preview, stored, e := loadIntentOperation(ctx, tx, a.ProjectID, id)
	if e != nil {
		return nil, e
	}
	if !intentActorMatches(a, stored) {
		return nil, ErrNotFound
	}
	if internalIntent(a) {
		if e = s.checkOperationWithinTx(ctx, tx, a, *preview); e != nil {
			return nil, e
		}
	}
	var b []byte
	var state string
	e = tx.QueryRowContext(ctx, "SELECT document,state FROM management_operations WHERE project_id=$1 AND id=$2 FOR UPDATE", a.ProjectID, id).Scan(&b, &state)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	var op Operation
	if e = json.Unmarshal(b, &op); e != nil {
		return nil, e
	}
	if state != "queued" && state != "running" && state != "cancel_requested" {
		return &op, nil
	}
	if state == "queued" {
		op.State = "cancelled"
		now := time.Now().UTC()
		op.CompletedAt = &now
		_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1 AND active_operation=$2", a.ProjectID, id)
	} else {
		op.State = "cancel_requested"
	}
	if e != nil {
		return nil, e
	}
	b, e = json.Marshal(op)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_operations SET state=$1,document=$2,completed_at=$3 WHERE project_id=$4 AND id=$5", op.State, b, op.CompletedAt, a.ProjectID, id)
	if e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, a, "operation.cancel_requested", &op.PlanID, &id, nil, nil, "", requestID); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return &op, nil
}
