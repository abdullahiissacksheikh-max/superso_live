package main

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// P6: the physical authority forwards recover-unmetered exactly, for build and
// readiness subjects of a pinned launcher only, and only with the observer's
// record for that exact binding.
func TestRecoverUnmeteredRouting(t *testing.T) {
	cert := strings.Repeat("c", 64)
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	active, issuer, _ := ed25519.GenerateKey(nil)
	pub, observer, _ := ed25519.GenerateKey(nil)
	key, _, _ := ed25519.GenerateKey(nil)
	cfg := config{ExecutionPolicy: true, Stage: "staging", Deployment: uuid.New(), Role: "physical", Seed: issuer.Seed(), Observer: pub, records: root,
		Launchers: map[string]obs.Pin{cert: {Pool: "readiness", Runtime: "node-v1", Key: key}}}
	if role("recover-unmetered") != "physical" || !sp.ProjectsSubject("recover-unmetered") {
		t.Fatal("wire contract")
	}
	dep, build, source := uuid.New(), uuid.New(), uuid.New()
	job := w.Job{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Kind: "readiness", RuntimeKey: "node-v1", ResourceID: dep, DeploymentID: &dep, BuildID: &build, SourceID: &source}
	lease := w.Lease{JobID: job.ID, LeaseID: uuid.New(), Kind: "readiness", ProjectID: job.ProjectID, Environment: "development", FunctionID: job.FunctionID, ResourceID: dep, Generation: 1}
	subject, e := w.PhysicalScope(w.Peer{ID: uuid.New(), Pool: "readiness", CertificateFingerprint: cert}, job, lease)
	if e != nil {
		t.Fatal(e)
	}
	encode := func(v any) []byte { b, _ := json.Marshal(v); return b }
	ask := func(s w.Physical) ([]byte, error) {
		hash, _ := scopeHash(s)
		return cfg.answer(root, sp.Request{Deployment: cfg.Deployment.String(), Purpose: "recover-unmetered", Challenge: uuid.NewString(), Binding: hash, Subject: encode(s)})
	}
	if _, e := ask(subject); e == nil {
		t.Fatal("signed without an observer record")
	}
	hash, _ := scopeHash(subject)
	now := time.Now().Unix()
	st := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: "recover-unmetered", Binding: hash, Issued: now, Expires: now + 60, Result: json.RawMessage("true")}
	if root.WriteFile("recover-unmetered-"+hash+".json", encode(sp.Envelope{Statement: st, Signature: ed25519.Sign(observer, append([]byte(sp.Domain), encode(st)...))}), 0600) != nil {
		t.Fatal("record")
	}
	result, e := ask(subject)
	var reply sp.Envelope
	if e != nil || !exact(result, &reply) || reply.Statement.Purpose != "recover-unmetered" || !ed25519.Verify(active, append([]byte(sp.Domain), encode(reply.Statement)...), reply.Signature) {
		t.Fatal("unmetered decision", e)
	}
	other := subject
	other.Peer.CertificateFingerprint = strings.Repeat("d", 64)
	ex := subject
	ex.Job.Kind, ex.Lease.Kind, ex.Peer.Pool = "execution", "execution", "execution"
	token := subject
	token.Lease.LeaseToken = "secret"
	for name, s := range map[string]w.Physical{"unpinned launcher": other, "execution": ex, "bearer token": token} {
		if _, e := ask(s); e == nil {
			t.Fatal(name, "accepted")
		}
	}
}
