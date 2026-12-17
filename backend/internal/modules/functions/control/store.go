package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/deployments"
	fnlogs "superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/persistence"
	"superso.io/core/internal/modules/functions/triggers"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Store struct {
	DB                  *sql.DB
	Cursors             *fncursor.Signer
	EnableValidator     EnableValidator
	ActivationValidator persistence.ActivationValidator
	DeploymentPlane     *deployments.Store
	TriggerPlane        *triggers.Store
	LogPlane            *fnlogs.Store
	ExecutionPlane      *OwnerExecutionPlane
}

// lockedProject serializes mutations with Functions operations. Existing project
// lifecycle must adopt this same lock before this module is enabled in main.
func lockedProject(ctx context.Context, tx *sql.Tx, p Principal, mutation bool) (string, error) {
	if !p.valid() {
		return "", ErrNotFound
	}
	var env, status string
	var archived bool
	q := `SELECT environment,status,is_archived FROM projects WHERE id=$1 AND developer_id=$2`
	if mutation {
		q += ` FOR UPDATE`
	} else {
		q += ` FOR SHARE`
	}
	err := tx.QueryRowContext(ctx, q, p.ProjectID, p.DeveloperID).Scan(&env, &status, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if env != "development" && env != "production" {
		return "", ErrConflict
	}
	if mutation && (archived || status != "active") {
		return "", ErrConflict
	}
	if mutation {
		var deleting bool
		if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&deleting); e != nil {
			return "", e
		}
		if deleting {
			return "", ErrConflict
		}
	}
	return env, nil
}

const columns = `f.id,f.project_id,f.environment,f.name,f.description,r.runtime_key,f.enabled,f.state,f.generation,f.active_deployment_id,f.created_at,f.updated_at`

type scanner interface{ Scan(...any) error }

func scanFunction(s scanner) (Function, error) {
	var f Function
	err := s.Scan(&f.ID, &f.ProjectID, &f.Environment, &f.Name, &f.Description, &f.RuntimeID, &f.Enabled, &f.State, &f.Generation, &f.ActiveDeploymentID, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}
func mapError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrConflict
	}
	return err
}

// CreateDraft commits the draft, audit and idempotency reply atomically. The
// project lock also serializes same-project admission and management writes.
func (s *Store) CreateDraft(ctx context.Context, p Principal, key uuid.UUID, req Create) (Function, error) {
	if s == nil || s.DB == nil {
		return Function{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := req.Validate(); err != nil {
		return Function{}, err
	}
	if key == uuid.Nil {
		return Function{}, ErrInvalid
	}
	body, _ := json.Marshal(req)
	hash := requestHash(body)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Function{}, err
	}
	defer tx.Rollback()
	env, err := lockedProject(ctx, tx, p, true)
	if err != nil {
		return Function{}, err
	}
	// Expiry is evaluated by DB time, never a caller-provided clock.
	_, err = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M01' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actorHash(p), key)
	if err != nil {
		return Function{}, err
	}
	var oldHash string
	var reply []byte
	err = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M01' AND key=$4`, p.ProjectID, env, actorHash(p), key).Scan(&oldHash, &reply)
	if err == nil {
		if oldHash != hash {
			return Function{}, ErrConflict
		}
		var f Function
		if json.Unmarshal(reply, &f) != nil {
			return Function{}, ErrUnavailable
		}
		if err = tx.Commit(); err != nil {
			return Function{}, err
		}
		return f, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Function{}, err
	}
	var runtimeID uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_runtimes WHERE runtime_key=$1 AND status='qualified' FOR SHARE`, req.RuntimeID).Scan(&runtimeID)
	if errors.Is(err, sql.ErrNoRows) {
		return Function{}, ErrRuntimeUnsupported
	}
	if err != nil {
		return Function{}, err
	}
	id := uuid.New()
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_functions(id,project_id,environment,name,description,runtime_id,enabled,state,created_at) VALUES($1,$2,$3,$4,$5,$6,false,'draft',clock_timestamp())`, id, p.ProjectID, env, req.Name, req.Description, runtimeID)
	if err != nil {
		return Function{}, mapError(err)
	}
	f, err := scanFunction(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1 AND f.project_id=$2 AND f.environment=$3`, id, p.ProjectID, env))
	if err != nil {
		return Function{}, err
	}
	reply, err = json.Marshal(f)
	if err != nil {
		return Function{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at) VALUES($1,$2,$3,'M01',$4,$5,$6,201,$7,clock_timestamp()+interval '24 hours')`, p.ProjectID, env, actorHash(p), id, key, hash, reply)
	if err != nil {
		return Function{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,$3,'owner','function.create',$4,$5,'success','{}')`, p.ProjectID, env, p.DeveloperID.String(), id, uuid.New())
	if err != nil {
		return Function{}, err
	}
	if err = tx.Commit(); err != nil {
		return Function{}, err
	}
	return f, nil
}
func (s *Store) Get(ctx context.Context, p Principal, id uuid.UUID) (Function, error) {
	if s == nil || s.DB == nil {
		return Function{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Function{}, err
	}
	defer tx.Rollback()
	env, err := lockedProject(ctx, tx, p, false)
	if err != nil {
		return Function{}, err
	}
	f, err := scanFunction(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1 AND f.project_id=$2 AND f.environment=$3 AND f.state!='deleted'`, id, p.ProjectID, env))
	if err != nil {
		return Function{}, mapError(err)
	}
	return f, tx.Commit()
}

