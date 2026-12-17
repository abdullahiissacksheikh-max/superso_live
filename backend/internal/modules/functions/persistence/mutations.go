package persistence

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
)

var ErrIdempotencyConflict = errors.New("functions: idempotency request conflict")
var ErrIdempotencyCorrupt = errors.New("functions: idempotency response unavailable")

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// mutate caches the exact successful wire projection in the same transaction as
// state and audit. Hash binding includes target path, not just the JSON body.
func (s *Store) mutate(ctx context.Context, scope Scope, function uuid.UUID, operation string, audit Audit, request any, apply func(*sql.Tx) (any, error)) (json.RawMessage, error) {
	if audit.IdempotencyKey == uuid.Nil || audit.RequestID == uuid.Nil {
		return nil, errors.New("functions: idempotency and request identity required")
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	hash := digest(body)
	actor := digest([]byte(audit.ActorType + ":" + audit.ActorID))
	var reply json.RawMessage
	err = s.projectTransaction(ctx, scope, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=now()`, scope.ProjectID, scope.Environment, actor, operation, audit.IdempotencyKey)
		if err != nil {
			return err
		}
		var oldHash string
		var validRow bool
		err = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata,coalesce(response_status=200 AND function_id=$6,false) FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, scope.ProjectID, scope.Environment, actor, operation, audit.IdempotencyKey, function).Scan(&oldHash, &reply, &validRow)
		if err == nil {
			if hash != oldHash {
				return ErrIdempotencyConflict
			}
			if !validRow {
				return ErrIdempotencyCorrupt
			}
			return validateMutationReply(ctx, tx, scope, function, operation, body, reply)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		out, err := apply(tx)
		if err != nil {
			return err
		}
		reply, err = json.Marshal(out)
		if err != nil {
			return err
		}
		if err = validateMutationReply(ctx, tx, scope, function, operation, body, reply); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,200,$8,now()+interval '24 hours')`, scope.ProjectID, scope.Environment, actor, operation, function, audit.IdempotencyKey, hash, []byte(reply))
		return err
	})
	return reply, err
}

// Disable is the disable-only subset of M04. A caller supporting description or
// enable changes must compose its full M04 request in a single transaction.
func (s *Store) Disable(ctx context.Context, scope Scope, function uuid.UUID, expected int64, audit Audit) (Function, error) {
	var out Function
	reply, err := s.mutate(ctx, scope, function, "M04", audit, struct {
		Function uuid.UUID `json:"function_id"`
		Expected int64     `json:"expected_generation"`
		Enabled  bool      `json:"enabled"`
	}{function, expected, false}, func(tx *sql.Tx) (any, error) {
		if err := disableTx(ctx, tx, scope, function, expected, audit); err != nil {
			return nil, err
		}
		err := tx.QueryRowContext(ctx, `SELECT f.id,f.project_id,f.environment,f.name,f.description,r.runtime_key,f.enabled,f.state,f.generation,f.active_deployment_id,f.created_at,f.updated_at FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1`, function).Scan(&out.ID, &out.ProjectID, &out.Environment, &out.Name, &out.Description, &out.RuntimeID, &out.Enabled, &out.State, &out.Generation, &out.ActiveDeploymentID, &out.CreatedAt, &out.UpdatedAt)
		return out, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}

func (s *Store) Activate(ctx context.Context, scope Scope, function, deployment uuid.UUID, expected int64, audit Audit) (Deployment, error) {
	var out Deployment
	reply, err := s.mutate(ctx, scope, function, "M27", audit, struct {
		Function, Deployment uuid.UUID
		Expected             int64
	}{function, deployment, expected}, func(tx *sql.Tx) (any, error) {
		if err := s.activateTx(ctx, tx, scope, function, deployment, expected, audit); err != nil {
			return nil, err
		}
		err := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,created_at,function_id,version_id,configuration_id,state,cancel_requested_at IS NOT NULL FROM functions_deployments WHERE id=$1`, deployment).Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.FunctionID, &out.VersionID, &out.ConfigurationID, &out.State, &out.CancelRequested)
		return out, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
