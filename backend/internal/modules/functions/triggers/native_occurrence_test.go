package triggers

import (
	"context"
	"testing"
	"time"
)

// Fixed trusted DB-clock values only; this pure boundary test runs no scheduler.
func TestNativePinnedOccurrenceSurvivesMinuteBoundaryWithinMisfireWindow(t *testing.T) {
	due := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	s := Schedule{Cron: "* * * * *", Timezone: "UTC", Overlap: "queue", Misfire: "coalesce_latest", Revision: 1, NextDueAt: due}
	for _, elapsed := range []time.Duration{0, 90 * time.Second, 5 * time.Minute} {
		if err := validateNativeOccurrence(context.Background(), s, due, due.Add(elapsed)); err != nil {
			t.Fatal("legitimate pinned occurrence invalidated", elapsed, err)
		}
	}
	for _, elapsed := range []time.Duration{-time.Nanosecond, 5*time.Minute + time.Nanosecond} {
		if err := validateNativeOccurrence(context.Background(), s, due, due.Add(elapsed)); err == nil {
			t.Fatal("future/expired occurrence accepted", elapsed)
		}
	}
	s.Cron = "1 * * * *"
	if err := validateNativeOccurrence(context.Background(), s, due, due.Add(time.Second)); err == nil {
		t.Fatal("non-cron occurrence accepted")
	}
}
