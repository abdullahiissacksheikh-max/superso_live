package custody

import (
	"bytes"
	"context"
	"crypto/hmac"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// TriggerJobs has no owner, API-key or caller-principal fallback. The engine
// still owns the lease, peer, fencing and runtime checks.
type TriggerJobs struct {
	Documents *DocumentIngress
	DB        *sql.DB
	Schedules *triggerauthority.Checker
	HTTP      *HTTPIngress
}

func (t *TriggerJobs) Database() *sql.DB {
	if t == nil {
		return nil
	}
	return t.DB
}

func (t *TriggerJobs) AuthorizeJob(ctx context.Context, tx *sql.Tx, j w.Job) error {
	if t == nil || t.DB == nil || tx == nil || j.ActorType != "trigger" || j.Kind != "execution" || j.ActorKeyID != nil || j.SubjectID != nil || j.ExecutionID == nil || j.DeploymentID == nil || j.ConfigurationID == nil || j.ResourceID != *j.ExecutionID {
		return ErrUnavailable
	}
	var ok bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_jobs WHERE id=$1 AND kind='execution' AND execution_id=$2 AND project_id=$3 AND environment=$4 AND function_id=$5 AND deadline_at=$6 AND deadline_at>clock_timestamp() AND state IN('queued','leased','running','retry_wait'))`, j.ID, j.ExecutionID, j.ProjectID, j.Environment, j.FunctionID, j.DeadlineAt).Scan(&ok) != nil || !ok {
		return ErrUnavailable
	}
	var schedule bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_deliveries WHERE execution_id=$1)`, j.ExecutionID).Scan(&schedule) != nil {
		return ErrUnavailable
	}
	if schedule {
		if t.Schedules == nil {
			return ErrUnavailable
		}
		p, e := t.Schedules.Authorize(ctx, tx, triggerauthority.Scope{ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, ExecutionID: *j.ExecutionID})
		if e != nil || p.PolicyEpoch != j.PolicyEpoch || p.ConfigurationID != *j.ConfigurationID || p.DeploymentID != *j.DeploymentID || !p.DeadlineAt.Equal(j.DeadlineAt) {
			return ErrUnavailable
		}
		return nil
	}
	if t.Documents != nil {
		var document bool
		if t.Documents.DocumentDatabase() != t.DB || tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM functions_deliveries WHERE document_execution_id=$1)", j.ExecutionID).Scan(&document) != nil {
			return ErrUnavailable
		}
		if document {
			return t.Documents.authorizeJob(ctx, tx, j)
		}
	}
	if t.HTTP == nil || t.HTTP.auth.Database() != t.DB || t.HTTP.policy.Database() != t.DB {
		return ErrUnavailable
	}
	return t.HTTP.authorizeJob(ctx, tx, j)
}

func (s *HTTPIngress) authorizeJob(ctx context.Context, tx *sql.Tx, j w.Job) error {
	if (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, true) != nil {
		return ErrUnavailable
	}
	var p execution.HTTPProof
	var body []byte
	var trigger uuid.UUID
	if tx.QueryRowContext(ctx, `SELECT d.trigger_id,d.http_admission_proof FROM functions_deliveries d
 JOIN functions_triggers t ON t.id=d.trigger_id AND t.project_id=d.project_id AND t.environment=d.environment
 JOIN functions_executions e ON e.id=d.http_execution_id AND e.function_id=t.function_id AND e.project_id=d.project_id AND e.environment=d.environment
 JOIN functions_reservations r ON r.execution_id=e.id AND r.project_id=e.project_id AND r.environment=e.environment
 WHERE d.http_execution_id=$1 AND d.project_id=$2 AND d.environment=$3 AND t.function_id=$4
 AND t.revision=d.trigger_revision AND d.trigger_snapshot=to_jsonb(t)
 AND d.id::text=d.http_admission_proof->>'DeliveryID' AND d.event_id::text=d.http_admission_proof->>'EventID' AND d.payload_hash=d.http_admission_proof->>'RawSHA'
 AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.deployment_id=$5
 AND e.state IN('queued','leased','running','retry_wait') AND e.cancel_requested_at IS NULL AND e.deadline_at=$6 AND e.deadline_at>clock_timestamp()
 AND e.input_object_id::text=d.http_admission_proof->>'ObjectID' AND r.id::text=d.http_admission_proof->>'ReservationID'
 AND r.kind='execution' AND r.settled_at IS NULL AND r.expires_at=e.deadline_at AND functions_impl011_known_budget(e.id,r.budget)
 FOR UPDATE OF d,t,e,r`, j.ExecutionID, j.ProjectID, j.Environment, j.FunctionID, j.DeploymentID, j.DeadlineAt).Scan(&trigger, &body) != nil {
		return ErrUnavailable
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(&p) != nil || p.Schema != "signed_http/1" || p.Scope.TriggerID != trigger || p.Scope.FunctionPolicyEpoch != j.PolicyEpoch || p.ExecutionID != *j.ExecutionID || p.DeploymentID != *j.DeploymentID || p.ConfigurationID != *j.ConfigurationID || p.JobID != j.ID || !p.Deadline.Equal(j.DeadlineAt) || len(p.MAC) != 64 {
		return ErrUnavailable
	}
	// No tenant key retrieval. Re-read retained-secret authority on both sides
	// of independently authorized input retrieval in this leased transaction.
	read := func() (string, error) {
		var state httpAuthState
		a := &state.scope
		if tx.QueryRowContext(ctx, httpAuthStateSQL, trigger).Scan(&a.ProjectID, &a.FunctionID, &a.TriggerID, &a.SecretID, &a.SecretVersionID, &a.Environment, &a.KeyID, &a.TriggerRevision, &a.FunctionPolicyEpoch, &a.SecretPolicyEpoch, &a.SecretVersion, &state.hash, &state.now) != nil || *a != p.Scope || !p.Deadline.After(state.now) {
			return "", ErrUnavailable
		}
		return state.hash, nil
	}
	before, e := read()
	native, err := p.Snapshot(ctx, tx)
	if e != nil || err != nil || s.auth.policy.AllowHTTPSecretUse(ctx, tx, p.Scope) != nil || s.qualify(ctx, tx, p, false) != nil || !hmac.Equal([]byte(s.mac(p)), []byte(p.MAC)) {
		return ErrUnavailable
	}
	raw, e := s.readInput(ctx, tx, p)
	clear(raw)
	after, err := read()
	final, fe := p.Snapshot(ctx, tx)
	if e != nil || err != nil || fe != nil || before != after || native != final {
		return ErrUnavailable
	}
	return nil
}
