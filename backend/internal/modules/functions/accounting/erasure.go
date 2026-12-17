package accounting

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"time"
)

// ReleaseErased must follow authenticated exact physical erasure. Unknown legacy
// objects never receive a guessed refund. Shared objects must be excluded by the
// caller's ancestry-aware deletion snapshot; this method does not sever refs.
func (l Ledger) ReleaseErased(ctx context.Context, tx *sql.Tx, s Scope, ids []uuid.UUID, proof []byte) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if l.Erasures == nil {
		return 0, ErrUnavailable
	}
	ids, e := ordered(ids)
	if e != nil {
		return 0, e
	}
	q, e := lockQuota(ctx, tx, s, false)
	if e != nil {
		return 0, e
	}
	objects := []Object{}
	charges := []Charge{}
	var delta int64
	for _, id := range ids {
		c, e := row(ctx, tx, s, id)
		if e != nil {
			return 0, e
		}
		if shared, err := sharedObject(ctx, tx, id); err != nil {
			return 0, err
		} else if shared {
			return 0, ErrConflict
		}
		objects = append(objects, c.Object)
		charges = append(charges, c)
		if c.State == "charged" {
			if !c.Bytes.Valid || c.Bytes.Int64 < 0 || c.Bytes.Int64 > q.Used-delta {
				return 0, ErrUnknown
			}
			delta += c.Bytes.Int64
		} else if c.State != "uncharged" && c.State != "released" {
			return 0, ErrUnknown
		}
	}
	evidence, e := l.Erasures.Verify(ctx, tx, s, append([]Object{}, objects...), append([]byte{}, proof...))
	if e != nil || !validDigest(evidence) {
		return 0, ErrUnavailable
	}
	for _, c := range charges {
		if c.State == "released" && (!c.ReleaseEvidence.Valid || c.ReleaseEvidence.String != evidence) {
			return 0, ErrConflict
		}
	}
	for _, c := range charges {
		if c.State == "released" {
			continue
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='released',storage_released_at=clock_timestamp(),storage_release_evidence_sha256=$2,updated_at=clock_timestamp() WHERE id=$1`, c.Object.ID, evidence); e != nil {
			return 0, e
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes-$2,updated_at=clock_timestamp() WHERE project_id=$1`, s.ProjectID, delta); e != nil {
		return 0, e
	}
	return delta, nil
}

// FinalizeUnreferenced runs only after descendant cleanup, in the same tx as
// ReleaseErased. Deleting the old row preserves canonical digest uniqueness for
// a future fresh UUID/storage key; the external gateway keeps its durable old-ID
// erasure journal. No old storage key/ID is recycled. FKs are a final safeguard.
func (l Ledger) FinalizeUnreferenced(ctx context.Context, tx *sql.Tx, s Scope, ids []uuid.UUID, evidence string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if !validDigest(evidence) {
		return ErrInvalid
	}
	ids, e := ordered(ids)
	if e != nil {
		return e
	}
	if _, e = lockQuota(ctx, tx, s, false); e != nil {
		return e
	}
	for _, id := range ids {
		c, e := row(ctx, tx, s, id)
		if e != nil {
			return e
		}
		if c.State != "released" || !c.ReleaseEvidence.Valid || c.ReleaseEvidence.String != evidence {
			return ErrConflict
		}
		var refs bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_sources WHERE object_id=$1) OR EXISTS(SELECT 1 FROM functions_versions WHERE object_id=$1) OR EXISTS(SELECT 1 FROM functions_executions WHERE input_object_id=$1 OR result_object_id=$1) OR EXISTS(SELECT 1 FROM functions_log_chunks WHERE object_id=$1) OR EXISTS(SELECT 1 FROM functions_outbox WHERE payload_object_id=$1) OR EXISTS(SELECT 1 FROM functions_service_operations WHERE result_object_id=$1)`, id).Scan(&refs)
		if e != nil {
			return e
		}
		if refs {
			return ErrConflict
		}
	}
	for _, id := range ids {
		if _, e = tx.ExecContext(ctx, `DELETE FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3`, id, s.ProjectID, s.Environment); e != nil {
			return e
		}
	}
	return nil
}

func sharedObject(ctx context.Context, tx *sql.Tx, id uuid.UUID) (bool, error) {
	var shared bool
	e := tx.QueryRowContext(ctx, `SELECT (SELECT count(DISTINCT function_id) FROM (
 SELECT function_id FROM functions_sources WHERE object_id=$1 UNION ALL
 SELECT function_id FROM functions_versions WHERE object_id=$1 UNION ALL
 SELECT function_id FROM functions_executions WHERE input_object_id=$1 OR result_object_id=$1 UNION ALL
 SELECT e.function_id FROM functions_service_operations so JOIN functions_executions e ON e.id=so.execution_id WHERE so.result_object_id=$1 UNION ALL
 SELECT coalesce(b.function_id,d.function_id,e.function_id) FROM functions_log_chunks l LEFT JOIN functions_builds b ON b.id=l.build_id LEFT JOIN functions_deployments d ON d.id=l.deployment_id LEFT JOIN functions_attempts a ON a.id=l.attempt_id LEFT JOIN functions_executions e ON e.id=a.execution_id WHERE l.object_id=$1
 ) refs)>1 OR EXISTS(SELECT 1 FROM functions_outbox WHERE payload_object_id=$1)`, id).Scan(&shared)
	return shared, e
}
