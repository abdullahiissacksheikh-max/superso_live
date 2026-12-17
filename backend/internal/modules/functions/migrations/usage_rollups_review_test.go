package migrations

import (
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"net/url"
	"os/user"
	"path/filepath"
	"strings"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"sync"
	"testing"
)

// Disposable PostgreSQL only. Every wrong parent below actually exists and passes
// its individual FK, isolating the missing physical-ancestry semantic checks.
func reviewUsageConstraint(t *testing.T, err error) {
	t.Helper()
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23514" {
		t.Fatalf("expected physical ancestry SQLSTATE23514, got %v", err)
	}
}
func TestReviewUsageRejectsLeaseKindDifferentFromOwningJob(t *testing.T) {
	for _, pre008 := range []bool{true, false} {
		name := "008_early_guard"
		if pre008 {
			name = "005_meter_guard"
		}
		t.Run(name, func(t *testing.T) {
			f := reviewUsageVersionFixture(t, pre008)
			_, err := f.db.Exec(`UPDATE functions_job_leases SET kind='readiness' WHERE id=$1`, f.lease)
			if !pre008 {
				reviewUsageExactMessage(t, err, "immutable analytics physical ancestry")
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',1,clock_timestamp(),$3)`, f.project, f.build, f.lease)
			reviewUsageExactMessage(t, err, "physical usage ancestry unavailable")
		})
	}
}
func reviewUsageVersionFixture(t *testing.T, pre008 bool) usageFixture {
	t.Helper()
	if !pre008 {
		return usageSetup(t)
	}
	var legacy []core.Migration
	for _, m := range All {
		if m.Name == AnalyticsExtension.Name {
			break
		}
		legacy = append(legacy, m)
	}
	return usageSetupRegistry(t, legacy)
}
func reviewUsageExactMessage(t *testing.T, err error, want string) {
	t.Helper()
	reviewUsageConstraint(t, err)
	var pg *pgconn.PgError
	_ = errors.As(err, &pg)
	if pg.Message != want {
		t.Fatalf("expected %s, got %s", want, pg.Message)
	}
}
func TestReviewUsageRejectsSameProjectDifferentFunctionExecutionLease(t *testing.T) {
	for _, pre008 := range []bool{true, false} {
		name := "008_early_guard"
		if pre008 {
			name = "005_meter_guard"
		}
		t.Run(name, func(t *testing.T) { reviewUsageWrongExecutionLease(t, pre008) })
	}
}
func reviewUsageWrongExecutionLease(t *testing.T, pre008 bool) {
	f := reviewUsageVersionFixture(t, pre008)
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if err := f.db.QueryRow(q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	f2 := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT project_id,environment,'second',runtime_id,'draft' FROM functions_functions WHERE id=$1 RETURNING id`, f.function)
	source2 := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) SELECT project_id,environment,$2,object_id,'{}','validated' FROM functions_sources WHERE function_id=$1 RETURNING id`, f.function, f2)
	build2 := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,$2,$3,runtime_id,'succeeded',clock_timestamp()+interval '5 minutes' FROM functions_builds WHERE id=$1 RETURNING id`, f.build, f2, source2)
	version2 := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) SELECT project_id,environment,$2,$3,runtime_id,object_id,1,'{}' FROM functions_versions WHERE function_id=$1 RETURNING id`, f.function, f2, build2)
	config2 := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('d',64)) RETURNING id`, f.project, f2)
	deployment2 := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) VALUES($1,'development',$2,$3,$4,'ready') RETURNING id`, f.project, f2, version2, config2)
	exec1 := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','leased',clock_timestamp()+interval '1 minute') RETURNING id`, f.project, f.function, f.deployment)
	exec2 := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','leased',clock_timestamp()+interval '1 minute') RETURNING id`, f.project, f2, deployment2)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('1',64),'{}') RETURNING id`)
	attempt1 := id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'leased') RETURNING id`, f.project, exec1, worker)
	attempt2 := id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'leased') RETURNING id`, f.project, exec2, worker)
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,attempt_id,worker_id,state,generation,available_at,deadline_at) VALUES($1,'development','execution',$2,$3,$4,$5,'leased',1,clock_timestamp(),clock_timestamp()+interval '1 minute') RETURNING id`, f.project, f.function, exec1, attempt1, worker)
	var lease uuid.UUID
	err := f.db.QueryRow(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'execution',$4,$5,uuid_generate_v4(),repeat('2',64),clock_timestamp()+interval '1 minute',clock_timestamp(),'leased') RETURNING id`, f.project, job, worker, exec2, attempt2).Scan(&lease)
	if !pre008 {
		reviewUsageExactMessage(t, err, "analytics lease ancestry unavailable")
		var rows int
		if e := f.db.QueryRow(`SELECT count(*) FROM functions_job_leases WHERE job_id=$1`, job).Scan(&rows); e != nil || rows != 0 {
			t.Fatal("early rejection left physical rows", rows, e)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,attempt_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',1,clock_timestamp(),$3)`, f.project, attempt2, lease)
	reviewUsageExactMessage(t, err, "physical usage ancestry unavailable")
}

func TestReviewUsageRejectsActualParentOfAnotherFunction(t *testing.T) {
	for _, kind := range []string{"build", "readiness", "logical-execution"} {
		t.Run(kind, func(t *testing.T) {
			f := usageSetup(t)
			var other uuid.UUID
			if err := f.db.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT project_id,environment,'other-parent',runtime_id,'draft' FROM functions_functions WHERE id=$1 RETURNING id`, f.function).Scan(&other); err != nil {
				t.Fatal(err)
			}
			var err error
			constraint := "functions_c139"
			switch kind {
			case "logical-execution":
				constraint = "functions_c113"
				_, err = f.db.Exec(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 minute')`, f.project, other, f.deployment)
			case "build":
				_, err = f.db.Exec(`UPDATE functions_jobs SET function_id=$2 WHERE id=(SELECT job_id FROM functions_job_leases WHERE id=$1)`, f.lease, other)
			case "readiness":
				constraint = "functions_c140"
				_, err = f.db.Exec(`UPDATE functions_jobs SET kind='readiness',function_id=$2,build_id=NULL,deployment_id=$3 WHERE id=(SELECT job_id FROM functions_job_leases WHERE id=$1)`, f.lease, other, f.deployment)
			}
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != "23503" || pg.ConstraintName != constraint {
				t.Fatalf("expected composite ancestry FK %s: %v", constraint, err)
			}
		})
	}
}

