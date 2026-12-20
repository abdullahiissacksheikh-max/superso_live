package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func readinessEndpoint(t *testing.T, c config, root *os.Root) *sp.Authority {
	t.Helper()
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: c.Socket, Net: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	if os.Chmod(c.Socket, 0600) != nil {
		t.Fatal("mode")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, e := l.AcceptUnix()
			if e != nil {
				return
			}
			c.handle(root, conn)
		}
	}()
	t.Cleanup(func() { l.Close(); <-done })
	a, e := sp.Connect(filepath.Dir(c.Socket), c.Socket, c.Deployment, ed25519.NewKeyFromSeed(c.Seed).Public().(ed25519.PublicKey))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

// Real challenge sockets and generated in-test keys. No guest, scanner,
// independent field evidence or SQL transaction is simulated as qualified.
func TestIndependentReadinessIssuerAndMeasuredRelease(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "ready-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	observer, signer, _ := ed25519.GenerateKey(nil)
	public, profileKey, _ := ed25519.GenerateKey(nil)
	_, challenge, _ := ed25519.GenerateKey(nil)
	_, physical, _ := ed25519.GenerateKey(nil)
	launcher, vm, _ := ed25519.GenerateKey(nil)
	digest := strings.Repeat("a", 64)
	cfg := config{DispatchPolicy: true, Stage: "staging", Deployment: uuid.New(), Role: "policy", Socket: filepath.Join(dir, "policy"), Observer: observer, Seed: challenge.Seed(), Readiness: &ReadinessIssuer{KeyID: "probe", Seed: profileKey.Seed(), MaxProjectPending: 1, MaxGlobalPending: 3, EvidenceSHA256: digest}}
	alias := cfg
	alias.ArtifactObserver = profileKey.Public().(ed25519.PublicKey)
	if !cfg.validIssuer() || alias.validIssuer() {
		t.Fatal("artifact observer cannot be a readiness signer")
	}
	physicalObserver, physicalSigner, _ := ed25519.GenerateKey(nil)
	authority := config{Observer: physicalObserver, DispatchPolicy: true, records: root, Stage: cfg.Stage, Deployment: cfg.Deployment, Role: "physical", Socket: filepath.Join(dir, "physical"), Seed: physical.Seed(), Launchers: map[string]obs.Pin{digest: {Key: launcher, Pool: "readiness", Runtime: "node-v1"}}}
	policy := sp.Policy{Proof: readinessEndpoint(t, cfg, root), ReadinessEvidence: readinessEndpoint(t, authority, root)}
	b := d.Candidate{Environment: "development", ProjectID: uuid.New(), FunctionID: uuid.New(), ArtifactID: uuid.New(), VersionID: uuid.New(), RuntimeID: uuid.New(), ConfigurationID: uuid.New(), RuntimeKey: "node-v1", Language: "javascript", Family: "node", OS: "linux", Arch: "amd64", RuntimeImageSHA256: digest, AdapterSHA256: digest, ConfigurationHash: digest, ConfigurationSnapshotSHA256: digest, ArtifactSHA256: digest, ManifestSHA256: digest, Resources: d.Resources{MemoryMiB: 256, CPUMillis: 500, PIDs: 64, DeadlineSeconds: 30, TmpMiB: 32, LogBytes: 1 << 20}}
	scope := cfg.Readiness.scope(cfg, public, b)
	grant := func(purpose string) string {
		now := time.Now().Unix()
		input, _ := json.Marshal(struct {
			Scope           ReadinessScope
			Issued, Expires int64
		}{scope, now, now + 120})
		msg, e := prepare(bytes.NewReader(input), purpose)
		if e != nil {
			t.Fatal("prepare", e)
		}
		raw, _ := json.Marshal(struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{msg, ed25519.Sign(signer, msg), observer})
		receipt, e := assemble(bytes.NewReader(raw))
		if e != nil {
			t.Fatal("assemble", e)
		}
		hash, _ := scopeHash(scope)
		name := filepath.Join(dir, purpose+"-"+hash+".json")
		if os.WriteFile(name, receipt, 0600) != nil {
			t.Fatal("write")
		}
		return name
	}
	grant("readiness-admit")
	b.JobID, b.DeploymentID, b.DeadlineAt = uuid.New(), uuid.New(), time.Now().UTC().Add(28*time.Second)
	ctx, tx := context.Background(), new(sql.Tx)
	signed, e := policy.Validate(ctx, tx, b)
	if e != nil {
		t.Fatal("issuance", e)
	}
	raw, _ := json.Marshal(signed)
	sha, _ := scopeHash(signed)
	p, e := d.ParseRecordedProfile(raw, sha, map[string]ed25519.PublicKey{"probe": public})
	if e != nil || p.Candidate != b {
		t.Fatal("recorded", e)
	}
	changed := b
	changed.PolicyEpoch++
	if _, e := policy.Validate(ctx, tx, changed); e == nil {
		t.Fatal("stale grant")
	}
	changed = b
	changed.DeadlineAt = time.Now().UTC().Add(40 * time.Second)
	if _, e := policy.Validate(ctx, tx, changed); e == nil {
		t.Fatal("overlong deadline")
	}
	build, source := uuid.New(), uuid.New()
	peer := w.Peer{ID: uuid.New(), Pool: "readiness", CertificateFingerprint: digest}
	j := w.Job{ProjectID: b.ProjectID, Environment: b.Environment, Kind: peer.Pool, FunctionID: b.FunctionID, ResourceID: b.DeploymentID, ID: b.JobID, DeploymentID: &b.DeploymentID, VersionID: &b.VersionID, SourceID: &source, BuildID: &build, RuntimeKey: b.RuntimeKey, ReadinessProfile: &p, ReadinessProfileDigest: sha, DeadlineAt: b.DeadlineAt}
	j.RuntimeID, j.ArtifactID, j.ConfigurationID = b.RuntimeID, &b.ArtifactID, &b.ConfigurationID
	j.Runtime = w.Runtime{ID: b.RuntimeKey, Status: "qualified", Protocol: p.Protocol, Family: b.Family, Language: b.Language, OS: b.OS, Arch: b.Arch, ImageDigest: b.RuntimeImageSHA256, AdapterDigest: b.AdapterSHA256}
	l := w.Lease{JobID: j.ID, Generation: 1, Kind: j.Kind, ProjectID: j.ProjectID, FunctionID: j.FunctionID, ResourceID: j.ResourceID, LeaseID: uuid.New(), LeaseToken: "fixture", Environment: b.Environment}
	l.SourceID, l.ArtifactID, l.DeadlineAt, l.ExpiresAt = j.SourceID, j.ArtifactID, j.DeadlineAt, time.Now().UTC().Add(10*time.Second)
	add := func(purpose, key string, sign ed25519.PrivateKey) string {
		t.Helper()
		input := DispatchScope{Stage: cfg.Stage, Deployment: cfg.Deployment, Subject: sp.QualifiedJob{Peer: peer, Job: j}, ArtifactKeyID: key}
		subject := &input.Subject.Job
		template := *subject.ReadinessProfile
		template.Candidate.JobID, template.Candidate.DeploymentID = uuid.Nil, uuid.Nil
		template.Candidate.DeadlineAt, template.IssuedAt, template.ExpiresAt = time.Time{}, time.Time{}, time.Time{}
		subject.ReadinessProfile, subject.ReadinessProfileDigest, subject.DeploymentID = &template, "", nil
		subject.ID, subject.ResourceID, subject.DeadlineAt = uuid.Nil, uuid.Nil, time.Time{}
		now := time.Now().Unix()
		raw, _ := json.Marshal(struct {
			Scope           DispatchScope
			Issued, Expires int64
		}{input, now, now + 120})
		msg, e := prepare(bytes.NewReader(raw), purpose)
		if e != nil {
			t.Fatal("scope", purpose, e)
		}
		raw, _ = json.Marshal(struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{msg, ed25519.Sign(sign, msg), sign.Public().(ed25519.PublicKey)})
		packet, e := assemble(bytes.NewReader(raw))
		var grant sp.Envelope
		if e != nil || !exact(packet, &grant) {
			t.Fatal("grant", purpose, e)
		}
		name := grant.Statement.Purpose + "-" + grant.Statement.Binding + ".json"
		if root.WriteFile(name, packet, 0600) != nil {
			t.Fatal("file")
		}
		return name
	}
	job := func() bool { return policy.ReadinessEvidence.Job(ctx, tx, peer, j) == nil }
	assigned := func(key string) bool { return policy.AllowAssignmentArtifact(ctx, tx, peer, j, l, key) == nil }
	add("readiness-job", "", physicalSigner)
	if job() {
		t.Fatal("missing peer")
	}
	peerGrant := add("readiness-peer", "", physicalSigner)
	if !job() || assigned("artifact") {
		t.Fatal("job and assignment isolation")
	}
	assignmentGrant := add("readiness-assignment", "artifact", signer)
	if !assigned("artifact") || assigned("other") {
		t.Fatal("assignment key")
	}
	changedLease := l
	changedLease.ExpiresAt = time.Now().Add(-time.Second)
	if policy.AllowAssignmentArtifact(ctx, tx, peer, j, changedLease, "artifact") == nil {
		t.Fatal("expired lease")
	}
	if root.Remove(assignmentGrant) != nil || assigned("artifact") {
		t.Fatal("assignment revoked")
	}
	if root.Remove(peerGrant) != nil || job() {
		t.Fatal("peer revoked")
	}
	ok := true
	f := w.Finish{Outcome: "succeeded", ProtocolValid: &ok}
	release := func() bool { _, e := policy.Commit(ctx, tx, peer, j, l, f); return e == nil }
	file := grant("readiness-finish")
	if release() {
		t.Fatal("missing launcher evidence")
	}
	for _, mode := range []string{"unready", "wrong-image", "wrong-profile", "ready"} {
		j.ReadinessProfileDigest = sha
		if mode == "wrong-profile" {
			j.ReadinessProfileDigest = digest
		}
		l.LeaseID = uuid.New()
		hash, e := w.PhysicalDigest(peer, j, l)
		if e != nil {
			t.Fatal(e)
		}
		now := time.Now().Unix()
		s := obs.Stop{Ready: mode != "unready", SourceID: source, VMID: uuid.NewString(), ImageSHA256: digest, ApplicationSHA256: digest, Stage: cfg.Stage, Certificate: digest, Pool: peer.Pool, Runtime: j.RuntimeKey, Binding: hash, Deployment: cfg.Deployment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, JobID: j.ID, LeaseID: l.LeaseID, BuildID: build, ApplicationDeployment: j.DeploymentID, Generation: l.Generation, Issued: now, Expires: now + 120, Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, DurationMS: 80, PeakMemoryBytes: 8192}}
		if mode == "wrong-image" {
			s.ApplicationSHA256 = strings.Repeat("c", 64)
		}
		if e := obs.Publish(root, vm, s); e != nil {
			t.Fatal(e)
		}
		if release() != (mode == "ready") {
			t.Fatal(mode)
		}
	}
	if os.Remove(file) != nil || release() {
		t.Fatal("revoked finish")
	}
}
