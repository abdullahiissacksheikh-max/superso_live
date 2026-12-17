package management

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	fncursor "superso.io/core/internal/modules/functions/cursor"
)

var ErrNotFound = errors.New("functions management resource not found")
var ErrInvalid = errors.New("invalid functions management request")
var ErrConflict = errors.New("functions management state conflict")
var ErrUnavailable = errors.New("functions management capability unavailable")

// GrantValidator must qualify current project/environment ceilings, resource
// ancestry and exact supported action contracts; nil denies nonempty grants.
type GrantValidator func(context.Context, *sql.Tx, Principal, string, []Grant) error
type Store struct {
	DB             *sql.DB
	Cursors        *fncursor.Signer
	Custody        Custody
	ValidateGrants GrantValidator
}

func hash(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }
func pgError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrConflict
	}
	return err
}
func project(ctx context.Context, tx *sql.Tx, p Principal, mutation bool) (string, error) {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil {
		return "", ErrNotFound
	}
	query := `SELECT environment::text,status::text,is_archived FROM projects WHERE id=$1 AND developer_id=$2`
	if mutation {
		query += ` FOR UPDATE`
	} else {
		query += ` FOR SHARE`
	}
	var env, state string
	var archived bool
	err := tx.QueryRowContext(ctx, query, p.ProjectID, p.DeveloperID).Scan(&env, &state, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if env != "development" && env != "production" || mutation && (archived || state != "active") {
		return "", ErrConflict
	}
	return env, nil
}
func function(ctx context.Context, tx *sql.Tx, p Principal, env string, id uuid.UUID, mutation bool) error {
	query := `SELECT id FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 AND state NOT IN ('deleting','deleted')`
	if mutation {
		query += ` FOR UPDATE`
	} else {
		query += ` FOR SHARE`
	}
	var found uuid.UUID
	err := tx.QueryRowContext(ctx, query, p.ProjectID, env, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// mutate atomically records a safe projection, audit and idempotency reply. Raw
// secret values are accepted only by the keyed-MAC path, never in persisted JSON.
func (s *Store) mutate(ctx context.Context, p Principal, key uuid.UUID, operation string, target uuid.UUID, request any, sensitive bool, status int, apply func(*sql.Tx, string) (any, error)) (json.RawMessage, error) {
	if key == uuid.Nil {
		return nil, ErrInvalid
	}
	body, err := json.Marshal(struct {
		Target  uuid.UUID
		Request any
	}{target, request})
	if err != nil {
		return nil, ErrInvalid
	}
	defer clear(body)
	// The internal target/request binding adds only fixed envelope overhead.
	if len(body) > (320<<10)+256 {
		return nil, ErrInvalid
	}
	requestHash := hash(body)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, true)
	if err != nil {
		return nil, err
	}
	// Authorize the owner/environment before touching privileged custody.
	if sensitive {
		if s.Custody == nil {
			return nil, ErrUnavailable
		}
		requestHash, err = s.Custody.RequestMAC(ctx, body)
		if err != nil {
			return nil, ErrUnavailable
		}
		if b, e := hex.DecodeString(requestHash); e != nil || len(b) != 32 {
			return nil, ErrUnavailable
		}
	}
	actor := hash([]byte("owner:" + p.DeveloperID.String()))
	_, err = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actor, operation, key)
	if err != nil {
		return nil, err
	}
	var old string
	var reply json.RawMessage
	err = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, p.ProjectID, env, actor, operation, key).Scan(&old, &reply)
	if err == nil {
		if old != requestHash {
			return nil, ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return reply, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	result, err := apply(tx, env)
	if err != nil {
		return nil, pgError(err)
	}
	reply, err = json.Marshal(result)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(created_at,project_id,environment,actor_hash,operation,key,request_hash,response_status,response_metadata,expires_at) VALUES(clock_timestamp(),$1,$2,$3,$4,$5,$6,$7,$8,clock_timestamp()+interval '24 hours')`, p.ProjectID, env, actor, operation, key, requestHash, status, []byte(reply))
	if err != nil {
		return nil, err
	}
	auditTarget := target
	if target == uuid.Nil {
		if secret, ok := result.(Secret); ok {
			auditTarget = secret.ID
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(created_at,project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES(clock_timestamp(),$1,$2,$3,'owner',$4,$5,$6,'succeeded','{}')`, p.ProjectID, env, p.DeveloperID.String(), operation, auditTarget, uuid.New())
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return reply, nil
}
