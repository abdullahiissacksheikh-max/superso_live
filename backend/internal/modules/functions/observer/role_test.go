package observer

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// configTables are the configuration/secret tables gated by OD-14.
var configTables = map[string]bool{
	"functions_configurations": true, "functions_secret_refs": true, "functions_secrets": true,
	"functions_secret_versions": true, "functions_grants": true,
}

// wantConfigGrants is EXACTLY what the policy hidden-fact queries
// (cmd/functions-observer/hidden.go PendingActivations, deploymentFor) and
// readiness-admit (deployments.ObservedConfiguration) read: identifiers,
// versions, states, hashes and configuration. Any change here is intentional.
var wantConfigGrants = []string{
	"GRANT SELECT(configuration_id,project_id,environment,secret_id,version_id,name) ON public.functions_secret_refs TO r_obs",
	"GRANT SELECT(id,project_id,environment,function_id,content_hash,limits,environment_variables,invocation_policy,retry_policy) ON public.functions_configurations TO r_obs",
	"GRANT SELECT(id,revoked,deleted_at) ON public.functions_secrets TO r_obs",
	"GRANT SELECT(id,revoked,purged_at) ON public.functions_secret_versions TO r_obs",
	"GRANT SELECT(project_id,environment,configuration_id,service,actions,resources,mode,limits) ON public.functions_grants TO r_obs",
}

// secretMaterial are columns holding secret values or key material.
var secretMaterial = []string{"ciphertext", "wrapped_key", "nonce", "key_id", "value", "secret_value", "plaintext",
	"key_hash", "encrypted_secret", "password_hash", "lease_token_hash", "claim_reply_sealed", "claim_reply_key_id"}

func configGrants(t *testing.T, stage, role string) []string {
	t.Helper()
	setup, _, e := RoleScript("r_obs", "superso_db", stage, role)
	if e != nil {
		t.Fatal(e)
	}
	var out []string
	for _, s := range setup {
		if !strings.HasPrefix(s, "GRANT SELECT(") {
			continue
		}
		table := s[strings.Index(s, " ON public.")+len(" ON public."):]
		table = table[:strings.Index(table, " ")]
		if configTables[table] {
			out = append(out, s)
		}
	}
	return out
}

func sorted(v []string) []string {
	c := append([]string(nil), v...)
	sort.Strings(c)
	return c
}

func TestPolicyConfigurationGrantsOD14(t *testing.T) {
	want := sorted(wantConfigGrants)
	for _, stage := range []string{"development", "staging", "production"} {
		if got := sorted(configGrants(t, stage, "policy")); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s policy configuration grants:\n got %q\nwant %q", stage, got, want)
		}
		if got := configGrants(t, stage, "physical"); len(got) != 0 {
			t.Fatalf("%s physical role gained configuration grants: %q", stage, got)
		}
	}
	// Production policy equals staging policy exactly; physical is identical
	// across stages (the physical role gains nothing).
	if !reflect.DeepEqual(AllowedColumns("production", "policy"), AllowedColumns("staging", "policy")) {
		t.Fatal("production policy columns differ from staging")
	}
	for _, stage := range []string{"development", "staging"} {
		if !reflect.DeepEqual(AllowedColumns("production", "physical"), AllowedColumns(stage, "physical")) {
			t.Fatal("physical columns differ between production and", stage)
		}
	}
	if len(AllowedColumns("production", "other")) != 0 || len(AllowedColumns("unknown", "physical")["functions_configurations"]) != 0 {
		t.Fatal("unknown role/stage gained columns")
	}
	// No secret material for any stage or role.
	for _, stage := range []string{"development", "staging", "production"} {
		for _, role := range []string{"policy", "physical"} {
			for table, cols := range AllowedColumns(stage, role) {
				for _, c := range cols {
					for _, bad := range secretMaterial {
						if c == bad {
							t.Fatalf("%s/%s grants secret material %s.%s", stage, role, table, c)
						}
					}
				}
			}
		}
	}
}