type reviewExecutionMeter struct {
	usageFixture
	execution, attempt, job, worker, physicalLease uuid.UUID
}

func reviewExecutionUsageSetup(t *testing.T) reviewExecutionMeter {
	t.Helper()
	f := usageSetup(t)
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if err := f.db.QueryRow(q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	execution := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','leased',clock_timestamp()+interval '1 minute') RETURNING id`, f.project, f.function, f.deployment)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('3',64),'{}') RETURNING id`)
	attempt := id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'leased') RETURNING id`, f.project, execution, worker)
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,attempt_id,worker_id,state,generation,available_at,deadline_at) VALUES($1,'development','execution',$2,$3,$4,$5,'leased',1,clock_timestamp(),clock_timestamp()+interval '1 minute') RETURNING id`, f.project, f.function, execution, attempt, worker)
	lease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'execution',$4,$5,uuid_generate_v4(),repeat('4',64),clock_timestamp()+interval '1 minute',clock_timestamp(),'leased') RETURNING id`, f.project, job, worker, execution, attempt)
	return reviewExecutionMeter{f, execution, attempt, job, worker, lease}
}
func TestReviewUsageAttemptWorkerAndGenerationMustMatchPhysicalLease(t *testing.T) {
	for _, mode := range []string{"worker", "generation"} {
		t.Run(mode, func(t *testing.T) {
			f := reviewExecutionUsageSetup(t)
			if mode == "worker" {
				var other uuid.UUID
				if err := f.db.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('5',64),'{}') RETURNING id`).Scan(&other); err != nil {
					t.Fatal(err)
				}
				if _, err := f.db.Exec(`UPDATE functions_attempts SET worker_id=$2 WHERE id=$1`, f.attempt, other); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := f.db.Exec(`UPDATE functions_attempts SET lease_generation=2 WHERE id=$1`, f.attempt); err != nil {
					t.Fatal(err)
				}
			}
			_, err := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,attempt_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',1,clock_timestamp(),$3)`, f.project, f.attempt, f.physicalLease)
			reviewUsageConstraint(t, err)
		})
	}
}
func TestReviewUsageHistoricalPhysicalLeaseDoesNotAdoptCurrentAttempt(t *testing.T) {
	f := reviewExecutionUsageSetup(t)
	var newer uuid.UUID
	if err := f.db.QueryRow(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,2,$3,2,'leased') RETURNING id`, f.project, f.execution, f.worker).Scan(&newer); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE functions_jobs SET generation=2,attempt_id=$2 WHERE id=$1`, f.job, newer); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,attempt_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',7,clock_timestamp(),$3)`, f.project, f.attempt, f.physicalLease); err != nil {
		t.Fatalf("valid historical immutable physical scope denied %v", err)
	}
	var quantity int64
	if err := f.db.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='cpu_ms'`, f.function).Scan(&quantity); err != nil || quantity != 7 {
		t.Fatalf("physical history not rolled correctly %v", err)
	}
}
func TestReviewUsageConcurrentPhysicalMetersPreserveWholeMarker(t *testing.T) {
	f := usageSetup(t)
	var wg sync.WaitGroup
	success := make(chan error, 4)
	for _, meter := range []string{"cpu_ms", "duration_ms", "memory_mib_ms", "cold_start_ms"} {
		for i := 0; i < 1; i++ {
			wg.Add(1)
			go func(m string) {
				defer wg.Done()
				_, err := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,$3,1,clock_timestamp(),$4)`, f.project, f.build, m, f.lease)
				success <- err
			}(meter)
		}
	}
	wg.Wait()
	close(success)
	n := 0
	for err := range success {
		if err == nil {
			n++
		} else {
			var pg *pgconn.PgError
			if errors.As(err, &pg) {
				t.Errorf("concurrent valid meter SQLSTATE=%s: %s", pg.Code, pg.Message)
			} else {
				t.Error(err)
			}
		}
	}
	if n != 4 {
		t.Fatalf("physical meter winners %d", n)
	}
	var valid bool
	if err := f.db.QueryRow(`SELECT usage_rollup_meters='{"cpu_ms":1,"duration_ms":1,"memory_mib_ms":1,"cold_start_ms":1}'::jsonb AND (SELECT sum(quantity) FROM functions_usage_daily WHERE function_id=$2 AND meter!='execution_count')=4 FROM functions_job_leases WHERE id=$1`, f.lease, f.function).Scan(&valid); err != nil || !valid {
		t.Fatalf("concurrent marker/daily lost %v", err)
	}
}
func TestReviewUsageRestorePreservesMeterFenceAfterRawRetention(t *testing.T) {
	f := usageSetup(t)
	q := `INSERT INTO functions_usage_records(project_id,environment,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',7,clock_timestamp(),$3)`
	if _, err := f.db.Exec(q, f.project, f.build, f.lease); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`DELETE FROM functions_usage_records WHERE lease_id=$1`, f.lease); err != nil {
		t.Fatal(err)
	}
	var socket string
	if err := f.db.QueryRow(`SHOW unix_socket_directories`).Scan(&socket); err != nil || (!strings.HasPrefix(socket, "/tmp/sfn-pg-") && !strings.HasPrefix(socket, "/private/tmp/sfn-pg-")) {
		t.Fatalf("not isolated test cluster %v", err)
	}
	dump := filepath.Join(t.TempDir(), "usage-restore.sql")
	for _, step := range []struct {
		name string
		args []string
	}{{"pg_dump", []string{"-h", socket, "-d", "postgres", "-f", dump}}, {"createdb", []string{"-h", socket, "usage_restore"}}, {"psql", []string{"-h", socket, "-d", "usage_restore", "-v", "ON_ERROR_STOP=1", "-f", dump}}} {
		if out, err := testutil.Command(step.name, step.args...).CombinedOutput(); err != nil {
			t.Fatalf("owned restore step %s failed %v %s", step.name, err, out)
		}
	}
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := database.Connect("postgresql:///usage_restore?" + url.Values{"host": {socket}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}, "password": {"functions-disposable-trust-fixture"}}.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	_, err = restored.Exec(q, f.project, f.build, f.lease)
	reviewUsageConstraint(t, err)
	var quantity int64
	if err = restored.QueryRow(`SELECT quantity FROM functions_usage_daily WHERE function_id=$1 AND meter='cpu_ms'`, f.function).Scan(&quantity); err != nil || quantity != 7 {
		t.Fatalf("restore lost retained counters %v", err)
	}
}
