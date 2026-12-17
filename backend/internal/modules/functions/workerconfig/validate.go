package workerconfig

import (
	"encoding/json"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

func keys(m map[string]any, names ...string) bool {
	if len(m) != len(names) {
		return false
	}
	for _, k := range names {
		if _, ok := m[k]; !ok {
			return false
		}
	}
	return true
}
func str(m map[string]any, k string) string       { s, _ := m[k].(string); return s }
func exact(m map[string]any, k, want string) bool { s, ok := m[k].(string); return ok && s == want }
func falseValue(v any) bool                       { b, ok := v.(bool); return ok && !b }

func validate(m map[string]any) (Plan, error) {
	if !keys(m, "schema", "status", "deployment_stage", "pool", "worker_id", "certificate_fingerprint_sha256", "control_url", "tls", "supervisor", "asset_pin_inventory_file", "runtime_keys", "slots", "guest_network_interface", "untrusted_source_execution_on_host", "host_environment_forwarding", "host_mounts_or_container_socket", "database_credentials_available_to_worker_or_guest", "receipt_signing_private_key_available_to_worker", "guest_agent_and_result_bridge", "local_test_adapters", "health_interface") {
		return Plan{}, invalid("root keys")
	}
	if !exact(m, "schema", "superso.functions.pool-worker-plan/1") || !exact(m, "status", Disabled) || !exact(m, "guest_agent_and_result_bridge", Disabled) || !exact(m, "health_interface", Disabled) {
		return Plan{}, invalid("disabled schema")
	}
	stage, pool := str(m, "deployment_stage"), str(m, "pool")
	if stage != "development" && stage != "staging" && stage != "production" {
		return Plan{}, invalid("stage")
	}
	if pool != "build" && pool != "readiness" && pool != "execution" {
		return Plan{}, invalid("pool")
	}
	if !uuid(str(m, "worker_id")) || !isHex(str(m, "certificate_fingerprint_sha256"), 64) {
		return Plan{}, invalid("identity syntax")
	}
	if !controlURL(str(m, "control_url")) {
		return Plan{}, invalid("control URL")
	}
	n, ok := m["slots"].(json.Number)
	if !ok || n.String() != "0" {
		return Plan{}, invalid("zero slots required")
	}
	for _, k := range []string{"guest_network_interface", "untrusted_source_execution_on_host", "host_environment_forwarding", "host_mounts_or_container_socket", "database_credentials_available_to_worker_or_guest", "receipt_signing_private_key_available_to_worker"} {
		if !falseValue(m[k]) {
			return Plan{}, invalid("safety flags")
		}
	}
	l, ok := m["local_test_adapters"].(map[string]any)
	if !ok || !keys(l, "allowed", "production_allowed") || !falseValue(l["allowed"]) || !falseValue(l["production_allowed"]) {
		return Plan{}, invalid("test adapters")
	}
	t, ok := m["tls"].(map[string]any)
	if !ok || !keys(t, "certificate_file", "private_key_file", "control_ca_file", "verify_server_name", "minimum_version") || !exact(t, "minimum_version", "TLS1.3") || !host(str(t, "verify_server_name")) {
		return Plan{}, invalid("TLS metadata")
	}
	for _, k := range []string{"certificate_file", "private_key_file", "control_ca_file"} {
		if !path(str(t, k)) {
			return Plan{}, invalid("TLS reference")
		}
	}
	s, ok := m["supervisor"].(map[string]any)
	if !ok || !keys(s, "asset_root", "work_root", "uid", "gid", "qualification_public_key_file", "artifact_verifier_keys_file", "signed_qualification_receipt", "privileged_launcher_interface") || !exact(s, "privileged_launcher_interface", Disabled) || !id(str(s, "uid")) || !id(str(s, "gid")) {
		return Plan{}, invalid("supervisor metadata")
	}
	for _, k := range []string{"asset_root", "work_root", "qualification_public_key_file", "artifact_verifier_keys_file", "signed_qualification_receipt"} {
		if !path(str(s, k)) {
			return Plan{}, invalid("supervisor reference")
		}
	}
	if !path(str(m, "asset_pin_inventory_file")) {
		return Plan{}, invalid("inventory reference")
	}
	a, ok := m["runtime_keys"].([]any)
	if !ok || len(a) > 64 {
		return Plan{}, invalid("runtime keys")
	}
	r := make([]string, 0, len(a))
	seen := make(map[string]bool)
	for _, v := range a {
		k, ok := v.(string)
		if !ok || !runtimeKey(k) || seen[k] {
			return Plan{}, invalid("runtime key")
		}
		seen[k] = true
		r = append(r, k)
	}
	return Plan{checked: true, stage: stage, pool: pool, workerID: str(m, "worker_id"), uid: str(s, "uid"), gid: str(s, "gid"), runtimeKeys: r}, nil
}

func isHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func uuid(s string) bool {
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	h := strings.ReplaceAll(s, "-", "")
	return isHex(h, 32) && h != strings.Repeat("0", 32)
}
func id(s string) bool {
	if len(s) == 0 || len(s) > 10 || s[0] == '0' {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	n, e := strconv.ParseUint(s, 10, 32)
	return e == nil && n > 0 && n < 4294967295
}
func runtimeKey(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func path(s string) bool {
	if len(s) == 0 || len(s) > 1024 || s[0] != '/' || strings.ContainsAny(s, "@$`") {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) || unicode.In(c, unicode.Cf, unicode.Zl, unicode.Zp) {
			return false
		}
	}
	parts := strings.Split(s[1:], "/")
	for i, p := range parts {
		if p == "." || p == ".." || p == "" && (i < len(parts)-1 || len(parts) > 1) {
			return false
		}
	}
	return true
}
func host(s string) bool {
	if len(s) == 0 || len(s) > 253 || strings.Contains(s, "%") {
		return false
	}
	if a, e := netip.ParseAddr(s); e == nil {
		return a.Zone() == ""
	}
	// DNS labels are ASCII LDH only; no resolution, Unicode, escapes or zones.
	for _, label := range strings.Split(s, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}
func controlURL(s string) bool {
	if len(s) == 0 || len(s) > 2048 || strings.ContainsAny(s, "?#%") {
		return false
	}
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "https" || u.Opaque != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" || u.Path != "" && u.Path != "/" || !host(u.Hostname()) {
		return false
	}
	p := u.Port()
	if p == "" {
		return false
	}
	for _, c := range p {
		if c < '0' || c > '9' {
			return false
		}
	}
	n, e := strconv.ParseUint(p, 10, 16)
	return e == nil && n > 0
}
