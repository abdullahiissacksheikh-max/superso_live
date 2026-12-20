package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"sort"
	"strings"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbuild"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Trusted fixture bytes only: no guest builder, handler, compiler, scanner or
// signing provider is executed or qualified by these checks.
func zipFixture(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0444)
		h.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		r, e := w.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = r.Write(files[name]); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func inspectionFixture(t *testing.T) (ac.Scope, []byte, map[string][]byte, provenance) {
	t.Helper()
	now := time.Now().UTC()
	id := func() *uuid.UUID { v := uuid.New(); return &v }
	build, source, sourceObject := id(), id(), id()
	job, lease, project, function := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	engine, _ := buildpolicy.PolicySHA256("javascript", "amd64")
	p := buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: "closure-fixture", Language: "javascript", OS: "linux", Arch: "amd64", BudgetSchema: buildpolicy.BudgetV3, EnginePolicySHA256: engine, TargetRuntimeImageSHA256: strings.Repeat("1", 64), TargetAdapterSHA256: strings.Repeat("2", 64), BuilderSHA256: strings.Repeat("3", 64), BuildRootSHA256: strings.Repeat("4", 64), Tools: map[string]string{"/superso/bin/npm": strings.Repeat("5", 64), "/superso/bin/node": strings.Repeat("6", 64)}, Templates: map[string]string{}, CacheInventorySHA256: strings.Repeat("7", 64), EvidenceSHA256: strings.Repeat("8", 64), NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	profile, e := buildpolicy.ProfileSHA256(p)
	if e != nil {
		t.Fatal(e)
	}
	m := fnruntime.SourceManifest{RuntimeID: p.RuntimeID, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}
	mb, _ := json.Marshal(m)
	sourceFiles := map[string][]byte{"manifest.json": mb, "handler.mjs": []byte("// trusted inert fixture, never imported"), "package.json": []byte(`{"name":"fixture","version":"1.0.0"}`), "package-lock.json": []byte(`{"lockfileVersion":3,"packages":{}}`)}
	src := zipFixture(t, sourceFiles)
	r := fnruntime.BuildRequest{Protocol: fnruntime.Protocol, JobID: job, LeaseID: lease, SourceID: *source, BuildID: *build, ProjectID: project, Environment: "development", FunctionID: function, RuntimeID: p.RuntimeID, Language: p.Language, SourceSHA256: artifact.Digest(src), SourceManifestSHA256: artifact.Digest(mb), BuildProfileSHA256: profile, ImageSHA256: p.TargetRuntimeImageSHA256, AdapterSHA256: p.TargetAdapterSHA256, DeadlineAt: now.Add(time.Minute), SourceSizeBytes: int64(len(src)), Manifest: mb, BudgetSchema: buildpolicy.BudgetV3, Resources: fnruntime.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	j := workerengine.Job{ID: job, Kind: "build", ProjectID: project, Environment: "development", FunctionID: function, ResourceID: *build, RuntimeKey: p.RuntimeID, Runtime: workerengine.Runtime{Language: p.Language}, BuildID: build, SourceID: source, SourceObjectID: sourceObject, DeadlineAt: r.DeadlineAt, BuildProfile: &buildplane.RecordedBuildProfile{Policy: buildplane.OfflineRuntimePolicy{Offline: p, Runtime: buildplane.RuntimePolicy{ProfileSHA256: profile}}}}
	l := workerengine.Lease{JobID: job, LeaseID: lease, Kind: "build", ProjectID: project, Environment: j.Environment, FunctionID: function, ResourceID: *build, Generation: 1, DeadlineAt: r.DeadlineAt}
	sc := ac.Scope{Job: j, Lease: l}
	app := map[string][]byte{"handler.mjs": sourceFiles["handler.mjs"]}
	records := []artifact.FileRecord{{Path: "handler.mjs", SHA256: artifact.Digest(app["handler.mjs"]), SizeBytes: int64(len(app["handler.mjs"]))}}
	prov := provenance{Schema: "superso.functions.build-provenance/1", SourceSHA256: r.SourceSHA256, ManifestSHA256: r.SourceManifestSHA256, ProfileSHA256: profile, EnginePolicySHA256: p.EnginePolicySHA256, BuilderSHA256: p.BuilderSHA256, CacheInventorySHA256: p.CacheInventorySHA256, Templates: p.Templates, Locks: map[string]string{"package.json": artifact.Digest(sourceFiles["package.json"]), "package-lock.json": artifact.Digest(sourceFiles["package-lock.json"])}, Request: r, ApplicationFiles: records}
	steps, _ := buildpolicy.Steps(p.Language)
	env, _ := json.Marshal(buildpolicy.Environment(p.Language, p.Arch))
	for i, s := range steps {
		argv := append([]string(nil), s.Argv...)
		for n, a := range argv {
			if a == "@SOURCE_ENTRY@" {
				argv[n] = "/workspace/source/handler.mjs"
			}
		}
		start := now.Add(time.Duration(i) * time.Millisecond)
		prov.Steps = append(prov.Steps, guestbuild.StepObservation{Name: s.Name, Argv: argv, EnvironmentSHA256: artifact.Digest(env), ToolSHA256: p.Tools[argv[0]], StartedAt: start, FinishedAt: start.Add(time.Millisecond), ExitCode: 0})
	}
	app["sbom.json"], _ = json.Marshal(sbom{Schema: "superso.functions.sbom/1", Packages: []guestbuild.Package{}})
	app["provenance.json"], _ = json.Marshal(prov)
	return sc, src, app, prov
}

type provenance struct {
	Schema                                                                                               string `json:"schema"`
	SourceSHA256, ManifestSHA256, ProfileSHA256, EnginePolicySHA256, BuilderSHA256, CacheInventorySHA256 string
	Templates, Locks                                                                                     map[string]string
	Steps                                                                                                []guestbuild.StepObservation
	Request                                                                                              fnruntime.BuildRequest `json:"request"`
	ApplicationFiles                                                                                     []artifact.FileRecord
}
type sbom struct {
	Schema   string               `json:"schema"`
	Packages []guestbuild.Package `json:"packages"`
}
