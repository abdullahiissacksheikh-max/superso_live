package observer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/persistence"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type hidden struct {
	preps  []w.PreparationExpiry
	acts   []Activation
	auths  []execution.DeploymentAuthority
	scopes []workerlogs.Scope
	builds []workerlogs.Scope
	err    error
}

func (h *hidden) BuildScopes(_ context.Context, _ uuid.UUID, env string) ([]workerlogs.Scope, error) {
	if env != "development" {
		return nil, nil
	}
	return h.builds, h.err
}

func (h *hidden) ExpiredPreparations(context.Context, []uuid.UUID) ([]w.PreparationExpiry, error) {
	return h.preps, h.err
}
func (h *hidden) PendingActivations(_ context.Context, _ uuid.UUID, env string) ([]Activation, error) {
	if env != "development" {
		return nil, nil
	}
	return h.acts, h.err
}
func (h *hidden) InvocationAuthorities(_ context.Context, _ uuid.UUID, env string) ([]execution.DeploymentAuthority, error) {
	if env != "development" {
		return nil, nil
	}
	return h.auths, h.err
}
func (h *hidden) ExecutionScopes(_ context.Context, _ uuid.UUID, env string) ([]workerlogs.Scope, error) {
	if env != "development" {
		return nil, nil
	}
	return h.scopes, h.err
}

type hiddenFixture struct {
	*fixture
	h       *hidden
	project uuid.UUID
	fn      uuid.UUID
	truth   ExecutionTruth
}

func newHidden(t *testing.T, role string) *hiddenFixture {
	x := &hiddenFixture{fixture: newFixture(t), h: &hidden{}}
	x.o.Manifest.Role = role
	x.o.Manifest.Purposes = []string{"expire-preparation", "activate", "invocation", "capture", "secrets"}
	x.o.Hidden = x.h
	x.project = x.o.Manifest.Projects[0]
	x.fn = uuid.New()
	x.f.live = true
	x.truth = ExecutionTruth{PolicyEpoch: 3, VersionID: uuid.New(), BuildID: uuid.New(), SourceID: uuid.New(), ArtifactID: uuid.New(), ConfigurationID: uuid.New(), RuntimeID: uuid.New()}
	x.f.exec = x.truth
	return x
}

func (x *hiddenFixture) offer(purpose string, subject any) Offer {
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hiddenDigest(subject)}
}

func (x *hiddenFixture) prep(env string) w.PreparationExpiry {
	return w.PreparationExpiry{ProjectID: x.project, FunctionID: x.fn, ResourceID: uuid.New(), JobID: uuid.New(), Environment: env, Kind: "build", Deadline: x.now.Add(-time.Minute).UTC()}
}

func (x *hiddenFixture) authority() execution.DeploymentAuthority {
	t := x.truth
	return execution.DeploymentAuthority{FunctionID: x.fn, DeploymentID: uuid.New(), VersionID: t.VersionID, ConfigurationID: t.ConfigurationID, RuntimeID: t.RuntimeID, ArtifactID: t.ArtifactID, RuntimeKey: "python-v1", PolicyEpoch: t.PolicyEpoch}
}

func (x *hiddenFixture) scope(actor string, key *uuid.UUID) workerlogs.Scope {
	exec, dep, cfg, attempt := uuid.New(), uuid.New(), x.truth.ConfigurationID, uuid.New()
	v, a := x.truth.VersionID, x.truth.ArtifactID
	j := w.Job{ID: uuid.New(), ProjectID: x.project, FunctionID: x.fn, ResourceID: exec, RuntimeID: x.truth.RuntimeID, Environment: "development", Kind: "execution",
		PolicyEpoch: x.truth.PolicyEpoch, ActorType: actor, ActorKeyID: key, ExecutionID: &exec, DeploymentID: &dep, ConfigurationID: &cfg, VersionID: &v, ArtifactID: &a}
	l := w.Lease{JobID: j.ID, LeaseID: uuid.New(), Kind: "execution", ProjectID: x.project, Environment: "development", FunctionID: x.fn, ResourceID: exec, Generation: 1, ExecutionAttemptID: &attempt}
	return workerlogs.Scope{Job: j, Lease: l}
}

func (x *hiddenFixture) decide(t *testing.T, o Offer) (json.RawMessage, error) {
	t.Helper()
	b, e := x.o.Decide(context.Background(), o)
	if e != nil {
		return nil, e
	}
	return verify(t, x.pub, b).Result, nil
}

