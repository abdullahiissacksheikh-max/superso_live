package accounting

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	t            *testing.T
	db           *sql.DB
	s            Scope
	l            Ledger
	fid, runtime uuid.UUID
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	var exists bool
	if e := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='functions_objects' AND column_name='storage_charge_state')`).Scan(&exists); e != nil {
		t.Fatal(e)
	}
	if !exists {
		b, e := os.ReadFile("../migrations/004_object_storage_accounting.sql")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(string(b)); e != nil {
			t.Fatal(e)
		}
	}
	f := &fixture{t: t, db: db.DB}
	owner := f.id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('accounting@example.invalid','fixture','Accounting','accounting-fixture') RETURNING id`)
	f.s = Scope{f.id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Accounting','accounting-fixture') RETURNING id`, owner), "development"}
	f.exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, f.s.ProjectID)
	f.runtime = f.id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('accounting-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','disabled','node') RETURNING id`)
	f.fid = f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','accounting',$2,'draft') RETURNING id`, f.s.ProjectID, f.runtime)
	return f
}
func (f *fixture) id(q string, args ...any) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	if e := f.db.QueryRow(q, args...).Scan(&id); e != nil {
		f.t.Fatal(e)
	}
	return id
}
func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, e := f.db.Exec(q, args...); e != nil {
		f.t.Fatal(e)
	}
}
func (f *fixture) tx(call func(context.Context, *sql.Tx) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = call(ctx, tx); e != nil {
		return e
	}
	return tx.Commit()
}
func (f *fixture) counters() (int64, int64) {
	var used, reserved int64
	if e := f.db.QueryRow(`SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.s.ProjectID).Scan(&used, &reserved); e != nil {
		f.t.Fatal(e)
	}
	return used, reserved
}
func object(size int64) Object {
	id := uuid.New()
	h := sha256.Sum256([]byte(id.String()))
	return Object{ID: id, Kind: "source", SHA256: hex.EncodeToString(h[:]), StorageKey: "synthetic/private/" + id.String(), State: "quarantined", SizeBytes: size}
}

// Explicit synthetic erasure verifier: no private bytes existed or were erased.
type fixtureErase struct{ bad bool }

func (v fixtureErase) Verify(_ context.Context, _ *sql.Tx, _ Scope, _ []Object, proof []byte) (string, error) {
	if v.bad || string(proof) != "synthetic-only" {
		return "", ErrUnavailable
	}
	return strings.Repeat("e", 64), nil
}

// This validates fixture-only build budget allocation, not signed runtime policy.
type fixtureBudget struct{}

func (fixtureBudget) Validate(_ context.Context, _ *sql.Tx, r Reservation) (int64, error) {
	if r.Kind != "build" || !r.BuildID.Valid || r.ExecutionID.Valid || string(r.Budget) != `{"fixture_bytes": 100}` {
		return 0, ErrUnknown
	}
	return 100, nil
}
func (f *fixture) reservation() uuid.UUID {
	legacy := object(0)
	sourceObject := f.id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source',$2,$3,0,'verified') RETURNING id`, f.s.ProjectID, legacy.StorageKey, legacy.SHA256)
	source := f.id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.s.ProjectID, f.fid, sourceObject)
	build := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, f.s.ProjectID, f.fid, source, f.runtime)
	rid := f.id(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) VALUES($1,'development',$2,'build','{"fixture_bytes":100}',clock_timestamp()+interval '5 minutes') RETURNING id`, f.s.ProjectID, build)
	f.exec(`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+100 WHERE project_id=$1`, f.s.ProjectID)
	return rid
}
func TestDirectReserveChargeCancelAndRollback(t *testing.T) {
	f := setup(t)
	o := object(7)
	e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, 7)
		if e != nil {
			return e
		}
		if e = f.l.InsertUncharged(ctx, tx, f.s, o); e != nil {
			return e
		}
		if e = f.l.ChargeDirect(ctx, tx, h, o.ID); e != nil {
			return e
		}
		if e = f.l.ChargeDirect(ctx, tx, h, o.ID); !errors.Is(e, ErrConflict) {
			t.Fatal("hold reused", e)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if used, reserved := f.counters(); used != 7 || reserved != 0 {
		t.Fatal(used, reserved)
	}
	e = f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, 3)
		if e != nil {
			return e
		}
		return f.l.CancelDirect(ctx, tx, h)
	})
	if e != nil {
		t.Fatal(e)
	}
	rollback := errors.New("synthetic rollback")
	e = f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, 9)
		if e != nil {
			return e
		}
		n := object(9)
		if e = f.l.InsertUncharged(ctx, tx, f.s, n); e != nil {
			return e
		}
		if e = f.l.ChargeDirect(ctx, tx, h, n.ID); e != nil {
			return e
		}
		return rollback
	})
	if !errors.Is(e, rollback) {
		t.Fatal(e)
	}
	if used, reserved := f.counters(); used != 7 || reserved != 0 {
		t.Fatal("rollback leaked", used, reserved)
	}
}
func TestReservationConcurrentSharedChargeAndRemainingSettlement(t *testing.T) {
	f := setup(t)
	f.l.Reservations = fixtureBudget{}
	rid := f.reservation()
	o := object(13)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, o) }); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	out := make(chan int64, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var amount int64
			e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
				var e error
				amount, e = f.l.ChargeReserved(ctx, tx, f.s, rid, []uuid.UUID{o.ID})
				return e
			})
			out <- amount
			errs <- e
		}()
	}
	wg.Wait()
	close(out)
	close(errs)
	var total int64
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for n := range out {
		total += n
	}
	if total != 13 {
		t.Fatal("charged shared object more than once", total)
	}
	if used, reserved := f.counters(); used != 13 || reserved != 87 {
		t.Fatal(used, reserved)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		n, e := f.l.SettleReservation(ctx, tx, f.s, rid)
		if e != nil || n != 87 {
			t.Fatal(n, e)
		}
		n, e = f.l.SettleReservation(ctx, tx, f.s, rid)
		if e != nil || n != 0 {
			t.Fatal(n, e)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if used, reserved := f.counters(); used != 13 || reserved != 0 {
		t.Fatal(used, reserved)
	}
}
func TestLegacyUnknownCannotBeAdoptedOrReleased(t *testing.T) {
	f := setup(t)
	o := object(17)
	f.exec(`INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,$2,'development',$3,$4,$5,$6,'quarantined')`, o.ID, f.s.ProjectID, o.Kind, o.StorageKey, o.SHA256, o.SizeBytes)
	f.l.Erasures = fixtureErase{}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		return e
	}); !errors.Is(e, ErrUnknown) {
		t.Fatal("legacy refund guessed", e)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, o) }); e == nil {
		t.Fatal("adopted legacy object as zero")
	}
	var state string
	f.db.QueryRow(`SELECT storage_charge_state FROM functions_objects WHERE id=$1`, o.ID).Scan(&state)
	if state != "unknown" {
		t.Fatal(state)
	}
}
func TestErasureRefundAndNewIncarnation(t *testing.T) {
	f := setup(t)
	f.l.Erasures = fixtureErase{}
	o := object(19)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, o.SizeBytes)
		if e != nil {
			return e
		}
		if e = f.l.InsertUncharged(ctx, tx, f.s, o); e != nil {
			return e
		}
		return f.l.ChargeDirect(ctx, tx, h, o.ID)
	}); e != nil {
		t.Fatal(e)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		if _, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, nil); !errors.Is(e, ErrUnavailable) {
			t.Fatal(e)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if used, _ := f.counters(); used != 19 {
		t.Fatal("missing proof refunded", used)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		n, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		if e != nil || n != 19 {
			t.Fatal(n, e)
		}
		n, e = f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		if e != nil || n != 0 {
			t.Fatal(n, e)
		}
		return f.l.FinalizeUnreferenced(ctx, tx, f.s, []uuid.UUID{o.ID}, strings.Repeat("e", 64))
	}); e != nil {
		t.Fatal(e)
	}
	next := o
	next.ID = uuid.New()
	next.StorageKey = "synthetic/private/" + next.ID.String()
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, next) }); e != nil {
		t.Fatal("canonical digest uniqueness blocked fresh incarnation", e)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		return e
	}); !errors.Is(e, ErrConflict) {
		t.Fatal("stale oldID accepted", e)
	}
	var count int
	f.db.QueryRow(`SELECT count(*) FROM functions_objects WHERE id=$1`, next.ID).Scan(&count)
	if count != 1 {
		t.Fatal("new incarnation removed")
	}
}

func TestSignedReconciliationBindsExactSnapshotAndKnownTotals(t *testing.T) {
	f := setup(t)
	o := object(23)
	f.exec(`INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,$2,'development',$3,$4,$5,$6,'verified')`, o.ID, f.s.ProjectID, o.Kind, o.StorageKey, o.SHA256, o.SizeBytes)
	f.exec(`UPDATE functions_quotas SET storage_bytes=23 WHERE project_id=$1`, f.s.ProjectID)
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	f.l.ReconciliationKeys = map[string]ed25519.PublicKey{"fixture-operator": pub}
	var snap Snapshot
	if e = f.tx(func(ctx context.Context, tx *sql.Tx) error {
		var e error
		snap, e = f.l.Capture(ctx, tx, f.s)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	ticket := Reconciliation{TicketID: uuid.New(), Scope: f.s, SnapshotSHA256: SnapshotDigest(snap), Assignments: []Assignment{{o.ID, true}}, EvidenceSHA256: strings.Repeat("a", 64), IssuedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute)}
	signed := func(v Reconciliation) SignedReconciliation {
		b, _ := json.Marshal(v)
		return SignedReconciliation{"fixture-operator", b, ed25519.Sign(key, append([]byte("superso.functions.storage-reconciliation/1\x00"), b...))}
	}
	for _, mutate := range []func(*Reconciliation){func(v *Reconciliation) { v.SnapshotSHA256 = strings.Repeat("0", 64) }, func(v *Reconciliation) { v.ExpiresAt = now.Add(-time.Second) }, func(v *Reconciliation) { v.Assignments = []Assignment{{o.ID, false}} }} {
		bad := ticket
		mutate(&bad)
		if e = f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.Reconcile(ctx, tx, signed(bad)) }); e == nil {
			t.Fatal("unverified legacy assignment accepted")
		}
	}
	if e = f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.Reconcile(ctx, tx, signed(ticket)) }); e != nil {
		t.Fatal(e)
	}
	var state string
	var bytes int64
	f.db.QueryRow(`SELECT storage_charge_state,storage_charged_bytes FROM functions_objects WHERE id=$1`, o.ID).Scan(&state, &bytes)
	if state != "charged" || bytes != 23 {
		t.Fatal(state, bytes)
	}
	if used, reserved := f.counters(); used != 23 || reserved != 0 {
		t.Fatal("reconciliation altered quota", used, reserved)
	}
}
func TestSharedReferencesAndPostSweepFinalizeGuard(t *testing.T) {
	f := setup(t)
	o := object(11)
	f.l.Erasures = fixtureErase{}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, 11)
		if e != nil {
			return e
		}
		if e = f.l.InsertUncharged(ctx, tx, f.s, o); e != nil {
			return e
		}
		return f.l.ChargeDirect(ctx, tx, h, o.ID)
	}); e != nil {
		t.Fatal(e)
	}
	other := f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','shared-accounting',$2,'draft') RETURNING id`, f.s.ProjectID, f.runtime)
	for _, fid := range []uuid.UUID{f.fid, other} {
		f.exec(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated')`, f.s.ProjectID, fid, o.ID)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		return e
	}); !errors.Is(e, ErrConflict) {
		t.Fatal("shared object refunded", e)
	}
	if used, _ := f.counters(); used != 11 {
		t.Fatal(used)
	}
	f.exec(`DELETE FROM functions_sources WHERE function_id=$1`, other)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		if _, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only")); e != nil {
			return e
		}
		if e := f.l.FinalizeUnreferenced(ctx, tx, f.s, []uuid.UUID{o.ID}, strings.Repeat("e", 64)); !errors.Is(e, ErrConflict) {
			t.Fatal("referenced object row removed", e)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	f.exec(`DELETE FROM functions_sources WHERE function_id=$1`, f.fid)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		return f.l.FinalizeUnreferenced(ctx, tx, f.s, []uuid.UUID{o.ID}, strings.Repeat("e", 64))
	}); e != nil {
		t.Fatal(e)
	}
}
func TestScopeBudgetAndSchemaCorruptionDeny(t *testing.T) {
	f := setup(t)
	rid := f.reservation()
	o := object(5)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, o) }); e != nil {
		t.Fatal(e)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ChargeReserved(ctx, tx, f.s, rid, []uuid.UUID{o.ID})
		return e
	}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing budget validator", e)
	}
	wrong := f.s
	wrong.Environment = "production"
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { _, e := f.l.ReserveDirect(ctx, tx, wrong, 1); return e }); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	for _, q := range []string{
		`UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=NULL WHERE id=$1`,
		`UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin=NULL,storage_charge_ref=uuid_generate_v4(),storage_charged_at=clock_timestamp() WHERE id=$1`,
		`UPDATE functions_objects SET storage_charge_state='released',storage_released_at=clock_timestamp(),storage_release_evidence_sha256='not-a-digest' WHERE id=$1`,
	} {
		_, e := f.db.Exec(q, o.ID)
		var pg *pgconn.PgError
		if !errors.As(e, &pg) || pg.Code != "23514" || !strings.HasPrefix(pg.ConstraintName, "functions_oa") {
			t.Fatal("supplemental constraint did not deny", e)
		}
	}
	f.exec(`UPDATE functions_reservations SET budget='{"fixture_bytes":99}' WHERE id=$1`, rid)
	f.l.Reservations = fixtureBudget{}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ChargeReserved(ctx, tx, f.s, rid, []uuid.UUID{o.ID})
		return e
	}); !errors.Is(e, ErrUnknown) {
		t.Fatal("corrupt budget accepted", e)
	}
}

