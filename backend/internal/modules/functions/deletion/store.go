package deletion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"time"
)

func lockProject(ctx context.Context, tx *sql.Tx, p Principal, mutation bool) (string, error) {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil {
		return "", ErrNotFound
	}
	q := `SELECT environment::text,status='active' AND NOT is_archived FROM projects WHERE id=$1 AND developer_id=$2`
	if mutation {
		q += " FOR UPDATE"
	} else {
		q += " FOR SHARE"
	}
	var env string
	var active bool
	e := tx.QueryRowContext(ctx, q, p.ProjectID, p.DeveloperID).Scan(&env, &active)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if e != nil {
		return "", e
	}
	if env != "development" && env != "production" {
		return "", ErrConflict
	}
	if mutation {
		if !active {
			return "", ErrConflict
		}
		var fenced bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&fenced); e != nil {
			return "", e
		}
		if fenced {
			return "", ErrConflict
		}
	}
	return env, nil
}
func begin(ctx context.Context, s *Store) (*sql.Tx, error) {
	if s == nil || s.DB == nil {
		return nil, ErrUnavailable
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		tx.Rollback()
		return nil, e
	}
	return tx, nil
}
func getOperation(ctx context.Context, tx *sql.Tx, p Principal, env string, id uuid.UUID) (Operation, error) {
	var out Operation
	e := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,created_at,kind,resource_id,state,error_code FROM functions_operations WHERE project_id=$1 AND environment=$2 AND id=$3 AND kind IN ('function_delete','secret_delete','retention_cleanup')`, p.ProjectID, env, id).Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.Kind, &out.ResourceID, &out.State, &out.ErrorCode)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, e
}

// GetOperation is canonical M60. Private lifecycle fences never become public.
func (s *Store) GetOperation(ctx context.Context, p Principal, id uuid.UUID) (Operation, error) {
	var out Operation
	if id == uuid.Nil {
		return out, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := lockProject(ctx, tx, p, false)
	if e != nil {
		return out, e
	}
	out, e = getOperation(ctx, tx, p, env, id)
	if e != nil {
		return out, e
	}
	return out, tx.Commit()
}

// DeleteFunction is canonical M05: a real durable drain, not physical erasure.
func (s *Store) DeleteFunction(ctx context.Context, p Principal, fid, key uuid.UUID, expectedGeneration int64) (Operation, error) {
	var out Operation
	if fid == uuid.Nil || key == uuid.Nil || expectedGeneration < 0 {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := lockProject(ctx, tx, p, true)
	if e != nil {
		return out, e
	}
	var generation int64
	var state string
	e = tx.QueryRowContext(ctx, `SELECT generation,state FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR UPDATE`, p.ProjectID, env, fid).Scan(&generation, &state)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if e != nil {
		return out, e
	}
	actor := digest([]byte("owner:" + p.DeveloperID.String()))
	request, _ := json.Marshal(struct {
		Function uuid.UUID
		Expected int64
	}{fid, expectedGeneration})
	hash := digest(request)
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M05' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actor, key); e != nil {
		return out, e
	}
	var prior string
	var cached []byte
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M05' AND key=$4`, p.ProjectID, env, actor, key).Scan(&prior, &cached)
	if e == nil {
		if prior != hash {
			return out, ErrConflict
		}
		if json.Unmarshal(cached, &out) != nil || out.ID == uuid.Nil || out.ProjectID != p.ProjectID || out.Environment != env || out.ResourceID != fid || out.Kind != "function_delete" || out.State != "draining" || out.CreatedAt.IsZero() {
			return out, ErrUnavailable
		}
		return out, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, e
	}
	if generation != expectedGeneration || state == "deleting" || state == "deleted" {
		return out, ErrConflict
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_functions SET state='deleting',enabled=false,active_deployment_id=NULL,generation=generation+1,policy_epoch=policy_epoch+1,updated_at=clock_timestamp() WHERE id=$1`, fid); e != nil {
		return out, e
	}
	for _, q := range []string{
		`UPDATE functions_triggers SET enabled=false,revision=revision+1,deleted_at=coalesce(deleted_at,clock_timestamp()),updated_at=clock_timestamp() WHERE function_id=$1 AND project_id=$2 AND environment=$3`,
		`DELETE FROM functions_schedules WHERE trigger_id IN (SELECT id FROM functions_triggers WHERE function_id=$1 AND project_id=$2 AND environment=$3)`,
		`UPDATE functions_builds SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE function_id=$1 AND project_id=$2 AND environment=$3 AND state IN ('queued','leased','running','retry_wait')`,
		`UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE function_id=$1 AND project_id=$2 AND environment=$3 AND state IN ('queued','leased','running','retry_wait')`,
		`UPDATE functions_deployments SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE function_id=$1 AND project_id=$2 AND environment=$3 AND state IN ('preparing','ready')`,
	} {
		if _, e = tx.ExecContext(ctx, q, fid, p.ProjectID, env); e != nil {
			return out, e
		}
	}
	e = tx.QueryRowContext(ctx, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state,created_at,updated_at) VALUES($1,$2,'function_delete',$3,'draining',clock_timestamp(),clock_timestamp()) RETURNING id,project_id,environment,created_at,kind,resource_id,state,error_code`, p.ProjectID, env, fid).Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.Kind, &out.ResourceID, &out.State, &out.ErrorCode)
	if e != nil {
		return out, e
	}
	cached, e = json.Marshal(out)
	if e != nil {
		return out, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,'M05',$4,$5,$6,202,$7,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, actor, fid, key, hash, cached); e != nil {
		return out, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'owner','M05',$4,$5,'succeeded','{}',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), fid, key); e != nil {
		return out, e
	}
	return out, tx.Commit()
}
