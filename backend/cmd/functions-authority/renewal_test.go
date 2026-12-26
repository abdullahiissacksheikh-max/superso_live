package main

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// M1: a valid peer record with 30 s left and a job deadline 50 s ahead must
// be offered for renewal (it is still denied once), and the replacement record
// must then approve the same job.
func TestShortRecordIsOfferedForRenewal(t *testing.T) {
	cert := strings.Repeat("b", 64)
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	active, issuer, _ := ed25519.GenerateKey(nil)
	pub, observer, _ := ed25519.GenerateKey(nil)
	key, launcher, _ := ed25519.GenerateKey(nil)
	cfg := config{DispatchPolicy: true, ExecutionPolicy: true, Stage: "staging", Deployment: uuid.New(), Role: "physical", Seed: issuer.Seed(), Observer: pub, records: root, Launchers: map[string]obs.Pin{cert: {Pool: "execution", Runtime: "node-v1", Key: key}}}
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	p := w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: cert}
	now := time.Now().UTC()
	ex := uuid.New()
	j := w.Job{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Kind: "execution", ActorType: "application", ActorKeyID: id(), PolicyEpoch: 8, RuntimeID: uuid.New(), RuntimeKey: "node-v1", Runtime: w.Runtime{ID: "node-v1", Status: "qualified", ImageDigest: cert, AdapterDigest: cert, Protocol: "superso.functions/1"}, ResourceID: ex, ExecutionID: &ex, DeadlineAt: now.Add(30 * time.Second), DeploymentID: id(), ConfigurationID: id(), VersionID: id(), BuildID: id(), SourceID: id(), ArtifactID: id()}
	encode := func(v any) []byte {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	write := func(purpose, binding string, valid int64) string {
		st := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: purpose, Binding: binding, Issued: now.Unix(), Expires: now.Unix() + valid, Result: json.RawMessage("true")}
		packet := sp.Envelope{Statement: st, Signature: ed25519.Sign(observer, append([]byte(sp.Domain), encode(st)...))}
		path := purpose + "-" + binding + ".json"
		if e := root.WriteFile(path, encode(packet), 0600); e != nil {
			t.Fatal(e)
		}
		return path
	}
	check := func(purpose string, subject any, allow bool) {
		t.Helper()
		hash, e := scopeHash(subject)
		if e != nil {
			t.Fatal(e)
		}
		q := sp.Request{Deployment: cfg.Deployment.String(), Purpose: purpose, Challenge: uuid.NewString(), Binding: hash, Subject: encode(subject)}
		result, e := cfg.answer(root, q)
		if (e == nil) != allow {
			t.Fatal("decision", purpose, allow, e)
		}
		if !allow {
			return
		}
		var reply sp.Envelope
		if !exact(result, &reply) || reply.Statement.Purpose != q.Purpose || reply.Statement.Challenge != q.Challenge || reply.Statement.Binding != q.Binding || string(reply.Statement.Result) != "true" || !ed25519.Verify(active, append([]byte(sp.Domain), encode(reply.Statement)...), reply.Signature) {
			t.Fatal("unbound result")
		}
	}
	spDir := t.TempDir()
	spool, e := os.OpenRoot(spDir)
	if e != nil {
		t.Fatal(e)
	}
	defer spool.Close()
	cfg.Spool, cfg.spool = spDir, spool
	job := sp.QualifiedJob{Peer: p, Job: j}
	job.Job.DeadlineAt = now.Add(50 * time.Second)
	scope, e := cfg.cohort(job)
	if e != nil {
		t.Fatal(e)
	}
	write("execution-job", scope, 120)
	peer, _ := scopeHash(sp.PeerRuntime{Peer: p, Runtime: j.RuntimeKey})
	write("peer", peer, 30)
	check("job", job, false)
	if _, e := os.Stat(filepath.Join(spDir, "peer-"+peer+".json")); e != nil {
		t.Fatal("short peer record was not offered for renewal")
	}
	write("peer", peer, 120) // the observer replaces the still-valid record
	check("job", job, true)
	_ = strings.Repeat
	_ = ed25519.Sign
	_ = json.Marshal
	_ = uuid.New
	_ = obs.Pin{}
	_ = w.Peer{}
	_ = launcher
}

// M2: a temp offer left by an interrupted authority neither blocks that
// binding nor survives startup cleanup.
func TestInterruptedOfferIsCleanedAndRetried(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, raw := peerRequest(t, f.cfg.Deployment)
	leftover := ".offer-0000000000000000-peer-" + q.Binding + ".json"
	if e := os.WriteFile(filepath.Join(f.spDir, leftover), []byte("partial"), 0o640); e != nil {
		t.Fatal(e)
	}
	f.cfg.offer(q, raw)
	if _, e := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json")); e != nil {
		t.Fatal("leftover temp blocked the offer")
	}
	cleanSpool(f.spool)
	if _, e := os.Stat(filepath.Join(f.spDir, leftover)); e == nil {
		t.Fatal("leftover survived startup cleanup")
	}
	if _, e := os.Stat(filepath.Join(f.spDir, "peer-"+q.Binding+".json")); e != nil {
		t.Fatal("cleanup removed a complete offer")
	}
}
