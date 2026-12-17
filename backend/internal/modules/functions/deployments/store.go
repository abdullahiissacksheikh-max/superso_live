package deployments

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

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
func lock(ctx context.Context, tx *sql.Tx, p Principal, fid uuid.UUID) (string, int64, int64, error) {
	var env string
	var active bool
	e := tx.QueryRowContext(ctx, `SELECT environment::text,status='active' AND NOT is_archived FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, p.ProjectID, p.DeveloperID).Scan(&env, &active)
	if errors.Is(e, sql.ErrNoRows) {
		return "", 0, 0, ErrNotFound
	}
	if e != nil {
		return "", 0, 0, e
	}
	if !active || (env != "development" && env != "production") {
		return "", 0, 0, ErrConflict
	}
	var fence bool
	if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&fence); e != nil {
		return "", 0, 0, e
	}
	if fence {
		return "", 0, 0, ErrConflict
	}
	var gen, epoch int64
	var state string
	e = tx.QueryRowContext(ctx, `SELECT generation,policy_epoch,state FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, fid, p.ProjectID, env).Scan(&gen, &epoch, &state)
	if errors.Is(e, sql.ErrNoRows) || state == "deleting" || state == "deleted" {
		return "", 0, 0, ErrNotFound
	}
	return env, gen, epoch, e
}
func now(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var t time.Time
	e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&t)
	return t, e
}
func replay(ctx context.Context, tx *sql.Tx, p Principal, env, op string, fid, key uuid.UUID, req any) (Deployment, bool, string, error) {
	var out Deployment
	b, _ := json.Marshal(req)
	hash := digest(b)
	actor := digest([]byte("owner:" + p.DeveloperID.String()))
	_, e := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actor, op, key)
	if e != nil {
		return out, false, hash, e
	}
	var prior string
	var status int
	var data []byte
	var function uuid.UUID
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_status,response_metadata,function_id FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, p.ProjectID, env, actor, op, key).Scan(&prior, &status, &data, &function)
	if errors.Is(e, sql.ErrNoRows) {
		return out, false, hash, nil
	}
	if e != nil {
		return out, false, hash, e
	}
	if prior != hash || function != fid {
		return out, false, hash, ErrConflict
	}
	if status != 202 || decodeCached(data, &out) != nil || out.ID == uuid.Nil || out.ProjectID != p.ProjectID || out.Environment != env || out.FunctionID != fid || out.VersionID == uuid.Nil || out.ConfigurationID == uuid.Nil || out.CreatedAt.IsZero() {
		return out, false, hash, ErrUnavailable
	}
	if (op == "M24" || op == "M28") && (out.State != "preparing" || out.CancelRequested || out.Generation != nil) {
		return out, false, hash, ErrUnavailable
	}
	if op == "M29" && ((out.State != "preparing" && out.State != "ready" && out.State != "canceled") || !out.CancelRequested) {
		return out, false, hash, ErrUnavailable
	}
	return out, true, hash, nil
}
func finish(ctx context.Context, tx *sql.Tx, p Principal, env, op string, fid, key uuid.UUID, hash string, out Deployment, metadata any) error {
	b, e := json.Marshal(out)
	if e != nil {
		return e
	}
	actor := digest([]byte("owner:" + p.DeveloperID.String()))
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,202,$8,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, actor, op, fid, key, hash, b)
	if e != nil {
		return e
	}
	m, e := json.Marshal(metadata)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'owner',$4,$5,$6,'succeeded',$7,clock_timestamp(),clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), op, out.ID, key, m)
	return e
}
func deployment(ctx context.Context, tx *sql.Tx, p Principal, env string, fid, id uuid.UUID) (Deployment, error) {
	var d Deployment
	e := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,created_at,function_id,version_id,configuration_id,state,cancel_requested_at IS NOT NULL,activation_generation FROM functions_deployments WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR UPDATE`, id, p.ProjectID, env, fid).Scan(&d.ID, &d.ProjectID, &d.Environment, &d.CreatedAt, &d.FunctionID, &d.VersionID, &d.ConfigurationID, &d.State, &d.CancelRequested, &d.Generation)
	if errors.Is(e, sql.ErrNoRows) {
		e = ErrNotFound
	}
	return d, e
}

func decodeCached(data []byte, out *Deployment) error {
	if fnruntime.ValidateJSON(data, 4096) != nil {
		return ErrUnavailable
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(data, &m) != nil || m == nil {
		return ErrUnavailable
	}
	for _, k := range []string{"id", "project_id", "environment", "created_at", "function_id", "version_id", "configuration_id", "state", "cancel_requested"} {
		if m[k] == nil || bytes.Equal(m[k], []byte("null")) {
			return ErrUnavailable
		}
	}
	if v, ok := m["generation"]; ok {
		if len(m) != 10 || bytes.Equal(v, []byte("null")) {
			return ErrUnavailable
		}
	} else if len(m) != 9 {
		return ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || (out.Generation != nil && *out.Generation < 0) {
		return ErrUnavailable
	}
	return nil
}
