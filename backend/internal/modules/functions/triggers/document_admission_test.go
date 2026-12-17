package triggers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/orchestration"
)

func TestDocumentProfileNarrowAndOptIn(t *testing.T) {
	kind := documentCreatedType
	id := uuid.New()
	tr := Trigger{Type: "event", Enabled: true, Environment: "development", ID: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), Revision: 1, EventType: &kind}
	event := Event{Type: kind, EventID: uuid.New(), SchemaVersion: 1, OccurredAt: time.Now(), ResourceID: &id}
	if !ValidDocumentTrigger(tr, nil) || !ValidDocumentTrigger(tr, &event) {
		t.Fatal("valid source denied")
	}
	for _, mutate := range []func(*Trigger, *Event){
		func(t *Trigger, e *Event) { t.Environment = "production" },
		func(t *Trigger, e *Event) { t.Enabled = false },
		func(t *Trigger, e *Event) { t.ResourceFilter = &kind },
		func(t *Trigger, e *Event) { t.InputTemplate = []byte("{}") },
		func(t *Trigger, e *Event) { t.HTTPSecretVersionID = &id },
		func(t *Trigger, e *Event) { e.OriginExecutionID = &id },
		func(t *Trigger, e *Event) { e.PayloadObjectID = &id },
		func(t *Trigger, e *Event) { e.Depth = 1 },
		func(t *Trigger, e *Event) { e.Type = "database.document.deleted" },
		func(t *Trigger, e *Event) { e.SchemaVersion = 2 },
		func(t *Trigger, e *Event) { e.ResourceID = nil },
	} {
		changed, src := tr, event
		mutate(&changed, &src)
		if ValidDocumentTrigger(changed, &src) {
			t.Fatal("unsupported producer accepted")
		}
	}
	db := new(sql.DB)
	store := &Store{DB: db, Admission: &NativeAdmission{DB: db}, Qualifier: simulatedQualifier{}}
	if _, e := store.PendingDocuments(context.Background(), 5); e == nil {
		t.Fatal("schedule-only store selected events")
	}
	if e := store.qualified(context.Background(), nil, tr, nil, &event); e == nil {
		t.Fatal("schedule-only store enabled an event")
	}
}

// Exercise the commit boundary with a deferred SQL rejection. The simulated
// pre-011 service creates a real graph which must be absent after rollback.
func TestDocumentDeferredFailureDoesNotReportSuccess(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	kind := documentCreatedType
	tr, err := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "test", Type: "event", Enabled: true, EventType: &kind})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	resource := uuid.New()
	if e := orchestration.AppendOutbox(ctx, tx, orchestration.Event{EventID: uuid.New(), ProjectID: f.p.ProjectID, Environment: "development", Type: kind, ResourceID: &resource, SchemaVersion: 1}); e != nil {
		t.Fatal(e)
	}
	if e := tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if _, e := (&orchestration.Scheduler{DB: f.s.DB}).DispatchOutbox(ctx, 1); e != nil {
		t.Fatal(e)
	}
	id := f.id("SELECT id FROM functions_deliveries WHERE trigger_id=$1", tr.ID)
	if _, e := f.s.DB.Exec(`CREATE FUNCTION reject_final_fixture() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture denied'; END $$;
 CREATE CONSTRAINT TRIGGER reject_final_fixture AFTER UPDATE ON functions_deliveries DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION reject_final_fixture()`); e != nil {
		t.Fatal(e)
	}
	if ok, e := f.s.ConsumeDelivery(ctx, id); e == nil || ok {
		t.Fatal("deferred failure counted", ok, e)
	}
	var pending bool
	if e := f.s.DB.QueryRow("SELECT state='pending' AND execution_id IS NULL AND NOT EXISTS (SELECT FROM functions_executions) FROM functions_deliveries WHERE id=$1", id).Scan(&pending); e != nil || !pending {
		t.Fatal("partial admission", e)
	}
}
