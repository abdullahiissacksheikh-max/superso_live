package analytics

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os/user"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	fm "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

func TestAnalyticsUpgradeActiveWriterFailsAtomicallyThenReapplies(t *testing.T) {
	f := setup(t, false)
	execution := f.admit(t, f.end())
	tx, e := f.db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`UPDATE functions_executions SET updated_at=clock_timestamp() WHERE id=$1`, execution); e != nil {
		t.Fatal(e)
	}
	if e = core.NewRunner(f.db).Run(context.Background(), []core.Migration{fm.AnalyticsExtension}); e == nil {
		t.Fatal("migration ignored active writer")
	}
	var clean bool
	if e = f.db.QueryRow(`SELECT to_regclass('functions_analytics_events') IS NULL AND to_regclass('functions_analytics_coverage') IS NULL AND NOT EXISTS(SELECT 1 FROM schema_migrations WHERE name='functions_008_analytics_events')`).Scan(&clean); e != nil || !clean {
		t.Fatal("partially applied008", clean, e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	f.install(t)
	if f.covered.IsZero() {
		t.Fatal("coverage absent")
	}
}

func TestAnalyticsExtensionPreservesBaselineConstraintDefinitions(t *testing.T) {
	f := setup(t, false)
	definition := func() string {
		var s string
		if e := f.db.QueryRow(`SELECT coalesce(string_agg(c.relname||':'||co.conname||':'||pg_get_constraintdef(co.oid),E'\n' ORDER BY c.relname,co.conname),'') FROM pg_constraint co JOIN pg_class c ON c.oid=co.conrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname LIKE 'functions_%' AND c.relname NOT IN ('functions_analytics_events','functions_analytics_coverage')`).Scan(&s); e != nil {
			t.Fatal(e)
		}
		return s
	}
	before := definition()
	f.install(t)
	after := definition()
	afterSet := map[string]bool{}
	for _, line := range strings.Split(after, "\n") {
		afterSet[line] = true
	}
	for _, line := range strings.Split(before, "\n") {
		if !afterSet[line] {
			t.Fatal("008 changed an original constraint definition", line)
		}
	}
	var tables, constraints int
	if e := f.db.QueryRow(`SELECT count(DISTINCT c.oid),count(co.oid) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace LEFT JOIN pg_constraint co ON co.conrelid=c.oid WHERE n.nspname='public' AND c.relname IN ('functions_analytics_events','functions_analytics_coverage')`).Scan(&tables, &constraints); e != nil || tables != 2 {
		t.Fatal(tables, constraints, e)
	}
	var deferred int
	if e := f.db.QueryRow(`SELECT count(*) FROM pg_constraint co JOIN pg_class c ON c.oid=co.conrelid WHERE c.relname='functions_objects' AND co.contype='t' AND co.conname='functions_impl008_storage'`).Scan(&deferred); e != nil || deferred != 1 {
		t.Fatal("deferred attribution extension missing", deferred, e)
	}
	t.Logf("008 additive entities=%d new-table constraints=%d existing-table deferred constraint-triggers=%d; all original constraint definitions identical", tables, constraints, deferred)
}

func TestAnalyticsLegacyFutureAndNonfiniteEventTimesAbortUpgrade(t *testing.T) {
	for _, mode := range []string{"admission", "terminal", "meter", "leased-infinity", "charge", "broker"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t, false)
			now := f.end()
			switch mode {
			case "admission":
				f.admit(t, now.Add(time.Hour))
			case "terminal":
				e := f.admit(t, now)
				f.exec(t, `UPDATE functions_executions SET state='failed',terminal_at=clock_timestamp()+interval '1 hour' WHERE id=$1`, e)
			case "meter":
				e := f.admit(t, now)
				l, a := f.physical(t, e, 1, f.end(), "execution")
				f.meters(t, l, a, "execution", f.end().Add(time.Hour), 1, 2, 3)
			case "leased-infinity":
				e := f.admit(t, now)
				l, _ := f.physical(t, e, 1, f.end(), "execution")
				f.exec(t, `UPDATE functions_job_leases SET leased_at='infinity' WHERE id=$1`, l)
			case "charge":
				id := f.charge(t, "known")
				f.exec(t, `UPDATE functions_objects SET storage_charged_at=clock_timestamp()+interval '1 hour' WHERE id=$1`, id)
			case "broker":
				e := f.admit(t, now)
				_, a := f.physical(t, e, 1, f.end(), "execution")
				f.exec(t, `INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state,created_at) VALUES($1,'development',$2,$3,$4,'database','get','fixture',repeat('a',64),'pending',clock_timestamp()+interval '1 hour')`, f.p.ProjectID, e, a, uuid.New())
			}
			if e := core.NewRunner(f.db).Run(context.Background(), []core.Migration{fm.AnalyticsExtension}); e == nil {
				t.Fatal("unsafe legacy clock fabricated forward coverage")
			}
			var clean bool
			if e := f.db.QueryRow(`SELECT to_regclass('functions_analytics_events') IS NULL AND NOT EXISTS(SELECT 1 FROM schema_migrations WHERE name='functions_008_analytics_events')`).Scan(&clean); e != nil || !clean {
				t.Fatal("partial failed clock upgrade", e)
			}
		})
	}
}

