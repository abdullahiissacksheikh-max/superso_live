package workerengine_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
)

// Trusted static simulation hooks qualify fixture metadata only. No VMM, source,
// dependency script, handler, real host receipt or provider runs in these tests.
type fixtureQualifications struct{}

func (fixtureQualifications) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (fixtureQualifications) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return nil
}

type fixtureAssignments struct{}

func (fixtureAssignments) Resolve(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}, ManifestSHA256: strings.Repeat("a", 64)}, nil
}

type fixture struct {
	socket                                           string
	db                                               *database.DB
	store                                            workerengine.Store
	peer                                             workerengine.Peer
	owner, project, function, source, runtime, build uuid.UUID
}

func setup(t *testing.T) fixture {
	t.Helper()
	db, socket := testutil.New(t)
	ctx := context.Background()
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(ctx, all); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('workerengine','workerengine@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('worker-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','fixture-source',repeat('2',64),2,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, project, function, source, runtime)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,$3,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$3 RETURNING id`, project, function, build)
	if _, e := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,reserved_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,104857600,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT $1,'development',id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM functions_builds WHERE id=$2`, project, build); e != nil {
		t.Fatal(e)
	}
	pinBuildReservationFixture(t, db, build, "superso.functions.build-reservation/3")
	peerID := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	key := make([]byte, 32)
	if _, e := rand.Read(key); e != nil {
		t.Fatal(e)
	}
	cipher, e := workerengine.NewAESReplayCipher("fixture-worker-key", map[string][]byte{"fixture-worker-key": key})
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	return fixture{socket: socket, db: db, store: workerengine.Store{BuildPolicyKeys: testutil.TestOfflineBuildKeys(), BuildAdmissionPolicyHash: testutil.TestOfflineAdmissionSHA256(), DB: db.DB, Cipher: cipher, Qualifications: fixtureQualifications{}, Assignments: fixtureAssignments{}, PoolSlots: map[string]int{"build": 2}}, peer: workerengine.Peer{ID: peerID, Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}, owner: owner, project: project, function: function, source: source, runtime: runtime, build: build}
}
func request() workerengine.ClaimRequest {
	return workerengine.ClaimRequest{Pool: "build", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"worker-fixture"}}
}
func proof(l *workerengine.Lease) workerengine.Proof {
	return workerengine.Proof{LeaseToken: l.LeaseToken, LeaseID: l.LeaseID, Generation: l.Generation}
}

func TestConcurrentClaimReplayAndSealedOriginalAuthority(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	req := request()
	var wg sync.WaitGroup
	leases := make(chan *workerengine.Lease, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, e := f.store.Claim(ctx, f.peer, req)
			if e != nil {
				t.Errorf("claim: %v", e)
				return
			}
			leases <- l
		}()
	}
	wg.Wait()
	close(leases)
	var first *workerengine.Lease
	for l := range leases {
		if l == nil {
			t.Fatal("duplicate request lost its live assignment")
		}
		if first == nil {
			first = l
		}
		if l.LeaseID != first.LeaseID || l.LeaseToken != first.LeaseToken {
			t.Fatal("claim replay assigned another physical job")
		}
	}
	var count int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_job_leases`).Scan(&count); e != nil || count != 1 {
		t.Fatalf("physical lease count=%d err=%v", count, e)
	}
	var sealed []byte
	if e := f.db.QueryRow(`SELECT claim_reply_sealed FROM functions_job_leases WHERE id=$1`, first.LeaseID).Scan(&sealed); e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(sealed, []byte(first.LeaseToken)) {
		t.Fatal("claim response stored in plaintext")
	}
	if strings.Contains(fmt.Sprint(*first), first.LeaseToken) || strings.Contains(fmt.Sprint(proof(first)), first.LeaseToken) {
		t.Fatal("diagnostic String exposed lease token")
	}
	assignment, e := f.store.Assignment(ctx, f.peer, first.JobID, proof(first))
	if e != nil || assignment.Kind != "build" || assignment.Context.ProjectID != f.project {
		t.Fatalf("assignment: %v", e)
	}
	status, e := f.store.Heartbeat(ctx, f.peer, first.JobID, workerengine.HeartbeatRequest{Proof: proof(first), Phase: "running"})
	if e != nil || status.PolicyEpoch != 0 {
		t.Fatalf("heartbeat original epoch: %v", e)
	}
	// The public claim replay window can close while its immutable encrypted
	// control context remains usable for a live renewed lease.
	if _, e = f.db.Exec(`UPDATE functions_job_leases SET claim_reply_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, first.LeaseID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Claim(ctx, f.peer, req); !errors.Is(e, workerengine.ErrStale) {
		t.Fatalf("expired claim replay issued work: %v", e)
	}
	if _, e = f.store.Heartbeat(ctx, f.peer, first.JobID, workerengine.HeartbeatRequest{Proof: proof(first), Phase: "running"}); e != nil {
		t.Fatalf("live sealed context incorrectly discarded with replay expiry: %v", e)
	}
	if _, e = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Heartbeat(ctx, f.peer, first.JobID, workerengine.HeartbeatRequest{Proof: proof(first), Phase: "running"}); !errors.Is(e, workerengine.ErrStale) {
		t.Fatalf("old proof adopted current policy epoch: %v", e)
	}
}
func TestClaimMissingGatesCapacityAndExpiredLeaseRemainFailClosed(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	missing := f.store
	missing.Cipher = nil
	if _, e := missing.Claim(ctx, f.peer, request()); !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatalf("missing encrypted replay custody: %v", e)
	}
	missing = f.store
	missing.Qualifications = nil
	if _, e := missing.Claim(ctx, f.peer, request()); !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatalf("missing qualification: %v", e)
	}
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatalf("claim %v", e)
	}
	artifact := uuid.New()
	if _, e = f.store.Complete(ctx, f.peer, l.JobID, workerengine.Finish{Proof: proof(l), Kind: "build", Outcome: "succeeded", ArtifactID: &artifact}); !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatalf("missing success verifier accepted artifact: %v", e)
	}
	bad := proof(l)
	bad.LeaseToken = strings.Repeat("x", 43)
	if _, e = f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: bad, Phase: "running"}); !errors.Is(e, workerengine.ErrStale) {
		t.Fatalf("forged token: %v", e)
	}
	if _, e = f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, l.LeaseID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: proof(l), Phase: "running"}); !errors.Is(e, workerengine.ErrStale) {
		t.Fatalf("expired effect authority: %v", e)
	}
	// Expiry alone is not proof of guest teardown; its live-state slot stays held.
	if _, e = f.db.Exec(`WITH b AS (INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id,deadline_at) INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,b.id,'queued',clock_timestamp(),b.deadline_at FROM b`, f.project, f.function, f.source, f.runtime); e != nil {
		t.Fatal(e)
	}
	var queued int
	if e = f.db.QueryRow(`SELECT count(*) FROM functions_jobs WHERE state='queued'`).Scan(&queued); e != nil || queued != 1 {
		t.Fatalf("missing eligible competing job: count=%d err=%v", queued, e)
	}
	next, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || next != nil {
		t.Fatalf("expired physical slot was reused before teardown: %v", e)
	}
}
