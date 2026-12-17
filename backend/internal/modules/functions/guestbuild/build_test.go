package guestbuild

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

type fakeExecutor struct {
	calls   []Step
	fail    string
	runStep func(Step, string) error
}

func (f *fakeExecutor) run(_ context.Context, s Step, cwd string, _ []string, _, _ io.Writer) ([]byte, error) {
	f.calls = append(f.calls, s)
	if s.Name == f.fail {
		return nil, ErrStep
	}
	if f.runStep != nil {
		if e := f.runStep(s, cwd); e != nil {
			return nil, e
		}
	}
	if s.Name == "inventory" {
		if strings.Contains(s.Argv[0], "dart") {
			return []byte(`{"packages":[{"name":"fixture","version":"1.0.0","kind":"root"}]}`), nil
		}
		return []byte(`{"Path":"example.invalid/fixture","Main":true}`), nil
	}
	return nil, nil
}
func sourceZIP(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, data := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(data); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func elfFixture() []byte {
	b := make([]byte, 64)
	copy(b, "\x7fELF")
	b[4] = 2
	b[5] = 1
	b[6] = 1
	binary.LittleEndian.PutUint16(b[16:], 2)
	binary.LittleEndian.PutUint16(b[18:], 62)
	binary.LittleEndian.PutUint32(b[20:], 1)
	binary.LittleEndian.PutUint16(b[52:], 64)
	return b
}
func fixture(t *testing.T, language string) buildInput {
	t.Helper()
	workspace := t.TempDir()
	cache := t.TempDir()
	emptyInventory := []byte(`{"schema":"superso.functions.offline-cache/1","files":[]}`)
	if e := os.WriteFile(filepath.Join(cache, "inventory.json"), emptyInventory, 0400); e != nil {
		t.Fatal(e)
	}
	p := Policy{Schema: PolicySchema, RuntimeID: language + "-fixture", Language: language, OS: "linux", Arch: "amd64", BudgetSchema: "superso.functions.build-reservation/2", TargetRuntimeImageSHA256: strings.Repeat("a", 64), TargetAdapterSHA256: strings.Repeat("b", 64), BuilderSHA256: strings.Repeat("c", 64), Tools: map[string]string{}, Templates: map[string]string{}, CacheInventorySHA256: digest(emptyInventory), EvidenceSHA256: strings.Repeat("d", 64), NotBefore: time.Now().UTC().Add(-time.Minute), ExpiresAt: time.Now().UTC().Add(time.Hour)}
	p.EnginePolicySHA256, _ = PolicySHA256(language, p.Arch)
	definitions, e := steps(language)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range definitions {
		p.Tools[s.Argv[0]] = digest([]byte("trusted fake tool " + s.Argv[0]))
	}
	templates := map[string][]byte{}
	templatePaths := map[string]string{"go-main.go": "go/main.go", "dart-main.dart": "dart/bin/runner.dart", "dart-function-context.dart": "dart/lib/function_context.dart"}
	for _, name := range requiredTemplates(language) {
		b, e := os.ReadFile(filepath.Join("../../../../../deploy/functions/guest", templatePaths[name]))
		if e != nil {
			t.Fatal(e)
		}
		templates[name] = b
		p.Templates[name] = digest(b)
	}
	profile, e := ProfileSHA256(p)
	if e != nil {
		t.Fatal(e)
	}
	m := fnruntime.SourceManifest{RuntimeID: p.RuntimeID, Protocol: fnruntime.Protocol}
	files := map[string][]byte{}
	switch language {
	case "javascript":
		m.EntryPoint = "handler.mjs"
		m.DependencyManifest = "package.json"
		m.Lockfile = "package-lock.json"
		files[m.EntryPoint] = []byte(`export function handler(input){return input}`)
	case "typescript":
		m.EntryPoint = "src/handler.ts"
		m.DependencyManifest = "package.json"
		m.Lockfile = "package-lock.json"
		files[m.EntryPoint] = []byte(`export function handler(input: unknown){return input}`)
	case "python":
		m.EntryPoint = "handler.py"
		m.DependencyManifest = "requirements.txt"
		m.Lockfile = "requirements.txt"
		files[m.EntryPoint] = []byte("def handler(input, context):\n    return input\n")
		files[m.Lockfile] = []byte{}
	case "go":
		m.EntryPoint = "function/handler.go"
		m.DependencyManifest = "go.mod"
		m.Lockfile = "go.sum"
		files[m.EntryPoint] = []byte("package function\nimport(\"context\";\"encoding/json\")\nfunc Handler(context.Context,json.RawMessage)(any,error){return nil,nil}\n")
		files[m.DependencyManifest] = []byte("module example.invalid/fixture\n\ngo 1.25\n")
		files[m.Lockfile] = []byte{}
	case "dart":
		m.EntryPoint = "lib/handler.dart"
		m.DependencyManifest = "pubspec.yaml"
		m.Lockfile = "pubspec.lock"
		files[m.EntryPoint] = []byte("Future<Object?> handler(Object? input, dynamic context) async => input;\n")
		files[m.DependencyManifest] = []byte("name: fixture\nversion: 1.0.0\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n")
		files[m.Lockfile] = []byte("packages: {}\n")
	}
	if language == "javascript" || language == "typescript" {
		files["package.json"] = []byte(`{"name":"fixture","version":"1.0.0","type":"module","dependencies":{}}`)
		files["package-lock.json"] = []byte(`{"lockfileVersion":3,"packages":{"":{"name":"fixture","version":"1.0.0"}}}`)
	}
	manifest, _ := json.Marshal(m)
	files["manifest.json"] = manifest
	src := sourceZIP(t, files)
	r := fnruntime.BuildRequest{Protocol: fnruntime.Protocol, JobID: uuid.New(), LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), RuntimeID: p.RuntimeID, Language: language, SourceSHA256: digest(src), SourceManifestSHA256: digest(manifest), BuildProfileSHA256: profile, ImageSHA256: p.TargetRuntimeImageSHA256, AdapterSHA256: p.TargetAdapterSHA256, DeadlineAt: time.Now().UTC().Add(time.Minute), SourceSizeBytes: int64(len(src)), Manifest: manifest, BudgetSchema: p.BudgetSchema, Resources: fnruntime.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	fake := &fakeExecutor{}
	fake.runStep = func(s Step, cwd string) error {
		if language == "typescript" && s.Name == "compile" {
			return exclusive(filepath.Join(workspace, "output", "payload", "app", "src", "handler.js"), []byte(`export function handler(input){return input}`), 0400)
		}
		if language == "dart" && s.Name == "dependencies" {
			return exclusive(filepath.Join(cwd, ".dart_tool", "package_config.json"), []byte(`{"packages":[{"name":"fixture","rootUri":"../"}]}`), 0400)
		}
		if (language == "go" || language == "dart") && s.Name == "compile" {
			return exclusive(filepath.Join(workspace, "output", "payload", "runner"), elfFixture(), 0500)
		}
		return nil
	}
	return buildInput{r, p, src, templates, cache, workspace, fake, io.Discard, io.Discard}
}
func TestFakeOnlyFiveLanguagePipelinesProduceUnsignedQuarantine(t *testing.T) {
	for _, language := range []string{"javascript", "typescript", "python", "go", "dart"} {
		t.Run(language, func(t *testing.T) {
			in := fixture(t, language)
			out, e := build(context.Background(), in)
			if e != nil {
				t.Fatal(e)
			}
			if out.State != "quarantined" || out.ArtifactSizeBytes <= 0 || out.Files < 4 {
				t.Fatal(out)
			}
			raw, e := os.ReadFile(filepath.Join(in.Workspace, "output", "manifest.json"))
			if e != nil {
				t.Fatal(e)
			}
			m, e := artifact.ParseManifest(raw)
			if e != nil || m.RuntimeImageDigest != in.Request.ImageSHA256 || m.AdapterDigest != in.Request.AdapterSHA256 {
				t.Fatal("target digest domains", m, e)
			}
			if language == "typescript" && m.EntryPoint != "app/src/handler.js" {
				t.Fatal("source.ts used as runtime entry", m.EntryPoint)
			}
			archive, e := os.ReadFile(filepath.Join(in.Workspace, "output", "artifact.zip"))
			if e != nil || digest(archive) != out.ArtifactSHA256 {
				t.Fatal(e)
			}
			z, e := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
			if e != nil {
				t.Fatal(e)
			}
			files := map[string][]byte{}
			for _, f := range z.File {
				if strings.Contains(f.Name, "cache") || strings.Contains(f.Name, ".bin/") {
					t.Fatal("build-only bytes published", f.Name)
				}
				r, e := f.Open()
				if e != nil {
					t.Fatal(e)
				}
				files[f.Name], e = io.ReadAll(r)
				r.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
			if artifact.VerifyFiles(m, files) != nil {
				t.Fatal("file inventory mismatch")
			}
			var provenance map[string]any
			if json.Unmarshal(files["provenance.json"], &provenance) != nil || provenance["schema"] != "superso.functions.build-provenance/1" {
				t.Fatal("missing real-step provenance")
			}
			if _, exists := files["manifest.json"]; !exists {
				t.Fatal("runtime entry manifest missing")
			}
			for _, record := range m.Files {
				if record.Path == "artifact.zip" {
					t.Fatal("self-referential inventory")
				}
			}
			if len(in.Executor.(*fakeExecutor).calls) == 0 {
				t.Fatal("no simulated steps")
			}
		})
	}
}
func TestPolicyCannotReinterpretHistoricalBuildProfile(t *testing.T) {
	in := fixture(t, "javascript")
	in.Request.BuildProfileSHA256 = strings.Repeat("0", 64)
	if _, e := build(context.Background(), in); !errors.Is(e, ErrPolicy) {
		t.Fatal(e)
	}
	if len(in.Executor.(*fakeExecutor).calls) != 0 {
		t.Fatal("executed before policy")
	}
}
func TestFailedStepNeverCreatesSuccessManifest(t *testing.T) {
	in := fixture(t, "javascript")
	in.Executor.(*fakeExecutor).fail = "dependencies"
	if _, e := build(context.Background(), in); !errors.Is(e, ErrStep) {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(in.Workspace, "output", "manifest.json")); !os.IsNotExist(e) {
		t.Fatal("fabricated successful manifest", e)
	}
}
func TestSignedOfflinePolicyAndToolEnvironmentBinding(t *testing.T) {
	in := fixture(t, "go")
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	raw, _ := json.Marshal(in.Policy)
	signed := SignedPolicy{raw, ed25519.Sign(key, append([]byte(policyDomain), raw...))}
	if _, e := verifyPolicy(signed, pub, time.Now()); e != nil {
		t.Fatal(e)
	}
	signed.Signature = nil
	if _, e := verifyPolicy(signed, pub, time.Now()); !errors.Is(e, ErrPolicy) {
		t.Fatal(e)
	}
	base, _ := ProfileSHA256(in.Policy)
	in.Policy.Tools["/superso/bin/go"] = strings.Repeat("e", 64)
	changed, _ := ProfileSHA256(in.Policy)
	if base == changed {
		t.Fatal("tool drift not bound")
	}
	for _, e := range environment("go", "amd64") {
		if strings.HasPrefix(e, "GOPROXY=") && e != "GOPROXY=file:///workspace/cache/go-proxy" {
			t.Fatal(e)
		}
	}
}
func TestTamperedSourceTargetOrCacheFailsBeforeAnyCommand(t *testing.T) {
	for _, mode := range []string{"source-digest", "target-image", "manifest-digest", "cache-digest", "cache-extra", "cache-symlink", "template"} {
		t.Run(mode, func(t *testing.T) {
			language := "javascript"
			if mode == "template" {
				language = "go"
			}
			in := fixture(t, language)
			switch mode {
			case "source-digest":
				in.Source[0] ^= 1
			case "target-image":
				in.Request.ImageSHA256 = strings.Repeat("e", 64)
			case "manifest-digest":
				in.Request.SourceManifestSHA256 = strings.Repeat("f", 64)
			case "cache-digest":
				if e := os.Chmod(filepath.Join(in.CacheRoot, "inventory.json"), 0600); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(filepath.Join(in.CacheRoot, "inventory.json"), []byte(`{}`), 0400); e != nil {
					t.Fatal(e)
				}
			case "cache-extra":
				os.WriteFile(filepath.Join(in.CacheRoot, "unexpected"), []byte("x"), 0400)
			case "cache-symlink":
				os.Symlink("/outside", filepath.Join(in.CacheRoot, "linked"))
			case "template":
				in.Templates["go-main.go"] = []byte("untrusted template")
			}
			if _, e := build(context.Background(), in); e == nil {
				t.Fatal("tampering accepted")
			}
			if len(in.Executor.(*fakeExecutor).calls) != 0 {
				t.Fatal("executed before input/policy validation")
			}
		})
	}
}
func TestOfflineDependencyConstraintsRejectUnqualifiedSources(t *testing.T) {
	for _, mode := range []string{"npm-git", "npm-link", "python-url", "go-replace", "dart-git", "dart-hooks", "dart-ffi", "dart-override"} {
		t.Run(mode, func(t *testing.T) {
			language := "javascript"
			if strings.HasPrefix(mode, "python") {
				language = "python"
			}
			if strings.HasPrefix(mode, "go-") {
				language = "go"
			}
			if strings.HasPrefix(mode, "dart") {
				language = "dart"
			}
			in := fixture(t, language)
			files, e := artifact.ValidateZIP(in.Source)
			if e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "npm-git":
				files["package-lock.json"] = []byte(`{"lockfileVersion":3,"packages":{"node_modules/evil":{"version":"1","resolved":"git+https://example.invalid/x","integrity":"sha512-AAAA"}}}`)
			case "npm-link":
				files["package-lock.json"] = []byte(`{"lockfileVersion":3,"packages":{"node_modules/evil":{"version":"1","link":true}}}`)
			case "python-url":
				files["requirements.txt"] = []byte("--extra-index-url https://example.invalid/\n")
			case "go-replace":
				files["go.mod"] = append(files["go.mod"], []byte("replace example.invalid/x => /outside\n")...)
			case "dart-git":
				files["pubspec.yaml"] = append(files["pubspec.yaml"], []byte("dependencies:\n  x:\n    git: https://example.invalid/x\n")...)
			case "dart-hooks":
				files["hook/build.dart"] = []byte("void main() {}")
			case "dart-ffi":
				files["lib/native.dart"] = []byte("import 'dart:ffi';")
			case "dart-override":
				files["pubspec_overrides.yaml"] = []byte("dependency_overrides: {}")
			}
			in.Source = sourceZIP(t, files)
			in.Request.SourceSizeBytes = int64(len(in.Source))
			in.Request.SourceSHA256 = digest(in.Source)
			if _, e = build(context.Background(), in); e == nil {
				t.Fatal("unsupported offline dependency accepted")
			}
			if len(in.Executor.(*fakeExecutor).calls) != 0 {
				t.Fatal("unqualified command ran")
			}
		})
	}
}
func TestChangedLocksAndUnverifiedRuntimeFilesCannotSucceed(t *testing.T) {
	for _, mode := range []string{"lock-change", "symlink", "native-dependency", "missing-output"} {
		t.Run(mode, func(t *testing.T) {
			language := "javascript"
			if mode == "missing-output" {
				language = "typescript"
			}
			in := fixture(t, language)
			fake := in.Executor.(*fakeExecutor)
			fake.runStep = func(s Step, cwd string) error {
				if s.Name != "dependencies" {
					return nil
				}
				switch mode {
				case "lock-change":
					return os.WriteFile(filepath.Join(cwd, "package-lock.json"), []byte(`{}`), 0600)
				case "symlink":
					return os.Symlink("/outside", filepath.Join(in.Workspace, "output", "payload", "bad"))
				case "native-dependency":
					return exclusive(filepath.Join(in.Workspace, "output", "payload", "injected.so"), elfFixture(), 0400)
				}
				return nil
			}
			if _, e := build(context.Background(), in); e == nil {
				t.Fatal("invalid runtime payload accepted")
			}
		})
	}
}
func TestCanceledBuildDoesNotRunCommandsOrCreateOutput(t *testing.T) {
	in := fixture(t, "javascript")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := build(ctx, in); !errors.Is(e, ErrStep) {
		t.Fatal(e)
	}
	if len(in.Executor.(*fakeExecutor).calls) != 0 {
		t.Fatal("canceled build executed")
	}
	if _, e := os.Stat(filepath.Join(in.Workspace, "output")); !os.IsNotExist(e) {
		t.Fatal("canceled build mutated output", e)
	}
}
func TestGoGeneratorRejectsUnsafeModuleImports(t *testing.T) {
	for _, raw := range []string{"module \"example.invalid/x\"\n", "module example.invalid/x\nreplace x => /outside\n", "module example.invalid/x\nmodule other.invalid/y\n", "module example.invalid/../../x\n"} {
		if _, e := goModule([]byte(raw)); e == nil {
			t.Fatal("unsafe module", raw)
		}
	}
}
func TestTypeScriptChecksEmittedESMUnderExistingPackageBoundary(t *testing.T) {
	in := fixture(t, "typescript")
	fake := in.Executor.(*fakeExecutor)
	previous := fake.runStep
	saw := false
	fake.runStep = func(s Step, cwd string) error {
		if e := previous(s, cwd); e != nil {
			return e
		}
		if s.Name == "syntax" {
			saw = true
			b, e := os.ReadFile(filepath.Join(in.Workspace, "output", "payload", "app", "package.json"))
			if e != nil || !bytes.Contains(b, []byte(`"type":"module"`)) {
				return ErrArtifact
			}
			if strings.HasSuffix(s.Argv[len(s.Argv)-1], ".ts") {
				return ErrArtifact
			}
		}
		return nil
	}
	if _, e := build(context.Background(), in); e != nil || !saw {
		t.Fatal("emitted ESM boundary absent", e, saw)
	}
}
func TestOriginalSourceCannotChangeDuringDependencyResolution(t *testing.T) {
	in := fixture(t, "javascript")
	in.Executor.(*fakeExecutor).runStep = func(s Step, cwd string) error {
		if s.Name == "dependencies" {
			return os.WriteFile(filepath.Join(cwd, "handler.mjs"), []byte(`export const handler=()=>"changed"`), 0600)
		}
		return nil
	}
	if _, e := build(context.Background(), in); !errors.Is(e, ErrSource) {
		t.Fatal("immutable source changed", e)
	}
}
func TestGoInventoryCannotBeMissingOrUseAnotherMainModule(t *testing.T) {
	for _, raw := range []string{"", `{"Path":"example.invalid/other","Main":true}`, `{"Path":"example.invalid/fixture","Main":true}{"Path":"example.invalid/fixture","Main":true}`} {
		if _, e := goPackages([]byte(raw), "example.invalid/fixture"); !errors.Is(e, ErrDependency) {
			t.Fatal("unobserved module graph accepted", raw, e)
		}
	}
}
func TestPythonMultiHashLockPreservesCompleteAllowedSet(t *testing.T) {
	dir := t.TempDir()
	a := "--hash=sha256:" + strings.Repeat("a", 64)
	b := "--hash=sha256:" + strings.Repeat("b", 64)
	if e := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("fixture==1.0 "+b+" "+a+" "+b+"\n"), 0400); e != nil {
		t.Fatal(e)
	}
	packages, e := requirements(dir)
	if e != nil || len(packages) != 1 || packages[0].Integrity != a+" "+b {
		t.Fatal("allowed lock hashes discarded", packages, e)
	}
}

func TestBuilderArchivesBootInventory(t *testing.T) {
	for _, lang := range []string{"javascript", "typescript", "python", "go", "dart"} {
		t.Run(lang, func(t *testing.T) {
			in := fixture(t, lang)
			out, err := build(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			manifest, err := os.ReadFile(filepath.Join(in.Workspace, "output", "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(in.Workspace, "output", "artifact.zip"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "drive")
			if os.WriteFile(path, raw, 0600) != nil || artifact.SealDrive(path, manifest, out.ArtifactSHA256) != nil {
				t.Fatal("stage")
			}
			drive, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err = artifact.UnpackDrive(bytes.NewReader(drive), int64(len(drive)), root); err != nil {
				t.Fatal(err)
			}
			m, _ := artifact.ParseManifest(manifest)
			entry, err := root.ReadFile("manifest.json")
			if err != nil || string(entry) != `{"entry_point":`+quoted(m.EntryPoint)+"}" {
				t.Fatal("entry identity")
			}
		})
	}
}
