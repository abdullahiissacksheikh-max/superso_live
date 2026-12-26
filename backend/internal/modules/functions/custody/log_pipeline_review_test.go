package custody

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Only native software integration is exercised: real SQL claim/fencing,
// reservation accounting, encrypted gateway and index/reader. Host, source,
// runtime, redactor, physical quota, metering and teardown are SIMULATED trust
// qualifiers. No source/dependency/handler/compiler/worker/VM is executed.
type pipelineQualifications struct{}

func (pipelineQualifications) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (pipelineQualifications) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return nil
}

type pipelineAssignments struct{}

func (pipelineAssignments) Resolve(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}, ManifestSHA256: strings.Repeat("a", 64)}, nil
}

type pipelineRedactor struct{}

func (pipelineRedactor) Validate(context.Context, *sql.Tx, workerlogs.Scope, []byte) error {
	return nil
}

type pipelineMetering struct{}

func (pipelineMetering) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, nil
}

type pipelineTeardown struct{}

func (pipelineTeardown) Stop(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) error {
	return nil
}

type pipelineFixture struct {
	f      fixture
	engine *workerengine.Store
	writer *workerlogs.Store
	reader *Logs
	peer   workerengine.Peer
	lease  *workerengine.Lease
	build  uuid.UUID
}

func setupPipeline(t *testing.T) pipelineFixture {
	t.Helper()
	f := setup(t)
	db := f.s.DB
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	var runtime uuid.UUID
	var image, adapter string
	if e := db.QueryRow(`SELECT r.id,r.image_digest,r.adapter_digest FROM functions_functions f JOIN functions_runtimes r ON r.id=f.runtime_id WHERE f.id=$1`, f.scope.FunctionID).Scan(&runtime, &image, &adapter); e != nil {
		t.Fatal(e)
	}
	manifest, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: "custody-fixture", Protocol: fnruntime.Protocol, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json"})
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','pipeline-synthetic-source',repeat('4',64),2,'verified') RETURNING id`, f.scope.Principal.ProjectID)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,$4,'validated') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, object, manifest)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, source, runtime)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$3 RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, build)
	profile, e := buildplane.ProfileSHA256("javascript")
	if e != nil {
		t.Fatal(e)
	}
	budget, _ := json.Marshal(map[string]any{"schema": "superso.functions.build-reservation/2", "artifact_storage_bytes": 100 << 20, "log_storage_bytes": 1 << 20, "storage_bytes": 101 << 20, "build_slots": 1, "admission_policy_sha256": strings.Repeat("a", 64), "build_profile_sha256": profile, "runtime_image_sha256": image, "adapter_sha256": adapter, "source_sha256": strings.Repeat("4", 64), "source_manifest_sha256": digest(manifest)})
	if _, e = db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT project_id,environment,id,'build',$2,deadline_at FROM functions_builds WHERE id=$1`, build, budget); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=$2 WHERE project_id=$1`, f.scope.Principal.ProjectID, int64(101<<20)); e != nil {
		t.Fatal(e)
	}
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	key := make([]byte, 32)
	if _, e = rand.Read(key); e != nil {
		t.Fatal(e)
	}
	cipher, e := workerengine.NewAESReplayCipher("pipeline-replay", map[string][]byte{"pipeline-replay": key})
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	// Canonical TEST-ONLY migration of this pristine fixture to the new signed
	// offline admission profile. This does not upgrade real historical holds.
	testutil.InstallOfflineBuild(t, db, build)
	engine := &workerengine.Store{DB: db, Cipher: cipher, BuildPolicyKeys: testutil.TestOfflineBuildKeys(), BuildAdmissionPolicyHash: testutil.TestOfflineAdmissionSHA256(), Qualifications: pipelineQualifications{}, Assignments: pipelineAssignments{}, PoolSlots: map[string]int{"build": 2}, Metering: pipelineMetering{}, Teardown: pipelineTeardown{}}
	peer := workerengine.Peer{ID: worker, Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}
	lease, e := engine.Claim(context.Background(), peer, workerengine.ClaimRequest{Pool: "build", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if e != nil || lease == nil {
		t.Fatalf("actual claim failed: %v", e)
	}
	reader := &Logs{DB: db, Objects: f.s.Objects}
	return pipelineFixture{f, engine, &workerlogs.Store{DB: db, Engine: engine, Publisher: reader, Redactor: pipelineRedactor{}}, reader, peer, lease, build}
}
func pipelineChunk(f pipelineFixture, content string, sequence int64) workerlogs.Append {
	return workerlogs.Append{LeaseToken: f.lease.LeaseToken, LeaseID: f.lease.LeaseID, Generation: f.lease.Generation, Sequence: sequence, SHA256: digest([]byte(content)), Content: content}
}
func (f pipelineFixture) checkLedger(t *testing.T, used int64, chunks int) {
	t.Helper()
	var actual, reserved, consumed int64
	var n int
	if e := f.f.s.DB.QueryRow(`SELECT q.storage_bytes,q.reserved_storage_bytes,r.charged_storage_bytes,(SELECT count(*) FROM functions_log_chunks c WHERE c.build_id=$2) FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id WHERE q.project_id=$1 AND r.build_id=$2`, f.f.scope.Principal.ProjectID, f.build).Scan(&actual, &reserved, &consumed, &n); e != nil {
		t.Fatal(e)
	}
	if actual != used || reserved != (101<<20)-used || consumed != used || n != chunks {
		t.Fatal("native accounting/index mismatch", actual, reserved, consumed, n)
	}
}

func TestPipelineActualCipherAppendReplayReadAndTerminalClosure(t *testing.T) {
	f := setupPipeline(t)
	f.f.policy.committedOnly.Store(f.f.s.DB)
	ctx := context.Background()
	a := pipelineChunk(f, "trusted pipeline cipher log", 0)
	for i := 0; i < 2; i++ {
		if ack, e := f.writer.Append(ctx, f.peer, f.lease.JobID, a); e != nil || !ack.Accepted {
			t.Fatalf("actual append/replay %d: %v", i, e)
		}
	}
	f.checkLedger(t, int64(len(a.Content)), 1)
	conflict := pipelineChunk(f, "changed", 0)
	if _, e := f.writer.Append(ctx, f.peer, f.lease.JobID, conflict); !errors.Is(e, workerlogs.ErrConflict) {
		t.Fatal("conflicting replay", e)
	}
	var objID uuid.UUID
	if e := f.f.s.DB.QueryRow(`SELECT object_id FROM functions_log_chunks WHERE lease_id=$1`, f.lease.LeaseID).Scan(&objID); e != nil {
		t.Fatal(e)
	}
	tx, e := f.f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	charge, e := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: f.f.scope.Principal.ProjectID, Environment: "development"}, objID)
	if e != nil {
		t.Fatal(e)
	}
	readScope := logs.Scope{Principal: logs.Principal{ProjectID: f.f.scope.Principal.ProjectID, DeveloperID: f.f.scope.Principal.OwnerID}, Environment: "development", Kind: "build", FunctionID: f.f.scope.FunctionID, ResourceID: f.build, JobID: f.lease.JobID, LeaseID: f.lease.LeaseID, WorkerID: f.peer.ID, Generation: f.lease.Generation}
	raw, e := f.reader.Read(ctx, tx, readScope, charge.Object)
	if e != nil || string(raw) != a.Content {
		t.Fatal("native cipher read", e)
	}
	clear(raw)
	tx.Rollback()
	finish := workerengine.Finish{Proof: workerengine.Proof{LeaseID: f.lease.LeaseID, LeaseToken: f.lease.LeaseToken, Generation: f.lease.Generation}, Kind: "build", Outcome: "failed", ErrorCode: "USER_ERROR", DurationMS: 100, CPUMS: 50, PeakMemoryBytes: 1 << 20, LogsIncomplete: false}
	if ack, e := f.engine.Complete(ctx, f.peer, f.lease.JobID, finish); e != nil || !ack.Accepted {
		t.Fatal("fenced simulated physical completion", e)
	}
	var closed, incomplete, settled bool
	var used, reserved int64
	if e = f.f.s.DB.QueryRow(`SELECT l.logs_closed_at IS NOT NULL,l.logs_incomplete,r.settled_at IS NOT NULL,q.storage_bytes,q.reserved_storage_bytes FROM functions_job_leases l JOIN functions_reservations r ON r.build_id=$2 JOIN functions_quotas q ON q.project_id=r.project_id WHERE l.id=$1`, f.lease.LeaseID, f.build).Scan(&closed, &incomplete, &settled, &used, &reserved); e != nil {
		t.Fatal(e)
	}
	if !closed || !incomplete || !settled || used != int64(len(a.Content)) || reserved != 0 {
		t.Fatal("closure or terminal settlement mismatch", closed, incomplete, settled, used, reserved)
	}
	if _, e = f.writer.Append(ctx, f.peer, f.lease.JobID, pipelineChunk(f, "late", 1)); e == nil {
		t.Fatal("terminal lease accepted append")
	}
	tx, e = f.f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	raw, e = f.reader.Read(ctx, tx, readScope, charge.Object)
	if e != nil || string(raw) != a.Content {
		t.Fatal("closed historical cipher read", e)
	}
	clear(raw)
}