func refused(t *testing.T, name string, x *hiddenFixture, o Offer) {
	t.Helper()
	if _, e := x.o.Decide(context.Background(), o); !errors.Is(e, ErrRefused) {
		t.Fatalf("%s: signed, want refusal", name)
	}
}

func TestExpirePreparation(t *testing.T) {
	x := newHidden(t, "physical")
	v := x.prep("development")
	x.h.preps = []w.PreparationExpiry{x.prep("development"), v}
	if r, e := x.decide(t, x.offer("expire-preparation", v)); e != nil || string(r) != "true" {
		t.Fatalf("accept: %s %v", r, e)
	}
	cases := map[string]func(x *hiddenFixture) Offer{
		"subject present (unknown preimage form)": func(x *hiddenFixture) Offer {
			o := x.offer("expire-preparation", v)
			o.Subject = mustJSON(v)
			return o
		},
		"not a candidate": func(x *hiddenFixture) Offer { return x.offer("expire-preparation", x.prep("development")) },
		"wrong project": func(x *hiddenFixture) Offer {
			p := v
			p.ProjectID = uuid.New()
			x.h.preps = []w.PreparationExpiry{p}
			return x.offer("expire-preparation", p)
		},
		"wrong owner": func(x *hiddenFixture) Offer { x.f.owner = uuid.New(); return x.offer("expire-preparation", v) },
		"wrong stage": func(x *hiddenFixture) Offer {
			p := x.prep("production")
			x.h.preps = []w.PreparationExpiry{p}
			return x.offer("expire-preparation", p)
		},
		"not yet expired": func(x *hiddenFixture) Offer {
			p := v
			p.Deadline = x.now.Add(time.Minute).UTC()
			x.h.preps = []w.PreparationExpiry{p}
			return x.offer("expire-preparation", p)
		},
		"db error":    func(x *hiddenFixture) Offer { x.h.err = errors.New("db"); return x.offer("expire-preparation", v) },
		"facts error": func(x *hiddenFixture) Offer { x.f.err = errors.New("db"); return x.offer("expire-preparation", v) },
		"too many candidates": func(x *hiddenFixture) Offer {
			x.h.preps = make([]w.PreparationExpiry, maxCandidates+1)
			x.h.preps[0] = v
			return x.offer("expire-preparation", v)
		},
		"policy role":     func(x *hiddenFixture) Offer { x.o.Manifest.Role = "policy"; return x.offer("expire-preparation", v) },
		"no hidden facts": func(x *hiddenFixture) Offer { x.o.Hidden = nil; return x.offer("expire-preparation", v) },
	}
	for name, mk := range cases {
		y := newHidden(t, "physical")
		y.project, y.fn, y.o.Manifest.Projects = x.project, x.fn, x.o.Manifest.Projects
		y.f.owner = x.f.owner
		y.o.Manifest.OwnerID = x.o.Manifest.OwnerID
		y.h.preps = []w.PreparationExpiry{v}
		refused(t, name, y, mk(y))
	}
}

func TestActivate(t *testing.T) {
	x := newHidden(t, "policy")
	a := Activation{Function: x.fn, Deployment: uuid.New()}
	x.h.acts = []Activation{a}
	subject := func(x *hiddenFixture, env string, owner uuid.UUID) any {
		return []any{persistence.Scope{ProjectID: x.project, OwnerID: owner, Environment: env}, a.Function, a.Deployment}
	}
	r, e := x.decide(t, x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID)))
	if e != nil || string(r) != `{"Approved":true,"RevokeExisting":true}` {
		t.Fatalf("accept: %s %v", r, e)
	}
	for name, mk := range map[string]func(x *hiddenFixture) Offer{
		"wrong owner in scope": func(x *hiddenFixture) Offer { return x.offer("activate", subject(x, "development", uuid.New())) },
		"wrong owner in db": func(x *hiddenFixture) Offer {
			x.f.owner = uuid.New()
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
		},
		"unpinned project": func(x *hiddenFixture) Offer {
			x.project = uuid.New()
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
		},
		"wrong stage": func(x *hiddenFixture) Offer {
			return x.offer("activate", subject(x, "production", x.o.Manifest.OwnerID))
		},
		"not pending": func(x *hiddenFixture) Offer {
			x.h.acts = nil
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
		},
		"db error": func(x *hiddenFixture) Offer {
			x.h.err = errors.New("db")
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
		},
		"physical role": func(x *hiddenFixture) Offer {
			x.o.Manifest.Role = "physical"
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
		},
		"subject present": func(x *hiddenFixture) Offer {
			o := x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
			o.Subject = mustJSON(subject(x, "development", x.o.Manifest.OwnerID))
			return o
		},
	} {
		y := newHidden(t, "policy")
		y.project, y.fn = x.project, x.fn
		y.o.Manifest.Projects, y.o.Manifest.OwnerID, y.f.owner = x.o.Manifest.Projects, x.o.Manifest.OwnerID, x.f.owner
		y.h.acts = []Activation{a}
		refused(t, name, y, mk(y))
	}
}

