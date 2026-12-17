package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// EnableValidator must verify the currently pinned active deployment, runtime,
// artifact/custody/policy and worker readiness in this transaction. A nil hook
// denies enabling; a database 'active' flag alone is never qualification.
// A successful revocation decision is applied exactly once by Update in this
// transaction, together with generation, audit and the idempotent response.
type EnableValidator interface {
	ValidateEnable(context.Context, *sql.Tx, Principal, uuid.UUID, uuid.UUID) (revokeExisting bool, err error)
}
type Update struct {
	ExpectedGeneration int64   `json:"expected_generation"`
	Description        *string `json:"description,omitempty"`
	Enabled            *bool   `json:"enabled,omitempty"`
	RuntimeID          *string `json:"runtime_id,omitempty"`
}

func (r Update) validate() error {
	if r.ExpectedGeneration < 0 || r.ExpectedGeneration == math.MaxInt64 || (r.Description == nil && r.Enabled == nil && r.RuntimeID == nil) {
		return ErrInvalid
	}
	if r.Description != nil && (!utf8.ValidString(*r.Description) || utf8.RuneCountInString(*r.Description) > 500 || strings.ContainsRune(*r.Description, 0)) {
		return ErrInvalid
	}
	if r.RuntimeID != nil && !runtimePattern.MatchString(*r.RuntimeID) {
		return ErrInvalid
	}
	return nil
}
func (s *Store) Update(ctx context.Context, p Principal, id, key uuid.UUID, req Update) (Function, error) {
	if s == nil || s.DB == nil {
		return Function{}, ErrUnavailable
	}
	if e := req.validate(); e != nil {
		return Function{}, e
	}
	if id == uuid.Nil || !p.valid() {
		return Function{}, ErrNotFound
	}
	if key == uuid.Nil {
		return Function{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Function{}, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		return Function{}, e
	}
	env, e := lockedProject(ctx, tx, p, true)
	if e != nil {
		return Function{}, e
	}
	raw, _ := json.Marshal(struct {
		FunctionID uuid.UUID
		Request    Update
	}{id, req})
	hash := requestHash(raw)
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M04' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actorHash(p), key); e != nil {
		return Function{}, e
	}
	var oldHash string
	var reply []byte
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M04' AND key=$4`, p.ProjectID, env, actorHash(p), key).Scan(&oldHash, &reply)
	if e == nil {
		if oldHash != hash {
			return Function{}, ErrConflict
		}
		var f Function
		if json.Unmarshal(reply, &f) != nil || f.ID != id || f.ProjectID != p.ProjectID || f.Environment != env {
			return Function{}, ErrUnavailable
		}
		return f, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return Function{}, e
	}
	current, e := scanFunction(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1 AND f.project_id=$2 AND f.environment=$3 AND f.state NOT IN ('deleting','deleted') FOR UPDATE OF f`, id, p.ProjectID, env))
	if e != nil {
		return Function{}, mapError(e)
	}
	if current.Generation != req.ExpectedGeneration {
		return Function{}, ErrConflict
	}
	var runtimeID uuid.UUID
	var family string
	if e = tx.QueryRowContext(ctx, `SELECT r.id,r.family FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1`, id).Scan(&runtimeID, &family); e != nil {
		return Function{}, e
	}
	if req.RuntimeID != nil {
		var nextFamily string
		e = tx.QueryRowContext(ctx, `SELECT id,family FROM functions_runtimes WHERE runtime_key=$1 AND status='qualified' FOR SHARE`, *req.RuntimeID).Scan(&runtimeID, &nextFamily)
		if errors.Is(e, sql.ErrNoRows) {
			return Function{}, ErrRuntimeUnsupported
		}
		if e != nil {
			return Function{}, e
		}
		if nextFamily != family {
			return Function{}, ErrRuntimeUnsupported
		}
	}
	description := current.Description
	enabled, state := current.Enabled, current.State
	epochChange := false
	if req.Description != nil {
		description = *req.Description
	}
	if req.Enabled != nil {
		enabled = *req.Enabled
		if enabled {
			if current.ActiveDeploymentID == nil || s.EnableValidator == nil {
				return Function{}, ErrUnavailable
			}
			if epochChange, e = s.EnableValidator.ValidateEnable(ctx, tx, p, id, *current.ActiveDeploymentID); e != nil {
				return Function{}, ErrUnavailable
			}
			state = "enabled"
		} else {
			state = "disabled"
			epochChange = true
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_functions SET description=$2,runtime_id=$3,enabled=$4,state=$5,generation=generation+1,policy_epoch=policy_epoch+CASE WHEN $6 THEN 1 ELSE 0 END,updated_at=clock_timestamp() WHERE id=$1`, id, description, runtimeID, enabled, state, epochChange); e != nil {
		return Function{}, e
	}
	if epochChange {
		if _, e = tx.ExecContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND state IN ('queued','leased','running','retry_wait')`, p.ProjectID, env, id); e != nil {
			return Function{}, e
		}
	}
	f, e := scanFunction(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1`, id))
	if e != nil {
		return Function{}, e
	}
	reply, e = json.Marshal(f)
	if e != nil {
		return Function{}, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at) VALUES($1,$2,$3,'M04',$4,$5,$6,200,$7,clock_timestamp()+interval '24 hours',clock_timestamp())`, p.ProjectID, env, actorHash(p), id, key, hash, reply); e != nil {
		return Function{}, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at) VALUES($1,$2,$3,'owner','function.update',$4,$5,'success','{}',clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), id, uuid.New()); e != nil {
		return Function{}, e
	}
	return f, tx.Commit()
}
