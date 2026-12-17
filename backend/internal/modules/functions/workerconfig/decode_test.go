package workerconfig

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Synthetic metadata only. References deliberately do not point to fixture
// files; Decode must never try to load them.
func declaration() map[string]any {
	return map[string]any{
		"schema": "superso.functions.pool-worker-plan/1", "status": Disabled,
		"deployment_stage": "development", "pool": "execution",
		"worker_id":                      "11111111-2222-3333-4444-555555555555",
		"certificate_fingerprint_sha256": strings.Repeat("a", 64),
		"control_url":                    "https://control.example.invalid:9443",
		"tls":                            map[string]any{"certificate_file": "/not-present/cert", "private_key_file": "/not-present/private", "control_ca_file": "/not-present/ca", "verify_server_name": "control.example.invalid", "minimum_version": "TLS1.3"},
		"supervisor":                     map[string]any{"asset_root": "/not-present/assets", "work_root": "/not-present/work", "uid": "1000", "gid": "1000", "qualification_public_key_file": "/not-present/qualification", "artifact_verifier_keys_file": "/not-present/artifact-keys", "signed_qualification_receipt": "/not-present/receipt", "privileged_launcher_interface": Disabled},
		"asset_pin_inventory_file":       "/not-present/inventory",
		"runtime_keys":                   []any{"node.qualified-1"}, "slots": 0,
		"guest_network_interface": false, "untrusted_source_execution_on_host": false, "host_environment_forwarding": false, "host_mounts_or_container_socket": false, "database_credentials_available_to_worker_or_guest": false, "receipt_signing_private_key_available_to_worker": false,
		"guest_agent_and_result_bridge": Disabled, "health_interface": Disabled,
		"local_test_adapters": map[string]any{"allowed": false, "production_allowed": false},
	}
}
func encoded(t *testing.T, m map[string]any) []byte {
	t.Helper()
	b, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func denied(t *testing.T, b []byte) {
	t.Helper()
	p, e := Decode(b)
	if e == nil || p.Checked() || p.WorkerID() != "" || len(p.RuntimeKeys()) != 0 {
		t.Fatalf("expected zero output and error, got %v %v", p, e)
	}
}

func TestDecodeDisabledDeclaration(t *testing.T) {
	for _, pool := range []string{"build", "readiness", "execution"} {
		for _, stage := range []string{"development", "staging", "production"} {
			t.Run(pool+"/"+stage, func(t *testing.T) {
				m := declaration()
				m["pool"] = pool
				m["deployment_stage"] = stage
				p, e := Decode(encoded(t, m))
				if e != nil || !p.Checked() || p.Pool() != pool || p.Stage() != stage {
					t.Fatalf("decode: %v %v", p, e)
				}
				u, g := p.GuestIDs()
				if u != "1000" || g != "1000" {
					t.Fatal("string IDs changed")
				}
			})
		}
	}
}

func TestDecodeRejectsUnsafeMetadata(t *testing.T) {
	cases := map[string]func(map[string]any){
		"schema":         func(m map[string]any) { m["schema"] = "superso.functions.pool-worker-plan/2" },
		"template":       func(m map[string]any) { m["status"] = "DISABLED_UNRENDERED_TEMPLATE_PENDING_CLI" },
		"bridge pending": func(m map[string]any) { m["guest_agent_and_result_bridge"] = "PENDING_QUALIFIED_IMPLEMENTATION" },
		"health pending": func(m map[string]any) { m["health_interface"] = "PENDING_HEALTH" },
		"launcher pending": func(m map[string]any) {
			m["supervisor"].(map[string]any)["privileged_launcher_interface"] = "PENDING_LAUNCHER"
		},
		"unknown root": func(m map[string]any) { m["enabled"] = false },
		"missing":      func(m map[string]any) { delete(m, "slots") },
		"null":         func(m map[string]any) { m["runtime_keys"] = nil },
		"case alias":   func(m map[string]any) { m["Pool"] = m["pool"]; delete(m, "pool") },
		"nested case": func(m map[string]any) {
			s := m["tls"].(map[string]any)
			s["Minimum_Version"] = s["minimum_version"]
			delete(s, "minimum_version")
		},
		"nested unknown":    func(m map[string]any) { m["tls"].(map[string]any)["extra"] = false },
		"slot":              func(m map[string]any) { m["slots"] = 1 },
		"slot string":       func(m map[string]any) { m["slots"] = "0" },
		"uid numeric":       func(m map[string]any) { m["supervisor"].(map[string]any)["uid"] = 1000 },
		"gid root":          func(m map[string]any) { m["supervisor"].(map[string]any)["gid"] = "0" },
		"id zero":           func(m map[string]any) { m["worker_id"] = "00000000-0000-0000-0000-000000000000" },
		"id uppercase":      func(m map[string]any) { m["worker_id"] = "AAAAAAAA-2222-3333-4444-555555555555" },
		"pin uppercase":     func(m map[string]any) { m["certificate_fingerprint_sha256"] = strings.Repeat("A", 64) },
		"tls downgrade":     func(m map[string]any) { m["tls"].(map[string]any)["minimum_version"] = "TLS1.2" },
		"runtime duplicate": func(m map[string]any) { m["runtime_keys"] = []any{"node", "node"} },
		"runtime malformed": func(m map[string]any) { m["runtime_keys"] = []any{"@RUNTIME@"} },
		"runtime nonstring": func(m map[string]any) { m["runtime_keys"] = []any{1} },
		"runtime too long":  func(m map[string]any) { m["runtime_keys"] = []any{strings.Repeat("x", 129)} },
	}
	for _, k := range []string{"guest_network_interface", "untrusted_source_execution_on_host", "host_environment_forwarding", "host_mounts_or_container_socket", "database_credentials_available_to_worker_or_guest", "receipt_signing_private_key_available_to_worker"} {
		k := k
		cases[k] = func(m map[string]any) { m[k] = true }
	}
	for _, k := range []string{"allowed", "production_allowed"} {
		k := k
		cases[k] = func(m map[string]any) { m["local_test_adapters"].(map[string]any)[k] = true }
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) { m := declaration(); mut(m); denied(t, encoded(t, m)) })
	}
}

