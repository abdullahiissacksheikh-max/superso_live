package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type execFixture struct {
	*fixture
	pin obs.Pin
	job w.Job
}

func newExecFixture(t *testing.T) *execFixture {
	fx := newFixture(t)
	key, _, _ := ed25519.GenerateKey(nil)
	pin := obs.Pin{Pool: "execution", Runtime: "python-v1", Key: key}
	fx.o.Manifest.Launchers = map[string]obs.Pin{fx.worker.CertificateSHA256: pin}
	fx.o.Manifest.Purposes = append(fx.o.Manifest.Purposes, "execution-job", "execution-recover")
	appKey := uuid.New()
	fx.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{appKey: fx.o.Manifest.Projects[0]}
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]")}
	j := w.Job{Runtime: rt, ActorType: "application", ActorKeyID: &appKey, ProjectID: fx.o.Manifest.Projects[0], FunctionID: uuid.New(), RuntimeID: uuid.New(),
		Environment: "development", Kind: "execution", RuntimeKey: "python-v1", PolicyEpoch: 3,
		DeploymentID: id(), BuildID: id(), SourceID: id(), ArtifactID: id(), ConfigurationID: id(), VersionID: id(), WorkerCapabilities: json.RawMessage("[]")}
	subj := "caller-1"
	j.SubjectID = &subj
	fx.f.exec = ExecutionTruth{PolicyEpoch: 3, VersionID: *j.VersionID, BuildID: *j.BuildID, SourceID: *j.SourceID, ArtifactID: *j.ArtifactID, ConfigurationID: *j.ConfigurationID, RuntimeID: j.RuntimeID, Runtime: rt}
	fx.f.caps, fx.f.keyActive = json.RawMessage("[]"), true
	return &execFixture{fx, pin, j}
}

func (x *execFixture) offer(purpose string, pin obs.Pin, j w.Job) Offer {
	raw, _ := json.Marshal([]any{x.o.Manifest.Stage, x.o.Manifest.Deployment, pin, x.peer(), j})
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func TestExecutionTemplateSignsOnlyVerifiedFields(t *testing.T) {
	x := newExecFixture(t)
	for _, purpose := range []string{"execution-job", "execution-recover"} {
		if _, e := x.o.Decide(context.Background(), x.offer(purpose, x.pin, x.job)); e != nil {
			t.Fatal("valid template refused", purpose, e)
		}
	}
	owner := x.job
	owner.ActorType, owner.ActorKeyID, owner.SubjectID = "owner", nil, nil
	if _, e := x.o.Decide(context.Background(), x.offer("execution-job", x.pin, owner)); e != nil {
		t.Fatal("owner actor refused", e)
	}
	id := func() *uuid.UUID { v := uuid.New(); return &v }
	empty := ""
	cases := map[string]func(x *execFixture, j *w.Job, pin *obs.Pin){
		"policy epoch":  func(x *execFixture, j *w.Job, pin *obs.Pin) { j.PolicyEpoch++ },
		"version":       func(x *execFixture, j *w.Job, pin *obs.Pin) { j.VersionID = id() },
		"build":         func(x *execFixture, j *w.Job, pin *obs.Pin) { j.BuildID = id() },
		"source":        func(x *execFixture, j *w.Job, pin *obs.Pin) { j.SourceID = id() },
		"artifact":      func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ArtifactID = id() },
		"configuration": func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ConfigurationID = id() },
		"runtime id":    func(x *execFixture, j *w.Job, pin *obs.Pin) { j.RuntimeID = uuid.New() },
		"runtime image": func(x *execFixture, j *w.Job, pin *obs.Pin) { j.Runtime.ImageDigest = strings.Repeat("e", 64) },
		"runtime disabled": func(x *execFixture, j *w.Job, pin *obs.Pin) {
			x.f.exec.Runtime.Status = "disabled"
			j.Runtime.Status = "disabled"
		},
		"worker capabilities": func(x *execFixture, j *w.Job, pin *obs.Pin) { j.WorkerCapabilities = json.RawMessage(`["x"]`) },
		"unpinned app key":    func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ActorKeyID = id() },
		"key bound elsewhere": func(x *execFixture, j *w.Job, pin *obs.Pin) { x.o.Manifest.ApplicationKeys[*j.ActorKeyID] = uuid.New() },
		"no pinned keys":      func(x *execFixture, j *w.Job, pin *obs.Pin) { x.o.Manifest.ApplicationKeys = nil },
		"inactive app key":    func(x *execFixture, j *w.Job, pin *obs.Pin) { x.f.keyActive = false },
		"trigger actor":       func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ActorType = "trigger" },
		"owner with key":      func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ActorType = "owner" },
		"empty subject":       func(x *execFixture, j *w.Job, pin *obs.Pin) { j.SubjectID = &empty },
		"unlisted project":    func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ProjectID = uuid.New() },
		"foreign owner":       func(x *execFixture, j *w.Job, pin *obs.Pin) { x.f.owner = uuid.New() },
		"launcher key":        func(x *execFixture, j *w.Job, pin *obs.Pin) { k, _, _ := ed25519.GenerateKey(nil); pin.Key = k },
		"launcher pool":       func(x *execFixture, j *w.Job, pin *obs.Pin) { pin.Pool = "build" },
		"job id present":      func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ID = uuid.New() },
		"deadline present":    func(x *execFixture, j *w.Job, pin *obs.Pin) { j.DeadlineAt = time.Now() },
		"execution id":        func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ExecutionID = id() },
		"kind":                func(x *execFixture, j *w.Job, pin *obs.Pin) { j.Kind = "build" },
		"production env":      func(x *execFixture, j *w.Job, pin *obs.Pin) { j.Environment = "production" },
		"source object":       func(x *execFixture, j *w.Job, pin *obs.Pin) { j.SourceObjectID = id() },
		"readiness digest":    func(x *execFixture, j *w.Job, pin *obs.Pin) { j.ReadinessProfileDigest = strings.Repeat("a", 64) },
		"no deployment":       func(x *execFixture, j *w.Job, pin *obs.Pin) { j.DeploymentID = nil },
		"db doubt":            func(x *execFixture, j *w.Job, pin *obs.Pin) { x.f.execErr = context.DeadlineExceeded },
		"worker revoked":      func(x *execFixture, j *w.Job, pin *obs.Pin) { x.f.active = false },
		"other runtime key":   func(x *execFixture, j *w.Job, pin *obs.Pin) { j.RuntimeKey = "go-v1" },
	}
	for name, mutate := range cases {
		x := newExecFixture(t)
		j, pin := x.job, x.pin
		mutate(x, &j, &pin)
		if _, e := x.o.Decide(context.Background(), x.offer("execution-job", pin, j)); e == nil {
			t.Fatal("signed despite:", name)
		}
	}
}

