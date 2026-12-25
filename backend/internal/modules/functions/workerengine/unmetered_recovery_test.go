package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	obs "superso.io/core/internal/modules/functions/hostobservation"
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

// launcherEOFRefused stands in for the production log finalization
// (workerlogs.FlushVerifier over supervisorproof launcher-eof): the physical
// authority refuses launcher-eof whenever there is no measured stop, so a
// verifier that is consulted can only fail. Unmetered settlements must never
// consult it.
type launcherEOFRefused struct{}

func (launcherEOFRefused) VerifyFlush(context.Context, *sql.Tx, w.Peer, w.Job, w.Lease, w.Finish) (bool, error) {
	return false, w.ErrUnavailable
}

// launcherEOFProven stands in for a verified launcher drain on a measured
// stop: metered recovery must still consult it (fix B must not over-apply).
type launcherEOFProven struct{ called *bool }

func (v launcherEOFProven) VerifyFlush(context.Context, *sql.Tx, w.Peer, w.Job, w.Lease, w.Finish) (bool, error) {
	*v.called = true
	return true, nil
}

// P6 B1: engine-level recovery with the REAL supervisorproof.Authority as
// RecoveryAuthority, Metering and Teardown (production wiring), for a metered
// stop, a NotStarted stop and an unmetered (no stop) recovery.
func TestRecoverExpiredWithSupervisorProof(t *testing.T) {
	for _, mode := range []string{"metered", "not-started", "unmetered", "expired-sealed-lease"} {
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
			flushConsulted := false
			if mode != "metered" {
				f.store.LogFinalization = launcherEOFRefused{} // production wiring: a set verifier
			} else {
				f.store.LogFinalization = launcherEOFProven{called: &flushConsulted}
			}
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
			case "expired-sealed-lease":
				// N1-a: the launcher refused a packet whose sealed lease expiry
				// had passed and wrote this signed NotStarted stop for the lease
				// (hostworker observer.begin → notStarted, same fields). The
				// physical authority's measured() then answers "stopped" and
				// "meter" from exactly this verified record.
				obsRoot, e := os.OpenRoot(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer obsRoot.Close()
				lpub, lkey, _ := ed25519.GenerateKey(nil)
				sj, sl := auth.subject.Job, auth.subject.Lease
				now := time.Now().Unix()
				stop := obs.Stop{NotStarted: true, SourceID: *sj.SourceID, ImageSHA256: strings.Repeat("0", 64), Stage: "staging", Certificate: auth.subject.Peer.CertificateFingerprint, Pool: sj.Kind, Runtime: sj.RuntimeKey, Binding: binding,
					Deployment: deployment, ProjectID: sj.ProjectID, FunctionID: sj.FunctionID, JobID: sj.ID, LeaseID: sl.LeaseID, BuildID: *sj.BuildID, Generation: sl.Generation,
					Issued: now, Expires: now + 300, Measurements: w.Measurements{Allocation: alloc}}
				if e := obs.Publish(obsRoot, lkey, stop); e != nil {
					t.Fatal("publish not-started stop", e)
				}
				verified, e := obs.Read(obsRoot, lpub, binding)
				if e != nil || !verified.NotStarted || !verified.Matches(*auth.subject, obs.Pin{Pool: sj.Kind, Runtime: sj.RuntimeKey, Key: lpub}, "staging", deployment) {
					t.Fatal("verified stop", e)
				}
				sign("recover", true)
				sign("stopped", true)
				sign("meter", verified.Measurements)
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
			var incomplete sql.NullBool
			if e = f.db.QueryRow(`SELECT l.logs_incomplete FROM functions_job_leases l JOIN functions_jobs j ON j.lease_id=l.id WHERE j.build_id=$1`, f.build).Scan(&incomplete); e != nil || !incomplete.Valid {
				t.Fatal("logs_incomplete", incomplete, e)
			}
			if mode != "metered" && !incomplete.Bool {
				t.Fatal("unmetered settlement must close logs as incomplete")
			}
			if mode == "metered" && (incomplete.Bool || !flushConsulted) {
				t.Fatal("metered settlement must verify the launcher drain", incomplete.Bool, flushConsulted)
			}
			if again, e := f.store.RecoverExpired(ctx, auth, 10); e != nil || again.Settled != 0 || again.Blocked != 0 {
				t.Fatal("replay", again, e)
			}
		})
	}
}
