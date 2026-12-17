package logs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/cursor"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

type fixtureReader struct {
	data          map[uuid.UUID][]byte
	fail, corrupt bool
	calls         int
}

func (r *fixtureReader) Read(ctx context.Context, tx *sql.Tx, s Scope, o accounting.Object) ([]byte, error) {
	r.calls++
	if r.fail {
		return nil, ErrUnavailable
	}
	if tx == nil || s.JobID == uuid.Nil || s.LeaseID == uuid.Nil || s.Principal.DeveloperID == uuid.Nil || o.Kind != "log" {
		return nil, ErrUnavailable
	}
	b := append([]byte{}, r.data[o.ID]...)
	if r.corrupt {
		b = append(b, '!')
	}
	return b, nil
}

type fixture struct {
	t                     *testing.T
	s                     *Store
	p                     Principal
	fid, rid, worker, job uuid.UUID
	kind                  string
	reader                *fixtureReader
}
type testLease struct{ id, attempt uuid.UUID }

func (f *fixture) id(q string, args ...any) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	if err := f.s.DB.QueryRow(q, args...).Scan(&id); err != nil {
		f.t.Fatal(err)
	}
	return id
}
func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.s.DB.Exec(q, args...); err != nil {
		f.t.Fatal(err)
	}
}
func setup(t *testing.T, kind string) *fixture { return setupSchema(t, kind, true) }
func setupSchema(t *testing.T, kind string, closure bool) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append([]core.Migration{}, admin.All...), project.All...)
	for _, m := range fn.All {
		if closure || m.Name != "functions_007_lease_log_closure" {
			all = append(all, m)
		}
	}
	if err := core.NewRunner(db).Run(context.Background(), all); err != nil {
		t.Fatal(err)
	}
	// Root owns native registration. Apply the exact owned additive SQL once in
	// disposable fixtures until registration lands, never via shared API startup.
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='functions_job_leases' AND column_name='logs_closed_at')`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists && closure {
		raw, err := os.ReadFile("../migrations/007_lease_log_closure.sql")
		if err != nil {
			t.Fatal(err)
		}
		if err = core.NewRunner(db).Run(context.Background(), []core.Migration{{Name: "functions_007_lease_log_closure", SQL: string(raw)}}); err != nil {
			t.Fatal(err)
		}
	}
	f := &fixture{t: t, s: &Store{DB: db.DB}, kind: kind, reader: &fixtureReader{data: map[uuid.UUID][]byte{}}}
	f.s.Reader = f.reader
	f.s.Cursors, _ = cursor.New(bytes.Repeat([]byte{8}, 32))
	f.p.DeveloperID = f.id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('logs@example.invalid','fixture','Logs','logs') RETURNING id`)
	f.p.ProjectID = f.id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Logs','logs') RETURNING id`, f.p.DeveloperID)
	rt := f.id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('logs-fixture','javascript','synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','disabled','node') RETURNING id`)
	f.fid = f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','logs',$2,'draft') RETURNING id`, f.p.ProjectID, rt)
	sourceObject := f.id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','synthetic-source',repeat('c',64),0,'verified') RETURNING id`, f.p.ProjectID)
	source := f.id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.p.ProjectID, f.fid, sourceObject)
	build := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'running',clock_timestamp()+interval '5 minutes') RETURNING id`, f.p.ProjectID, f.fid, source, rt)
	f.rid = build
	if kind != "build" {
		artifact := f.id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','synthetic-artifact',repeat('d',64),0,'verified') RETURNING id`, f.p.ProjectID)
		version := f.id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.p.ProjectID, f.fid, build, rt, artifact)
		config := f.id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('e',64)) RETURNING id`, f.p.ProjectID, f.fid)
		deployment := f.id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) VALUES($1,'development',$2,$3,$4,'preparing') RETURNING id`, f.p.ProjectID, f.fid, version, config)
		f.rid = deployment
		if kind == "execution" {
			f.rid = f.id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','running',clock_timestamp()+interval '30 seconds') RETURNING id`, f.p.ProjectID, f.fid, deployment)
		}
	}
	f.exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, f.p.ProjectID)
	f.worker = f.id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES($1,repeat('f',64),'[]') RETURNING id`, pool(kind))
	f.job = f.newJob()
	return f
}
func (f *fixture) newJob() uuid.UUID {
	q := `INSERT INTO functions_jobs(project_id,environment,function_id,kind,` + resourceColumn(f.kind) + `,state,available_at,deadline_at,created_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp(),clock_timestamp()+interval '5 minutes',clock_timestamp()) RETURNING id`
	return f.id(q, f.p.ProjectID, f.fid, pool(f.kind), f.rid)
}
func (f *fixture) addLease(job uuid.UUID, generation int64) testLease {
	l := testLease{}
	if f.kind == "execution" {
		l.attempt = f.id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state,started_at) VALUES($1,'development',$2,$3::integer,$4,$3::bigint,'running',clock_timestamp()) RETURNING id`, f.p.ProjectID, f.rid, generation, f.worker)
	}
	var execution, attempt any
	if f.kind == "execution" {
		execution = f.rid
		attempt = l.attempt
	}
	l.id = f.id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,$4,$5,$6,$7,$8,repeat('1',64),clock_timestamp()+interval '30 seconds',clock_timestamp(),'running') RETURNING id`, f.p.ProjectID, job, f.worker, generation, pool(f.kind), execution, attempt, uuid.New())
	f.exec(`UPDATE functions_jobs SET state='running',lease_id=$2,worker_id=$3,generation=$4,attempt_count=attempt_count+1 WHERE id=$1`, job, l.id, f.worker, generation)
	if f.kind == "execution" {
		f.exec(`UPDATE functions_executions SET attempt_count=attempt_count+1 WHERE id=$1`, f.rid)
	}
	return l
}
func (f *fixture) chunk(l testLease, seq int64, body string) uuid.UUID {
	f.t.Helper()
	b := []byte(body)
	sum := sha256.Sum256(b)
	sha := hex.EncodeToString(sum[:])
	object := uuid.New()
	tx, err := f.s.DB.BeginTx(context.Background(), nil)
	if err != nil {
		f.t.Fatal(err)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	scope := accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}
	hold, err := ledger.ReserveDirect(context.Background(), tx, scope, int64(len(b)))
	if err != nil {
		f.t.Fatal(err)
	}
	if err = ledger.InsertUncharged(context.Background(), tx, scope, accounting.Object{ID: object, Kind: "log", StorageKey: "synthetic-log/" + object.String(), SHA256: sha, SizeBytes: int64(len(b)), State: "verified"}); err != nil {
		f.t.Fatal(err)
	}
	if err = ledger.ChargeDirect(context.Background(), tx, hold, object); err != nil {
		f.t.Fatal(err)
	}
	col := resourceColumn(f.kind)
	parent := f.rid
	if f.kind == "execution" {
		col = "attempt_id"
		parent = l.attempt
	}
	var id uuid.UUID
	err = tx.QueryRow(`INSERT INTO functions_log_chunks(project_id,environment,`+col+`,object_id,sequence,sha256,lease_id,created_at) VALUES($1,'development',$2,$3,$4,$5,$6,clock_timestamp()) RETURNING id`, f.p.ProjectID, parent, object, seq, sha, l.id).Scan(&id)
	if err != nil {
		f.t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		f.t.Fatal(err)
	}
	f.reader.data[object] = b
	return id
}
func (f *fixture) closeLease(l testLease, incomplete bool) {
	f.exec(`UPDATE functions_job_leases SET state='failed',finished_at=coalesce(finished_at,clock_timestamp()),logs_closed_at=coalesce(logs_closed_at,clock_timestamp()),logs_incomplete=$2 WHERE id=$1`, l.id, incomplete)
}
func (f *fixture) terminal() {
	f.exec(`UPDATE functions_jobs SET state='terminal' WHERE `+resourceColumn(f.kind)+`=$1`, f.rid)
	table := map[string]string{"build": "functions_builds", "execution": "functions_executions", "deployment": "functions_deployments"}[f.kind]
	if f.kind == "execution" {
		// The native terminal observer requires the server's actual terminal time.
		// Repeated fixture closure preserves the already-recorded immutable instant.
		f.exec(`UPDATE functions_executions SET state='failed',terminal_at=coalesce(terminal_at,clock_timestamp()) WHERE id=$1`, f.rid)
		return
	}
	f.exec(`UPDATE `+table+` SET state='failed' WHERE id=$1`, f.rid)
}
func (f *fixture) read(o Options) (Page, error) {
	switch f.kind {
	case "build":
		return f.s.Build(context.Background(), f.p, f.fid, f.rid, o)
	case "execution":
		return f.s.Execution(context.Background(), f.p, f.fid, f.rid, o)
	}
	return f.s.Deployment(context.Background(), f.p, f.fid, f.rid, o)
}

func TestAllLogParentsActualIndexCustodyAndClosure(t *testing.T) {
	for _, kind := range []string{"build", "execution", "deployment"} {
		t.Run(kind, func(t *testing.T) {
			f := setup(t, kind)
			l := f.addLease(f.job, 1)
			f.chunk(l, 0, "synthetic\nexact UTF8 😀")
			f.closeLease(l, true)
			f.terminal()
			p, e := f.read(Options{})
			if e != nil || len(p.Items) != 1 || !p.Complete || !p.Truncated || p.NextCursor != nil || p.Items[0].Message != "synthetic\nexact UTF8 😀" || p.Items[0].Source != "worker" || p.Items[0].Severity != "unspecified" {
				t.Fatal(p, e)
			}
		})
	}
}
func TestEmptyOpenWatchAndLaterRows(t *testing.T) {
	f := setup(t, "build")
	p, e := f.read(Options{})
	if e != nil || p.Complete || p.NextCursor == nil || len(p.Items) != 0 {
		t.Fatal(p, e)
	}
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "new owned fixture")
	next, e := f.read(Options{Cursor: *p.NextCursor})
	if e != nil || len(next.Items) != 1 || next.Complete || next.NextCursor == nil {
		t.Fatal(next, e)
	}
	f.closeLease(l, false)
	f.terminal()
	last, e := f.read(Options{Cursor: *next.NextCursor})
	if e != nil || len(last.Items) != 0 || !last.Complete || last.NextCursor != nil {
		t.Fatal(last, e)
	}
}
func TestRetriesRawSequenceAfterFilterAndRetentionCursor(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	zero := f.chunk(l, 0, "first zero")
	one := f.chunk(l, 1, "first one")
	f.chunk(l, 2, "first two")
	f.closeLease(l, false)
	p, e := f.read(Options{Limit: 1})
	if e != nil || p.NextCursor == nil {
		t.Fatal(p, e)
	}
	f.exec(`DELETE FROM functions_log_chunks WHERE id=$1`, zero)
	p, e = f.read(Options{Limit: 1, Cursor: *p.NextCursor})
	if e != nil || len(p.Items) != 1 || p.Items[0].Sequence != 1 {
		t.Fatal("retention renumbered", p, e)
	}
	after := int64(1)
	filtered, e := f.read(Options{AfterSequence: &after})
	if e != nil || len(filtered.Items) != 1 || filtered.Items[0].Sequence != 2 || filtered.NextCursor == nil {
		t.Fatal(filtered, e)
	}
	retry := f.addLease(f.job, 2)
	f.chunk(retry, 0, "retry zero")
	f.closeLease(retry, false)
	f.terminal()
	if _, e = f.read(Options{AfterSequence: &after}); !errors.Is(e, ErrInvalid) {
		t.Fatal("ambiguous bare sequence", e)
	}
	next, e := f.read(Options{Cursor: *filtered.NextCursor, AfterSequence: &after})
	if e != nil || len(next.Items) != 1 || next.Items[0].Sequence != 0 || !next.Complete {
		t.Fatal("retry zero dropped", next, e)
	}
	if _, e = f.read(Options{Cursor: *filtered.NextCursor}); !errors.Is(e, ErrInvalid) {
		t.Fatal("cursor filter changed", e)
	}
	_ = one
}
func TestUnknownTerminalClosureAndUnavailableCustodyFailClosed(t *testing.T) {
	f := setup(t, "deployment")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "owned")
	f.exec(`UPDATE functions_job_leases SET state='failed',finished_at=clock_timestamp() WHERE id=$1`, l.id)
	f.terminal()
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("historical unknown closure accepted", e)
	}
	f.closeLease(l, false)
	f.s.Reader = (*fixtureReader)(nil)
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing custody false empty", e)
	}
	f.s.Reader = f.reader
	f.reader.fail = true
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	f.reader.fail = false
	f.reader.corrupt = true
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("invalid digest accepted", e)
	}
}
func TestOwnerPurposeCursorAndUnknownChargeDenied(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	chunk := f.chunk(l, 0, "one")
	f.chunk(l, 1, "two")
	p, e := f.read(Options{Limit: 1})
	if e != nil || p.NextCursor == nil {
		t.Fatal(p, e)
	}
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e = f.s.Build(context.Background(), wrong, f.fid, f.rid, Options{}); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	if _, e = f.s.Execution(context.Background(), f.p, f.fid, f.rid, Options{Cursor: *p.NextCursor}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	forged := "A" + (*p.NextCursor)[1:]
	if forged == *p.NextCursor {
		forged = "B" + (*p.NextCursor)[1:]
	}
	if _, e = f.read(Options{Cursor: forged}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE id=(SELECT object_id FROM functions_log_chunks WHERE id=$1)`, chunk)
	if _, e = f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("unknown ledger adopted", e)
	}
}
func TestMigrationClosurePairFiniteAndNoBackfill(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	var unknown bool
	if e := f.s.DB.QueryRow(`SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL FROM functions_job_leases WHERE id=$1`, l.id).Scan(&unknown); e != nil || !unknown {
		t.Fatal("closure default invented", e)
	}
	for _, q := range []string{`UPDATE functions_job_leases SET logs_incomplete=false WHERE id=$1`, `UPDATE functions_job_leases SET logs_closed_at='infinity',logs_incomplete=false WHERE id=$1`} {
		if _, e := f.s.DB.Exec(q, l.id); e == nil {
			t.Fatal("invalid closure accepted")
		}
	}
	f.closeLease(l, false)
}
func TestAmbiguousGraphAndMislinkedLeaseNeverSilentlyDropRows(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "first")
	other := f.newJob()
	f.addLease(other, 1)
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("overlapping jobs accepted", e)
	}
}
func TestPristineTerminalEmptyNeedsNoReader(t *testing.T) {
	f := setup(t, "build")
	f.exec(`DELETE FROM functions_jobs WHERE id=$1`, f.job)
	f.terminal()
	f.s.Reader = nil
	p, e := f.read(Options{})
	if e != nil || !p.Complete || p.Truncated || p.Items == nil || len(p.Items) != 0 {
		t.Fatal(p, e)
	}
	if _, e = f.read(Options{Limit: 101}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	if _, e = (*Store)(nil).Build(context.Background(), f.p, f.fid, f.rid, Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
func TestOutOfOrderIngestionNeverFabricatesEntries(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 1, "one")
	f.chunk(l, 0, "late zero")
	if _, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("late writes accepted", e)
	}
}

func TestMigrationUpgradeDoesNotInventHistoricalClosure(t *testing.T) {
	f := setupSchema(t, "build", false)
	l := f.addLease(f.job, 1)
	f.exec(`UPDATE functions_job_leases SET state='failed',finished_at=clock_timestamp() WHERE id=$1`, l.id)
	raw, err := os.ReadFile("../migrations/007_lease_log_closure.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.s.DB.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec(string(raw)); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var unknown bool
	if err = f.s.DB.QueryRow(`SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL FROM functions_job_leases WHERE id=$1`, l.id).Scan(&unknown); err != nil || !unknown {
		t.Fatal("old terminal row backfilled", err)
	}
}

func TestFixedPageSnapshotAdvancesToNewClosedRowsBeforeComplete(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "zero")
	f.chunk(l, 1, "one")
	first, err := f.read(Options{Limit: 1})
	if err != nil || first.NextCursor == nil {
		t.Fatal(first, err)
	}
	f.chunk(l, 2, "two after snapshot")
	f.closeLease(l, false)
	f.terminal()
	second, err := f.read(Options{Cursor: *first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.Items[0].Sequence != 1 || second.Complete || second.NextCursor == nil {
		t.Fatal("snapshot lost future data", second, err)
	}
	third, err := f.read(Options{Cursor: *second.NextCursor})
	if err != nil || len(third.Items) != 1 || third.Items[0].Sequence != 2 || !third.Complete || third.NextCursor != nil {
		t.Fatal(third, err)
	}
}
func TestOrderedNewJobCanRestartLeaseAndChunkSequence(t *testing.T) {
	f := setup(t, "build")
	first := f.addLease(f.job, 1)
	f.chunk(first, 0, "old job")
	f.closeLease(first, false)
	f.exec(`UPDATE functions_jobs SET state='terminal' WHERE id=$1`, f.job)
	nextJob := f.newJob()
	next := f.addLease(nextJob, 1)
	f.chunk(next, 0, "new job")
	f.closeLease(next, false)
	f.terminal()
	page, err := f.read(Options{})
	if err != nil || len(page.Items) != 2 || page.Items[0].Message != "old job" || page.Items[1].Message != "new job" || page.Items[0].Sequence != 0 || page.Items[1].Sequence != 0 {
		t.Fatal(page, err)
	}
}
func TestMislinkedPhysicalLeaseIsUnavailableRatherThanEmpty(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	chunk := f.chunk(l, 0, "visible owned log")
	old := f.rid
	f.rid = f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'running',clock_timestamp()+interval '5 minutes' FROM functions_builds WHERE id=$1 RETURNING id`, old)
	otherJob := f.newJob()
	other := f.addLease(otherJob, 1)
	f.rid = old
	f.exec(`UPDATE functions_log_chunks SET lease_id=$2 WHERE id=$1`, chunk, other.id)
	if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("mislinked index silently dropped", err)
	}
}
func TestInvalidUTF8AndMissingReaderBehindFilterDeny(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, string([]byte{255}))
	if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("invalid utf8 exposed", err)
	}
	f.s.Reader = nil
	after := int64(99)
	if _, err := f.read(Options{AfterSequence: &after}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing reader hidden by filter", err)
	}
}

func TestLogChunkAndPhysicalStreamByteLimits(t *testing.T) {
	t.Run("chunk", func(t *testing.T) {
		f := setup(t, "build")
		l := f.addLease(f.job, 1)
		f.chunk(l, 0, strings.Repeat("x", maxChunk+1))
		if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) || f.reader.calls != 0 {
			t.Fatal("oversized chunk reached reader", err)
		}
	})
	t.Run("stream", func(t *testing.T) {
		f := setup(t, "build")
		l := f.addLease(f.job, 1)
		for i := 0; i < 16; i++ {
			f.chunk(l, int64(i), string(rune('a'+i))+strings.Repeat("x", maxChunk-1))
		}
		f.chunk(l, 16, "over stream")
		if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) || f.reader.calls != 0 {
			t.Fatal("oversized physical stream reached reader", err)
		}
	})
}

func TestMissingQuotaOnEmptyHistoryFailsClosedWithoutInitialization(t *testing.T) {
	f := setup(t, "build")
	f.terminal()
	f.exec(`DELETE FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID)
	if _, err := f.s.Build(context.Background(), f.p, f.fid, uuid.New(), Options{}); !errors.Is(err, ErrNotFound) {
		t.Fatal("absent resource disguised as quota failure", err)
	}
	if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing quota fabricated empty success", err)
	}
	var count int
	if err := f.s.DB.QueryRow(`SELECT count(*) FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&count); err != nil || count != 0 {
		t.Fatal("read initialized quota", count, err)
	}
}

func TestDeclaredParentMismatchForEveryPhysicalStreamIsUnavailable(t *testing.T) {
	for _, kind := range []string{"build", "execution", "deployment"} {
		t.Run(kind, func(t *testing.T) {
			f := setup(t, kind)
			l := f.addLease(f.job, 1)
			f.chunk(l, 0, "owned physical provenance")
			f.closeLease(l, false)
			f.terminal()
			var other uuid.UUID
			column := resourceColumn(kind)
			switch kind {
			case "build":
				other = f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'succeeded',deadline_at FROM functions_builds WHERE id=$1 RETURNING id`, f.rid)
			case "deployment":
				other = f.id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) SELECT project_id,environment,function_id,version_id,configuration_id,'failed' FROM functions_deployments WHERE id=$1 RETURNING id`, f.rid)
			case "execution":
				otherExec := f.id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,terminal_at) SELECT project_id,environment,function_id,deployment_id,'owner','failed',deadline_at,clock_timestamp() FROM functions_executions WHERE id=$1 RETURNING id`, f.rid)
				other = f.id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'failed') RETURNING id`, f.p.ProjectID, otherExec, f.worker)
				column = "attempt_id"
			}
			f.exec(`UPDATE functions_log_chunks SET `+column+`=$2 WHERE lease_id=$1`, l.id, other)
			if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
				t.Fatal("physical index hidden by declared parent", err)
			}
		})
	}
}

func TestConsumedJobMarkersWithoutPhysicalHistoryAreUnavailable(t *testing.T) {
	for _, mutation := range []string{"generation=1", "attempt_count=1", "worker_id=(SELECT id FROM functions_workers LIMIT 1)", "lease_expires_at=clock_timestamp()", "state='running'"} {
		t.Run(mutation, func(t *testing.T) {
			f := setup(t, "build")
			f.terminal()
			f.exec(`UPDATE functions_jobs SET `+mutation+` WHERE id=$1`, f.job)
			if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
				t.Fatal("consumption marker invented pristine stream", err)
			}
		})
	}
}
func TestTerminalFencingCanAdvanceGenerationWithoutNewPhysicalAttempt(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "historical before fence")
	f.closeLease(l, false)
	f.terminal()
	f.exec(`UPDATE functions_jobs SET generation=generation+5 WHERE id=$1`, f.job)
	page, err := f.read(Options{})
	if err != nil || len(page.Items) != 1 || !page.Complete {
		t.Fatal("terminal fence mistaken for missing attempt", page, err)
	}
}
func TestPristineCanceledJobWithNoPhysicalHistoryIsActuallyEmpty(t *testing.T) {
	f := setup(t, "build")
	f.terminal()
	f.s.Reader = nil
	page, err := f.read(Options{})
	if err != nil || len(page.Items) != 0 || !page.Complete {
		t.Fatal("pristine cancellation denied", page, err)
	}
}
func TestConsumedAttemptCountsRequireAllPhysicalHistory(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.closeLease(l, false)
	f.terminal()
	f.exec(`UPDATE functions_jobs SET attempt_count=2 WHERE id=$1`, f.job)
	if _, err := f.read(Options{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("partial job history called complete", err)
	}
	g := setup(t, "execution")
	g.exec(`DELETE FROM functions_jobs WHERE id=$1`, g.job)
	g.terminal()
	g.exec(`UPDATE functions_executions SET attempt_count=1 WHERE id=$1`, g.rid)
	if _, err := g.read(Options{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("consumed execution with nojob called pristine", err)
	}
}
