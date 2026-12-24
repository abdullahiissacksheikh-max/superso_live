package observer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// StopReader reads the launcher's signed stop record for one physical binding
// (hostobservation.Read on observations/<deployment>/launcher-stop-<binding>),
// verified against the owner-pinned launcher key. Any doubt is an error.
type StopReader interface {
	Read(key ed25519.PublicKey, binding string) (obs.Stop, error)
	// Recorded: any stop exists for the lease ID or the binding, fresh or
	// stale (any doubt: true).
	Recorded(lease uuid.UUID, binding string) bool
	// Started returns the launcher's signed launch marker for the lease:
	// (marker, true, nil), (zero, false, nil) if none, error on any doubt.
	Started(key ed25519.PublicKey, lease uuid.UUID) (obs.Start, bool, error)
}

// RecoveryLease is the database's current view of one job lease (read-only).
type RecoveryLease struct {
	JobID, WorkerID, ProjectID, FunctionID uuid.UUID
	Environment, Kind                      string
	LeaseState, JobState                   string
	Generation                             int64
	// Current: the job row still points at this lease, worker and generation.
	Current bool
	// Expired: lease_expires_at + 5 s <= clock_timestamp() (the engine's own
	// recovery gate), evaluated by the database clock.
	Expired bool
	// Quiet: lease_expires_at + LaunchQuiet <= clock_timestamp(). Leased_at
	// is immutable; lease_expires_at only moves forward with heartbeats of a
	// live lease, and no launch can pass its live-lease challenge after it.
	Quiet bool
}

const (
	// UnmeteredGrace is added to a launch marker's signed deadline before an
	// unmetered recovery. It must exceed the launcher↔observer clock skew
	// plus the launcher's teardown time (reap 2 s).
	UnmeteredGrace = 120 * time.Second
	// LaunchQuiet is how long after lease expiry (DB clock) an unmarked lease
	// must stay unmarked. It must exceed the DB↔launcher clock skew plus the
	// time between a launcher's live-lease challenge and its marker write
	// (the marker is written before the challenge, so normally zero).
	LaunchQuiet = 60 * time.Second
)

// RecoveryFacts is implemented by Facts that can read lease currency. A Facts
// without it refuses every recover decision.
type RecoveryFacts interface {
	OpenLease(ctx context.Context, lease uuid.UUID) (RecoveryLease, error)
}

