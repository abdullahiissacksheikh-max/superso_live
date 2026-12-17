package control

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/catalog"
)

func TestM33HistoryRecoveryQueryDecodedAliasesAndCompatibility(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"from=2026-01-01T00%3A00%3A00Z&%66rom=2026-01-01T00%3A00%3A00Z&to=2026-01-02T00%3A00%3A00Z", 400},
		{"deployment_id=a&deployment%5fid=b", 400}, {"FROM=x&to=y", 400},
		{"cursor=&status=&search=&sort=&environment=", 200},
		{"deployment_id=", 400}, {"from=&to=", 400},
	} {
		t.Run(tc.query, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c *fiber.Ctx) error {
				_, e := catalogListOptions(c, catalog.Executions)
				if e != nil {
					return c.SendStatus(400)
				}
				return c.SendStatus(200)
			})
			r, e := app.Test(httptest.NewRequest("GET", "/?"+tc.query, nil))
			if e != nil {
				t.Fatal(e)
			}
			r.Body.Close()
			if r.StatusCode != tc.want {
				t.Fatal("strict decoded query/legacy empty compatibility changed", r.StatusCode)
			}
		})
	}
}
