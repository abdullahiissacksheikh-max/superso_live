// Package buildpolicy contains pure offline build contracts and deterministic hashes.
// It imports no worker, guest, control-plane or executable implementation.
package buildpolicy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"time"
)

var ErrPolicy = errors.New("offline build policy mismatch")

const PolicySchema = "superso.functions.offline-build-policy/1"
const PolicySchemaV2 = "superso.functions.offline-build-policy/2"
const profileSchema = "superso.functions.offline-build-profile/1"
const BudgetV3 = "superso.functions.build-reservation/3"
const maxCacheBytes int64 = 512 << 20
const maxCacheFiles = 20000

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}

type Policy struct {
	BuildRootSHA256          string            `json:"build_root_sha256,omitempty"`
	Schema                   string            `json:"schema"`
	RuntimeID                string            `json:"runtime_id"`
	Language                 string            `json:"language"`
	OS                       string            `json:"os"`
	Arch                     string            `json:"arch"`
	BudgetSchema             string            `json:"budget_schema"`
	EnginePolicySHA256       string            `json:"engine_policy_sha256"`
	TargetRuntimeImageSHA256 string            `json:"target_runtime_image_sha256"`
	TargetAdapterSHA256      string            `json:"target_adapter_sha256"`
	BuilderSHA256            string            `json:"builder_sha256"`
	Tools                    map[string]string `json:"tools"`
	Templates                map[string]string `json:"templates"`
	CacheInventorySHA256     string            `json:"cache_inventory_sha256"`
	EvidenceSHA256           string            `json:"evidence_sha256"`
	NotBefore                time.Time         `json:"not_before"`
	ExpiresAt                time.Time         `json:"expires_at"`
}
type Step struct {
	Name    string   `json:"name"`
	Argv    []string `json:"argv"`
	Capture bool     `json:"capture"`
}

func Steps(language string) ([]Step, error) {
	switch language {
	case "javascript":
		return []Step{{"dependencies", []string{"/superso/bin/npm", "ci", "--offline", "--ignore-scripts", "--omit=dev", "--no-audit", "--no-fund", "--cache=/workspace/cache/npm", "--registry=https://registry.npmjs.org"}, false}, {"syntax", []string{"/superso/bin/node", "--check", "@SOURCE_ENTRY@"}, false}}, nil
	case "typescript":
		return []Step{{"dependencies", []string{"/superso/bin/npm", "ci", "--offline", "--ignore-scripts", "--omit=dev", "--no-audit", "--no-fund", "--cache=/workspace/cache/npm", "--registry=https://registry.npmjs.org"}, false}, {"compile", []string{"/superso/bin/tsc", "--project", "/workspace/platform.tsconfig.json"}, false}, {"syntax", []string{"/superso/bin/node", "--check", "@ARTIFACT_ENTRY@"}, false}}, nil
	case "python":
		return []Step{{"dependencies", []string{"/superso/bin/python", "-I", "-m", "pip", "install", "--no-index", "--find-links=/superso/cache/wheels", "--no-cache-dir", "--no-compile", "--require-hashes", "--only-binary=:all:", "--target=/workspace/output/payload/deps", "-r", "requirements.txt"}, false}, {"syntax", []string{"/superso/bin/python", "-I", "-m", "py_compile", "@SOURCE_ENTRY@"}, false}}, nil
	case "go":
		return []Step{{"dependencies", []string{"/superso/bin/go", "mod", "download"}, false}, {"integrity", []string{"/superso/bin/go", "mod", "verify"}, false}, {"inventory", []string{"/superso/bin/go", "list", "-m", "-json", "all"}, true}, {"compile", []string{"/superso/bin/go", "build", "-trimpath", "-buildvcs=false", "-o", "/workspace/output/payload/runner", "./cmd/runner"}, false}}, nil
	case "dart":
		return []Step{{"dependencies", []string{"/superso/bin/dart", "pub", "get", "--offline", "--enforce-lockfile"}, false}, {"inventory", []string{"/superso/bin/dart", "pub", "deps", "--json"}, true}, {"compile", []string{"/superso/bin/dart", "compile", "exe", "bin/superso_runner.dart", "-o", "/workspace/output/payload/runner"}, false}}, nil
	}
	return nil, ErrPolicy
}
func Environment(language, arch string) []string {
	out := []string{"PATH=/superso/bin:/usr/bin:/bin", "HOME=/workspace/home", "TMPDIR=/tmp", "LANG=C.UTF-8", "CI=true", "NODE_OPTIONS=", "npm_config_userconfig=/dev/null", "npm_config_globalconfig=/dev/null", "PYTHONNOUSERSITE=1", "PIP_CONFIG_FILE=/dev/null", "PIP_DISABLE_PIP_VERSION_CHECK=1", "GOENV=off", "GOWORK=off", "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOOS=linux", "GOARCH=" + arch, "GOROOT=/superso/go", "GOPROXY=file:///workspace/cache/go-proxy", "GOSUMDB=sum.golang.org file:///workspace/cache/go-sumdb", "GOPATH=/workspace/gopath", "GOPRIVATE=", "GONOPROXY=", "GONOSUMDB=", "GOMODCACHE=/workspace/cache/gomod", "GOCACHE=/workspace/cache/gobuild", "GOFLAGS=-mod=readonly", "PUB_CACHE=/workspace/cache/dart", "DART_DISABLE_ANALYTICS=1", "PUB_ENVIRONMENT=superso.functions"}
	sort.Strings(out)
	return out
}

