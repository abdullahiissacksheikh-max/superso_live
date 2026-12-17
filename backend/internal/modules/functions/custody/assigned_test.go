package custody

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

func assignedSourceFixture(t *testing.T) (fixture, *workerengine.Store, workerengine.Peer, *workerengine.Lease, *Assigned, []byte) {
	t.Helper()
	f := setup(t)
	db := f.s.DB
	ctx := context.Background()
	body := []byte("trusted source transfer fixture")
	var rid uuid.UUID
	if e := db.QueryRow(`SELECT runtime_id FROM functions_functions WHERE id=$1`, f.scope.FunctionID).Scan(&rid); e != nil {
		t.Fatal(e)
	}
	id := uuid.New()
	sc := accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: "development"}
	o := accounting.Object{ID: id, Kind: "source", SHA256: digest(body), StorageKey: strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "source", digest(body), id.String()}, "/"), State: "verified", SizeBytes: int64(len(body))}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	hold, e := ledger.ReserveDirect(ctx, tx, sc, o.SizeBytes)
	if e == nil {
		e = ledger.InsertUncharged(ctx, tx, sc, o)
	}
	if e == nil {
		e = f.s.Objects.put(ctx, tx, objectSpec(sc, o), body)
	}
	if e == nil {
		e = ledger.ChargeDirect(ctx, tx, hold, id)
	}
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	row := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	manifest, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: "custody-fixture", Protocol: fnruntime.Protocol, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json"})
	source := row(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,$4,'validated') RETURNING id`, sc.ProjectID, f.scope.FunctionID, id, manifest)
	build := row(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, sc.ProjectID, f.scope.FunctionID, source, rid)
	row(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT project_id,environment,'build',function_id,id,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$1 RETURNING id`, build)
	if _, e = db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT project_id,environment,id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM functions_builds WHERE id=$1`, build); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=104857600 WHERE project_id=$1`, sc.ProjectID); e != nil {
		t.Fatal(e)
	}
	testutil.InstallOfflineBuild(t, db, build)
	worker := row(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	key := make([]byte, 32)
	rand.Read(key)
	cipher, e := workerengine.NewAESReplayCipher("source-replay", map[string][]byte{"source-replay": key})
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	engine := &workerengine.Store{DB: db, Cipher: cipher, BuildPolicyKeys: testutil.TestOfflineBuildKeys(), BuildAdmissionPolicyHash: testutil.TestOfflineAdmissionSHA256(), Qualifications: pipelineQualifications{}, Assignments: pipelineAssignments{}, PoolSlots: map[string]int{"build": 2}}
	peer := workerengine.Peer{ID: worker, Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}
	lease, e := engine.Claim(ctx, peer, workerengine.ClaimRequest{Pool: "build", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if e != nil || lease == nil {
		t.Fatal("source fixture claim", e)
	}
	// Signed fixture qualification proves no image/source validation or sandbox.
	return f, engine, peer, lease, &Assigned{DB: db, Objects: f.s.Objects}, body
}
func TestAssignedSourceUsesActualCipherAndCurrentLease(t *testing.T) {
	f, engine, peer, l, reader, want := assignedSourceFixture(t)
	ctx := context.Background()
	proof := workerengine.Proof{LeaseToken: l.LeaseToken, LeaseID: l.LeaseID, Generation: l.Generation}
	read := func() (out []byte, err error) {
		err = engine.WithObjectAuthority(ctx, peer, l.JobID, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
			var e error
			out, e = reader.ReadAssigned(ctx, tx, j, l, "source")
			return e
		})
		return
	}
	b, e := read()
	if e != nil || string(b) != string(want) {
		t.Fatal("actual cipher source transfer", e)
	}
	clear(b)
	f.keys.revoked.Store(true)
	if b, e = read(); e == nil || len(b) != 0 {
		clear(b)
		t.Fatal("revoked wrapping key returned source")
	}
	f.keys.revoked.Store(false)
	if _, e = f.s.DB.Exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, peer.ID); e != nil {
		t.Fatal(e)
	}
	if b, e = read(); e == nil || len(b) != 0 {
		clear(b)
		t.Fatal("revoked peer returned source")
	}
}
func TestAssignedSourceCannotReadAnotherKindOrClosedLease(t *testing.T) {
	_, engine, peer, l, reader, _ := assignedSourceFixture(t)
	ctx := context.Background()
	proof := workerengine.Proof{LeaseToken: l.LeaseToken, LeaseID: l.LeaseID, Generation: l.Generation}
	e := engine.WithObjectAuthority(ctx, peer, l.JobID, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		raw, e := reader.ReadAssigned(ctx, tx, j, l, "artifact")
		clear(raw)
		if e == nil {
			t.Fatal("build received execution artifact")
		}
		l.LeaseToken = ""
		raw, e = reader.ReadAssigned(ctx, tx, j, l, "source")
		clear(raw)
		if e == nil {
			t.Fatal("missing physical token read source")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
