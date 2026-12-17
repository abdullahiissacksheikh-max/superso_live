package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fm "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

// Real disposable PostgreSQL observers/queries only. Trusted SQL below simulates
// native producers; no host, metering provider, tenant or guest is qualified/run.
type fixture struct {
	db                          *database.DB
	socket                      string
	s                           *Store
	p                           Principal
	function, deployment, build uuid.UUID
	covered                     time.Time
}

func setup(t *testing.T, migrate bool) fixture {
	t.Helper()
	db, socket := testutil.New(t)
	ctx := context.Background()
	// This is deliberately a pre-upgrade fixture, even after008 joins All.
	legacy := []core.Migration{}
	for _, migration := range fm.All {
		if migration.Name != fm.AnalyticsExtension.Name {
			legacy = append(legacy, migration)
		}
	}
	for _, all := range [][]core.Migration{admin.All, project.All, legacy} {
		if e := core.NewRunner(db).Run(ctx, all); e != nil {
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
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('analytics','analytics@example.invalid','fixture','Fixture') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Analytics','analytics') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('analytics-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','amd64','superso.functions/1','[]','disabled','node') RETURNING id`)
	f := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','analytics',$2,'draft') RETURNING id`, pid, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','analytics-inert',repeat('2',64),0,'verified') RETURNING id`, pid)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, pid, f, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, pid, f, source, runtime)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, pid, f, build, runtime, object)
	configuration := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"owner"}',repeat('3',64)) RETURNING id`, pid, f)
	deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, pid, f, version, configuration)
	if _, e := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, pid); e != nil {
		t.Fatal(e)
	}
	out := fixture{db: db, socket: socket, s: &Store{DB: db.DB}, p: Principal{pid, owner}, function: f, deployment: deployment, build: build}
	if migrate {
		out.install(t)
	}
	return out
}
func (f *fixture) install(t *testing.T) {
	t.Helper()
	if e := core.NewRunner(f.db).Run(context.Background(), []core.Migration{fm.AnalyticsExtension}); e != nil {
		t.Fatal(e)
	}
	if e := f.db.QueryRow(`SELECT covered_from FROM functions_analytics_coverage`).Scan(&f.covered); e != nil {
		t.Fatal(e)
	}
}
func (f fixture) id(t *testing.T, q string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if e := f.db.QueryRow(q, args...).Scan(&id); e != nil {
		t.Fatal(e)
	}
	return id
}
func (f fixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, e := f.db.Exec(q, args...); e != nil {
		t.Fatal(e)
	}
}
func (f fixture) admit(t *testing.T, at time.Time) uuid.UUID {
	return f.id(t, `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,created_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 minute',$4) RETURNING id`, f.p.ProjectID, f.function, f.deployment, at)
}
func (f fixture) physical(t *testing.T, execution uuid.UUID, attempt int, at time.Time, pool string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	worker := f.id(t, `INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES($1,replace($2,'-','')||replace($2,'-',''),'{}') RETURNING id`, pool, uuid.NewString())
	var a uuid.UUID
	var executionID, attemptID, buildID, deploymentID *uuid.UUID
	if pool == "execution" {
		executionID = &execution
		a = f.id(t, `INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,$3::integer,$4,$3::integer,'leased') RETURNING id`, f.p.ProjectID, execution, attempt, worker)
		attemptID = &a
	} else if pool == "build" {
		buildID = &f.build
	} else {
		deploymentID = &f.deployment
	}
	job := f.id(t, `INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,attempt_id,build_id,deployment_id,worker_id,state,generation,available_at,deadline_at) VALUES($1,'development',$2,$3,$4,$5,$6,$7,$8,'leased',$9,clock_timestamp(),clock_timestamp()+interval '1 minute') RETURNING id`, f.p.ProjectID, pool, f.function, executionID, attemptID, buildID, deploymentID, worker, attempt)
	lease := f.id(t, `INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,$4,$5,$6,$7,$8,repeat('f',64),clock_timestamp()+interval '30 seconds',$9,'leased') RETURNING id`, f.p.ProjectID, job, worker, attempt, pool, executionID, attemptID, uuid.New(), at)
	return lease, a
}
func (f fixture) meters(t *testing.T, lease, attempt uuid.UUID, pool string, at time.Time, duration, cpu, memory int64) {
	t.Helper()
	var buildID, attemptID *uuid.UUID
	if pool == "build" {
		buildID = &f.build
	} else if pool == "execution" {
		attemptID = &attempt
	}
	for _, m := range []struct {
		name string
		q    int64
	}{{"duration_ms", duration}, {"cold_start_ms", 0}, {"cpu_ms", cpu}, {"memory_mib_ms", memory}} {
		f.exec(t, `INSERT INTO functions_usage_records(project_id,environment,attempt_id,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,$3,$4,$5,$6,$7)`, f.p.ProjectID, attemptID, buildID, m.name, m.q, at, lease)
	}
}
func (f fixture) end() time.Time {
	var t time.Time
	if e := f.db.QueryRow(`SELECT clock_timestamp()`).Scan(&t); e != nil {
		panic(e)
	}
	return t
}
func TestAnalyticsFreshForwardCoverageAndNoFabricatedHistory(t *testing.T) {
	f := setup(t, false)
	legacy := f.admit(t, f.end())
	_ = legacy
	f.install(t)
	now := f.end()
	before := f.covered.Add(-time.Microsecond)
	if _, e := f.s.Usage(context.Background(), f.p, Options{From: &before, To: &now}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy interval fabricated", e)
	}
	exec := f.admit(t, f.end())
	_ = exec
	to := f.end()
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || u.ExecutionCount != 1 {
		t.Fatal("forward admissions", u, e)
	}
	gridBefore := f.covered.Add(-time.Nanosecond)
	u, e = f.s.Usage(context.Background(), f.p, Options{From: &gridBefore, To: &to})
	if e != nil || u.ExecutionCount != 1 {
		t.Fatal("exact event-grid coverage rejected", u, e)
	}
	if e = core.NewRunner(f.db).Run(context.Background(), []core.Migration{fm.AnalyticsExtension}); e != nil {
		t.Fatal(e)
	}
	var count int
	f.db.QueryRow(`SELECT count(*) FROM functions_analytics_events WHERE kind='execution_admitted'`).Scan(&count)
	if count != 1 {
		t.Fatal("migration replay counted legacy", count)
	}
}
func TestAnalyticsExactNativeCountersQuantilesAndRetryQueue(t *testing.T) {
	f := setup(t, true)
	at := f.end()
	execution := f.admit(t, at)
	lease, a := f.physical(t, execution, 1, at.Add(time.Microsecond), "execution")
	f.meters(t, lease, a, "execution", f.end(), 10, 7, 2560)
	lease2, a2 := f.physical(t, execution, 2, f.end(), "execution")
	f.meters(t, lease2, a2, "execution", f.end(), 90, 13, 23040)
	build, _ := f.physical(t, uuid.Nil, 1, f.end(), "build")
	f.meters(t, build, uuid.Nil, "build", f.end(), 500, 100, 512000)
	f.exec(t, `UPDATE functions_executions SET state='succeeded',terminal_at=clock_timestamp() WHERE id=$1`, execution)
	to := f.end()
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || u.ExecutionCount != 1 || u.CPUMS != 120 || u.MemoryMiBMS != 537600 {
		t.Fatal(u, e)
	}
	m, e := f.s.Metrics(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || len(m.Buckets) != 1 || m.Buckets[0].Success != 1 || m.Buckets[0].DurationP95MS == nil || *m.Buckets[0].DurationP95MS != 90 || m.Buckets[0].QueueP95MS == nil {
		t.Fatal(m, e)
	}
	var queues int
	if e = f.db.QueryRow(`SELECT count(*) FROM functions_analytics_events WHERE kind='queue_wait_ms'`).Scan(&queues); e != nil || queues != 1 {
		t.Fatal("retry double queue", queues, e)
	}
}
func TestAnalyticsBoundsNanosecondsUTCAndDefaults(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	b, e := bounds(Options{}, now)
	if e != nil || b.to != now || b.from != now.Add(-24*time.Hour) {
		t.Fatal(b, e)
	}
	for _, delta := range []time.Duration{0, 1, 999, 1000, 1001} {
		at := now.Add(delta)
		c := ceilMicro(at)
		if c.Before(at) || c.Sub(at) >= time.Microsecond {
			t.Fatal("grid ceil", delta, c)
		}
	}
	past := now.Add(-time.Hour)
	future := now.Add(time.Nanosecond)
	wide := now.Add(-31*24*time.Hour - time.Nanosecond)
	for _, o := range []Options{{From: &now, To: &now}, {From: &now, To: &past}, {To: &future}, {From: &wide}} {
		if _, e := bounds(o, now); e == nil {
			t.Fatal("invalid bounds")
		}
	}
}
