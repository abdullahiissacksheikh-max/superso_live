package main

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type spoolFixture struct {
	cfg              config
	records, spool   *os.Root
	recordDir, spDir string
	observer         ed25519.PrivateKey
}

func newSpoolFixture(t *testing.T, enabled bool) spoolFixture {
	t.Helper()
	base := t.TempDir()
	recordDir, spDir := filepath.Join(base, "records"), filepath.Join(base, "spool")
	for _, d := range []string{recordDir, spDir, filepath.Join(base, "sock")} {
		if e := os.Mkdir(d, 0o700); e != nil {
			t.Fatal(e)
		}
	}
	records, e := os.OpenRoot(recordDir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { records.Close() })
	pub, private, _ := ed25519.GenerateKey(nil)
	_, issuer, _ := ed25519.GenerateKey(nil)
	cfg := config{Deployment: uuid.New(), Stage: "staging", Role: "physical", Socket: filepath.Join(base, "sock", "a.sock"), Directory: recordDir, Observer: pub, Seed: issuer.Seed()}
	f := spoolFixture{cfg: cfg, records: records, recordDir: recordDir, spDir: spDir, observer: private}
	if enabled {
		f.cfg.Spool = spDir
		if f.spool, e = os.OpenRoot(spDir); e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.spool.Close() })
		f.cfg.spool = f.spool
	}
	return f
}

func peerRequest(t *testing.T, deployment uuid.UUID) (sp.Request, []byte) {
	raw, e := json.Marshal(sp.PeerRuntime{Peer: w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: fmt.Sprintf("%064x", 7)}, Runtime: "python-v1"})
	if e != nil {
		t.Fatal(e)
	}
	return sp.Request{Deployment: deployment.String(), Purpose: "peer", Binding: hashBytes(raw), Challenge: uuid.NewString(), Subject: raw}, raw
}

func (f spoolFixture) sign(t *testing.T, purpose, binding string, lifetime int64) {
	now := time.Now().Unix()
	st := sp.Statement{Deployment: f.cfg.Deployment.String(), Purpose: purpose, Binding: binding, Issued: now, Expires: now + lifetime, Result: json.RawMessage("true")}
	body, _ := json.Marshal(st)
	packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(f.observer, append([]byte(sp.Domain), body...))})
	if e := f.records.WriteFile(purpose+"-"+binding+".json", packet, 0o640); e != nil {
		t.Fatal(e)
	}
}

func TestSpoolOffByDefault(t *testing.T) {
	f := newSpoolFixture(t, false)
	q, _ := peerRequest(t, f.cfg.Deployment)
	if _, e := f.cfg.answer(f.records, q); e == nil {
		t.Fatal("unsigned peer answered")
	}
	for _, d := range []string{f.recordDir, f.spDir} {
		if names, _ := os.ReadDir(d); len(names) != 0 {
			t.Fatal("spool disabled but files written in", d)
		}
	}
}

func TestSpoolOffersExactPreimageAndStillDenies(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, raw := peerRequest(t, f.cfg.Deployment)
	if _, e := f.cfg.answer(f.records, q); e == nil {
		t.Fatal("spool must never grant")
	}
	b, e := os.ReadFile(filepath.Join(f.spDir, "peer-"+q.Binding+".json"))
	if e != nil {
		t.Fatal("no offer", e)
	}
	var got spoolEntry
	if json.Unmarshal(b, &got) != nil || got.Purpose != "peer" || got.Binding != q.Binding || got.Deployment != q.Deployment || string(got.Subject) != string(raw) || hashBytes(got.Subject) != got.Binding {
		t.Fatal("offer mismatch", string(b))
	}
	if st, _ := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json")); st.Mode().Perm() != 0o640 {
		t.Fatal("offer mode", st.Mode())
	}
	// A repeated denial does not rewrite the pending offer.
	before, _ := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json"))
	_, _ = f.cfg.answer(f.records, q)
	after, _ := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json"))
	if !os.SameFile(before, after) {
		t.Fatal("pending offer replaced")
	}
	// The observer's signed record makes the same request succeed.
	f.sign(t, "peer", q.Binding, 120)
	reply, e := f.cfg.answer(f.records, q)
	if e != nil {
		t.Fatal("signed record refused", e)
	}
	var env sp.Envelope
	if json.Unmarshal(reply, &env) != nil || env.Statement.Challenge != q.Challenge {
		t.Fatal("reply")
	}
	issuer := ed25519.NewKeyFromSeed(f.cfg.Seed).Public().(ed25519.PublicKey)
	body, _ := json.Marshal(env.Statement)
	if !ed25519.Verify(issuer, append([]byte(sp.Domain), body...), env.Signature) {
		t.Fatal("issuer signature")
	}
}

func TestSpoolRefusesMismatchedPreimageAndFullSpool(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, raw := peerRequest(t, f.cfg.Deployment)
	f.cfg.offer(q, append(raw, ' '))
	if names, _ := os.ReadDir(f.spDir); len(names) != 0 {
		t.Fatal("mismatched preimage spooled")
	}
	for i := 0; i < spoolMaxEntries; i++ {
		if e := os.WriteFile(filepath.Join(f.spDir, fmt.Sprintf("x-%d", i)), nil, 0o600); e != nil {
			t.Fatal(e)
		}
	}
	f.cfg.offer(q, raw)
	if _, e := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json")); e == nil {
		t.Fatal("full spool accepted an offer")
	}
}

func TestSpoolRecordLifetimeAndRevocation(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, _ := peerRequest(t, f.cfg.Deployment)
	f.sign(t, "peer", q.Binding, 301)
	if _, e := f.cfg.answer(f.records, q); e == nil {
		t.Fatal("record longer than 300 s accepted")
	}
	f.sign(t, "peer", q.Binding, 120)
	if _, e := f.cfg.answer(f.records, q); e != nil {
		t.Fatal("valid record refused")
	}
	if e := f.records.Remove("peer-" + q.Binding + ".json"); e != nil {
		t.Fatal(e)
	}
	if _, e := f.cfg.answer(f.records, q); e == nil {
		t.Fatal("unlinked record still honoured")
	}
}

func TestSpoolPathValidation(t *testing.T) {
	f := newSpoolFixture(t, false)
	for _, bad := range []string{"relative", f.recordDir, filepath.Join(f.recordDir, "inner"), filepath.Dir(f.cfg.Socket), f.spDir + "/"} {
		c := f.cfg
		c.Spool = bad
		if bad == filepath.Join(f.recordDir, "inner") {
			_ = os.Mkdir(bad, 0o700)
		}
		if c.validSpool() {
			t.Fatal("accepted spool", bad)
		}
	}
	c := f.cfg
	c.Spool = f.spDir
	if !c.validSpool() {
		t.Fatal("separate spool refused")
	}
	if e := os.Chmod(f.spDir, 0o703); e != nil {
		t.Fatal(e)
	}
	if c.validSpool() {
		t.Fatal("world-writable spool accepted")
	}
}