func TestDecodeStrictJSONBoundary(t *testing.T) {
	b := string(encoded(t, declaration()))
	cases := map[string]string{
		"duplicate root":    strings.Replace(b, `"slots":0`, `"slots":0,"slots":0`, 1),
		"escaped duplicate": strings.Replace(b, `"slots":0`, `"slots":0,"\u0073lots":0`, 1),
		"duplicate nested":  strings.Replace(b, `"allowed":false`, `"allowed":false,"allowed":false`, 1),
		"case nested extra": strings.Replace(b, `"allowed":false`, `"allowed":false,"Allowed":false`, 1),
		"trailing":          b + `{}`, "trailing null": b + ` null`, "empty": "", "root array": "[]",
		"deep":              `{"a":{"b":{"c":{"d":1}}}}`,
		"slot float":        strings.Replace(b, `"slots":0`, `"slots":0.0`, 1),
		"slot exponent":     strings.Replace(b, `"slots":0`, `"slots":0e0`, 1),
		"slot negativezero": strings.Replace(b, `"slots":0`, `"slots":-0`, 1),
		"invalid unicode":   strings.Replace(b, `/not-present/inventory`, `/not-present/\uZZZZ`, 1),
		"lone high":         strings.Replace(b, `/not-present/inventory`, `/not-present/\ud800`, 1),
		"lone low":          strings.Replace(b, `/not-present/inventory`, `/not-present/\udc00`, 1),
		"wrong pair":        strings.Replace(b, `/not-present/inventory`, `/not-present/\ud800\u0061`, 1),
		"bad utf8":          b[:len(b)-1] + string([]byte{0xff}) + "}",
		"oversize":          strings.Repeat(" ", MaxBytes) + b,
	}
	for n, s := range cases {
		t.Run(n, func(t *testing.T) { denied(t, []byte(s)) })
	}
	// Escaped Unicode scalar pairs are decoded without repair; references stay inert.
	good := strings.Replace(b, `/not-present/inventory`, `/not-present/\ud83d\ude00`, 1)
	if _, e := Decode([]byte(good)); e != nil {
		t.Fatal(e)
	}
}

