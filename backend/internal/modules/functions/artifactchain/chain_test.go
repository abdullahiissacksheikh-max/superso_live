package artifactchain

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func zipOf(t *testing.T, n int) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := 0; i < n; i++ {
		f, _ := w.Create(fmt.Sprintf("f%04d.py", i))
		f.Write([]byte("print(1)\n"))
	}
	w.Close()
	return b.Bytes()
}

type env struct {
	cfg               Config
	spool, work       *os.Root
	spoolDir, workDir string
	name              string
	pending           Pending
	observer          ed25519.PrivateKey
}

func newEnv(t *testing.T, sourceFiles, artifactFiles int) *env {
	base := t.TempDir()
	e := &env{spoolDir: filepath.Join(base, "spool"), workDir: filepath.Join(base, "work")}
	os.Mkdir(e.spoolDir, 0o700)
	os.Mkdir(e.workDir, 0o700)
	pub, priv, _ := ed25519.GenerateKey(nil)
	e.observer = priv
	dep := uuid.New()
	static := map[string]map[string]string{}
	for _, r := range Roles {
		static[r.Name] = map[string]string{}
		for _, n := range r.Static {
			static[r.Name][n] = "/etc/superso-artifact/" + r.Name + "/" + n
		}
	}
	e.cfg = Config{Deployment: dep.String(), StaticFiles: static, Observer: pub, MaxEntries: 100, ChainBudget: 20 * time.Second}
	src, art := zipOf(t, sourceFiles), zipOf(t, artifactFiles)
	req := sp.ReviewRequest{Schema: "x", Deployment: dep, SourceBytes: int64(len(src))}
	req.Identity.SizeBytes = int64(len(art))
	req.Identity.Deadline = time.Now().Add(time.Minute).UTC()
	e.name = "pending-" + strings.Repeat("ab", 32)
	dir := filepath.Join(e.spoolDir, e.name)
	os.Mkdir(dir, 0o700)
	rb, _ := json.Marshal(req)
	os.WriteFile(filepath.Join(dir, "request.json"), rb, 0o400)
	os.WriteFile(filepath.Join(dir, "object.json"), []byte(`{"KeyID":"g"}`), 0o400)
	os.WriteFile(filepath.Join(dir, "input"), append(src, art...), 0o400)
	e.spool, _ = os.OpenRoot(e.spoolDir)
	e.work, _ = os.OpenRoot(e.workDir)
	t.Cleanup(func() { e.spool.Close(); e.work.Close() })
	return e
}

type fakeRunner struct {
	t       *testing.T
	e       *env
	calls   []string
	fail    string
	stdinOK bool
}

func (f *fakeRunner) Run(ctx context.Context, r Role, creds map[string]string, stdin io.Reader) ([]byte, error) {
	f.calls = append(f.calls, r.Unit)
	want := append(append([]string{}, r.Inputs...), r.Static...)
	var got []string
	for k := range creds {
		got = append(got, k)
	}
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(want, ",") != strings.Join(got, ",") {
		f.t.Fatalf("%s got credentials %v want %v", r.Unit, got, want)
	}
	b, _ := io.ReadAll(stdin)
	f.stdinOK = int64(len(b)) == f.e.pending.Source+f.e.pending.Artifact
	if !f.stdinOK {
		f.t.Fatalf("%s stdin %d bytes", r.Unit, len(b))
	}
	if r.Name == f.fail {
		return nil, errors.New("exit 78")
	}
	if r.Output != "" {
		return []byte(`{"` + r.Name + `":true}`), nil
	}
	now := time.Now().Unix()
	st := sp.Statement{Deployment: f.e.cfg.Deployment, Purpose: "artifact-review", Binding: f.e.pending.Binding, Issued: now, Expires: now + 120, Result: json.RawMessage(`{}`)}
	body, _ := json.Marshal(st)
	return json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(f.e.observer, append([]byte(sp.Domain), body...))})
}

