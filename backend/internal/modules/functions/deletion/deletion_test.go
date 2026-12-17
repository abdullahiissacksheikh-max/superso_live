package deletion

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/limits"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	s                 *Store
	p                 Principal
	function, runtime uuid.UUID
	t                 *testing.T
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	f := &fixture{s: &Store{DB: db.DB}, t: t}
	f.s.Cursors, _ = cursor.New(bytes.Repeat([]byte{5}, 32))
	scan := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	f.p.DeveloperID = scan(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('delete@example.invalid','fixture','Fixture','delete-fixture') RETURNING id`)
	f.p.ProjectID = scan(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Delete','delete-fixture') RETURNING id`, f.p.DeveloperID)
	f.runtime = scan(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('js-delete-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','disabled','node') RETURNING id`)
	f.function = scan(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state,enabled) VALUES($1,'development','delete-fixture',$2,'enabled',true) RETURNING id`, f.p.ProjectID, f.runtime)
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
func TestDeleteCASConcurrentReplayAndDrain(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	key := uuid.New()
	trigger := f.id(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision) VALUES($1,'development',$2,'scheduled','schedule',true,1) RETURNING id`, f.p.ProjectID, f.function)
	f.exec(`INSERT INTO functions_schedules(project_id,environment,trigger_id,cron,timezone,overlap,misfire,revision,next_due_at) VALUES($1,'development',$2,'* * * * *','UTC','skip','coalesce_latest',1,clock_timestamp())`, f.p.ProjectID, trigger)
	var wg sync.WaitGroup
	out := make(chan Operation, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			op, e := f.s.DeleteFunction(ctx, f.p, f.function, key, 0)
			out <- op
			errs <- e
		}()
	}
	wg.Wait()
	close(out)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	var first uuid.UUID
	for op := range out {
		if first == uuid.Nil {
			first = op.ID
		}
		if op.ID != first || op.State != "draining" {
			t.Fatal(op)
		}
	}
	var state string
	var enabled bool
	var generation, epoch int64
	if e := f.s.DB.QueryRow(`SELECT state,enabled,generation,policy_epoch FROM functions_functions WHERE id=$1`, f.function).Scan(&state, &enabled, &generation, &epoch); e != nil || state != "deleting" || enabled || generation != 1 || epoch != 1 {
		t.Fatal(state, enabled, generation, epoch, e)
	}
	var active, schedules, audits int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_triggers WHERE enabled`).Scan(&active)
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_schedules`).Scan(&schedules)
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_audit WHERE action='M05'`).Scan(&audits)
	if active != 0 || schedules != 0 || audits != 1 {
		t.Fatal(active, schedules, audits)
	}
	if _, e := f.s.DeleteFunction(ctx, f.p, f.function, key, 1); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	op, e := f.s.GetOperation(ctx, f.p, first)
	if e != nil || op.ID != first {
		t.Fatal(op, e)
	}
	if _, e = f.s.Cleanup(ctx, f.p, first); !errors.Is(e, ErrPending) {
		t.Fatal("unqualified purge", e)
	}
}
func TestTenantFencesAndPrivateOperation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e := f.s.DeleteFunction(ctx, wrong, f.function, uuid.New(), 0); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	if _, e := f.s.DeleteFunction(ctx, f.p, uuid.New(), uuid.New(), 0); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	oid := f.id(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining') RETURNING id`, f.p.ProjectID)
	if _, e := f.s.GetOperation(ctx, f.p, oid); !errors.Is(e, ErrNotFound) {
		t.Fatal("private fence exposed", e)
	}
	if _, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0); !errors.Is(e, ErrConflict) {
		t.Fatal("durable fence ignored", e)
	}
}

// This fixture signs invented metadata only. It does not prove physical sandbox
// teardown or encrypted byte erasure and must never be used outside tests.
type simulatedProof struct {
	key          ed25519.PrivateKey
	purpose      string
	bad, expired bool
}

