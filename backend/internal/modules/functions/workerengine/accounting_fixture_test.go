package workerengine_test

import (
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"testing"
)

// Fixture budgets are fully pinned native profiles; they do not qualify runtime
// execution or source bytes. This helper is shared with independent review seeds.
func pinBuildReservationFixture(t *testing.T, db *database.DB, build uuid.UUID, schema string) {
	t.Helper()
	if schema == "superso.functions.build-reservation/3" {
		testutil.InstallOfflineBuild(t, db.DB, build)
		return
	}
	if schema != "superso.functions.build-reservation/1" && schema != "superso.functions.build-reservation/2" {
		t.Fatal("unknown legacy fixture schema")
	}
	var previous int64
	if e := db.QueryRow(`SELECT CASE WHEN budget->>'schema'='superso.functions.build-reservation/1' THEN (budget->>'artifact_storage_bytes')::bigint ELSE (budget->>'storage_bytes')::bigint END FROM functions_reservations WHERE build_id=$1`, build).Scan(&previous); e != nil {
		t.Fatal(e)
	}
	var source uuid.UUID
	var runtimeKey, language, image, adapter, sourceSHA string
	if e := db.QueryRow(`SELECT b.source_id,r.runtime_key,r.language,r.image_digest,r.adapter_digest,o.sha256 FROM functions_builds b JOIN functions_runtimes r ON r.id=b.runtime_id JOIN functions_sources s ON s.id=b.source_id JOIN functions_objects o ON o.id=s.object_id WHERE b.id=$1`, build).Scan(&source, &runtimeKey, &language, &image, &adapter, &sourceSHA); e != nil {
		t.Fatal(e)
	}
	manifest := fnruntime.SourceManifest{RuntimeID: runtimeKey, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}
	raw, _ := json.Marshal(manifest)
	if _, e := db.Exec(`UPDATE functions_sources SET manifest=$2 WHERE id=$1`, source, raw); e != nil {
		t.Fatal(e)
	}
	var profile string
	var total int64 = 100 << 20
	budget := map[string]any{"schema": schema, "artifact_storage_bytes": int64(100 << 20), "build_slots": 1, "admission_policy_sha256": strings.Repeat("a", 64), "runtime_image_sha256": image, "adapter_sha256": adapter, "source_sha256": sourceSHA, "source_manifest_sha256": artifact.Digest(raw)}
	if schema == "superso.functions.build-reservation/1" {
		encoded, _ := json.Marshal(struct {
			Protocol      string
			Profile       fnruntime.Profile
			GoEnvironment []string
		}{fnruntime.Protocol, fnruntime.Profiles()[language], []string{"CGO_ENABLED=0", "GOTOOLCHAIN=local"}})
		profile = artifact.Digest(encoded)
		budget["charged_artifact_bytes"] = 0
	} else {
		var e error
		profile, e = buildplane.ProfileSHA256(language)
		if e != nil {
			t.Fatal(e)
		}
		total = 101 << 20
		budget["log_storage_bytes"] = int64(1 << 20)
		budget["storage_bytes"] = total
	}
	budget["build_profile_sha256"] = profile
	encoded, _ := json.Marshal(budget)
	if _, e := db.Exec(`UPDATE functions_reservations SET budget=$2 WHERE build_id=$1`, build, encoded); e != nil {
		t.Fatal(e)
	}
	if total != previous {
		if _, e := db.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+$2 WHERE project_id=(SELECT project_id FROM functions_builds WHERE id=$1)`, build, total-previous); e != nil {
			t.Fatal(e)
		}
	}
}
