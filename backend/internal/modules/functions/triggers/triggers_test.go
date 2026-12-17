package triggers

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	keys "superso.io/core/internal/modules/apikey/migrations"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/execution"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/orchestration"
	project "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	t               *testing.T
	s               *Store
	p               Principal
	fid, deployment uuid.UUID
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append(append([]core.Migration{}, admin.All...), project.All...), keys.All...), fn.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	f := &fixture{t: t, s: &Store{DB: db.DB}}
	f.s.Cursors, _ = cursor.New(bytes.Repeat([]byte{7}, 32))
	f.p.DeveloperID = f.id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('trigger@example.invalid','fixture','Trigger','trigger-fixture') RETURNING id`)
	f.p.ProjectID = f.id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Trigger','trigger-fixture') RETURNING id`, f.p.DeveloperID)
	runtime := f.id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('trigger-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','disabled','node') RETURNING id`)
	f.fid = f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state,enabled) VALUES($1,'development','trigger-fixture',$2,'enabled',true) RETURNING id`, f.p.ProjectID, runtime)
	object := f.id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','synthetic-only',repeat('2',64),0,'verified') RETURNING id`, f.p.ProjectID)
	source := f.id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.p.ProjectID, f.fid, object)
	build := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, f.p.ProjectID, f.fid, source, runtime)
	version := f.id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.p.ProjectID, f.fid, build, runtime, object)
	config := f.id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('3',64)) RETURNING id`, f.p.ProjectID, f.fid)
	f.deployment = f.id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) VALUES($1,'development',$2,$3,$4,'active') RETURNING id`, f.p.ProjectID, f.fid, version, config)
	return f
}
func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, e := f.s.DB.Exec(q, args...); e != nil {
		f.t.Fatal(e)
	}
}
func (f *fixture) id(q string, args ...any) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	if e := f.s.DB.QueryRow(q, args...).Scan(&id); e != nil {
		f.t.Fatal(e)
	}
	return id
}
func ptr[T any](v T) *T { return &v }

// SIMULATED qualification/admission: no runtime, source, provider or custody.
// Fixture SQL only proves this service's atomic linkage/locking requirements.
type simulatedQualifier struct{}

func (simulatedQualifier) Check(context.Context, *sql.Tx, Trigger, *Schedule, *Event) error {
	return nil
}

type simulatedAdmission struct {
	deployment uuid.UUID
	fail       bool
}

