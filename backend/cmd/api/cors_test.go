package main

import (
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	mediaAPI "superso.io/core/internal/modules/media/api"
)

// preflight sends the CORS preflight a browser issues before a cross-origin
// request carrying custom headers, and returns the allowed headers.
func preflight(t *testing.T, method, path string, headers []string) (int, string) {
	t.Helper()
	app := fiber.New()
	app.Use(cors.New(corsConfig()))
	app.All("/*", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	req := httptest.NewRequest("OPTIONS", path, nil)
	req.Header.Set("Origin", "http://localhost:5174")
	req.Header.Set("Access-Control-Request-Method", method)
	req.Header.Set("Access-Control-Request-Headers", strings.Join(headers, ","))
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header.Get("Access-Control-Allow-Headers")
}

func allowed(list, header string) bool {
	for _, h := range strings.Split(list, ",") {
		if strings.EqualFold(strings.TrimSpace(h), header) {
			return true
		}
	}
	return false
}

// Regression for the physical-acceptance failure "microphone toggle:
// NETWORK_ERROR Load failed": the browser SDK sends X-Media-Participant-Token
// on participant self-service calls (PATCH …/media-state, POST …/leave,
// permission requests, speaker queue). The header was not in AllowHeaders, so
// every such browser request died in the CORS preflight and never reached the
// backend (backend.log showed only the Flutter client's PATCHes).
func TestCORSPreflightAllowsEverySDKHeader(t *testing.T) {
	sdkHeaders := []string{"Content-Type", "Authorization", "x-api-key", mediaAPI.ParticipantTokenHeader}
	for _, tc := range []struct{ method, path string }{
		{"PATCH", "/v1/media/sessions/s/participants/p/media-state"},
		{"POST", "/v1/media/sessions/s/participants/p/leave"},
		{"POST", "/v1/media/sessions/s/participants/p/request-camera"},
		{"DELETE", "/v1/media/sessions/s/speaker-queue/p"},
	} {
		status, allow := preflight(t, tc.method, tc.path, sdkHeaders)
		if status != fiber.StatusNoContent {
			t.Fatalf("%s %s preflight status %d", tc.method, tc.path, status)
		}
		for _, h := range sdkHeaders {
			if !allowed(allow, h) {
				t.Errorf("%s %s: preflight does not allow request header %q (Access-Control-Allow-Headers: %q)", tc.method, tc.path, h, allow)
			}
		}
	}
}

// Guards the whole class of bug: every custom "X-…" request header literal in
// either official SDK's source must be allowed by the CORS policy, so adding a
// header to an SDK without updating corsConfig fails here instead of in a
// browser. Skipped when the SDKs are not checked out next to the backend.
func TestCORSAllowsEveryCustomHeaderInTheSDKSources(t *testing.T) {
	headerLit := regexp.MustCompile(`['"]([Xx]-[A-Za-z0-9-]+)['"]`)
	found := map[string]string{}
	for _, root := range []string{"../../../supersosdk/src", "../../../superso_flutter_sdk/lib"} {
		if _, err := os.Stat(root); err != nil {
			t.Skipf("%s not present (backend-only checkout)", root)
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			// Management has a separate trusted-tooling transport and explicitly denies
			// browser Origin. Its privileged headers do not belong to runtime app CORS.
			if strings.Contains(filepath.ToSlash(path), "/src/management/") {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			if err != nil || d.IsDir() || !(strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".dart")) {
				return nil
			}
			src, _ := os.ReadFile(path)
			for _, m := range headerLit.FindAllStringSubmatch(string(src), -1) {
				found[strings.ToLower(m[1])] = path
			}
			return nil
		})
	}
	if len(found) == 0 {
		t.Fatal("no custom headers found in the SDK sources — scanner broken")
	}
	allow := corsConfig().AllowHeaders
	for h, where := range found {
		if !allowed(allow, h) {
			t.Errorf("SDK header %q (%s) is not in the CORS AllowHeaders", h, where)
		}
	}
}

func TestDashboardRulePreconditionsAreAllowedOnlyOnDashboardCORS(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(corsMiddleware())
	app.All("/*", func(c *fiber.Ctx) error { return c.SendStatus(204) })
	for _, item := range []struct {
		path, origin string
		status       int
		allowMatch   bool
		allowOrigin  string
	}{
		{"/api/v1/projects/fixture/database/rules", "http://localhost:5173", 204, true, "http://localhost:5173"},
		{"/api/v1/projects/fixture/database/rules", "https://untrusted.example", 204, false, ""},
		{"/v1/database/query", "https://customer.example", 204, false, "https://customer.example"},
		{"/v1/management/projects/fixture/database/rules", "https://superso.live", 403, false, ""},
	} {
		req := httptest.NewRequest("OPTIONS", item.path, nil)
		req.Header.Set("Origin", item.origin)
		req.Header.Set("Access-Control-Request-Method", "PUT")
		req.Header.Set("Access-Control-Request-Headers", "Authorization,Content-Type,If-Match")
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != item.status || res.Header.Get("Access-Control-Allow-Origin") != item.allowOrigin {
			t.Fatalf("CORS origin boundary failed for %s", item.path)
		}
		if item.allowMatch && !allowed(res.Header.Get("Access-Control-Allow-Headers"), "If-Match") {
			t.Fatal("dashboard browser cannot send resource CAS")
		}
		if strings.HasPrefix(item.path, "/v1/") && allowed(res.Header.Get("Access-Control-Allow-Headers"), "If-Match") {
			t.Fatal("dashboard-only header expanded SDK or management CORS")
		}
	}
}
