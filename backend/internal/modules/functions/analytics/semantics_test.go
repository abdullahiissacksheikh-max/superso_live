package analytics

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
)

func (f fixture) charge(t *testing.T, attribution string) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	tx, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	sc := accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}
	ledger := accounting.Ledger{}
	hold, e := ledger.ReserveDirect(ctx, tx, sc, 17)
	if e != nil {
		t.Fatal(e)
	}
	id := uuid.New()
	o := accounting.Object{ID: id, Kind: "source", SHA256: strings.ReplaceAll(id.String(), "-", "") + strings.ReplaceAll(id.String(), "-", ""), StorageKey: "synthetic-not-real-custody/" + id.String(), SizeBytes: 17, State: "verified"}
	if e = ledger.InsertUncharged(ctx, tx, sc, o); e != nil {
		t.Fatal(e)
	}
	if e = ledger.ChargeDirect(ctx, tx, hold, id); e != nil {
		t.Fatal(e)
	}
	// The exact native source-upload ordering charges BEFORE the reference row.
	if attribution != "none" {
		if _, e = tx.Exec(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated')`, f.p.ProjectID, f.function, id); e != nil {
			t.Fatal(e)
		}
	}
	if attribution == "ambiguous" {
		var other uuid.UUID
		if e = tx.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT project_id,environment,'other',runtime_id,'draft' FROM functions_functions WHERE id=$1 RETURNING id`, f.function).Scan(&other); e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated')`, f.p.ProjectID, other, id); e != nil {
			t.Fatal(e)
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	return id
}
func TestAnalyticsDeferredStorageAttributionAndNoRefundedHistory(t *testing.T) {
	for _, attribution := range []string{"known", "none", "ambiguous"} {
		t.Run(attribution, func(t *testing.T) {
			f := setup(t, true)
			id := f.charge(t, attribution)
			to := f.end()
			u, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
			if e != nil || u.StorageBytes != 17 {
				t.Fatal("project charge", u, e)
			}
			filtered, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to, FunctionID: &f.function})
			if attribution == "known" {
				if e != nil || filtered.StorageBytes != 17 {
					t.Fatal("deferred reference missing", filtered, e)
				}
			} else if !errors.Is(e, ErrUnavailable) {
				t.Fatal("unknown function attribution fabricated", e)
			}
			f.exec(t, `UPDATE functions_objects SET storage_charge_state='released',storage_released_at=clock_timestamp(),storage_release_evidence_sha256=repeat('a',64) WHERE id=$1`, id)
			to = f.end()
			u, e = f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
			if e != nil || u.StorageBytes != 17 {
				t.Fatal("historical charge refunded", u, e)
			}
			var count int
			f.db.QueryRow(`SELECT count(*) FROM functions_analytics_events WHERE kind='storage_charge' AND source_id=$1`, id).Scan(&count)
			if count != 1 {
				t.Fatal("duplicate charge event")
			}
		})
	}
}
func TestAnalyticsBrokerCountsInitiationOnceAndPreservesRawDeletion(t *testing.T) {
	f := setup(t, true)
	execution := f.admit(t, f.end())
	lease, attempt := f.physical(t, execution, 1, f.end(), "execution")
	f.meters(t, lease, attempt, "execution", f.end(), 10, 20, 30)
	id := f.id(t, `INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state) VALUES($1,'development',$2,$3,$4,'database','get','fixture',repeat('a',64),'pending') RETURNING id`, f.p.ProjectID, execution, attempt, uuid.New())
	for _, state := range []string{"succeeded", "failed", "uncertain"} {
		f.exec(t, `UPDATE functions_service_operations SET state=$2 WHERE id=$1`, id, state)
	}
	to := f.end()
	before, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || before.BrokerCalls != 1 || before.CPUMS != 20 {
		t.Fatal(before, e)
	}
	f.exec(t, `DELETE FROM functions_usage_records WHERE lease_id=$1`, lease)
	f.exec(t, `DELETE FROM functions_service_operations WHERE id=$1`, id)
	after, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || after != before {
		t.Fatal("raw deletion lost exact typed counts", after, e)
	}
	if _, e = f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,attempt_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,'cpu_ms',20,clock_timestamp(),$3)`, f.p.ProjectID, attempt, lease); e == nil {
		t.Fatal("retained005marker allowed duplicate after raw deletion")
	}
	f.exec(t, `DELETE FROM functions_job_leases WHERE id=$1`, lease)
	f.exec(t, `DELETE FROM functions_jobs WHERE execution_id=$1`, execution)
	f.exec(t, `DELETE FROM functions_attempts WHERE execution_id=$1`, execution)
	f.exec(t, `DELETE FROM functions_executions WHERE id=$1`, execution)
	after, e = f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || after != before {
		t.Fatal("raw execution/physical deletion lost typed evidence", after, e)
	}
}
func TestAnalyticsUnknownPhysicalIsUnavailableNotNullAndScopeIsNative(t *testing.T) {
	f := setup(t, true)
	execution := f.admit(t, f.end())
	lease, _ := f.physical(t, execution, 1, f.end(), "execution")
	f.exec(t, `UPDATE functions_job_leases SET finished_at=clock_timestamp(),state='failed' WHERE id=$1`, lease)
	to := f.end()
	if _, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("unknown usage fabricated", e)
	}
	if _, e := f.s.Metrics(context.Background(), f.p, Options{From: &f.covered, To: &to}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("unknown latency null/zero", e)
	}
	for _, p := range []Principal{{ProjectID: f.p.ProjectID, DeveloperID: uuid.New()}, {ProjectID: uuid.New(), DeveloperID: f.p.DeveloperID}} {
		if _, e := f.s.Usage(context.Background(), p, Options{From: &f.covered, To: &to}); !errors.Is(e, ErrNotFound) {
			t.Fatal("foreign owner project leak", e)
		}
	}
	foreign := uuid.New()
	if _, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to, FunctionID: &foreign}); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign function leak", e)
	}
}
func TestAnalyticsQueriesFreshCommitsAndIdempotentConcurrentEvents(t *testing.T) {
	f := setup(t, true)
	at := f.end()
	id := f.admit(t, at)
	to := f.end()
	first, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || first.ExecutionCount != 1 {
		t.Fatal(first, e)
	}
	f.admit(t, f.end())
	to = f.end()
	second, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || second.ExecutionCount != 2 {
		t.Fatal("stale cache", second, e)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := f.db.Exec(`SELECT functions_impl008_emit('execution_admitted',$1,$2,'development',$3,$4,1,NULL,NULL)`, id, f.p.ProjectID, f.function, at)
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	var count int
	f.db.QueryRow(`SELECT count(*) FROM functions_analytics_events WHERE kind='execution_admitted' AND source_id=$1`, id).Scan(&count)
	if count != 1 {
		t.Fatal("concurrent event duplication")
	}
	if _, e = f.db.Exec(`SELECT functions_impl008_emit('execution_admitted',$1,$2,'development',$3,$4,2,NULL,NULL)`, id, f.p.ProjectID, f.function, at); e == nil {
		t.Fatal("conflicting immutable event accepted")
	}
}

func TestAnalyticsSyntheticHistoricalGridQuantileAnd31DayBounds(t *testing.T) {
	f := setup(t, true)
	now := f.end()
	start := now.Add(-time.Hour).Truncate(time.Hour)
	coverage := now.Add(-32 * 24 * time.Hour)
	f.exec(t, `UPDATE functions_analytics_coverage SET covered_from=$1,retention_floor=$1`, coverage)
	// Explicit synthetic event-time fixture, not a claim of historical backfill.
	at := start.Add(time.Microsecond)
	f.exec(t, `SELECT functions_impl008_emit('cpu_ms',$1,$2,'development',$3,$4,7,'execution',NULL)`, uuid.New(), f.p.ProjectID, f.function, at)
	from, to := at.Add(-time.Nanosecond), at.Add(time.Nanosecond)
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &from, To: &to})
	if e != nil || u.CPUMS != 7 || !u.From.Equal(from) || !u.To.Equal(to) {
		t.Fatal("nanosecond closed-open inclusion", u, e)
	}
	from = at.Add(time.Nanosecond)
	to = at.Add(time.Microsecond)
	u, e = f.s.Usage(context.Background(), f.p, Options{From: &from, To: &to})
	if e != nil || u.CPUMS != 0 {
		t.Fatal("microsecond rounding leak", u, e)
	}
	for n := int64(1); n <= 20; n++ {
		f.exec(t, `SELECT functions_impl008_emit('duration_ms',$1,$2,'development',$3,$4,$5,'execution',NULL)`, uuid.New(), f.p.ProjectID, f.function, at, n)
	}
	from = start
	to = start.Add(time.Hour)
	m, e := f.s.Metrics(context.Background(), f.p, Options{From: &from, To: &to})
	if e != nil || len(m.Buckets) != 1 || m.Buckets[0].DurationP95MS == nil || *m.Buckets[0].DurationP95MS != 19 || m.Buckets[0].QueueP95MS != nil {
		t.Fatal("nearest rank/no-observations", m, e)
	}
	wideFrom := now.Add(-31 * 24 * time.Hour)
	m, e = f.s.Metrics(context.Background(), f.p, Options{From: &wideFrom, To: &now})
	if e != nil || len(m.Buckets) > 745 || len(m.Buckets) < 744 {
		t.Fatal("31day hour bound", len(m.Buckets), e)
	}
	if _, e = f.db.Exec(`SELECT functions_impl008_emit('cpu_ms',$1,$2,'development',$3,$4,-1,'execution',NULL)`, uuid.New(), f.p.ProjectID, f.function, at); e == nil {
		t.Fatal("negative native quantity clamped")
	}
}

func TestAnalyticsNativeWrongParentAndUTCSessionCannotDistortSamples(t *testing.T) {
	f := setup(t, true)
	execution := f.admit(t, f.end())
	lease, attempt := f.physical(t, execution, 1, f.end(), "execution")
	if _, e := f.db.Exec(`INSERT INTO functions_usage_records(project_id,environment,attempt_id,build_id,meter,quantity,occurred_at,lease_id) VALUES($1,'development',$2,$3,'cpu_ms',9,clock_timestamp(),$4)`, f.p.ProjectID, attempt, f.build, lease); e == nil {
		t.Fatal("wrong physical parent counted")
	}
	f.meters(t, lease, attempt, "execution", f.end(), 11, 12, 13)
	f.db.SetMaxOpenConns(1)
	f.exec(t, `SET TIME ZONE 'Pacific/Auckland'`)
	to := f.end()
	m, e := f.s.Metrics(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || len(m.Buckets) != 1 || m.Buckets[0].At.Location() != time.UTC || m.Buckets[0].DurationP95MS == nil || *m.Buckets[0].DurationP95MS != 11 {
		t.Fatal("nonUTC session distorted hour", m, e)
	}
}