func (p simulatedProof) Prove(_ context.Context, s Snapshot) (SignedProof, error) {
	b, _ := json.Marshal(s)
	now := time.Now().UTC()
	v := Proof{digest(b), now.Add(-time.Second), now.Add(time.Minute)}
	if p.bad {
		v.SnapshotSHA256 = strings.Repeat("0", 64)
	}
	if p.expired {
		v.ExpiresAt = now.Add(-time.Second)
	}
	payload, _ := json.Marshal(v)
	return SignedProof{"fixture", payload, ed25519.Sign(p.key, append([]byte(p.purpose+"\x00"), payload...))}, nil
}
func proofs(t *testing.T, s *Store) (simulatedProof, simulatedProof) {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	s.DrainKeys = map[string]ed25519.PublicKey{"fixture": pub}
	s.ErasureKeys = map[string]ed25519.PublicKey{"fixture": pub}
	d := simulatedProof{key: key, purpose: "superso.functions.function-drained/1"}
	a := simulatedProof{key: key, purpose: "superso.functions.function-erased/1"}
	return d, a
}
func TestCleanupExactProofAndMetadataOnlyCompletion(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	d, a := proofs(t, f.s)
	f.s.Drainer = d
	for _, bad := range []simulatedProof{{key: a.key, purpose: a.purpose, bad: true}, {key: a.key, purpose: a.purpose, expired: true}, {key: a.key, purpose: d.purpose}} {
		f.s.Eraser = bad
		if _, e = f.s.Cleanup(ctx, f.p, op.ID); !errors.Is(e, ErrPending) {
			t.Fatal("bad proof accepted", e)
		}
	}
	f.s.Eraser = a
	done, e := f.s.Cleanup(ctx, f.p, op.ID)
	if e != nil || done.State != "succeeded" {
		t.Fatal(done, e)
	}
	var state string
	var deleted sql.NullTime
	f.s.DB.QueryRow(`SELECT state,deleted_at FROM functions_functions WHERE id=$1`, f.function).Scan(&state, &deleted)
	if state != "deleted" || !deleted.Valid {
		t.Fatal(state, deleted)
	}
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); e != nil {
		t.Fatal("cleanup replay", e)
	}
}
func TestAuditProjectionCursorSnapshotAndScope(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		f.exec(`INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at) VALUES($1,'development','owner','owner','fixture',$2,$3,'succeeded','{"private":"MUST_NEVER_PROJECT"}',clock_timestamp())`, f.p.ProjectID, f.function, uuid.New())
	}
	first, e := f.s.ListAudit(ctx, f.p, AuditOptions{Limit: 1})
	if e != nil || !first.Page.HasMore || first.Page.NextCursor == nil || len(first.Items) != 1 || bytes.Contains(first.Items[0], []byte("MUST_NEVER_PROJECT")) {
		t.Fatal(first, e)
	}
	f.exec(`INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at) VALUES($1,'development','owner','owner','fixture',$2,$3,'succeeded','{}',clock_timestamp())`, f.p.ProjectID, f.function, uuid.New())
	second, e := f.s.ListAudit(ctx, f.p, AuditOptions{Limit: 100, Cursor: *first.Page.NextCursor})
	if e != nil || len(second.Items) != 2 {
		t.Fatal(second, e)
	}
	if _, e = f.s.ListAudit(ctx, f.p, AuditOptions{Limit: 1, Cursor: *first.Page.NextCursor, Search: "different"}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e = f.s.ListAudit(ctx, wrong, AuditOptions{Limit: 1, Cursor: *first.Page.NextCursor}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	if _, e = f.s.ListAudit(ctx, f.p, AuditOptions{Limit: 1, Cursor: *first.Page.NextCursor + "x"}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	var projection map[string]any
	if json.Unmarshal(first.Items[0], &projection) != nil || len(projection) != 10 {
		t.Fatal(projection)
	}
}

func (f *fixture) source() (uuid.UUID, uuid.UUID) {
	object := uuid.New()
	scope := accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}
	f.exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',$2,$3,$4,$5,'{}') ON CONFLICT(project_id) DO NOTHING`, f.p.ProjectID, limits.DefaultRevision, limits.DefaultConcurrency, limits.DefaultQueue, limits.DefaultStorageBytes)
	tx, e := f.s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		f.t.Fatal(e)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	hold, e := ledger.ReserveDirect(context.Background(), tx, scope, 7)
	if e != nil {
		f.t.Fatal(e)
	}
	if e = ledger.InsertUncharged(context.Background(), tx, scope, accounting.Object{ID: object, Kind: "source", StorageKey: "synthetic/private/" + object.String(), SHA256: strings.Repeat("2", 64), SizeBytes: 7, State: "verified"}); e != nil {
		f.t.Fatal(e)
	}
	if e = ledger.ChargeDirect(context.Background(), tx, hold, object); e != nil {
		f.t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		f.t.Fatal(e)
	}
	source := f.id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.p.ProjectID, f.function, object)
	return source, object
}
func TestPendingBuildCancellationPreservesReservation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source, _ := f.source()
	build := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, f.p.ProjectID, f.function, source, f.runtime)
	f.exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) VALUES($1,'development','build',$2,$3,'queued',clock_timestamp(),clock_timestamp()+interval '5 minutes')`, f.p.ProjectID, f.function, build)
	f.exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) VALUES($1,'development',$2,'build','{}',clock_timestamp()+interval '5 minutes')`, f.p.ProjectID, build)
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	var canceled bool
	var state string
	if e = f.s.DB.QueryRow(`SELECT cancel_requested_at IS NOT NULL,state FROM functions_builds WHERE id=$1`, build).Scan(&canceled, &state); e != nil || !canceled || state != "queued" {
		t.Fatal(canceled, state, e)
	}
	var unsettled bool
	f.s.DB.QueryRow(`SELECT settled_at IS NULL FROM functions_reservations WHERE build_id=$1`, build).Scan(&unsettled)
	if !unsettled {
		t.Fatal("deletion forged quota settlement")
	}
	d, a := proofs(t, f.s)
	f.s.Drainer = d
	f.s.Eraser = a
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); !errors.Is(e, ErrPending) {
		t.Fatal("unsettled build erased", e)
	}
}
func TestPrivateObjectPurgeRequiresAccountingAndKeepsSharedObjects(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, object := f.source()
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); !errors.Is(e, ErrPending) {
		t.Fatal("missing physical proof accepted", e)
	}
	d, a := proofs(t, f.s)
	f.s.Drainer = d
	f.s.Eraser = a
	calls := 0
	f.s.SettleStorage = func(_ context.Context, _ *sql.Tx, s Snapshot) error {
		calls++
		if len(s.Objects) != 1 || s.Objects[0].ID != object || s.Objects[0].Retain {
			t.Fatal(s.Objects)
		}
		return nil
	}
	// Supplemental guard is not charge authority: native ledger settles the7
	// fixture bytes; actual private bytes never existed in this metadata fixture.
	done, e := f.s.Cleanup(ctx, f.p, op.ID)
	if e != nil || done.State != "succeeded" || calls != 1 {
		t.Fatal(done, e, calls)
	}
	var remaining int
	if e = f.s.DB.QueryRow(`SELECT count(*) FROM functions_objects WHERE id=$1`, object).Scan(&remaining); e != nil || remaining != 0 {
		t.Fatal("old object incarnation retained", remaining, e)
	}
	var used int64
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used)
	if used != 0 {
		t.Fatal("actual native ledger refund missing", used)
	}
	var sources int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_sources WHERE function_id=$1`, f.function).Scan(&sources)
	if sources != 0 {
		t.Fatal("source metadata retained", sources)
	}
}

func TestSharedObjectIsRetainedForOtherFunction(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, object := f.source()
	other := f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','retained-function',$2,'draft') RETURNING id`, f.p.ProjectID, f.runtime)
	f.exec(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated')`, f.p.ProjectID, other, object)
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	d, a := proofs(t, f.s)
	f.s.Drainer = d
	f.s.Eraser = a
	// No storage settlement hook is necessary: no shared bytes may be erased.
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); e != nil {
		t.Fatal(e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_objects WHERE id=$1`, object).Scan(&state)
	if state != "verified" {
		t.Fatal("shared object erased", state)
	}
	var retained int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_sources WHERE function_id=$1`, other).Scan(&retained)
	if retained != 1 {
		t.Fatal("foreign source erased")
	}
}