func TestAnalyticsLegacyPhysicalFinishCannotInventMissingTypedSamples(t *testing.T) {
	f := setup(t, false)
	execution := f.admit(t, f.end())
	lease, attempt := f.physical(t, execution, 1, f.end(), "execution")
	f.meters(t, lease, attempt, "execution", f.end(), 10, 20, 30)
	f.install(t)
	f.exec(t, `UPDATE functions_job_leases SET finished_at=clock_timestamp(),state='failed' WHERE id=$1`, lease)
	to := f.end()
	if _, e := f.s.Metrics(context.Background(), f.p, Options{From: &f.covered, To: &to}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy marker was treated as observed typed history", e)
	}
}
func TestAnalyticsObserverInstallationBlocksWriterUntilCoverageCommits(t *testing.T) {
	f := setup(t, false)
	tx, e := f.db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(fm.AnalyticsExtension.SQL); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`INSERT INTO schema_migrations(name) VALUES('functions_008_analytics_events')`); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() {
		_, e := f.db.Exec(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,created_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 minute',clock_timestamp())`, f.p.ProjectID, f.function, f.deployment)
		done <- e
	}()
	select {
	case e := <-done:
		t.Fatal("writer escaped installation lock", e)
	case <-time.After(30 * time.Millisecond):
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	var coverage time.Time
	f.db.QueryRow(`SELECT covered_from FROM functions_analytics_coverage`).Scan(&coverage)
	to := f.end()
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &coverage, To: &to})
	if e != nil || u.ExecutionCount != 1 {
		t.Fatal("installation coverage gap", u, e)
	}
}
func TestAnalyticsBoundedRetentionFloorAndRecentSamples(t *testing.T) {
	f := setup(t, true)
	now := f.end()
	start := now.Add(-60 * 24 * time.Hour)
	f.exec(t, `UPDATE functions_analytics_coverage SET covered_from=$1,retention_floor=$1`, start)
	for _, days := range []int{40, 39, 31} {
		at := now.Add(-time.Duration(days) * 24 * time.Hour)
		f.exec(t, `SELECT functions_impl008_emit('cpu_ms',$1,$2,'development',$3,$4,7,'execution',NULL)`, uuid.New(), f.p.ProjectID, f.function, at)
	}
	n, e := f.s.Prune(context.Background(), 1)
	if e != nil || n != 1 {
		t.Fatal("unbounded/failed prune", n, e)
	}
	var left int
	f.db.QueryRow(`SELECT count(*) FROM functions_analytics_events WHERE occurred_at<clock_timestamp()-interval '32 days'`).Scan(&left)
	if left != 1 {
		t.Fatal("batch bound", left)
	}
	from, to := now.Add(-40*24*time.Hour), now.Add(-39*24*time.Hour)
	if _, e = f.s.Usage(context.Background(), f.p, Options{From: &from, To: &to}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("lost coverage fabricated", e)
	}
	if n, e = f.s.Prune(context.Background(), 1); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	from = now.Add(-31*24*time.Hour - time.Minute)
	to = now.Add(-30 * 24 * time.Hour)
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &from, To: &to})
	if e != nil || u.CPUMS != 7 {
		t.Fatal("31day sample lost with30day raw", u, e)
	}
}
func TestAnalyticsDumpRestorePreservesExactSamplesCoverageAndObservers(t *testing.T) {
	f := setup(t, true)
	f.admit(t, f.end())
	to := f.end()
	before, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil {
		t.Fatal(e)
	}
	// The owned source fixture remains quiescent through this snapshot/restore.
	// This proves DB backup fidelity, not Production RPO or lost-WAL recovery.
	dump, e := testutil.Command("pg_dump", "-h", f.socket, "-d", "postgres", "--no-owner", "--no-privileges").Output()
	if e != nil {
		t.Fatal(e)
	}
	if out, e := testutil.Command("createdb", "-h", f.socket, "analytics_restore").CombinedOutput(); e != nil {
		t.Fatalf("create owned restore: %v %s", e, out)
	}
	command := testutil.Command("psql", "-h", f.socket, "-d", "analytics_restore", "-v", "ON_ERROR_STOP=1")
	command.Stdin = bytes.NewReader(dump)
	if out, e := command.CombinedOutput(); e != nil {
		t.Fatalf("owned restore: %v %s", e, out)
	}
	account, e := user.Current()
	if e != nil {
		t.Fatal(e)
	}
	dsn := "postgresql:///analytics_restore?" + url.Values{"host": {f.socket}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}, "password": {"functions-disposable-trust-fixture"}}.Encode()
	db, e := database.Connect(dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	restored := f
	restored.db = db
	restored.s = &Store{DB: db.DB}
	after, e := restored.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || after != before {
		t.Fatal("restore changed exact observations", after, e)
	}
	var coverage time.Time
	if e = db.QueryRow(`SELECT covered_from FROM functions_analytics_coverage`).Scan(&coverage); e != nil || !coverage.Equal(f.covered) {
		t.Fatal("restore lost coverage", e)
	}
	restored.admit(t, restored.end())
	end := restored.end()
	next, e := restored.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &end})
	if e != nil || next.ExecutionCount != 2 {
		t.Fatal("restored observers inactive", next, e)
	}
}
