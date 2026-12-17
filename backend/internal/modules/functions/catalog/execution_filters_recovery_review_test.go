package catalog

import (
	"testing"
	"time"
)

func TestM33HistoryRecoveryCeilAcrossCalendarAndEpoch(t *testing.T) {
	for _, tc := range []struct{ raw, exact, ceil string }{
		{"1969-12-31T23:59:59.999999001Z", "1969-12-31T23:59:59.999999001Z", "1970-01-01T00:00:00Z"},
		{"2024-02-29T23:59:59.999999999-00:01", "2024-03-01T00:00:59.999999999Z", "2024-03-01T00:01:00Z"},
		{"1600-03-01T00:00:00.000000001+00:01", "1600-02-29T23:59:00.000000001Z", "1600-02-29T23:59:00.000001Z"},
		{"9999-12-31T23:59:59.999999000-00:00", "9999-12-31T23:59:59.999999Z", "9999-12-31T23:59:59.999999Z"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			exact, rounded, e := historyTime(tc.raw)
			if e != nil || exact.Format(time.RFC3339Nano) != tc.exact || rounded.Format(time.RFC3339Nano) != tc.ceil {
				t.Fatal("wrong exact/grid normalization", exact, rounded, e)
			}
		})
	}
}
func TestM33HistoryRecoveryEquivalentCanonicalFilters(t *testing.T) {
	a, e := normalizeExecutionFilters(Executions, Options{DeploymentID: "ABCDEF00-0000-4000-8000-000000000001", From: "2026-01-01T01:00:00.000000001+01:00", To: "2026-01-01T00:00:00.000000999Z"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := normalizeExecutionFilters(Executions, Options{DeploymentID: "abcdef00-0000-4000-8000-000000000001", From: "2026-01-01T00:00:00.000000001Z", To: "2025-12-31T23:00:00.000000999-01:00"})
	if e != nil || a != b || !a.sqlFrom.Equal(a.sqlTo) {
		t.Fatal("equivalent filters or valid empty grid changed", e)
	}
}
