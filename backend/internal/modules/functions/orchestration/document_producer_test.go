package orchestration_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"superso.io/core/internal/modules/functions/execution"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/triggers"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/database/handler"
	database "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/modules/functions/orchestration"
)

func TestDocumentCreatedIntakeAndReplay(t *testing.T) {
	t.Run("metadata", func(t *testing.T) { documentCreatedIntakeAndReplay(t, false) })
	t.Run("held013", func(t *testing.T) { documentCreatedIntakeAndReplay(t, true) })
}
func documentCreatedIntakeAndReplay(t *testing.T, guard bool) {
	f := setup(t)
	ctx := context.Background()
	if err := core.NewRunner(f.db).Run(ctx, database.All); err != nil {
		t.Fatal(err)
	}
	if err := core.NewRunner(f.db).Run(ctx, authz.Migrations); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := f.db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	check := func(q string, n int) {
		t.Helper()
		var got int
		if err := f.db.QueryRow(q).Scan(&got); err != nil || got != n {
			t.Fatalf("%s got=%d want=%d error=%v", q, got, n, err)
		}
	}
	register := func(name string) {
		exec(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,event_type) VALUES($1,'development',$2,$3,'event',true,1,'database.document.created')`, f.project, f.function, name)
	}
	if guard {
		// Explicit test-only registration on this function-owned cluster.
		var held []core.Migration
		for _, m := range []struct{ name, digest, path string }{
			{fn.TriggerName, fn.TriggerDigest, "../migrations/011_trigger_admission_proof.sql"},
			{fn.HTTPName, fn.HTTPDigest, "../migrations/012_http_admission_proof.sql"},
			{fn.DocumentName, fn.DocumentDigest, "../migrations/013_document_admission_proof.sql"},
		} {
			b, err := os.ReadFile(m.path)
			sum := sha256.Sum256(b)
			if err != nil || hex.EncodeToString(sum[:]) != m.digest {
				t.Fatal("unverified migration", m.name)
			}
			held = append(held, core.Migration{Name: m.name, SQL: string(b)})
		}
		if e := core.NewRunner(f.db).Run(ctx, held); e != nil {
			t.Fatal(e)
		}
	}
	services := service.NewDatabaseServices(f.db)
	p := orchestration.DocumentCreatedProducer{MaxBacklog: 1, MaxFanout: 1}
	if services.EnableDocumentCreatedEvents(orchestration.DocumentCreatedProducer{}) == nil || services.EnableDocumentCreatedEvents(p) != nil || services.EnableDocumentCreatedEvents(p) == nil {
		t.Fatal("startup profile")
	}
	register("first")
	data := map[string]interface{}{"origin": "external", "depth": 0}
	if _, err := services.Document.Create(ctx, f.project, "items", "unknown", data, nil); err == nil {
		t.Fatal("unknown origin accepted")
	}
	create := func(id string) error {
		_, err := service.CreateExternalDocument(ctx, services.Document, f.project, "items", id, data, nil)
		return err
	}
	exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.project)
	if create("fenced") == nil {
		t.Fatal("deletion gate lost")
	}
	exec(`DELETE FROM functions_operations WHERE kind='internal_project_delete'`)
	register("second")
	if create("overfanout") == nil {
		t.Fatal("fanout not enforced")
	}
	exec(`UPDATE functions_triggers SET enabled=false WHERE name='second'`)
	exec(`ALTER TABLE functions_outbox ADD CONSTRAINT reject_fixture CHECK(false)`)
	if create("rolledback") == nil {
		t.Fatal("event insert failed open")
	}
	check("SELECT count(*) FROM db_documents", 0)
	check("SELECT count(*) FROM db_collections", 0)
	check("SELECT count(*) FROM functions_outbox", 0)
	exec(`ALTER TABLE functions_outbox DROP CONSTRAINT reject_fixture`)
	// Exercise the real dashboard handler after the normal authentication boundary.
	app := fiber.New()
	app.Post("/:projectId/:collection", func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.NewString()); return c.Next() }, handler.NewDocumentHandler(services.Document).CreateDocument)
	req := httptest.NewRequest("POST", "/"+f.project.String()+"/items", strings.NewReader(`{"doc_id":"item","data":{"origin":"spoofed","depth":7}}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("handler status %d", res.StatusCode)
	}
	check(`SELECT count(*) FROM functions_outbox o JOIN db_documents d ON d.id=o.resource_id AND d.project_id=o.project_id WHERE o.environment='development' AND o.event_type='database.document.created' AND o.schema_version=1 AND o.origin_execution_id IS NULL AND o.payload_object_id IS NULL AND o.depth=0 AND o.published_at IS NULL`, 1)
	if create("overbudget") == nil {
		t.Fatal("backlog not enforced")
	}
	check("SELECT count(*) FROM db_documents", 1)
	// Unrelated and causally ambiguous rows must never be published by this profile.
	exec(`INSERT INTO functions_outbox(project_id,environment,event_id,event_type,resource_id,schema_version,occurred_at,depth) SELECT project_id,environment,uuid_generate_v4(),event_type,resource_id,1,clock_timestamp(),1 FROM functions_outbox`)
	exec(`ALTER TABLE functions_deliveries ADD CONSTRAINT fail_delivery CHECK(false)`)
	s := orchestration.Scheduler{DB: f.db.DB}
	exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.project)
	if batch, e := s.DispatchDocumentCreated(ctx, 10); e != nil || batch.Events != 0 || batch.Deliveries != 0 {
		t.Fatal("deletion gate not retained at dispatch")
	}
	exec(`DELETE FROM functions_operations WHERE kind='internal_project_delete'`)
	if _, err = s.DispatchDocumentCreated(ctx, 10); err == nil {
		t.Fatal("dispatch error hidden")
	}
	check("SELECT count(*) FROM functions_outbox WHERE published_at IS NOT NULL", 0)
	exec(`ALTER TABLE functions_deliveries DROP CONSTRAINT fail_delivery`)
	register("late")
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := s.DispatchDocumentCreated(ctx, 10); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	check(`SELECT count(*) FROM functions_deliveries d JOIN functions_triggers t ON t.id=d.trigger_id WHERE t.name='first' AND d.state='pending' AND d.execution_id IS NULL`, 1)
	check("SELECT count(*) FROM functions_deliveries", 1)
	check("SELECT count(*) FROM functions_outbox WHERE published_at IS NOT NULL AND depth=0", 1)
	if batch, e := s.DispatchDocumentCreated(ctx, 10); e != nil || batch.Events != 0 || batch.Deliveries != 0 {
		t.Fatal("replay not idempotent")
	}
	check("SELECT count(*) FROM functions_executions", 0)
	if guard {
		check("SELECT count(*) FROM functions_outbox WHERE document_creation_verified", 1)
		fake := &unapprovedDocument{db: f.db.DB}
		q := &triggers.Store{DB: f.db.DB, Qualifier: fake, Admission: &triggers.NativeAdmission{DB: f.db.DB, Documents: fake}}
		ids, e := q.PendingDocuments(ctx, 10)
		if e != nil || len(ids) != 1 {
			t.Fatal("pending delivery", len(ids), e)
		}
		for attempt := 1; attempt <= 5; attempt++ {
			ok, e := q.ConsumeDelivery(ctx, ids[0])
			if ok || !errors.Is(e, triggers.ErrUnavailable) {
				t.Fatal("approval bypass", attempt, e)
			}
			ids, e = q.PendingDocuments(ctx, 10)
			if e != nil || len(ids) != 0 {
				t.Fatal("retry timing", e)
			}
			if attempt < 5 {
				exec("UPDATE functions_deliveries SET next_attempt_at=clock_timestamp()-interval '1 second'")
				ids, e = q.PendingDocuments(ctx, 10)
				if e != nil || len(ids) != 1 {
					t.Fatal("eligible retry", e)
				}
			}
		}
		check("SELECT count(*) FROM functions_deliveries WHERE state='dead_letter' AND attempts=5", 1)
		check("SELECT count(*) FROM functions_dead_letters", 1)
		check("SELECT count(*) FROM functions_executions", 0)
	}
	// An external request to a project without a matching trigger does not
	// participate in another project's quota, nor leave orphan metadata.
	other := uuid.New()
	exec(`INSERT INTO projects(id,developer_id,name,slug) SELECT $2,developer_id,'Other','other' FROM projects WHERE id=$1`, f.project, other)
	if _, e := service.CreateExternalDocument(ctx, services.Document, other, "items", "item", data, nil); e != nil {
		t.Fatal(e)
	}
	check("SELECT count(*) FROM db_documents", 2)
	check("SELECT count(*) FROM functions_outbox", 2)
	check("SELECT count(*) FROM functions_deliveries", 1)
}

// Deliberately no signed authority. A blocked delivery must exhaust only
// its delivery budget and must never call the execution adapter.
type unapprovedDocument struct{ db *sql.DB }

func (a *unapprovedDocument) DocumentDatabase() *sql.DB { return a.db }
func (a *unapprovedDocument) Check(context.Context, *sql.Tx, triggers.Trigger, *triggers.Schedule, *triggers.Event) error {
	return triggers.ErrUnavailable
}
func (a *unapprovedDocument) Admit(context.Context, *sql.Tx, triggers.AdmissionRequest) (execution.Execution, error) {
	panic("unapproved document")
}
