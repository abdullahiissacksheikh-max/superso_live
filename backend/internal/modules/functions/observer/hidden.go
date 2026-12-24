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
var hiddenPurposes = map[string]bool{"expire-preparation": true, "activate": true, "invocation": true, "capture": true, "secrets": true}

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
	// workerlogs.Scope (Job + Lease, LeaseToken empty) of every leased or
	// running execution job of the project/environment.
	ExecutionScopes(ctx context.Context, project uuid.UUID, environment string) ([]workerlogs.Scope, error)
	// The same for leased or running BUILD jobs (capture only: build logs are
	// captured with no secrets; logpolicy.Store.Load supports j.Kind=="build").
	BuildScopes(ctx context.Context, project uuid.UUID, environment string) ([]workerlogs.Scope, error)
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

// capture / secrets (policy role): the current lease of a running execution
// job of an owner project, started by a U4 actor (triggers refused), that
// agrees with the ActiveExecution facts. The result is an opaque, stable
// identity: the same subject and facts always give the same value, and it
// commits to the purpose, binding, configuration and policy epoch.
func (o *Observer) leaseIdentity(ctx context.Context, binding, purpose string) (json.RawMessage, error) {
	h := o.Hidden
	if o.Manifest.Role != "policy" || h == nil {
		return nil, ErrRefused
	}
	for _, project := range o.ownedProjects(ctx) {
		for _, env := range o.environments() {
			list, e := h.ExecutionScopes(ctx, project, env)
			if e != nil || len(list) > maxCandidates {
				return nil, ErrRefused
			}
			if purpose == "capture" { // D1: build logs are captured too; secrets stay execution-only
				builds, e := h.BuildScopes(ctx, project, env)
				if e != nil || len(builds) > maxCandidates {
					return nil, ErrRefused
				}
				list = append(list, builds...)
			}
			for _, s := range list {
				if hiddenDigest(s) != binding {
					continue
				}
				ok := false
				switch s.Job.Kind {
				case "execution":
					ok = o.executionLease(ctx, s, project, env)
				case "build":
					ok = purpose == "capture" && buildLease(s, project, env)
				}
				if !ok {
					return nil, ErrRefused
				}
				id := sha256.Sum256(mustJSON([]any{"superso-observer-lease-identity-v1", purpose, binding, s.Job.ConfigurationID, s.Job.PolicyEpoch}))
				return mustJSON(hex.EncodeToString(id[:])), nil
			}
		}
	}
	return nil, ErrRefused
}

func (o *Observer) executionLease(ctx context.Context, s workerlogs.Scope, project uuid.UUID, env string) bool {
	j, l := s.Job, s.Lease
	if j.Kind != "execution" || j.ProjectID != project || j.Environment != env || j.ExecutionID == nil || j.DeploymentID == nil || j.ConfigurationID == nil ||
		l.LeaseToken != "" || l.JobID != j.ID || l.Kind != j.Kind || l.ProjectID != j.ProjectID || l.Environment != j.Environment ||
		l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || j.ResourceID != *j.ExecutionID || l.ExecutionAttemptID == nil {
		return false
	}
	switch j.ActorType {
	case "owner":
		if j.ActorKeyID != nil || j.SubjectID != nil {
			return false
		}
	case "application":
		if j.ActorKeyID == nil || o.Manifest.ApplicationKeys[*j.ActorKeyID] != project {
			return false
		}
		if ok, e := o.Facts.ApplicationKeyActive(ctx, project, *j.ActorKeyID); e != nil || !ok {
			return false
		}
	default:
		return false // triggers and anything else: refused
	}
	if ok, e := o.Facts.FunctionLive(ctx, project, env, j.FunctionID); e != nil || !ok {
		return false
	}
	t, e := o.Facts.ActiveExecution(ctx, project, env, j.FunctionID, *j.DeploymentID)
	return e == nil && t.PolicyEpoch == j.PolicyEpoch && t.ConfigurationID == *j.ConfigurationID && t.RuntimeID == j.RuntimeID &&
		(j.VersionID == nil || t.VersionID == *j.VersionID) && (j.ArtifactID == nil || t.ArtifactID == *j.ArtifactID)
}

// buildLease: a build job of an owner project (no actor fields: builds are
// owner-started through the management API), its lease matching it, no
// execution attempt. FunctionLive is not required: a draft function builds
// before its first activation.
func buildLease(s workerlogs.Scope, project uuid.UUID, env string) bool {
	j, l := s.Job, s.Lease
	return j.Kind == "build" && j.ProjectID == project && j.Environment == env && j.BuildID != nil && j.SourceID != nil &&
		j.ResourceID == *j.BuildID && j.ExecutionID == nil && j.ActorType == "" && j.ActorKeyID == nil && j.SubjectID == nil &&
		l.LeaseToken == "" && l.JobID == j.ID && l.Kind == j.Kind && l.ProjectID == j.ProjectID && l.Environment == j.Environment &&
		l.FunctionID == j.FunctionID && l.ResourceID == j.ResourceID && l.ExecutionAttemptID == nil
}
