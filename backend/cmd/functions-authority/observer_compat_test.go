package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	g "superso.io/core/internal/modules/functions/gateway"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	"superso.io/core/internal/modules/functions/observer"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type compatFacts struct {
	truth    observer.ExecutionTruth
	owner    uuid.UUID
	version  observer.VersionTruth
	profiles []observer.StoredProfile
}

func (f compatFacts) WorkerActive(context.Context, uuid.UUID, string, string) (bool, error) {
	return true, nil
}
func (f compatFacts) RuntimeQualified(context.Context, string) (bool, error)     { return true, nil }
func (f compatFacts) ProjectOwner(context.Context, uuid.UUID) (uuid.UUID, error) { return f.owner, nil }
func (f compatFacts) ActiveExecution(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (observer.ExecutionTruth, error) {
	return f.truth, nil
}
func (f compatFacts) WorkerCapabilities(context.Context, uuid.UUID) (json.RawMessage, error) {
	return json.RawMessage("[]"), nil
}
func (f compatFacts) ApplicationKeyActive(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return true, nil
}
func (f compatFacts) ArtifactSigningKey(context.Context, uuid.UUID) (string, error) {
	return "artifact", nil
}
func (f compatFacts) Version(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (observer.VersionTruth, error) {
	return f.version, nil
}
func (f compatFacts) Build(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID, uuid.UUID) (observer.BuildTruth, error) {
	return observer.BuildTruth{}, errors.New("unused")
}
func (f compatFacts) ManifestIdentity(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (string, error) {
	return "", errors.New("unused")
}
func (f compatFacts) Configuration(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (string, d.Resources, string, error) {
	return "", d.Resources{}, "", errors.New("unused")
}
func (f compatFacts) FunctionLive(context.Context, uuid.UUID, string, uuid.UUID) (bool, error) {
	return false, errors.New("unused")
}
func (f compatFacts) ObjectRecorded(context.Context, uuid.UUID, string, string, string, int64) (bool, error) {
	return false, errors.New("unused")
}
func (f compatFacts) PreparingProfiles(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID, uuid.UUID) ([]observer.StoredProfile, error) {
	return f.profiles, nil
}

// The observer must accept EXACTLY the bytes this authority hashes for the
// execution cohort (templatePreimage) and the peer check, and the record it
// signs must then satisfy executionDecision for a real job.
func TestObserverAcceptsAuthorityExecutionPreimage(t *testing.T) {
	cert := strings.Repeat("b", 64)
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	_, issuer, _ := ed25519.GenerateKey(nil)
	pub, observerSeed, _ := ed25519.GenerateKey(nil)
	key, _, _ := ed25519.GenerateKey(nil)
	pin := obs.Pin{Pool: "execution", Runtime: "python-v1", Key: key}
	cfg := config{ExecutionPolicy: true, DispatchPolicy: true, Stage: "staging", Deployment: uuid.New(), Role: "physical", Seed: issuer.Seed(), Observer: pub, records: root, Launchers: map[string]obs.Pin{cert: pin}}
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	p := w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: cert}
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "python"}
	ex := uuid.New()
	owner, project := uuid.New(), uuid.New()
	j := w.Job{ID: uuid.New(), ProjectID: project, Environment: "development", FunctionID: uuid.New(), Kind: "execution", ActorType: "owner", PolicyEpoch: 2,
		RuntimeID: uuid.New(), RuntimeKey: "python-v1", Runtime: rt, ExecutionID: &ex, ResourceID: ex, DeadlineAt: time.Now().Add(30 * time.Second).UTC(),
		DeploymentID: id(), VersionID: id(), BuildID: id(), SourceID: id(), ArtifactID: id(), ConfigurationID: id(), WorkerCapabilities: json.RawMessage("[]")}
	subject := sp.QualifiedJob{Peer: p, Job: j}
	pre, e := cfg.templatePreimage(subject)
	if e != nil {
		t.Fatal(e)
	}
	peerPre, _ := json.Marshal(sp.PeerRuntime{Peer: p, Runtime: j.RuntimeKey})
	o := &observer.Observer{Seed: observerSeed, Lifetime: 120 * time.Second, Now: time.Now, Out: observer.Dir{},
		Facts: compatFacts{owner: owner, truth: observer.ExecutionTruth{PolicyEpoch: 2, VersionID: *j.VersionID, BuildID: *j.BuildID, SourceID: *j.SourceID, ArtifactID: *j.ArtifactID, ConfigurationID: *j.ConfigurationID, RuntimeID: j.RuntimeID, Runtime: rt}},
		Manifest: observer.Manifest{Stage: "staging", Deployment: cfg.Deployment, Role: "physical", Runtime: "python-v1",
			Workers: []observer.Worker{{ID: p.ID, Pool: "execution", CertificateSHA256: cert}}, Purposes: []string{"peer", "execution-job"},
			MaxPerMinute: 60, NotAfter: time.Now().Add(time.Hour).Unix(), OwnerID: owner, Projects: []uuid.UUID{project}, Launchers: map[string]obs.Pin{cert: pin}}}
	for purpose, raw := range map[string][]byte{"execution-job": pre, "peer": peerPre} {
		rec, e := o.Decide(context.Background(), observer.Offer{Deployment: cfg.Deployment.String(), Purpose: purpose, Binding: hashBytes(raw), Subject: raw})
		if e != nil {
			t.Fatal("observer refused the authority's own preimage for", purpose)
		}
		if e := root.WriteFile(purpose+"-"+hashBytes(raw)+".json", rec, 0o640); e != nil {
			t.Fatal(e)
		}
	}
	body, _ := json.Marshal(subject)
	q := sp.Request{Deployment: cfg.Deployment.String(), Purpose: "job", Binding: hashBytes(body), Challenge: uuid.NewString(), Subject: body}
	if _, e := cfg.answer(root, q); e != nil {
		t.Fatal("authority refused a job covered by observer-signed records", e)
	}
}

// The observer accepts the authority's own DispatchScope preimage for
// execution-assignment (policy role), and the record satisfies the authority.
func TestObserverAcceptsAuthorityAssignmentPreimage(t *testing.T) {
	cert := strings.Repeat("b", 64)
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	p := w.Peer{ID: uuid.New(), Pool: "execution", CertificateFingerprint: cert}
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "python"}
	ex := uuid.New()
	owner, project := uuid.New(), uuid.New()
	j := w.Job{ID: uuid.New(), ProjectID: project, Environment: "development", FunctionID: uuid.New(), Kind: "execution", ActorType: "owner", PolicyEpoch: 2,
		RuntimeID: uuid.New(), RuntimeKey: "python-v1", Runtime: rt, ExecutionID: &ex, ResourceID: ex, DeadlineAt: time.Now().Add(30 * time.Second).UTC(),
		DeploymentID: id(), VersionID: id(), BuildID: id(), SourceID: id(), ArtifactID: id(), ConfigurationID: id(), WorkerCapabilities: json.RawMessage("[]")}
	scope := DispatchScope{Stage: "staging", Deployment: uuid.New(), Subject: sp.QualifiedJob{Peer: p, Job: j}, ArtifactKeyID: "artifact"}
	pre, e := scope.preimage("execution-assignment")
	if e != nil {
		t.Fatal(e)
	}
	_, seed, _ := ed25519.GenerateKey(nil)
	o := &observer.Observer{Seed: seed, Lifetime: 120 * time.Second, Now: time.Now, Out: observer.Dir{},
		Facts: compatFacts{owner: owner, truth: observer.ExecutionTruth{PolicyEpoch: 2, VersionID: *j.VersionID, BuildID: *j.BuildID, SourceID: *j.SourceID, ArtifactID: *j.ArtifactID, ConfigurationID: *j.ConfigurationID, RuntimeID: j.RuntimeID, Runtime: rt}},
		Manifest: observer.Manifest{Stage: "staging", Deployment: scope.Deployment, Role: "policy", Runtime: "python-v1",
			Workers: []observer.Worker{{ID: p.ID, Pool: "execution", CertificateSHA256: cert}}, Purposes: []string{"execution-assignment"},
			MaxPerMinute: 60, NotAfter: time.Now().Add(time.Hour).Unix(), OwnerID: owner, Projects: []uuid.UUID{project}, ArtifactKeyIDs: []string{"artifact"}}}
	if _, e := o.Decide(context.Background(), observer.Offer{Deployment: scope.Deployment.String(), Purpose: "execution-assignment", Binding: hashBytes(pre), Subject: pre}); e != nil {
		t.Fatal("observer refused the authority's own assignment preimage")
	}
}

// The observer accepts the authority's own DispatchScope preimage for
// readiness-job, given the recorded signed profile of that deployment.
func TestObserverAcceptsAuthorityReadinessPreimage(t *testing.T) {
	cert := strings.Repeat("e", 64)
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	p := w.Peer{ID: uuid.New(), Pool: "readiness", CertificateFingerprint: cert}
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "python"}
	owner, project, deployment := uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC().Truncate(time.Second)
	j := w.Job{ID: uuid.New(), ProjectID: project, Environment: "development", FunctionID: uuid.New(), Kind: "readiness", PolicyEpoch: 4,
		RuntimeID: uuid.New(), RuntimeKey: "python-v1", Runtime: rt, ResourceID: deployment, DeploymentID: &deployment, DeadlineAt: now.Add(30 * time.Second),
		VersionID: id(), BuildID: id(), SourceID: id(), ArtifactID: id(), ConfigurationID: id(), WorkerCapabilities: json.RawMessage("[]")}
	policy, _ := d.AdmissionPolicySHA256(4, 16)
	c := d.Candidate{ProjectID: project, Environment: "development", FunctionID: j.FunctionID, DeploymentID: deployment, JobID: j.ID, Generation: 7, PolicyEpoch: 4,
		VersionID: *j.VersionID, ConfigurationID: *j.ConfigurationID, ConfigurationHash: strings.Repeat("1", 64), ConfigurationSnapshotSHA256: strings.Repeat("2", 64),
		ArtifactID: *j.ArtifactID, ArtifactSHA256: strings.Repeat("3", 64), ManifestSHA256: strings.Repeat("4", 64), RuntimeID: j.RuntimeID, RuntimeKey: "python-v1",
		RuntimeImageSHA256: rt.ImageDigest, AdapterSHA256: rt.AdapterDigest, Language: "python", Family: "python", OS: "linux", Arch: "amd64",
		Resources: d.Resources{MemoryMiB: 256, CPUMillis: 500, PIDs: 64, TmpMiB: 64, DeadlineSeconds: 30, LogBytes: 1 << 20}, DeadlineAt: j.DeadlineAt}
	prof := d.Profile{Schema: d.ProfilePurpose, Candidate: c, AdmissionPolicySHA256: policy, MaxProjectPending: 4, MaxGlobalPending: 16, Protocol: "superso.functions/1",
		SyntheticOnly: true, Network: "none", EvidenceSHA256: strings.Repeat("5", 64), IssuedAt: now, ExpiresAt: now.Add(4 * time.Minute)}
	j.ReadinessProfile = &prof
	scope := DispatchScope{Stage: "staging", Deployment: uuid.New(), Subject: sp.QualifiedJob{Peer: p, Job: j}}
	pre, e := scope.preimage("readiness-job")
	if e != nil {
		t.Fatal("authority refused its own readiness fixture:", e)
	}
	rpub, rkey, _ := ed25519.GenerateKey(nil)
	payload, _ := json.Marshal(prof)
	signed, _ := json.Marshal(d.Signed{KeyID: "s9-readiness", Payload: payload, Signature: ed25519.Sign(rkey, append([]byte(d.ProfilePurpose+"\x00"), payload...))})
	_, seed, _ := ed25519.GenerateKey(nil)
	o := &observer.Observer{Seed: seed, Lifetime: 120 * time.Second, Now: time.Now, Out: observer.Dir{},
		Facts: compatFacts{owner: owner, version: observer.VersionTruth{PolicyEpoch: 4, Generation: 7, BuildID: *j.BuildID, SourceID: *j.SourceID, ArtifactID: *j.ArtifactID, RuntimeID: j.RuntimeID, Runtime: rt},
			profiles: []observer.StoredProfile{{Raw: signed, Digest: hashBytes(signed)}}},
		Manifest: observer.Manifest{Stage: "staging", Deployment: scope.Deployment, Role: "physical", Runtime: "python-v1",
			Workers: []observer.Worker{{ID: p.ID, Pool: "readiness", CertificateSHA256: cert}}, Purposes: []string{"readiness-job"},
			MaxPerMinute: 60, NotAfter: time.Now().Add(time.Hour).Unix(), OwnerID: owner, Projects: []uuid.UUID{project},
			ReadinessKeys: map[string]ed25519.PublicKey{"s9-readiness": rpub}}}
	if _, e := o.Decide(context.Background(), observer.Offer{Deployment: scope.Deployment.String(), Purpose: "readiness-job", Binding: hashBytes(pre), Subject: pre}); e != nil {
		t.Fatal("observer refused the authority's own readiness-job preimage")
	}
}

