package observer

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/google/uuid"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/execution"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// Standing records (policy role) are signed ONLY from owner-pinned manifest
// values; the requester's subject is compared, never trusted.

// control: the API's exact control scope (stage, API profile pin, database,
// role, server, port) must equal the pinned scope.
func (o *Observer) control(raw []byte) (json.RawMessage, error) {
	var s sp.ControlScope
	if o.Manifest.Role != "policy" || o.Manifest.Control == nil || !strict(raw, &s) || s != *o.Manifest.Control || s.Stage != o.Manifest.Stage {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// wrapping: a pinned secret-wrapping key ID.
func (o *Observer) wrapping(raw []byte) (json.RawMessage, error) {
	var id string
	if o.Manifest.Role != "policy" || !strict(raw, &id) || !pinnedArtifactKey(o.Manifest.WrappingKeyIDs, id) {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// capability-key: a pinned (key ID, purpose) pair.
func (o *Observer) capabilityKey(raw []byte) (json.RawMessage, error) {
	var pair []string
	if o.Manifest.Role != "policy" || !strict(raw, &pair) || len(pair) != 2 || !pinnedArtifactKey(o.Manifest.CapabilityKeys[pair[0]], pair[1]) {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// input-mac: a pinned input MAC key for a live function of an owner project.
func (o *Observer) inputMAC(ctx context.Context, raw []byte) (json.RawMessage, error) {
	var parts []json.RawMessage
	var s execution.InputScope
	var id string
	if o.Manifest.Role != "policy" || json.Unmarshal(raw, &parts) != nil || len(parts) != 2 || !strict(parts[0], &s) || !strict(parts[1], &id) {
		return nil, ErrRefused
	}
	if !bytes.Equal(mustJSON([]any{s, id}), raw) || !pinnedArtifactKey(o.Manifest.InputKeyIDs, id) || !sp.StageEnvironment(o.Manifest.Stage, s.Principal.Environment) ||
		s.FunctionID == uuid.Nil || o.OwnerProject(ctx, s.Principal.ProjectID) != nil {
		return nil, ErrRefused
	}
	if ok, e := o.Facts.FunctionLive(ctx, s.Principal.ProjectID, s.Principal.Environment, s.FunctionID); e != nil || !ok {
		return nil, ErrRefused
	}
	// U4, the agreed actor rule: the pinned owner (execution.owner semantics:
	// OwnerID set, no key, no subject), or an application key pinned to THIS
	// project and active and unexpired in the DB. Everything else is refused.
	pr := s.Principal
	switch {
	case pr.OwnerID != uuid.Nil:
		if pr.OwnerID != o.Manifest.OwnerID || pr.KeyID != uuid.Nil || pr.SubjectID != "" {
			return nil, ErrRefused
		}
	case pr.KeyID != uuid.Nil:
		if o.Manifest.ApplicationKeys[pr.KeyID] != pr.ProjectID {
			return nil, ErrRefused
		}
		if active, e := o.Facts.ApplicationKeyActive(ctx, pr.ProjectID, pr.KeyID); e != nil || !active {
			return nil, ErrRefused
		}
	default:
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// build: the runtime must be the qualified catalog row of the pinned runtime;
// the result is the owner-pinned offline build receipt (signed by a pinned
// build-policy key, pinned profile), relayed only if it matches that runtime.
func (o *Observer) buildAttest(ctx context.Context, raw []byte) (json.RawMessage, error) {
	m := o.Manifest
	var r bp.Runtime
	if m.Role != "policy" || len(m.BuildReceipt) == 0 || len(m.BuildKeys) == 0 || !strict(raw, &r) || r.Key != m.Runtime {
		return nil, ErrRefused
	}
	if ok, e := o.Facts.RuntimeQualified(ctx, r.Key); e != nil || !ok {
		return nil, ErrRefused
	}
	var signed bp.Signed
	if json.Unmarshal(m.BuildReceipt, &signed) != nil {
		return nil, ErrRefused
	}
	stored, e := json.Marshal(bp.StoredPolicy{KeyID: signed.KeyID, Payload: []byte(signed.Payload), Signature: signed.Signature})
	if e != nil {
		return nil, ErrRefused
	}
	rec, e := bp.ParseRecordedBuildProfile(stored, m.BuildKeys)
	if e != nil {
		return nil, ErrRefused
	}
	profile, e := buildpolicy.ProfileSHA256(rec.Policy.Offline)
	q := rec.Policy.Runtime
	now := o.Now()
	if e != nil || !pinnedArtifactKey(m.BuildProfiles, profile) || !q.IssuedAt.Before(now) || !q.ExpiresAt.After(now) ||
		q.RuntimeID != r.ID || q.RuntimeKey != r.Key || q.ImageDigest != r.ImageDigest || q.AdapterDigest != r.AdapterDigest ||
		q.Language != r.Language || q.Family != r.Family || q.OS != r.OS || q.Arch != r.Arch {
		return nil, ErrRefused
	}
	return mustJSON(signed), nil
}