// recoverPreparation verifies purpose "recover" for a BUILD or READINESS job
// (physical role). The authority forwards these exactly (execution recovery
// uses the execution-recover cohort instead). Recovery can only settle a lease
// as uncertain/WORKER_LOST; it never manufactures a result. Every condition
// must hold:
//
//   - the subject is the canonical PhysicalScope (no bearer token) of a build
//     or readiness job whose peer is a pinned worker and launcher;
//   - the project is owner-pinned and owned (OwnerProject);
//   - the pinned launcher signed a fresh stop record for exactly this binding
//     that matches the subject: a measured teardown, or NotStarted (no guest
//     process was ever created);
//   - the database still shows this lease open and current for this job,
//     worker and generation, and expired past the engine's 5 s grace.
//
// Worker revocation does not block recovery (measured cleanup must stay
// possible), so WorkerActive is deliberately not required.
//
// Purpose "recover-unmetered" (unmetered bool) replaces the stop-record
// condition for a lease for which no launcher published a stop. All lookups
// are keyed by the DB-anchored lease ID, never only by the API-presented
// subject hash. It requires an observations reader (Stops), and refuses if
// ANY stop exists for the lease or binding, fresh or stale. Then either:
//   - a signed launch marker exists for the lease (a launch began, and the
//     launcher died before recording a stop): the observer's clock must be
//     past the marker's signed deadline + UnmeteredGrace. The supervisor kills
//     every guest of the lease at that deadline; or
//   - no marker exists: no launch ever began (the marker precedes any guest
//     process), and the lease must have been expired for LaunchQuiet by the
//     DB clock, so no launch can start any more.
//
// Clock-skew bound: launcher host vs observer host < UnmeteredGrace (same
// host in the planned topology), DB vs launcher host < LaunchQuiet; operate
// NTP with an alarm well below either.
func (o *Observer) recoverPreparation(ctx context.Context, raw []byte, binding string, unmetered bool) (json.RawMessage, error) {
	m := o.Manifest
	rf, ok := o.Facts.(RecoveryFacts)
	if m.Role != "physical" || o.Stops == nil || !ok || binding != hashOf(raw) {
		return nil, ErrRefused
	}
	var b w.Physical
	if !strict(raw, &b) || b.Lease.LeaseToken != "" {
		return nil, ErrRefused
	}
	scope, e := w.PhysicalScope(b.Peer, b.Job, b.Lease)
	if e != nil || !bytes.Equal(mustJSON(scope), raw) {
		return nil, ErrRefused
	}
	p, j, l := b.Peer, b.Job, b.Lease
	if j.Kind != "build" && j.Kind != "readiness" || p.Pool != j.Kind || j.ExecutionID != nil || l.ExecutionAttemptID != nil ||
		!sp.StageEnvironment(m.Stage, j.Environment) || j.BuildID == nil || j.SourceID == nil || j.RuntimeKey == "" ||
		j.Kind == "build" && j.DeploymentID != nil || j.Kind == "readiness" && (j.DeploymentID == nil || *j.DeploymentID == uuid.Nil) {
		return nil, ErrRefused
	}
	pinned := false
	for _, k := range m.Workers {
		if k.ID == p.ID && k.Pool == p.Pool && k.CertificateSHA256 == p.CertificateFingerprint {
			pinned = true
		}
	}
	pin, ok := m.Launchers[p.CertificateFingerprint]
	if !pinned || !ok || len(pin.Key) != ed25519.PublicKeySize || pin.Pool != j.Kind || pin.Runtime != j.RuntimeKey {
		return nil, ErrRefused
	}
	if o.OwnerProject(ctx, j.ProjectID) != nil {
		return nil, ErrRefused
	}
	quietNeeded := false
	if unmetered {
		if o.Stops.Recorded(l.LeaseID, binding) {
			return nil, ErrRefused // any stop, fresh or stale: never bypass its meter
		}
		start, started, e := o.Stops.Started(pin.Key, l.LeaseID)
		if e != nil {
			return nil, ErrRefused
		}
		if started {
			if start.Stage != m.Stage || start.Deployment != m.Deployment || start.Certificate != p.CertificateFingerprint || start.Pool != j.Kind || start.Runtime != pin.Runtime ||
				start.ProjectID != j.ProjectID || start.FunctionID != j.FunctionID || start.JobID != j.ID || start.LeaseID != l.LeaseID || start.Generation != l.Generation ||
				!o.Now().After(time.Unix(start.Deadline, 0).Add(UnmeteredGrace)) {
				return nil, ErrRefused
			}
		} else {
			quietNeeded = true
		}
	} else {
		stop, e := o.Stops.Read(pin.Key, binding)
		if e != nil || stop.Binding != binding || !stop.Matches(b, pin, m.Stage, m.Deployment) {
			return nil, ErrRefused
		}
	}
	t, e := rf.OpenLease(ctx, l.LeaseID)
	if e != nil || !t.Current || !t.Expired || quietNeeded && !t.Quiet || t.JobID != j.ID || t.WorkerID != p.ID || t.ProjectID != j.ProjectID || t.FunctionID != j.FunctionID ||
		t.Environment != j.Environment || t.Kind != j.Kind || t.Generation != l.Generation ||
		t.LeaseState != "leased" && t.LeaseState != "running" || t.JobState != "leased" && t.JobState != "running" {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// DirStops reads launcher stop records from the deployment's observations
// directory (opened with hostobservation.OpenDirectory).
type DirStops struct{ Root *os.Root }

func (d DirStops) Read(key ed25519.PublicKey, binding string) (obs.Stop, error) {
	return obs.Read(d.Root, key, binding)
}
func (d DirStops) Recorded(lease uuid.UUID, binding string) bool {
	return obs.StopRecorded(d.Root, lease, binding)
}
func (d DirStops) Started(key ed25519.PublicKey, lease uuid.UUID) (obs.Start, bool, error) {
	return obs.ReadStart(d.Root, key, lease)
}
