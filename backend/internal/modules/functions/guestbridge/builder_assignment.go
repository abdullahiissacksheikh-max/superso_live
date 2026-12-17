package guestbridge

import (
	"bytes"
	"time"
)

// MaxBuilderAssignmentBytes bounds the original signed envelope sent only to
// the image-owned builder. This is not guest supplied image qualification.
const MaxBuilderAssignmentBytes = 64 << 10

// VerifyBuilderAssignment verifies the ORIGINAL physical assignment against
// operator-anchored boot keys and the exact request bytes on the separate fd3.
// The caller must compare Binding.ImageSHA256 with its signed BUILD policy.
func VerifyBuilderAssignment(raw, request []byte, boot BootProfile, now time.Time) (Binding, error) {
	var signed SignedAssignment
	if len(raw) == 0 || len(raw) > MaxBuilderAssignmentBytes || exact(raw, &signed, "key_id", "payload", "signature") != nil {
		return Binding{}, ErrProtocol
	}
	a, e := verifyAssignment(signed, boot.assignmentKeys(), now)
	if e != nil || !bytes.Equal(a.Request, request) {
		return Binding{}, ErrProtocol
	}
	b := a.Binding
	if boot.Kind != "build" || b.Kind != "build" || boot.RuntimeKey != b.RuntimeKey || boot.BuilderSHA256 != b.BuilderSHA256 || boot.AdapterSHA256 != b.AdapterSHA256 || now.Before(boot.NotBefore) || !now.Before(boot.ExpiresAt) || b.Deadline.After(boot.ExpiresAt) {
		return Binding{}, ErrUnavailable
	}
	return b, nil
}
