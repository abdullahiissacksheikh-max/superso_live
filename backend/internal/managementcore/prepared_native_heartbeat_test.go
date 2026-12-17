package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
)

type nativeHeartbeatHold struct{ started time.Time }
type nativeHeartbeatAdapter struct {
	*PreparedCoreAdapter
	db     *database.DB
	mu     sync.Mutex
	holder *sql.Tx
	ready  chan nativeHeartbeatHold
}

func (a *nativeHeartbeatAdapter) release() {
	a.mu.Lock()
	holder := a.holder
	a.holder = nil
	a.mu.Unlock()
	if holder != nil {
		_ = holder.Rollback()
	}
}
func (a *nativeHeartbeatAdapter) Prepare(ctx context.Context, project, operation uuid.UUID) error {
	// The coordinator has already committed Stage before this method is called.
	// Block only the owned schema's validation read, never an authority callback.
	holder, e := a.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	a.mu.Lock()
	a.holder = holder
	a.mu.Unlock()
	defer a.release()
	if _, e = holder.ExecContext(ctx, `LOCK TABLE db_documents IN ACCESS EXCLUSIVE MODE`); e != nil {
		return e
	}
	a.ready <- nativeHeartbeatHold{started: time.Now()}
	return a.PreparedCoreAdapter.Prepare(ctx, project, operation)
}

type nativeHeartbeatObservation struct {
	Job, Index, Lease                        uuid.UUID
	Until, Heartbeat                         time.Time
	State, IndexState, OperationState, Phase string
	Verified, Usable, ValidationWaiting      bool
	Snapshots                                int
}

func nativeHeartbeatObserve(ctx context.Context, db *database.DB, project, operation uuid.UUID) (nativeHeartbeatObservation, error) {
	var o nativeHeartbeatObservation
	e := db.QueryRowContext(ctx, `SELECT j.id,j.index_id,j.lease_id,j.lease_until,j.last_heartbeat,j.state,i.state,i.physical_verified,
 o.state,o.document->>'phase',
 EXISTS(SELECT 1 FROM pg_index pi JOIN pg_class c ON c.oid=pi.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND pi.indisvalid AND pi.indisready AND c.relname IN(SELECT jsonb_array_elements_text(j.physical_names))),
 EXISTS(SELECT 1 FROM pg_stat_activity a JOIN pg_locks l ON l.pid=a.pid WHERE a.datname=current_database() AND l.relation='db_documents'::regclass AND NOT l.granted AND a.wait_event_type='Lock' AND a.query LIKE 'SELECT count(*) FROM db_documents%' AND a.query LIKE '%superso_index_values_valid%'),
 (SELECT count(*) FROM management_snapshots s WHERE s.project_id=j.project_id)
 FROM db_index_jobs j JOIN db_indexes i ON i.id=j.index_id AND i.project_id=j.project_id
 JOIN management_operations o ON o.id=j.operation_id AND o.project_id=j.project_id
 WHERE j.project_id=$1 AND j.operation_id=$2 AND j.state='building'`, project, operation).Scan(&o.Job, &o.Index, &o.Lease, &o.Until, &o.Heartbeat, &o.State, &o.IndexState, &o.Verified, &o.OperationState, &o.Phase, &o.Usable, &o.ValidationWaiting, &o.Snapshots)
	return o, e
}

