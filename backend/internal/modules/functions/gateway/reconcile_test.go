package gateway

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// These trusted fixture oracles simulate guarded Core decisions. They do not
// qualify a native reference/admission/lease SQL adapter or real GC scheduling.
type fixtureReferenceOracle struct {
	mu                                      sync.Mutex
	decision                                ReferenceDecision
	holds, leases                           *int64
	now                                     func() time.Time
	unavailable, foreign, stale, noCallback bool
	calls                                   int
}

func (o *fixtureReferenceOracle) WithObjectGuard(ctx context.Context, obs ObjectObservation, callback func(context.Context, ReferenceState) error) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.calls++
	if o.unavailable {
		return ErrUnavailable
	}
	if o.noCallback {
		return nil
	}
	scope := obs.Object
	if o.foreign {
		scope.Environment = "production"
	}
	at := o.now()
	if o.stale {
		at = at.Add(-time.Minute)
	}
	return callback(ctx, ReferenceState{Scope: scope, Decision: o.decision, CheckedAt: at, AdmissionHolds: o.holds, LiveLeases: o.leases})
}
func refCount(n int64) *int64 { return &n }
func matureClock() func() time.Time {
	at := time.Now().Add(11 * time.Minute)
	return func() time.Time { return at }
}
func TestPublishedReconciliationRequiresExplicitCurrentScopedAbsence(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*fixtureReferenceOracle)
	}{
		{"zero unknown", func(o *fixtureReferenceOracle) { o.decision = ReferenceUnknown }},
		{"missing counters", func(o *fixtureReferenceOracle) { o.holds = nil; o.leases = nil }},
		{"admission hold", func(o *fixtureReferenceOracle) { o.holds = refCount(1) }},
		{"live physical lease", func(o *fixtureReferenceOracle) { o.leases = refCount(1) }},
		{"foreign scope", func(o *fixtureReferenceOracle) { o.foreign = true }},
		{"stale database clock", func(o *fixtureReferenceOracle) { o.stale = true }},
		{"Core unavailable", func(o *fixtureReferenceOracle) { o.unavailable = true }},
		{"missing guarded callback", func(o *fixtureReferenceOracle) { o.noCallback = true }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			spec := put(t, f, []byte("orphan candidate"))
			clock := matureClock()
			oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
			c.configure(oracle)
			result, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
			if e != nil || result.Removed != 0 || result.Settled != 0 || result.Unreconciled != 1 {
				t.Fatalf("absence assumed %+v %v", result, e)
			}
			if _, e = os.Stat(filepath.Join(f.o.Directory, fileName(spec))); e != nil {
				t.Fatal("unqualified oracle removed bytes")
			}
		})
	}
}
func TestPublishedReconciliationUsesAuthenticatedBirthNotFilesystemMtime(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("young"))
	path := filepath.Join(f.o.Directory, fileName(spec))
	old := time.Now().Add(-48 * time.Hour)
	if e := os.Chtimes(path, old, old); e != nil {
		t.Fatal(e)
	}
	oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: time.Now}
	result, e := f.s.ReconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10})
	if e != nil || result.Young != 1 || result.Removed != 0 || oracle.calls != 0 {
		t.Fatalf("filesystem time bypassed grace %+v %v", result, e)
	}
	if _, e = f.s.ReconcilePublished(context.Background(), nil, ReconcileOptions{Limit: 1}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("nil native oracle accepted")
	}
}
func TestPublishedOrphanActuallyErasedAfterGuardAndNeverRestored(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("published rollback orphan"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	snapshot, e := f.s.Backup(context.Background(), backup)
	if e != nil {
		t.Fatal(e)
	}
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
	result, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if e != nil || result.Removed != 1 || result.Settled != 1 || result.Unreconciled != 0 {
		t.Fatalf("actual orphan not settled %+v %v", result, e)
	}
	if _, e = os.Stat(filepath.Join(f.o.Directory, fileName(spec))); !os.IsNotExist(e) {
		t.Fatal("physical bytes retained")
	}
	if _, e = f.s.Stat(context.Background(), spec); !errors.Is(e, ErrErased) {
		t.Fatal("erasure intent not durable")
	}
	target := restoreStore(t, f)
	restored, e := target.Restore(context.Background(), snapshot, backup)
	if e != nil || restored.SkippedRevoked != 1 || restored.Restored != 0 {
		t.Fatalf("orphan backup resurrected %+v %v", restored, e)
	}
	again, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if e != nil || again.Scanned != 0 || again.Settled != 0 {
		t.Fatalf("physical release duplicated %+v %v", again, e)
	}
}
func TestPublishedReconciliationRetainsReferencesAndMissingKeys(t *testing.T) {
	for _, decision := range []ReferenceDecision{ReferenceReachable, ReferenceHeld} {
		t.Run(string(rune('0'+decision)), func(t *testing.T) {
			f := setup(t)
			put(t, f, []byte("retained"))
			clock := matureClock()
			oracle := &fixtureReferenceOracle{decision: decision, now: clock}
			result, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 1}, clock)
			if e != nil || result.Retained != 1 || result.Removed != 0 {
				t.Fatalf("retained object erased %+v %v", result, e)
			}
		})
	}
	f := setup(t)
	put(t, f, []byte("key unavailable"))
	f.keys.revoked.Store(true)
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
	result, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if e != nil || result.Unreconciled != 1 || result.Removed != 0 || oracle.calls != 0 {
		t.Fatalf("missing key inferred no-ref %+v %v", result, e)
	}
}

