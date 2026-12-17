package buildplane

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/modules/functions/limits"
)

type scope struct {
	environment, family string
	now                 time.Time
}

func (s *Store) lock(ctx context.Context, tx *sql.Tx, p Principal, functionID uuid.UUID, mutation bool) (scope, error) {
	var out scope
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || functionID == uuid.Nil {
		return out, ErrNotFound
	}
	lock := " FOR SHARE"
	if mutation {
		lock = " FOR UPDATE"
	}
	var active bool
	e := tx.QueryRowContext(ctx, `SELECT environment::text,status='active' AND NOT is_archived,clock_timestamp() FROM projects WHERE id=$1 AND developer_id=$2`+lock, p.ProjectID, p.DeveloperID).Scan(&out.environment, &active, &out.now)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if e != nil {
		return out, e
	}
	if (out.environment != "development" && out.environment != "production") || (mutation && !active) {
		return out, ErrConflict
	}
	if mutation {
		var fenced bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&fenced); e != nil {
			return out, e
		}
		if fenced {
			return out, ErrConflict
		}
	}
	e = tx.QueryRowContext(ctx, `SELECT r.family FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.project_id=$1 AND f.environment=$2 AND f.id=$3 AND f.state NOT IN ('deleting','deleted')`+lock+` OF f`, p.ProjectID, out.environment, functionID).Scan(&out.family)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, e
}
func runtimeRow(ctx context.Context, tx *sql.Tx, key string) (Runtime, error) {
	var r Runtime
	if !keyPattern.MatchString(key) {
		return r, ErrRuntimeUnsupported
	}
	e := tx.QueryRowContext(ctx, `SELECT id,runtime_key,language,family,image_digest,adapter_digest,os,arch FROM functions_runtimes WHERE runtime_key=$1 AND status='qualified' FOR SHARE`, key).Scan(&r.ID, &r.Key, &r.Language, &r.Family, &r.ImageDigest, &r.AdapterDigest, &r.OS, &r.Arch)
	if errors.Is(e, sql.ErrNoRows) {
		return r, ErrRuntimeUnsupported
	}
	if e != nil {
		return r, e
	}
	if !validDigest(r.ImageDigest) || !validDigest(r.AdapterDigest) {
		return r, ErrRuntimeUnsupported
	}
	return r, nil
}
func dbNow(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var now time.Time
	e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now)
	return now, e
}

// mutate stores only public metadata. Source bytes, private storage keys,
// attestation payloads and receipt signatures never enter audit/replay metadata.
func (s *Store) mutate(ctx context.Context, p Principal, functionID, key uuid.UUID, operation string, target uuid.UUID, request any, status int, apply func(context.Context, *sql.Tx, scope) (any, uuid.UUID, error)) (json.RawMessage, error) {
	if s.DB == nil {
		return nil, ErrUnavailable
	}
	if key == uuid.Nil {
		return nil, ErrInvalid
	}
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || functionID == uuid.Nil {
		return nil, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body, e := json.Marshal(struct {
		Function, Target uuid.UUID
		Request          any
	}{functionID, target, request})
	if e != nil {
		return nil, ErrInvalid
	}
	hash := digest(body)
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='5s'`); e != nil {
		return nil, e
	}
	// Shared order with worker recovery: admission-global -> pool-global (when
	// needed by the worker engine) -> project -> function -> remaining resources.
	if operation == "M13" || operation == "M18" {
		if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, buildAdmissionLock); e != nil {
			return nil, e
		}
	}
	sc, e := s.lock(ctx, tx, p, functionID, true)
	if e != nil {
		return nil, e
	}
	actor := digest([]byte("owner:" + p.DeveloperID.String()))
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, sc.environment, actor, operation, key); e != nil {
		return nil, e
	}
	var prior string
	var reply json.RawMessage
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, p.ProjectID, sc.environment, actor, operation, key).Scan(&prior, &reply)
	if e == nil {
		if prior != hash {
			return nil, ErrConflict
		}
		if e = tx.Commit(); e != nil {
			return nil, e
		}
		return reply, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	value, resource, e := apply(ctx, tx, sc)
	if e != nil {
		var pg *pgconn.PgError
		if errors.As(e, &pg) && pg.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, e
	}
	reply, e = json.Marshal(value)
	if e != nil {
		return nil, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, sc.environment, actor, operation, functionID, key, hash, status, []byte(reply)); e != nil {
		return nil, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'owner',$4,$5,$6,'succeeded','{}',clock_timestamp(),clock_timestamp())`, p.ProjectID, sc.environment, p.DeveloperID.String(), operation, resource, uuid.New()); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return reply, nil
}

func quota(ctx context.Context, tx *sql.Tx, p Principal, env string) error {
	if _, e := tx.ExecContext(ctx, `INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,'{}',clock_timestamp(),clock_timestamp()) ON CONFLICT(project_id) DO NOTHING`, p.ProjectID, env, limits.DefaultRevision, limits.DefaultConcurrency, limits.DefaultQueue, limits.DefaultStorageBytes); e != nil {
		return e
	}
	// Quotas are project-wide: a legitimate historical label cannot reset the
	// budget or strand a newly relabelled project before Functions resources.
	_, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET environment=$2,updated_at=clock_timestamp() WHERE project_id=$1`, p.ProjectID, env)
	return e
}
