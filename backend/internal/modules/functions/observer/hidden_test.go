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
	leases map[uuid.UUID]LeaseTruth
	err    error
}

func (h *hidden) LeaseFacts(_ context.Context, _, lease uuid.UUID) (LeaseTruth, error) {
	t, ok := h.leases[lease]
	if h.err != nil {
		return LeaseTruth{}, h.err
	}
	if !ok {
		return LeaseTruth{}, errors.New("no rows")
	}
	return t, nil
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
	j.DeadlineAt = x.now.Add(time.Minute).UTC()
	l := w.Lease{JobID: j.ID, LeaseID: uuid.New(), Kind: "execution", ProjectID: x.project, Environment: "development", FunctionID: x.fn, ResourceID: exec, Generation: 1, ExecutionAttemptID: &attempt, DeadlineAt: j.DeadlineAt}
	return workerlogs.Scope{Job: j, Lease: l}
}

// real is a projected offer: the subject itself plus its digest.
func (x *hiddenFixture) real(purpose string, s workerlogs.Scope) Offer {
	raw := mustJSON(s)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hiddenDigest(s), Subject: raw}
}

// truthOf is the DB truth that agrees with s (a current lease).
func truthOf(s workerlogs.Scope) LeaseTruth {
	j, l := s.Job, s.Lease
	lid := l.LeaseID
	t := LeaseTruth{ProjectID: j.ProjectID, FunctionID: j.FunctionID, ResourceID: j.ResourceID, LeaseJobID: j.ID, Environment: j.Environment, Kind: j.Kind,
		JobState: "running", LeaseKind: l.Kind, LeaseState: "running", JobLeaseID: &lid, JobGeneration: l.Generation, LeaseGeneration: l.Generation,
		PolicyEpoch: j.PolicyEpoch, DeadlineAt: j.DeadlineAt, Current: true, FunctionState: "enabled", FunctionEnabled: true, LeaseAttemptID: l.ExecutionAttemptID, JobAttemptID: l.ExecutionAttemptID}
	rid := j.RuntimeID
	if j.Kind == "build" {
		t.BuildID, t.FunctionState, t.FunctionEnabled = j.BuildID, "draft", false
		t.BuildSourceID, t.BuildRuntimeID = j.SourceID, &rid
		return t
	}
	t.DeploymentConfigurationID, t.DeploymentVersionID, t.VersionObjectID, t.VersionRuntimeID = j.ConfigurationID, j.VersionID, j.ArtifactID, &rid
	actor, state := j.ActorType, "running"
	t.ExecutionID, t.ExecutionDeploymentID, t.ActorType, t.ActorKeyID, t.SubjectID, t.ExecutionState = j.ExecutionID, j.DeploymentID, &actor, j.ActorKeyID, j.SubjectID, &state
	return t
}

// l1 is an owner execution whose DB truth differs in one L1 field.
func (x *hiddenFixture) l1(purpose string, mut func(*LeaseTruth)) Offer {
	s := x.scope("owner", nil)
	x.known(s)
	t := x.h.leases[s.Lease.LeaseID]
	mut(&t)
	x.h.leases[s.Lease.LeaseID] = t
	return x.real(purpose, s)
}

