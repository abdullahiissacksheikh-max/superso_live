package main

import (
	"strings"
	"testing"
)

func TestWorkerPolicyDefaultsPreserveAll(t *testing.T) {
	for _, stage := range []string{"development", "staging", "test", "production", "", "unknown", "Production"} {
		for _, raw := range []string{"", "all", " all ", " \t"} {
			p, err := workerPolicy(stage, raw)
			if err != nil {
				t.Fatalf("all-enabled default rejected for %q", stage)
			}
			for _, name := range backgroundWorkerNames {
				if !p.Enabled(name) {
					t.Fatal("default omitted worker")
				}
			}
			if p.Enabled("unknown") {
				t.Fatal("unknown worker enabled")
			}
		}
	}
}
func TestWorkerPolicyIndependentSelection(t *testing.T) {
	for _, stage := range []string{"development", "staging", "test"} {
		for _, name := range backgroundWorkerNames {
			p, err := workerPolicy(stage, name)
			if err != nil {
				t.Fatal(err)
			}
			for _, other := range backgroundWorkerNames {
				if p.Enabled(other) != (other == name) {
					t.Fatal("selection was not independent")
				}
			}
		}
		p, err := workerPolicy(stage, " management , infrastructure ")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range backgroundWorkerNames {
			if p.Enabled(name) != (name == "management" || name == "infrastructure") {
				t.Fatal("compound selection was not exact")
			}
		}
		p, err = workerPolicy(stage, "none")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range backgroundWorkerNames {
			if p.Enabled(name) {
				t.Fatal("none enabled worker")
			}
		}
	}
}
func TestWorkerPolicyRejectsUnsafeSelection(t *testing.T) {
	for _, stage := range []string{"production", "", "unknown", "Development", "STAGING", "staging ", "test-only"} {
		for _, raw := range []string{"none", "management", "management,infrastructure", "notification_queue,notification_schedule,media_sweeper,management,infrastructure"} {
			p, err := workerPolicy(stage, raw)
			if err == nil {
				t.Fatalf("selection accepted for %q", stage)
			}
			for _, name := range backgroundWorkerNames {
				if p.Enabled(name) {
					t.Fatal("rejected selection returned enabled worker")
				}
			}
		}
	}
	for _, raw := range []string{"ALL", "NONE", "typo", "management,management", "management, management", "management,", ",management", "all,management", "none,management", "all,all", "none,none", "management,,infrastructure", "media-sweeper"} {
		for _, stage := range []string{"development", "staging", "test", "production"} {
			p, err := workerPolicy(stage, raw)
			if err == nil {
				t.Fatal("invalid selection accepted")
			}
			if strings.Contains(err.Error(), raw) {
				t.Fatal("error disclosed raw configuration")
			}
			for _, name := range backgroundWorkerNames {
				if p.Enabled(name) {
					t.Fatal("invalid selection returned partial policy")
				}
			}
		}
	}
}
