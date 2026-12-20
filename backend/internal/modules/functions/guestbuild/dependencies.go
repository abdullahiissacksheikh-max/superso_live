package guestbuild

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

type npmRecord struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Resolved  string `json:"resolved"`
	Integrity string `json:"integrity"`
	Link      bool   `json:"link"`
	Dev       bool   `json:"dev"`
	Optional  bool   `json:"optional"`
}
type npmLock struct {
	LockfileVersion int                  `json:"lockfileVersion"`
	Packages        map[string]npmRecord `json:"packages"`
}

func nodeLock(source, language string) (npmLock, error) {
	var lock npmLock
	b, e := readFile(filepath.Join(source, "package-lock.json"), 2<<20)
	if e != nil || fnruntime.ValidateJSON(b, 2<<20) != nil || json.Unmarshal(b, &lock) != nil || lock.LockfileVersion != 3 || lock.Packages == nil || len(lock.Packages) > 2000 {
		return lock, ErrDependency
	}
	pkg, e := readFile(filepath.Join(source, "package.json"), 1<<20)
	var p map[string]json.RawMessage
	if e != nil || fnruntime.ValidateJSON(pkg, 1<<20) != nil || json.Unmarshal(pkg, &p) != nil {
		return lock, ErrSource
	}
	if language == "typescript" && string(p["type"]) != `"module"` {
		return lock, ErrSource
	}
	for name, r := range lock.Packages {
		if name == "" {
			continue
		}
		u, e := url.Parse(r.Resolved)
		if !strings.HasPrefix(name, "node_modules/") || r.Link || r.Version == "" || e != nil || u.Scheme != "https" || u.Host != "registry.npmjs.org" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !validSRI(r.Integrity) {
			return lock, ErrDependency
		}
	}
	return lock, nil
}