func TestPipelineCurrentCipherRevocationRollsBackReplayAndNewAppend(t *testing.T) {
	f := setupPipeline(t)
	ctx := context.Background()
	a := pipelineChunk(f, "trusted revocable cipher log", 0)
	if _, e := f.writer.Append(ctx, f.peer, f.lease.JobID, a); e != nil {
		t.Fatal(e)
	}
	f.f.keys.revoked.Store(true)
	if _, e := f.writer.Append(ctx, f.peer, f.lease.JobID, a); e == nil {
		t.Fatal("revoked cipher replay acknowledged")
	}
	if _, e := f.writer.Append(ctx, f.peer, f.lease.JobID, pipelineChunk(f, "new denied bytes", 1)); e == nil {
		t.Fatal("revoked cipher new append acknowledged")
	}
	f.checkLedger(t, int64(len(a.Content)), 1)
}

type invalidLogReceiptGateway struct{ buildplane.Gateway }

func (g invalidLogReceiptGateway) Put(ctx context.Context, spec buildplane.ObjectSpec, data io.Reader) (buildplane.Signed, error) {
	r, err := g.Gateway.Put(ctx, spec, data)
	r.Signature = nil
	return r, err
}

func TestPipelineNewLogRequiresValidPutReceipt(t *testing.T) {
	f := setupPipeline(t)
	f.f.policy.committedOnly.Store(f.f.s.DB)
	obj := *f.reader.Objects
	obj.Gateway = invalidLogReceiptGateway{obj.Gateway}
	f.reader.Objects = &obj
	if _, err := f.writer.Append(context.Background(), f.peer, f.lease.JobID, pipelineChunk(f, "invalid receipt", 0)); err == nil {
		t.Fatal("accepted log without a valid signed put receipt")
	}
	f.checkLedger(t, 0, 0)
}

func TestPipelineExistingUnchargedLogIsNotFresh(t *testing.T) {
	f := setupPipeline(t)
	f.f.policy.committedOnly.Store(f.f.s.DB)
	ctx := context.Background()
	a := pipelineChunk(f, "existing uncharged log", 0)
	sc := accounting.Scope{ProjectID: f.lease.ProjectID, Environment: f.lease.Environment}
	tx, err := f.f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id := uuid.New()
	obj := accounting.Object{ID: id, Kind: "log", State: "verified", SHA256: a.SHA256, SizeBytes: int64(len(a.Content)), StorageKey: strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "log", a.SHA256, id.String()}, "/")}
	if err = (accounting.Ledger{}).InsertUncharged(ctx, tx, sc, obj); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err = f.writer.Append(ctx, f.peer, f.lease.JobID, a); err == nil {
		t.Fatal("accepted pre-existing uncharged log")
	}
	f.checkLedger(t, 0, 0)
}