func (a simulatedAdmission) Admit(ctx context.Context, tx *sql.Tx, r AdmissionRequest) (execution.Execution, error) {
	var out execution.Execution
	e := tx.QueryRowContext(ctx, `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,created_at,updated_at) VALUES($1,$2,$3,$4,'trigger','queued',clock_timestamp()+interval '30 seconds',clock_timestamp(),clock_timestamp()) RETURNING id`, r.Trigger.ProjectID, r.Trigger.Environment, r.Trigger.FunctionID, a.deployment).Scan(&out.ID)
	if e != nil {
		return out, e
	}
	if a.fail {
		return out, ErrUnavailable
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at,created_at,updated_at) VALUES($1,$2,'execution',$3,$4,'queued',clock_timestamp(),clock_timestamp()+interval '30 seconds',clock_timestamp(),clock_timestamp())`, r.Trigger.ProjectID, r.Trigger.Environment, r.Trigger.FunctionID, out.ID); e != nil {
		return out, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at,created_at,updated_at) VALUES($1,$2,$3,'execution','{}',clock_timestamp()+interval '30 seconds',clock_timestamp(),clock_timestamp())`, r.Trigger.ProjectID, r.Trigger.Environment, out.ID)
	return out, e
}
func (f *fixture) simulate() {
	f.s.Qualifier = simulatedQualifier{}
	f.s.Admission = simulatedAdmission{deployment: f.deployment}
}
func TestMetadataQualificationReplayCASAndAncestry(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	r := Create{Name: "event", Type: "event", EventType: ptr("database.document.updated")}
	key := uuid.New()
	a, e := f.s.CreateTrigger(ctx, f.p, f.fid, key, r)
	if e != nil || a.Enabled {
		t.Fatal(a, e)
	}
	again, e := f.s.CreateTrigger(ctx, f.p, f.fid, key, r)
	if e != nil || again.ID != a.ID {
		t.Fatal(e)
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, a.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("enabled without qualification", e)
	}
	f.simulate()
	a, e = f.s.UpdateTrigger(ctx, f.p, f.fid, a.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)})
	if e != nil || !a.Enabled || a.Revision != 2 {
		t.Fatal(a, e)
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, a.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(false)}); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e = f.s.GetTrigger(ctx, wrong, f.fid, a.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	f.exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.p.ProjectID)
	if _, e = f.s.DeleteTrigger(ctx, f.p, f.fid, a.ID, uuid.New()); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
}
func TestScheduleCASAtomicOccurrenceOverlapAndFailedAdmission(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tgr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "minute", Type: "schedule"})
	if e != nil {
		t.Fatal(e)
	}
	req := SchedulePut{"* * * * *", "UTC", "skip", "coalesce_latest", 0}
	schedule, e := f.s.PutSchedule(ctx, f.p, f.fid, tgr.ID, uuid.New(), req)
	if e != nil || schedule.Revision != 1 {
		t.Fatal(schedule, e)
	}
	if _, e = f.s.PutSchedule(ctx, f.p, f.fid, tgr.ID, uuid.New(), req); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	f.simulate()
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, tgr.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); e != nil {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp()) WHERE id=$1`, schedule.ID)
	var wg sync.WaitGroup
	results := make(chan bool, 6)
	errs := make(chan error, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, e := f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, tgr.ID)
			results <- ok
			errs <- e
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	count := 0
	for ok := range results {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate occurrence", count)
	}
	// Distinct later physical minute is skipped while prior schedule work is live.
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp())-interval '1 minute' WHERE id=$1`, schedule.ID)
	if _, e = f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, tgr.ID); e != nil {
		t.Fatal(e)
	}
	var executions int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&executions)
	if executions != 1 {
		t.Fatal("overlap admitted", executions)
	}
	// A new trigger with a failing hook must leave no delivery or cursor advance.
	second, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "failed", Type: "schedule"})
	if e != nil {
		t.Fatal(e)
	}
	secondSchedule, e := f.s.PutSchedule(ctx, f.p, f.fid, second.ID, uuid.New(), req)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, second.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); e != nil {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp()) WHERE id=$1`, secondSchedule.ID)
	f.s.Admission = simulatedAdmission{deployment: f.deployment, fail: true}
	if _, e = f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, second.ID); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	var deliveries int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deliveries WHERE trigger_id=$1`, second.ID).Scan(&deliveries)
	if deliveries != 0 {
		t.Fatal("failed admission committed partial delivery")
	}
}
func TestExistingOutboxDeliveryDedupAndDisableSuppression(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	typ := "database.document.updated"
	tgr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "events", Type: "event", Enabled: true, EventType: &typ})
	if e != nil {
		t.Fatal(e)
	}
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	event := orchestration.Event{EventID: uuid.New(), ProjectID: f.p.ProjectID, Environment: "development", Type: typ, SchemaVersion: 1}
	if e = orchestration.AppendOutbox(ctx, tx, event); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	scheduler := orchestration.Scheduler{DB: f.s.DB}
	if _, e = scheduler.DispatchOutbox(ctx, 10); e != nil {
		t.Fatal(e)
	}
	id := f.id(`SELECT id FROM functions_deliveries WHERE trigger_id=$1`, tgr.ID)
	if ok, e := f.s.ConsumeDelivery(ctx, id); e != nil || !ok {
		t.Fatal(ok, e)
	}
	if ok, e := f.s.ConsumeDelivery(ctx, id); e != nil || ok {
		t.Fatal(ok, e)
	}
	second := f.id(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,state,trigger_revision,trigger_snapshot) VALUES($1,'development',$2,$3,repeat('0',64),'pending',1,'{}') RETURNING id`, f.p.ProjectID, tgr.ID, uuid.New())
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, tgr.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(false)}); e != nil {
		t.Fatal(e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_deliveries WHERE id=$1`, second).Scan(&state)
	if state != "skipped" {
		t.Fatal(state)
	}
	if ack, e := f.s.DeleteTrigger(ctx, f.p, f.fid, tgr.ID, uuid.New()); e != nil || !ack.Accepted {
		t.Fatal(ack, e)
	}
	if history, e := f.s.ListDeliveries(ctx, f.p, f.fid, tgr.ID, ListOptions{Limit: 100}); e != nil || len(history.Items) != 2 {
		t.Fatal("deleted trigger delivery audit unavailable", history, e)
	}
}
func TestCronUTCLeapDSTAndBounds(t *testing.T) {
	ctx := context.Background()
	for _, bad := range []string{"* * * * * *", "@every 1s", "60 * * * *", "*/0 * * * *", "0 0 31 2 *", ""} {
		c, e := parseCron(bad)
		if e == nil {
			_, e = c.next(ctx, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.UTC)
		}
		if e == nil {
			t.Fatal("invalid cron accepted", bad)
		}
	}
	c, e := parseCron("0 0 29 2 *")
	if e != nil {
		t.Fatal(e)
	}
	next, e := c.next(ctx, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.UTC)
	if e != nil || !next.Equal(time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)) {
		t.Fatal(next, e)
	}
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	c, _ = parseCron("30 1 * * *")
	a, e := c.next(ctx, time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC), loc)
	if e != nil {
		t.Fatal(e)
	}
	b, e := c.next(ctx, a, loc)
	if e != nil || b.Sub(a) != time.Hour {
		t.Fatal("distinct fallback instants", a, b, e)
	}
	if _, _, e = validateSchedule(SchedulePut{"* * * * *", "Local", "skip", "coalesce_latest", 0}); e == nil {
		t.Fatal("hostlocaltimezone accepted")
	}
}

