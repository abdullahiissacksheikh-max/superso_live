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
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

func TestSignedOutcomes(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(nil)
	dep := uuid.New()
	a, err := Open(dir, dep, pub)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ctx := context.Background()
	tx := new(sql.Tx)
	sign := func(purpose string, subject, result any, age int64) string {
		digest, _ := digest(subject)
		raw, _ := json.Marshal(result)
		issued := time.Now().Unix() - age
		st := Statement{dep.String(), purpose, digest, "", issued, issued + 120, raw}
		b, _ := json.Marshal(st)
		packet, _ := json.Marshal(Envelope{st, ed25519.Sign(priv, append([]byte(Domain), b...))})
		path := filepath.Join(dir, purpose+"-"+digest+".json")
		if err := os.WriteFile(path, packet, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	p := w.Peer{ID: uuid.New(), Pool: "execution"}
	j := w.Job{ID: uuid.New(), Kind: p.Pool, ProjectID: uuid.New(), Environment: "development"}
	l := w.Lease{LeaseID: uuid.New(), JobID: j.ID, Generation: 3, Kind: j.Kind, ProjectID: j.ProjectID, Environment: j.Environment}
	b, _ := physical(p, j, l)
	m := Measurements{Allocation: w.Allocation{MemoryMiB: 128, CPUMillis: 1000, MaxDurationMS: 500}, DurationMS: 40, CPUMS: 30, PeakMemoryBytes: 2048, ColdStartMS: 5}
	sign("recover", b, true, 0)
	sign("meter", b, m, 0)
	if _, err = a.Observe(ctx, p, j, l); err == nil {
		t.Fatal("unproven stop")
	}
	sign("stopped", b, true, -60)
	if a.Stop(ctx, p, j, l) == nil {
		t.Fatal("future statement")
	}
	sign("stopped", b, true, 300)
	if a.Stop(ctx, p, j, l) == nil {
		t.Fatal("expired")
	}
	path := sign("stopped", b, true, 0)
	f, err := a.Observe(ctx, p, j, l)
	if err != nil || f.Outcome != "uncertain" {
		t.Fatal("observation")
	}
	f.Generation = l.Generation
	f.LeaseID = l.LeaseID
	if got, err := a.Verify(ctx, tx, p, j, l, f); err != nil || got != m.Allocation {
		t.Fatal("metering")
	}
	f.CPUMS++
	if _, err = a.Verify(ctx, tx, p, j, l, f); err == nil {
		t.Fatal("unverified usage")
	}
	other := l
	other.Generation++
	if a.Stop(ctx, p, j, other) == nil {
		t.Fatal("stale generation")
	}
	data, _ := os.ReadFile(path)
	var packet Envelope
	json.Unmarshal(data, &packet)
	packet.Signature[0] ^= 1
	data, _ = json.Marshal(packet)
	os.WriteFile(path, data, 0600)
	if a.Stop(ctx, p, j, l) == nil {
		t.Fatal("invalid signature")
	}
	sign("peer", PeerRuntime{p, "go"}, true, 0)
	if a.Peer(ctx, tx, p, []string{"go"}) != nil || a.Peer(ctx, tx, p, []string{"go", "dart"}) == nil {
		t.Fatal("runtime scope")
	}
	sign("job", QualifiedJob{p, j}, true, 0)
	if a.Job(ctx, tx, p, j) != nil {
		t.Fatal("job")
	}
	j.PolicyEpoch++
	if a.Job(ctx, tx, p, j) == nil {
		t.Fatal("stale policy")
	}
	sign("expire-queued", j.ProjectID, true, 0)
	if a.AuthorizeRecovery(ctx, tx, j.ProjectID) != nil || a.AuthorizeRecovery(ctx, tx, uuid.New()) == nil {
		t.Fatal("project")
	}
	policy := Policy{Proof: a}
	principal := execution.Principal{ProjectID: j.ProjectID}
	deploy := execution.DeploymentAuthority{DeploymentID: uuid.New()}
	sign("invocation", []any{principal, deploy}, time.Now().UTC().Add(time.Minute), 0)
	deploy.DeadlineAt = time.Now().Add(time.Second)
	if policy.Qualify(ctx, tx, principal, deploy) != nil {
		t.Fatal("authorization subject")
	}
	deploy.DeadlineAt = time.Now().Add(time.Hour)
	if policy.Qualify(ctx, tx, principal, deploy) == nil {
		t.Fatal("approval too short")
	}
	scope := workerlogs.FlushBinding{JobID: j.ID, LeaseID: l.LeaseID, ProjectID: j.ProjectID, WorkerID: p.ID, Generation: l.Generation, Environment: l.Environment, Kind: l.Kind}
	if _, found, e := a.VerifiedFlush(ctx, tx, scope); e != nil || found {
		t.Fatal("absent EOF")
	}
	sign("drained-eof", scope, []workerlogs.FlushChunk{}, 0)
	if _, found, e := a.VerifiedFlush(ctx, tx, scope); e != nil || !found {
		t.Fatal("signed empty EOF")
	}
}

func TestDataPlaneNeverGrantsMaintenance(t *testing.T) {
	d := DataPlane{}
	ctx := context.Background()
	var s buildplane.ObjectSpec
	if d.Reconcile(ctx, s, false) == nil || d.Erased(ctx, s) == nil || d.Allow(ctx, "", s, "") == nil || d.Published(ctx, "", s) == nil || d.Aborted(ctx, "", s) == nil {
		t.Fatal("unscoped operation")
	}
	if _, e := d.Reserve(ctx, s, 1); e == nil {
		t.Fatal("reservation without transaction")
	}
}
