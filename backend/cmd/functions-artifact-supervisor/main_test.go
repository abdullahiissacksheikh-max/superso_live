package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func users() map[string]string {
	return map[string]string{"workload": "a-workload", "scan": "a-scan", "verify": "a-verify", "manifest": "a-manifest", "observe": "a-observe"}
}

func TestConfigStage(t *testing.T) {
	legacy := config{Spool: "/run/superso-artifact-review/private", Proofs: "/run/superso-artifact-review/receipts", Users: map[string]string{"workload": "x"}, ChainBudgetSeconds: 20}
	raw, e := json.Marshal(legacy)
	if e != nil || bytes.Contains(raw, []byte("Stage")) {
		t.Fatal("absent Stage must not be emitted")
	}
	var back config
	if !exact(raw, &back) || !back.scoped() {
		t.Fatal("an existing staging supervisor.json must stay exact and accepted unchanged")
	}
	// A production supervisor.json mis-pinned without Stage exits (78).
	misPinned := config{Spool: "/run/superso-artifact-review-production/private", Proofs: "/run/superso-artifact-review-production/receipts", Users: users()}
	if misPinned.scoped() {
		t.Fatal("production paths without Stage accepted")
	}
	prod := config{Stage: "production", Spool: "/run/superso-artifact-review-production/private", Proofs: "/run/superso-artifact-review-production/receipts", Users: users()}
	raw, _ = json.Marshal(prod)
	if !exact(raw, &back) || !back.scoped() || back.Stage != "production" {
		t.Fatal("production supervisor refused")
	}
	for name, change := range map[string]func(*config){
		"staging root for production": func(c *config) {
			c.Spool, c.Proofs = "/run/superso-artifact-review/private", "/run/superso-artifact-review/receipts"
		},
		"other stage root": func(c *config) {
			c.Spool, c.Proofs = "/run/superso-artifact-review-staging/private", "/run/superso-artifact-review-staging/receipts"
		},
		"spool outside root":  func(c *config) { c.Spool = "/srv/spool" },
		"proofs not receipts": func(c *config) { c.Proofs = "/run/superso-artifact-review-production/proofs" },
		"unknown stage":       func(c *config) { c.Stage = "prod" },
		"shared role user":    func(c *config) { c.Users["scan"] = c.Users["verify"] },
		"missing role user":   func(c *config) { delete(c.Users, "observe") },
	} {
		q := prod
		q.Users = users()
		change(&q)
		if q.scoped() {
			t.Fatalf("%s accepted", name)
		}
	}
	st := config{Stage: "staging", Spool: "/run/superso-artifact-review/private", Proofs: "/run/superso-artifact-review/receipts", Users: users()}
	if !st.scoped() {
		t.Fatal("explicit staging on the unscoped root")
	}
	st.Spool, st.Proofs = "/run/superso-artifact-review-staging/private", "/run/superso-artifact-review-staging/receipts"
	if !st.scoped() {
		t.Fatal("explicit staging on the scoped root")
	}
}
