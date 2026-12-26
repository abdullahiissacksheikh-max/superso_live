package observer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/persistence"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Digest-only purposes. functions-authority offers these WITHOUT a subject
// (sp.ProjectsSubject is false), so the observer never receives the
// requester's bytes. It rebuilds every current candidate subject from
// read-only facts, exactly as the API builds it, and signs only if one
// candidate's SHA-256 equals the offered binding. No candidate, an error, or
// more than maxCandidates candidates refuses.
var hiddenPurposes = map[string]bool{"expire-preparation": true, "activate": true, "invocation": true}

const maxCandidates = 256

// Activation is one deployment the database shows as ready to activate.
type Activation struct{ Function, Deployment uuid.UUID }

// HiddenFacts reconstructs digest-only subjects from the read-only database
// role. It is a separate, optional interface: an observer without it refuses
// every digest-only purpose. Implementations return complete candidates in
// the exact in-memory form the API hashes (UTC times, nil vs empty preserved)
// and never return secret values beyond what the API itself hashes.
type HiddenFacts interface {
	// Queued build/readiness jobs of these projects whose deadline has passed
	// (the TimeoutPreparations query: state 'queued', deadline_at <= now).
	ExpiredPreparations(ctx context.Context, projects []uuid.UUID) ([]w.PreparationExpiry, error)
	// Deployments of the project/environment that are ready but not active.
	PendingActivations(ctx context.Context, project uuid.UUID, environment string) ([]Activation, error)
	// The execution.deploymentFor result for every enabled function of the
	// project/environment, with DeadlineAt zeroed (as Qualify hashes it).
	InvocationAuthorities(ctx context.Context, project uuid.UUID, environment string) ([]execution.DeploymentAuthority, error)
	// LeaseFacts reads the DB truth for one job and one of its leases
	// (capture/secrets). Lease currency is decided by DB time.
	LeaseFacts(ctx context.Context, job, lease uuid.UUID) (LeaseTruth, error)
}

// LeaseTruth is what the database says about a job, its lease, its function
// and (for executions) its execution row. Nothing secret: no token hash,
// no sealed claim reply, no claim key.
type LeaseTruth struct {
	ProjectID, FunctionID, ResourceID, LeaseJobID      uuid.UUID
	Environment, Kind, JobState, LeaseKind, LeaseState string
	BuildID, ExecutionID, JobLeaseID, JobAttemptID     *uuid.UUID
	LeaseAttemptID                                     *uuid.UUID
	JobGeneration, LeaseGeneration, PolicyEpoch        int64
	DeadlineAt                                         time.Time
	Current                                            bool // both lease expiries and the deadline are after DB clock_timestamp()
	FunctionState                                      string
	FunctionEnabled                                    bool
	ActorType                                          *string
	ActorKeyID, ExecutionDeploymentID                  *uuid.UUID
	SubjectID, ExecutionState                          *string
	ExecutionCancelled                                 bool
	// L1: the execution's OWN deployment (not necessarily the active one) and
	// its version; for builds, the build row.
	DeploymentConfigurationID, DeploymentVersionID *uuid.UUID
	VersionObjectID, VersionRuntimeID              *uuid.UUID
	BuildSourceID, BuildRuntimeID                  *uuid.UUID
}

func hiddenDigest(v any) string {
	h := sha256.Sum256(mustJSON(v))
	return hex.EncodeToString(h[:])
}

// environments returns the environments this observer's stage may decide for.
func (o *Observer) environments() []string {
	var out []string
	for _, e := range []string{"development", "production"} {
		if sp.StageEnvironment(o.Manifest.Stage, e) {
			out = append(out, e)
		}
	}
	return out
}

// owner-only projects that also pass the DB ownership gate.
func (o *Observer) ownedProjects(ctx context.Context) []uuid.UUID {
	var out []uuid.UUID
	for _, p := range o.Manifest.Projects {
		if o.OwnerProject(ctx, p) == nil {
			out = append(out, p)
		}
	}
	return out
}

// principals are the actors allowed by the U4 rule for one project: the
// pinned owner, and each application key pinned to this project and active.
// An application principal with an end-user subject cannot be enumerated and
// is therefore refused.
func (o *Observer) principals(ctx context.Context, project uuid.UUID, environment string) []execution.Principal {
	out := []execution.Principal{{ProjectID: project, OwnerID: o.Manifest.OwnerID, Environment: environment}}
	for key, p := range o.Manifest.ApplicationKeys {
		if p != project || key == uuid.Nil {
			continue
		}
		if ok, e := o.Facts.ApplicationKeyActive(ctx, project, key); e == nil && ok {
			out = append(out, execution.Principal{ProjectID: project, KeyID: key, Environment: environment})
		}
	}
	return out
}

