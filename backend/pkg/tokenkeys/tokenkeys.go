// Package tokenkeys separates the security contexts of every token the
// platform signs (ARCH-14, token defence in depth).
//
// Each token purpose gets its own HMAC key derived from the platform secret
// with HKDF-SHA256 (RFC 5869), and every new token carries explicit `aud` and
// `typ` claims that validators require. A token signed for one purpose
// therefore cannot validate for another, even if its claims were forged.
//
// Tokens issued before this change ("legacy" tokens: no aud/typ, signed with
// the pre-ARCH-14 key) stay valid during a bounded transition governed by
// LegacyPolicy, so a release never silently drops active sessions.
package tokenkeys

import (
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
	"sync/atomic"
	"time"
)

// hkdfSalt versions the whole derivation scheme. Changing it rotates every
// derived key at once.
const hkdfSalt = "superso/token-keys/v1"

// Token types (`typ` claim).
const (
	TypeAccess           = "access"
	TypeMediaParticipant = "media-participant"
)

// Audiences (`aud` claim) and HKDF purposes.
const (
	AudienceDashboard = "superso:dashboard"

	purposeDashboardAccess = "dashboard/access"
	purposeProjectAccess   = "project-access/"
	purposeMediaToken      = "media-participant/"
)

// ProjectAudience is the audience of an end-user token for one project.
func ProjectAudience(projectID string) string { return "superso:project:" + projectID }

// MediaAudience is the audience of a Media participant token for one project.
func MediaAudience(projectID string) string { return "superso:project:" + projectID + ":media" }

// Derive returns a 32-byte key for purpose, derived from secret.
func Derive(secret, purpose string) []byte {
	k, err := hkdf.Key(sha256.New, []byte(secret), []byte(hkdfSalt), "superso:"+purpose, 32)
	if err != nil {
		// Only possible for an output length above 255*HashLen.
		panic(fmt.Sprintf("tokenkeys: hkdf: %v", err))
	}
	return k
}

// DashboardAccessKey signs developer / platform-admin dashboard tokens.
func DashboardAccessKey(secret string) []byte { return Derive(secret, purposeDashboardAccess) }

// ProjectAccessKey signs end-user access tokens of one project.
func ProjectAccessKey(secret, projectID string) []byte {
	return Derive(secret, purposeProjectAccess+projectID)
}

// MediaParticipantKey signs Media participant tokens (bound to a project by
// their aud claim and their prj field).
func MediaParticipantKey(secret string) []byte { return Derive(secret, purposeMediaToken+"v2") }

// LegacyPolicy bounds the acceptance of pre-ARCH-14 tokens.
//
//   - Cutoff: a legacy token is accepted only if its iat is strictly before
//     Cutoff. New code never issues legacy tokens, so this only rejects
//     legacy-form tokens minted after the release (for example by another
//     system sharing the secret). Env TOKEN_LEGACY_CUTOFF (RFC 3339); default:
//     the instant this process started.
//   - Until: if non-zero, no legacy token is accepted at or after Until; users
//     still holding one must sign in again (or refresh, for end users).
//     Env TOKEN_LEGACY_UNTIL (RFC 3339); default empty: legacy tokens live
//     until their natural expiry / session end.
type LegacyPolicy struct {
	Cutoff time.Time
	Until  time.Time
}

var (
	processStart = time.Now().UTC()
	policy       atomic.Pointer[LegacyPolicy]
	clock        atomic.Pointer[func() time.Time]
)

// SetLegacyPolicy installs the process-wide legacy policy. A zero Cutoff
// means "process start". It returns the previous policy (for tests).
func SetLegacyPolicy(p LegacyPolicy) LegacyPolicy {
	prev := CurrentLegacyPolicy()
	if p.Cutoff.IsZero() {
		p.Cutoff = processStart
	}
	policy.Store(&p)
	return prev
}

// CurrentLegacyPolicy returns the effective policy.
func CurrentLegacyPolicy() LegacyPolicy {
	if p := policy.Load(); p != nil {
		return *p
	}
	return LegacyPolicy{Cutoff: processStart}
}

// SetClock overrides the clock used by AcceptLegacy (tests only). nil restores time.Now.
func SetClock(now func() time.Time) {
	if now == nil {
		clock.Store(nil)
		return
	}
	clock.Store(&now)
}

func now() time.Time {
	if f := clock.Load(); f != nil {
		return (*f)()
	}
	return time.Now()
}

// ErrLegacyRejected explains why a legacy token was refused.
type ErrLegacyRejected struct{ Reason string }

func (e ErrLegacyRejected) Error() string { return "legacy token rejected: " + e.Reason }

// AcceptLegacy reports whether a legacy token issued at iat may still be
// accepted. A missing iat is never accepted.
func AcceptLegacy(iat time.Time) error {
	p := CurrentLegacyPolicy()
	if iat.IsZero() {
		return ErrLegacyRejected{Reason: "missing iat"}
	}
	if !iat.Before(p.Cutoff) {
		return ErrLegacyRejected{Reason: "issued after legacy cutoff"}
	}
	if !p.Until.IsZero() && !now().Before(p.Until) {
		return ErrLegacyRejected{Reason: "legacy acceptance deadline passed"}
	}
	return nil
}
