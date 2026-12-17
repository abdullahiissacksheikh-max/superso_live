package workerconfig

import (
	"reflect"
	"testing"
	"time"
)

func syntheticLocalReadiness(now time.Time) []localReadinessObservation {
	out := make([]localReadinessObservation, 0, len(requiredLocalReadiness))
	for _, r := range requiredLocalReadiness {
		out = append(out, localReadinessObservation{check: r.check, source: r.source, observedAt: now, passed: true})
	}
	return out
}

func TestLocalReadinessFreshProtectedObservations(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	observations := syntheticLocalReadiness(now)
	before := append([]localReadinessObservation(nil), observations...)
	got := assessLocalReadiness(now, time.Second, observations)
	if !got.checksSatisfied || len(got.issues) != 0 || !reflect.DeepEqual(before, observations) {
		t.Fatal(got)
	}
}

func TestLocalReadinessEveryRequiredCheckFailsClosed(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for i, r := range requiredLocalReadiness {
		for _, kind := range []string{"missing", "wrong_source", "zero_source", "stale", "future", "failed", "zero_time"} {
			t.Run(string(rune('A'+i))+"/"+kind, func(t *testing.T) {
				observations := syntheticLocalReadiness(now)
				want := readinessMissing
				switch kind {
				case "missing":
					observations = append(observations[:i], observations[i+1:]...)
				case "wrong_source":
					observations[i].source = localReadinessSource(255)
					want = readinessWrongSource
				case "zero_source":
					observations[i].source = 0
					want = readinessWrongSource
				case "stale":
					observations[i].observedAt = now.Add(-time.Second - time.Nanosecond)
					want = readinessStale
				case "future":
					observations[i].observedAt = now.Add(time.Nanosecond)
					want = readinessFuture
				case "failed":
					observations[i].passed = false
					want = readinessFailed
				case "zero_time":
					observations[i].observedAt = time.Time{}
					want = readinessInvalidInput
				}
				got := assessLocalReadiness(now, time.Second, observations)
				if got.checksSatisfied || !reflect.DeepEqual(got.issues, []localReadinessIssue{{r.check, want}}) {
					t.Fatal(got)
				}
			})
		}
	}
}

func TestLocalReadinessInputBoundsAndDuplicateDenial(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for _, kind := range []string{"zero_clock", "zero_age", "negative_age", "duplicate", "unknown", "oversize"} {
		t.Run(kind, func(t *testing.T) {
			clock, age := now, time.Second
			observations := syntheticLocalReadiness(now)
			switch kind {
			case "zero_clock":
				clock = time.Time{}
			case "zero_age":
				age = 0
			case "negative_age":
				age = -time.Second
			case "duplicate":
				observations[1] = observations[0]
			case "unknown":
				observations[0].check = 255
			case "oversize":
				observations = append(observations, observations[0])
			}
			got := assessLocalReadiness(clock, age, observations)
			if got.checksSatisfied || !reflect.DeepEqual(got.issues, []localReadinessIssue{{diagnostic: readinessInvalidInput}}) {
				t.Fatal(got)
			}
		})
	}
	got := assessLocalReadiness(now, time.Second, nil)
	if got.checksSatisfied || len(got.issues) != len(requiredLocalReadiness) {
		t.Fatal(got)
	}
}

func TestLocalReadinessFreshnessAndSkewExactBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for _, skew := range []time.Duration{-5 * time.Second, 5 * time.Second, -5*time.Second - time.Nanosecond, 5*time.Second + time.Nanosecond} {
		observations := syntheticLocalReadiness(now.Add(-time.Second))
		observations[int(readinessClock)-1].clockSkew = skew
		got := assessLocalReadiness(now, time.Second, observations)
		allowed := skew >= -5*time.Second && skew <= 5*time.Second
		if got.checksSatisfied != allowed {
			t.Fatal(skew, got)
		}
		if !allowed && !reflect.DeepEqual(got.issues, []localReadinessIssue{{readinessClock, readinessClockSkew}}) {
			t.Fatal(got)
		}
	}
}

func TestLocalReadinessDiagnosticsOrderedAndDetached(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	observations := syntheticLocalReadiness(now)
	for i := range observations {
		observations[i].passed = false
	}
	for i, j := 0, len(observations)-1; i < j; i, j = i+1, j-1 {
		observations[i], observations[j] = observations[j], observations[i]
	}
	got := assessLocalReadiness(now, time.Second, observations)
	if got.checksSatisfied || len(got.issues) != len(requiredLocalReadiness) {
		t.Fatal(got)
	}
	for i, issue := range got.issues {
		if issue.check != requiredLocalReadiness[i].check || issue.diagnostic != readinessFailed {
			t.Fatal(got)
		}
	}
	observations[0].passed = true
	if got.issues[0].diagnostic != readinessFailed {
		t.Fatal("input alias")
	}
}
