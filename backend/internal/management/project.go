package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
)

// LockProject is shared by rule/policy graph mutations across both routers.
// Keep lock order project graph -> configuration head -> resource rows.
func LockProject(ctx context.Context, tx *sql.Tx, project uuid.UUID) error {
	_, e := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "superso:project-graph:"+project.String())
	return e
}

// RecordExternalMutationTx joins an already-authorized dashboard/system write
// to the same project history as management operations. It does not authorize
// the caller. The module must hold its graph lock and use this same transaction.
// Neither snapshots nor audit records survive if the resource write fails.
func (s *Service) RecordExternalMutationTx(ctx context.Context, tx *sql.Tx, project uuid.UUID, actor, event string, apply func() error) error {
	if s.adapter == nil || apply == nil || event == "" {
		return fault(503, "MANAGEMENT_UNAVAILABLE")
	}
	actorID := uuid.Nil // explicit system/legacy unattributed caller, never owner impersonation.
	if actor != "" {
		var err error
		actorID, err = uuid.Parse(actor)
		if err != nil {
			return fault(400, "INVALID_ACTOR")
		}
	}
	rev, active, err := head(ctx, tx, project, true)
	if err != nil {
		return err
	}
	if active != nil {
		return fault(409, "PROJECT_BUSY")
	}
	capture := func() (json.RawMessage, string, error) {
		raw, _, err := s.adapter.Snapshot(ctx, tx, project)
		if err != nil {
			return nil, "", err
		}
		raw, err = canonical(raw)
		if err != nil {
			return nil, "", err
		}
		hash, err := digest(json.RawMessage(raw))
		return raw, hash, err
	}
	storeSnapshot := func(revision int64, raw json.RawMessage, hash string) error {
		var existing string
		err := tx.QueryRowContext(ctx, `SELECT digest FROM management_snapshots WHERE project_id=$1 AND revision=$2`, project, revision).Scan(&existing)
		if err == nil && existing != hash {
			return fault(409, "CONFIGURATION_DRIFT")
		}
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO management_snapshots(project_id,revision,configuration,digest) VALUES($1,$2,$3,$4) ON CONFLICT(project_id,revision) DO NOTHING`, project, revision, raw, hash)
		return err
	}
	beforeRaw, beforeHash, err := capture()
	if err != nil {
		return err
	}
	if err = storeSnapshot(rev, beforeRaw, beforeHash); err != nil {
		return err
	}
	if err = apply(); err != nil {
		return err
	}
	afterRaw, hash, err := capture()
	if err != nil {
		return err
	}
	// Unchanged metadata must not invalidate an approved plan merely because a
	// runtime write idempotently ensured its collection. Changed resource versions
	// remain part of the authoritative snapshot and still produce an audit entry.
	if hash == beforeHash {
		return nil
	}
	after := rev + 1
	if err = storeSnapshot(after, afterRaw, hash); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE management_project_heads SET revision=$1,updated_at=now() WHERE project_id=$2`, after, project); err != nil {
		return err
	}
	// No grant exists for a dashboard/system mutation; SQL NULL distinguishes
	// it from an opaque management grant. Only fixed server event names enter.
	_, err = tx.ExecContext(ctx, `INSERT INTO management_audit(id,project_id,actor_id,event,before_revision,after_revision,digest,result) VALUES($1,$2,$3,$4,$5,$6,$7,'success')`, uuid.New(), project, actorID, event, rev, after, hash)
	return err
}

// TouchProjectTx is injected into legacy dashboard adapters. A dashboard change
// invalidates every prior plan; an active operation prevents stale overwrite.
func TouchProjectTx(ctx context.Context, tx *sql.Tx, project uuid.UUID) error {
	rev, active, e := head(ctx, tx, project, true)
	if e != nil {
		return e
	}
	if active != nil {
		return fault(409, "PROJECT_BUSY")
	}
	_, e = tx.ExecContext(ctx, "UPDATE management_project_heads SET revision=$1,updated_at=now() WHERE project_id=$2", rev+1, project)
	return e
}
