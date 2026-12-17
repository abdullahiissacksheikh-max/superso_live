package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
)

type IndexPreparationAuthorizer func(context.Context, uuid.UUID, uuid.UUID) error

// DeleteExpiredTx must re-use the authoritative document soft-delete/history/
// audit/outbox transaction. The worker already locks the row and supplies its
// current version/expiry and the installed TTL index revision.
type DeleteExpiredTx func(context.Context, *sql.Tx, uuid.UUID, string, string, int64, time.Time, uuid.UUID, int64, int) error

type ManagedIndexRepository interface {
	Status(context.Context, uuid.UUID, uuid.UUID) (*model.Index, error)
	IndexRepository
	EnqueueTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, *model.Index, *int64, string) (*model.IndexJob, error)
	Prepare(context.Context, uuid.UUID, uuid.UUID, IndexPreparationAuthorizer) error
	ActivateTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, IndexPreparationAuthorizer) error
	Retire(context.Context, uuid.UUID, uuid.UUID) error
	Abort(context.Context, uuid.UUID, uuid.UUID) error
	Jobs(context.Context, uuid.UUID, uuid.UUID) ([]model.IndexJob, error)
	UpdateTTLTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, uuid.UUID, int64, model.IndexTTL, IndexPreparationAuthorizer, DeleteExpiredTx) error
	RunTTLBatch(context.Context, uuid.UUID, uuid.UUID, int, DeleteExpiredTx) (int, error)
}

const indexLifecycleColumns = `id,project_id,collection,name,index_type,fields,status,pg_index_name,query_count,last_used_at,error_message,created_at,updated_at,revision,state,implementation_state,definition_fingerprint,generation,physical_verified,constraint_enforced,physical_names,supported_query_signatures,expire_after_seconds,ttl`
const indexJobColumns = `id,project_id,operation_id,index_id,action,state,source_revision,generation,definition,physical_names,previous_names,lease_id,lease_until,failure_code,last_heartbeat`

