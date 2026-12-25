package supervisorproof

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// P6: with no launcher stop record, only build/readiness leases settle, only
// with the independent recover-unmetered approval, and only as an unmetered
// uncertain/WORKER_LOST outcome that can never meter a normal completion.
func TestObserveUnmeteredRecovery(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(nil)
	dep := uuid.New()
	a, err := Open(dir, dep, pub)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ctx := context.Background()
	sign := func(purpose string, subject, result any) {
		digest, _ := digest(subject)
		raw, _ := json.Marshal(result)
		issued := time.Now().Unix()
		st := Statement{dep.String(), purpose, digest, "", issued, issued + 120, raw}
		b, _ := json.Marshal(st)
		packet, _ := json.Marshal(Envelope{st, ed25519.Sign(priv, append([]byte(Domain), b...))})
		if err := os.WriteFile(filepath.Join(dir, purpose+"-"+digest+".json"), packet, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"readiness", "build", "execution"} {
		p := w.Peer{ID: uuid.New(), Pool: kind}
		j := w.Job{ID: uuid.New(), Kind: kind, ProjectID: uuid.New(), Environment: "development"}
		l := w.Lease{LeaseID: uuid.New(), JobID: j.ID, Generation: 1, Kind: kind, ProjectID: j.ProjectID, Environment: j.Environment}
		b, _ := physical(p, j, l)
		if _, _, err := a.ObserveRecovery(ctx, p, j, l); err == nil {
			t.Fatal(kind, "settled without any approval")
		}
		sign("recover", b, true) // a recover approval alone never settles without a stop
		if _, _, err := a.ObserveRecovery(ctx, p, j, l); err == nil {
			t.Fatal(kind, "settled on recover without stop")
		}
		sign("recover-unmetered", b, true)
		f, unmetered, err := a.ObserveRecovery(ctx, p, j, l)
		if kind == "execution" {
			if err == nil {
				t.Fatal("execution settled unmetered")
			}
		} else if err != nil || !unmetered || f.Outcome != "uncertain" || f.ErrorCode != "WORKER_LOST" || f.DurationMS != 0 || f.CPUMS != 0 || f.Kind != kind {
			t.Fatal(kind, "unmetered settlement", f, err)
		}
		if _, err := a.Observe(ctx, p, j, l); err == nil {
			t.Fatal(kind, "metered-only Observe accepted an unmetered recovery")
		}
		// NotStarted stop: stopped + zero meter + recover → unmetered, for every pool.
		sign("stopped", b, true)
		alloc := w.Allocation{MemoryMiB: 128, CPUMillis: 1000, MaxDurationMS: 500}
		sign("meter", b, Measurements{Allocation: alloc})
		f, unmetered, err = a.ObserveRecovery(ctx, p, j, l)
		if err != nil || !unmetered || f.DurationMS != 0 {
			t.Fatal(kind, "not-started recovery", f, err)
		}
		// The zero meter never verifies a normal completion.
		f.Generation, f.LeaseID = l.Generation, l.LeaseID
		if _, err := a.Verify(ctx, new(sql.Tx), p, j, l, f); err == nil {
			t.Fatal(kind, "zero meter verified a completion")
		}
		// A zero-duration meter with any usage is inconsistent.
		sign("meter", b, Measurements{Allocation: alloc, CPUMS: 1})
		if _, _, err := a.ObserveRecovery(ctx, p, j, l); err == nil {
			t.Fatal(kind, "inconsistent zero meter accepted")
		}
		// Measured stop: metered recovery.
		sign("meter", b, Measurements{Allocation: alloc, DurationMS: 40, CPUMS: 30, PeakMemoryBytes: 2048})
		if f, unmetered, err = a.ObserveRecovery(ctx, p, j, l); err != nil || unmetered || f.DurationMS != 40 {
			t.Fatal(kind, "measured recovery", f, err)
		}
	}
}
