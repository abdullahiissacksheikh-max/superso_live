package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// capturing forwards to the real supervisorproof.Authority and remembers the
// exact physical subject the engine presents, so the test can sign
// independent decisions for that binding.
type capturing struct {
	*sp.Authority
	mu      sync.Mutex
	subject *w.Physical
}

func (c *capturing) ObserveRecovery(ctx context.Context, p w.Peer, j w.Job, l w.Lease) (w.Finish, bool, error) {
	if s, e := w.PhysicalScope(p, j, l); e == nil {
		c.mu.Lock()
		c.subject = &s
		c.mu.Unlock()
	}
	return c.Authority.ObserveRecovery(ctx, p, j, l)
}

// P6 B1: engine-level recovery with the REAL supervisorproof.Authority as
// RecoveryAuthority, Metering and Teardown (production wiring), for a metered
// stop, a NotStarted stop and an unmetered (no stop) recovery.
func TestRecoverExpiredWithSupervisorProof(t *testing.T) {
	for _, mode := range []string{"metered", "not-started", "unmetered"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			dir := t.TempDir()
			pub, key, _ := ed25519.GenerateKey(nil)
			deployment := uuid.New()
			a, e := sp.Open(dir, deployment, pub)
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { a.Close() })
			auth := &capturing{Authority: a}
			f.store.Metering, f.store.Teardown = a, a
			l, e := f.store.Claim(ctx, f.peer, request())
			if e != nil || l == nil {
				t.Fatal("claim", e)
			}
			if _, e = f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1`, l.LeaseID); e != nil {
				t.Fatal(e)
			}
			// No independent decision yet: blocked, nothing released.
			if out, e := f.store.RecoverExpired(ctx, auth, 10); e != nil || out.Blocked != 1 || out.Settled != 0 || auth.subject == nil {
				t.Fatal("unproven recovery", out, e)
			}
			raw, _ := json.Marshal(*auth.subject)
			binding := artifact.Digest(raw)
			sign := func(purpose string, result any) {
				t.Helper()
				body, _ := json.Marshal(result)
				now := time.Now().Unix()
				st := sp.Statement{Deployment: deployment.String(), Purpose: purpose, Binding: binding, Issued: now, Expires: now + 60, Result: body}
				msg, _ := json.Marshal(st)
				packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(key, append([]byte(sp.Domain), msg...))})
				if os.WriteFile(filepath.Join(dir, purpose+"-"+binding+".json"), packet, 0600) != nil {
					t.Fatal("statement")
				}
			}
			alloc := w.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}
			wantDuration := int64(0)
			switch mode {
			case "metered":
				sign("recover", true)
				sign("stopped", true)
				sign("meter", sp.Measurements{Allocation: alloc, DurationMS: 900, CPUMS: 400, PeakMemoryBytes: 1 << 20, ColdStartMS: 50})
				wantDuration = 900
			case "not-started":
				sign("recover", true)
				sign("stopped", true)
				sign("meter", sp.Measurements{Allocation: alloc})
			case "unmetered":
				// A recover approval without a stop never settles.
				sign("recover", true)
				if out, e := f.store.RecoverExpired(ctx, auth, 10); e != nil || out.Blocked != 1 || out.Settled != 0 {
					t.Fatal("recover without stop settled", out, e)
				}
				sign("recover-unmetered", true)
			}
			out, e := f.store.RecoverExpired(ctx, auth, 10)
			if e != nil || out.Settled != 1 || out.Blocked != 0 {
				t.Fatal("recovery did not settle", out, e)
			}
			var correct bool
			var duration int64
			if e = f.db.QueryRow(`SELECT q.reserved_storage_bytes=0 AND q.running=0 AND r.settled_at IS NOT NULL AND b.state='failed' AND l.state='uncertain' AND j.state='terminal', coalesce(l.duration_ms,0) FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_builds b ON b.id=r.build_id JOIN functions_jobs j ON j.build_id=b.id JOIN functions_job_leases l ON l.id=j.lease_id WHERE b.id=$1`, f.build).Scan(&correct, &duration); e != nil || !correct || duration != wantDuration {
				t.Fatal("settlement", correct, duration, e)
			}
			if again, e := f.store.RecoverExpired(ctx, auth, 10); e != nil || again.Settled != 0 || again.Blocked != 0 {
				t.Fatal("replay", again, e)
			}
		})
	}
}