func TestPaginationPurposeScopeAndTemplateRedaction(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for _, name := range []string{"a", "b", "c"} {
		if _, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: name, Type: "event", EventType: ptr("database.document.updated"), InputTemplate: []byte(`{"synthetic":"DO_NOT_AUDIT_TEMPLATE"}`)}); e != nil {
			t.Fatal(e)
		}
	}
	page, e := f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Limit: 1})
	if e != nil || !page.Page.HasMore || page.Page.NextCursor == nil || len(page.Items) != 1 {
		t.Fatal(page, e)
	}
	next, e := f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Limit: 100, Cursor: *page.Page.NextCursor})
	if e != nil || len(next.Items) != 2 {
		t.Fatal(next, e)
	}
	if _, e = f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Limit: 1, Cursor: *page.Page.NextCursor, Search: "other"}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e = f.s.ListTriggers(ctx, wrong, f.fid, ListOptions{Limit: 1, Cursor: *page.Page.NextCursor}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	var leaked bool
	if e = f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM functions_audit WHERE metadata::text LIKE '%DO_NOT_AUDIT_TEMPLATE%')`).Scan(&leaked); e != nil || leaked {
		t.Fatal("template audit leakage", e)
	}
}
func TestMisfireSkipsOldAndCoalescesLatest(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	tgr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "coalesce", Type: "schedule"})
	if e != nil {
		t.Fatal(e)
	}
	schedule, e := f.s.PutSchedule(ctx, f.p, f.fid, tgr.ID, uuid.New(), SchedulePut{"* * * * *", "UTC", "skip", "coalesce_latest", 0})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, tgr.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); e != nil {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp())-interval '1 hour' WHERE id=$1`, schedule.ID)
	if _, e = f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, tgr.ID); e != nil {
		t.Fatal(e)
	}
	var skipped, admitted int
	f.s.DB.QueryRow(`SELECT count(*) FILTER (WHERE state='skipped'),count(*) FILTER (WHERE state='admitted') FROM functions_deliveries WHERE trigger_id=$1`, tgr.ID).Scan(&skipped, &admitted)
	if skipped != 1 || admitted != 1 {
		t.Fatal(skipped, admitted)
	}
	// Another scheduler trigger with an independently pinned earlier live run must
	// skip its current physical occurrence rather than rely on event-ID dedupe.
	other, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "overlap", Type: "schedule"})
	if e != nil {
		t.Fatal(e)
	}
	second, e := f.s.PutSchedule(ctx, f.p, f.fid, other.ID, uuid.New(), SchedulePut{"* * * * *", "UTC", "skip", "coalesce_latest", 0})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, other.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); e != nil {
		t.Fatal(e)
	}
	existing := f.id(`SELECT execution_id FROM functions_deliveries WHERE state='admitted' LIMIT 1`)
	f.exec(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,state,execution_id,trigger_revision,trigger_snapshot) VALUES($1,'development',$2,$3,repeat('1',64),'admitted',$4,2,'{}')`, f.p.ProjectID, other.ID, uuid.New(), existing)
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp()) WHERE id=$1`, second.ID)
	if _, e = f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, other.ID); e != nil {
		t.Fatal(e)
	}
	var overlap int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deliveries WHERE trigger_id=$1 AND reason='overlap'`, other.ID).Scan(&overlap)
	if overlap != 1 {
		t.Fatal("overlap guard not exercised", overlap)
	}
}
func TestOutboxRecursiveOriginAndDeliveryAge(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	typ := "database.document.updated"
	tgr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "recursive", Type: "event", Enabled: true, EventType: &typ})
	if e != nil {
		t.Fatal(e)
	}
	eventDelivery := func(origin *uuid.UUID) uuid.UUID {
		t.Helper()
		tx, e := f.s.DB.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		event := orchestration.Event{EventID: uuid.New(), ProjectID: f.p.ProjectID, Environment: "development", Type: typ, SchemaVersion: 1, OriginExecutionID: origin, Depth: 1}
		if e = orchestration.AppendOutbox(ctx, tx, event); e != nil {
			t.Fatal(e)
		}
		if e = tx.Commit(); e != nil {
			t.Fatal(e)
		}
		if _, e = (&orchestration.Scheduler{DB: f.s.DB}).DispatchOutbox(ctx, 10); e != nil {
			t.Fatal(e)
		}
		return f.id(`SELECT id FROM functions_deliveries WHERE event_id=$1 AND trigger_id=$2`, event.EventID, tgr.ID)
	}
	first := eventDelivery(nil)
	if _, e = f.s.ConsumeDelivery(ctx, first); e != nil {
		t.Fatal(e)
	}
	origin := f.id(`SELECT execution_id FROM functions_deliveries WHERE id=$1`, first)
	recursive := eventDelivery(&origin)
	if ok, e := f.s.ConsumeDelivery(ctx, recursive); e != nil || ok {
		t.Fatal(ok, e)
	}
	var reason string
	f.s.DB.QueryRow(`SELECT reason FROM functions_deliveries WHERE id=$1`, recursive).Scan(&reason)
	if reason != "recursive_origin" {
		t.Fatal(reason)
	}
	expired := eventDelivery(nil)
	f.exec(`UPDATE functions_deliveries SET created_at=clock_timestamp()-interval '25 hours' WHERE id=$1`, expired)
	if _, e = f.s.ConsumeDelivery(ctx, expired); e != nil {
		t.Fatal(e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_deliveries WHERE id=$1`, expired).Scan(&state)
	if state != "dead_letter" {
		t.Fatal(state)
	}
}