func TestExplicitSignedZeroAssignmentPreservesProvenance(t *testing.T) {
	f := setup(t)
	o := object(29)
	f.exec(`INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,$2,'development',$3,$4,$5,$6,'quarantined')`, o.ID, f.s.ProjectID, o.Kind, o.StorageKey, o.SHA256, o.SizeBytes)
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	f.l.ReconciliationKeys = map[string]ed25519.PublicKey{"fixture": pub}
	f.l.Erasures = fixtureErase{}
	var snapshot Snapshot
	if e = f.tx(func(ctx context.Context, tx *sql.Tx) error {
		var e error
		snapshot, e = f.l.Capture(ctx, tx, f.s)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	ticket := Reconciliation{TicketID: uuid.New(), Scope: f.s, SnapshotSHA256: SnapshotDigest(snapshot), Assignments: []Assignment{{o.ID, false}}, EvidenceSHA256: strings.Repeat("c", 64), IssuedAt: time.Now().Add(-time.Second), ExpiresAt: time.Now().Add(time.Minute)}
	body, _ := json.Marshal(ticket)
	proof := SignedReconciliation{"fixture", body, ed25519.Sign(key, append([]byte("superso.functions.storage-reconciliation/1\x00"), body...))}
	if e = f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.Reconcile(ctx, tx, proof) }); e != nil {
		t.Fatal(e)
	}
	var origin string
	var reference uuid.UUID
	f.db.QueryRow(`SELECT storage_charge_origin,storage_charge_ref FROM functions_objects WHERE id=$1`, o.ID).Scan(&origin, &reference)
	if origin != "reconciled" || reference != ticket.TicketID {
		t.Fatal("zero assignment lost provenance", origin, reference)
	}
	if e = f.tx(func(ctx context.Context, tx *sql.Tx) error {
		n, e := f.l.ReleaseErased(ctx, tx, f.s, []uuid.UUID{o.ID}, []byte("synthetic-only"))
		if e != nil || n != 0 {
			t.Fatal("zero assignment fabricated refund", n, e)
		}
		return f.l.FinalizeUnreferenced(ctx, tx, f.s, []uuid.UUID{o.ID}, strings.Repeat("e", 64))
	}); e != nil {
		t.Fatal(e)
	}
}
func TestOpaqueHoldCannotCrossTransactionsAndQuotaIsBounded(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	hold, e := f.l.ReserveDirect(ctx, tx, f.s, 31)
	if e != nil {
		t.Fatal(e)
	}
	other, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Rollback()
	if e = f.l.ChargeDirect(ctx, other, hold, uuid.New()); !errors.Is(e, ErrConflict) {
		t.Fatal("cross-transaction hold accepted", e)
	}
	if _, e = f.l.ReserveDirect(ctx, tx, f.s, int64(^uint64(0)>>1)); !errors.Is(e, ErrQuota) {
		t.Fatal("overflow quota admitted", e)
	}
	if e = f.l.CancelDirect(ctx, tx, hold); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if used, reserved := f.counters(); used != 0 || reserved != 0 {
		t.Fatal(used, reserved)
	}
}