type ListOptions struct {
	Limit                                     int
	Cursor, Status, Search, Sort, Environment string
}
type cursor struct {
	Snapshot time.Time `json:"snapshot"`
	Time     time.Time `json:"t"`
	ID       uuid.UUID `json:"i"`
	Binding  string    `json:"b"`
}

func (o ListOptions) validate() error {
	if o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || !utf8.ValidString(o.Search) || strings.ContainsRune(o.Search, 0) || utf8.RuneCountInString(o.Search) > 100 || (o.Sort != "" && o.Sort != "created_at" && o.Sort != "-created_at") || (o.Environment != "" && o.Environment != "development" && o.Environment != "production") {
		return ErrInvalid
	}
	if o.Status != "" && !strings.Contains("|draft|enabled|disabled|deleting|deleted|", "|"+o.Status+"|") {
		return ErrInvalid
	}
	return nil
}
func (o ListOptions) binding(p Principal) string {
	return requestHash([]byte(p.ProjectID.String() + ":" + p.DeveloperID.String() + ":" + o.Status + ":" + o.Search + ":" + o.Sort + ":" + o.Environment))
}
func (s *Store) List(ctx context.Context, p Principal, o ListOptions) (FunctionPage, error) {
	if s == nil || s.DB == nil {
		return FunctionPage{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := FunctionPage{Items: []Function{}}
	if err := o.validate(); err != nil {
		return out, err
	}
	var after cursor
	if o.Cursor != "" {
		b, err := s.Cursors.Open(o.Cursor)
		if err != nil || json.Unmarshal(b, &after) != nil || after.ID == uuid.Nil || after.Time.IsZero() || after.Snapshot.IsZero() || after.Binding != o.binding(p) {
			return out, ErrInvalid
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := lockedProject(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if o.Cursor == "" {
		if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&after.Snapshot); err != nil {
			return out, err
		}
	}
	op, order := "<", "DESC"
	if o.Sort == "created_at" {
		op, order = ">", "ASC"
	}
	args := []any{p.ProjectID, env, o.Status, o.Search, o.Limit + 1}
	q := `SELECT ` + columns + ` FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.project_id=$1 AND f.environment=$2 AND ($3='' OR f.state=$3) AND ($4='' OR strpos(lower(f.name),lower($4))>0)`
	if o.Cursor != "" {
		q += ` AND (f.created_at,f.id) ` + op + ` ($6,$7)`
		args = append(args, after.Time, after.ID)
	}
	args = append(args, after.Snapshot)
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	q += ` AND f.created_at<=$` + strconv.Itoa(len(args))
	q += ` ORDER BY f.created_at ` + order + `,f.id ` + order + ` LIMIT $5`
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		f, e := scanFunction(rows)
		if e != nil {
			return out, e
		}
		out.Items = append(out.Items, f)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	rows.Close()
	if len(out.Items) > o.Limit {
		out.Page.HasMore = true
		out.Items = out.Items[:o.Limit]
		last := out.Items[len(out.Items)-1]
		b, _ := json.Marshal(cursor{Time: last.CreatedAt, ID: last.ID, Binding: o.binding(p), Snapshot: after.Snapshot})
		v, e := s.Cursors.Seal(b)
		if e != nil {
			return out, e
		}
		out.Page.NextCursor = &v
	}
	return out, tx.Commit()
}
