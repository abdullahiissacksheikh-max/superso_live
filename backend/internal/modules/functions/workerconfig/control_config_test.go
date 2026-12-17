package workerconfig

// AUTHORED NOT RUN. Pure byte/string decoder cases only; no template file,
// environment, credential, provider, socket, daemon or database is accessed.
import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func controlConfigFixture() []byte {
	return []byte(`{
 "schema":"superso.functions.worker-control-config/1",
 "status":"DISABLED_DATA_ONLY_PENDING_BOOTSTRAP",
 "deployment_stage":"development",
 "listen":{"numeric_private_or_loopback_ip":"127.0.0.1","port":8443},
 "tls":{"minimum_version":"TLS1.3","require_verified_client_certificate":true,"server_certificate_file":"server-cert.pem","server_private_key_file":"server-key.pem","worker_client_ca_file":"worker-client-ca.pem"},
 "database":{"url_credential_file":"stage-database-url","expected_target_record":"worker-control-development-database-target.json","least_privilege_role_policy_ref":"worker-control-development-role-policy.json","run_migrations_on_start":false},
 "lease_replay":{"dedicated_key_id":"replay-development-01","dedicated_key_credential_file":"worker-replay-key","replay_window_seconds_max":60,"reuse_dashboard_jwt_or_tenant_key":false},
 "registry":{"source":"functions_workers","identity":"verified_leaf_DER_SHA256","online_revocation_required":true},
 "qualifications":{"verifier_key_inventory_file":"qualification-public-keys.json","signed_receipt_index":"signed-receipt-index.json"},
 "backend_interfaces_required":["Cipher","Qualifications","Assignments","Successes","Teardown"],
 "pool_slots":{"build":0,"execution":0,"readiness":0},
 "missing_dependency_policy":"REFUSE_CLAIMS_AND_SUCCESS","public_proxy_exposure":false,
 "health_interface":"PENDING_REVIEWED_LOCAL_HEALTH_INTERFACE_NOT_A_CURRENT_HTTP_ROUTE"
 }`)
}
func mutateControlFixture(t *testing.T, path string, value any, remove bool) []byte {
	t.Helper()
	var top map[string]any
	if e := json.Unmarshal(controlConfigFixture(), &top); e != nil {
		t.Fatal(e)
	}
	keys := strings.Split(path, ".")
	object := top
	for _, key := range keys[:len(keys)-1] {
		object = object[key].(map[string]any)
	}
	last := keys[len(keys)-1]
	if remove {
		delete(object, last)
	} else {
		object[last] = value
	}
	raw, e := json.Marshal(top)
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func denyControlFixture(t *testing.T, raw []byte) {
	t.Helper()
	value, e := DecodeControlConfig(raw)
	if !errors.Is(e, ErrControlConfig) || value.Schema != "" || value.BackendInterfacesRequired != nil {
		t.Fatal("invalid input returned partial configuration", e)
	}
}
func TestControlConfigPureDisabledPositive(t *testing.T) {
	raw := controlConfigFixture()
	before := append([]byte(nil), raw...)
	value, e := DecodeControlConfig(raw)
	if e != nil || value.Status != ControlConfigDisabled || value.PoolSlots.Build != 0 || value.PublicProxyExposure || value.Database.RunMigrationsOnStart {
		t.Fatal(value, e)
	}
	if !bytes.Equal(raw, before) {
		t.Fatal("input mutated")
	}
	// Reordered keys are valid; exact-key matching does not depend on JSON order.
	var object map[string]any
	if e = json.Unmarshal(raw, &object); e != nil {
		t.Fatal(e)
	}
	ordered, e := json.Marshal(object)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = DecodeControlConfig(ordered); e != nil {
		t.Fatal("key order mattered", e)
	}
}
func TestControlConfigAllFieldsExplicitRequired(t *testing.T) {
	for object, keys := range controlShape {
		for _, key := range keys {
			path := key
			if object != "" {
				path = object + "." + key
			}
			t.Run(path, func(t *testing.T) {
				denyControlFixture(t, mutateControlFixture(t, path, nil, true))
				denyControlFixture(t, mutateControlFixture(t, path, nil, false))
			})
		}
	}
}
func TestControlConfigUnknownDuplicateAndAliases(t *testing.T) {
	denyControlFixture(t, mutateControlFixture(t, "unexpected", false, false))
	denyControlFixture(t, mutateControlFixture(t, "tls.server_key_value", "not-allowed", false))
	denyControlFixture(t, bytes.Replace(controlConfigFixture(), []byte(`"status":`), []byte(`"Status":`), 1))
	for _, raw := range [][]byte{
		bytes.Replace(controlConfigFixture(), []byte(`"port":8443`), []byte(`"port":8443,"port":9443`), 1),
		bytes.Replace(controlConfigFixture(), []byte(`"port":8443`), []byte(`"port":8443,"\u0070ort":9443`), 1),
		append(controlConfigFixture(), []byte(` {}`)...),
	} {
		denyControlFixture(t, raw)
	}
}
func TestControlConfigNumericPrivateListenOnly(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "10.0.0.2", "172.16.0.1", "192.168.10.1", "::1", "fd12::1"} {
		if _, e := DecodeControlConfig(mutateControlFixture(t, "listen.numeric_private_or_loopback_ip", address, false)); e != nil {
			t.Fatal("private numeric address denied", address, e)
		}
	}
	for _, address := range []string{"localhost", "https://10.0.0.1", "0.0.0.0", "::", "8.8.8.8", "169.254.1.1", "fe80::1", "fd00::1%en0", "::ffff:127.0.0.1", "FD12::1", "127.0.0.1:8443"} {
		denyControlFixture(t, mutateControlFixture(t, "listen.numeric_private_or_loopback_ip", address, false))
	}
	for _, port := range []any{0, 1023, 65536, -1, 8443.5, "8443"} {
		denyControlFixture(t, mutateControlFixture(t, "listen.port", port, false))
	}
	for _, port := range []int{1024, 65535} {
		if _, e := DecodeControlConfig(mutateControlFixture(t, "listen.port", port, false)); e != nil {
			t.Fatal(port, e)
		}
	}
}
func TestControlConfigNonproductionAndUnsafeFlagsDenied(t *testing.T) {
	for path, value := range map[string]any{
		"schema": "superso.functions.worker-control-plan/1", "status": "ENABLED", "deployment_stage": "production", "tls.minimum_version": "TLS1.2", "tls.require_verified_client_certificate": false,
		"database.run_migrations_on_start": true, "lease_replay.reuse_dashboard_jwt_or_tenant_key": true, "registry.online_revocation_required": false, "registry.identity": "unverified-header", "registry.source": "file", "public_proxy_exposure": true, "missing_dependency_policy": "ALLOW", "health_interface": "/health",
	} {
		t.Run(path, func(t *testing.T) { denyControlFixture(t, mutateControlFixture(t, path, value, false)) })
	}
	staging := bytes.ReplaceAll(controlConfigFixture(), []byte("development"), []byte("staging"))
	if _, e := DecodeControlConfig(staging); e != nil {
		t.Fatal("inert staging data denied", e)
	}
	denyControlFixture(t, mutateControlFixture(t, "database.least_privilege_role_policy_ref", "worker-control-production-role-policy.json", false))
}
func TestControlConfigBasenamesAndPlaceholdersOnly(t *testing.T) {
	for _, name := range []string{"/tmp/key", "../key", "dir/key", "key\\file", ".hidden", "-option", "key..pem", "@CREDENTIALS_DIRECTORY@/key", "${KEY}", "{{KEY}}", "CHANGE_ME", "PLACEHOLDER.pem", "TODO", strings.Repeat("k", 81), "key\n.pem", "key😀.pem"} {
		denyControlFixture(t, mutateControlFixture(t, "tls.server_private_key_file", name, false))
	}
	denyControlFixture(t, mutateControlFixture(t, "tls.server_private_key_file", "server-cert.pem", false))
	denyControlFixture(t, mutateControlFixture(t, "lease_replay.dedicated_key_id", "dashboard.jwt", false))
}
func TestControlConfigExplicitResourceAndReplayLimits(t *testing.T) {
	for path, values := range map[string][]any{
		"pool_slots.build": {-1, 65, 0.5, "1"}, "pool_slots.execution": {-1, 65}, "pool_slots.readiness": {-1, 65}, "lease_replay.replay_window_seconds_max": {0, 61, 1.5, "60"},
	} {
		for _, v := range values {
			denyControlFixture(t, mutateControlFixture(t, path, v, false))
		}
	}
	raw := mutateControlFixture(t, "pool_slots.build", 64, false)
	if _, e := DecodeControlConfig(raw); e != nil {
		t.Fatal("explicit64 denied", e)
	}
	raw = bytes.Replace(raw, []byte(`"execution":0`), []byte(`"execution":1`), 1)
	denyControlFixture(t, raw)
	for _, interfaces := range [][]string{{"Cipher", "Qualifications", "Assignments", "Successes", "Successes"}, {"Cipher"}, {"Cipher", "Qualifications", "Assignments", "Successes", "Teardown", "Extra"}} {
		denyControlFixture(t, mutateControlFixture(t, "backend_interfaces_required", interfaces, false))
	}
}
func TestControlConfigJSONBoundsAndEncoding(t *testing.T) {
	for _, raw := range [][]byte{nil, []byte(`null`), []byte(`[]`), append([]byte{0xff}, controlConfigFixture()...), append(controlConfigFixture(), bytes.Repeat([]byte(" "), 16*1024)...), []byte(strings.Repeat("[", 10) + "0" + strings.Repeat("]", 10))} {
		denyControlFixture(t, raw)
	}
	denyControlFixture(t, bytes.Replace(controlConfigFixture(), []byte(`"server-key.pem"`), []byte(`"\ud800"`), 1))
	denyControlFixture(t, bytes.Replace(controlConfigFixture(), []byte(`"port":8443`), []byte(`"port":8.443e3`), 1))
}

