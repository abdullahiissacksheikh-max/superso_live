package guestbridge

import (
	"crypto/ed25519"
	"strings"
	"time"
)

// Readiness and execution must measure the same immutable application image.
// Only the supervisor kernel argument selects a profile. Never fall back to a
// different role or accept a role from tenant input or the assignment.
func poolProfile(cmdline []byte, key ed25519.PublicKey, now time.Time, read func(string, int64) ([]byte, error)) (BootProfile, error) {
	var zero BootProfile
	if len(cmdline) > 4096 {
		return zero, ErrUnavailable
	}
	var path, role string
	for _, arg := range strings.Fields(string(cmdline)) {
		k, v, ok := strings.Cut(arg, "=")
		if k != "superso.pool" {
			continue
		}
		if !ok || role != "" {
			return zero, ErrUnavailable
		}
		switch v {
		case "build", "execution":
			path = "/superso/boot-profile.json"
		case "readiness":
			path = "/superso/boot-profile.readiness.json"
		default:
			return zero, ErrUnavailable
		}
		role = v
	}
	if role == "" {
		return zero, ErrUnavailable
	}
	raw, e := read(path, 24<<10)
	var signed SignedBootProfile
	if e != nil || exact(raw, &signed, "payload", "signature") != nil {
		return zero, ErrUnavailable
	}
	p, e := VerifyBootProfile(signed, key, now)
	if e != nil || p.Kind != role {
		return zero, ErrUnavailable
	}
	return p, nil
}
