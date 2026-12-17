package authz

import (
	"reflect"
	"testing"
)

// Literal expectations pin the approved wire inventory independently of Core's
// constants, map and listing, so coordinated accidental changes cannot self-pass.
func TestCanonicalPolicyInventory(t *testing.T) {
	cases := []struct {
		name    string
		value   any
		service string
	}{
		{"users.read", false, ""},
		{"users.create", false, ""},
		{"users.update", false, ""},
		{"users.disable", false, ""},
		{"users.delete", false, ""},
		{"notifications.send", false, "notifications"},
		{"storage.write", "auth", "storage"},
		{"storage.manage", false, "storage"},
		{"ai.chat", "auth", "ai"},
		{"database.manage", false, ""},
		{"payments.merchant", false, ""},
	}
	if len(Defaults) != len(cases) {
		t.Fatalf("default inventory size = %d, want %d", len(Defaults), len(cases))
	}
	wantNames := make([]string, 0, len(cases))
	for _, tc := range cases {
		wantNames = append(wantNames, tc.name)
		t.Run(tc.name, func(t *testing.T) {
			value, exists := Defaults[tc.name]
			if !exists || !reflect.DeepEqual(value, tc.value) {
				t.Errorf("default = %#v (present %t), want %#v", value, exists, tc.value)
			}
			if service := PolicyService(tc.name); service != tc.service {
				t.Errorf("mode service = %q, want %q", service, tc.service)
			}
		})
	}
	for attempt := 0; attempt < 2; attempt++ {
		names := PolicyNames()
		seen := make(map[string]bool, len(names))
		for _, name := range names {
			if seen[name] {
				t.Errorf("duplicate inventory name %q", name)
			}
			seen[name] = true
		}
		if !reflect.DeepEqual(names, wantNames) {
			t.Errorf("inventory order = %q, want %q", names, wantNames)
		}
	}
}