func (x *hiddenFixture) known(s workerlogs.Scope) {
	if x.h.leases == nil {
		x.h.leases = map[uuid.UUID]LeaseTruth{}
	}
	x.h.leases[s.Lease.LeaseID] = truthOf(s)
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
		// A1: a deployment whose configuration references a revoked or purged
		// secret is not listed by PendingActivations, so it is refused.
		"revoked or purged secret reference (not listed)": func(x *hiddenFixture) Offer {
			x.h.acts = []Activation{{Function: a.Function, Deployment: uuid.New()}}
			return x.offer("activate", subject(x, "development", x.o.Manifest.OwnerID))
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
	key := uuid.New()
	for _, purpose := range []string{"capture", "secrets"} {
		x := newHidden(t, "policy")
		s := x.scope("owner", nil)
		x.known(s)
		r, e := x.decide(t, x.real(purpose, s))
		var id string
		if e != nil || json.Unmarshal(r, &id) != nil || !hex64.MatchString(id) {
			t.Fatalf("%s accept: %s %v", purpose, r, e)
		}
		if r2, _ := x.decide(t, x.real(purpose, s)); string(r2) != string(r) {
			t.Fatalf("%s identity not stable", purpose)
		}
		other := map[string]string{"capture": "secrets", "secrets": "capture"}[purpose]
		if r3, _ := x.decide(t, x.real(other, s)); string(r3) == string(r) {
			t.Fatalf("%s identity shared across purposes", purpose)
		}
		y := newHidden(t, "policy")
		app := y.scope("application", &key)
		y.known(app)
		y.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: y.project}
		y.f.keyActive = true
		if _, e := y.decide(t, y.real(purpose, app)); e != nil {
			t.Fatalf("%s pinned active key: %v", purpose, e)
		}
		cases := map[string]func(x *hiddenFixture) Offer{
			"subject does not match binding": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				o := x.real(purpose, s)
				o.Binding = hiddenDigest(x.scope("owner", nil))
				return o
			},
			"unknown field": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				var m map[string]any
				json.Unmarshal(mustJSON(s), &m)
				m["Extra"] = 1
				raw := mustJSON(m)
				return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hiddenDigest(json.RawMessage(raw)), Subject: raw}
			},
			"no subject (digest-only no longer accepted)": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				o := x.real(purpose, s)
				o.Subject = nil
				return o
			},
			"non-pinned project": func(x *hiddenFixture) Offer {
				x.project = uuid.New()
				s := x.scope("owner", nil)
				x.known(s)
				return x.real(purpose, s)
			},
			"project owned by someone else": func(x *hiddenFixture) Offer {
				x.f.owner = uuid.New()
				s := x.scope("owner", nil)
				x.known(s)
				return x.real(purpose, s)
			},
			"stale lease generation": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				t := x.h.leases[s.Lease.LeaseID]
				t.JobGeneration, t.LeaseGeneration = 2, 2
				x.h.leases[s.Lease.LeaseID] = t
				return x.real(purpose, s)
			},
			"expired lease (DB time)": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				t := x.h.leases[s.Lease.LeaseID]
				t.Current = false
				x.h.leases[s.Lease.LeaseID] = t
				return x.real(purpose, s)
			},
			"job now points to another lease": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				t := x.h.leases[s.Lease.LeaseID]
				other := uuid.New()
				t.JobLeaseID = &other
				x.h.leases[s.Lease.LeaseID] = t
				return x.real(purpose, s)
			},
			"trigger actor": func(x *hiddenFixture) Offer {
				s := x.scope("trigger", nil)
				x.known(s)
				return x.real(purpose, s)
			},
			"actor differs from the execution row": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				t := x.h.leases[s.Lease.LeaseID]
				trig := "trigger"
				t.ActorType = &trig
				x.h.leases[s.Lease.LeaseID] = t
				return x.real(purpose, s)
			},
			"unpinned key": func(x *hiddenFixture) Offer {
				s := x.scope("application", &key)
				x.known(s)
				x.f.keyActive = true
				return x.real(purpose, s)
			},
			"inactive key": func(x *hiddenFixture) Offer {
				s := x.scope("application", &key)
				x.known(s)
				x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.project}
				return x.real(purpose, s)
			},
			"wrong stage": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				s.Job.Environment, s.Lease.Environment = "production", "production"
				x.known(s)
				return x.real(purpose, s)
			},
			"lease token present": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				s.Lease.LeaseToken = "t"
				x.known(s)
				return x.real(purpose, s)
			},
			"cancelled execution": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				t := x.h.leases[s.Lease.LeaseID]
				t.ExecutionCancelled = true
				x.h.leases[s.Lease.LeaseID] = t
				return x.real(purpose, s)
			},
			"missing lease row": func(x *hiddenFixture) Offer { return x.real(purpose, x.scope("owner", nil)) },
			"L1 configuration not the deployment's": func(x *hiddenFixture) Offer {
				return x.l1(purpose, func(t *LeaseTruth) { o := uuid.New(); t.DeploymentConfigurationID = &o })
			},
			"L1 version not the deployment's": func(x *hiddenFixture) Offer {
				return x.l1(purpose, func(t *LeaseTruth) { o := uuid.New(); t.DeploymentVersionID = &o })
			},
			"L1 artifact not the version's": func(x *hiddenFixture) Offer {
				return x.l1(purpose, func(t *LeaseTruth) { o := uuid.New(); t.VersionObjectID = &o })
			},
			"L1 runtime not the version's": func(x *hiddenFixture) Offer {
				return x.l1(purpose, func(t *LeaseTruth) { o := uuid.New(); t.VersionRuntimeID = &o })
			},
			"db error": func(x *hiddenFixture) Offer {
				s := x.scope("owner", nil)
				x.known(s)
				x.h.err = errors.New("db")
				return x.real(purpose, s)
			},
		}
		for name, mk := range cases {
			z := newHidden(t, "policy")
			refused(t, purpose+": "+name, z, mk(z))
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
	j := w.Job{ID: uuid.New(), ProjectID: x.project, FunctionID: x.fn, ResourceID: build, RuntimeID: x.truth.RuntimeID, Environment: "development", Kind: "build", BuildID: &build, SourceID: &source, DeadlineAt: x.now.Add(time.Minute).UTC()}
	l := w.Lease{JobID: j.ID, LeaseID: uuid.New(), Kind: "build", ProjectID: x.project, Environment: "development", FunctionID: x.fn, ResourceID: build, Generation: 1, SourceID: &source, DeadlineAt: j.DeadlineAt}
	return workerlogs.Scope{Job: j, Lease: l}
}

