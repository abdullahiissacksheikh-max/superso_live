package migrations

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

type usageFixture struct {
	db                                          *database.DB
	project, function, build, lease, deployment uuid.UUID
}

func usageSetup(t *testing.T, beforeRollups ...bool) usageFixture {
	t.Helper()
	return usageSetupRegistry(t, All, beforeRollups...)
}

// Tests of005's own ancestry guards explicitly use the pre008 registry; current
// production All remains unchanged and keeps008's stronger earlier guards.
func usageSetupRegistry(t *testing.T, registry []core.Migration, beforeRollups ...bool) usageFixture {
	t.Helper()
	db, _ := testutil.New(t)
	fn := registry
	if len(beforeRollups) > 0 && beforeRollups[0] {
		found := false
		for i, m := range registry {
			if m.Name == "functions_005_usage_rollups" {
				fn = registry[:i]
				found = true
				break
			}
		}
		if !found {
			t.Fatal("usage rollup migration missing from native registry")
		}
	}
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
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
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('usage@example.invalid','fixture','Usage','usage') RETURNING id`)
	p := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Usage','usage') RETURNING id`, owner)
	r := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('usage','javascript','fixture',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','{}','disabled','node') RETURNING id`)
	f := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','usage',$2,'draft') RETURNING id`, p, r)
	o := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','usage-synthetic',repeat('c',64),0,'verified') RETURNING id`, p)
	s := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, p, f, o)
	b := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, p, f, s, r)
	v := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, p, f, b, r, o)
	c := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('d',64)) RETURNING id`, p, f)
	d := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) VALUES($1,'development',$2,$3,$4,'ready') RETURNING id`, p, f, v, c)
	j := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) VALUES($1,'development','build',$2,$3,'leased',clock_timestamp(),clock_timestamp()+interval '5 minutes') RETURNING id`, p, f, b)
	w := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('e',64),'{}') RETURNING id`)
	l := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',uuid_generate_v4(),repeat('f',64),clock_timestamp()+interval '1 minute',clock_timestamp(),'leased') RETURNING id`, p, j, w)
	return usageFixture{db, p, f, b, l, d}
}

func TestUsageUpgradeDoesNotInventHistoricalAccounting(t *testing.T) {
	f := usageSetup(t, true)
	if _, e := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',10,clock_timestamp(),$3)`, f.project, f.build, f.lease); e != nil {
		t.Fatal(e)
	}
	if e := core.NewRunner(f.db).Run(context.Background(), All); e != nil {
		t.Fatal(e)
	}
	var unknown bool
	if e := f.db.QueryRow(`SELECT usage_rollup_meters IS NULL FROM functions_job_leases WHERE id=$1`, f.lease).Scan(&unknown); e != nil || !unknown {
		t.Fatal("legacy marker guessed", unknown, e)
	}
	var n int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_usage_daily`).Scan(&n); e != nil || n != 0 {
		t.Fatal("invented historical daily counters", n, e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'duration_ms',10,clock_timestamp(),$3)`, f.project, f.build, f.lease); e == nil {
		t.Fatal("unknown legacy lease charged without reconciliation")
	}
}

func TestUsagePhysicalRollupAtomicUniqueAndRetained(t *testing.T) {
	f := usageSetup(t)
	q := `INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',$3,'2026-12-11T00:30:00+02:00',$4)`
	tx, e := f.db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(q, f.project, f.build, 13, f.lease); e != nil {
		t.Fatal(e)
	}
	var quantity int64
	if e = tx.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='cpu_ms' AND day='2026-12-10'`, f.function).Scan(&quantity); e != nil || quantity != 13 {
		t.Fatal("UTC day and native total", quantity, e)
	}
	tx.Rollback()
	var n int
	if e = f.db.QueryRow(`SELECT count(*) FROM functions_usage_daily`).Scan(&n); e != nil || n != 0 {
		t.Fatal("rollup escaped physical rollback", n, e)
	}
	if _, e = f.db.Exec(q, f.project, f.build, 13, f.lease); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(q, f.project, f.build, 13, f.lease); e == nil {
		t.Fatal("physical lease meter duplicated")
	}
	if _, e = f.db.Exec(`UPDATE functions_usage_records SET quantity=14 WHERE lease_id=$1`, f.lease); e == nil {
		t.Fatal("mutable raw meter corrupted durable sum")
	}
	if _, e = f.db.Exec(`DELETE FROM functions_usage_records WHERE lease_id=$1`, f.lease); e != nil {
		t.Fatal(e)
	}
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='cpu_ms'`, f.function).Scan(&quantity); e != nil || quantity != 13 {
		t.Fatal("raw retention erased durable total", quantity, e)
	}
	if _, e = f.db.Exec(q, f.project, f.build, 13, f.lease); e == nil {
		t.Fatal("purged raw meter was rolled up twice")
	}
}

func TestUsageLeaseAncestryAndDailyOverflowRollback(t *testing.T) {
	f := usageSetup(t)
	q := `INSERT INTO functions_usage_records(project_id,environment,meter,quantity,occurred_at,lease_id) VALUES($1,'development','cpu_ms',1,clock_timestamp(),$2)`
	if _, e := f.db.Exec(q, f.project, f.lease); e == nil {
		t.Fatal("lease/build mismatch silently attributed")
	}
	if _, e := f.db.Exec(`INSERT INTO functions_usage_daily(project_id,environment,function_id,day,meter,quantity) VALUES($1,'development',$2,(clock_timestamp() AT TIME ZONE 'UTC')::date,'cpu_ms',9223372036854775807)`, f.project, f.function); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',1,clock_timestamp(),$3)`, f.project, f.build, f.lease); e == nil {
		t.Fatal("overflow accepted")
	}
	var n int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_usage_records`).Scan(&n); e != nil || n != 0 {
		t.Fatal("raw row committed without daily accounting", n, e)
	}
}

func TestUsageLogicalAdmissionCountConcurrencyAndRollback(t *testing.T) {
	f := usageSetup(t)
	q := `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`
	tx, e := f.db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	var id uuid.UUID
	if e = tx.QueryRow(q, f.project, f.function, f.deployment).Scan(&id); e != nil {
		t.Fatal(e)
	}
	tx.Rollback()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var v uuid.UUID
			if e := f.db.QueryRow(q, f.project, f.function, f.deployment).Scan(&v); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	var quantity int64
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='execution_count'`, f.function).Scan(&quantity); e != nil || quantity != 8 {
		t.Fatal("lost logical admissions or rollback counted", quantity, e)
	}
	if _, e = f.db.Exec(`UPDATE functions_executions SET state='retry_wait',attempt_count=2 WHERE function_id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='execution_count'`, f.function).Scan(&quantity); e != nil || quantity != 8 {
		t.Fatal("physical retry counted as new execution", quantity, e)
	}
	if _, e = f.db.Exec(`DELETE FROM functions_executions WHERE function_id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='execution_count'`, f.function).Scan(&quantity); e != nil || quantity != 8 {
		t.Fatal("raw deletion erased logical total", quantity, e)
	}
}