var requirement = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)==([A-Za-z0-9][A-Za-z0-9._+!-]*)([ \t]+--hash=sha256:[a-f0-9]{64})+$`)

func requirements(source string) ([]Package, error) {
	b, e := readFile(filepath.Join(source, "requirements.txt"), 1<<20)
	if e != nil {
		return nil, ErrDependency
	}
	lines := strings.ReplaceAll(string(b), "\\\r\n", " ")
	lines = strings.ReplaceAll(lines, "\\\n", " ")
	out := []Package{}
	seen := map[string]bool{}
	for _, line := range strings.Split(lines, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := requirement.FindStringSubmatch(line)
		if len(m) != 4 {
			return nil, ErrDependency
		}
		name := strings.ToLower(strings.ReplaceAll(m[1], "_", "-"))
		if seen[name] {
			return nil, ErrDependency
		}
		seen[name] = true
		hashes := strings.Fields(line)[1:]
		sort.Strings(hashes)
		unique := hashes[:0]
		for _, hash := range hashes {
			if len(unique) == 0 || unique[len(unique)-1] != hash {
				unique = append(unique, hash)
			}
		}
		out = append(out, Package{name, m[2], strings.Join(unique, " "), "pypi", "NOASSERTION"})
	}
	return out, nil
}
func yamlTree(raw []byte) (*yaml.Node, error) {
	if len(raw) > 2<<20 {
		return nil, ErrDependency
	}
	var n yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if dec.Decode(&n) != nil {
		return nil, ErrDependency
	}
	var tail yaml.Node
	if dec.Decode(&tail) != io.EOF {
		return nil, ErrDependency
	}
	var walk func(*yaml.Node, int) bool
	walk = func(n *yaml.Node, depth int) bool {
		if depth > 32 || n.Kind == yaml.AliasNode || n.Anchor != "" {
			return false
		}
		if n.Kind == yaml.MappingNode {
			seen := map[string]bool{}
			for i := 0; i < len(n.Content); i += 2 {
				if n.Content[i].Kind != yaml.ScalarNode || seen[n.Content[i].Value] {
					return false
				}
				seen[n.Content[i].Value] = true
			}
		}
		for _, c := range n.Content {
			if !walk(c, depth+1) {
				return false
			}
		}
		return true
	}
	if !walk(&n, 0) {
		return nil, ErrDependency
	}
	return &n, nil
}
func noDartHooks(root string) error {
	return filepath.WalkDir(root, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrDependency
		}
		rel, _ := filepath.Rel(root, name)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".dart_tool" {
				return filepath.SkipDir
			}
			if rel == "hook" || rel == "hooks" {
				return ErrDependency
			}
			return nil
		}
		if filepath.Base(name) == "pubspec.yaml" {
			b, e := readFile(name, 1<<20)
			if e != nil {
				return ErrDependency
			}
			n, e := yamlTree(b)
			if e != nil {
				return e
			}
			var denied func(*yaml.Node) bool
			denied = func(n *yaml.Node) bool {
				for _, k := range []string{"flutter", "hooks", "native_assets", "dependency_overrides"} {
					if n.Kind == yaml.ScalarNode && n.Value == k {
						return true
					}
				}
				for _, c := range n.Content {
					if denied(c) {
						return true
					}
				}
				return false
			}
			if denied(n) || hostedDartSpec(n) != nil {
				return ErrDependency
			}
		}
		if strings.HasSuffix(name, ".dart") {
			b, e := readFile(name, 1<<20)
			if e != nil || bytes.Contains(b, []byte("dart:ffi")) {
				return ErrDependency
			}
		}
		return nil
	})
}
func beforeDependencies(source, language string) error {
	if e := filepath.WalkDir(source, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if filepath.Base(name) == ".npmrc" || filepath.Base(name) == ".git" || filepath.Base(name) == "pubspec_overrides.yaml" {
			return ErrSource
		}
		if d.IsDir() && (name == filepath.Join(source, "node_modules") || name == filepath.Join(source, ".dart_tool") || (language == "python" && name == filepath.Join(source, "deps"))) {
			return ErrSource
		}
		return nil
	}); e != nil {
		return e
	}
	switch language {
	case "javascript", "typescript":
		_, e := nodeLock(source, language)
		return e
	case "python":
		_, e := requirements(source)
		return e
	case "go":
		raw, e := readFile(filepath.Join(source, "go.mod"), 1<<20)
		if e != nil {
			return ErrSource
		}
		_, e = goModule(raw)
		return e
	case "dart":
		if e := noDartHooks(source); e != nil {
			return e
		}
		raw, e := readFile(filepath.Join(source, "pubspec.lock"), 2<<20)
		if e != nil {
			return ErrDependency
		}
		return hostedDartLock(raw)
	}
	return ErrSource
}
func npmModuleDirectory(name string) bool {
	parts := strings.Split(name, "/")
	last := -1
	for i, p := range parts {
		if p == "node_modules" {
			last = i
		}
	}
	if last < 0 || last+1 >= len(parts) {
		return false
	}
	needed := last + 2
	if strings.HasPrefix(parts[last+1], "@") {
		needed++
	}
	return len(parts) == needed
}
func afterNode(source string, lock npmLock) ([]Package, error) {
	out := []Package{}
	installed := map[string]bool{}
	root := filepath.Join(source, "node_modules")
	if _, e := os.Stat(root); os.IsNotExist(e) {
		for name, r := range lock.Packages {
			if name != "" && !r.Dev && !r.Optional {
				return nil, ErrDependency
			}
		}
		return out, nil
	}
	e := filepath.WalkDir(root, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(source, name)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if filepath.Base(name) == ".bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrDependency
		}
		if filepath.Base(name) != "package.json" {
			return nil
		}
		module := filepath.ToSlash(filepath.Dir(rel))
		if !npmModuleDirectory(module) {
			return nil
		}
		r, ok := lock.Packages[module]
		if !ok {
			return ErrDependency
		}
		raw, e := readFile(name, 1<<20)
		var p struct {
			Name, Version string
			License       json.RawMessage
		}
		if e != nil || json.Unmarshal(raw, &p) != nil || p.Name == "" || p.Version != r.Version {
			return ErrDependency
		}
		installed[module] = true
		license := "NOASSERTION"
		var value string
		if json.Unmarshal(p.License, &value) == nil && value != "" && len(value) <= 256 && !strings.ContainsAny(value, "\r\n\x00") {
			license = value
		}
		out = append(out, Package{p.Name, p.Version, r.Integrity, "npm", license})
		return nil
	})
	if e != nil {
		return nil, e
	}
	for name, r := range lock.Packages {
		if name != "" && !r.Dev && !r.Optional && !installed[name] {
			return nil, ErrDependency
		}
	}
	return out, nil
}
func afterPython(source, payload string) ([]Package, error) {
	req, e := requirements(source)
	if e != nil {
		return nil, e
	}
	installed := map[string]string{}
	root := filepath.Join(payload, "deps")
	if _, e := os.Stat(root); os.IsNotExist(e) && len(req) == 0 {
		return []Package{}, nil
	}
	e = filepath.WalkDir(root, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrDependency
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(name) != "METADATA" || !strings.HasSuffix(filepath.Base(filepath.Dir(name)), ".dist-info") {
			return nil
		}
		b, e := readFile(name, 1<<20)
		if e != nil {
			return e
		}
		pn, pv := "", ""
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "Name: ") {
				pn = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(line[6:]), "_", "-"))
			}
			if strings.HasPrefix(line, "Version: ") {
				pv = strings.TrimSpace(line[9:])
			}
		}
		if pn == "" || pv == "" {
			return ErrDependency
		}
		if _, exists := installed[pn]; exists {
			return ErrDependency
		}
		installed[pn] = pv
		return nil
	})
	if e != nil {
		return nil, e
	}
	if len(installed) != len(req) {
		return nil, ErrDependency
	}
	for _, p := range req {
		if installed[p.Name] != p.Version {
			return nil, ErrDependency
		}
	}
	return req, nil
}
func goPackages(raw []byte, expected string) ([]Package, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	out := []Package{}
	seen := map[string]bool{}
	main := 0
	for {
		var p struct {
			Path, Version, Sum string
			Main               bool
			Replace            any
		}
		e := d.Decode(&p)
		if e == io.EOF {
			break
		}
		if e != nil || p.Path == "" || p.Replace != nil || seen[p.Path] {
			return nil, ErrDependency
		}
		seen[p.Path] = true
		if p.Main {
			if p.Path != expected {
				return nil, ErrDependency
			}
			main++
			continue
		}
		if p.Version == "" || !strings.HasPrefix(p.Sum, "h1:") {
			return nil, ErrDependency
		}
		out = append(out, Package{p.Path, p.Version, p.Sum, "gomod", "NOASSERTION"})
		if len(out) > 2000 {
			return nil, ErrDependency
		}
	}
	if main != 1 {
		return nil, ErrDependency
	}
	return out, nil
}
func dartPackages(raw []byte, source, cache string) ([]Package, error) {
	var deps struct {
		Packages []struct{ Name, Version, Kind string }
	}
	if json.Unmarshal(raw, &deps) != nil || deps.Packages == nil {
		return nil, ErrDependency
	}
	pubRaw, e := readFile(filepath.Join(source, "pubspec.yaml"), 1<<20)
	if e != nil {
		return nil, e
	}
	pub, e := yamlTree(pubRaw)
	if e != nil {
		return nil, e
	}
	name := yamlMapping(pub, "name")
	if name == nil || name.Value == "" {
		return nil, ErrDependency
	}
	lockRaw, e := readFile(filepath.Join(source, "pubspec.lock"), 2<<20)
	if e != nil || hostedDartLock(lockRaw) != nil {
		return nil, ErrDependency
	}
	lock, _ := yamlTree(lockRaw)
	entries := yamlMapping(lock, "packages")
	locked := map[string]Package{}
	for i := 0; i < len(entries.Content); i += 2 {
		n := entries.Content[i].Value
		v := yamlMapping(entries.Content[i+1], "version")
		description := yamlMapping(entries.Content[i+1], "description")
		sha := yamlMapping(description, "sha256")
		if v == nil || v.Value == "" || sha == nil {
			return nil, ErrDependency
		}
		locked[n] = Package{n, v.Value, "sha256:" + sha.Value, "pub", "NOASSERTION"}
	}
	config, e := readFile(filepath.Join(source, ".dart_tool", "package_config.json"), 2<<20)
	if e != nil {
		return nil, ErrDependency
	}
	var c struct {
		Packages []struct {
			Name    string `json:"name"`
			RootURI string `json:"rootUri"`
		}
	}
	if json.Unmarshal(config, &c) != nil || c.Packages == nil {
		return nil, ErrDependency
	}
	configSeen := map[string]bool{}
	for _, p := range c.Packages {
		if p.Name == "" || configSeen[p.Name] {
			return nil, ErrDependency
		}
		configSeen[p.Name] = true
		u, e := url.Parse(p.RootURI)
		if e != nil || (u.Scheme != "" && u.Scheme != "file") || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
			return nil, ErrDependency
		}
		location := u.Path
		if !filepath.IsAbs(location) {
			location = filepath.Join(source, ".dart_tool", location)
		}
		location = filepath.Clean(location)
		if p.Name == name.Value {
			if location != source {
				return nil, ErrDependency
			}
		} else {
			if _, ok := locked[p.Name]; !ok || !strings.HasPrefix(location, cache+string(os.PathSeparator)) {
				return nil, ErrDependency
			}
		}
		if noDartHooks(location) != nil {
			return nil, ErrDependency
		}
	}
	out := []Package{}
	seen := map[string]bool{}
	root := 0
	for _, p := range deps.Packages {
		if p.Name == "" || seen[p.Name] || !configSeen[p.Name] {
			return nil, ErrDependency
		}
		seen[p.Name] = true
		if p.Kind == "root" {
			if p.Name != name.Value {
				return nil, ErrDependency
			}
			root++
			continue
		}
		expect, ok := locked[p.Name]
		if !ok || expect.Version != p.Version {
			return nil, ErrDependency
		}
		out = append(out, expect)
	}
	if root != 1 || len(out) != len(locked) || len(configSeen) != len(locked)+1 {
		return nil, ErrDependency
	}
	return out, nil
}
func sortedPackages(v []Package) []Package {
	sort.Slice(v, func(i, j int) bool {
		if v[i].Ecosystem == v[j].Ecosystem {
			return v[i].Name < v[j].Name
		}
		return v[i].Ecosystem < v[j].Ecosystem
	})
	return v
}

func validSRI(s string) bool {
	prefix, size := "sha512-", 64
	if strings.HasPrefix(s, "sha256-") {
		prefix, size = "sha256-", 32
	}
	if !strings.HasPrefix(s, prefix) {
		return false
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, prefix))
	return e == nil && len(b) == size
}

func yamlMapping(n *yaml.Node, key string) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}
	if n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
func hostedDartSpec(n *yaml.Node) error {
	for _, group := range []string{"dependencies", "dev_dependencies"} {
		deps := yamlMapping(n, group)
		if deps == nil {
			continue
		}
		if deps.Kind != yaml.MappingNode {
			return ErrDependency
		}
		for i := 1; i < len(deps.Content); i += 2 {
			v := deps.Content[i]
			if v.Kind == yaml.ScalarNode {
				continue
			}
			if v.Kind != yaml.MappingNode {
				return ErrDependency
			}
			for j := 0; j < len(v.Content); j += 2 {
				k := v.Content[j].Value
				if k != "version" && k != "hosted" {
					return ErrDependency
				}
				if k == "hosted" {
					host := v.Content[j+1]
					u := "https://pub.dev"
					if host.Kind == yaml.ScalarNode {
						u = host.Value
					} else if h := yamlMapping(host, "url"); h != nil {
						u = h.Value
					}
					if u != "https://pub.dev" {
						return ErrDependency
					}
				}
			}
		}
	}
	return nil
}
func hostedDartLock(raw []byte) error {
	n, e := yamlTree(raw)
	if e != nil {
		return e
	}
	packages := yamlMapping(n, "packages")
	if packages == nil || packages.Kind != yaml.MappingNode {
		return ErrDependency
	}
	for i := 1; i < len(packages.Content); i += 2 {
		p := packages.Content[i]
		source := yamlMapping(p, "source")
		description := yamlMapping(p, "description")
		if source == nil || source.Value != "hosted" || description == nil {
			return ErrDependency
		}
		url := yamlMapping(description, "url")
		sha := yamlMapping(description, "sha256")
		if url == nil || url.Value != "https://pub.dev" || sha == nil || !validDigest(sha.Value) {
			return ErrDependency
		}
	}
	return nil
}