// Opt-in REAL DEFAULT 20-second native heartbeat plus physical completion.
// A >5-minute held CIC cannot succeed unchanged: native DDL lock_timeout is5s,
// statement_timeout4min. This case instead releases the validation-read table
// lock before its30s context deadline, then runs actual CIC/activation/retirement.
// No clock/lease/heartbeat/DDL timeout/identity/approval configuration is varied.
func TestPGPreparedNativeDefaultHeartbeatAndPhysicalCompletion(t *testing.T) {
	if os.Getenv("SUPERSO_NATIVE_HEARTBEAT_TEST") != "1" {
		t.Skip("opt in to one default native20s heartbeat and physical completion run")
	}
	deadline, ok := t.Deadline()
	remaining := time.Until(deadline)
	if !ok || remaining > 90*time.Second || remaining < 60*time.Second {
		t.Fatal("run this opt-in case alone with go test -timeout=90s")
	}
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture native heartbeat database")
	}
	for k, v := range u.Query() {
		if len(v) != 1 || (k != "host" && k != "port" && k != "user" && k != "sslmode") {
			t.Fatal("invalid native heartbeat fixture options")
		}
	}
	db, project, owner, collection, _, core := coreFixture(t)
	prepared, e := NewPreparedAdapter(core)
	if e != nil {
		t.Fatal(e)
	}
	adapter := &nativeHeartbeatAdapter{PreparedCoreAdapter: prepared, db: db, ready: make(chan nativeHeartbeatHold, 1)}
	// Existing fixture delegation remains constant. This is not live identity,
	// policy/preflight timing, browser or shared-stage acceptance.
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	core.Indexes.Service.SetPreparationAuthorizer(coordinator.AuthorizePreparation)
	actor := management.Actor{ProjectID: project, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "indexes.read", "indexes.write", "collections.read", "rules.read", "policies.read", "security.read"}}
	spec, e := json.Marshal(IndexSpec{CollectionID: collection, Name: "native_default_heartbeat", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "ASC"}}})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := coordinator.Plan(context.Background(), actor, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{ID: "native-heartbeat", Method: "POST", Route: "/database/indexes", ExpectedRevision: "0", Spec: spec}}}, "native-heartbeat")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := coordinator.ConfirmOwner(context.Background(), owner, project, plan.ID, plan.Digest, "0", "native-heartbeat-separate-confirmation")
	if e != nil {
		t.Fatal(e)
	}
	op, e := coordinator.Apply(context.Background(), actor, plan.ID, approval.ID, uuid.New(), "0", "native-heartbeat-apply")
	if e != nil {
		t.Fatal(e)
	}
	var baseline int
	if e = db.QueryRow(`SELECT count(*) FROM management_snapshots WHERE project_id=$1`, project).Scan(&baseline); e != nil {
		t.Fatal(e)
	}
	workerCtx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	type result struct {
		worked bool
		err    error
	}
	done := make(chan result, 1)
	exited := make(chan struct{})
	// This cleanup is registered AFTER coreFixture, so it runs before the old
	// fixture's schema teardown. It must not return while the owned worker exists.
	// A genuine hang reaches the required bounded Go test timeout with this
	// schema retained; there is no false claim of retention after old teardown.
	t.Cleanup(func() {
		cancel()
		adapter.release()
		select {
		case <-exited:
			return
		case <-time.After(15 * time.Second):
			t.Error("owned native worker did not join; retaining schema until package timeout")
		}
		<-exited
	})
	go func() { defer close(exited); worked, e := coordinator.RunOnce(workerCtx); done <- result{worked, e} }()
	var hold nativeHeartbeatHold
	select {
	case hold = <-adapter.ready:
	case r := <-done:
		t.Fatalf("worker stopped before held preparation: %v", r.err)
	case <-time.After(10 * time.Second):
		t.Fatal("worker never reached post-stage Prepare")
	}
	poll := time.NewTicker(200 * time.Millisecond)
	defer poll.Stop()
	progress := time.NewTicker(10 * time.Second)
	defer progress.Stop()
	holdTimer := time.NewTimer(time.Until(hold.started.Add(25 * time.Second)))
	defer holdTimer.Stop()
	var initial *nativeHeartbeatObservation
	renewed := false
	for !renewed {
		observationCtx, stop := context.WithTimeout(workerCtx, time.Second)
		observed, err := nativeHeartbeatObserve(observationCtx, db, project, op.ID)
		stop()
		if err == nil {
			if observed.State != "building" || observed.IndexState != "building" || observed.Verified || observed.Usable || observed.OperationState != "running" || observed.Phase != "staged" || observed.Snapshots != baseline {
				t.Fatal("held validation prematurely activated resource or snapshot")
			}
			if initial == nil {
				if observed.Until.Sub(observed.Heartbeat) != 5*time.Minute {
					t.Fatal("native initial lease is not unchanged five-minute default")
				}
				copy := observed
				initial = &copy
			} else if observed.Job != initial.Job || observed.Index != initial.Index || observed.Lease != initial.Lease {
				t.Fatal("native lease identity changed while building")
			}
			if initial != nil && observed.ValidationWaiting && observed.Heartbeat.After(initial.Heartbeat) && observed.Until.After(initial.Until) {
				if observed.Heartbeat.Sub(initial.Heartbeat) < 20*time.Second {
					t.Fatal("native heartbeat fired before real default20s interval")
				}
				t.Log("observed real default native heartbeat extending original five-minute deadline; original deadline has not elapsed")
				renewed = true
			}
		} else if err != sql.ErrNoRows {
			t.Fatalf("native lease observation failed: %v", err)
		}
		if renewed {
			break
		}
		select {
		case <-poll.C:
		case <-progress.C:
			t.Log("waiting for real default native heartbeat during owned validation table lock")
		case r := <-done:
			t.Fatalf("native worker stopped during held validation: %v", r.err)
		case <-holdTimer.C:
			t.Fatal("default heartbeat not observed before25s holder budget")
		case <-workerCtx.Done():
			t.Fatal("native heartbeat worker deadline expired")
		}
	}
	// Release cooperatively while native validation still has its original30s
	// deadline; actual CIC must then complete under untouched5s/4min SQL limits.
	adapter.release()
	select {
	case r := <-done:
		if r.err != nil || !r.worked {
			t.Fatalf("native completion failed: %v", r.err)
		}
	case <-workerCtx.Done():
		t.Fatal("native worker failed to finish after lock release")
	}
	got, e := coordinator.GetOperation(context.Background(), actor, op.ID)
	if e != nil {
		t.Fatal(e)
	}
	if got.State != "succeeded" || got.Phase != "retired" || len(got.ResidualResources) != 0 || got.ProjectRevision != "1" || len(got.Steps) != 1 || got.Steps[0].ResourceID != initial.Index.String() {
		t.Fatal("native operation lacks verified terminal retirement")
	}
	var jobState, indexState string
	var verified, cleared bool
	var generation, jobs int
	var names []byte
	if e = db.QueryRow(`SELECT j.state,i.state,i.physical_verified,j.lease_id IS NULL AND j.lease_until IS NULL AND o.lease_id IS NULL AND o.lease_until IS NULL,j.physical_names,i.generation FROM db_index_jobs j JOIN db_indexes i ON i.id=j.index_id AND i.project_id=j.project_id JOIN management_operations o ON o.id=j.operation_id AND o.project_id=j.project_id WHERE j.project_id=$1 AND j.operation_id=$2 AND j.id=$3`, project, op.ID, initial.Job).Scan(&jobState, &indexState, &verified, &cleared, &names, &generation); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(`SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2`, project, op.ID).Scan(&jobs); e != nil {
		t.Fatal(e)
	}
	if jobState != "completed" || indexState != "ready" || !verified || !cleared || generation != 1 || jobs != 1 {
		t.Fatal("native job completion/lease clearing disagrees with operation")
	}
	var physical []string
	if json.Unmarshal(names, &physical) != nil || len(physical) == 0 {
		t.Fatal("native artifact manifest missing")
	}
	for _, name := range physical {
		var valid bool
		if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1 AND i.indrelid='db_documents'::regclass AND i.indisvalid AND i.indisready)`, name).Scan(&valid); e != nil || !valid {
			t.Fatal("terminal operation has unusable physical artifact")
		}
	}
	var active sql.NullString
	var snapshot bool
	if e = db.QueryRow(`SELECT active_operation::text,EXISTS(SELECT 1 FROM management_snapshots s WHERE s.project_id=h.project_id AND s.revision=h.revision AND s.operation_id=$2) FROM management_project_heads h WHERE project_id=$1`, project, op.ID).Scan(&active, &snapshot); e != nil || active.Valid || !snapshot {
		t.Fatal("completed physical operation lacks immutable head snapshot")
	}
	t.Log("actual native CIC/activation/retirement completed after unchanged default heartbeat; no five-minute held-CIC or performance claim")
}
