package guestbuild

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

var moduleLine = regexp.MustCompile(`^module[ \t]+([a-zA-Z0-9][a-zA-Z0-9._~/-]*)$`)

func goModule(raw []byte) (string, error) {
	if len(raw) > 1<<20 {
		return "", ErrSource
	}
	name := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "replace") {
			return "", ErrSource
		}
		if strings.HasPrefix(line, "module") {
			m := moduleLine.FindStringSubmatch(line)
			if len(m) != 2 || name != "" || strings.Contains(m[1], "..") || strings.HasSuffix(m[1], "/") {
				return "", ErrSource
			}
			name = m[1]
		}
	}
	if name == "" {
		return "", ErrSource
	}
	return name, nil
}
func generate(in buildInput, source, payload string, manifest fnruntime.SourceManifest) (string, error) {
	switch in.Request.Language {
	case "javascript":
		if e := copyRuntimeTree(source, payload, skipSource); e != nil {
			return "", e
		}
		return manifest.EntryPoint, nil
	case "typescript":
		config := map[string]any{"compilerOptions": map[string]any{"target": "ES2022", "module": "NodeNext", "moduleResolution": "NodeNext", "strict": true, "noEmitOnError": true, "declaration": false, "sourceMap": false, "rootDir": "/workspace/source", "outDir": "/workspace/output/payload/app", "types": []string{}}, "files": []string{"/workspace/source/" + manifest.EntryPoint}}
		b, _ := json.Marshal(config)
		if e := exclusive(filepath.Join(in.Workspace, "platform.tsconfig.json"), b, 0400); e != nil {
			return "", e
		}
		return "app/" + strings.TrimSuffix(manifest.EntryPoint, ".ts") + ".js", nil
	case "python":
		if e := copyRuntimeTree(source, payload, skipSource); e != nil {
			return "", e
		}
		return manifest.EntryPoint, nil
	case "go":
		raw, e := readFile(filepath.Join(source, "go.mod"), 1<<20)
		if e != nil {
			return "", ErrSource
		}
		module, e := goModule(raw)
		if e != nil {
			return "", e
		}
		entry, e := parser.ParseFile(token.NewFileSet(), filepath.Join(source, manifest.EntryPoint), nil, parser.PackageClauseOnly)
		if e != nil || entry.Name.Name != "function" || path.Dir(manifest.EntryPoint) == "." {
			return "", ErrSource
		}
		tmpl := string(in.Templates["go-main.go"])
		needle := `"superso.functions/guest/function"`
		if strings.Count(tmpl, needle) != 1 {
			return "", ErrPolicy
		}
		tmpl = strings.Replace(tmpl, needle, strconv.Quote(module+"/"+path.Dir(manifest.EntryPoint)), 1)
		if e = exclusive(filepath.Join(source, "cmd", "runner", "main.go"), []byte(tmpl), 0400); e != nil {
			return "", ErrSource
		}
		return "runner", nil
	case "dart":
		// Initial contract uses the canonical Dart source layout. Additional entry
		// layouts require a separately qualified relative-import generator.
		if manifest.EntryPoint != "lib/handler.dart" {
			return "", ErrSource
		}
		tmpl := in.Templates["dart-main.dart"]
		if len(tmpl) == 0 || len(in.Templates["dart-function-context.dart"]) == 0 {
			return "", ErrPolicy
		}
		if e := exclusive(filepath.Join(source, "lib", "function_context.dart"), in.Templates["dart-function-context.dart"], 0400); e != nil {
			return "", ErrSource
		}
		if e := exclusive(filepath.Join(source, "bin", "superso_runner.dart"), tmpl, 0400); e != nil {
			return "", ErrSource
		}
		return "runner", nil
	}
	return "", ErrSource
}
func readLock(source string, m fnruntime.SourceManifest) (map[string]string, error) {
	out := map[string]string{}
	for _, name := range []string{m.DependencyManifest, m.Lockfile} {
		raw, e := readFile(filepath.Join(source, filepath.FromSlash(name)), 2<<20)
		if e != nil {
			return nil, ErrSource
		}
		out[name] = digest(raw)
	}
	return out, nil
}
func unchangedLocks(source string, before map[string]string) error {
	for name, sha := range before {
		// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
		b, e := os.ReadFile(filepath.Join(source, filepath.FromSlash(name)))
		if e != nil || digest(b) != sha {
			return ErrSource
		}
	}
	return nil
}

func unchangedSource(source string, files map[string][]byte) error {
	for name, before := range files {
		now, e := readFile(filepath.Join(source, filepath.FromSlash(name)), 50<<20)
		if e != nil || digest(now) != digest(before) {
			return ErrSource
		}
	}
	return nil
}