func TestChainRunsRolesInOrderWithExactCredentials(t *testing.T) {
	e := newEnv(t, 2, 3)
	p, err := Inspect(e.spool, e.name, e.cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	e.pending = p
	r := &fakeRunner{t: t, e: e}
	envelope, err := Run(context.Background(), r, e.cfg, e.spool, p, e.work, e.workDir, e.spoolDir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.calls, " ") != "superso-artifact-workload.service superso-artifact-scan.service superso-artifact-verify.service superso-artifact-manifest.service superso-artifact-observe.service" {
		t.Fatal("order", r.calls)
	}
	name, err := Verify(e.cfg, p, envelope, time.Now())
	if err != nil || name != "artifact-review-"+p.Binding+".json" {
		t.Fatal("verify", err)
	}
}

func TestChainStopsOnAnyRoleFailure(t *testing.T) {
	for _, role := range []string{"workload", "scan", "verify", "manifest", "observe"} {
		e := newEnv(t, 1, 1)
		p, _ := Inspect(e.spool, e.name, e.cfg, time.Now())
		e.pending = p
		r := &fakeRunner{t: t, e: e, fail: role}
		if _, err := Run(context.Background(), r, e.cfg, e.spool, p, e.work, e.workDir, e.spoolDir); err == nil {
			t.Fatal("chain continued after", role, "failed")
		}
	}
}

func TestPendingTreatedAsHostile(t *testing.T) {
	cases := map[string]func(e *env){
		"symlinked input": func(e *env) {
			p := filepath.Join(e.spoolDir, e.name, "input")
			os.Remove(p)
			os.Symlink("/etc/passwd", p)
		},
		"extra file":     func(e *env) { os.WriteFile(filepath.Join(e.spoolDir, e.name, "extra"), []byte("x"), 0o400) },
		"missing object": func(e *env) { os.Remove(filepath.Join(e.spoolDir, e.name, "object.json")) },
		"size mismatch": func(e *env) {
			f, _ := os.OpenFile(filepath.Join(e.spoolDir, e.name, "input"), os.O_APPEND|os.O_WRONLY, 0)
			f.Write([]byte("x"))
			f.Close()
		},
		"wrong deployment": func(e *env) { e.cfg.Deployment = uuid.NewString() },
		"bad name": func(e *env) {
			os.Rename(filepath.Join(e.spoolDir, e.name), filepath.Join(e.spoolDir, "pending-x"))
			e.name = "pending-x"
		},
		"symlinked dir": func(e *env) {
			real := filepath.Join(e.spoolDir, e.name)
			os.Rename(real, real+"-real")
			os.Symlink(real+"-real", real)
		},
	}
	for name, mutate := range cases {
		e := newEnv(t, 1, 1)
		os.Chmod(filepath.Join(e.spoolDir, e.name, "input"), 0o600)
		mutate(e)
		if _, err := Inspect(e.spool, e.name, e.cfg, time.Now()); err == nil {
			t.Fatal("inspect accepted:", name)
		}
	}
	e := newEnv(t, 1, 1)
	if _, err := Inspect(e.spool, e.name, e.cfg, time.Now().Add(2*time.Minute)); err == nil {
		t.Fatal("expired identity deadline accepted")
	}
}

func TestManyEntriesRefusedEarlyWithClearError(t *testing.T) {
	e := newEnv(t, 1, 101)
	_, err := Inspect(e.spool, e.name, e.cfg, time.Now())
	if err == nil || !strings.Contains(err.Error(), "archive has 101 entries, limit 100") {
		t.Fatal("many-entries archive not refused early with a clear error:", err)
	}
}

func TestVerifyBeforePublishAndAllOrNothing(t *testing.T) {
	e := newEnv(t, 1, 1)
	p, _ := Inspect(e.spool, e.name, e.cfg, time.Now())
	e.pending = p
	envelope, err := Run(context.Background(), &fakeRunner{t: t, e: e}, e.cfg, e.spool, p, e.work, e.workDir, e.spoolDir)
	if err != nil {
		t.Fatal(err)
	}
	// tampered / wrong-binding / expired envelopes are refused before any write
	var env sp.Envelope
	json.Unmarshal(envelope, &env)
	bad := env
	bad.Statement.Binding = strings.Repeat("0", 64)
	bb, _ := json.Marshal(bad)
	if _, err := Verify(e.cfg, p, bb, time.Now()); err == nil {
		t.Fatal("wrong binding accepted")
	}
	if _, err := Verify(e.cfg, p, envelope, time.Now().Add(10*time.Minute)); err == nil {
		t.Fatal("expired envelope accepted")
	}
	_, other, _ := ed25519.GenerateKey(nil)
	e2 := *e
	e2.cfg.Observer = other.Public().(ed25519.PublicKey)
	if _, err := Verify(e2.cfg, p, envelope, time.Now()); err == nil {
		t.Fatal("envelope from another key accepted")
	}
	name, _ := Verify(e.cfg, p, envelope, time.Now())
	base := t.TempDir()
	os.Mkdir(filepath.Join(base, "records"), 0o700)
	os.Mkdir(filepath.Join(base, "proofs"), 0o700)
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	proofs, _ := os.OpenRoot(filepath.Join(base, "proofs"))
	defer records.Close()
	defer proofs.Close()
	if err := Publish(records, proofs, name, envelope); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"records", "proofs"} {
		if b, _ := os.ReadFile(filepath.Join(base, d, name)); !bytes.Equal(b, envelope) {
			t.Fatal("copy missing in", d)
		}
	}
	// second copy fails → first copy removed
	os.Remove(filepath.Join(base, "records", name))
	os.Chmod(filepath.Join(base, "proofs"), 0o500)
	defer os.Chmod(filepath.Join(base, "proofs"), 0o700)
	os.Remove(filepath.Join(base, "proofs", name))
	if err := Publish(records, proofs, name, envelope); err == nil {
		t.Fatal("publish succeeded with an unwritable proofs view")
	}
	if _, err := os.Stat(filepath.Join(base, "records", name)); err == nil {
		t.Fatal("authority copy left behind after the proofs write failed")
	}
}
