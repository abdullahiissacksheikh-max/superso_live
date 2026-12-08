package tokenkeys

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestDerivedKeysAreDistinctAndStable(t *testing.T) {
	const s = "unit-secret-0123456789abcdef0123456789"
	keys := map[string][]byte{
		"dashboard":     DashboardAccessKey(s),
		"project a":     ProjectAccessKey(s, "a"),
		"project b":     ProjectAccessKey(s, "b"),
		"media":         MediaParticipantKey(s),
		"other secret":  DashboardAccessKey(s + "x"),
		"raw secret":    []byte(s),
		"legacy proj a": []byte(s + "|a"),
	}
	seen := map[string]string{}
	for name, k := range keys {
		if prev, dup := seen[string(k)]; dup {
			t.Fatalf("%s and %s share a key", name, prev)
		}
		seen[string(k)] = name
	}
	if !bytes.Equal(DashboardAccessKey(s), DashboardAccessKey(s)) || len(DashboardAccessKey(s)) != 32 {
		t.Fatal("derivation must be deterministic and 32 bytes")
	}
}

func TestAcceptLegacy(t *testing.T) {
	prev := SetLegacyPolicy(LegacyPolicy{})
	t.Cleanup(func() { SetLegacyPolicy(prev); SetClock(nil) })
	cutoff := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	until := cutoff.Add(30 * 24 * time.Hour)

	SetLegacyPolicy(LegacyPolicy{Cutoff: cutoff})
	if err := AcceptLegacy(cutoff.Add(-time.Second)); err != nil {
		t.Fatalf("before cutoff, no deadline: %v", err)
	}
	for name, iat := range map[string]time.Time{"at cutoff": cutoff, "after cutoff": cutoff.Add(time.Second), "missing iat": {}} {
		var lr ErrLegacyRejected
		if err := AcceptLegacy(iat); !errors.As(err, &lr) {
			t.Fatalf("%s: want rejection, got %v", name, err)
		}
	}

	SetLegacyPolicy(LegacyPolicy{Cutoff: cutoff, Until: until})
	SetClock(func() time.Time { return until.Add(-time.Second) })
	if err := AcceptLegacy(cutoff.Add(-time.Hour)); err != nil {
		t.Fatalf("before deadline: %v", err)
	}
	SetClock(func() time.Time { return until })
	if err := AcceptLegacy(cutoff.Add(-time.Hour)); err == nil {
		t.Fatal("at deadline: legacy token accepted")
	}

	// Zero cutoff means process start.
	SetLegacyPolicy(LegacyPolicy{})
	if got := CurrentLegacyPolicy().Cutoff; !got.Equal(processStart) {
		t.Fatalf("default cutoff %v, want process start %v", got, processStart)
	}
}
