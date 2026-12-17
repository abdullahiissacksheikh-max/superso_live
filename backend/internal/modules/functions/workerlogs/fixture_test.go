package workerlogs_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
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
	db                                               *database.DB
	store                                            workerengine.Store
	peer                                             workerengine.Peer
	owner, project, function, source, runtime, build uuid.UUID
}

func setup(t *testing.T) fixture {
	t.Helper()
	db, _ := testutil.New(t)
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
	testutil.InstallOfflineBuild(t, db.DB, build)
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
	return fixture{db: db, store: workerengine.Store{DB: db.DB, BuildPolicyKeys: testutil.TestOfflineBuildKeys(), BuildAdmissionPolicyHash: testutil.TestOfflineAdmissionSHA256(), Cipher: cipher, Qualifications: fixtureQualifications{}, Assignments: fixtureAssignments{}, PoolSlots: map[string]int{"build": 2}}, peer: workerengine.Peer{ID: peerID, Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}, owner: owner, project: project, function: function, source: source, runtime: runtime, build: build}
}
func request() workerengine.ClaimRequest {
	return workerengine.ClaimRequest{Pool: "build", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"worker-fixture"}}
}
func proof(l *workerengine.Lease) workerengine.Proof {
	return workerengine.Proof{LeaseToken: l.LeaseToken, LeaseID: l.LeaseID, Generation: l.Generation}
}