type failPhysicalErasedOnce struct {
	inner  Quota
	mu     sync.Mutex
	failed bool
}

func (q *failPhysicalErasedOnce) Reserve(c context.Context, s ObjectSpec, n int64) (string, error) {
	return q.inner.Reserve(c, s, n)
}
func (q *failPhysicalErasedOnce) Published(c context.Context, l string, s ObjectSpec) error {
	return q.inner.Published(c, l, s)
}
func (q *failPhysicalErasedOnce) Aborted(c context.Context, l string, s ObjectSpec) error {
	return q.inner.Aborted(c, l, s)
}
func (q *failPhysicalErasedOnce) Reconcile(c context.Context, s ObjectSpec, p bool) error {
	return q.inner.Reconcile(c, s, p)
}
func (q *failPhysicalErasedOnce) Erased(c context.Context, s ObjectSpec) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.failed {
		q.failed = true
		return ErrUnavailable
	}
	return q.inner.Erased(c, s)
}
func TestPublishedErasureIntentSurvivesQuotaFailureAfterPhysicalUnlink(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("pending quota"))
	f.s.options.Quota = &failPhysicalErasedOnce{inner: f.o.Quota}
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
	first, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if e != nil || first.Removed != 1 || first.Settled != 0 || first.Unreconciled != 1 {
		t.Fatalf("quota failure falsely settled %+v %v", first, e)
	}
	if _, e = os.Stat(filepath.Join(f.o.Directory, fileName(spec))); !os.IsNotExist(e) {
		t.Fatal("fixture did not physically unlink")
	}
	pending, e := f.s.pendingRoot()
	if e != nil {
		t.Fatal(e)
	}
	raw, e := pending.ReadFile(identity(spec) + ".intent")
	pending.Close()
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte(spec.SHA256)) {
		t.Fatal("erasure recovery intent leaked plaintext fingerprint")
	}
	second, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if e != nil || second.Removed != 0 || second.Settled != 1 {
		t.Fatalf("pending physical hold not reconciled %+v %v", second, e)
	}
	f.quota.mu.Lock()
	erased := f.quota.erased
	f.quota.mu.Unlock()
	if erased != 1 {
		t.Fatalf("physical release effect count %d", erased)
	}
}
func TestPublishedReconcileCursorProgressAndConcurrentGuard(t *testing.T) {
	f := setup(t)
	for i := 0; i < 5; i++ {
		put(t, f, []byte{byte('a' + i)})
	}
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceReachable, now: clock}
	cursor := ""
	seen := 0
	for i := 0; i < 3; i++ {
		out, e := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 2, After: cursor}, clock)
		if e != nil {
			t.Fatal(e)
		}
		seen += out.Scanned
		if out.NextCursor == nil {
			break
		}
		cursor = *out.NextCursor
	}
	if seen != 5 {
		t.Fatalf("cursor repeated first page %d", seen)
	}
	g := setup(t)
	put(t, g, []byte("racing orphan"))
	guard := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := g.s.reconcilePublished(context.Background(), guard, ReconcileOptions{Limit: 10}, clock); e != nil {
				t.Errorf("race %v", e)
			}
		}()
	}
	wg.Wait()
	g.quota.mu.Lock()
	erased := g.quota.erased
	g.quota.mu.Unlock()
	if erased != 1 {
		t.Fatalf("concurrent physical release duplicated %d", erased)
	}
}

func TestPublishedCommittedIntentOnly(t *testing.T) {
	f := setup(t)
	put(t, f, []byte("commit interruption"))
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceSettled, holds: refCount(0), leases: refCount(0), now: clock}
	run := func() ReconcileResult {
		result, err := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if got := run(); got.Unreconciled != 1 || got.Removed != 0 || got.Settled != 0 {
		t.Fatal(got)
	}
	f.s.options.Quota = &failPhysicalErasedOnce{inner: f.o.Quota}
	oracle.decision = ReferenceUnreferenced
	if got := run(); got.Unreconciled != 1 || got.Removed != 1 {
		t.Fatal(got)
	}
	// Simulate an independently proven commit preceding intent cleanup.
	oracle.decision = ReferenceSettled
	if got := run(); got.Settled != 1 || got.Removed != 0 {
		t.Fatal(got)
	}
	if got := run(); got.Scanned != 0 {
		t.Fatal(got)
	}
}