// expire-preparation (physical role): an expired, never-started build or
// readiness job of an owner project, in an environment of the pinned stage.
func (o *Observer) expirePreparation(ctx context.Context, binding string) (json.RawMessage, error) {
	h := o.Hidden
	if o.Manifest.Role != "physical" || h == nil {
		return nil, ErrRefused
	}
	projects := o.ownedProjects(ctx)
	if len(projects) == 0 {
		return nil, ErrRefused
	}
	list, e := h.ExpiredPreparations(ctx, projects)
	if e != nil || len(list) > maxCandidates {
		return nil, ErrRefused
	}
	now := o.Now()
	for _, v := range list {
		if hiddenDigest(v) != binding {
			continue
		}
		owned := false
		for _, p := range projects {
			owned = owned || p == v.ProjectID
		}
		// No FunctionLive here: a draft function (enabled=false until its first
		// activation) has queued builds too. HiddenFacts returns only rows the
		// API's own sweep would list.
		if !owned || !v.Valid() || v.Deadline.Location() != time.UTC || v.Deadline.After(now) || !sp.StageEnvironment(o.Manifest.Stage, v.Environment) {
			return nil, ErrRefused
		}
		return json.RawMessage("true"), nil
	}
	return nil, ErrRefused
}

// activate (policy role): the pinned owner activating a ready deployment of a
// live function in an owner project. RevokeExisting is always true: fencing
// the previous deployment's capabilities is the conservative choice, because
// the observer cannot prove that the new policy is not a reduction.
func (o *Observer) activate(ctx context.Context, binding string) (json.RawMessage, error) {
	h := o.Hidden
	if o.Manifest.Role != "policy" || h == nil {
		return nil, ErrRefused
	}
	for _, project := range o.ownedProjects(ctx) {
		for _, env := range o.environments() {
			list, e := h.PendingActivations(ctx, project, env)
			if e != nil || len(list) > maxCandidates {
				return nil, ErrRefused
			}
			scope := persistence.Scope{ProjectID: project, OwnerID: o.Manifest.OwnerID, Environment: env}
			for _, a := range list {
				// No FunctionLive: the first activation is what enables a draft
				// function (persistence activateTx refuses only deleting/deleted,
				// which PendingActivations already excludes).
				if a.Function == uuid.Nil || a.Deployment == uuid.Nil || hiddenDigest([]any{scope, a.Function, a.Deployment}) != binding {
					continue
				}
				return json.RawMessage(`{"Approved":true,"RevokeExisting":true}`), nil
			}
		}
	}
	return nil, ErrRefused
}

// invocation (policy role): a U4 principal invoking the ACTIVE deployment of
// a live function in an owner project. The candidate must agree with the
// independent ActiveExecution facts. The result promises qualification only
// until the record itself expires.
func (o *Observer) invocation(ctx context.Context, binding string, expires int64) (json.RawMessage, error) {
	h := o.Hidden
	if o.Manifest.Role != "policy" || h == nil {
		return nil, ErrRefused
	}
	for _, project := range o.ownedProjects(ctx) {
		for _, env := range o.environments() {
			list, e := h.InvocationAuthorities(ctx, project, env)
			if e != nil || len(list) > maxCandidates {
				return nil, ErrRefused
			}
			for _, p := range o.principals(ctx, project, env) {
				for _, a := range list {
					if !a.DeadlineAt.IsZero() || hiddenDigest([]any{p, a}) != binding {
						continue
					}
					if ok, e := o.Facts.FunctionLive(ctx, project, env, a.FunctionID); e != nil || !ok {
						return nil, ErrRefused
					}
					t, e := o.Facts.ActiveExecution(ctx, project, env, a.FunctionID, a.DeploymentID)
					if e != nil || t.PolicyEpoch != a.PolicyEpoch || t.VersionID != a.VersionID || t.ConfigurationID != a.ConfigurationID ||
						t.ArtifactID != a.ArtifactID || t.RuntimeID != a.RuntimeID {
						return nil, ErrRefused
					}
					return mustJSON(time.Unix(expires, 0).UTC()), nil
				}
			}
		}
	}
	return nil, ErrRefused
}

