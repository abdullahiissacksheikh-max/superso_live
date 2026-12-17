package execution

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func expectedReservation(l management.ResourceLimits, r management.RetryPolicy) (reservation, error) {
	if l.DeadlineSeconds < 1 || l.DeadlineSeconds > 60 || l.MemoryMiB < 128 || l.MemoryMiB > 512 || l.CPUMillis < 100 || l.CPUMillis > 1000 || l.TmpMiB < 1 || l.TmpMiB > 64 || r.MaxAttempts < 1 || r.MaxAttempts > 3 || r.Mode != "none" && r.Mode != "idempotent" || r.Mode == "none" && r.MaxAttempts != 1 || r.SideEffects != "none" && r.SideEffects != "broker_idempotent" {
		return reservation{}, ErrUnavailable
	}
	return reservation{Schema: "superso.functions.execution-reservation/1", StorageBytes: int64((256<<10)+(1<<20)) * int64(r.MaxAttempts), CPUMillis: int64(l.DeadlineSeconds * l.CPUMillis), MemoryMiBMillis: int64(l.MemoryMiB) * int64(l.DeadlineSeconds) * 1000, MaxAttempts: r.MaxAttempts}, nil
}

// checkedReservation compares every counter with the immutable deployment's
// pinned configuration, not just a recognizable schema tag. Corrupt budgets must
// never be marked settled while leaking or undercharging held capacity.
func checkedReservation(ctx context.Context, tx *sql.Tx, execution uuid.UUID, encoded []byte) (reservation, error) {
	var out reservation
	if fnruntime.ValidateJSON(encoded, 4096) != nil {
		return out, ErrUnavailable
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(encoded, &fields) != nil || len(fields) != 5 {
		return out, ErrUnavailable
	}
	for _, name := range []string{"schema", "storage_bytes", "cpu_ms", "memory_mib_ms", "max_attempts"} {
		if fields[name] == nil {
			return out, ErrUnavailable
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&out) != nil {
		return reservation{}, ErrUnavailable
	}
	var rawLimits, rawRetry []byte
	var ancestry bool
	err := tx.QueryRowContext(ctx, `SELECT c.limits,c.retry_policy,
 c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id AND r.project_id=e.project_id AND r.environment=e.environment AND r.expires_at=e.deadline_at
 FROM functions_executions e JOIN functions_deployments d ON d.id=e.deployment_id JOIN functions_configurations c ON c.id=d.configuration_id JOIN functions_reservations r ON r.execution_id=e.id AND r.kind='execution' WHERE e.id=$1 FOR SHARE OF d,c`, execution).Scan(&rawLimits, &rawRetry, &ancestry)
	if err != nil || !ancestry {
		return reservation{}, ErrUnavailable
	}
	var limits management.ResourceLimits
	var retry management.RetryPolicy
	if fnruntime.ValidateJSON(rawLimits, 4096) != nil || fnruntime.ValidateJSON(rawRetry, 4096) != nil || json.Unmarshal(rawLimits, &limits) != nil || json.Unmarshal(rawRetry, &retry) != nil {
		return reservation{}, ErrUnavailable
	}
	expected, err := expectedReservation(limits, retry)
	if err != nil || out != expected {
		return reservation{}, ErrUnavailable
	}
	return out, nil
}

// ExecutionReservationValidator validates immutable accounting only. Revoked
// runtime/secret/actor authority must not prevent safe canceled-work settlement.
type ExecutionReservationValidator struct{}

func (ExecutionReservationValidator) Validate(ctx context.Context, tx *sql.Tx, r accounting.Reservation) (int64, error) {
	if r.Kind != "execution" || !r.ExecutionID.Valid || r.BuildID.Valid {
		return 0, accounting.ErrUnknown
	}
	var scoped bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_reservations WHERE id=$1 AND execution_id=$2 AND project_id=$3 AND environment=$4 AND kind='execution')`, r.ID, r.ExecutionID.UUID, r.Scope.ProjectID, r.Scope.Environment).Scan(&scoped); err != nil || !scoped {
		return 0, accounting.ErrUnknown
	}
	budget, err := checkedReservation(ctx, tx, r.ExecutionID.UUID, r.Budget)
	if err != nil {
		return 0, accounting.ErrUnknown
	}
	return budget.StorageBytes, nil
}
func settleUnstartedReservation(ctx context.Context, tx *sql.Tx, scope accounting.Scope, id uuid.UUID) error {
	ledger := accounting.Ledger{Reservations: ExecutionReservationValidator{}}
	if err := ledger.LockScope(ctx, tx, scope, false); err != nil {
		return ErrUnavailable
	}
	var rid uuid.UUID
	var valid bool
	if err := tx.QueryRowContext(ctx, `SELECT id,settled_at IS NULL AND charged_storage_bytes=0 FROM functions_reservations WHERE execution_id=$1 AND project_id=$2 AND environment=$3 AND kind='execution'`, id, scope.ProjectID, scope.Environment).Scan(&rid, &valid); err != nil || !valid {
		return ErrUnavailable
	}
	if _, err := ledger.SettleReservation(ctx, tx, scope, rid); err != nil {
		return ErrUnavailable
	}
	return nil
}