func (x *execFixture) assignment(key string, j w.Job) Offer {
	raw, _ := json.Marshal(struct {
		Stage      string
		Deployment uuid.UUID
		Subject    struct {
			Peer w.Peer
			Job  w.Job
		}
		ArtifactKeyID string
	}{x.o.Manifest.Stage, x.o.Manifest.Deployment, struct {
		Peer w.Peer
		Job  w.Job
	}{x.peer(), j}, key})
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: "execution-assignment", Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func TestExecutionAssignmentRequiresPinnedRecordedArtifactKey(t *testing.T) {
	setup := func() *execFixture {
		x := newExecFixture(t)
		x.o.Manifest.Role = "policy"
		x.o.Manifest.Purposes = append(x.o.Manifest.Purposes, "execution-assignment")
		x.o.Manifest.ArtifactKeyIDs = []string{"s9-sealer"}
		x.f.artifactKey = "s9-sealer"
		return x
	}
	x := setup()
	if _, e := x.o.Decide(context.Background(), x.assignment("s9-sealer", x.job)); e != nil {
		t.Fatal("valid assignment refused", e)
	}
	for name, mutate := range map[string]func(x *execFixture, key *string, j *w.Job){
		"unpinned key":      func(x *execFixture, key *string, j *w.Job) { *key = "other" },
		"recorded key":      func(x *execFixture, key *string, j *w.Job) { x.f.artifactKey = "other" },
		"physical role":     func(x *execFixture, key *string, j *w.Job) { x.o.Manifest.Role = "physical" },
		"empty key":         func(x *execFixture, key *string, j *w.Job) { *key = "" },
		"job field drift":   func(x *execFixture, key *string, j *w.Job) { j.PolicyEpoch++ },
		"unlisted project":  func(x *execFixture, key *string, j *w.Job) { j.ProjectID = uuid.New() },
		"execution id kept": func(x *execFixture, key *string, j *w.Job) { e := uuid.New(); j.ExecutionID = &e },
		"artifact db doubt": func(x *execFixture, key *string, j *w.Job) { x.f.err = context.DeadlineExceeded },
	} {
		x := setup()
		key, j := "s9-sealer", x.job
		mutate(x, &key, &j)
		if _, e := x.o.Decide(context.Background(), x.assignment(key, j)); e == nil {
			t.Fatal("assignment signed despite:", name)
		}
	}
}
