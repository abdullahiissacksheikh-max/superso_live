package control

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	fnlogs "superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/management"
	pkgauth "superso.io/core/pkg/auth"
)

func TestNativeLogHTTPReadsRealEmptyMetadataAndRejectsQueries(t *testing.T) {
	s, p, fid, dep, _ := activationFixture(t)
	signer, e := fncursor.New(bytes.Repeat([]byte{8}, 32))
	if e != nil {
		t.Fatal(e)
	}
	var build, execution uuid.UUID
	if e = s.DB.QueryRow(`SELECT v.build_id FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$1`, dep).Scan(&build); e != nil {
		t.Fatal(e)
	}
	if e = s.DB.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,terminal_at) VALUES($1,'development',$2,$3,'owner','canceled',clock_timestamp(),clock_timestamp()) RETURNING id`, p.ProjectID, fid, dep).Scan(&execution); e != nil {
		t.Fatal(e)
	}
	// Explicit SQL-only legacy/no-producer metadata. No job, VM or handler ran.
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("logs-native-fixture-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB, Cursors: signer}}, secret)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String()
	for _, resource := range []string{"builds/" + build.String(), "executions/" + execution.String(), "deployments/" + dep.String()} {
		r := httptest.NewRequest("GET", base+"/"+resource+"/logs", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var reply struct {
			Data fnlogs.Page `json:"data"`
		}
		if json.Unmarshal(body, &reply) != nil || resp.StatusCode != 200 || !reply.Data.Complete || reply.Data.Truncated || reply.Data.Items == nil || len(reply.Data.Items) != 0 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", resource, resp.StatusCode, body)
		}
	}
	for _, tt := range []struct {
		name, path, body string
		auth             bool
		want             int
	}{
		{"anonymous", base + "/builds/" + build.String() + "/logs", "", false, 401},
		{"foreign", strings.Replace(base, p.ProjectID.String(), uuid.NewString(), 1) + "/builds/" + build.String() + "/logs", "", true, 404},
		{"unknown", base + "/builds/" + build.String() + "/logs?status=failed", "", true, 400},
		{"duplicate", base + "/builds/" + build.String() + "/logs?limit=1&limit=2", "", true, 400},
		{"empty", base + "/builds/" + build.String() + "/logs?cursor=", "", true, 400},
		{"negative", base + "/builds/" + build.String() + "/logs?after_sequence=-1", "", true, 400},
		{"fraction", base + "/builds/" + build.String() + "/logs?after_sequence=1.2", "", true, 400},
		{"limit", base + "/builds/" + build.String() + "/logs?limit=101", "", true, 400},
		{"body", base + "/builds/" + build.String() + "/logs", `{}`, true, 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", tt.path, strings.NewReader(tt.body))
			if tt.auth {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%d want%d %s", resp.StatusCode, tt.want, body)
			}
		})
	}
}
