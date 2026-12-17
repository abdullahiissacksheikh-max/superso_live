package control

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrCleanupIncomplete = errors.New("functions drain or private object cleanup incomplete")

// Lifecycle integrates with native project deletion as an INTERNAL step. Nil
// custody/supervisor callbacks fail closed when external cleanup is necessary.
// Callback success must mean actual drain/erasure, never merely queued work.
type Lifecycle struct {
	DB           *sql.DB
	Drain        func(context.Context, uuid.UUID) error
	PurgeObjects func(context.Context, uuid.UUID) error
}

func installed(ctx context.Context, tx *sql.Tx) (bool, error) {
	var found bool
	e := tx.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('public.functions_functions') IS NOT NULL`).Scan(&found)
	return found, e
}
func (l Lifecycle) RevokeProject(ctx context.Context, pid uuid.UUID) error {
	tx, e := l.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	found, e := installed(ctx, tx)
	if e != nil {
		return e
	}
	if !found {
		return tx.Commit()
	}
	var archived bool
	e = tx.QueryRowContext(ctx, `SELECT is_archived OR status='archived' FROM projects WHERE id=$1 FOR UPDATE`, pid).Scan(&archived)
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if !archived {
		return ErrConflict
	}
	// Idempotent archive retries do not keep incrementing already-disabled epochs.
	_, e = tx.ExecContext(ctx, `UPDATE functions_functions SET enabled=false,state=CASE WHEN state='enabled' THEN 'disabled' ELSE state END,policy_epoch=policy_epoch+1,generation=generation+1,updated_at=clock_timestamp() WHERE project_id=$1 AND enabled`, pid)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE project_id=$1 AND state IN ('queued','leased','running','retry_wait')`, pid)
	if e != nil {
		return e
	}
	return tx.Commit()
}

// Deletion order follows canonical foreign keys after clearing three nullable
// cycles. Physical project erasure overrides ordinary retention per contract24.
var projectEraseOrder = []string{"functions_analytics_events", "functions_audit", "functions_dead_letters", "functions_grants", "functions_idempotency", "functions_log_chunks", "functions_operations", "functions_outbox", "functions_quotas", "functions_reservations", "functions_schedules", "functions_secret_refs", "functions_service_operations", "functions_usage_daily", "functions_usage_records", "functions_deliveries", "functions_job_leases", "functions_jobs", "functions_triggers", "functions_attempts", "functions_executions", "functions_deployments", "functions_configurations", "functions_versions", "functions_builds", "functions_sources", "functions_functions", "functions_objects", "functions_secret_versions", "functions_secrets"}

func (l Lifecycle) DeleteProject(ctx context.Context, pid uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	if e := l.fenceDeletion(ctx, pid); e != nil {
		return e
	}
	if e := l.RevokeProject(ctx, pid); e != nil {
		return e
	}
	tx, e := l.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	found, e := installed(ctx, tx)
	if e != nil {
		return e
	}
	if !found {
		return tx.Commit()
	}
	var archived bool
	e = tx.QueryRowContext(ctx, `SELECT is_archived OR status='archived' FROM projects WHERE id=$1 FOR UPDATE`, pid).Scan(&archived)
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if !archived {
		return ErrConflict
	}
	var live, objects bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_job_leases WHERE project_id=$1 AND state IN ('leased','running')),EXISTS(SELECT 1 FROM functions_objects WHERE project_id=$1 AND state!='deleted')`, pid).Scan(&live, &objects)
	if e != nil {
		return e
	}
	if live {
		if l.Drain == nil {
			return ErrCleanupIncomplete
		}
		if e = l.Drain(ctx, pid); e != nil {
			return ErrCleanupIncomplete
		}
	}
	if objects {
		if l.PurgeObjects == nil {
			return ErrCleanupIncomplete
		}
		if e = l.PurgeObjects(ctx, pid); e != nil {
			return ErrCleanupIncomplete
		}
	}
	// An authenticated drainer/purger must not require the project DB lock held
	// here; it proves external termination/erasure only, never mutates these rows.
	for _, q := range []string{`UPDATE functions_functions SET active_deployment_id=NULL WHERE project_id=$1`, `UPDATE functions_jobs SET lease_id=NULL WHERE project_id=$1`, `UPDATE functions_secrets SET active_version_id=NULL WHERE project_id=$1`} {
		if _, e = tx.ExecContext(ctx, q, pid); e != nil {
			return e
		}
	}
	for _, table := range projectEraseOrder {
		// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
		q := `DELETE FROM ` + table + ` WHERE project_id=$1`
		if table == "functions_operations" {
			q += ` AND kind!='internal_project_delete'`
		}
		if _, e = tx.ExecContext(ctx, q, pid); e != nil {
			return e
		}
	}
	return tx.Commit()
}

// fenceDeletion survives request/process failure. Its private operation kind
// must never be projected through the public Operation model (M60).
func (l Lifecycle) fenceDeletion(ctx context.Context, pid uuid.UUID) error {
	tx, e := l.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	found, e := installed(ctx, tx)
	if e != nil {
		return e
	}
	if !found {
		return tx.Commit()
	}
	var env string
	e = tx.QueryRowContext(ctx, `SELECT environment::text FROM projects WHERE id=$1 FOR UPDATE`, pid).Scan(&env)
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE projects SET status='archived',is_archived=true,updated_at=clock_timestamp() WHERE id=$1`, pid); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) SELECT $1,$2,'internal_project_delete',$1,'draining' WHERE NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, pid, env); e != nil {
		return e
	}
	return tx.Commit()
}
