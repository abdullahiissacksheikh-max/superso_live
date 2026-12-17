package workerengine

import (
	"context"
	"database/sql"
)

// A durable broker intent is an effect-initiation boundary. Losing its outcome
// is not proof of no effect, even if the guest subsequently reports success.
func brokerEffectsUnknown(ctx context.Context, tx *sql.Tx, j Job, l Lease) (bool, error) {
	if j.Kind != "execution" {
		return false, nil
	}
	if j.ExecutionID == nil || l.ExecutionAttemptID == nil {
		return false, ErrUnavailable
	}
	var prior string
	var pending bool
	e := tx.QueryRowContext(ctx, `SELECT a.side_effect_state,EXISTS(SELECT 1 FROM functions_service_operations op WHERE op.execution_id=a.execution_id AND op.project_id=a.project_id AND op.environment=a.environment AND op.state IN ('pending','uncertain')) OR EXISTS(SELECT 1 FROM functions_attempts prior WHERE prior.execution_id=a.execution_id AND prior.project_id=a.project_id AND prior.environment=a.environment AND prior.side_effect_state!='none') FROM functions_attempts a JOIN functions_job_leases l ON l.execution_attempt_id=a.id AND l.execution_id=a.execution_id AND l.worker_id=a.worker_id AND l.generation=a.lease_generation WHERE a.id=$1 AND a.execution_id=$2 AND a.project_id=$3 AND a.environment=$4 AND l.id=$5`, l.ExecutionAttemptID, j.ExecutionID, j.ProjectID, j.Environment, l.LeaseID).Scan(&prior, &pending)
	if e != nil {
		return false, ErrUnavailable
	}
	return prior != "none" || pending, nil
}
func preserveBrokerUncertainty(ctx context.Context, tx *sql.Tx, j Job, l Lease, f Finish) (Finish, error) {
	unknown, e := brokerEffectsUnknown(ctx, tx, j, l)
	if e != nil {
		return Finish{}, e
	}
	if unknown {
		f.Outcome = "uncertain"
		f.ErrorCode = "UNCERTAIN_EFFECTS"
		f.Output = nil
		f.ArtifactID = nil
		f.ProtocolValid = nil
	}
	return f, nil
}
