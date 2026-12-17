// Package persistence implements shared transactional safety boundaries for the
// Functions control plane. It never starts workers or applies migrations.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound           = errors.New("functions: resource not found")
	ErrProjectUnavailable = errors.New("functions: project unavailable")
	ErrGenerationConflict = errors.New("functions: generation conflict")
	ErrNotReady           = errors.New("functions: deployment not ready")
)

type Scope struct {
	ProjectID, OwnerID uuid.UUID
	Environment        string
}
type Audit struct {
	ActorID, ActorType, Action string
	RequestID, IdempotencyKey  uuid.UUID
}

// ActivationValidator is a trusted service-layer hook. It must verify signed
// artifact readiness, immutable configuration/grant usability and whether any
// policy reduction requires fencing old capabilities. It runs inside row locks.
// A nil validator fails closed; database ready state is insufficient evidence.
type ActivationValidator func(context.Context, *sql.Tx, Scope, uuid.UUID, uuid.UUID) (revokeExisting bool, err error)
type Store struct {
	db                 *sql.DB
	validateActivation ActivationValidator
}

func NewWithActivationValidator(db *sql.DB, v ActivationValidator) *Store {
	return &Store{db: db, validateActivation: v}
}

func New(db *sql.DB) *Store { return &Store{db: db} }

// projectTransaction serializes Functions mutations with the project row. All
// integrating project relabel/delete paths must take the same row lock. A caller
// cannot select a foreign owner's project by supplying its ID or environment.
// No automatic retries occur: callbacks may not be safe to replay.
func (s *Store) projectTransaction(ctx context.Context, scope Scope, fn func(*sql.Tx) error) error {
	if s == nil || s.db == nil || fn == nil {
		return ErrProjectUnavailable
	}
	if scope.ProjectID == uuid.Nil || scope.OwnerID == uuid.Nil {
		return ErrNotFound
	}
	if scope.Environment != "development" && scope.Environment != "production" {
		return ErrProjectUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); err != nil {
		return err
	}
	var environment, status string
	var archived bool
	err = tx.QueryRowContext(ctx, `SELECT environment::text,status::text,is_archived FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, scope.ProjectID, scope.OwnerID).Scan(&environment, &status, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if environment != scope.Environment || status != "active" || archived {
		return ErrProjectUnavailable
	}
	fenced, err := projectDeletionFence(ctx, tx, scope.ProjectID)
	if err != nil {
		return err
	}
	if fenced {
		return ErrProjectUnavailable
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// The retained project deletion fence also denies new authority during external
// cleanup and after a failed cleanup attempt, independently of a function state.
func projectDeletionFence(ctx context.Context, tx *sql.Tx, id uuid.UUID) (bool, error) {
	var fenced bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, id).Scan(&fenced)
	return fenced, err
}

func appendAudit(ctx context.Context, tx *sql.Tx, scope Scope, resource uuid.UUID, audit Audit, metadata any) error {
	if audit.RequestID == uuid.Nil || audit.ActorID == "" || audit.ActorType == "" || audit.Action == "" {
		return errors.New("functions: missing audit identity")
	}
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,$3,$4,$5,$6,$7,'succeeded',$8)`, scope.ProjectID, scope.Environment, audit.ActorID, audit.ActorType, audit.Action, resource, audit.RequestID, data)
	return err
}

// Disable fences live capabilities immediately; worker teardown remains the
// supervisor's responsibility. Repeated disable does not advance the fence.
func disableTx(ctx context.Context, tx *sql.Tx, scope Scope, function uuid.UUID, expected int64, audit Audit) error {
	var state string
	var generation int64
	err := tx.QueryRowContext(ctx, `SELECT state,generation FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR UPDATE`, scope.ProjectID, scope.Environment, function).Scan(&state, &generation)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if state == "deleting" || state == "deleted" {
		return ErrNotFound
	}
	if generation != expected {
		return ErrGenerationConflict
	}
	if state == "disabled" {
		return nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_functions SET enabled=false,state='disabled',generation=generation+1,policy_epoch=policy_epoch+1,updated_at=now() WHERE id=$1`, function)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,now()),updated_at=now() WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND state IN ('queued','leased','running','retry_wait')`, scope.ProjectID, scope.Environment, function)
	if err != nil {
		return err
	}
	return appendAudit(ctx, tx, scope, function, audit, map[string]string{"state": "disabled"})
}

