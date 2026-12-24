package observer

import (
	"bytes"
	"context"
	"encoding/json"
	"unicode/utf8"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// executionTemplate verifies the ExecutionPolicy cohort preimage
// (cmd/functions-authority/execution.go templatePreimage):
//
//	[stage, deployment, launcher pin, peer, job with ID/ResourceID/ExecutionID/DeadlineAt zeroed]
//
// EVERY field is checked against the owner manifest or the read-only DB;
// a field that cannot be verified refuses the whole record.
func (o *Observer) executionTemplate(ctx context.Context, raw []byte) (json.RawMessage, error) {
	m := o.Manifest
	var parts []json.RawMessage
	if m.Role != "physical" || json.Unmarshal(raw, &parts) != nil || len(parts) != 5 {
		return nil, ErrRefused
	}
	var stage string
	var deployment uuid.UUID
	var pin obs.Pin
	var peer w.Peer
	var j w.Job
	if !strict(parts[0], &stage) || !strict(parts[1], &deployment) || !strict(parts[2], &pin) || !strict(parts[3], &peer) || !strict(parts[4], &j) {
		return nil, ErrRefused
	}
	if canonical, e := json.Marshal([]any{stage, deployment, pin, peer, j}); e != nil || !bytes.Equal(canonical, raw) {
		return nil, ErrRefused
	}
	if stage != m.Stage || deployment != m.Deployment {
		return nil, ErrRefused
	}
	// Peer and launcher: both pinned by the owner, and the worker live in the DB.
	want, ok := m.Launchers[peer.CertificateFingerprint]
	if !ok || !bytes.Equal(want.Key, pin.Key) || want.Pool != pin.Pool || want.Runtime != pin.Runtime || pin.Pool != "execution" || pin.Runtime != m.Runtime {
		return nil, ErrRefused
	}
	if _, e := o.peer(ctx, mustJSON(sp.PeerRuntime{Peer: peer, Runtime: j.RuntimeKey})); e != nil || peer.Pool != "execution" {
		return nil, ErrRefused
	}
	// Template shape: no per-execution identity, no build/readiness material.
	if j.ID != uuid.Nil || j.ResourceID != uuid.Nil || j.ExecutionID != nil || !j.DeadlineAt.IsZero() || j.Kind != "execution" ||
		!sp.StageEnvironment(m.Stage, j.Environment) || j.SourceObjectID != nil || j.BuildProfile != nil || j.BuildProfileDigest != "" ||
		j.ReadinessProfile != nil || j.ReadinessProfileDigest != "" || j.DeploymentID == nil || j.VersionID == nil || j.BuildID == nil ||
		j.SourceID == nil || j.ArtifactID == nil || j.ConfigurationID == nil || j.RuntimeKey != m.Runtime {
		return nil, ErrRefused
	}
	if o.OwnerProject(ctx, j.ProjectID) != nil {
		return nil, ErrRefused
	}
	truth, e := o.Facts.ActiveExecution(ctx, j.ProjectID, j.Environment, j.FunctionID, *j.DeploymentID)
	if e != nil || truth.PolicyEpoch != j.PolicyEpoch || truth.VersionID != *j.VersionID || truth.BuildID != *j.BuildID ||
		truth.SourceID != *j.SourceID || truth.ArtifactID != *j.ArtifactID || truth.ConfigurationID != *j.ConfigurationID ||
		truth.RuntimeID != j.RuntimeID || truth.Runtime.ID != j.RuntimeKey || truth.Runtime.Status != "qualified" ||
		!bytes.Equal(mustJSON(truth.Runtime), mustJSON(j.Runtime)) {
		return nil, ErrRefused
	}
	caps, e := o.Facts.WorkerCapabilities(ctx, peer.ID)
	if e != nil || !sameJSON(caps, j.WorkerCapabilities) {
		return nil, ErrRefused
	}
	// Actor (owner-only). ActorType is written by the API role, so "owner" is
	// NOT proof of who called: it is accepted only for a pinned owner project
	// (OwnerProject above) with ActorKeyID and SubjectID nil exactly as
	// execution.insertAdmissionFor writes them, and every other field is
	// compared with the deployment's DB truth above. A template has no
	// execution row yet (ExecutionID is zeroed by the cohort), so the row
	// itself is checked by the authority's own SQL gates at admission.
	switch j.ActorType {
	case "owner":
		if j.ActorKeyID != nil || j.SubjectID != nil {
			return nil, ErrRefused
		}
	case "application":
		// Only a key pinned in the owner manifest AND bound there to this
		// project; the DB must agree it belongs to it, is active and unexpired.
		if j.ActorKeyID == nil || m.ApplicationKeys[*j.ActorKeyID] != j.ProjectID || j.ProjectID == uuid.Nil {
			return nil, ErrRefused
		}
		if active, e := o.Facts.ApplicationKeyActive(ctx, j.ProjectID, *j.ActorKeyID); e != nil || !active {
			return nil, ErrRefused
		}
		// SubjectID is UNVERIFIED: an opaque caller id chosen under that key.
		// It is bounded here, grants nothing, and never enters audit or evidence.
		if j.SubjectID != nil && (*j.SubjectID == "" || len(*j.SubjectID) > 200 || !utf8.ValidString(*j.SubjectID)) {
			return nil, ErrRefused
		}
	default: // trigger and anything else: refused in owner-only mode
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

func mustJSON(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		return nil
	}
	return b
}

func sameJSON(a, b json.RawMessage) bool {
	var x, y bytes.Buffer
	if json.Compact(&x, a) != nil || json.Compact(&y, b) != nil {
		return false
	}
	return bytes.Equal(x.Bytes(), y.Bytes())
}
