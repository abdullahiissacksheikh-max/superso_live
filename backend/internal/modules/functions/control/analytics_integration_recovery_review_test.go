package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	media "superso.io/core/internal/modules/media/migrations"
	projectdto "superso.io/core/internal/modules/project/dto"
	projecterrors "superso.io/core/internal/modules/project/errors"
	projectrepo "superso.io/core/internal/modules/project/repository"
	pkgauth "superso.io/core/pkg/auth"
)

// This independent review covers ROOT integration only. It does not approve
// this reviewer's original analytics SQL/service. All fixtures are owned native
// metadata; no object payload, host, provider or guest ever exists/runs here.
func TestRecoveryAnalyticsIntegrationRetainedEventsBlockOnlyOwningRelabel(t *testing.T) {
	s, p, fid := retentionFixture(t)
	db := &database.DB{DB: s.DB}
	ctx := context.Background()
	if _, e := s.DB.Exec(`UPDATE functions_functions SET state='deleted',deleted_at=clock_timestamp() WHERE id=$1`, fid); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`INSERT INTO functions_analytics_events(kind,source_id,project_id,environment,function_id,occurred_at,quantity) VALUES('execution_admitted',$1,$2,'development',$3,clock_timestamp(),1)`, uuid.New(), p.ProjectID, fid); e != nil {
		t.Fatal(e)
	}
	r := projectrepo.NewProjectRepository(db)
	request := &projectdto.UpdateProjectRequest{Name: "Analytics integration", Environment: "production", Region: "us", Timezone: "UTC", Color: "blue", Status: "active"}
	if _, e := r.Update(ctx, p.ProjectID, p.DeveloperID, request); !errors.Is(e, projecterrors.ErrFunctionsPreventRelabel) {
		t.Fatal("retained tombstone event did not fence relabel", e)
	}
	request.Environment = "development"
	if _, e := r.Update(ctx, p.ProjectID, p.DeveloperID, request); e != nil {
		t.Fatal("same label metadata update rejected", e)
	}
	var other uuid.UUID
	if e := s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Empty analytics integration','empty-analytics-integration') RETURNING id`, p.DeveloperID).Scan(&other); e != nil {
		t.Fatal(e)
	}
	request.Environment = "production"
	if _, e := r.Update(ctx, other, p.DeveloperID, request); e != nil {
		t.Fatal("global coverage/foreign events blocked empty project", e)
	}
	var noSideEffect bool
	if e := s.DB.QueryRow(`SELECT (SELECT count(*)=1 FROM functions_analytics_coverage) AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1) AND (SELECT environment::text='development' FROM projects WHERE id=$2)`, other, p.ProjectID).Scan(&noSideEffect); e != nil || !noSideEffect {
		t.Fatal("coverage created relabel side effects", noSideEffect, e)
	}
}
func TestRecoveryAnalyticsIntegrationProjectEraseRemovesEventsPreservesGlobalCoverage(t *testing.T) {
	s, p, fid := retentionFixture(t)
	db := &database.DB{DB: s.DB}
	ctx := context.Background()
	if e := core.NewRunner(db).Run(ctx, media.All); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`INSERT INTO functions_analytics_events(kind,source_id,project_id,environment,function_id,occurred_at,quantity) VALUES('execution_admitted',$1,$2,'development',$3,clock_timestamp(),1)`, uuid.New(), p.ProjectID, fid); e != nil {
		t.Fatal(e)
	}
	if e := (Lifecycle{DB: s.DB}).DeleteProject(ctx, p.ProjectID); e != nil {
		t.Fatal("event FK prevented metadata erase", e)
	}
	var erased bool
	if e := s.DB.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM functions_analytics_events WHERE project_id=$1) AND NOT EXISTS(SELECT 1 FROM functions_functions WHERE project_id=$1) AND (SELECT count(*)=1 FROM functions_analytics_coverage)`, p.ProjectID).Scan(&erased); e != nil || !erased {
		t.Fatal("erase/global coverage scope", erased, e)
	}
	if e := projectrepo.NewProjectRepository(db).Delete(ctx, p.ProjectID, p.DeveloperID); e != nil {
		t.Fatal("extension prevented final native project deletion", e)
	}
	if e := s.DB.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM projects WHERE id=$1) AND (SELECT count(*)=1 FROM functions_analytics_coverage)`, p.ProjectID).Scan(&erased); e != nil || !erased {
		t.Fatal("final deletion changed shared coverage", erased, e)
	}
}
func TestRecoveryAnalyticsIntegrationRegisterOwnerStaticRoutesPrecedeFunctionID(t *testing.T) {
	s, p, fid := retentionFixture(t)
	signer, e := fncursor.New(bytes.Repeat([]byte{4}, 32))
	if e != nil {
		t.Fatal(e)
	}
	s.Cursors = signer
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var a middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&a.Email, &a.Role, &a.Status)
		return a, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("analytics-integration-review-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB, Cursors: signer}}, secret)
	var from, to time.Time
	if e = s.DB.QueryRow(`SELECT covered_from,clock_timestamp() FROM functions_analytics_coverage`).Scan(&from, &to); e != nil {
		t.Fatal(e)
	}
	query := url.Values{"from": {from.UTC().Format(time.RFC3339Nano)}, "to": {to.UTC().Format(time.RFC3339Nano)}, "function_id": {fid.String()}}.Encode()
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/"
	for _, operation := range []string{"usage", "metrics"} {
		request := httptest.NewRequest("GET", base+operation+"?"+query, nil)
		request.Header.Set("Authorization", "Bearer "+token)
		reply, e := app.Test(request)
		if e != nil {
			t.Fatal(e)
		}
		body, _ := io.ReadAll(reply.Body)
		reply.Body.Close()
		var payload struct {
			Data map[string]any `json:"data"`
		}
		if e = json.Unmarshal(body, &payload); e != nil || reply.StatusCode != 200 || reply.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("static route shadowed/misassembled", operation, reply.StatusCode, string(body), e)
		}
		if _, isMetadata := payload.Data["runtime_id"]; isMetadata {
			t.Fatal("dynamic function handler consumed analytics path")
		}
		if operation == "usage" {
			if len(payload.Data) != 7 {
				t.Fatal("Usage registration wrong service")
			}
		} else if _, ok := payload.Data["buckets"]; !ok {
			t.Fatal("Metrics registration wrong service")
		}
	}
}
