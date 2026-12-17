package management

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Core preview impact contains typed structs (e.g. IndexSpec) whose field order
// differs from generic JSON maps. A readonly callback must accept that clone
// without mutating its input or losing any signed64 integer precision.
func TestReadonlyIntentHookTypedImpactAndExactNumbers(t *testing.T) {
	type definition struct {
		Collection string `json:"collection_id"`
		Name       string `json:"name"`
		IndexType  string `json:"index_type"`
	}
	cases := []struct {
		name   string
		impact map[string]any
	}{
		{"typed-core-shape", map[string]any{"index_changes": map[string]any{"proposed_definitions": []definition{{"fixture", "fixture_index", "single_field"}}}}},
		{"raw-object", map[string]any{"raw": json.RawMessage(`{"z":1,"a":2}`)}},
		{"signed64", map[string]any{"count": int64(9007199254740993)}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			p := &Plan{Impact: item.impact}
			before, e := json.Marshal(p)
			if e != nil {
				t.Fatal(e)
			}
			e = readonlyIntentHook(Actor{}, p, nil, nil, func(_ Actor, copy *Plan, _ *Operation, _ *Actor) error {
				if item.name == "signed64" {
					raw, e := json.Marshal(copy.Impact["count"])
					if e != nil || !bytes.Equal(raw, []byte("9007199254740993")) {
						t.Error("clone rounded signed64 impact")
					}
				}
				return nil
			})
			if e != nil {
				t.Fatalf("no-op readonly hook rejected unchanged input: %v", e)
			}
			after, e := json.Marshal(p)
			if e != nil || !bytes.Equal(before, after) {
				t.Fatal("original impact changed")
			}
		})
	}
}

func TestReadonlyIntentHookNormalizedCloneRejectsMutation(t *testing.T) {
	for _, field := range []string{"scope", "spec", "impact"} {
		t.Run(field, func(t *testing.T) {
			a := Actor{Scopes: []string{"indexes.write"}}
			p := &Plan{Commands: []Command{{Spec: json.RawMessage(`{"name":"original"}`)}}, Impact: map[string]any{"count": int64(9007199254740993)}}
			before, e := json.Marshal(intentValues{Actor: a, Plan: p})
			if e != nil {
				t.Fatal(e)
			}
			e = readonlyIntentHook(a, p, nil, nil, func(copy Actor, plan *Plan, _ *Operation, _ *Actor) error {
				switch field {
				case "scope":
					copy.Scopes[0] = "resources.delete"
				case "spec":
					plan.Commands[0].Spec = json.RawMessage(`{"name":"changed"}`)
				case "impact":
					plan.Impact["count"] = json.Number("9007199254740992")
				}
				return nil
			})
			if e == nil {
				t.Fatal("readonly mutation accepted")
			}
			after, e := json.Marshal(intentValues{Actor: a, Plan: p})
			if e != nil || !bytes.Equal(before, after) {
				t.Fatal("original callback input mutated")
			}
		})
	}
}
