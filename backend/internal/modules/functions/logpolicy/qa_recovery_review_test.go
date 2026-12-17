package logpolicy

import (
	"bytes"
	"context"
	"testing"
)

// Independently authored invariant: accepted adjacent frames cannot reconstruct
// any literal, including self-overlap and multi-byte literals.
func TestRecoveryAdjacentAcceptedFramesNeverReconstructLiteral(t *testing.T) {
	for _, secret := range []string{"abab", "aaa", "🙂秘密", "token"} {
		m, err := newMatcher([][]byte{[]byte(secret)})
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i < len(secret); i++ {
			left, right := []byte("safe "+secret[:i]), []byte(secret[i:]+" end")
			if m.Validate(left) == nil && m.Validate(right) == nil && bytes.Contains(append(left, right...), []byte(secret)) {
				t.Fatal("accepted reconstructable literal", i)
			}
		}
		m.Destroy()
	}
}

func TestRecoveryTypedNilAndRevokedWorkerPolicyDenied(t *testing.T) {
	for _, mode := range []string{"typed-nil-keys", "worker-revoked", "expired-lease"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			scope := scopeFor(t, f, "build")
			s := &Store{DB: f.db.DB, Keys: &fixtureKeys{key: bytes.Repeat([]byte{1}, 32)}, Authority: qualified{}}
			switch mode {
			case "typed-nil-keys":
				var keys *fixtureKeys
				s.Keys = keys
			case "worker-revoked":
				if _, e := f.db.Exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID); e != nil {
					t.Fatal(e)
				}
			case "expired-lease":
				if _, e := f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, scope.Lease.LeaseID); e != nil {
					t.Fatal(e)
				}
			}
			p, e := s.Current(context.Background(), scope)
			if e == nil {
				p.Destroy()
				t.Fatal("unavailable policy accepted")
			}
		})
	}
}
