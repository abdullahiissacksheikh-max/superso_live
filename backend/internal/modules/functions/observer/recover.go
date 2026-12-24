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
	// PastDeadline: the job's deadline_at + UnmeteredGrace <= clock_timestamp().
	PastDeadline bool
}

// UnmeteredGrace is added to the job deadline before an unmetered recovery.
const UnmeteredGrace = 120 * time.Second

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
// condition for a lease no launcher recorded (the worker died before any
// launch, or the record is no longer fresh): it requires that NO fresh
// matching stop exists (so a metered teardown is never bypassed) and that the
// job deadline plus unmeteredGrace has passed by the database clock. Every
// guest is bounded by that deadline (launcher deadline context and the
// supervisor's run deadline), so none can still run under this lease.
func (o *Observer) recoverPreparation(ctx context.Context, raw []byte, binding string, unmetered bool) (json.RawMessage, error) {
	m := o.Manifest
	rf, ok := o.Facts.(RecoveryFacts)
	if m.Role != "physical" || o.Stops == nil && !unmetered || !ok || binding != hashOf(raw) {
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
	if unmetered {
		if o.Stops != nil {
			if stop, e := o.Stops.Read(pin.Key, binding); e == nil && stop.Matches(b, pin, m.Stage, m.Deployment) {
				return nil, ErrRefused // a fresh stop exists: recover with its meter
			}
		}
	} else {
		stop, e := o.Stops.Read(pin.Key, binding)
		if e != nil || stop.Binding != binding || !stop.Matches(b, pin, m.Stage, m.Deployment) {
			return nil, ErrRefused
		}
	}
	t, e := rf.OpenLease(ctx, l.LeaseID)
	if e != nil || !t.Current || !t.Expired || unmetered && !t.PastDeadline || t.JobID != j.ID || t.WorkerID != p.ID || t.ProjectID != j.ProjectID || t.FunctionID != j.FunctionID ||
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
