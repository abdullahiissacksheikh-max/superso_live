package artifactchain

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStageRolesNeverShareUnitNames(t *testing.T) {
	legacy, e := StageRoles("")
	if e != nil {
		t.Fatal(e)
	}
	// Absent Stage keeps the previous unscoped names byte-for-byte.
	for i, r := range legacy {
		if r.Unit != Roles[i].Unit || r.Unit != "superso-artifact-"+r.Name+".service" {
			t.Fatalf("unscoped unit changed: %s", r.Unit)
		}
	}
	seen := map[string]string{}
	for _, stage := range []string{"", "staging", "development", "production"} {
		set, e := StageRoles(stage)
		if e != nil {
			t.Fatal(e)
		}
		for i, r := range set {
			if other, dup := seen[r.Unit]; dup {
				t.Fatalf("unit %s of %q shared with %s", r.Unit, stage, other)
			}
			seen[r.Unit] = stage
			if stage != "" && r.Unit != "superso-artifact-"+r.Name+"-"+stage+".service" {
				t.Fatalf("stage %s unit %s", stage, r.Unit)
			}
			if r.Name != Roles[i].Name || strings.Join(r.Inputs, ",") != strings.Join(Roles[i].Inputs, ",") ||
				strings.Join(r.Static, ",") != strings.Join(Roles[i].Static, ",") || r.Output != Roles[i].Output {
				t.Fatalf("%q role %d differs beyond its unit name: %+v", stage, i, r)
			}
		}
	}
	for _, bad := range []string{"prod", "Production", "staging-2", "../x", " "} {
		if _, e := StageRoles(bad); e == nil {
			t.Fatalf("stage %q accepted", bad)
		}
	}
	if _, ok := UnitName("intake", "production"); ok {
		t.Fatal("non-chain role accepted")
	}
	if EffectiveStage("") != "staging" || EffectiveStage("production") != "production" {
		t.Fatal("effective stage")
	}
}

func TestRunnerUnitsAreStageBound(t *testing.T) {
	users := map[string]string{"workload": "sfn-art-workload", "scan": "sfn-art-scan", "verify": "sfn-art-verify", "manifest": "sfn-art-manifest", "observe": "sfn-art-observe"}
	staging := SystemdRunner{Users: users, ReviewBin: "/b", ScanBin: "/b", ClamdDir: "/run/clamav"}
	prod := staging
	prod.Stage = "production"
	prodRoles, _ := StageRoles("production")
	for i := range Roles {
		a, e := prod.Args(prodRoles[i], nil, 10*time.Second)
		if e != nil || !strings.Contains(strings.Join(a, " "), "--unit="+prodRoles[i].Unit+" ") {
			t.Fatal("production role refused or wrong unit", e)
		}
		// Same sandbox properties apart from the unit name.
		b, _ := staging.Args(Roles[i], nil, 10*time.Second)
		if strings.Replace(strings.Join(a, " "), prodRoles[i].Unit, Roles[i].Unit, 1) != strings.Join(b, " ") {
			t.Fatal("production args differ beyond the unit name")
		}
		if _, e := prod.Args(Roles[i], nil, 10*time.Second); e == nil {
			t.Fatal("production runner launched a staging unit")
		}
		if _, e := staging.Args(prodRoles[i], nil, 10*time.Second); e == nil {
			t.Fatal("staging runner launched a production unit")
		}
		// Reset refuses another instance's units before running systemctl.
		if prod.Reset(context.Background(), Roles[i].Unit) == nil {
			t.Fatal("production runner would reset a staging unit")
		}
		if staging.Reset(context.Background(), prodRoles[i].Unit) == nil {
			t.Fatal("staging runner would reset a production unit")
		}
		if !prod.ownUnit(prodRoles[i].Unit) || !staging.ownUnit(Roles[i].Unit) {
			t.Fatal("own unit")
		}
	}
	bad := staging
	bad.Stage = "prod"
	if _, e := bad.Args(Roles[0], nil, 10*time.Second); e == nil || bad.ownUnit(Roles[0].Unit) {
		t.Fatal("invalid runner stage accepted")
	}
}

func TestDaemonResetsOnlyItsOwnStage(t *testing.T) {
	for _, stage := range []string{"", "staging", "production"} {
		de := newDaemonEnv(t)
		de.d.Config.Stage = stage
		de.r.fail = "verify"
		de.d.Pass(context.Background())
		if de.published() {
			t.Fatal("published after failure")
		}
		want, _ := StageRoles(stage)
		own := map[string]bool{}
		for _, r := range want {
			own[r.Unit] = true
		}
		check := func(what string, units []string, n int) {
			if len(units) != n {
				t.Fatalf("%s %q: %v", what, stage, units)
			}
			for _, u := range units {
				if !own[u] {
					t.Fatalf("%s %q: foreign unit %s", what, stage, u)
				}
			}
		}
		check("reset after failure", de.r.resets, len(want))
		check("run", de.r.calls, 3) // workload, scan, verify (fails)
		de.r.resets = nil
		if e := de.d.Startup(context.Background()); e != nil {
			t.Fatal(e)
		}
		check("startup", de.r.resets, len(want))
	}
	de := newDaemonEnv(t)
	de.d.Config.Stage = "prod"
	if de.d.Startup(context.Background()) == nil || len(de.r.resets) != 0 {
		t.Fatal("invalid stage startup")
	}
}

func TestCheckStage(t *testing.T) {
	u := func() map[string]string {
		return map[string]string{"workload": "p-w", "scan": "p-s", "verify": "p-v", "manifest": "p-m", "observe": "p-o"}
	}
	const pr = "/run/superso-artifact-review-production"
	// Absent Stage: only the legacy staging spool/proofs, nothing else (users
	// stay unchecked as before).
	if CheckStage("", "/run/superso-artifact-review/private", "/run/superso-artifact-review/receipts", nil) != nil {
		t.Fatal("legacy staging supervisor refused")
	}
	for _, c := range [][2]string{
		{pr + "/private", pr + "/receipts"},
		{"/run/superso-artifact-review-staging/private", "/run/superso-artifact-review-staging/receipts"},
		{"/run/superso-artifact-review/private", pr + "/receipts"},
		{"/any/spool", "/any/proofs"},
		{"/run/superso-artifact-review/private/", "/run/superso-artifact-review/receipts"},
	} {
		if CheckStage("", c[0], c[1], nil) == nil {
			t.Fatalf("absent Stage accepted non-legacy paths %v", c)
		}
	}
	if CheckStage("production", pr+"/private", pr+"/receipts", u()) != nil {
		t.Fatal("production refused")
	}
	for name, c := range map[string][3]string{
		"unscoped root for production": {"production", "/run/superso-artifact-review/private", "/run/superso-artifact-review/receipts"},
		"staging root for production":  {"production", "/run/superso-artifact-review-staging/private", "/run/superso-artifact-review-staging/receipts"},
		"production root for staging":  {"staging", pr + "/private", pr + "/receipts"},
		"mixed roots":                  {"production", "/run/superso-artifact-review/private", pr + "/receipts"},
		"wrong subdirectories":         {"production", pr + "/spool", pr + "/receipts"},
		"traversal":                    {"production", pr + "/../superso-artifact-review/private", pr + "/receipts"},
		"unknown stage":                {"prod", pr + "/private", pr + "/receipts"},
	} {
		if CheckStage(c[0], c[1], c[2], u()) == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	shared := u()
	shared["scan"] = shared["verify"]
	if CheckStage("production", pr+"/private", pr+"/receipts", shared) == nil {
		t.Fatal("shared role account accepted")
	}
}