func ReadManagedIndexTx(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (*model.Index, error) {
	return scanIndex(tx.QueryRowContext(ctx, `SELECT `+indexLifecycleColumns+` FROM db_indexes WHERE project_id=$1 AND id=$2 FOR UPDATE`, p, id))
}
func (r *indexRepository) getTx(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (*model.Index, error) {
	return ReadManagedIndexTx(ctx, tx, p, id)
}
func (r *indexRepository) inIndexTx(ctx context.Context, p uuid.UUID, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = LockRuleProject(ctx, tx, p); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func scanIndexJob(row indexScanner) (*model.IndexJob, error) {
	j := &model.IndexJob{}
	var physical, previous []byte
	var lease uuid.NullUUID
	var until, heartbeat sql.NullTime
	var failure sql.NullString
	err := row.Scan(&j.ID, &j.ProjectID, &j.OperationID, &j.IndexID, &j.Action, &j.State, &j.SourceRevision, &j.Generation, &j.Definition, &physical, &previous, &lease, &until, &failure, &heartbeat)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, dbErrors.ErrIndexNotFound
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(physical, &j.PhysicalNames); err != nil {
		return nil, err
	}
	if err = json.Unmarshal(previous, &j.PreviousNames); err != nil {
		return nil, err
	}
	if lease.Valid {
		j.LeaseID = &lease.UUID
	}
	if until.Valid {
		j.LeaseUntil = &until.Time
	}
	if failure.Valid {
		j.FailureCode = &failure.String
	}
	if heartbeat.Valid {
		j.LastHeartbeat = &heartbeat.Time
	}
	return j, nil
}
func (r *indexRepository) Jobs(ctx context.Context, p, op uuid.UUID) ([]model.IndexJob, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 ORDER BY created_at,id`, p, op)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.IndexJob{}
	for rows.Next() {
		j, err := scanIndexJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, rows.Err()
}
func (r *indexRepository) EnqueueTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, definition *model.Index, expected *int64, action string) (*model.IndexJob, error) {
	if p == uuid.Nil || op == uuid.Nil || definition == nil || expected == nil {
		return nil, model.ErrIndexPreparationRequired
	}
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	if action != "create" && action != "rebuild" && action != "delete" {
		return nil, indexengine.ErrDefinition
	}
	var current *model.Index
	var err error
	if action != "create" {
		current, err = r.getTx(ctx, tx, p, definition.ID)
		if err != nil {
			return nil, err
		}
		if current.Revision != *expected {
			return nil, model.ErrIndexVersionConflict
		}
		if current.State == "deleted" {
			return nil, dbErrors.ErrIndexNotFound
		}
		definition = current
	}
	copy := *definition
	definition = &copy
	definition.ProjectID = p
	if action != "delete" {
		if action == "create" {
			err = indexengine.Validate(definition)
		} else {
			err = indexengine.ValidateForBuild(definition)
		}
		if err != nil {
			return nil, err
		}
		if err = GuardCollectionTx(ctx, tx, p, definition.Collection); err != nil {
			return nil, err
		}
	}
	if action == "create" {
		// Generation/readiness are server state, never caller-controlled definition.
		definition.Generation = 0
		definition.PhysicalVerified = false
		definition.ConstraintEnforced = false
		definition.PhysicalNames = nil
		definition.SupportedQuerySignatures = nil
		if *expected != 0 {
			return nil, model.ErrIndexVersionConflict
		}
		if definition.ID == uuid.Nil {
			definition.ID = uuid.New()
		}
		fingerprint, err := indexengine.Fingerprint(definition)
		if err != nil {
			return nil, err
		}
		definition.Fingerprint = fingerprint
		var duplicate bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_indexes WHERE project_id=$1 AND collection=$2 AND state<>'deleted' AND (name=$3 OR (definition_fingerprint<>'' AND definition_fingerprint=$4)))`, p, definition.Collection, definition.Name, fingerprint).Scan(&duplicate); err != nil {
			return nil, err
		}
		if duplicate {
			return nil, dbErrors.ErrIndexExists
		}
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state<>'deleted'`, p).Scan(&count); err != nil {
			return nil, err
		}
		if count >= 50 {
			return nil, model.ErrIndexQuota
		}
		fields, _ := json.Marshal(definition.Fields)
		ttl, _ := json.Marshal(definition.TTL)
		_, err = tx.ExecContext(ctx, `INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status,state,implementation_state,definition_fingerprint,expire_after_seconds,ttl)VALUES($1,$2,$3,$4,$5,$6,'building','queued','managed_pending',$7,$8,$9)`, definition.ID, p, definition.Collection, definition.Name, definition.IndexType, fields, fingerprint, definition.ExpireAfterSeconds, ttl)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, dbErrors.ErrIndexExists
			}
			return nil, err
		}
		definition.Revision = 1
	}
	job := &model.IndexJob{ID: uuid.New(), ProjectID: p, OperationID: op, IndexID: definition.ID, Action: action, State: "queued", SourceRevision: definition.Revision, Generation: definition.Generation + 1, PreviousNames: definition.PhysicalNames, PhysicalNames: []string{}}
	if action == "delete" {
		job.Generation = definition.Generation
	}
	job.Definition, err = json.Marshal(definition)
	if err != nil {
		return nil, err
	}
	physical, _ := json.Marshal(job.PhysicalNames)
	previous, _ := json.Marshal(job.PreviousNames)
	_, err = tx.ExecContext(ctx, `INSERT INTO db_index_jobs(id,project_id,operation_id,index_id,action,source_revision,generation,definition,physical_names,previous_names)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, job.ID, p, op, job.IndexID, action, job.SourceRevision, job.Generation, job.Definition, physical, previous)
	if err != nil {
		return nil, err
	}
	return job, nil
}
func checkIndexAuthority(ctx context.Context, p, op uuid.UUID, authorize IndexPreparationAuthorizer) error {
	if authorize == nil {
		return model.ErrIndexUnauthorized
	}
	return authorize(ctx, p, op)
}
func (r *indexRepository) Prepare(ctx context.Context, p, op uuid.UUID, authorize IndexPreparationAuthorizer) error {
	if err := checkIndexAuthority(ctx, p, op, authorize); err != nil {
		return err
	}
	jobs, err := r.Jobs(ctx, p, op)
	if err != nil {
		return err
	}
	if len(jobs) == 0 {
		return dbErrors.ErrIndexNotFound
	}
	for _, job := range jobs {
		if err = r.prepareOne(ctx, job, authorize); err != nil {
			return err
		}
	}
	return nil
}
func (r *indexRepository) prepareOne(ctx context.Context, job model.IndexJob, authorize IndexPreparationAuthorizer) error {
	// A session lock excludes a second builder even after a worker lease expires.
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	key := "superso:index-job:" + job.ID.String()
	var locked bool
	if err = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return model.ErrIndexQuota
	}
	defer unlockIndexSession(conn, key)
	if err = checkIndexAuthority(ctx, job.ProjectID, job.OperationID, authorize); err != nil {
		return err
	}
	var definition model.Index
	if err = json.Unmarshal(job.Definition, &definition); err != nil {
		return err
	}
	var schema string
	if err = conn.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		return err
	}
	var physical []indexengine.Physical
	if job.Action != "delete" {
		physical, err = indexengine.Compile(&definition, job.Generation, schema)
		if err != nil {
			return err
		}
		job.PhysicalNames = []string{}
		for _, entry := range physical {
			job.PhysicalNames = append(job.PhysicalNames, entry.Name)
		}
	}
	lease := uuid.New()
	err = r.inIndexTx(ctx, job.ProjectID, func(tx *sql.Tx) error {
		fresh, e := scanIndexJob(tx.QueryRowContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 AND id=$3 FOR UPDATE`, job.ProjectID, job.OperationID, job.ID))
		if e != nil {
			return e
		}
		if fresh.State == "prepared" || fresh.State == "activated" || fresh.State == "completed" {
			job.State = fresh.State
			return nil
		}
		if fresh.State != "queued" && fresh.State != "building" {
			return model.ErrIndexPreparationRequired
		}
		var active int
		if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND id<>$2 AND state IN ('building','recovery_required')`, job.ProjectID, job.ID).Scan(&active); e != nil {
			return e
		}
		if active >= 2 {
			return model.ErrIndexQuota
		}
		current, e := r.getTx(ctx, tx, job.ProjectID, job.IndexID)
		if e != nil {
			return e
		}
		if current.Revision != job.SourceRevision {
			return model.ErrIndexVersionConflict
		}
		if job.Action != "delete" {
			if e = GuardCollectionTx(ctx, tx, job.ProjectID, definition.Collection); e != nil {
				return e
			}
		}
		if definition.IndexType == model.IndexTypeUnique && job.Action != "delete" && !current.ConstraintEnforced {
			if e = bumpCollectionFenceTx(ctx, tx, job.ProjectID); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, `UPDATE db_indexes SET constraint_enforced=TRUE WHERE project_id=$1 AND id=$2`, job.ProjectID, job.IndexID); e != nil {
				return e
			}
		}
		names, _ := json.Marshal(job.PhysicalNames)
		_, e = tx.ExecContext(ctx, `UPDATE db_index_jobs SET state='building',physical_names=$4,lease_id=$5,lease_until=NOW()+INTERVAL '5 minutes',last_heartbeat=NOW(),updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3`, job.ProjectID, job.OperationID, job.ID, names, lease)
		if e != nil {
			return e
		}
		if current.Generation == 0 && job.Action != "delete" {
			_, e = tx.ExecContext(ctx, `UPDATE db_indexes SET state='building',status='building' WHERE project_id=$1 AND id=$2`, job.ProjectID, job.IndexID)
		}
		return e
	})
	if err != nil {
		return err
	}
	if job.State == "prepared" || job.State == "activated" || job.State == "completed" {
		return nil
	}
	buildCtx, cancelBuild := context.WithCancelCause(ctx)
	defer cancelBuild(nil)
	stopHeartbeat := r.startIndexBuildHeartbeat(buildCtx, job, lease, 20*time.Second, cancelBuild)
	defer stopHeartbeat()
	failure := func(cause error) error {
		stopHeartbeat()
		if errors.Is(context.Cause(buildCtx), model.ErrIndexLeaseLost) {
			cause = model.ErrIndexLeaseLost
		}
		code := safeIndexFailure(cause)
		cleanupErr := r.cleanupCandidate(ctx, job, schema, conn)
		state := "failed"
		if cleanupErr != nil {
			state = "recovery_required"
		}
		markCtx, cancelMark := context.WithTimeout(context.Background(), indexCleanupTimeout)
		defer cancelMark()
		markErr := r.inIndexTx(markCtx, job.ProjectID, func(tx *sql.Tx) error {
			result, e := tx.ExecContext(markCtx, `UPDATE db_index_jobs SET state=$4,failure_code=$5,lease_id=NULL,lease_until=NULL,updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3 AND lease_id=$6 AND state='building'`, job.ProjectID, job.OperationID, job.ID, state, code, lease)
			if e != nil {
				return e
			}
			count, e := result.RowsAffected()
			if e != nil {
				return e
			}
			if count != 1 {
				return model.ErrIndexLeaseLost
			}
			current, e := r.getTx(markCtx, tx, job.ProjectID, job.IndexID)
			if e != nil {
				return e
			}
			if current.Generation == 0 {
				if cleanupErr == nil && current.ConstraintEnforced {
					if e = bumpCollectionFenceTx(markCtx, tx, job.ProjectID); e != nil {
						return e
					}
				}
				_, e = tx.ExecContext(markCtx, `UPDATE db_indexes SET state='failed',status='error',error_message=$3,constraint_enforced=$4 WHERE project_id=$1 AND id=$2`, job.ProjectID, job.IndexID, code, cleanupErr != nil && current.ConstraintEnforced)
			}
			return e
		})
		if cleanupErr != nil || markErr != nil {
			return model.ErrIndexRecoveryRequired
		}
		return fmt.Errorf("%s", code)
	}
	if job.Action != "delete" {
		fields, _ := json.Marshal(definition.Fields)
		var invalid int64
		validationCtx, cancel := context.WithTimeout(buildCtx, 30*time.Second)
		err = conn.QueryRowContext(validationCtx, `SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection=$2 AND is_deleted=FALSE AND NOT superso_index_values_valid(data,$3)`, job.ProjectID, definition.Collection, fields).Scan(&invalid)
		cancel()
		if err != nil {
			return failure(err)
		}
		if invalid > 0 {
			return failure(indexengine.ErrDefinition)
		}
		if _, err = conn.ExecContext(buildCtx, `SET lock_timeout='5s';SET statement_timeout='4min'`); err != nil {
			return failure(err)
		}
		defer resetIndexSession(conn)
		for ordinal, entry := range physical {
			if err = checkIndexAuthority(buildCtx, job.ProjectID, job.OperationID, authorize); err != nil {
				return failure(err)
			}
			exists, valid, e := physicalIndexValid(buildCtx, conn, schema, entry.Name, entry.Unique, entry.Method)
			if e != nil {
				return failure(e)
			}
			if exists && !valid {
				return failure(errors.New("invalid physical generation"))
			}
			if !exists {
				if err = r.artifact(buildCtx, conn, schema, indexRequest{Action: buildArtifact, Project: job.ProjectID, Record: job.ID, Lease: lease, Ordinal: uint32(ordinal)}, entry); err != nil {
					return failure(err)
				}
			}
			_, valid, err = physicalIndexValid(buildCtx, conn, schema, entry.Name, entry.Unique, entry.Method)
			if err != nil {
				return failure(err)
			}
			if !valid {
				return failure(errors.New("invalid physical generation"))
			}
		}
	}
	if err = checkIndexAuthority(buildCtx, job.ProjectID, job.OperationID, authorize); err != nil {
		return failure(err)
	}
	stopHeartbeat()
	if cause := context.Cause(buildCtx); cause != nil {
		return failure(cause)
	}
	err = r.inIndexTx(ctx, job.ProjectID, func(tx *sql.Tx) error {
		current, e := r.getTx(ctx, tx, job.ProjectID, job.IndexID)
		if e != nil {
			return e
		}
		if current.Revision != job.SourceRevision {
			return model.ErrIndexVersionConflict
		}
		result, e := tx.ExecContext(ctx, `UPDATE db_index_jobs SET state='prepared',lease_id=NULL,lease_until=NULL,last_heartbeat=NOW(),updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3 AND lease_id=$4`, job.ProjectID, job.OperationID, job.ID, lease)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return model.ErrIndexPreparationRequired
		}
		return nil
	})
	if err != nil {
		return failure(err)
	}
	return nil
}
func safeIndexFailure(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return "UNIQUE_CONFLICT"
	}
	if errors.Is(err, indexengine.ErrDefinition) {
		return "INDEX_VALUE_INVALID"
	}
	if errors.Is(err, model.ErrIndexUnauthorized) {
		return "INDEX_PREPARATION_UNAUTHORIZED"
	}
	if errors.Is(err, model.ErrIndexVersionConflict) {
		return "VERSION_CONFLICT"
	}
	if errors.Is(err, model.ErrIndexLeaseLost) {
		return "INDEX_BUILD_LEASE_LOST"
	}
	return "INDEX_BUILD_FAILED"
}
func physicalIndexValid(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}, schema, name string, unique bool, method string) (bool, bool, error) {
	var exists, valid bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname=$2),EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_am a ON a.oid=c.relam WHERE n.nspname=$1 AND c.relname=$2 AND i.indrelid=to_regclass(quote_ident($1)||'.db_documents') AND i.indisvalid AND i.indisready AND i.indisunique=$3 AND a.amname=$4)`, schema, name, unique, method).Scan(&exists, &valid)
	return exists, valid, err
}
func (r *indexRepository) cleanupCandidate(ctx context.Context, job model.IndexJob, schema string, conn *sql.Conn) error {
	if job.Action == "delete" {
		current, err := r.Get(ctx, job.ProjectID, job.IndexID)
		if err != nil {
			return err
		}
		if current.State == "deleting" || current.Revision > job.SourceRevision {
			return model.ErrIndexRecoveryRequired
		}
		return nil
	}
	current, err := r.Get(ctx, job.ProjectID, job.IndexID)
	if err != nil {
		return err
	}
	if current.Generation >= job.Generation {
		return model.ErrIndexRecoveryRequired
	}
	for ordinal, name := range job.PhysicalNames {
		if !strings.HasPrefix(name, "sxi_"+strings.ReplaceAll(job.IndexID.String(), "-", "")+"_g"+fmt.Sprint(job.Generation)+"_") {
			return model.ErrIndexRecoveryRequired
		}
		if err = r.artifact(ctx, conn, schema, indexRequest{Action: abortArtifact, Project: job.ProjectID, Record: job.ID, Ordinal: uint32(ordinal)}, indexengine.Physical{Name: name}); err != nil {
			return err
		}
	}
	return nil
}
func (r *indexRepository) ActivateTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, authorize IndexPreparationAuthorizer) error {
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return err
	}
	if err := checkIndexAuthority(ctx, p, op, authorize); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 ORDER BY id FOR UPDATE`, p, op)
	if err != nil {
		return err
	}
	jobs := []*model.IndexJob{}
	for rows.Next() {
		j, e := scanIndexJob(rows)
		if e != nil {
			rows.Close()
			return e
		}
		jobs = append(jobs, j)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(jobs) == 0 {
		return dbErrors.ErrIndexNotFound
	}
	var schema string
	if err = tx.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		return err
	}
	for _, job := range jobs {
		// Workers hold the matching session-level lock while touching physical
		// artifacts. Hold its transaction-level counterpart through COMMIT.
		// Never wait here: workers may be waiting for our graph/row locks.
		var candidateLocked bool
		if err = tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended($1,0))`, "superso:index-job:"+job.ID.String()).Scan(&candidateLocked); err != nil {
			return err
		}
		if !candidateLocked {
			return model.ErrIndexQuota
		}

		if job.State == "activated" || job.State == "completed" {
			continue
		}
		if job.State != "prepared" {
			return model.ErrIndexPreparationRequired
		}
		current, e := r.getTx(ctx, tx, p, job.IndexID)
		if e != nil {
			return e
		}
		if current.Revision != job.SourceRevision {
			return model.ErrIndexVersionConflict
		}
		if job.Action == "delete" {
			_, err = tx.ExecContext(ctx, `UPDATE db_indexes SET state='deleting',status='disabled',physical_verified=FALSE,revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND id=$2`, p, job.IndexID)
		} else {
			var definition model.Index
			if err = json.Unmarshal(job.Definition, &definition); err != nil {
				return err
			}
			if err = GuardCollectionTx(ctx, tx, p, definition.Collection); err != nil {
				return err
			}
			physical, e := indexengine.Compile(&definition, job.Generation, schema)
			if e != nil {
				return e
			}
			signatures := []string{}
			for _, entry := range physical {
				_, valid, e := physicalIndexValid(ctx, tx, schema, entry.Name, entry.Unique, entry.Method)
				if e != nil {
					return e
				}
				if !valid {
					return model.ErrIndexPreparationRequired
				}
				signatures = append(signatures, indexengine.CompilerVersion+":"+entry.Signature)
			}
			fingerprint, e := indexengine.Fingerprint(&definition)
			if e != nil {
				return e
			}
			names, _ := json.Marshal(job.PhysicalNames)
			signatureRaw, _ := json.Marshal(signatures)
			_, err = tx.ExecContext(ctx, `UPDATE db_indexes SET state='ready',status='ready',implementation_state='managed',definition_fingerprint=$3,generation=$4,physical_verified=TRUE,physical_names=$5,supported_query_signatures=$6,constraint_enforced=$7,revision=revision+1,error_message=NULL,updated_at=NOW() WHERE project_id=$1 AND id=$2`, p, job.IndexID, fingerprint, job.Generation, names, signatureRaw, definition.IndexType == model.IndexTypeUnique)
		}
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE db_index_jobs SET state='activated',updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, job.ID); err != nil {
			return err
		}
	}
	return nil
}

// withIndexJobConn serializes build/abort/retire for the same durable job.
func (r *indexRepository) withIndexJobConn(ctx context.Context, id uuid.UUID, fn func(*sql.Conn) error) error {
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	key := "superso:index-job:" + id.String()
	var locked bool
	if err = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return model.ErrIndexQuota
	}
	defer unlockIndexSession(conn, key)
	return fn(conn)
}
func (r *indexRepository) Retire(ctx context.Context, p, op uuid.UUID) error {
	jobs, err := r.Jobs(ctx, p, op)
	if err != nil {
		return err
	}
	if len(jobs) == 0 {
		return dbErrors.ErrIndexNotFound
	}
	for _, listed := range jobs {
		err = r.withIndexJobConn(ctx, listed.ID, func(conn *sql.Conn) error {
			job, e := scanIndexJob(conn.QueryRowContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, listed.ID))
			if e != nil {
				return e
			}
			if job.State == "completed" {
				return nil
			}
			if job.State != "activated" && job.State != "recovery_required" {
				return model.ErrIndexPreparationRequired
			}
			current, e := r.Get(ctx, p, job.IndexID)
			if e != nil {
				return e
			}
			if job.Action == "delete" {
				if current.State != "deleting" || current.Revision != job.SourceRevision+1 {
					return model.ErrIndexVersionConflict
				}
			} else if current.Generation != job.Generation {
				return model.ErrIndexVersionConflict
			}
			var schema string
			if e = conn.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); e != nil {
				return e
			}
			for ordinal, name := range job.PreviousNames {
				if !strings.HasPrefix(name, "sxi_"+strings.ReplaceAll(job.IndexID.String(), "-", "")+"_g") {
					return model.ErrIndexRecoveryRequired
				}
				if e = r.artifact(ctx, conn, schema, indexRequest{Action: retireArtifact, Project: job.ProjectID, Record: job.ID, Ordinal: uint32(ordinal)}, indexengine.Physical{Name: name}); e != nil {
					markCtx, cancelMark := context.WithTimeout(context.Background(), indexCleanupTimeout)
					_, _ = r.db.ExecContext(markCtx, `UPDATE db_index_jobs SET state='recovery_required',failure_code='INDEX_RETIRE_FAILED' WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, job.ID)
					cancelMark()
					return model.ErrIndexRecoveryRequired
				}
			}
			return r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
				if job.Action == "delete" {
					if e := bumpCollectionFenceTx(ctx, tx, p); e != nil {
						return e
					}
					if _, e := tx.ExecContext(ctx, `UPDATE db_indexes SET state='deleted',physical_verified=FALSE,constraint_enforced=FALSE,physical_names='[]',supported_query_signatures='[]',revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND id=$2 AND state='deleting'`, p, job.IndexID); e != nil {
						return e
					}
				}
				_, e := tx.ExecContext(ctx, `UPDATE db_index_jobs SET state='completed',failure_code=NULL,updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, job.ID)
				return e
			})
		})
		if err != nil {
			return err
		}
	}
	return nil
}
func (r *indexRepository) Abort(ctx context.Context, p, op uuid.UUID) error {
	jobs, err := r.Jobs(ctx, p, op)
	if err != nil {
		return err
	}
	if len(jobs) == 0 {
		return dbErrors.ErrIndexNotFound
	}
	for _, listed := range jobs {
		err = r.withIndexJobConn(ctx, listed.ID, func(conn *sql.Conn) error {
			job, err := scanIndexJob(conn.QueryRowContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, listed.ID))
			if err != nil {
				return err
			}
			switch job.State {
			case "cancelled":
				// A later rebuild may already own this generation's artifact names.
				return nil
			case "failed":
				// The builder only records failed after candidate cleanup succeeded.
				// Its resource slot is free, so another job may already own the names.
			case "queued", "building", "prepared", "recovery_required":
				var schema string
				if err = conn.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
					return err
				}
				err = r.cleanupCandidate(ctx, *job, schema, conn)
			default:
				return model.ErrIndexRecoveryRequired
			}

			cleanupErr := err
			state := "cancelled"
			if cleanupErr != nil {
				state = "recovery_required"
			}
			err = r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
				current, err := r.getTx(ctx, tx, p, job.IndexID)
				if err != nil {
					return err
				}
				updateCatalog := cleanupErr == nil && current.Generation == 0
				if updateCatalog && job.State == "failed" {
					// Preserve the catalog of a replacement job. Cancelled jobs no
					// longer own catalog state; another unsettled or failed job may.
					err = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM db_index_jobs WHERE project_id=$1 AND index_id=$2 AND id<>$3 AND state<>'cancelled')`, p, job.IndexID, job.ID).Scan(&updateCatalog)
					if err != nil {
						return err
					}
				}
				if updateCatalog {
					if current.ConstraintEnforced {
						if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
							return err
						}
					}
					if _, err = tx.ExecContext(ctx, `UPDATE db_indexes SET state='cancelled',status='disabled',constraint_enforced=FALSE WHERE project_id=$1 AND id=$2`, p, job.IndexID); err != nil {
						return err
					}
				}
				_, err = tx.ExecContext(ctx, `UPDATE db_index_jobs SET state=$4,lease_id=NULL,lease_until=NULL,updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3`, p, op, job.ID, state)
				return err
			})
			if err != nil {
				return err
			}
			if cleanupErr != nil {
				return model.ErrIndexRecoveryRequired
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *indexRepository) UpdateTTLTx(ctx context.Context, tx *sql.Tx, p, op, id uuid.UUID, expected int64, settings model.IndexTTL, authorize IndexPreparationAuthorizer, deleter DeleteExpiredTx) error {
	if err := checkIndexAuthority(ctx, p, op, authorize); err != nil {
		return err
	}
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return err
	}
	idx, err := r.getTx(ctx, tx, p, id)
	if err != nil {
		return err
	}
	if idx.Revision != expected {
		return model.ErrIndexVersionConflict
	}
	if idx.IndexType != model.IndexTypeTTL || idx.State != "ready" || !idx.PhysicalVerified {
		return model.ErrIndexPreparationRequired
	}
	if settings.State != "paused" && settings.State != "active" || settings.GraceSeconds < 86400 {
		return indexengine.ErrDefinition
	}
	if settings.State == "active" && deleter == nil {
		return model.ErrTTLDeleterUnavailable
	}
	if settings.State == "active" {
		if err = GuardCollectionTx(ctx, tx, p, idx.Collection); err != nil {
			return err
		}
		if idx.TTL == nil || idx.TTL.State != "active" {
			now := time.Now().UTC()
			settings.ActivationCutoff = &now
		} else {
			settings.ActivationCutoff = idx.TTL.ActivationCutoff
		}
	} else {
		if settings.CatchUpThrough != nil {
			return indexengine.ErrDefinition
		}
		if idx.TTL != nil {
			settings.ActivationCutoff = idx.TTL.ActivationCutoff
		}
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE db_indexes SET ttl=$3,revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND id=$2`, p, id, raw)
	return err
}
func (r *indexRepository) RunTTLBatch(ctx context.Context, p, id uuid.UUID, limit int, deleter DeleteExpiredTx) (int, error) {
	if deleter == nil {
		return 0, model.ErrTTLDeleterUnavailable
	}
	if limit < 1 || limit > 100 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	// Installed recurring authority survives human grant expiry. Reconfiguration
	// and project deletion still fence this whole bounded transaction.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended($1,0))`, "superso:project-graph:"+p.String()); err != nil {
		return 0, err
	}
	idx, err := r.getTx(ctx, tx, p, id)
	if err != nil {
		return 0, err
	}
	if idx.IndexType != model.IndexTypeTTL || idx.State != "ready" || !idx.PhysicalVerified || idx.TTL == nil || idx.TTL.State != "active" || idx.TTL.ActivationCutoff == nil || idx.ExpireAfterSeconds == nil || len(idx.Fields) != 1 || idx.TTL.GraceSeconds < 86400 {
		return 0, model.ErrIndexPreparationRequired
	}
	if err = GuardCollectionTx(ctx, tx, p, idx.Collection); err != nil {
		return 0, err
	}
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT status='active' FROM projects WHERE id=$1`, p).Scan(&active); err != nil {
		return 0, err
	}
	if !active {
		return 0, model.ErrIndexUnauthorized
	}
	var schema string
	if err = tx.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		return 0, err
	}
	stamp := indexengine.TypedExpression(idx.Fields[0], schema)
	expiry := "(" + stamp + " + ($3::double precision * INTERVAL '1 second'))"
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	rows, err := tx.QueryContext(ctx, `SELECT doc_id,version,`+expiry+` FROM db_documents WHERE project_id=$1 AND collection=$2 AND NOT is_deleted AND (`+stamp+`)<=NOW()-(($3::bigint+$4::bigint)::double precision * INTERVAL '1 second') AND updated_at<=NOW()-($4::double precision * INTERVAL '1 second') AND ((`+stamp+`)>$5::timestamptz-($3::double precision * INTERVAL '1 second') OR ($6::timestamptz IS NOT NULL AND (`+stamp+`)<=$6::timestamptz-($3::double precision * INTERVAL '1 second'))) ORDER BY (`+stamp+`) ASC,doc_id ASC LIMIT $7 FOR UPDATE SKIP LOCKED`, p, idx.Collection, *idx.ExpireAfterSeconds, idx.TTL.GraceSeconds, *idx.TTL.ActivationCutoff, idx.TTL.CatchUpThrough, limit)
	if err != nil {
		return 0, err
	}
	type candidate struct {
		id      string
		version int64
		expiry  time.Time
	}
	candidates := []candidate{}
	for rows.Next() {
		var c candidate
		if err = rows.Scan(&c.id, &c.version, &c.expiry); err != nil {
			rows.Close()
			return 0, err
		}
		candidates = append(candidates, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	if len(candidates) == 0 {
		return 0, tx.Commit()
	}
	var used int
	err = tx.QueryRowContext(ctx, `INSERT INTO db_index_ttl_budgets(project_id,minute,used)VALUES($1,date_trunc('minute',NOW()),$2) ON CONFLICT(project_id,minute)DO UPDATE SET used=db_index_ttl_budgets.used+EXCLUDED.used WHERE db_index_ttl_budgets.used+EXCLUDED.used<=100 RETURNING used`, p, len(candidates)).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, model.ErrIndexQuota
	}
	if err != nil {
		return 0, err
	}
	for _, c := range candidates {
		if err = deleter(ctx, tx, p, idx.Collection, c.id, c.version, c.expiry, idx.ID, idx.Revision, idx.Generation); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return len(candidates), nil
}

// NormalizeIndexWriteError preserves existing document-ID conflict behavior;
// only server-generated managed index constraints receive the new typed code.
func NormalizeIndexWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		if pg.Code == "23505" && strings.HasPrefix(pg.ConstraintName, "sxi_") {
			return &dbErrors.DatabaseError{Code: "UNIQUE_CONFLICT", Message: "a managed unique index rejected the write", StatusCode: 409}
		}
		if pg.Code == "P0001" && pg.Message == "INDEX_VALUE_INVALID" {
			return &dbErrors.DatabaseError{Code: "INDEX_VALUE_INVALID", Message: "a managed index field has an invalid value", StatusCode: 422}
		}
	}
	return err
}

// PauseCollectionTTLTx is called by managed collection deletion in the same
// graph transaction. Explicit restoration must never resume an old TTL schedule.
func PauseCollectionTTLTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) error {
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE db_indexes SET ttl=jsonb_set(ttl,'{state}','"paused"'),revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND index_type='ttl' AND ttl->>'state'='active' AND (collection=$2 OR left(collection,length($2)+1)=$2||'/')`, p, path)
	return err
}

