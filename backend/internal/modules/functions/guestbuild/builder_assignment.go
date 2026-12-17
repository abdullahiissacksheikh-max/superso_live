package guestbuild

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"io"
	"time"

	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbridge"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func readBuilderAssignment(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, e := io.ReadFull(r, header[:]); e != nil {
		return nil, ErrPolicy
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 || n > guestbridge.MaxBuilderAssignmentBytes {
		return nil, ErrPolicy
	}
	raw := make([]byte, n)
	if _, e := io.ReadFull(r, raw); e != nil {
		return nil, ErrPolicy
	}
	var tail [1]byte
	if n, e := r.Read(tail[:]); n != 0 || e != io.EOF {
		return nil, ErrPolicy
	}
	return raw, nil
}

// verifyBuilderAssignment consumes authenticated physical evidence. Neither
// the target request image nor an image's self description proves its BUILD root.
func verifyBuilderAssignment(signed, raw []byte, r fnruntime.BuildRequest, p Policy, boot guestbridge.BootProfile, now time.Time) error {
	b, e := guestbridge.VerifyBuilderAssignment(signed, raw, boot, now)
	if e != nil {
		return ErrPolicy
	}
	return comparePolicy(b, r, p, now)
}
func comparePolicy(b guestbridge.Binding, r fnruntime.BuildRequest, p Policy, now time.Time) error {
	profile, pe := ProfileSHA256(p)
	if pe != nil || validatePolicy(p) != nil || p.Schema != buildpolicy.PolicySchemaV2 || p.BudgetSchema != buildpolicy.BudgetV3 || p.BuildRootSHA256 != b.ImageSHA256 || p.BuilderSHA256 != b.BuilderSHA256 || p.RuntimeID != b.RuntimeKey || p.TargetAdapterSHA256 != b.AdapterSHA256 || p.TargetRuntimeImageSHA256 != r.ImageSHA256 || p.TargetAdapterSHA256 != r.AdapterSHA256 || p.RuntimeID != r.RuntimeID || p.Language != r.Language || p.BudgetSchema != r.BudgetSchema || profile != r.BuildProfileSHA256 || now.Before(p.NotBefore) || !p.ExpiresAt.After(r.DeadlineAt) {
		return ErrPolicy
	}
	return nil
}

// The immutable build root contains the boot authority and builder but cannot
// include a signature over its own final digest. Resolve the separately signed
// policy from the original bounded fd5 assignment, never from source bytes.
func detachedPolicy(signed, raw []byte, r fnruntime.BuildRequest, boot guestbridge.BootProfile, key ed25519.PublicKey, now time.Time) (Policy, error) {
	b, e := guestbridge.VerifyBuilderAssignment(signed, raw, boot, now)
	if e != nil {
		return Policy{}, ErrPolicy
	}
	for _, k := range boot.AssignmentKeys {
		if bytes.Equal(key, k) {
			return Policy{}, ErrPolicy
		}
	}
	var outer guestbridge.SignedAssignment
	var body guestbridge.BuilderEnvelope
	var envelope SignedPolicy
	if json.Unmarshal(signed, &outer) != nil || json.Unmarshal(outer.Payload, &body) != nil || decodeEnvelope(body.Policy, &envelope) != nil {
		return Policy{}, ErrPolicy
	}
	p, e := verifyPolicy(envelope, key, now)
	if e != nil || p.ExpiresAt.After(boot.ExpiresAt) || comparePolicy(b, r, p, now) != nil {
		return Policy{}, ErrPolicy
	}
	return p, nil
}