// The observer accepts the authority's own GatewayScope preimage (custody-*).
func TestObserverAcceptsAuthorityGatewayPreimage(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(nil)
	profile := GatewayProfile{Host: g.Host{OS: "linux", Arch: "amd64", DataRoot: strings.Repeat("1", 64), JournalRoot: strings.Repeat("2", 64)},
		LedgerRoot: strings.Repeat("3", 64), EvidenceSHA256: strings.Repeat("4", 64), KeyID: "s9-gateway-policy", VaultID: "vault-1", ReceiptID: "receipt-1",
		Public: pub, MaxStoredBytes: 10 << 30, MinFreeBytes: 5 << 30, MaxObjects: 10000}
	owner, project := uuid.New(), uuid.New()
	scope := GatewayScope{Stage: "staging", Deployment: uuid.New(), Profile: profile,
		Object: g.ObjectSpec{ID: uuid.New(), ProjectID: project, Environment: "development", Kind: "source", SHA256: strings.Repeat("a", 64), SizeBytes: 1024}}
	pre, e := scope.preimage()
	if e != nil {
		t.Fatal(e)
	}
	tickets, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer tickets.Close()
	pj, _ := json.Marshal(profile)
	_, seed, _ := ed25519.GenerateKey(nil)
	o := &observer.Observer{Seed: seed, Lifetime: 120 * time.Second, Now: time.Now, Out: observer.Dir{}, Tickets: observer.DirTickets{Root: tickets},
		Facts: compatFacts{owner: owner},
		Manifest: observer.Manifest{Stage: "staging", Deployment: scope.Deployment, Role: "policy", Runtime: "python-v1",
			Workers: []observer.Worker{{ID: uuid.New(), Pool: "execution", CertificateSHA256: strings.Repeat("b", 64)}}, Purposes: []string{"custody-put"},
			MaxPerMinute: 60, NotAfter: time.Now().Add(time.Hour).Unix(), OwnerID: owner, Projects: []uuid.UUID{project},
			GatewayProfile: pj, CustodyKinds: []string{"source"}}}
	if _, e := o.Decide(context.Background(), observer.Offer{Deployment: scope.Deployment.String(), Purpose: "custody-put", Binding: hashBytes(pre), Subject: pre}); e != nil {
		t.Fatal("observer refused the authority's own gateway preimage")
	}
}
