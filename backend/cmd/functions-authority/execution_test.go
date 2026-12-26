package main

import (
	"bytes"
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

func TestExactExecutionCohortRequiresIndependentEvidence(t *testing.T) {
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
	candidate := sp.QualifiedJob{Peer: p, Job: j}
	for _, c := range []struct {
		stage, environment string
		ok                 bool
	}{{"staging", "development", true}, {"production", "development", true}, {"production", "production", true}, {"staging", "production", false}, {"development", "production", false}} {
		subject := candidate
		subject.Job.Environment = c.environment
		if (validExecution(c.stage, subject) == nil) != c.ok {
			t.Fatal("execution stage scope", c.stage, c.environment)
		}
	}
	scope, e := cfg.cohort(candidate)
	if e != nil {
		t.Fatal(e)
	}
	check("job", candidate, false)
	// An exact legacy receipt must not turn a missing deployment policy into approval.
	old, _ := scopeHash(candidate)
	write("job", old, 120)
	check("job", candidate, false)
	write("execution-job", scope, 120)
	check("job", candidate, false)
	peer, _ := scopeHash(sp.PeerRuntime{Peer: p, Runtime: j.RuntimeKey})
	write("peer", peer, 5)
	check("job", candidate, false)
	peerPath := write("peer", peer, 120)
	check("job", candidate, true)
	next := candidate
	next.Job.ID = uuid.New()
	next.Job.ExecutionID = id()
	next.Job.ResourceID = *next.Job.ExecutionID
	next.Job.DeadlineAt = now.Add(28 * time.Second)
	check("job", next, true)
	for _, change := range []func(*sp.QualifiedJob){
		func(b *sp.QualifiedJob) { b.Job.PolicyEpoch++ },
		func(b *sp.QualifiedJob) { b.Job.ConfigurationID = id() },
		func(b *sp.QualifiedJob) { b.Job.ProjectID = uuid.New() },
		func(b *sp.QualifiedJob) { b.Job.ActorKeyID = id() },
		func(b *sp.QualifiedJob) { b.Job.DeadlineAt = now.Add(5 * time.Minute) },
		func(b *sp.QualifiedJob) { b.Job.Runtime.ImageDigest = strings.Repeat("c", 64) },
		func(b *sp.QualifiedJob) { b.Job.Environment = "production" },
		func(b *sp.QualifiedJob) { b.Peer.ID = uuid.New() },
	} {
		other := next
		change(&other)
		check("job", other, false)
	}
	if root.Remove(peerPath) != nil {
		t.Fatal("withdraw peer")
	}
	check("job", candidate, false)
	l := w.Lease{JobID: j.ID, Kind: p.Pool, LeaseID: uuid.New(), ProjectID: j.ProjectID, FunctionID: j.FunctionID, Environment: j.Environment, Generation: 1, ResourceID: j.ResourceID, ExecutionAttemptID: id(), DeadlineAt: j.DeadlineAt, ArtifactID: j.ArtifactID, SourceID: j.SourceID}
	b, e := w.PhysicalScope(p, j, l)
	if e != nil {
		t.Fatal(e)
	}
	physicalConfig := cfg
	cfg.Role, cfg.Launchers, cfg.ExecutionPolicy = "policy", nil, false
	lease := b
	lease.Lease.ExpiresAt = now.Add(10 * time.Second)
	template := candidate
	template.Job.ID, template.Job.ResourceID, template.Job.ExecutionID, template.Job.DeadlineAt = uuid.Nil, uuid.Nil, nil, time.Time{}
	raw := encode(struct {
		Scope           DispatchScope
		Issued, Expires int64
	}{DispatchScope{cfg.Stage, cfg.Deployment, template, "artifact"}, now.Unix(), now.Unix() + 120})
	msg, err := prepare(bytes.NewReader(raw), "execution-assignment")
	var statement sp.Statement
	if err != nil || !exact(bytes.TrimPrefix(msg, []byte(sp.Domain)), &statement) {
		t.Fatal("assignment template", err)
	}
	write(statement.Purpose, statement.Binding, 120)
	check("assignment", []any{lease, "artifact"}, true)
	check("assignment", []any{lease, "other"}, false)
	lease.Lease.ExecutionAttemptID = nil
	check("assignment", []any{lease, "artifact"}, false)
	cfg = physicalConfig
	binding, _ := w.PhysicalDigest(p, j, l)
	intent := write("execution-recover", scope, 120)
	check("recover", b, false)
	measured := obs.Stop{VMID: uuid.NewString(), ImageSHA256: cert, ApplicationSHA256: cert, SourceID: *j.SourceID, Stage: cfg.Stage, Certificate: cert, Pool: p.Pool, Runtime: j.RuntimeKey, Binding: binding, Deployment: cfg.Deployment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, JobID: j.ID, LeaseID: l.LeaseID, BuildID: *j.BuildID, ApplicationDeployment: j.DeploymentID, ExecutionID: j.ExecutionID, AttemptID: l.ExecutionAttemptID, Generation: l.Generation, Issued: now.Unix(), Expires: now.Unix() + 90, Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 128, CPUMillis: 500, MaxDurationMS: 30000}, DurationMS: 60, PeakMemoryBytes: 8192}}
	if obs.Publish(root, launcher, measured) != nil {
		t.Fatal("observation")
	}
	check("recover", b, true)
	other := b
	other.Lease.Generation++
	check("recover", other, false)
	if root.Remove(intent) != nil {
		t.Fatal("withdraw intent")
	}
	check("recover", b, false)
}

func TestFractionalJobDeadlineReceipt(t *testing.T) {
	second := time.Unix(1800000000, 0).UTC()
	for _, ns := range []int{0, 1, 850000000, 999999999} {
		deadline := second.Add(time.Duration(ns))
		got := throughSecond(deadline)
		if ns == 0 && got != second.Unix() || ns != 0 && got != second.Unix()+1 || time.Unix(got, 0).Before(deadline) {
			t.Fatal("incorrect exclusive expiry", ns, got)
		}
	}
}
