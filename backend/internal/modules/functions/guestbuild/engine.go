package guestbuild

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func build(ctx context.Context, in buildInput) (QuarantineResult, error) {
	var out QuarantineResult
	if ctx.Err() != nil {
		return out, ErrStep
	}
	if in.Executor == nil || in.Stdout == nil || in.Stderr == nil || validatePolicy(in.Policy) != nil {
		return out, ErrPolicy
	}
	raw, _ := json.Marshal(in.Request)
	r, e := fnruntime.DecodeBuildRequest(raw, time.Now())
	if e != nil {
		return out, ErrSource
	}
	p := in.Policy
	profile, e := ProfileSHA256(p)
	if e != nil || r.BuildProfileSHA256 != profile || r.RuntimeID != p.RuntimeID || r.Language != p.Language || r.ImageSHA256 != p.TargetRuntimeImageSHA256 || r.AdapterSHA256 != p.TargetAdapterSHA256 || r.BudgetSchema != p.BudgetSchema || time.Now().Before(p.NotBefore) || !p.ExpiresAt.After(r.DeadlineAt) {
		return out, ErrPolicy
	}
	if int64(len(in.Source)) != r.SourceSizeBytes || digest(in.Source) != r.SourceSHA256 {
		return out, ErrSource
	}
	files, e := artifact.ValidateZIP(in.Source)
	if e != nil {
		return out, ErrSource
	}
	manifest, e := fnruntime.ValidateManifest(files["manifest.json"], r.Language, r.RuntimeID)
	if e != nil {
		return out, ErrSource
	}
	canonical, _ := json.Marshal(manifest)
	if digest(canonical) != r.SourceManifestSHA256 || files[manifest.EntryPoint] == nil || files[manifest.DependencyManifest] == nil || files[manifest.Lockfile] == nil {
		return out, ErrSource
	}
	for _, name := range requiredTemplates(r.Language) {
		if digest(in.Templates[name]) != p.Templates[name] {
			return out, ErrPolicy
		}
	}
	if !filepath.IsAbs(in.Workspace) || !filepath.IsAbs(in.CacheRoot) {
		return out, ErrPolicy
	}
	source := filepath.Join(in.Workspace, "source")
	payload := filepath.Join(in.Workspace, "output", "payload")
	for _, name := range []string{"source", "output", "cache", "home", "platform.tsconfig.json"} {
		if _, e = os.Lstat(filepath.Join(in.Workspace, name)); !os.IsNotExist(e) {
			return out, ErrPolicy
		}
	}
	for _, name := range []string{"output/payload", "cache", "home"} {
		if e = os.MkdirAll(filepath.Join(in.Workspace, filepath.FromSlash(name)), 0700); e != nil {
			return out, e
		}
	}
	extracted, e := artifact.ExtractSource(in.Workspace, in.Source)
	if e != nil {
		return out, ErrSource
	}
	if e = os.Rename(extracted, source); e != nil {
		return out, e
	}
	if e = verifyAndCopyCache(in.CacheRoot, filepath.Join(in.Workspace, "cache"), p.CacheInventorySHA256); e != nil {
		return out, e
	}
	for _, name := range []string{"npm", "go-proxy", "go-sumdb", "gomod", "gobuild", "dart"} {
		if e = os.MkdirAll(filepath.Join(in.Workspace, "cache", name), 0700); e != nil {
			return out, e
		}
	}
	if e = beforeDependencies(source, r.Language); e != nil {
		return out, e
	}
	locks, e := readLock(source, manifest)
	if e != nil {
		return out, e
	}
	entry, e := generate(in, source, payload, manifest)
	if e != nil {
		return out, e
	}
	// Emitted .js must already have its ESM package boundary before node --check.
	if r.Language == "typescript" {
		b, e := readFile(filepath.Join(source, "package.json"), 1<<20)
		if e != nil {
			return out, ErrSource
		}
		if e = exclusive(filepath.Join(payload, "app", "package.json"), b, 0400); e != nil {
			return out, e
		}
	}
	ctx, cancel := context.WithDeadline(ctx, r.DeadlineAt)
	defer cancel()
	definitions, _ := steps(r.Language)
	observations := []StepObservation{}
	packages := []Package{}
	for _, definition := range definitions {
		if ctx.Err() != nil || !p.ExpiresAt.After(time.Now()) {
			return out, ErrStep
		}
		step := definition
		step.Argv = append([]string(nil), definition.Argv...)
		for i, a := range step.Argv {
			if a == "@SOURCE_ENTRY@" {
				step.Argv[i] = filepath.Join(source, filepath.FromSlash(manifest.EntryPoint))
			}
			if a == "@ARTIFACT_ENTRY@" {
				step.Argv[i] = filepath.Join(payload, filepath.FromSlash(entry))
			}
		}
		env := environment(r.Language, p.Arch)
		envRaw, _ := json.Marshal(env)
		started := time.Now().UTC()
		output, e := in.Executor.run(ctx, step, source, env, in.Stdout, in.Stderr)
		ended := time.Now().UTC()
		if e != nil || ctx.Err() != nil || len(output) > 1<<20 || ended.Before(started) {
			return out, ErrStep
		}
		captured := ""
		if step.Capture {
			captured = digest(output)
		}
		observations = append(observations, StepObservation{step.Name, step.Argv, digest(envRaw), p.Tools[step.Argv[0]], started, ended, 0, captured})
		if e = unchangedSource(source, files); e != nil {
			return out, e
		}
		if e = unchangedLocks(source, locks); e != nil {
			return out, e
		}
		if step.Name == "dependencies" {
			switch r.Language {
			case "javascript", "typescript":
				lock, e := nodeLock(source, r.Language)
				if e != nil {
					return out, e
				}
				packages, e = afterNode(source, lock)
				if e != nil {
					return out, e
				}
				dst := filepath.Join(payload, "node_modules")
				if r.Language == "typescript" {
					dst = filepath.Join(payload, "app", "node_modules")
				}
				if _, e = os.Stat(filepath.Join(source, "node_modules")); e == nil {
					if e = copyRuntimeTree(filepath.Join(source, "node_modules"), dst, func(s string) bool {
						for _, part := range strings.Split(s, "/") {
							if part == ".bin" {
								return true
							}
						}
						return filepath.Base(s) == ".package-lock.json"
					}); e != nil {
						return out, e
					}
				}
			case "python":
				packages, e = afterPython(source, payload)
				if e != nil {
					return out, e
				}
				if e = os.RemoveAll(filepath.Join(payload, "deps", "bin")); e != nil {
					return out, e
				}
			}
		}
		if step.Name == "inventory" {
			switch r.Language {
			case "go":
				var moduleRaw []byte
				moduleRaw, e = readFile(filepath.Join(source, "go.mod"), 1<<20)
				if e != nil {
					return out, e
				}
				var module string
				module, e = goModule(moduleRaw)
				if e != nil {
					return out, e
				}
				packages, e = goPackages(output, module)
			case "dart":
				packages, e = dartPackages(output, source, filepath.Join(in.Workspace, "cache", "dart"))
			}
			if e != nil {
				return out, e
			}
		}
	}
	if e = exclusive(filepath.Join(payload, "manifest.json"), []byte(`{"entry_point":`+quoted(entry)+`}`), 0400); e != nil {
		return out, e
	}
	if e = validateEntry(payload, entry, r.Language, p.Arch); e != nil {
		return out, e
	}
	if ctx.Err() != nil {
		return out, ErrStep
	}
	out, e = packageOutput(in, payload, entry, sortedPackages(packages), observations, locks)
	if ctx.Err() != nil {
		return QuarantineResult{}, ErrStep
	}
	return out, e
}
func quoted(s string) string { b, _ := json.Marshal(s); return string(b) }
