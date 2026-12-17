package runtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"path"
	"strings"
	"unicode/utf8"

	"superso.io/core/internal/modules/functions/artifact"
)

// SourceManifest is the public wire manifest; the runtime key is never an
// internal database UUID. Registry qualification must resolve it separately.
type SourceManifest struct {
	RuntimeID          string `json:"runtime_id"`
	EntryPoint         string `json:"entry_point"`
	DependencyManifest string `json:"dependency_manifest"`
	Lockfile           string `json:"lockfile"`
	Protocol           string `json:"protocol"`
}

type Profile struct {
	Language, Family, DependencyManifest, Lockfile, EntryExtension string
	Build                                                          [][]string
}

// Profiles are trusted fixed argument vectors, never tenant shell commands.
// Every step remains unavailable until qualified image/adapter digests exist.
func Profiles() map[string]Profile {
	return map[string]Profile{
		"javascript": {Language: "javascript", Family: "node", DependencyManifest: "package.json", Lockfile: "package-lock.json", EntryExtension: ".mjs", Build: [][]string{{"npm", "ci", "--ignore-scripts"}}},
		"typescript": {Language: "typescript", Family: "node", DependencyManifest: "package.json", Lockfile: "package-lock.json", EntryExtension: ".ts", Build: [][]string{{"npm", "ci", "--ignore-scripts"}, {"/superso/bin/tsc", "--project", "/superso/tsconfig.json"}}},
		"go":         {Language: "go", Family: "go", DependencyManifest: "go.mod", Lockfile: "go.sum", EntryExtension: ".go", Build: [][]string{{"go", "mod", "download"}, {"go", "mod", "verify"}, {"go", "build", "-trimpath", "-o", "/artifact/runner", "./cmd/runner"}}},
		"python":     {Language: "python", Family: "python", DependencyManifest: "requirements.txt", Lockfile: "requirements.txt", EntryExtension: ".py", Build: [][]string{{"python", "-I", "-m", "pip", "install", "--require-hashes", "--only-binary=:all:", "--target", "/artifact/deps", "-r", "requirements.txt"}}},
		"dart":       {Language: "dart", Family: "dart", DependencyManifest: "pubspec.yaml", Lockfile: "pubspec.lock", EntryExtension: ".dart", Build: [][]string{{"dart", "pub", "get", "--enforce-lockfile"}, {"dart", "compile", "exe", "bin/runner.dart", "-o", "/artifact/runner"}}},
	}
}

var ErrUnqualified = errors.New("qualified isolated functions supervisor unavailable")
var ErrSource = errors.New("source manifest does not match runtime profile")

// ValidateManifest checks only the declared static profile. It does not prove
// that files exist, dependencies resolve, or an execution image is qualified.
func ValidateManifest(manifest []byte, language, runtimeKey string) (SourceManifest, error) {
	var m SourceManifest
	if ValidateJSON(manifest, 1<<20) != nil {
		return m, ErrSource
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(manifest, &fields) != nil || len(fields) != 5 {
		return m, ErrSource
	}
	for _, key := range []string{"runtime_id", "entry_point", "dependency_manifest", "lockfile", "protocol"} {
		var value string
		if fields[key] == nil || bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) || json.Unmarshal(fields[key], &value) != nil || !utf8.ValidString(value) || strings.ContainsRune(value, 0) || utf8.RuneCountInString(value) > 200 {
			return m, ErrSource
		}
	}
	d := json.NewDecoder(strings.NewReader(string(manifest)))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil {
		return m, ErrSource
	}
	p, ok := Profiles()[language]
	if !ok || m.Protocol != Protocol || m.RuntimeID == "" || m.RuntimeID != runtimeKey || m.DependencyManifest != p.DependencyManifest || m.Lockfile != p.Lockfile || !artifact.SafePath(m.EntryPoint) || path.Ext(m.EntryPoint) != p.EntryExtension {
		return m, ErrSource
	}
	return m, nil
}

func ValidateSource(manifest []byte, files map[string][]byte, language, runtimeKey string) (SourceManifest, error) {
	m, err := ValidateManifest(manifest, language, runtimeKey)
	if err != nil {
		return m, err
	}
	for _, f := range []string{m.EntryPoint, m.DependencyManifest, m.Lockfile} {
		if _, ok := files[f]; !ok {
			return m, ErrSource
		}
	}
	// Hook/dependency content is inspected later inside the qualified builder;
	// this validation never imports source or invokes a package manager.
	return m, nil
}

// DisabledSupervisor is deliberately the sole locally available supervisor.
// A missing Linux/KVM qualification must never silently select host execution.
type DisabledSupervisor struct{}

func (DisabledSupervisor) Build() error   { return ErrUnqualified }
func (DisabledSupervisor) Execute() error { return ErrUnqualified }