func TestInvocation(t *testing.T) {
	x := newHidden(t, "policy")
	a := x.authority()
	x.h.auths = []execution.DeploymentAuthority{a}
	owner := execution.Principal{ProjectID: x.project, OwnerID: x.o.Manifest.OwnerID, Environment: "development"}
	r, e := x.decide(t, x.offer("invocation", []any{owner, a}))
	var until time.Time
	if e != nil || json.Unmarshal(r, &until) != nil || until.Unix() != x.now.Add(x.o.Lifetime).Unix() || string(mustJSON(until)) != string(r) {
		t.Fatalf("accept: %s %v", r, e)
	}
	key := uuid.New()
	app := execution.Principal{ProjectID: x.project, KeyID: key, Environment: "development"}
	y := newHidden(t, "policy")
	y.project, y.fn, y.truth, y.f.exec = x.project, x.fn, x.truth, x.truth
	y.o.Manifest.Projects, y.o.Manifest.OwnerID, y.f.owner = x.o.Manifest.Projects, x.o.Manifest.OwnerID, x.f.owner
	y.h.auths = []execution.DeploymentAuthority{a}
	y.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.project}
	y.f.keyActive = true
	if _, e := y.decide(t, y.offer("invocation", []any{app, a})); e != nil {
		t.Fatalf("pinned active key: %v", e)
	}
	for name, mk := range map[string]func(x *hiddenFixture) Offer{
		"unpinned key": func(x *hiddenFixture) Offer { return x.offer("invocation", []any{app, a}) },
		"inactive key": func(x *hiddenFixture) Offer {
			x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.project}
			return x.offer("invocation", []any{app, a})
		},
		"key pinned to another project": func(x *hiddenFixture) Offer {
			x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: uuid.New()}
			x.f.keyActive = true
			return x.offer("invocation", []any{app, a})
		},
		"key with end-user subject": func(x *hiddenFixture) Offer {
			x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.project}
			x.f.keyActive = true
			p := app
			p.SubjectID = "user-1"
			return x.offer("invocation", []any{p, a})
		},
		"wrong owner principal": func(x *hiddenFixture) Offer {
			p := owner
			p.OwnerID = uuid.New()
			return x.offer("invocation", []any{p, a})
		},
		"wrong owner in db": func(x *hiddenFixture) Offer { x.f.owner = uuid.New(); return x.offer("invocation", []any{owner, a}) },
		"wrong project": func(x *hiddenFixture) Offer {
			p := owner
			p.ProjectID = uuid.New()
			return x.offer("invocation", []any{p, a})
		},
		"wrong stage": func(x *hiddenFixture) Offer {
			p := owner
			p.Environment = "production"
			return x.offer("invocation", []any{p, a})
		},
		"deadline not zeroed": func(x *hiddenFixture) Offer {
			b := a
			b.DeadlineAt = x.now
			x.h.auths = []execution.DeploymentAuthority{b}
			return x.offer("invocation", []any{owner, b})
		},
		"epoch disagrees with active execution": func(x *hiddenFixture) Offer {
			x.f.exec.PolicyEpoch++
			return x.offer("invocation", []any{owner, a})
		},
		"configuration disagrees": func(x *hiddenFixture) Offer {
			x.f.exec.ConfigurationID = uuid.New()
			return x.offer("invocation", []any{owner, a})
		},
		"active execution error": func(x *hiddenFixture) Offer {
			x.f.execErr = errors.New("db")
			return x.offer("invocation", []any{owner, a})
		},
		"db error": func(x *hiddenFixture) Offer {
			x.h.err = errors.New("db")
			return x.offer("invocation", []any{owner, a})
		},
		"not live": func(x *hiddenFixture) Offer { x.f.live = false; return x.offer("invocation", []any{owner, a}) },
	} {
		z := newHidden(t, "policy")
		z.project, z.fn, z.truth, z.f.exec = x.project, x.fn, x.truth, x.truth
		z.o.Manifest.Projects, z.o.Manifest.OwnerID, z.f.owner = x.o.Manifest.Projects, x.o.Manifest.OwnerID, x.f.owner
		z.h.auths = []execution.DeploymentAuthority{a}
		refused(t, name, z, mk(z))
	}
}