// Activate atomically switches a ready immutable deployment after fresh ancestry,
// generation and revocation checks. Failed validation preserves the old pointer.
// The caller must additionally validate artifact signatures and policy semantics
// before marking readiness; database state alone never qualifies hostile code.
func (s *Store) activateTx(ctx context.Context, tx *sql.Tx, scope Scope, function, deployment uuid.UUID, expected int64, audit Audit) error {
	if s.validateActivation == nil {
		return ErrNotReady
	}
	var generation int64
	var state string
	err := tx.QueryRowContext(ctx, `SELECT generation,state FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR UPDATE`, scope.ProjectID, scope.Environment, function).Scan(&generation, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if generation != expected {
		return ErrGenerationConflict
	}
	if state == "deleting" || state == "deleted" {
		return ErrNotFound
	}
	// SHARE locks prevent runtime/artifact revocation from racing this switch.
	var deploymentState, runtimeState, objectState, buildState string
	var planned sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT d.state,d.expected_generation,r.status,o.state,b.state
   FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id
   JOIN functions_runtimes r ON r.id=v.runtime_id JOIN functions_objects o ON o.id=v.object_id
   JOIN functions_builds b ON b.id=v.build_id JOIN functions_configurations c ON c.id=d.configuration_id
   WHERE d.project_id=$1 AND d.environment=$2 AND d.function_id=$3 AND d.id=$4 AND d.cancel_requested_at IS NULL
   FOR UPDATE OF d FOR SHARE OF r,o,b,c`, scope.ProjectID, scope.Environment, function, deployment).Scan(&deploymentState, &planned, &runtimeState, &objectState, &buildState)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if deploymentState != "ready" || runtimeState != "qualified" || objectState != "verified" || buildState != "succeeded" {
		return ErrNotReady
	}
	if planned.Valid && planned.Int64 != expected {
		return ErrGenerationConflict
	}
	// Lock each referenced version and secret, even when unrevoked, so revocation
	// cannot commit between validation and the pointer change.
	rows, err := tx.QueryContext(ctx, `SELECT s.revoked,v.revoked,v.purged_at IS NOT NULL FROM functions_secret_refs ref
   JOIN functions_secrets s ON s.id=ref.secret_id JOIN functions_secret_versions v ON v.id=ref.version_id
   JOIN functions_deployments d ON d.configuration_id=ref.configuration_id
   WHERE d.id=$1 FOR SHARE OF s,v`, deployment)
	if err != nil {
		return err
	}
	valid := true
	for rows.Next() {
		var revoked, versionRevoked, purged bool
		if err = rows.Scan(&revoked, &versionRevoked, &purged); err != nil {
			rows.Close()
			return err
		}
		if revoked || versionRevoked || purged {
			valid = false
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !valid {
		return ErrNotReady
	}
	revokeExisting, err := s.validateActivation(ctx, tx, scope, function, deployment)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_deployments SET state='superseded',updated_at=now() WHERE id=(SELECT active_deployment_id FROM functions_functions WHERE id=$1)`, function)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_deployments SET state='active',activation_generation=$2,updated_at=now() WHERE id=$1`, deployment, generation+1)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_functions SET active_deployment_id=$2,generation=generation+1,policy_epoch=policy_epoch+CASE WHEN $3 THEN 1 ELSE 0 END,state='enabled',enabled=true,updated_at=now() WHERE id=$1`, function, deployment, revokeExisting)
	if err != nil {
		return err
	}
	if revokeExisting {
		_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,now()),updated_at=now() WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND state IN ('queued','leased','running','retry_wait')`, scope.ProjectID, scope.Environment, function)
		if err != nil {
			return err
		}
	}
	return appendAudit(ctx, tx, scope, function, audit, map[string]any{"deployment_id": deployment, "generation": generation + 1})
}
