package control

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/catalog"
)

func TestM33HistoryHTTPQueryIsolation(t *testing.T) {
	for _, tc := range []struct {
		query  string
		kind   catalog.Kind
		status int
	}{
		{"", catalog.Executions, 200}, {"limit=2&status=queued&search=abc&sort=created_at&environment=development", catalog.Executions, 200},
		{"deployment_id=ABCDEF00-0000-4000-8000-000000000001&from=2026-01-01T00%3A00%3A00Z&to=2026-02-01T00%3A00%3A00Z", catalog.Executions, 200},
		{"deployment_id=", catalog.Executions, 400}, {"from=", catalog.Executions, 400}, {"to=", catalog.Executions, 400}, {"limit=", catalog.Executions, 400}, {"limit=101", catalog.Executions, 400}, {"from=a&from=b", catalog.Executions, 400}, {"deployment_id=a&deployment_id=b", catalog.Executions, 400}, {"to=a&to=b", catalog.Executions, 400}, {"unknown=1", catalog.Executions, 400},
		{"deployment_id=abc", catalog.Deployments, 400}, {"from=a&to=b", catalog.Builds, 400}, {"from=a&to=b", catalog.Versions, 400}, {"from=a&to=b", catalog.Sources, 400},
	} {
		t.Run(string(tc.kind)+"/"+tc.query, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c *fiber.Ctx) error {
				o, err := catalogListOptions(c, tc.kind)
				if err != nil {
					return c.SendStatus(400)
				}
				return c.JSON(o)
			})
			r, err := app.Test(httptest.NewRequest("GET", "/?"+tc.query, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			if r.StatusCode != tc.status {
				t.Fatalf("status %d", r.StatusCode)
			}
			if tc.status == 200 {
				var o catalog.Options
				if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
					t.Fatal(err)
				}
				query, _ := url.ParseQuery(tc.query)
				if o.DeploymentID != query.Get("deployment_id") || o.From != query.Get("from") || o.To != query.Get("to") {
					t.Fatal("query values changed before validation")
				}
			}
		})
	}
}