func TestCaptureAndSecrets(t *testing.T) {
	for _, purpose := range []string{"capture", "secrets"} {
		x := newHidden(t, "policy")
		s := x.scope("owner", nil)
		x.h.scopes = []workerlogs.Scope{x.scope("owner", nil), s}
		r, e := x.decide(t, x.offer(purpose, s))
		var id string
		if e != nil || json.Unmarshal(r, &id) != nil || !hex64.MatchString(id) {
			t.Fatalf("%s accept: %s %v", purpose, r, e)
		}
		if r2, _ := x.decide(t, x.offer(purpose, s)); string(r2) != string(r) {
			t.Fatalf("%s identity not stable", purpose)
		}
		other := map[string]string{"capture": "secrets", "secrets": "capture"}[purpose]
		if r3, _ := x.decide(t, x.offer(other, s)); string(r3) == string(r) {
			t.Fatalf("%s identity shared across purposes", purpose)
		}
		key := uuid.New()
		for name, mk := range map[string]func(x *hiddenFixture) workerlogs.Scope{
			"trigger actor": func(x *hiddenFixture) workerlogs.Scope { return x.scope("trigger", nil) },
			"owner with key": func(x *hiddenFixture) workerlogs.Scope {
				return x.scope("owner", &key)
			},
			"unpinned key": func(x *hiddenFixture) workerlogs.Scope { return x.scope("application", &key) },
			"inactive key": func(x *hiddenFixture) workerlogs.Scope {
				x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.project}
				return x.scope("application", &key)
			},
			"lease token present": func(x *hiddenFixture) workerlogs.Scope {
				v := x.scope("owner", nil)
				v.Lease.LeaseToken = "t"
				return v
			},
			"lease of another job": func(x *hiddenFixture) workerlogs.Scope {
				v := x.scope("owner", nil)
				v.Lease.JobID = uuid.New()
				return v
			},
			"wrong stage": func(x *hiddenFixture) workerlogs.Scope {
				v := x.scope("owner", nil)
				v.Job.Environment, v.Lease.Environment = "production", "production"
				return v
			},
			"wrong owner in db": func(x *hiddenFixture) workerlogs.Scope { x.f.owner = uuid.New(); return x.scope("owner", nil) },
			"epoch disagrees": func(x *hiddenFixture) workerlogs.Scope {
				x.f.exec.PolicyEpoch++
				return x.scope("owner", nil)
			},
			"build job": func(x *hiddenFixture) workerlogs.Scope {
				v := x.scope("owner", nil)
				v.Job.Kind, v.Lease.Kind = "build", "build"
				return v
			},
			"db error": func(x *hiddenFixture) workerlogs.Scope { x.h.err = errors.New("db"); return x.scope("owner", nil) },
		} {
			y := newHidden(t, "policy")
			y.project, y.fn, y.truth, y.f.exec = x.project, x.fn, x.truth, x.truth
			y.o.Manifest.Projects, y.o.Manifest.OwnerID, y.f.owner = x.o.Manifest.Projects, x.o.Manifest.OwnerID, x.f.owner
			v := mk(y)
			y.h.scopes = []workerlogs.Scope{v}
			if y.h.err != nil {
				y.h.scopes = nil
			}
			refused(t, purpose+": "+name, y, y.offer(purpose, v))
		}
		y := newHidden(t, "policy")
		y.project, y.fn, y.truth, y.f.exec = x.project, x.fn, x.truth, x.truth
		y.o.Manifest.Projects, y.o.Manifest.OwnerID, y.f.owner = x.o.Manifest.Projects, x.o.Manifest.OwnerID, x.f.owner
		v := y.scope("application", &key)
		y.h.scopes = []workerlogs.Scope{v}
		y.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: y.project}
		y.f.keyActive = true
		if _, e := y.decide(t, y.offer(purpose, v)); e != nil {
			t.Fatalf("%s pinned active key: %v", purpose, e)
		}
	}
}

