package control

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"os"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"testing"
	"time"
)

// Reviewer trusted metadata only: no guest, artifact or host is qualified.
type reviewEnable struct {
	calls                int
	deny                 bool
	revoke               bool
	function, deployment uuid.UUID
}

func (v *reviewEnable) ValidateEnable(ctx context.Context, _ *sql.Tx, _ Principal, f, d uuid.UUID) (bool, error) {
	v.calls++
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 10*time.Second || f != v.function || d != v.deployment || v.deny {
		return false, errors.New("synthetic enable qualification denied")
	}
	return v.revoke, nil
}
func TestReviewDisableCancelsOnlyLiveTargetAndFencesOnce(t *testing.T) {
	db, _ := testutil.NewWithLedger(t, os.Getenv("FUNCTIONS_TEST_CLUSTER_LEDGER_DIR"))
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('review-update@example.invalid','fixture','Review','review-update') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Review','review-update') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v1','javascript','synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified','node') RETURNING id`)
	store := &Store{DB: db.DB}
	principal := Principal{pid, owner}
	var target, dep uuid.UUID
	for i, name := range []string{"review-target", "review-other"} {
		f, e := store.CreateDraft(ctx, principal, uuid.New(), Create{Name: name, RuntimeID: "node-v1"})
		if e != nil {
			t.Fatal(e)
		}
		object := func(kind string) uuid.UUID {
			v := uuid.NewString()
			return id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development',$2,$3,$4,1,'verified') RETURNING id`, pid, kind, v, requestHash([]byte(v)))
		}
		source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,$4,'validated') RETURNING id`, pid, f.ID, object("source"), sourceManifestFixture)
		build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '1 hour') RETURNING id`, pid, f.ID, source, runtime)
		version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, pid, f.ID, build, runtime, object("artifact"))
		config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',$3) RETURNING id`, pid, f.ID, requestHash([]byte(name)))
		deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',0) RETURNING id`, pid, f.ID, version, config)
		if _, e = db.Exec(`UPDATE functions_functions SET active_deployment_id=$2,enabled=true,state='enabled' WHERE id=$1`, f.ID, deployment); e != nil {
			t.Fatal(e)
		}
		states := []string{"running"}
		if i == 0 {
			target = f.ID
			dep = deployment
			states = []string{"queued", "running", "succeeded"}
		}
		for _, state := range states {
			// Synthetic terminal metadata needs its actual terminal instant; the
			// analytics observer must never infer completion from a future deadline.
			id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,terminal_at) VALUES($1,'development',$2,$3,'owner',$4,clock_timestamp()+interval '1 hour',CASE WHEN $4 IN ('succeeded','failed','timed_out','canceled','dead_letter') THEN clock_timestamp() ELSE NULL END) RETURNING id`, pid, f.ID, deployment, state)
		}
	}
	// An active metadata row never bypasses a missing real readiness hook.
	if _, e := store.Update(ctx, principal, target, uuid.New(), Update{ExpectedGeneration: 0, Enabled: pointer(true)}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("nil enable validator accepted metadata", e)
	}
	key := uuid.New()
	req := Update{ExpectedGeneration: 0, Enabled: pointer(false)}
	for i := 0; i < 2; i++ {
		f, e := store.Update(ctx, principal, target, key, req)
		if e != nil || f.Generation != 1 || f.Enabled {
			t.Fatal("disable/replay", f.Generation, e)
		}
	}
	var epoch int
	if e := db.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, target).Scan(&epoch); e != nil || epoch != 1 {
		t.Fatal("disable replay changed fencing", epoch, e)
	}
	var canceled, unrelated, terminal int
	if e := db.QueryRow(`SELECT count(*) FILTER(WHERE function_id=$1 AND state IN ('queued','running') AND cancel_requested_at IS NOT NULL),count(*) FILTER(WHERE function_id!=$1 AND cancel_requested_at IS NOT NULL),count(*) FILTER(WHERE state='succeeded' AND cancel_requested_at IS NOT NULL) FROM functions_executions`, target).Scan(&canceled, &unrelated, &terminal); e != nil || canceled != 2 || unrelated != 0 || terminal != 0 {
		t.Fatal("disable escaped live target scope", canceled, unrelated, terminal, e)
	}
	validator := &reviewEnable{deny: true, function: target, deployment: dep}
	store.EnableValidator = validator
	if _, e := store.Update(ctx, principal, target, uuid.New(), Update{ExpectedGeneration: 1, Enabled: pointer(true), Description: pointer("must roll back")}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("failed enable accepted", e)
	}
	f, e := store.Get(ctx, principal, target)
	if e != nil || f.Generation != 1 || f.Enabled || f.Description == "must roll back" {
		t.Fatal("failed qualification leaked mutation", e)
	}
	validator.deny = false
	f, e = store.Update(ctx, principal, target, uuid.New(), Update{ExpectedGeneration: 1, Enabled: pointer(true)})
	if e != nil || !f.Enabled || f.Generation != 2 || validator.calls != 2 {
		t.Fatal("synthetic validator dispatch", validator.calls, e)
	}
	// A successful qualifier may require revoking prior execution authority.
	// The outer transaction must apply that decision once, including on replay.
	live := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 hour') RETURNING id`, pid, target, dep)
	validator.revoke = true
	revokeKey := uuid.New()
	revokeReq := Update{ExpectedGeneration: 2, Enabled: pointer(true)}
	for i := 0; i < 2; i++ {
		f, e = store.Update(ctx, principal, target, revokeKey, revokeReq)
		if e != nil || !f.Enabled || f.Generation != 3 || validator.calls != 3 {
			t.Fatal("revoking enable/replay", validator.calls, f.Generation, e)
		}
	}
	var flagged bool
	if e = db.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, target).Scan(&epoch); e != nil || epoch != 2 {
		t.Fatal("enable revocation decision not fenced exactly once", epoch, e)
	}
	if e = db.QueryRow(`SELECT cancel_requested_at IS NOT NULL FROM functions_executions WHERE id=$1`, live).Scan(&flagged); e != nil || !flagged {
		t.Fatal("enable revocation did not cancel prior live authority", flagged, e)
	}
	if e = db.QueryRow(`SELECT count(*) FILTER(WHERE function_id!=$1 AND cancel_requested_at IS NOT NULL),count(*) FILTER(WHERE state='succeeded' AND cancel_requested_at IS NOT NULL) FROM functions_executions`, target).Scan(&unrelated, &terminal); e != nil || unrelated != 0 || terminal != 0 {
		t.Fatal("enable revocation escaped live target scope", unrelated, terminal, e)
	}
}