func TestRetiredObjectNeverReusedAcrossChargeStates(t *testing.T) {
	f := setup(t)
	charged, uncharged := object(7), object(11)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, 7)
		if e != nil {
			return e
		}
		if e = f.l.InsertUncharged(ctx, tx, f.s, charged); e != nil {
			return e
		}
		if e = f.l.ChargeDirect(ctx, tx, h, charged.ID); e != nil {
			return e
		}
		return f.l.InsertUncharged(ctx, tx, f.s, uncharged)
	}); e != nil {
		t.Fatal(e)
	}
	rid := f.reservation()
	f.l.Reservations = fixtureBudget{}
	for _, state := range []string{"deleting", "deleted"} {
		for _, o := range []Object{charged, uncharged} {
			f.exec(`UPDATE functions_objects SET state=$2 WHERE id=$1`, o.ID, state)
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
				_, e := f.l.ChargeReserved(ctx, tx, f.s, rid, []uuid.UUID{o.ID})
				return e
			}); !errors.Is(e, ErrConflict) {
				t.Fatalf("%s lifecycle object reused, id=%s: %v", state, o.ID, e)
			}
			if used, reserved := f.counters(); used != 7 || reserved != 100 {
				t.Fatal("retired object changed quota", state, used, reserved)
			}
		}
	}
	var consumed int64
	f.db.QueryRow(`SELECT charged_storage_bytes FROM functions_reservations WHERE id=$1`, rid).Scan(&consumed)
	if consumed != 0 {
		t.Fatal("retired object consumed reservation", consumed)
	}
}