// PolicySHA256 describes this NEW offline engine. It is not the historical
// buildplane.ProfileSHA256. Exact binaries/templates/cache enter ProfileSHA256.
func PolicySHA256(language, arch string) (string, error) {
	s, e := Steps(language)
	if e != nil || (arch != "amd64" && arch != "arm64") {
		return "", ErrPolicy
	}
	b, _ := json.Marshal(struct {
		Schema                    string
		Steps                     []Step
		Environment               []string
		Generators, Layout, Cache string
		MaxCacheBytes             int64
		MaxCacheFiles             int
	}{PolicySchema, s, Environment(language, arch), "superso.functions.generators/1", "payload+sidecar-manifest;zip-store-fixed-1980;max100MiB/2000", "readonly-image-inventory;fresh-copy;no-network", maxCacheBytes, maxCacheFiles})
	return digest(b), nil
}

// ProfileSHA256 binds exact operator-provisioned binaries/templates/cache and
// target runtime. Native admission must adopt this explicit new profile before
// requesting this engine. Legacy profile hashes cannot be reinterpreted here.
func ProfileSHA256(p Policy) (string, error) {
	engine, e := PolicySHA256(p.Language, p.Arch)
	if e != nil || engine != p.EnginePolicySHA256 {
		return "", ErrPolicy
	}
	if p.Schema == PolicySchemaV2 {
		if Validate(p) != nil {
			return "", ErrPolicy
		}
		b, _ := json.Marshal(struct {
			Schema    string
			Policy    Policy
			Resources Resources
		}{"superso.functions.offline-build-profile/2", identity(p), CurrentResources()})
		return digest(b), nil
	}
	if p.Schema != PolicySchema {
		return "", ErrPolicy
	}
	b, _ := json.Marshal(struct {
		Schema, Runtime, Language, OS, Arch, Budget, Engine, RuntimeImage, Adapter, Builder, Cache string
		Tools, Templates                                                                           map[string]string
	}{profileSchema, p.RuntimeID, p.Language, p.OS, p.Arch, p.BudgetSchema, engine, p.TargetRuntimeImageSHA256, p.TargetAdapterSHA256, p.BuilderSHA256, p.CacheInventorySHA256, p.Tools, p.Templates})
	return digest(b), nil
}
func RequiredTemplates(language string) []string {
	switch language {
	case "go":
		return []string{"go-main.go"}
	case "dart":
		return []string{"dart-main.dart", "dart-function-context.dart"}
	}
	return []string{}
}
func Validate(p Policy) error {
	if p.Tools == nil || p.Templates == nil || (p.Schema != PolicySchema && p.Schema != PolicySchemaV2) || p.RuntimeID == "" || p.OS != "linux" || (p.Arch != "amd64" && p.Arch != "arm64") || ((p.Schema == PolicySchema && (p.BudgetSchema != "superso.functions.build-reservation/2" || p.BuildRootSHA256 != "")) || (p.Schema == PolicySchemaV2 && (p.BudgetSchema != BudgetV3 || !validDigest(p.BuildRootSHA256)))) || !validDigest(p.BuilderSHA256) || !validDigest(p.TargetRuntimeImageSHA256) || !validDigest(p.TargetAdapterSHA256) || !validDigest(p.CacheInventorySHA256) || !validDigest(p.EvidenceSHA256) {
		return ErrPolicy
	}
	policy, e := PolicySHA256(p.Language, p.Arch)
	if e != nil || policy != p.EnginePolicySHA256 {
		return ErrPolicy
	}
	s, _ := Steps(p.Language)
	needed := map[string]bool{}
	for _, v := range s {
		needed[v.Argv[0]] = true
	}
	if len(p.Tools) != len(needed) || len(p.Templates) != len(RequiredTemplates(p.Language)) {
		return ErrPolicy
	}
	for tool := range needed {
		if !validDigest(p.Tools[tool]) {
			return ErrPolicy
		}
	}
	for _, name := range RequiredTemplates(p.Language) {
		if !validDigest(p.Templates[name]) {
			return ErrPolicy
		}
	}
	return nil
}

// Resources are part of the explicit /2 composite profile, never worker-selected.
type Resources struct {
	MemoryMiB, CPUMillis, PIDs, TmpMiB, ScratchMiB, DeadlineSeconds int
	ArtifactBytes, LogBytes, StorageBytes                           int64
}

func CurrentResources() Resources {
	return Resources{1024, 1000, 128, 64, 1024, 300, 100 << 20, 1 << 20, 101 << 20}
}
func identity(p Policy) Policy {
	p.EvidenceSHA256 = ""
	p.NotBefore = time.Time{}
	p.ExpiresAt = time.Time{}
	return p
}
func Clone(p Policy) Policy {
	var tools map[string]string
	if p.Tools != nil {
		tools = map[string]string{}
	}
	for k, v := range p.Tools {
		tools[k] = v
	}
	p.Tools = tools
	var templates map[string]string
	if p.Templates != nil {
		templates = map[string]string{}
	}
	for k, v := range p.Templates {
		templates[k] = v
	}
	p.Templates = templates
	return p
}

// CompositeProfileSHA256 is explicit terminology for the complete immutable profile.
func CompositeProfileSHA256(p Policy) (string, error) { return ProfileSHA256(p) }
