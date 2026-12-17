package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// The recovery receipt binds the exact prior operation document. Cleanup never
// implicitly replays its commands, and a later plan observes the real catalog.
func (s *Service) physicalRecoveryImpact(ctx context.Context, tx *sql.Tx, a Actor, input PlanInput) (map[string]any, error) {
	var others bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM management_operations WHERE project_id=$1 AND state='recovery_required' AND COALESCE(document->>'phase','') NOT IN ('','recovered') AND ($2::uuid IS NULL OR id<>$2))`, a.ProjectID, input.RecoveryOperationID).Scan(&others)
	if e != nil {
		return nil, e
	}
	if others {
		return nil, fault(409, "RECOVERY_REQUIRED")
	}
	if input.RecoveryOperationID == nil {
		return nil, nil
	}
	var raw []byte
	if e = tx.QueryRowContext(ctx, "SELECT document FROM management_operations WHERE project_id=$1 AND id=$2", a.ProjectID, *input.RecoveryOperationID).Scan(&raw); e != nil {
		return nil, e
	}
	var prior Operation
	if e = json.Unmarshal(raw, &prior); e != nil {
		return nil, e
	}
	if prior.Phase == "" {
		return nil, nil
	}
	if prior.Phase == "recovered" {
		return nil, fault(409, "RECOVERY_ALREADY_COMPLETED")
	}
	if len(input.Commands) > 0 || len(input.Configuration) > 0 {
		return nil, fault(422, "RECOVERY_MUST_BE_CLEANUP_ONLY")
	}
	if !a.Has("indexes.write") || !a.Has("resources.delete") {
		return nil, fault(403, "INSUFFICIENT_SCOPE")
	}
	previousPlan, _, e := loadPlan(ctx, tx, a.ProjectID, prior.PlanID)
	if e != nil {
		return nil, e
	}
	if e = needsScopes(previousPlan.Commands, a); e != nil {
		return nil, e
	}
	hash, e := digest(prior)
	if e != nil {
		return nil, e
	}
	return map[string]any{"operation_id": prior.ID.String(), "phase": prior.Phase, "document_digest": hash, "resources": prior.ResidualResources, "effect": "finish retirement of activated generations or abort unactivated candidates; cancelled catalog definitions remain discoverable and reserved until a separately approved deletion or rebuild"}, nil
}

func (s *Service) recoverPrepared(ctx context.Context, claimed Operation, lease uuid.UUID, adapter PreparedAdapter) (bool, error) {
	tx, current, a, p, _, deadline, e := s.preparedTx(ctx, claimed.ProjectID, claimed.ID, lease, "")
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	receipt, physical := p.Impact["physical_recovery"]
	if p.RecoveryOperationID == nil || !physical {
		return false, nil
	}
	var expected struct {
		OperationID string `json:"operation_id"`
		Phase       string `json:"phase"`
		Digest      string `json:"document_digest"`
	}
	raw, e := json.Marshal(receipt)
	if e != nil {
		return false, e
	}
	if e = json.Unmarshal(raw, &expected); e != nil {
		return false, e
	}
	var priorRaw, actorRaw []byte
	e = tx.QueryRowContext(ctx, "SELECT document,actor FROM management_operations WHERE project_id=$1 AND id=$2", current.ProjectID, *p.RecoveryOperationID).Scan(&priorRaw, &actorRaw)
	if e != nil {
		return false, e
	}
	var prior Operation
	var priorActor Actor
	if e = json.Unmarshal(priorRaw, &prior); e != nil {
		return false, e
	}
	if e = json.Unmarshal(actorRaw, &priorActor); e != nil {
		return false, e
	}
	hash, e := digest(prior)
	if e != nil {
		return false, e
	}
	if e = s.checkRecoveryIntentTx(ctx, tx, a, p, prior, priorActor); e != nil {
		return false, e
	}
	if hash != expected.Digest || prior.Phase != expected.Phase || prior.ID.String() != expected.OperationID || priorActor.ActorID != a.ActorID || !samePrincipal(priorActor.PrincipalID, a.PrincipalID) {
		return false, fault(409, "VERSION_CONFLICT")
	}
	if e = tx.Rollback(); e != nil {
		return false, e
	}
	cleanupCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if deadline.Before(time.Now().Add(20 * time.Second)) {
		var stop context.CancelFunc
		cleanupCtx, stop = context.WithDeadline(cleanupCtx, deadline)
		defer stop()
	}
	if prior.Phase == "activated" {
		e = adapter.Retire(cleanupCtx, current.ProjectID, prior.ID)
	} else {
		e = adapter.Abort(cleanupCtx, current.ProjectID, prior.ID)
	}
	if e != nil {
		return false, e
	}
	var rev int64
	tx, current, a, p, rev, _, e = s.preparedTx(ctx, claimed.ProjectID, claimed.ID, lease, "")
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	if e = tx.QueryRowContext(ctx, "SELECT document FROM management_operations WHERE project_id=$1 AND id=$2 FOR UPDATE", current.ProjectID, prior.ID).Scan(&priorRaw); e != nil {
		return false, e
	}
	var check Operation
	if e = json.Unmarshal(priorRaw, &check); e != nil {
		return false, e
	}
	hash, e = digest(check)
	if e != nil {
		return false, e
	}
	if hash != expected.Digest {
		return false, fault(409, "VERSION_CONFLICT")
	}
	if e = s.checkRecoveryIntentTx(ctx, tx, a, p, prior, priorActor); e != nil {
		return false, e
	}
	if prior.Phase == "activated" {
		previousPlan, _, err := loadPlan(ctx, tx, current.ProjectID, prior.PlanID)
		if err != nil {
			return false, err
		}
		prior.Steps, e = adapter.Finalize(withActor(ctx, a), tx, current.ProjectID, prior.ID, previousPlan.Commands, prior.Steps)
		if e != nil {
			return false, e
		}
	} else {
		for i := range prior.Steps {
			prior.Steps[i].State = "not_applied"
		}
	}
	prior.Phase = "recovered"
	prior.State = "failed"
	prior.ResidualResources = []string{}
	raw, e = json.Marshal(prior)
	if e != nil {
		return false, e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='failed',document=$1 WHERE project_id=$2 AND id=$3", raw, current.ProjectID, prior.ID); e != nil {
		return false, e
	}
	if e = audit(ctx, tx, a, "operation.recovery_completed", &p.ID, &current.ID, nil, nil, p.Digest, ""); e != nil {
		return false, e
	}
	after, e := s.preparedSnapshot(withActor(ctx, a), tx, current, rev, false)
	if e != nil {
		return false, e
	}
	current.State = "succeeded"
	current.Phase = "retired"
	current.ProjectRevision = revision(after)
	current.ResidualResources = []string{}
	current.Steps = []Step{}
	now := time.Now().UTC()
	current.CompletedAt = &now
	raw, e = json.Marshal(current)
	if e != nil {
		return false, e
	}
	if e = s.checkOperationWithinTx(ctx, tx, a, current); e != nil {
		return false, e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE management_operations SET state='succeeded',document=$1,completed_at=$2,lease_until=NULL,lease_id=NULL WHERE project_id=$3 AND id=$4 AND lease_id=$5", raw, now, current.ProjectID, current.ID, lease); e != nil {
		return false, e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1 AND active_operation=$2", current.ProjectID, current.ID); e != nil {
		return false, e
	}
	if e = audit(ctx, tx, a, "operation.succeeded", &p.ID, &current.ID, &rev, &after, p.Digest, ""); e != nil {
		return false, e
	}
	if e = commitPrepared(tx); e != nil {
		return false, e
	}
	return true, nil
}
func samePrincipal(a, b *uuid.UUID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
