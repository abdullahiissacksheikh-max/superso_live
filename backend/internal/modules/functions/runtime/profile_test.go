package runtime

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStaticManifestValidationDoesNotProveSourceFiles(t *testing.T) {
	for language, p := range Profiles() {
		t.Run(language, func(t *testing.T) {
			m := SourceManifest{RuntimeID: "fixture-runtime", EntryPoint: "handler" + p.EntryExtension, DependencyManifest: p.DependencyManifest, Lockfile: p.Lockfile, Protocol: Protocol}
			raw, _ := json.Marshal(m)
			if _, err := ValidateManifest(raw, language, m.RuntimeID); err != nil {
				t.Fatal(err)
			}
			if _, err := ValidateSource(raw, nil, language, m.RuntimeID); err == nil {
				t.Fatal("static manifest invented archive files")
			}
			files := map[string][]byte{m.EntryPoint: []byte("synthetic unexecuted fixture"), m.DependencyManifest: []byte("synthetic unexecuted fixture"), m.Lockfile: []byte("synthetic unexecuted fixture")}
			if _, err := ValidateSource(raw, files, language, m.RuntimeID); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestManifestExactKeysAndStaticBounds(t *testing.T) {
	good := `{"runtime_id":"fixture-runtime","entry_point":"handler.mjs","dependency_manifest":"package.json","lockfile":"package-lock.json","protocol":"superso.functions/1"}`
	cases := []string{strings.Replace(good, `"runtime_id"`, `"Runtime_id"`, 1), strings.Replace(good, `"entry_point":"handler.mjs"`, `"entry_point":null`, 1), strings.Replace(good, `"entry_point":"handler.mjs"`, `"entry_point":"../handler.mjs"`, 1), strings.Replace(good, `"entry_point":"handler.mjs"`, `"entry_point":"`+strings.Repeat("a", 201)+`.mjs"`, 1), strings.Replace(good, `"entry_point":"handler.mjs"`, `"entry_point":"handler.mjs","entry_point":"other.mjs"`, 1), strings.Replace(good, `,"lockfile":"package-lock.json"`, "", 1)}
	for _, raw := range cases {
		if _, err := ValidateManifest([]byte(raw), "javascript", "fixture-runtime"); err == nil {
			t.Fatal("accepted malformed or unsafe manifest")
		}
	}
}
