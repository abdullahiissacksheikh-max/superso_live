package control

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Effective metadata defaults follow chapter06. Physical purge remains subject
// to reachability, actual erasure/ledger proof and release data-policy approval.
type Retention struct {
	UnreferencedDays   int `json:"unreferenced_days"`
	SuccessfulVersions int `json:"successful_versions"`
}

var defaultRetention = Retention{UnreferencedDays: 30, SuccessfulVersions: 5}

func (r Retention) validate() error {
	if r.UnreferencedDays < 7 || r.UnreferencedDays > 90 || r.SuccessfulVersions < 2 || r.SuccessfulVersions > 20 {
		return ErrInvalid
	}
	return nil
}
func storedRetention(raw []byte) (Retention, error) {
	return decodeRetention(raw, true)
}
func decodeRetention(raw []byte, allowDefault bool) (Retention, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return Retention{}, ErrUnavailable
	}
	if len(fields) == 0 && allowDefault {
		return defaultRetention, nil
	}
	if len(fields) != 2 || fields["unreferenced_days"] == nil || fields["successful_versions"] == nil {
		return Retention{}, ErrUnavailable
	}
	var r Retention
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&r) != nil || r.validate() != nil {
		return Retention{}, ErrUnavailable
	}
	return r, nil
}
func (s *Store) GetRetention(ctx context.Context, p Principal, id uuid.UUID) (Retention, error) {
	if s == nil || s.DB == nil {
		return Retention{}, ErrUnavailable
	}
	if id == uuid.Nil {
		return Retention{}, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Retention{}, e
	}
	defer tx.Rollback()
	env, e := lockedProject(ctx, tx, p, false)
	if e != nil {
		return Retention{}, e
	}
	var raw []byte
	e = tx.QueryRowContext(ctx, `SELECT retention_policy FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 AND state!='deleted'`, id, p.ProjectID, env).Scan(&raw)
	if e != nil {
		return Retention{}, mapError(e)
	}
	value, e := storedRetention(raw)
	if e != nil {
		return Retention{}, e
	}
	return value, tx.Commit()
}
func (s *Store) PutRetention(ctx context.Context, p Principal, id, key uuid.UUID, req Retention) (Retention, error) {
	if s == nil || s.DB == nil {
		return Retention{}, ErrUnavailable
	}
	if e := req.validate(); e != nil {
		return Retention{}, e
	}
	if key == uuid.Nil {
		return Retention{}, ErrInvalid
	}
	if id == uuid.Nil {
		return Retention{}, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Retention{}, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		return Retention{}, e
	}
	env, e := lockedProject(ctx, tx, p, true)
	if e != nil {
		return Retention{}, e
	}
	raw, _ := json.Marshal(struct {
		FunctionID uuid.UUID
		Policy     Retention
	}{id, req})
	hash := requestHash(raw)
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M31' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actorHash(p), key); e != nil {
		return Retention{}, e
	}
	var oldHash string
	var reply []byte
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M31' AND key=$4`, p.ProjectID, env, actorHash(p), key).Scan(&oldHash, &reply)
	if e == nil {
		if oldHash != hash {
			return Retention{}, ErrConflict
		}
		v, e := decodeRetention(reply, false)
		if e != nil || v != req {
			return Retention{}, ErrUnavailable
		}
		return v, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return Retention{}, e
	}
	var current uuid.UUID
	e = tx.QueryRowContext(ctx, `SELECT id FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 AND state NOT IN ('deleting','deleted') FOR UPDATE`, id, p.ProjectID, env).Scan(&current)
	if e != nil {
		return Retention{}, mapError(e)
	}
	reply, _ = json.Marshal(req)
	if _, e = tx.ExecContext(ctx, `UPDATE functions_functions SET retention_policy=$2,updated_at=clock_timestamp() WHERE id=$1`, id, reply); e != nil {
		return Retention{}, e
	}
	var operation uuid.UUID
	if e = tx.QueryRowContext(ctx, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state,created_at,updated_at) VALUES($1,$2,'retention_cleanup',$3,'pending',clock_timestamp(),clock_timestamp()) RETURNING id`, p.ProjectID, env, id).Scan(&operation); e != nil {
		return Retention{}, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at) VALUES($1,$2,$3,'M31',$4,$5,$6,200,$7,clock_timestamp()+interval '24 hours',clock_timestamp())`, p.ProjectID, env, actorHash(p), id, key, hash, reply); e != nil {
		return Retention{}, e
	}
	// The operation is independently discoverable through existing owner audit
	// history and M60, without adding unsupported fields to Retention's wire DTO.
	for _, event := range []struct {
		action   string
		resource uuid.UUID
	}{{"retention.update", id}, {"retention_cleanup.enqueue", operation}} {
		if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at) VALUES($1,$2,$3,'owner',$4,$5,$6,'success','{}',clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), event.action, event.resource, key); e != nil {
			return Retention{}, e
		}
	}
	return req, tx.Commit()
}
