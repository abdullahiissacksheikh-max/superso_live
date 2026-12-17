package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	"superso.io/core/internal/modules/functions/management"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// The live policy callbacks use independent UDS issuers and generated fixture
// keys. SQL lease and capability validation run separately in workerengine.
func TestBrokerProfileRequiresLiveJob(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "broker-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	cert := strings.Repeat("b", 64)
	_, online, _ := ed25519.GenerateKey(nil)
	_, phys, _ := ed25519.GenerateKey(nil)
	pub, signer, _ := ed25519.GenerateKey(nil)
	physicalPub, physicalSigner, _ := ed25519.GenerateKey(nil)
	launcher, _, _ := ed25519.GenerateKey(nil)
	cfg := config{Stage: "staging", Deployment: uuid.New(), Role: "policy", Seed: online.Seed(), Observer: pub, Socket: filepath.Join(dir, "policy")}
	pin := obs.Pin{Pool: "execution", Runtime: "node-v1", Key: launcher}
	physical := config{Stage: cfg.Stage, Deployment: cfg.Deployment, Role: "physical", ExecutionPolicy: true, Seed: phys.Seed(), Observer: physicalPub, Socket: filepath.Join(dir, "physical"), Launchers: map[string]obs.Pin{cert: pin}}
	policy := sp.Policy{Stage: cfg.Stage, Proof: readinessEndpoint(t, cfg, root), BrokerEvidence: readinessEndpoint(t, physical, root)}
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	p := w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: cert}
	now := time.Now().UTC()
	j := w.Job{ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Kind: "execution", ActorType: "application", ActorKeyID: id(), PolicyEpoch: 8, RuntimeID: uuid.New(), RuntimeKey: "node-v1", Runtime: w.Runtime{ID: "node-v1", Status: "qualified", ImageDigest: cert, AdapterDigest: cert, Protocol: "superso.functions/1"}, DeploymentID: id(), ConfigurationID: id(), VersionID: id(), BuildID: id(), SourceID: id(), ArtifactID: id()}
	template := sp.QualifiedJob{Peer: p, Job: j}
	grant := []management.Grant{{Service: "storage", Actions: []string{"read"}, Resources: []string{"files/metadata/" + uuid.NewString()}, Mode: "service", MaxCalls: 2}}
	configBody := management.ConfigurationCreate{Grants: grant}
	digest, _ := scopeHash(configBody)
	snap, policyHash, e := broker.CanonicalPolicy(broker.PolicySnapshot{EvidenceSHA256: cert, Project: grant, Environment: grant, Admitted: grant, Current: grant, MaxCalls: 2, MaxOutstanding: 1, MaxRequestBytes: 1024, MaxResponseBytes: 1024})
	if e != nil {
		t.Fatal(e)
	}
	encode := func(v any) []byte {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	install := func(purpose string, input any, k ed25519.PrivateKey) string {
		t.Helper()
		raw, e := prepare(bytes.NewReader(encode(input)), purpose)
		if e != nil {
			t.Fatal("prepare", purpose, e)
		}
		proof := struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{raw, ed25519.Sign(k, raw), k.Public().(ed25519.PublicKey)}
		packet, e := assemble(bytes.NewReader(encode(proof)))
		if e != nil {
			t.Fatal("assemble", purpose, e)
		}
		var env sp.Envelope
		if !exact(packet, &env) {
			t.Fatal("packet")
		}
		name := purpose + "-" + env.Statement.Binding + ".json"
		if root.WriteFile(name, packet, 0600) != nil {
			t.Fatal("write")
		}
		return name
	}
	approved := brokerApproval{Deployment: cfg.Deployment, Profile: sp.BrokerProfile{Stage: cfg.Stage, Subject: template, ConfigurationSHA256: digest}, Snapshot: &snap, Issued: now.Unix(), Expires: now.Unix() + 120}
	install("broker-profile", approved, signer)
	approved.Snapshot = nil
	approved.Profile.PolicySHA256 = policyHash
	approved.Profile.OperationKeyID = "fingerprint"
	op := install("broker-fingerprint", approved, signer)
	if _, e = prepare(bytes.NewReader(encode(approved)), "broker-profile"); e == nil {
		t.Fatal("purpose drift")
	}
	physicalScope := PolicyInput{Stage: cfg.Stage, Deployment: cfg.Deployment, Pin: pin, Subject: template, Issued: now.Unix(), Expires: now.Unix() + 120}
	install("peer", physicalScope, physicalSigner)
	makeScope := func() broker.Scope {
		live := j
		live.ID, live.ResourceID, live.DeadlineAt = uuid.New(), uuid.New(), now.Add(30*time.Second)
		live.ExecutionID = &live.ResourceID
		return broker.Scope{Peer: p, Job: live, Lease: w.Lease{JobID: live.ID, LeaseID: uuid.New(), Kind: j.Kind, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, ResourceID: live.ResourceID, Generation: 1, DeadlineAt: live.DeadlineAt, SourceID: j.SourceID, ArtifactID: j.ArtifactID, ExecutionAttemptID: id()}}
	}
	ctx, tx := context.Background(), new(sql.Tx)
	s := makeScope()
	check := func(s broker.Scope, c management.ConfigurationCreate, allow bool) {
		t.Helper()
		result, e := policy.Snapshot(ctx, tx, s, c)
		if (e == nil) != allow || allow && !bytes.Equal(encode(result), encode(snap)) {
			t.Fatal("policy", allow, e)
		}
	}
	check(s, configBody, false)
	job := install("execution-job", physicalScope, physicalSigner)
	check(s, configBody, true)
	check(makeScope(), configBody, true)
	check(s, management.ConfigurationCreate{}, false)
	changed := s
	changed.Job.ActorKeyID = id()
	check(changed, configBody, false)
	changed = s
	changed.Job.PolicyEpoch++
	check(changed, configBody, false)
	changed = s
	changed.Job.DeadlineAt = now.Add(-time.Second)
	changed.Lease.DeadlineAt = changed.Job.DeadlineAt
	check(changed, configBody, false)
	if policy.Allow(ctx, tx, s, "fingerprint") == nil {
		t.Fatal("missing claims")
	}
	c := brokercap.Claims{Version: brokercap.Version, Audience: brokercap.Audience, KeyID: "fixture", Issuer: cfg.Deployment.String(), TokenID: uuid.New(), IssuedAt: now, ExpiresAt: s.Job.DeadlineAt, WorkerID: p.ID, Pool: p.Pool, CertificateFingerprint: cert, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID, ConfigurationID: *j.ConfigurationID, ConfigurationRevision: 1, ExecutionID: s.Job.ResourceID, AttemptID: *s.Lease.ExecutionAttemptID, JobID: s.Job.ID, LeaseID: s.Lease.LeaseID, Generation: 1, PolicyEpoch: j.PolicyEpoch, RuntimeID: j.RuntimeID, VersionID: *j.VersionID, ArtifactID: *j.ArtifactID, ActorType: j.ActorType, ActorKeyID: *j.ActorKeyID, ConfigurationSHA256: digest, PolicySHA256: policyHash, GrantsSHA256: cert, MaxCalls: 2, MaxOutstanding: 1, MaxRequestBytes: 1024, MaxResponseBytes: 1024}
	s.Claims = c
	check(s, configBody, true)
	if policy.Allow(ctx, tx, s, "fingerprint") != nil || policy.Allow(ctx, tx, s, "other") == nil {
		t.Fatal("operation pin")
	}
	changed = s
	changed.Claims.PolicySHA256 = cert
	if policy.Allow(ctx, tx, changed, "fingerprint") == nil {
		t.Fatal("policy substitution")
	}
	changed = s
	changed.Claims.AttemptID = uuid.New()
	check(changed, configBody, false)
	if root.Remove(op) != nil || policy.Allow(ctx, tx, s, "fingerprint") == nil {
		t.Fatal("key withdrawal")
	}
	if root.Remove(job) != nil {
		t.Fatal("revoke")
	}
	check(s, configBody, false)
}
