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
	"syscall"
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
	e.cfg = Config{Deployment: dep.String(), StaticFiles: static, Observer: pub, MaxEntries: 100, MaxScanBytes: 60 << 20, ChainBudget: 20 * time.Second, RecordsGID: testGID()}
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
	resets  []string
	during  func(role string)
}

func (f *fakeRunner) Reset(ctx context.Context, unit string) error {
	f.resets = append(f.resets, unit)
	return nil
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
	if f.during != nil {
		f.during(r.Name)
	}
	if r.Name == f.fail {
		return nil, errors.New("exit 78")
	}
	if r.Output != "" {
		return []byte(`{"` + r.Name + `":true}`), nil
	}
	now := time.Now().Unix()
	st := sp.Statement{Deployment: f.e.cfg.Deployment, Purpose: "artifact-review", Binding: f.e.pending.Binding, Issued: now, Expires: now + 50, Result: json.RawMessage(`{}`)}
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
	gid := testGID()
	if err := Publish(records, proofs, name, envelope, 0); err == nil {
		t.Fatal("published with records group 0 (root:root, unreadable by the authority)")
	}
	if err := Publish(records, proofs, name, envelope, gid); err != nil {
		t.Fatal(err)
	}
	for d, mode := range map[string]os.FileMode{"records": 0o640, "proofs": 0o644} {
		path := filepath.Join(base, d, name)
		fi, err := os.Stat(path)
		if b, _ := os.ReadFile(path); err != nil || !bytes.Equal(b, envelope) || fi.Mode().Perm() != mode {
			t.Fatal("copy missing or wrong mode in", d)
		}
		if st := fi.Sys().(*syscall.Stat_t); d == "records" && st.Gid != gid {
			t.Fatalf("records copy group %d, want the authority group %d (S13)", st.Gid, gid)
		}
	}
	// Second copy fails → first copy removed. A directory already holding the
	// final name makes the link fail for every UID, root included (T1).
	os.Remove(filepath.Join(base, "records", name))
	os.Remove(filepath.Join(base, "proofs", name))
	os.Mkdir(filepath.Join(base, "proofs", name), 0o700)
	if err := Publish(records, proofs, name, envelope, gid); err == nil {
		t.Fatal("publish succeeded although the proofs copy could not be installed")
	}
	if _, err := os.Stat(filepath.Join(base, "records", name)); err == nil {
		t.Fatal("authority copy left behind after the proofs write failed")
	}
	if ents, _ := os.ReadDir(filepath.Join(base, "records")); len(ents) != 0 {
		t.Fatal("temporary file left in records")
	}
}

// S13: a group the process may not assign is refused, and nothing is left
// under the final name (root may assign any group, so this case needs non-root).
func TestPublishRefusesUnassignableGroup(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root may chown to any group; covered by the group check above")
	}
	base := t.TempDir()
	for _, d := range []string{"records", "proofs"} {
		os.Mkdir(filepath.Join(base, d), 0o700)
	}
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	proofs, _ := os.OpenRoot(filepath.Join(base, "proofs"))
	defer records.Close()
	defer proofs.Close()
	foreign := uint32(0x7ffffff0) // no user is a member of this group
	if Publish(records, proofs, "artifact-review-x.json", []byte("{}"), foreign) == nil {
		t.Fatal("published with a group the supervisor could not assign")
	}
	for _, d := range []string{"records", "proofs"} {
		if ents, _ := os.ReadDir(filepath.Join(base, d)); len(ents) != 0 {
			t.Fatal("file left in", d)
		}
	}
}

// Byte limit: archive bytes plus REAL unpacked bytes, refused early with a
// clear error; a small zip that inflates past the limit (declared sizes lie)
// is caught by streaming, not by headers.
func TestScanVolumeRefusedEarly(t *testing.T) {
	e := newEnv(t, 1, 1)
	e.cfg.MaxScanBytes = 1 << 20
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.Create("zeros.bin") // deflate: 2 MiB of zeros compresses to a few KiB
	f.Write(make([]byte, 2<<20))
	w.Close()
	dir := filepath.Join(e.spoolDir, e.name)
	src, _ := os.ReadFile(filepath.Join(dir, "input"))
	var req sp.ReviewRequest
	rb, _ := os.ReadFile(filepath.Join(dir, "request.json"))
	json.Unmarshal(rb, &req)
	art := src[req.SourceBytes:]
	src = src[:req.SourceBytes]
	_ = art
	req.SourceBytes = int64(b.Len())
	nb, _ := json.Marshal(req)
	os.Chmod(filepath.Join(dir, "request.json"), 0o600)
	os.Chmod(filepath.Join(dir, "input"), 0o600)
	os.WriteFile(filepath.Join(dir, "request.json"), nb, 0o400)
	os.WriteFile(filepath.Join(dir, "input"), append(b.Bytes(), art...), 0o400)
	if b.Len() > 1<<20 {
		t.Fatal("fixture should be small compressed")
	}
	_, err := Inspect(e.spool, e.name, e.cfg, time.Now())
	if err == nil || !strings.Contains(err.Error(), "scan volume exceeds 1048576 bytes") {
		t.Fatal("inflating archive not refused by real unpacked bytes:", err)
	}
	ok := newEnv(t, 1, 1)
	if _, err := Inspect(ok.spool, ok.name, ok.cfg, time.Now()); err != nil {
		t.Fatal("small artifact refused:", err)
	}
	zero := newEnv(t, 1, 1)
	zero.cfg.MaxScanBytes = 0
	if _, err := Inspect(zero.spool, zero.name, zero.cfg, time.Now()); err == nil {
		t.Fatal("missing scan byte limit must refuse")
	}
}

// testGID is a group Publish may assign: the process's own group, or, as root
// (whose group 0 Publish refuses on purpose), a fixed non-zero group that root
// may always assign (T2).
func testGID() uint32 {
	if g := os.Getgid(); g != 0 {
		return uint32(g)
	}
	return 4242
}

// Live defect (4d949dd): Complete's second review runs a fresh chain once the
// first receipt (60 s lifetime) expired; publishing its verified envelope for
// the same binding must replace the expired receipt, not fail with EEXIST.
func TestPublishReplacesExpiredReceipt(t *testing.T) {
	base := t.TempDir()
	for _, d := range []string{"records", "proofs"} {
		os.Mkdir(filepath.Join(base, d), 0o700)
	}
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	proofs, _ := os.OpenRoot(filepath.Join(base, "proofs"))
	defer records.Close()
	defer proofs.Close()
	name := "artifact-review-" + strings.Repeat("a", 64) + ".json"
	if err := Publish(records, proofs, name, []byte(`{"expired":true}`), testGID()); err != nil {
		t.Fatal(err)
	}
	fresh := []byte(`{"fresh":true}`)
	if err := Publish(records, proofs, name, fresh, testGID()); err != nil {
		t.Fatal("fresh receipt for the same binding refused:", err)
	}
	for _, d := range []string{"records", "proofs"} {
		if b, err := os.ReadFile(filepath.Join(base, d, name)); err != nil || !bytes.Equal(b, fresh) {
			t.Fatal("stale receipt kept in", d)
		}
		if ents, _ := os.ReadDir(filepath.Join(base, d)); len(ents) != 1 {
			t.Fatal("temporary file left in", d)
		}
	}
}