// Projected purposes still require the exact preimage: an empty subject for
// any of them stays refused.
func TestProjectedPurposesStillNeedSubject(t *testing.T) {
	x := newHidden(t, "physical")
	x.o.Manifest.Purposes = append(x.o.Manifest.Purposes, "peer")
	o := x.fixture.peerOffer(x.fixture.peer(), "python-v1")
	o.Subject = nil
	refused(t, "peer without subject", x, o)
}

func (x *hiddenFixture) buildScope() workerlogs.Scope {
	build, source := uuid.New(), uuid.New()
	j := w.Job{ID: uuid.New(), ProjectID: x.project, FunctionID: x.fn, ResourceID: build, RuntimeID: x.truth.RuntimeID, Environment: "development", Kind: "build", BuildID: &build, SourceID: &source}
	l := w.Lease{JobID: j.ID, LeaseID: uuid.New(), Kind: "build", ProjectID: x.project, Environment: "development", FunctionID: x.fn, ResourceID: build, Generation: 1, SourceID: &source}
	return workerlogs.Scope{Job: j, Lease: l}
}

// D1: build log capture is accepted for owner projects (draft functions
// included), secrets stay execution-only, other projects are refused.
func TestBuildCapture(t *testing.T) {
	x := newHidden(t, "policy")
	x.f.live = false // a draft function builds before its first activation
	s := x.buildScope()
	x.h.builds = []workerlogs.Scope{s}
	r, e := x.decide(t, x.offer("capture", s))
	var id string
	if e != nil || json.Unmarshal(r, &id) != nil || !hex64.MatchString(id) {
		t.Fatalf("build capture: %s %v", r, e)
	}
	refused(t, "build secrets", x, x.offer("secrets", s))
	y := newHidden(t, "policy")
	other := y.buildScope()
	other.Job.ProjectID, other.Lease.ProjectID = uuid.New(), other.Job.ProjectID
	y.h.builds = []workerlogs.Scope{other}
	refused(t, "build of a non-pinned project", y, y.offer("capture", other))
	z := newHidden(t, "policy")
	z.f.owner = uuid.New()
	b := z.buildScope()
	z.h.builds = []workerlogs.Scope{b}
	refused(t, "build of a project owned by someone else", z, z.offer("capture", b))
	for name, mut := range map[string]func(*workerlogs.Scope){
		"lease of another job": func(s *workerlogs.Scope) { s.Lease.JobID = uuid.New() },
		"token present":        func(s *workerlogs.Scope) { s.Lease.LeaseToken = "t" },
		"actor key":            func(s *workerlogs.Scope) { k := uuid.New(); s.Job.ActorKeyID = &k },
		"execution attempt":    func(s *workerlogs.Scope) { a := uuid.New(); s.Lease.ExecutionAttemptID = &a },
	} {
		v := newHidden(t, "policy")
		bs := v.buildScope()
		mut(&bs)
		v.h.builds = []workerlogs.Scope{bs}
		refused(t, name, v, v.offer("capture", bs))
	}
}

// A draft function's first activation and its expired first build are not
// blocked by FunctionLive (found while writing 0018).
func TestDraftFunctionNotBlocked(t *testing.T) {
	x := newHidden(t, "policy")
	x.f.live = false
	a := Activation{Function: x.fn, Deployment: uuid.New()}
	x.h.acts = []Activation{a}
	subject := []any{persistence.Scope{ProjectID: x.project, OwnerID: x.o.Manifest.OwnerID, Environment: "development"}, a.Function, a.Deployment}
	if _, e := x.decide(t, x.offer("activate", subject)); e != nil {
		t.Fatal("first activation of a draft function refused")
	}
	y := newHidden(t, "physical")
	y.f.live = false
	v := y.prep("development")
	y.h.preps = []w.PreparationExpiry{v}
	if _, e := y.decide(t, y.offer("expire-preparation", v)); e != nil {
		t.Fatal("expiry of a draft function's queued build refused")
	}
}
