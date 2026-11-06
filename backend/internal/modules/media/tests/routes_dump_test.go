package tests

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// goldenRoutes is the committed Media route inventory. The JS SDK contract
// test reads it to prove every SDK method maps to a registered route and
// every SDK route is reachable from the SDK; the API matrix is built from it.
var goldenRoutes = filepath.Join("..", "..", "..", "..", "..", "docs", "internal", "media-routes.txt")

// TestRouteInventory asserts there are no duplicate Media routes and that the
// registered routes equal the committed inventory (MEDIA_ROUTES_UPDATE=1
// rewrites it).
func TestRouteInventory(t *testing.T) {
	e := getEnv(t)
	seen := map[string]bool{}
	var lines []string
	for _, r := range e.app.GetRoutes(true) {
		if !strings.Contains(r.Path, "/media") || r.Method == "HEAD" {
			continue
		}
		k := r.Method + " " + r.Path
		if seen[k] {
			t.Errorf("duplicate route %s", k)
		}
		seen[k] = true
		lines = append(lines, k)
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"
	if os.Getenv("MEDIA_ROUTES_UPDATE") == "1" {
		if err := os.WriteFile(goldenRoutes, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(goldenRoutes)
	if err != nil {
		t.Fatalf("read %s: %v (run with MEDIA_ROUTES_UPDATE=1)", goldenRoutes, err)
	}
	if string(want) != got {
		t.Fatalf("registered Media routes differ from %s — update it (MEDIA_ROUTES_UPDATE=1) together with docs/media.md and the SDKs", goldenRoutes)
	}
	t.Logf("%d media routes", len(lines))
}
