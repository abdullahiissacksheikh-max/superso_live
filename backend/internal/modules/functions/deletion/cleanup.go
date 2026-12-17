package deletion

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

type Lease struct {
	ID, WorkerID uuid.UUID
	Generation   int64
	State        string
}
type Object struct {
	ID                              uuid.UUID
	Kind, SHA256, StorageKey, State string
	SizeBytes                       int64
	Retain                          bool
}
type Snapshot struct {
	ProjectID, FunctionID, OperationID uuid.UUID
	Environment                        string
	Generation, PolicyEpoch            int64
	Leases                             []Lease
	Objects                            []Object
}
type SignedProof struct {
	KeyID              string
	Payload, Signature []byte
}
type Proof struct {
	SnapshotSHA256 string    `json:"snapshot_sha256"`
	IssuedAt       time.Time `json:"issued_at"`
	ExpiresAt      time.Time `json:"expires_at"`
}

// Providers are trusted private services, never tenant callbacks. They must not
// acquire DB locks: the caller holds project/function locks. Drain proves actual
// sandbox/authority teardown, not lease expiry; erasure proves private byte loss
// for every non-Retain object, not a queued storage delete request.
type ProofProvider interface {
	Prove(context.Context, Snapshot) (SignedProof, error)
}

// StorageSettlement is an optional supplemental operational guard retained for
// compatibility. It cannot replace the native ledger/proof validation below.
// It must not commit tx, alter charges or mutate authority/parent rows.
type StorageSettlement func(context.Context, *sql.Tx, Snapshot) error

func verifyProof(proof SignedProof, keys map[string]ed25519.PublicKey, purpose string, snapshot Snapshot, now time.Time) error {
	if len(proof.Payload) == 0 || len(proof.Payload) > 2048 {
		return ErrPending
	}
	key := keys[proof.KeyID]
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte(purpose+"\x00"), proof.Payload...), proof.Signature) {
		return ErrPending
	}
	var p Proof
	if json.Unmarshal(proof.Payload, &p) != nil {
		return ErrPending
	}
	canonical, _ := json.Marshal(p)
	b, _ := json.Marshal(snapshot)
	if !bytes.Equal(canonical, proof.Payload) || p.SnapshotSHA256 != digest(b) || p.IssuedAt.IsZero() || p.IssuedAt.After(now) || !p.ExpiresAt.After(now) || p.ExpiresAt.Sub(p.IssuedAt) > 5*time.Minute {
		return ErrPending
	}
	return nil
}

const objectOwners = `SELECT o.id,o.kind,o.sha256,o.storage_key,o.state,o.size_bytes,
 EXISTS(SELECT 1 FROM functions_sources s WHERE s.object_id=o.id AND s.function_id!=$1) OR
 EXISTS(SELECT 1 FROM functions_versions v WHERE v.object_id=o.id AND v.function_id!=$1) OR
 EXISTS(SELECT 1 FROM functions_executions e WHERE (e.input_object_id=o.id OR e.result_object_id=o.id) AND e.function_id!=$1) OR
 EXISTS(SELECT 1 FROM functions_outbox b WHERE b.payload_object_id=o.id) OR
 EXISTS(SELECT 1 FROM functions_service_operations so JOIN functions_executions e ON e.id=so.execution_id WHERE so.result_object_id=o.id AND e.function_id!=$1) OR
 EXISTS(SELECT 1 FROM functions_log_chunks lc LEFT JOIN functions_builds b ON b.id=lc.build_id LEFT JOIN functions_deployments d ON d.id=lc.deployment_id LEFT JOIN functions_attempts a ON a.id=lc.attempt_id LEFT JOIN functions_executions e ON e.id=a.execution_id WHERE lc.object_id=o.id AND coalesce(b.function_id,d.function_id,e.function_id)!=$1)
 FROM functions_objects o WHERE o.project_id=$2 AND o.environment=$3 AND (
 EXISTS(SELECT 1 FROM functions_sources s WHERE s.object_id=o.id AND s.function_id=$1) OR
 EXISTS(SELECT 1 FROM functions_versions v WHERE v.object_id=o.id AND v.function_id=$1) OR
 EXISTS(SELECT 1 FROM functions_executions e WHERE (e.input_object_id=o.id OR e.result_object_id=o.id) AND e.function_id=$1) OR
 EXISTS(SELECT 1 FROM functions_service_operations so JOIN functions_executions e ON e.id=so.execution_id WHERE so.result_object_id=o.id AND e.function_id=$1) OR
 EXISTS(SELECT 1 FROM functions_log_chunks lc LEFT JOIN functions_builds b ON b.id=lc.build_id LEFT JOIN functions_deployments d ON d.id=lc.deployment_id LEFT JOIN functions_attempts a ON a.id=lc.attempt_id LEFT JOIN functions_executions e ON e.id=a.execution_id WHERE lc.object_id=o.id AND coalesce(b.function_id,d.function_id,e.function_id)=$1)) ORDER BY o.id FOR UPDATE OF o`

