package guestbuild

import (
	"context"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"testing"
)

// The executor is a trusted fake. No dependency tool, import, compiler, handler,
// agent or guest CLI is run; this verifies policy/layout plumbing only.
func TestExplicitOfflineV2UsesV3BudgetAcrossFakeDrivers(t *testing.T) {
	for _, language := range []string{"javascript", "typescript", "go", "python", "dart"} {
		t.Run(language, func(t *testing.T) {
			in := fixture(t, language)
			legacy, _ := ProfileSHA256(in.Policy)
			in.Policy.Schema = buildpolicy.PolicySchemaV2
			in.Policy.BudgetSchema = buildpolicy.BudgetV3
			in.Policy.BuildRootSHA256 = digest([]byte("SIMULATED distinct build image"))
			profile, e := ProfileSHA256(in.Policy)
			if e != nil || profile == legacy {
				t.Fatal("legacy profile reused", e)
			}
			in.Request.BuildProfileSHA256 = profile
			in.Request.BudgetSchema = buildpolicy.BudgetV3
			out, e := build(context.Background(), in)
			if e != nil || out.State != "quarantined" {
				t.Fatal(out, e)
			}
		})
	}
}