func TestDecodeReferenceBoundaries(t *testing.T) {
	for _, s := range []string{"relative", "/@UNRENDERED@", "/$HOME/keys", "/`command`", "/a/../b", "/a/./b", "/a//b", "/a/", "/a\x00b", "/a\nb", "/a\u200db", "/a\u2028b", "/a\u2029b", "/a\u0085b", "/" + strings.Repeat("a", 1024)} {
		t.Run(fmt.Sprintf("invalid-%x", s), func(t *testing.T) { m := declaration(); m["asset_pin_inventory_file"] = s; denied(t, encoded(t, m)) })
	}
	for _, s := range []string{"/", "/" + strings.Repeat("a", 1023), "/no-such-file/秘密"} {
		m := declaration()
		m["asset_pin_inventory_file"] = s
		if _, e := Decode(encoded(t, m)); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"00", "01", "+1", " 1", "root", "4294967295", "4294967296", "١", ""} {
		m := declaration()
		m["supervisor"].(map[string]any)["uid"] = s
		denied(t, encoded(t, m))
	}
	for _, s := range []string{"1", "4294967294"} {
		m := declaration()
		m["supervisor"].(map[string]any)["uid"] = s
		if _, e := Decode(encoded(t, m)); e != nil {
			t.Fatal(e)
		}
	}
}

func TestDecodeControlURLBoundary(t *testing.T) {
	for _, s := range []string{"http://host:443", "https://host", "https://host:0", "https://host:65536", "https://host:443?", "https://host:443#", "https://host:443/?", "https://@host:443", "https://user:pass@host:443", "https://host:443/a", "https://host:443/%2f", "https://host:443/%", "https://[fe80::1%25en0]:443", "https://höst:443", "https://bad_host:443", "https://-host:443", "https://host..name:443", "https://host:443//"} {
		t.Run(s, func(t *testing.T) { m := declaration(); m["control_url"] = s; denied(t, encoded(t, m)) })
	}
	for _, s := range []string{"https://host:1", "https://control.example.invalid:65535/", "https://127.0.0.1:443", "https://[::1]:443"} {
		m := declaration()
		m["control_url"] = s
		if _, e := Decode(encoded(t, m)); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"bad_host", "host.", "höst", "fe80::1%eth0", "", strings.Repeat("a", 64) + ".example"} {
		m := declaration()
		m["tls"].(map[string]any)["verify_server_name"] = s
		denied(t, encoded(t, m))
	}
}

func TestDecodeBoundedDetachedAndRedacted(t *testing.T) {
	m := declaration()
	m["asset_pin_inventory_file"] = "/private-canary-reference"
	b := encoded(t, m)
	p, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	for i := range b {
		b[i] = 'x'
	}
	r := p.RuntimeKeys()
	r[0] = "mutated"
	if p.RuntimeKeys()[0] != "node.qualified-1" {
		t.Fatal("mutable internal slice")
	}
	j, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{fmt.Sprint(p), fmt.Sprintf("%+v", p), fmt.Sprintf("%#v", p), string(j)} {
		if strings.Contains(s, "private-canary") || strings.Contains(s, "11111111") || strings.Contains(s, "node.qualified") {
			t.Fatal("diagnostic metadata leak")
		}
	}
	m["asset_pin_inventory_file"] = "/private-canary-reference/@PLACEHOLDER@"
	_, e = Decode(encoded(t, m))
	if e == nil || strings.Contains(e.Error(), "private-canary") {
		t.Fatal("error leak")
	}
	b = encoded(t, declaration())
	b = append(b, []byte(strings.Repeat(" ", MaxBytes-len(b)))...)
	if _, e := Decode(b); e != nil {
		t.Fatal("exact byte bound", e)
	}
	denied(t, append(b, ' '))
	m = declaration()
	a := make([]any, 64)
	for i := range a {
		a[i] = fmt.Sprintf("r%d", i)
	}
	m["runtime_keys"] = a
	if _, e := Decode(encoded(t, m)); e != nil {
		t.Fatal(e)
	}
	m["runtime_keys"] = append(a, "r64")
	denied(t, encoded(t, m))
	m = declaration()
	m["runtime_keys"] = []any{}
	if _, e := Decode(encoded(t, m)); e != nil {
		t.Fatal(e)
	}
}
