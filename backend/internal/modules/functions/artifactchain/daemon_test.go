package artifactchain

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

type daemonEnv struct {
	*env
	d               Daemon
	records, proofs string
	r               *fakeRunner
}

func newDaemonEnv(t *testing.T) *daemonEnv {
	e := newEnv(t, 1, 1)
	base := t.TempDir()
	de := &daemonEnv{env: e, records: filepath.Join(base, "records"), proofs: filepath.Join(base, "proofs")}
	for _, d := range []string{de.records, de.proofs} {
		os.Mkdir(d, 0o700)
	}
	conf := filepath.Join(base, "clamd.conf")
	os.WriteFile(conf, []byte("AlertExceedsMax yes\n"), 0o600)
	h := sha256.Sum256([]byte("AlertExceedsMax yes\n"))
	p, _ := Inspect(e.spool, e.name, e.cfg, time.Now())
	e.pending = p
	de.r = &fakeRunner{t: t, e: e}
	de.d = Daemon{Paths: Paths{Spool: e.spoolDir, Proofs: de.proofs, Work: e.workDir, Records: de.records, ClamdConf: conf, ClamdConfSHA256: hex.EncodeToString(h[:])}, Config: e.cfg, Runner: de.r}
	return de
}

func (de *daemonEnv) published() bool {
	name := "artifact-review-" + de.pending.Binding + ".json"
	_, a := os.Stat(filepath.Join(de.records, name))
	_, b := os.Stat(filepath.Join(de.proofs, name))
	return a == nil && b == nil
}

// S1: a live .incoming-* upload next to a pending dir is neither processed nor deleted.
func TestIncomingUploadIsNeverTouched(t *testing.T) {
	de := newDaemonEnv(t)
	incoming := filepath.Join(de.spoolDir, ".incoming-123")
	os.Mkdir(incoming, 0o700)
	os.WriteFile(filepath.Join(incoming, "input"), []byte("partial upload"), 0o600)
	de.d.Pass(context.Background())
	if b, err := os.ReadFile(filepath.Join(incoming, "input")); err != nil || string(b) != "partial upload" {
		t.Fatal("the supervisor touched a live .incoming- upload")
	}
	if !de.published() {
		t.Fatal("pending chain was not published")
	}
	if _, err := os.Stat(filepath.Join(de.spoolDir, de.name)); err == nil {
		t.Fatal("handled pending dir not removed")
	}
	if fi, _ := os.Stat(filepath.Join(de.proofs, "artifact-review-"+de.pending.Binding+".json")); fi.Mode().Perm() != 0o644 {
		t.Fatal("proofs copy must be readable by the intake (0644)", fi.Mode())
	}
}

// S2: the intake may remove pending-* mid-chain: a normal refusal, nothing published.
func TestPendingVanishingMidChainIsARefusal(t *testing.T) {
	de := newDaemonEnv(t)
	de.r.during = func(role string) {
		if role == "scan" {
			os.RemoveAll(filepath.Join(de.spoolDir, de.name))
		}
	}
	de.d.Pass(context.Background())
	if de.published() {
		t.Fatal("published after the pending dir vanished")
	}
	if len(de.r.resets) != len(Roles) {
		t.Fatal("units not reset after the refused chain", de.r.resets)
	}
}

// S3: after a failure every role unit is stopped; Startup resets units and clears work leftovers.
func TestFailureAndStartupResetUnits(t *testing.T) {
	de := newDaemonEnv(t)
	de.r.fail = "verify"
	de.d.Pass(context.Background())
	if len(de.r.resets) != len(Roles) || de.published() {
		t.Fatal("failure handling", de.r.resets)
	}
	os.Mkdir(filepath.Join(de.workDir, "leftover"), 0o700)
	de.r.resets = nil
	if e := de.d.Startup(context.Background()); e != nil {
		t.Fatal(e)
	}
	if len(de.r.resets) != len(Roles) {
		t.Fatal("startup did not reset all units")
	}
	if names, _ := os.ReadDir(de.workDir); len(names) != 0 {
		t.Fatal("startup left work directories")
	}
}

// S4: intake restart between two chains (RuntimeDirectory recreated).
func TestIntakeRestartBetweenChains(t *testing.T) {
	de := newDaemonEnv(t)
	de.d.Pass(context.Background())
	if !de.published() {
		t.Fatal("first chain")
	}
	// the intake restarts: its runtime dir (spool + receipts) is deleted and recreated
	os.RemoveAll(de.proofs)
	os.RemoveAll(de.spoolDir)
	os.Mkdir(de.proofs, 0o700)
	os.Mkdir(de.spoolDir, 0o700)
	de2 := newEnv(t, 1, 1)
	os.Rename(filepath.Join(de2.spoolDir, de2.name), filepath.Join(de.spoolDir, de2.name))
	de.env.cfg.Deployment = de2.cfg.Deployment
	de.d.Config.Deployment = de2.cfg.Deployment
	de.env.pending, _ = Inspect(mustRoot(t, de.spoolDir), de2.name, de.d.Config, time.Now())
	de.d.Pass(context.Background())
	if !de.published() {
		t.Fatal("second chain after the intake restart was not published into the new receipts dir")
	}
}

func mustRoot(t *testing.T, p string) *os.Root {
	r, e := os.OpenRoot(p)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

// S6: publish only what the intake itself would accept (≤60 s, ≤ identity deadline).
func TestVerifyUsesTheIntakeRule(t *testing.T) {
	e := newEnv(t, 1, 1)
	p, _ := Inspect(e.spool, e.name, e.cfg, time.Now())
	mk := func(issued, expires int64) []byte {
		st := sp.Statement{Deployment: e.cfg.Deployment, Purpose: "artifact-review", Binding: p.Binding, Issued: issued, Expires: expires, Result: json.RawMessage(`{}`)}
		body, _ := json.Marshal(st)
		b, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(e.observer, append([]byte(sp.Domain), body...))})
		return b
	}
	now := time.Now().Unix()
	if _, err := Verify(e.cfg, p, mk(now, now+50), time.Now()); err != nil {
		t.Fatal("valid envelope refused", err)
	}
	if _, err := Verify(e.cfg, p, mk(now, now+61), time.Now()); err == nil {
		t.Fatal("lifetime above the intake's 60 s accepted")
	}
	if _, err := Verify(e.cfg, p, mk(now, p.Request.Identity.Deadline.Unix()+1), time.Now()); err == nil {
		t.Fatal("expiry after the identity deadline accepted")
	}
}

// S5: Go roles get GOMAXPROCS=2 and enough tasks for the runtime's threads.
func TestRolesBoundGoThreads(t *testing.T) {
	s := SystemdRunner{Users: map[string]string{"scan": "sfn-art-scan"}, ScanBin: "/b", ReviewBin: "/b", ClamdDir: "/run/clamav"}
	a, e := s.Args(Roles[1], map[string]string{}, 10*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	j := strings.Join(a, " ")
	if !strings.Contains(j, "Environment=GOMAXPROCS=2") || !strings.Contains(j, "TasksMax=64") {
		t.Fatal("thread bounds missing", j)
	}
}