// Status qualifies present physical validity instead of repeating a stale
// catalog flag. It does not rewrite metadata or claim universal query latency.
func (r *indexRepository) Status(ctx context.Context, p, id uuid.UUID) (*model.Index, error) {
	idx, err := r.Get(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if !idx.PhysicalVerified {
		return idx, nil
	}
	var schema string
	if err = r.db.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		return nil, err
	}
	physical, err := indexengine.Compile(idx, idx.Generation, schema)
	if err != nil {
		return nil, err
	}
	valid := len(physical) == len(idx.PhysicalNames) && len(physical) > 0
	for _, entry := range physical {
		_, ok, err := physicalIndexValid(ctx, r.db, schema, entry.Name, entry.Unique, entry.Method)
		if err != nil {
			return nil, err
		}
		valid = valid && ok
	}
	if !valid {
		idx.PhysicalVerified = false
		idx.State = "failed"
		idx.Status = model.IndexStatusError
		code := "INDEX_PHYSICAL_INVALID"
		idx.ErrorMessage = &code
	}
	return idx, nil
}

// startIndexBuildHeartbeat retains the per-project build slot across arbitrarily
// many bounded DDL artifacts. Losing the durable lease or renewal storage causes
// cancellation, not an unfenced continued build. The session lock remains the
// final same-job exclusion while safe cleanup records any residuals.
func (r *indexRepository) startIndexBuildHeartbeat(ctx context.Context, job model.IndexJob, lease uuid.UUID, interval time.Duration, cancelBuild context.CancelCauseFunc) func() {
	heartbeatCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				beatCtx, cancel := context.WithTimeout(heartbeatCtx, 5*time.Second)
				result, err := r.db.ExecContext(beatCtx, `UPDATE db_index_jobs SET lease_until=NOW()+INTERVAL '5 minutes',last_heartbeat=NOW(),updated_at=NOW() WHERE project_id=$1 AND operation_id=$2 AND id=$3 AND lease_id=$4 AND state='building'`, job.ProjectID, job.OperationID, job.ID, lease)
				cancel()
				if heartbeatCtx.Err() != nil {
					return
				}
				if err == nil {
					var count int64
					count, err = result.RowsAffected()
					if err == nil && count != 1 {
						err = model.ErrIndexLeaseLost
					}
				}
				if err != nil {
					cancelBuild(model.ErrIndexLeaseLost)
					return
				}
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { stop(); <-done }) }
}
