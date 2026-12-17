package control

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/analytics"
	fm "superso.io/core/internal/modules/functions/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

func TestNativeAnalyticsHTTPExactContractsJWTAndFilters(t *testing.T) {
	s, p, fid := retentionFixture(t)
	if e := core.NewRunner(&database.DB{DB: s.DB}).Run(context.Background(), []core.Migration{fm.AnalyticsExtension}); e != nil {
		t.Fatal(e)
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var a middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&a.Email, &a.Role, &a.Status)
		return a, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("analytics-synthetic-jwt-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	router := app.Group("/api/v1")
	router.Use("/projects/:projectId/functions", NoStore, rejectEncodedBody, middleware.JWTProtected(secret), ownerRequestLimit(s.DB))
	registerAnalytics(router, &analytics.Store{DB: s.DB})
	var from, to time.Time
	if e = s.DB.QueryRow(`SELECT covered_from,clock_timestamp() FROM functions_analytics_coverage`).Scan(&from, &to); e != nil {
		t.Fatal(e)
	}
	query := url.Values{"from": {from.In(time.FixedZone("fixture+3", 3*3600)).Format(time.RFC3339Nano)}, "to": {to.Format(time.RFC3339Nano)}, "function_id": {fid.String()}}.Encode()
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/"
	for _, op := range []string{"usage", "metrics"} {
		r := httptest.NewRequest("GET", base+op+"?"+query, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var result struct {
			Data map[string]any `json:"data"`
		}
		if e = json.Unmarshal(body, &result); e != nil || resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal(resp.StatusCode, string(body), e)
		}
		if result.Data["from"] != from.UTC().Format(time.RFC3339Nano) || result.Data["to"] != to.UTC().Format(time.RFC3339Nano) {
			t.Fatal("UTC exact bounds lost", result.Data)
		}
		if op == "usage" {
			if len(result.Data) != 7 || result.Data["execution_count"] != float64(0) || result.Data["storage_bytes"] != float64(0) {
				t.Fatal("Usage DTO", result.Data)
			}
		} else {
			if len(result.Data) != 3 {
				t.Fatal("Metrics DTO")
			}
			buckets := result.Data["buckets"].([]any)
			if len(buckets) != 1 {
				t.Fatal("empty-hour bucket")
			}
			bucket := buckets[0].(map[string]any)
			if len(bucket) != 6 || bucket["queue_p95_ms"] != nil || bucket["duration_p95_ms"] != nil {
				t.Fatal("known no-observation semantics", bucket)
			}
		}
	}
	for _, tt := range []struct {
		name, path, body string
		auth             bool
		status           int
	}{{"anonymous", base + "usage?" + query, "", false, 401}, {"foreign", strings.Replace(base, p.ProjectID.String(), uuid.NewString(), 1) + "usage?" + query, "", true, 404}, {"unsupported-env", base + "usage?" + query + "&environment=production", "", true, 400}, {"duplicate", base + "usage?" + query + "&from=" + url.QueryEscape(from.Format(time.RFC3339Nano)), "", true, 400}, {"malformed", base + "metrics?from=not-a-time", "", true, 400}, {"empty", base + "metrics?function_id=", "", true, 400}, {"body", base + "usage?" + query, "{}", true, 400}, {"unknown-history-default", base + "usage", "", true, 503}, {"foreign-function", base + "metrics?from=" + url.QueryEscape(from.Format(time.RFC3339Nano)) + "&to=" + url.QueryEscape(to.Format(time.RFC3339Nano)) + "&function_id=" + uuid.NewString(), "", true, 404}} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", tt.path, strings.NewReader(tt.body))
			if tt.auth {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != tt.status || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(resp.StatusCode, tt.status, string(b))
			}
		})
	}
	var operations int
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_operations`).Scan(&operations); e != nil || operations != 0 {
		t.Fatal("global coverage created perproject operations", operations, e)
	}
}
