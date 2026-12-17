package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/custody"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	projects "superso.io/core/internal/modules/project/migrations"
)

// Signed synthetic counters exercise the real physical challenge exchange.
// The measured Linux cgroup boundary is separately qualified on the host.
func TestIndependentLauncherMeterAndRecovery(t *testing.T) {
	tmp, e := os.MkdirTemp("/tmp", "sfn-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(tmp)
	root, e := os.OpenRoot(tmp)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	cert := strings.Repeat("a", 64)
	launcher, key, _ := ed25519.GenerateKey(nil)
	online, private, _ := ed25519.GenerateKey(nil)
	observer, control, _ := ed25519.GenerateKey(nil)
	cfg := config{records: root, Stage: "staging", Role: "physical", Socket: filepath.Join(tmp, "sock"), Deployment: uuid.New(), Observer: observer, Seed: private.Seed(), Launchers: map[string]obs.Pin{cert: {Pool: "execution", Runtime: "node-v1", Key: launcher}}}
	p := w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: cert}
	build, dep, ex, attempt := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	source, version := uuid.New(), uuid.New()
	j := w.Job{VersionID: &version, SourceID: &source, ID: uuid.New(), Kind: p.Pool, ProjectID: uuid.New(), FunctionID: uuid.New(), ResourceID: ex, BuildID: &build, RuntimeKey: "node-v1", DeploymentID: &dep, ExecutionID: &ex, Environment: "development"}
	l := w.Lease{JobID: j.ID, Generation: 2, Kind: j.Kind, ProjectID: j.ProjectID, FunctionID: j.FunctionID, ResourceID: ex, LeaseID: uuid.New(), LeaseToken: "test-only", ExecutionAttemptID: &attempt, Environment: j.Environment}
	binding, e := w.PhysicalDigest(p, j, l)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().Unix()
	m := w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, DurationMS: 800, ColdStartMS: 200, PeakMemoryBytes: 8000, CPUMS: 100}
	s := obs.Stop{SourceID: source, VMID: uuid.NewString(), ImageSHA256: cert, ApplicationSHA256: cert, Stage: cfg.Stage, Certificate: cert, Pool: p.Pool, Runtime: j.RuntimeKey, Binding: binding, Deployment: cfg.Deployment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, JobID: j.ID, LeaseID: l.LeaseID, BuildID: build, ApplicationDeployment: &dep, ExecutionID: &ex, AttemptID: &attempt, Generation: l.Generation, Issued: now, Expires: now + 120, Measurements: m}
	if obs.Publish(root, key, s) != nil || obs.Publish(root, key, s) == nil {
		t.Fatal("publication fence")
	}
	if _, e := obs.Read(root, observer, binding); e == nil {
		t.Fatal("wrong signer")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listen, e := net.ListenUnix("unix", &net.UnixAddr{Name: cfg.Socket, Net: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	defer listen.Close()
	if os.Chmod(cfg.Socket, 0600) != nil {
		t.Fatal("mode")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listen.AcceptUnix()
			if err != nil {
				return
			}
			cfg.handle(root, conn)
		}
	}()
	defer func() { listen.Close(); <-done }()
	a, e := sp.Connect(tmp, cfg.Socket, cfg.Deployment, online)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	f := w.Finish{Kind: j.Kind, Proof: w.Proof{LeaseID: l.LeaseID, Generation: l.Generation}, DurationMS: m.DurationMS, ColdStartMS: m.ColdStartMS, CPUMS: m.CPUMS, PeakMemoryBytes: m.PeakMemoryBytes}
	alloc, e := a.Verify(ctx, new(sql.Tx), p, j, l, f)
	if e != nil || alloc != m.Allocation || a.Stop(ctx, p, j, l) != nil {
		t.Fatal("valid stop rejected", e)
	}
	// A signed stop is distinct from a witnessed empty stream. Verify
	// the composed launcher receipt against an actual empty SQL log index.
	db, _ := testutil.New(t)
	for _, catalog := range [][]core.Migration{admin.All, projects.All, fn.All} {
		if err := core.NewRunner(db).Run(ctx, catalog); err != nil {
			t.Fatal(err)
		}
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	verifier := sp.LauncherLogs{DB: db.DB, Authority: a, Custody: &custody.Logs{DB: db.DB}}
	check := func(want, blocked bool) {
		t.Helper()
		matched, e := verifier.VerifyFlush(ctx, tx, p, j, l, f)
		if matched != want || (e != nil) != blocked {
			t.Fatal("flush", matched, e)
		}
	}
	replace := func() {
		t.Helper()
		if root.Remove("launcher-stop-"+binding+".json") != nil || obs.Publish(root, key, s) != nil {
			t.Fatal("isolated replacement")
		}
	}
	check(false, false)
	empty := []workerlogs.FlushChunk{}
	s.Drain = &empty
	replace()
	check(true, false)
	unexpected := []workerlogs.FlushChunk{{Bytes: 5, SHA256: cert}}
	s.Drain = &unexpected
	replace()
	check(false, false)
	s.Drain = nil
	s.NeedsRedaction = true
	replace()
	check(false, true)
	flush := workerlogs.FlushBinding{JobID: j.ID, LeaseID: l.LeaseID, WorkerID: p.ID, ProjectID: j.ProjectID, Environment: j.Environment, Kind: j.Kind, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch}
	scopeBytes, _ := json.Marshal(flush)
	sum := sha256.Sum256(scopeBytes)
	statement := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: "drained-eof", Binding: hex.EncodeToString(sum[:]), Issued: now, Expires: now + 100, Result: json.RawMessage("[]")}
	signedBytes, _ := json.Marshal(statement)
	separate, _ := json.Marshal(sp.Envelope{Statement: statement, Signature: ed25519.Sign(control, append([]byte(sp.Domain), signedBytes...))})
	if root.WriteFile("drained-eof-"+statement.Binding+".json", separate, 0600) != nil {
		t.Fatal("redaction receipt")
	}
	check(true, false)
	s.NeedsRedaction = false
	replace()
	check(false, false)
	f.CPUMS++
	if _, e = a.Verify(ctx, new(sql.Tx), p, j, l, f); e == nil {
		t.Fatal("changed counters")
	}
	wrong := l
	wrong.Generation++
	if a.Stop(ctx, p, j, wrong) == nil {
		t.Fatal("different lease")
	}
	if _, e := a.Observe(ctx, p, j, l); e == nil {
		t.Fatal("missing separate recovery intent")
	}
	st := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: "recover", Binding: binding, Issued: now, Expires: now + 100, Result: json.RawMessage("true")}
	msg, _ := json.Marshal(st)
	file, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(control, append([]byte(sp.Domain), msg...))})
	if os.WriteFile(filepath.Join(tmp, "recover-"+binding+".json"), file, 0600) != nil {
		t.Fatal("intent")
	}
	if out, e := a.Observe(ctx, p, j, l); e != nil || out.Outcome != "uncertain" || out.CPUMS != m.CPUMS {
		t.Fatal("authorized recovery", e)
	}
	if root.Remove("launcher-stop-"+binding+".json") != nil || a.Stop(ctx, p, j, l) == nil {
		t.Fatal("revocation")
	}
	s.Stage = "development"
	if obs.Publish(root, key, s) != nil || a.Stop(ctx, p, j, l) == nil {
		t.Fatal("cross-stage")
	}
}
