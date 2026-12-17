package deployments

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"os"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	s                    *Store
	p                    Principal
	fid, version, config uuid.UUID
	key                  ed25519.PrivateKey
	mutate               func(*Profile)
}
type validatorFunc func(context.Context, *sql.Tx, Candidate) (Signed, error)

func (f validatorFunc) Validate(c context.Context, t *sql.Tx, v Candidate) (Signed, error) {
	return f(c, t, v)
}
func (f *fixture) sign(purpose string, v any) Signed {
	b, _ := json.Marshal(v)
	return Signed{"fixture", b, ed25519.Sign(f.key, append([]byte(purpose+"\x00"), b...))}
}
func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	sql006, e := os.ReadFile("../migrations/006_readiness_profile.sql")
	if e != nil {
		t.Fatal(e)
	}
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	all = append(all, core.Migration{Name: "functions_006_readiness_profile", SQL: string(sql006)})
	if e = core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	policy, _ := AdmissionPolicySHA256(2, 4)
	f := &fixture{s: &Store{DB: db.DB, ProfileKeys: map[string]ed25519.PublicKey{"fixture": pub}, AdmissionPolicySHA256: policy}, key: key}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	f.p.DeveloperID = id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('deployment','deployment@example.invalid','fixture','Fixture') RETURNING id`)
	f.p.ProjectID = id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Deployment','deployment') RETURNING id`, f.p.DeveloperID)
	rt := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('deployment-js','javascript','fixture',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','{}','qualified','node') RETURNING id`)
	f.fid = id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','deployment',$2,'draft') RETURNING id`, f.p.ProjectID, rt)
	sourceObj := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','fixture-source',repeat('c',64),1,'verified') RETURNING id`, f.p.ProjectID)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.p.ProjectID, f.fid, sourceObj)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '1 minute') RETURNING id`, f.p.ProjectID, f.fid, source, rt)
	// Explicit synthetic charged metadata, not an actual build or gateway receipt.
	artifact := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes,storage_charge_origin,storage_charge_ref,storage_charged_at) VALUES($1,'development','artifact','fixture-artifact',repeat('d',64),1,'verified','charged',1,'direct',uuid_generate_v4(),clock_timestamp()) RETURNING id`, f.p.ProjectID)
	f.version = testutil.SignedVersion(t, db.DB, f.p.ProjectID, f.fid, build, rt, artifact, 1)
	f.config = id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":7,"tmp_mib":12}','{}',repeat('e',64)) RETURNING id`, f.p.ProjectID, f.fid)
	f.s.Validator = validatorFunc(func(ctx context.Context, tx *sql.Tx, c Candidate) (Signed, error) {
		var clock time.Time
		if e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&clock); e != nil {
			return Signed{}, e
		}
		p := Profile{ProfilePurpose, c, policy, 2, 4, "superso.functions/1", true, "none", false, false, strings.Repeat("f", 64), clock, clock.Add(time.Minute)}
		if f.mutate != nil {
			f.mutate(&p)
		}
		return f.sign(ProfilePurpose, p), nil
	})
	return f
}
func (f *fixture) prepare(t *testing.T) Deployment {
	t.Helper()
	d, e := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config})
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, e := db.Exec(q, args...); e != nil {
		t.Fatal(e)
	}
}
func TestPrepareDurableSignedProfileReplayAndNoActivation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	key := uuid.New()
	req := Create{f.version, f.config}
	d, e := f.s.Prepare(ctx, f.p, f.fid, key, req)
	if e != nil || d.State != "preparing" || d.CancelRequested || d.Generation != nil {
		t.Fatal(d, e)
	}
	var raw []byte
	var sha string
	var deadline time.Time
	var seconds float64
	var job uuid.UUID
	if e = f.s.DB.QueryRow(`SELECT d.readiness_profile,d.readiness_profile_digest,j.deadline_at,extract(epoch FROM j.deadline_at-j.created_at),j.id FROM functions_deployments d JOIN functions_jobs j ON j.deployment_id=d.id WHERE d.id=$1`, d.ID).Scan(&raw, &sha, &deadline, &seconds, &job); e != nil {
		t.Fatal(e)
	}
	p, e := ParseRecordedProfile(raw, sha, f.s.ProfileKeys)
	if e != nil || p.Candidate.JobID != job || p.Candidate.DeploymentID != d.ID || p.Candidate.Resources.TmpMiB != 12 || seconds < 6.9 || seconds > 7.1 {
		t.Fatal(p, seconds, e)
	}
	f.s.Validator = nil
	again, e := f.s.Prepare(ctx, f.p, f.fid, key, req)
	if e != nil || again.ID != d.ID {
		t.Fatal("replay requires no live attestor", again, e)
	}
	_, e = f.s.Prepare(ctx, f.p, f.fid, key, Create{uuid.New(), f.config})
	if !errors.Is(e, ErrConflict) {
		t.Fatal("changed-body", e)
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deployments`).Scan(&n)
	if n != 1 {
		t.Fatal(n)
	}
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_audit WHERE action='M24' AND resource_id=$1`, d.ID).Scan(&n)
	if n != 1 {
		t.Fatal(n)
	}
	var active sql.NullString
	var gen int64
	f.s.DB.QueryRow(`SELECT active_deployment_id,generation FROM functions_functions WHERE id=$1`, f.fid).Scan(&active, &gen)
	if active.Valid || gen != 0 {
		t.Fatal("autoactivation", active, gen)
	}
	if _, e = f.s.DB.Exec(`UPDATE functions_deployments SET readiness_profile_digest=repeat('1',64) WHERE id=$1`, d.ID); e == nil {
		t.Fatal("profile mutable")
	}
	if _, e = ParseRecordedProfile([]byte("null"), sha, f.s.ProfileKeys); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy profile", e)
	}
	if _, e = ParseRecordedProfile(raw, strings.Repeat("0", 64), f.s.ProfileKeys); !errors.Is(e, ErrUnavailable) {
		t.Fatal("digest", e)
	}
}
func TestPrepareFailClosedAuthorityAndPolicy(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	orig := f.s.Validator
	cases := []struct {
		name   string
		mutate func(*Profile)
	}{
		{"job mismatch", func(p *Profile) { p.Candidate.JobID = uuid.New() }}, {"epoch mismatch", func(p *Profile) { p.Candidate.PolicyEpoch++ }},
		{"secrets", func(p *Profile) { p.SecretsAllowed = true }}, {"network", func(p *Profile) { p.Network = "public" }},
		{"expired", func(p *Profile) { p.ExpiresAt = p.IssuedAt.Add(-time.Second) }}, {"capacity", func(p *Profile) { p.MaxProjectPending = 101 }},
		{"resource", func(p *Profile) { p.Candidate.Resources.MemoryMiB = 1024 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f.mutate = tc.mutate
			_, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config})
			if !errors.Is(e, ErrUnavailable) {
				t.Fatal(e)
			}
		})
	}
	f.mutate = nil
	f.s.Validator = nil
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	f.s.Validator = orig
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e := f.s.Prepare(ctx, wrong, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	if _, e := f.s.Prepare(ctx, f.p, uuid.New(), uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{uuid.New(), f.config}); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	exec(t, f.s.DB, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'production','internal_project_delete',$1,'succeeded')`, f.p.ProjectID)
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	var count int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deployments`).Scan(&count)
	if count != 0 {
		t.Fatal("denied effects persisted", count)
	}
}
func TestConcurrentCapacityAndPristineCancellation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var mu sync.Mutex
	success, quota := 0, 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config})
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				success++
			} else if errors.Is(e, ErrQuota) {
				quota++
			} else {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if success != 2 || quota != 3 {
		t.Fatal(success, quota)
	}
	var id uuid.UUID
	f.s.DB.QueryRow(`SELECT id FROM functions_deployments LIMIT 1`).Scan(&id)
	key := uuid.New()
	canceled, e := f.s.Cancel(ctx, f.p, f.fid, id, key, Cancel{"operator stop"})
	if e != nil || canceled.State != "canceled" || !canceled.CancelRequested {
		t.Fatal(canceled, e)
	}
	again, e := f.s.Cancel(ctx, f.p, f.fid, id, key, Cancel{"operator stop"})
	if e != nil || again.ID != id {
		t.Fatal(again, e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_jobs WHERE deployment_id=$1`, id).Scan(&state)
	if state != "terminal" {
		t.Fatal(state)
	}
	f.prepare(t)
}
func TestRollbackUsesImmutableSnapshotsAndPreservesActive(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	target := f.prepare(t)
	exec(t, f.s.DB, `UPDATE functions_deployments SET state='superseded',activation_generation=1 WHERE id=$1`, target.ID)
	current := f.prepare(t)
	exec(t, f.s.DB, `UPDATE functions_deployments SET state='active',activation_generation=2 WHERE id=$1`, current.ID)
	exec(t, f.s.DB, `UPDATE functions_functions SET active_deployment_id=$1,generation=2,policy_epoch=3,enabled=true,state='enabled' WHERE id=$2`, current.ID, f.fid)
	exec(t, f.s.DB, `UPDATE functions_jobs SET state='terminal' WHERE deployment_id IN ($1,$2)`, target.ID, current.ID)
	if _, e := f.s.Rollback(ctx, f.p, f.fid, uuid.New(), Rollback{target.ID, 1}); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	key := uuid.New()
	d, e := f.s.Rollback(ctx, f.p, f.fid, key, Rollback{target.ID, 2})
	if e != nil || d.ID == target.ID || d.VersionID != target.VersionID || d.ConfigurationID != target.ConfigurationID || d.State != "preparing" {
		t.Fatal(d, e)
	}
	var id uuid.UUID
	var gen int64
	f.s.DB.QueryRow(`SELECT active_deployment_id,generation FROM functions_functions WHERE id=$1`, f.fid).Scan(&id, &gen)
	if id != current.ID || gen != 2 {
		t.Fatal("active changed", id, gen)
	}
	var rollback uuid.UUID
	var raw []byte
	var sha string
	f.s.DB.QueryRow(`SELECT rollback_of,readiness_profile,readiness_profile_digest FROM functions_deployments WHERE id=$1`, d.ID).Scan(&rollback, &raw, &sha)
	p, e := ParseRecordedProfile(raw, sha, f.s.ProfileKeys)
	if e != nil || rollback != target.ID || p.Candidate.PolicyEpoch != 3 || p.Candidate.Generation != 2 {
		t.Fatal(p, e)
	}
	if _, e = f.s.Cancel(ctx, f.p, f.fid, current.ID, uuid.New(), Cancel{"stop"}); !errors.Is(e, ErrConflict) {
		t.Fatal("active cancel", e)
	}
	if _, e = f.s.Cancel(ctx, f.p, f.fid, target.ID, uuid.New(), Cancel{"stop"}); !errors.Is(e, ErrConflict) {
		t.Fatal("superseded cancel", e)
	}
}

type teardownFunc func(context.Context, *sql.Tx, Cancellation) (Signed, error)

func (f teardownFunc) Verify(c context.Context, t *sql.Tx, v Cancellation) (Signed, error) {
	return f(c, t, v)
}

type settlementFunc func(context.Context, *sql.Tx, Cancellation, Teardown) error

func (f settlementFunc) SettleCancellation(c context.Context, t *sql.Tx, v Cancellation, p Teardown) error {
	return f(c, t, v, p)
}
func (f *fixture) physical(t *testing.T, d Deployment) (uuid.UUID, uuid.UUID) {
	t.Helper()
	var job, worker, lease uuid.UUID
	if e := f.s.DB.QueryRow(`SELECT id FROM functions_jobs WHERE deployment_id=$1`, d.ID).Scan(&job); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('readiness',repeat('9',64),'{}') RETURNING id`).Scan(&worker); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'readiness',uuid_generate_v4(),repeat('8',64),clock_timestamp()+interval '10 seconds',clock_timestamp(),'running') RETURNING id`, f.p.ProjectID, job, worker).Scan(&lease); e != nil {
		t.Fatal(e)
	}
	exec(t, f.s.DB, `UPDATE functions_jobs SET state='running',generation=1,attempt_count=1,worker_id=$1,lease_id=$2,lease_expires_at=clock_timestamp()+interval '10 seconds' WHERE id=$3`, worker, lease, job)
	return job, lease
}
func TestPhysicalCancelRequiresTeardownAndActualSettlement(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.prepare(t)
	job, lease := f.physical(t, d)
	pending, e := f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"stop"})
	if e != nil || pending.State != "preparing" || !pending.CancelRequested {
		t.Fatal(pending, e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_jobs WHERE id=$1`, job).Scan(&state)
	if state != "running" {
		t.Fatal("forged terminal", state)
	}
	f.s.TeardownKeys = f.s.ProfileKeys
	f.s.Teardowns = teardownFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation) (Signed, error) {
		clock, e := now(ctx, tx)
		if e != nil {
			return Signed{}, e
		}
		return f.sign(TeardownPurpose, Teardown{TeardownPurpose, c, strings.Repeat("7", 64), clock, clock.Add(time.Minute)}), nil
	})
	pending, e = f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"proof alone insufficient"})
	if e != nil || pending.State != "preparing" {
		t.Fatal(pending, e)
	}
	// A lying/no-op settlement hook is not accepted as actual recorded settlement.
	f.s.Settlement = settlementFunc(func(context.Context, *sql.Tx, Cancellation, Teardown) error { return nil })
	if _, e = f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"incomplete settlement"}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	// Explicit synthetic engine metering fixture; these values are not measurements
	// from a real VM. PostgreSQL005 creates the corresponding daily aggregates.
	f.s.Settlement = settlementFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation, p Teardown) error {
		for meter, q := range map[string]int64{"duration_ms": 11, "cold_start_ms": 2, "cpu_ms": 3, "memory_mib_ms": 2816} {
			if _, e := tx.ExecContext(ctx, `INSERT INTO functions_usage_records(project_id,environment,meter,quantity,occurred_at,lease_id) VALUES($1,$2,$3,$4,clock_timestamp(),$5)`, c.ProjectID, c.Environment, meter, q, lease); e != nil {
				return e
			}
		}
		_, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET state='canceled',finished_at=clock_timestamp(),duration_ms=11,cold_start_ms=2,cpu_ms=3,memory_mib_ms=2816 WHERE id=$1`, lease)
		return e
	})
	done, e := f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"qualified fixture shutdown"})
	if e != nil || done.State != "canceled" {
		t.Fatal(done, e)
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_usage_records WHERE lease_id=$1`, lease).Scan(&n)
	if n != 4 {
		t.Fatal(n)
	}
	f.s.DB.QueryRow(`SELECT state FROM functions_jobs WHERE id=$1`, job).Scan(&state)
	if state != "terminal" {
		t.Fatal(state)
	}
}
func TestPhysicalHistoryCannotMasqueradeAsPristineQueue(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.prepare(t)
	job, lease := f.physical(t, d)
	exec(t, f.s.DB, `UPDATE functions_job_leases SET state='failed',finished_at=clock_timestamp() WHERE id=$1`, lease)
	exec(t, f.s.DB, `UPDATE functions_jobs SET state='queued',worker_id=NULL,lease_id=NULL,lease_expires_at=NULL,generation=0,attempt_count=0 WHERE id=$1`, job)
	got, e := f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"recovered queue"})
	if e != nil || got.State != "preparing" || !got.CancelRequested {
		t.Fatal(got, e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_jobs WHERE id=$1`, job).Scan(&state)
	if state != "queued" {
		t.Fatal("historical physical state ignored", state)
	}
}
func TestInvalidTeardownRollsBackIntentAndNoSettlement(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.prepare(t)
	f.physical(t, d)
	f.s.TeardownKeys = f.s.ProfileKeys
	called := false
	f.s.Settlement = settlementFunc(func(context.Context, *sql.Tx, Cancellation, Teardown) error { called = true; return nil })
	f.s.Teardowns = teardownFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation) (Signed, error) {
		clock, e := now(ctx, tx)
		c.JobGeneration++
		return f.sign(TeardownPurpose, Teardown{TeardownPurpose, c, strings.Repeat("7", 64), clock, clock.Add(time.Minute)}), e
	})
	if _, e := f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"stop"}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	var canceled bool
	f.s.DB.QueryRow(`SELECT cancel_requested_at IS NOT NULL FROM functions_deployments WHERE id=$1`, d.ID).Scan(&canceled)
	if called || canceled {
		t.Fatal("invalid receipt side effect", called, canceled)
	}
}
func TestWireBodiesStrictAliasesNullAndMissingFields(t *testing.T) {
	u := uuid.New().String()
	for _, body := range []string{`{}`, `null`, `{"version_id":null,"configuration_id":"` + u + `"}`, `{"Version_ID":"` + u + `","configuration_id":"` + u + `"}`, `{"version_id":"` + u + `","version_id":"` + u + `","configuration_id":"` + u + `"}`} {
		if _, e := DecodeCreate([]byte(body)); !errors.Is(e, ErrInvalid) {
			t.Fatal(body, e)
		}
	}
	if _, e := DecodeCreate([]byte(`{"version_id":"` + u + `","configuration_id":"` + u + `"}`)); e != nil {
		t.Fatal(e)
	}
	for _, body := range []string{`{"target_deployment_id":"` + u + `"}`, `{"target_deployment_id":"` + u + `","expected_generation":null}`, `{"target_deployment_id":"` + u + `","expected_generation":-1}`} {
		if _, e := DecodeRollback([]byte(body)); !errors.Is(e, ErrInvalid) {
			t.Fatal(body, e)
		}
	}
	if _, e := DecodeRollback([]byte(`{"target_deployment_id":"` + u + `","expected_generation":0}`)); e != nil {
		t.Fatal(e)
	}
	for _, body := range []string{`{}`, `{"reason":null}`, `{"Reason":"stop"}`, `{"reason":"` + strings.Repeat("x", 201) + `"}`} {
		if _, e := DecodeCancel([]byte(body)); !errors.Is(e, ErrInvalid) {
			t.Fatal(body, e)
		}
	}
}
func TestForeignConfigurationRevocationAndImmutableReferences(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var otherProject, otherFunction, otherConfig uuid.UUID
	if e := f.s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other','other') RETURNING id`, f.p.DeveloperID).Scan(&otherProject); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT $1,'development','other',runtime_id,'draft' FROM functions_functions WHERE id=$2 RETURNING id`, otherProject, f.fid).Scan(&otherFunction); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) SELECT $1,'development',$2,1,environment_variables,limits,invocation_policy,content_hash FROM functions_configurations WHERE id=$3 RETURNING id`, otherProject, otherFunction, f.config).Scan(&otherConfig); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, otherConfig}); !errors.Is(e, ErrNotFound) {
		t.Fatal("cross-project config", e)
	}
	d := f.prepare(t)
	if _, e := f.s.DB.Exec(`UPDATE functions_deployments SET expected_generation=99 WHERE id=$1`, d.ID); e == nil {
		t.Fatal("prepared generation changed")
	}
	if _, e := f.s.DB.Exec(`UPDATE functions_deployments SET readiness_profile=NULL,readiness_profile_digest=NULL WHERE id=$1`, d.ID); e == nil {
		t.Fatal("profile erased")
	}
	// Runtime revocation after a successful preparation denies further admissions,
	// without changing the already active/ready candidate or its immutable profile.
	exec(t, f.s.DB, `UPDATE functions_runtimes SET status='revoked' WHERE id=(SELECT runtime_id FROM functions_functions WHERE id=$1)`, f.fid)
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("revoked runtime", e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_deployments WHERE id=$1`, d.ID).Scan(&state)
	if state != "preparing" {
		t.Fatal(state)
	}
}
func TestNilStoreAndBoundedValidatorRollback(t *testing.T) {
	var s *Store
	if _, e := s.Prepare(context.Background(), Principal{uuid.New(), uuid.New()}, uuid.New(), uuid.New(), Create{uuid.New(), uuid.New()}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	f := newFixture(t)
	f.s.Validator = validatorFunc(func(ctx context.Context, tx *sql.Tx, c Candidate) (Signed, error) {
		_, e := tx.ExecContext(ctx, `SELECT pg_sleep(1)`)
		return Signed{}, e
	})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, e := f.s.Prepare(ctx, f.p, f.fid, uuid.New(), Create{f.version, f.config}); e == nil {
		t.Fatal("deadline ignored")
	}
	if time.Since(start) > time.Second {
		t.Fatal("deadline not bounded")
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deployments`).Scan(&n)
	if n != 0 {
		t.Fatal("partial admission", n)
	}
}
func TestCorruptReplayFailsClosedAndNoNewReadiness(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	key := uuid.New()
	req := Create{f.version, f.config}
	d, e := f.s.Prepare(ctx, f.p, f.fid, key, req)
	if e != nil {
		t.Fatal(e)
	}
	original, _ := json.Marshal(d)
	for _, corrupt := range []string{`null`, `{}`, strings.Replace(string(original), `"state":"preparing"`, `"state":"active"`, 1), strings.Replace(string(original), `"id":`, `"ID":`, 1)} {
		exec(t, f.s.DB, `UPDATE functions_idempotency SET response_metadata=$1 WHERE operation='M24' AND key=$2`, corrupt, key)
		if _, e = f.s.Prepare(ctx, f.p, f.fid, key, req); !errors.Is(e, ErrUnavailable) {
			t.Fatal(corrupt, e)
		}
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_jobs`).Scan(&n)
	if n != 1 {
		t.Fatal("corruption admitted another job", n)
	}
}
func TestSettlementCannotEraseOriginalPhysicalHistory(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.prepare(t)
	job, lease := f.physical(t, d)
	f.s.TeardownKeys = f.s.ProfileKeys
	f.s.Teardowns = teardownFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation) (Signed, error) {
		clock, e := now(ctx, tx)
		return f.sign(TeardownPurpose, Teardown{TeardownPurpose, c, strings.Repeat("7", 64), clock, clock.Add(time.Minute)}), e
	})
	f.s.Settlement = settlementFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation, p Teardown) error {
		// Simulate a defective cleanup adapter, including accidental mutation of its
		// callback-owned slice. Original authority must survive independently.
		c.Leases[0].ID = uuid.New()
		if _, e := tx.ExecContext(ctx, `UPDATE functions_jobs SET lease_id=NULL WHERE id=$1`, job); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, `DELETE FROM functions_job_leases WHERE id=$1`, lease)
		return e
	})
	if _, e := f.s.Cancel(ctx, f.p, f.fid, d.ID, uuid.New(), Cancel{"stop"}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("erased history accepted", e)
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_job_leases WHERE id=$1`, lease).Scan(&n)
	if n != 1 {
		t.Fatal("physical history deletion did not roll back", n)
	}
	var got uuid.UUID
	f.s.DB.QueryRow(`SELECT lease_id FROM functions_jobs WHERE id=$1`, job).Scan(&got)
	if got != lease {
		t.Fatal("job authority did not roll back", got)
	}
}