// D1: build log capture is accepted for owner projects (draft functions
// included); secrets stay execution-only; other projects are refused.
func TestBuildCapture(t *testing.T) {
	x := newHidden(t, "policy")
	s := x.buildScope()
	x.known(s)
	r, e := x.decide(t, x.real("capture", s))
	var id string
	if e != nil || json.Unmarshal(r, &id) != nil || !hex64.MatchString(id) {
		t.Fatalf("build capture: %s %v", r, e)
	}
	refused(t, "build secrets", x, x.real("secrets", s))
	for name, mk := range map[string]func(x *hiddenFixture) workerlogs.Scope{
		"non-pinned project": func(x *hiddenFixture) workerlogs.Scope {
			x.project = uuid.New()
			s := x.buildScope()
			x.known(s)
			return s
		},
		"project owned by someone else": func(x *hiddenFixture) workerlogs.Scope {
			x.f.owner = uuid.New()
			s := x.buildScope()
			x.known(s)
			return s
		},
		"stale generation": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			x.known(s)
			t := x.h.leases[s.Lease.LeaseID]
			t.LeaseGeneration = 5
			x.h.leases[s.Lease.LeaseID] = t
			return s
		},
		"expired lease": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			x.known(s)
			t := x.h.leases[s.Lease.LeaseID]
			t.Current = false
			x.h.leases[s.Lease.LeaseID] = t
			return s
		},
		"deleted function": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			x.known(s)
			t := x.h.leases[s.Lease.LeaseID]
			t.FunctionState = "deleting"
			x.h.leases[s.Lease.LeaseID] = t
			return s
		},
		"L1 source not the build's": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			x.known(s)
			t := x.h.leases[s.Lease.LeaseID]
			o := uuid.New()
			t.BuildSourceID = &o
			x.h.leases[s.Lease.LeaseID] = t
			return s
		},
		"L1 runtime not the build's": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			x.known(s)
			t := x.h.leases[s.Lease.LeaseID]
			o := uuid.New()
			t.BuildRuntimeID = &o
			x.h.leases[s.Lease.LeaseID] = t
			return s
		},
		"actor key on a build": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			k := uuid.New()
			s.Job.ActorKeyID = &k
			x.known(s)
			return s
		},
		"wrong stage": func(x *hiddenFixture) workerlogs.Scope {
			s := x.buildScope()
			s.Job.Environment, s.Lease.Environment = "production", "production"
			x.known(s)
			return s
		},
	} {
		z := newHidden(t, "policy")
		refused(t, "build: "+name, z, z.real("capture", mk(z)))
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