// Cleanup only completes after durable worker settlement and two independently
// authenticated exact-snapshot proofs. Missing services leave the durable M05
// operation draining; they never manufacture physical-deletion success.
func (s *Store) Cleanup(ctx context.Context, p Principal, oid uuid.UUID) (Operation, error) {
	var op Operation
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return op, e
	}
	defer tx.Rollback()
	env, e := lockProject(ctx, tx, p, true)
	if e != nil {
		return op, e
	}
	op, e = getOperation(ctx, tx, p, env, oid)
	if e != nil {
		return op, e
	}
	if op.Kind != "function_delete" {
		return op, ErrConflict
	}
	if op.State == "succeeded" {
		return op, tx.Commit()
	}
	snap := Snapshot{ProjectID: p.ProjectID, FunctionID: op.ResourceID, OperationID: oid, Environment: env, Leases: []Lease{}, Objects: []Object{}}
	var state string
	e = tx.QueryRowContext(ctx, `SELECT generation,policy_epoch,state FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, op.ResourceID, p.ProjectID, env).Scan(&snap.Generation, &snap.PolicyEpoch, &state)
	if e != nil {
		return op, e
	}
	if state != "deleting" {
		return op, ErrConflict
	}
	if _, e = tx.ExecContext(ctx, `SELECT id FROM functions_operations WHERE id=$1 FOR UPDATE`, oid); e != nil {
		return op, e
	}
	var unsettled bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_jobs WHERE function_id=$1 AND state!='terminal') OR EXISTS(SELECT 1 FROM functions_reservations r WHERE r.settled_at IS NULL AND (r.build_id IN(SELECT id FROM functions_builds WHERE function_id=$1) OR r.execution_id IN(SELECT id FROM functions_executions WHERE function_id=$1)))`, op.ResourceID).Scan(&unsettled)
	if e != nil {
		return op, e
	}
	if unsettled || s.Drainer == nil || s.Eraser == nil {
		return op, ErrPending
	}
	rows, e := tx.QueryContext(ctx, `SELECT l.id,l.worker_id,l.generation,l.state FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.function_id=$1 ORDER BY l.id`, op.ResourceID)
	if e != nil {
		return op, e
	}
	for rows.Next() {
		var l Lease
		if e = rows.Scan(&l.ID, &l.WorkerID, &l.Generation, &l.State); e != nil {
			rows.Close()
			return op, e
		}
		snap.Leases = append(snap.Leases, l)
		if len(snap.Leases) > 10000 {
			rows.Close()
			return op, ErrPending
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return op, e
	}
	rows, e = tx.QueryContext(ctx, objectOwners, op.ResourceID, p.ProjectID, env)
	if e != nil {
		return op, e
	}

	for rows.Next() {
		var o Object
		if e = rows.Scan(&o.ID, &o.Kind, &o.SHA256, &o.StorageKey, &o.State, &o.SizeBytes, &o.Retain); e != nil {
			rows.Close()
			return op, e
		}
		snap.Objects = append(snap.Objects, o)
		if len(snap.Objects) > 10000 {
			rows.Close()
			return op, ErrPending
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return op, e
	}
	drain, e := s.Drainer.Prove(ctx, cloneSnapshot(snap))
	if e != nil {
		return op, ErrPending
	}
	// Authenticate actual drain before permitting irreversible byte erasure.
	var drainedAt time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&drainedAt); e != nil {
		return op, e
	}
	if verifyProof(drain, s.DrainKeys, "superso.functions.function-drained/1", snap, drainedAt) != nil {
		return op, ErrPending
	}
	erasure, e := s.Eraser.Prove(ctx, cloneSnapshot(snap))
	if e != nil {
		return op, ErrPending
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return op, e
	}
	if verifyProof(drain, s.DrainKeys, "superso.functions.function-drained/1", snap, now) != nil || verifyProof(erasure, s.ErasureKeys, "superso.functions.function-erased/1", snap, now) != nil {
		return op, ErrPending
	}
	if s.SettleStorage != nil {
		if e = s.SettleStorage(ctx, tx, cloneSnapshot(snap)); e != nil {
			return op, ErrPending
		}
	}
	finalize, e := s.releaseLedger(ctx, tx, snap, erasure)
	if e != nil {
		return op, ErrPending
	}
	for _, q := range eraseQueries {
		if _, e = tx.ExecContext(ctx, q, op.ResourceID, p.ProjectID, env); e != nil {
			return op, e
		}
	}
	for _, o := range snap.Objects {
		if !o.Retain {
			if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET state='deleted',updated_at=clock_timestamp() WHERE id=$1`, o.ID); e != nil {
				return op, e
			}
		}
	}
	if e = finalize(); e != nil {
		return op, ErrPending
	}
	// Never let a slow transactional settlement or metadata sweep outlive proofs.
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return op, e
	}
	if verifyProof(drain, s.DrainKeys, "superso.functions.function-drained/1", snap, now) != nil || verifyProof(erasure, s.ErasureKeys, "superso.functions.function-erased/1", snap, now) != nil {
		return op, ErrPending
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_functions SET state='deleted',deleted_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, op.ResourceID); e != nil {
		return op, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_operations SET state='succeeded',completed_at=clock_timestamp(),error_code=NULL,updated_at=clock_timestamp() WHERE id=$1`, oid); e != nil {
		return op, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'owner','function.purge',$4,$5,'succeeded','{}',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), op.ResourceID, uuid.New()); e != nil {
		return op, e
	}
	op, e = getOperation(ctx, tx, p, env, oid)
	if e != nil {
		return op, e
	}
	return op, tx.Commit()
}

func cloneSnapshot(s Snapshot) Snapshot {
	s.Leases = append([]Lease{}, s.Leases...)
	s.Objects = append([]Object{}, s.Objects...)
	return s
}