func TestControlConfigCredential64ByteBoundAndCaseFoldCollisions(t *testing.T) {
	for _, path := range []string{"tls.server_certificate_file", "tls.server_private_key_file", "tls.worker_client_ca_file", "database.url_credential_file", "lease_replay.dedicated_key_credential_file", "qualifications.verifier_key_inventory_file", "qualifications.signed_receipt_index"} {
		if _, e := DecodeControlConfig(mutateControlFixture(t, path, strings.Repeat("k", 64), false)); e != nil {
			t.Fatal("64byte reference denied", path, e)
		}
		denyControlFixture(t, mutateControlFixture(t, path, strings.Repeat("k", 65), false))
	}
	denyControlFixture(t, mutateControlFixture(t, "tls.server_private_key_file", "SERVER-CERT.PEM", false))
	denyControlFixture(t, mutateControlFixture(t, "qualifications.signed_receipt_index", "STAGE-DATABASE-URL", false))
	denyControlFixture(t, mutateControlFixture(t, "lease_replay.dedicated_key_credential_file", "WORKER-CLIENT-CA.PEM", false))
	if !controlName(strings.Repeat("r", 64)) || controlName(strings.Repeat("r", 65)) {
		t.Fatal("basename64byte boundary")
	}
}

func TestControlConfigDedicatedKeyIDAlphabetAndLength(t *testing.T) {
	for _, id := range []string{"a", "0", "_", "-", "Replay_key-09", strings.Repeat("K", 64)} {
		if _, e := DecodeControlConfig(mutateControlFixture(t, "lease_replay.dedicated_key_id", id, false)); e != nil {
			t.Fatal("compatible keyID denied", e)
		}
	}
	for _, id := range []string{"", strings.Repeat("K", 65), "key.id", "key/id", "key id", "key:1", "key😀", "PLACEHOLDER", "@KEY@"} {
		denyControlFixture(t, mutateControlFixture(t, "lease_replay.dedicated_key_id", id, false))
	}
}

func TestControlConfigEveryIntegerBoundRejectsNumericOverflow(t *testing.T) {
	for _, limit := range []struct {
		path             string
		minimum, maximum int
	}{
		{"listen.port", 1024, 65535}, {"lease_replay.replay_window_seconds_max", 1, 60},
		{"pool_slots.build", 0, 64}, {"pool_slots.execution", 0, 64}, {"pool_slots.readiness", 0, 64},
	} {
		for _, allowed := range []int{limit.minimum, limit.maximum} {
			if _, e := DecodeControlConfig(mutateControlFixture(t, limit.path, allowed, false)); e != nil {
				t.Fatal("integer endpoint denied", limit.path, allowed, e)
			}
		}
		for _, denied := range []int{limit.minimum - 1, limit.maximum + 1} {
			denyControlFixture(t, mutateControlFixture(t, limit.path, denied, false))
		}
		for _, number := range []json.Number{"99999999999999999999999999999999999999", "-99999999999999999999999999999999999999", "1e1000", "1.0"} {
			denyControlFixture(t, mutateControlFixture(t, limit.path, number, false))
		}
	}
}