// capture / secrets (policy role). The authority now projects the real
// subject (sp.ProjectsSubject; audited: no token, key or secret value), so it
// is decoded exactly and checked against DB facts: the job and its CURRENT
// lease (generation, DB-time expiry), an owner project in the stage's
// environment, and the actor rule (pinned owner or pinned active key;
// triggers refused). Executions for both purposes; builds for capture only.
// WorkerCapabilities, Runtime and the profiles are not rebuilt.
// The result is an opaque identity, stable for the same subject and facts.
func (o *Observer) leaseScope(ctx context.Context, raw []byte, binding, purpose string) (json.RawMessage, error) {
	h := o.Hidden
	var s workerlogs.Scope
	if o.Manifest.Role != "policy" || h == nil || !strict(raw, &s) {
		return nil, ErrRefused
	}
	j, l := s.Job, s.Lease
	if l.LeaseToken != "" || !sp.StageEnvironment(o.Manifest.Stage, j.Environment) || o.OwnerProject(ctx, j.ProjectID) != nil ||
		l.JobID != j.ID || l.Kind != j.Kind || l.ProjectID != j.ProjectID || l.Environment != j.Environment ||
		l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || !l.DeadlineAt.Equal(j.DeadlineAt) {
		return nil, ErrRefused
	}
	t, e := h.LeaseFacts(ctx, j.ID, l.LeaseID)
	if e != nil || t.ProjectID != j.ProjectID || t.Environment != j.Environment || t.Kind != j.Kind || t.FunctionID != j.FunctionID ||
		t.ResourceID != j.ResourceID || !running(t.JobState) || !running(t.LeaseState) || t.LeaseJobID != j.ID || t.LeaseKind != j.Kind ||
		t.JobLeaseID == nil || *t.JobLeaseID != l.LeaseID || t.JobGeneration != l.Generation || t.LeaseGeneration != l.Generation ||
		!t.Current || !t.DeadlineAt.Equal(j.DeadlineAt) || t.PolicyEpoch != j.PolicyEpoch {
		return nil, ErrRefused
	}
	ok := false
	switch j.Kind {
	case "execution":
		ok = o.executionActor(ctx, j, l, t)
	case "build":
		ok = purpose == "capture" && j.BuildID != nil && t.BuildID != nil && *j.BuildID == *t.BuildID && j.ResourceID == *j.BuildID &&
			j.ExecutionID == nil && t.ExecutionID == nil && l.ExecutionAttemptID == nil && t.LeaseAttemptID == nil &&
			j.ActorType == "" && j.ActorKeyID == nil && j.SubjectID == nil && t.FunctionState != "deleting" && t.FunctionState != "deleted" &&
			j.SourceID != nil && sameID(j.SourceID, t.BuildSourceID) && t.BuildRuntimeID != nil && j.RuntimeID == *t.BuildRuntimeID
	}
	if !ok {
		return nil, ErrRefused
	}
	id := sha256.Sum256(mustJSON([]any{"superso-observer-lease-identity-v1", purpose, binding, j.ConfigurationID, j.PolicyEpoch}))
	return mustJSON(hex.EncodeToString(id[:])), nil
}

func running(state string) bool { return state == "leased" || state == "running" }

func sameID(a, b *uuid.UUID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

// executionActor: the execution row agrees with the job, its attempt is the
// lease's attempt, the function is enabled, and the actor passes U4.
func (o *Observer) executionActor(ctx context.Context, j w.Job, l w.Lease, t LeaseTruth) bool {
	if j.ExecutionID == nil || !sameID(j.ExecutionID, t.ExecutionID) || j.ResourceID != *j.ExecutionID || j.DeploymentID == nil ||
		!sameID(j.DeploymentID, t.ExecutionDeploymentID) || l.ExecutionAttemptID == nil || !sameID(l.ExecutionAttemptID, t.LeaseAttemptID) ||
		!sameID(l.ExecutionAttemptID, t.JobAttemptID) || t.ExecutionState == nil || !running(*t.ExecutionState) || t.ExecutionCancelled ||
		!t.FunctionEnabled || t.FunctionState != "enabled" || t.ActorType == nil || *t.ActorType != j.ActorType || !sameID(j.ActorKeyID, t.ActorKeyID) ||
		(j.SubjectID == nil) != (t.SubjectID == nil) || j.SubjectID != nil && *j.SubjectID != *t.SubjectID {
		return false
	}
	// L1: configuration, version, artifact and runtime are the execution's own
	// deployment's (earlier executions keep running on a superseded deployment).
	if j.ConfigurationID == nil || !sameID(j.ConfigurationID, t.DeploymentConfigurationID) || j.VersionID == nil || !sameID(j.VersionID, t.DeploymentVersionID) ||
		j.ArtifactID == nil || !sameID(j.ArtifactID, t.VersionObjectID) || t.VersionRuntimeID == nil || j.RuntimeID != *t.VersionRuntimeID {
		return false
	}
	switch j.ActorType {
	case "owner":
		return j.ActorKeyID == nil && j.SubjectID == nil
	case "application":
		if j.ActorKeyID == nil || o.Manifest.ApplicationKeys[*j.ActorKeyID] != j.ProjectID {
			return false
		}
		active, e := o.Facts.ApplicationKeyActive(ctx, j.ProjectID, *j.ActorKeyID)
		return e == nil && active
	}
	return false // triggers and anything else
}
