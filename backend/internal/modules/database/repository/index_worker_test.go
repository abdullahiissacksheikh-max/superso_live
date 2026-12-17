//go:build darwin || linux

package repository

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

func TestRestrictedIndexWorkerLifecycle(t *testing.T) {
	// Anonymous isolated socket-only postmaster. No inherited stage DB input.
	admin, pg := testutil.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(stmt string, args ...any) { t.Helper(); _, err := admin.ExecContext(ctx, stmt, args...); must(err) }
	exec(`CREATE TABLE projects(id uuid PRIMARY KEY,developer_id uuid,status text DEFAULT 'active',is_archived bool DEFAULT false);
 CREATE TABLE project_policies(project_id uuid,name text,expression jsonb);
 CREATE TABLE maintenance_audit(project_id uuid,actor_id uuid,receipt_id uuid,event text)`)
	for _, m := range dbmigrations.All {
		exec(m.SQL)
	}
	exec(`CREATE ROLE fixture_api LOGIN;
 CREATE ROLE fixture_index LOGIN NOINHERIT; CREATE ROLE fixture_owner NOLOGIN; GRANT fixture_owner TO fixture_index;
 CREATE ROLE fixture_migrations;
 GRANT fixture_owner TO fixture_migrations;
 REVOKE CREATE ON SCHEMA public FROM PUBLIC;
 ALTER TABLE db_documents OWNER TO fixture_owner; GRANT USAGE,CREATE ON SCHEMA public TO fixture_owner;
 GRANT USAGE ON SCHEMA public TO fixture_api,fixture_index;
 GRANT SELECT,INSERT,UPDATE,DELETE ON ALL TABLES IN SCHEMA public TO fixture_api;
 GRANT SELECT ON db_indexes,db_index_jobs,db_project_index_maintenance TO fixture_index;
 SET ROLE fixture_migrations; ALTER TABLE db_documents ADD COLUMN fixture_proof int; RESET ROLE`)
	asRole := func(user string) *database.DB {
		db, err := database.Connect("postgresql:///postgres?" + url.Values{"user": {user}, "host": {pg}, "sslmode": {"disable"}}.Encode())
		must(err)
		t.Cleanup(func() { db.Close() })
		return db
	}
	api, ddl := asRole("fixture_api"), asRole("fixture_index")
	denied := func(db *database.DB, stmt string) {
		t.Helper()
		_, err := db.ExecContext(ctx, stmt)
		var e *pgconn.PgError
		if !errors.As(err, &e) || e.Code != "42501" {
			t.Fatal("expected PostgreSQL permission denial", err)
		}
	}
	denied(api, "CREATE INDEX denied ON db_documents(doc_id)")
	denied(api, "SET ROLE fixture_index")
	denied(api, "SET ROLE fixture_owner")
	denied(ddl, "CREATE TABLE forbidden(id int)")
	denied(ddl, "UPDATE db_index_jobs SET lease_until=now()")
	dir := t.TempDir()
	must(os.Chmod(dir, 0700))
	path := filepath.Join(dir, "idx.sock")
	w := IndexWorker{DB: ddl.DB, WorkerRole: "fixture_index", OwnerRole: "fixture_owner", APIRole: "fixture_api", APIUID: os.Geteuid()}
	bad := w
	bad.WorkerRole = "fixture_api"
	if _, err := bad.Listen(ctx, path); err == nil {
		t.Fatal("mismatched role accepted")
	}
	exec("GRANT SELECT ON db_documents TO fixture_index")
	if _, err := w.Listen(ctx, path); err == nil {
		t.Fatal("direct document read grant accepted")
	}
	exec("REVOKE SELECT ON db_documents FROM fixture_index")
	exec("GRANT SELECT(data) ON db_documents TO fixture_index")
	if _, err := w.Listen(ctx, path); err == nil {
		t.Fatal("column document read grant accepted")
	}
	exec("REVOKE SELECT(data) ON db_documents FROM fixture_index")
	exec("GRANT UPDATE(lease_until) ON db_index_jobs TO fixture_owner")
	if _, err := w.Listen(ctx, path); err == nil {
		t.Fatal("catalog column write grant accepted")
	}
	exec("REVOKE UPDATE(lease_until) ON db_index_jobs FROM fixture_owner")
	exec("GRANT fixture_owner TO fixture_api")
	if _, err := w.Listen(ctx, path); err == nil {
		t.Fatal("API owner membership accepted")
	}
	exec("REVOKE fixture_owner FROM fixture_api")
	must(os.Chmod(dir, 0770))
	if _, err := w.Listen(ctx, path); err == nil {
		t.Fatal("writable socket directory accepted")
	}
	must(os.Chmod(dir, 0700))
	l, err := w.Listen(ctx, path)
	must(err)
	done := make(chan error, 1)
	go func() { done <- w.Serve(ctx, l) }()
	defer func() { cancel(); must(<-done) }()
	t.Setenv("SUPERSO_INDEX_WORKER_SOCKET", path)
	r := NewIndexRepository(api).(*indexRepository)
	p, owner := uuid.New(), uuid.New()
	exec("INSERT INTO projects(id,developer_id) VALUES($1,$2)", p, owner)
	_, err = NewCollectionRepository(api).Upsert(ctx, p, "items", "items", nil)
	must(err)
	authorize := func(context.Context, uuid.UUID, uuid.UUID) error { return nil }
	enqueue := func(idx *model.Index, action string) *model.IndexJob {
		var job *model.IndexJob
		op := uuid.New()
		expected := idx.Revision
		must(r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
			var e error
			job, e = r.EnqueueTx(ctx, tx, p, op, idx, &expected, action)
			return e
		}))
		return job
	}
	activate := func(job *model.IndexJob) *model.Index {
		op := job.OperationID
		must(r.Prepare(ctx, p, op, authorize))
		must(r.inIndexTx(ctx, p, func(tx *sql.Tx) error { return r.ActivateTx(ctx, tx, p, op, authorize) }))
		must(r.Retire(ctx, p, op))
		idx, e := r.Get(ctx, p, job.IndexID)
		must(e)
		return idx
	}
	absent := func(names []string) {
		t.Helper()
		for _, name := range names {
			var gone bool
			must(api.QueryRowContext(ctx, "SELECT to_regclass($1) IS NULL", name).Scan(&gone))
			if !gone {
				t.Fatal("physical index leaked")
			}
		}
	}
	spec := func() *model.Index {
		return &model.Index{ID: uuid.New(), ProjectID: p, Collection: "items", Name: "price_idx", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "price", Type: "number", Order: "asc"}}}
	}
	// Unique collisions remain classified and invalid concurrent artifacts are dropped.
	exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data) SELECT $1,'items',id,'items/'||id,'{"serial":"duplicate"}' FROM (VALUES ('one'),('two')) f(id)`, p)
	unique := &model.Index{ID: uuid.New(), ProjectID: p, Collection: "items", Name: "serial_idx", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "serial", Type: "string", Order: "asc"}}}
	conflict := enqueue(unique, "create")
	if err := r.Prepare(ctx, p, conflict.OperationID, authorize); err == nil || err.Error() != "UNIQUE_CONFLICT" {
		t.Fatal("unique conflict did not fail safely", err)
	}
	failed, err := r.Jobs(ctx, p, conflict.OperationID)
	must(err)
	if len(failed) != 1 || failed[0].State != "failed" || len(failed[0].PhysicalNames) != 1 {
		t.Fatal("failed job not cleaned")
	}
	absent(failed[0].PhysicalNames)
	must(r.Abort(ctx, p, conflict.OperationID))
	// Observe and interrupt actual concurrent DDL while a writer holds a lock.
	paused := spec()
	paused.Name = "blocked_idx"
	paused.Fields[0].Field = "blocked"
	interrupted := enqueue(paused, "create")
	tx, err := admin.BeginTx(ctx, nil)
	must(err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "LOCK TABLE db_documents IN ROW EXCLUSIVE MODE")
	must(err)
	build, stop := context.WithCancel(ctx)
	defer stop()
	finished := make(chan error, 1)
	go func() { finished <- r.Prepare(build, p, interrupted.OperationID, authorize) }()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var observed bool
		must(admin.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_stat_activity WHERE usename='fixture_index' AND wait_event_type='Lock' AND query LIKE 'CREATE INDEX CONCURRENTLY %')`).Scan(&observed))
		if observed {
			break
		}
		select {
		case err := <-finished:
			t.Fatal("expected blocked DDL", err)
		case <-ctx.Done():
			t.Fatal("worker did not reach CREATE INDEX")
		case <-ticker.C:
		}
	}
	stop()
	select {
	case err := <-finished:
		if !errors.Is(err, model.ErrIndexRecoveryRequired) {
			t.Fatal("cancellation lost recovery obligation", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("DDL cancellation stalled")
	}
	must(tx.Rollback())
	interruptedJobs, err := r.Jobs(ctx, p, interrupted.OperationID)
	must(err)
	if len(interruptedJobs) != 1 || len(interruptedJobs[0].PhysicalNames) != 2 || interruptedJobs[0].State != "recovery_required" {
		t.Fatal("missing interrupted build obligation")
	}
	must(r.Abort(ctx, p, interrupted.OperationID))
	absent(interruptedJobs[0].PhysicalNames)
	initial := enqueue(spec(), "create")
	idx := activate(initial)
	if len(idx.PhysicalNames) != 2 || !idx.PhysicalVerified {
		t.Fatal("missing typed and text artifacts")
	}
	assertProjectLifecycleArtifacts(t, api, idx)
	denied(api, "DROP INDEX "+idx.PhysicalNames[0])
	replacement := activate(enqueue(idx, "rebuild"))
	assertProjectLifecycleArtifacts(t, api, replacement)
	absent(idx.PhysicalNames)
	job := enqueue(replacement, "rebuild")
	must(r.Prepare(ctx, p, job.OperationID, authorize))
	jobs, err := r.Jobs(ctx, p, job.OperationID)
	must(err)
	if len(jobs) != 1 || len(jobs[0].PhysicalNames) != 2 {
		t.Fatal("missing prepared job")
	}
	// An otherwise valid request cannot act outside its API lock.
	if requestArtifact(ctx, path, indexRequest{Version: 1, Action: abortArtifact, Record: job.ID, Project: p}) == nil {
		t.Fatal("unlocked request accepted")
	}
	must(r.withIndexJobConn(ctx, job.ID, func(conn *sql.Conn) error {
		var pid int32
		must(conn.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid))
		req := indexRequest{Version: 1, Action: abortArtifact, Record: job.ID, Project: p, Backend: pid}
		for _, mutate := range []func(*indexRequest){
			func(x *indexRequest) { x.Project = uuid.New() }, func(x *indexRequest) { x.Action = buildArtifact }, func(x *indexRequest) { x.Ordinal = 999 }, func(x *indexRequest) { x.Action = retireArtifact },
		} {
			test := req
			mutate(&test)
			if requestArtifact(ctx, path, test) == nil {
				t.Fatal("unexpected worker authorization")
			}
		}
		return nil
	}))
	// Worker loss leaves a recoverable obligation and no direct API fallback.
	r.workerSocket = filepath.Join(dir, "missing.sock")
	if !errors.Is(r.Abort(ctx, p, job.OperationID), model.ErrIndexRecoveryRequired) {
		t.Fatal("missing worker not surfaced")
	}
	pending, err := r.Jobs(ctx, p, job.OperationID)
	must(err)
	if len(pending) != 1 || pending[0].State != "recovery_required" {
		t.Fatal("missing recovery intent")
	}
	r.workerSocket = path
	must(r.Abort(ctx, p, job.OperationID))
	absent(jobs[0].PhysicalNames)
	assertProjectLifecycleArtifacts(t, api, replacement)
	del := activate(enqueue(replacement, "delete"))
	if del.State != "deleted" {
		t.Fatal("delete did not settle")
	}
	absent(replacement.PhysicalNames)
	final := spec()
	final.Name = "second_idx"
	retained := activate(enqueue(final, "create"))
	exec("UPDATE projects SET status='archived',is_archived=true WHERE id=$1", p)
	var started, completed bool
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	must(r.CleanupProjectIndexes(parentMaintenanceContext(owner), p))
	absent(retained.PhysicalNames)
	var audit int
	must(api.QueryRowContext(ctx, "SELECT count(*) FROM maintenance_audit").Scan(&audit))
	if audit != 2 {
		t.Fatal("maintenance audit incomplete")
	}
	t.Log("restricted roles, direct DDL denial, migration inheritance, collision, interrupted DDL, two artifacts, rebuild, abort, retirement, project maintenance and audit passed")
}
