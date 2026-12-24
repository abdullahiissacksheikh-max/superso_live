package custody

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"strings"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	dm "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/triggers"
	w "superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

type documentQualificationFixture struct {
	db          *sql.DB
	drift, deny bool
}

func (f *documentQualificationFixture) Database() *sql.DB { return f.db }
func (f *documentQualificationFixture) QualifyDocument(ctx context.Context, tx *sql.Tx, p execution.DocumentProof, a execution.DeploymentAuthority, worker bool) error {
	if f.deny || p.Schema != "document.created/1" || p.DeploymentID != a.DeploymentID || p.ResourceID == uuid.Nil {
		return ErrUnavailable
	}
	if !worker && f.drift && p.MAC != "" {
		_, e := tx.ExecContext(ctx, "UPDATE functions_triggers SET revision=revision+1 WHERE id=$1", p.TriggerID)
		return e
	}
	return nil
}

// Real PostgreSQL, outbox, encrypted gateway, signed retained version and
// sealed worker lease. Host qualification and observer decisions are synthetic.
func TestDocumentDeliveryToWorker(t *testing.T) { documentDeliveryToWorker(t, false) }

// The same delivery under the committed-only observer rule: admission must not
// open its new input object inside the creating transaction.
func TestDocumentDeliveryToWorkerCommittedOnlyObserver(t *testing.T) {
	documentDeliveryToWorker(t, true)
}
func documentDeliveryToWorker(t *testing.T, committedOnly bool) {
	ctx := context.Background()
	f, version, _ := assignmentKnownVersion(t)
	db := f.s.DB
	if committedOnly {
		f.policy.committedOnly.Store(db)
	}
	project, fn := f.scope.Principal.ProjectID, f.scope.FunctionID
	if e := core.NewRunner(&database.DB{DB: db}).Run(ctx, dm.All); e != nil {
		t.Fatal(e)
	}
	applyTriggerProofFixture(t, db)
	for _, file := range []string{"012_http_admission_proof.sql", "013_document_admission_proof.sql"} {
		b, e := os.ReadFile("../migrations/" + file)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(string(b)); e != nil {
			t.Fatal(e)
		}
	}
	config := assignmentConfig(t, f)
	var dep, tid uuid.UUID
	if e := db.QueryRow("INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',2) RETURNING id", project, fn, version, config).Scan(&dep); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec("UPDATE functions_functions SET active_deployment_id=$2,generation=2 WHERE id=$1", fn, dep); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow("INSERT INTO functions_triggers(project_id,environment,function_id,name,type,event_type,enabled,revision) VALUES($1,'development',$2,'documents','event','database.document.created',true,1) RETURNING id", project, fn).Scan(&tid); e != nil {
		t.Fatal(e)
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	producer := orchestration.DocumentCreatedProducer{MaxBacklog: 10, MaxFanout: 2}
	record, e := producer.PrepareDocumentCreated(ctx, tx, project)
	if e != nil {
		t.Fatal(e)
	}
	var doc uuid.UUID
	if e = tx.QueryRow(`INSERT INTO db_documents(project_id,collection,doc_id,path,data) VALUES($1,'orders','example','orders/example','{"private":"fixture"}') RETURNING id`, project).Scan(&doc); e != nil {
		t.Fatal(e)
	}
	if e = record(doc); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	scheduler := orchestration.Scheduler{DB: db}
	if _, e = scheduler.DispatchDocumentCreated(ctx, 10); e != nil {
		t.Fatal(e)
	}
	policy := &documentQualificationFixture{db: db}
	ingress, e := NewDocumentIngress(db, f.s.Objects, policy, "doc-v1", map[string][]byte{"doc-v1": bytes.Repeat([]byte{57}, 32)})
	if e != nil {
		t.Fatal(e)
	}
	store := &triggers.Store{DB: db, Qualifier: &triggerQualificationFixture{}, Admission: ingress}
	pending, e := store.PendingDocuments(ctx, 10)
	if e != nil || len(pending) != 1 {
		t.Fatal("pending", e, len(pending))
	}
	id := pending[0]
	policy.drift = true
	if ok, e := store.ConsumeDelivery(ctx, id); e == nil || ok {
		t.Fatal("late source drift")
	}
	var state string
	var n int
	if e := db.QueryRow("SELECT state,(SELECT count(*) FROM functions_executions) FROM functions_deliveries WHERE id=$1", id).Scan(&state, &n); e != nil || state != "pending" || n != 0 {
		t.Fatal("rollback", state, n, e)
	}
	if _, e = db.Exec("UPDATE functions_deliveries SET next_attempt_at=clock_timestamp() WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	policy.drift = false
	if ok, e := store.ConsumeDelivery(ctx, id); e != nil || !ok {
		t.Fatal("admission", ok, e)
	}
	if ok, e := store.ConsumeDelivery(ctx, id); e != nil || ok {
		t.Fatal("redelivery", ok, e)
	}
	if e := db.QueryRow("SELECT count(*) FROM functions_executions").Scan(&n); e != nil || n != 1 {
		t.Fatal("execution count", n, e)
	}
	for _, q := range []string{"UPDATE functions_deliveries SET document_admission_proof='{}'", "UPDATE functions_outbox SET resource_id=gen_random_uuid()", "UPDATE functions_executions SET deadline_at=deadline_at+interval '1 second'", "DELETE FROM functions_deliveries", "DELETE FROM functions_outbox"} {
		if _, e = db.Exec(q); e == nil {
			t.Fatal("missing guard", q)
		}
	}
	resolver, e := NewAssignments(db, f.s.Objects, f.closure.Buildplane.ArtifactKeys, &assignmentKeyPolicyFixture{})
	if e != nil {
		t.Fatal(e)
	}
	engine := f.closure.Engine
	engine.Assignments = resolver
	engine.PoolSlots = map[string]int{"build": 2, "execution": 2}
	engine.TriggerVerifier = &TriggerJobs{DB: db, Documents: ingress}
	var worker uuid.UUID
	if e = db.QueryRow("INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('8',64),'{}') RETURNING id").Scan(&worker); e != nil {
		t.Fatal(e)
	}
	peer := w.Peer{ID: worker, Pool: "execution", CertificateFingerprint: strings.Repeat("8", 64)}
	lease, e := engine.Claim(ctx, peer, w.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if e != nil || lease == nil {
		t.Fatal("claim", e)
	}
	get := func() (w.Assignment, error) {
		return engine.Assignment(ctx, peer, lease.JobID, artifactLeaseProof(lease))
	}
	out, e := get()
	var meta map[string]any
	if e != nil || json.Unmarshal(out.Input, &meta) != nil || len(meta) != 5 || meta["resource_id"] != doc.String() || meta["type"] != "database.document.created" || meta["schema_version"] != float64(1) || meta["event_id"] == nil || meta["occurred_at"] == nil || out.Context.SubjectID != nil {
		t.Fatal("document metadata", e)
	}
	policy.deny = true
	if out, e = get(); e == nil || len(out.Input) != 0 {
		t.Fatal("revoked producer")
	}
}
