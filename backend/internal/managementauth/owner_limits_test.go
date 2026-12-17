package managementauth

import (
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestOwnerRateLimitRejectsUnverifiedOrMismatchedLocals(t *testing.T) {
	s, p, actor, _ := authFixture(t)
	for _, mode := range []string{"missing", "session-only", "wrong-project", "negative-version"} {
		t.Run(mode, func(t *testing.T) {
			called := false
			app := fiber.New(fiber.Config{DisableStartupMessage: true})
			app.Use(func(c *fiber.Ctx) error {
				if mode != "missing" {
					c.Locals("admin_id", actor)
					c.Locals("admin_session_version", int64(1))
				}
				if mode == "wrong-project" {
					c.Locals("management_owner_project", uuid.New())
				}
				if mode == "negative-version" {
					c.Locals("management_owner_project", p)
					c.Locals("admin_session_version", int64(-1))
				}
				return c.Next()
			})
			app.Post("/projects/:projectId/probe", s.OwnerRateLimit(true), func(c *fiber.Ctx) error { called = true; return c.SendStatus(200) })
			res, e := app.Test(httptest.NewRequest("POST", "/projects/"+p.String()+"/probe", nil))
			if e != nil {
				t.Fatal(e)
			}
			res.Body.Close()
			if res.StatusCode != 401 || called {
				t.Fatal("unverified owner bypassed middleware ordering guard")
			}
		})
	}
	var count int
	if e := s.db.QueryRow(`SELECT count(*) FROM management_identity_limits`).Scan(&count); e != nil || count != 0 {
		t.Fatal("unverified request consumed an owner bucket")
	}
}

func TestOwnerRateLimitSharesCanonicalReadAndWriteBuckets(t *testing.T) {
	s, p, actor, _ := authFixture(t)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("admin_id", actor)
		c.Locals("management_owner_project", p)
		c.Locals("admin_session_version", int64(1))
		return c.Next()
	})
	app.Get("/projects/:projectId/read", s.OwnerRateLimit(false), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	app.Post("/projects/:projectId/write", s.OwnerRateLimit(true), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	for _, tc := range []struct {
		method, path string
		limit        int
	}{{"GET", "read", 60}, {"POST", "write", 10}} {
		for i := 0; i <= tc.limit; i++ {
			res, e := app.Test(httptest.NewRequest(tc.method, "/projects/"+p.String()+"/"+tc.path, nil))
			if e != nil {
				t.Fatal(e)
			}
			res.Body.Close()
			expected := 200
			if i == tc.limit {
				expected = 429
			}
			if res.StatusCode != expected {
				t.Fatalf("owner %s bucket request %s status %d", tc.path, strconv.Itoa(i), res.StatusCode)
			}
			if res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("owner throttle response may be cached")
			}
		}
	}
	// Canonical bucket keys are shared with existing wrappers.
	var rows int
	if e := s.db.QueryRow(`SELECT count(*) FROM management_identity_limits WHERE bucket IN ($1,$2)`, "owner-read:"+s.hash("limit", actor.String()), "owner-write:"+s.hash("limit", actor.String())).Scan(&rows); e != nil || rows != 2 {
		t.Fatal("new owner limiter buckets diverged")
	}

}