func TestDeliveryAdmissionRetryRollsBackPartialWritesAndDeadLettersAtFive(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	typ := "database.document.updated"
	tgr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "retry", Type: "event", Enabled: true, EventType: &typ})
	if e != nil {
		t.Fatal(e)
	}
	event := orchestration.Event{EventID: uuid.New(), ProjectID: f.p.ProjectID, Environment: "development", Type: typ, SchemaVersion: 1}
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = orchestration.AppendOutbox(ctx, tx, event); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if _, e = (&orchestration.Scheduler{DB: f.s.DB}).DispatchOutbox(ctx, 10); e != nil {
		t.Fatal(e)
	}
	id := f.id(`SELECT id FROM functions_deliveries WHERE trigger_id=$1`, tgr.ID)
	f.s.Admission = simulatedAdmission{deployment: f.deployment, fail: true}
	for i := 0; i < 5; i++ {
		if _, e = f.s.ConsumeDelivery(ctx, id); !errors.Is(e, ErrUnavailable) {
			t.Fatal(e)
		}
		if i == 0 {
			if ok, e := f.s.ConsumeDelivery(ctx, id); e != nil || ok {
				t.Fatal("backoff ignored", ok, e)
			}
		}
		f.exec(`UPDATE functions_deliveries SET next_attempt_at=NULL WHERE id=$1`, id)
	}
	var executions, attempts, letters int
	var state string
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&executions)
	f.s.DB.QueryRow(`SELECT state,attempts FROM functions_deliveries WHERE id=$1`, id).Scan(&state, &attempts)
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_dead_letters WHERE delivery_id=$1`, id).Scan(&letters)
	if executions != 0 || state != "dead_letter" || attempts != 5 || letters != 1 {
		t.Fatal(executions, state, attempts, letters)
	}
	if ok, e := f.s.ConsumeDelivery(ctx, id); e != nil || ok {
		t.Fatal("dead letter retried", ok, e)
	}
}

func TestCronSpringGapDaySemanticsAndCancellation(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	c, _ := parseCron("30 2 * * *")
	next, e := c.next(context.Background(), time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC), loc)
	want := time.Date(2026, 3, 9, 6, 30, 0, 0, time.UTC)
	if e != nil || !next.Equal(want) {
		t.Fatal("nonexistent local minute ran", next, e)
	}
	c, _ = parseCron("0 0 1 * 1")
	next, e = c.next(context.Background(), time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), time.UTC)
	if e != nil || next.Weekday() != time.Monday || next.Day() != 7 {
		t.Fatal("DOM/DOW OR semantics", next, e)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	c, _ = parseCron("0 0 31 2 *")
	if _, e = c.next(canceled, time.Now(), time.UTC); !errors.Is(e, ErrUnavailable) {
		t.Fatal("cron search ignored cancellation", e)
	}
}
