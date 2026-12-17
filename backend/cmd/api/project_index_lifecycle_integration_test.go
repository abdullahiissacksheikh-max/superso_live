package main

import (
	"context"
	"errors"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	dbservice "superso.io/core/internal/modules/database/service"
	projecthandler "superso.io/core/internal/modules/project/handler"
	projectrepository "superso.io/core/internal/modules/project/repository"
	projectroutes "superso.io/core/internal/modules/project/routes"
	projectservice "superso.io/core/internal/modules/project/service"
)

func TestProjectIndexLifecycleHTTPReceiptAuditRetryAndParentCascade(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "indexes.write", "policies.read", "security.read", "operations.read", "resources.delete"})
	config := map[string]any{"schema": "superso.infrastructure/v1", "project_id": f.project, "base_url": "http://127.0.0.1:8080/v1", "collections": []any{map[string]any{"path": "retire_me"}}, "indexes": []any{map[string]any{"collection_id": "ref:retire_me", "name": "by_title", "index_type": "single_field", "fields": []any{map[string]any{"field": "title", "type": "string", "order": "ASC"}}}}}
	f.runPlan(t, token, "0", map[string]any{"configuration": config})
	var names []string
	rows, e := f.db.Query(`SELECT jsonb_array_elements_text(physical_names) FROM db_indexes WHERE project_id=$1`, f.project)
	if e != nil {
		t.Fatal(e)
	}
	for rows.Next() {
		var name string
		if e = rows.Scan(&name); e != nil {
			t.Fatal(e)
		}
		names = append(names, name)
	}
	e = rows.Err()
	rows.Close()
	if e != nil || len(names) == 0 {
		t.Fatal("missing physical precondition", e)
	}
	// Extend only this synthetic minimal fixture to the real project repository's
	// canonical columns. The service, repository, handler and routes are real.
	if _, e = f.db.Exec(`ALTER TABLE projects ADD COLUMN name TEXT NOT NULL DEFAULT 'Fixture',ADD COLUMN slug TEXT NOT NULL DEFAULT 'fixture',ADD COLUMN description TEXT NOT NULL DEFAULT '',ADD COLUMN environment TEXT NOT NULL DEFAULT 'development',ADD COLUMN logo_url TEXT,ADD COLUMN color TEXT NOT NULL DEFAULT 'blue',ADD COLUMN region TEXT NOT NULL DEFAULT 'us',ADD COLUMN timezone TEXT NOT NULL DEFAULT 'UTC',ADD COLUMN last_activity_at TIMESTAMPTZ,ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`); e != nil {
		t.Fatal(e)
	}
	// The fixture has no media sessions. Its empty cross-module log supports the
	// repository's explicit media-log purge; media workflow acceptance is separate.
	if _, e = f.db.Exec("CREATE TABLE permission_audit_log(project_id UUID)"); e != nil {
		t.Fatal(e)
	}
	lifecycle := projectservice.NewProjectService(projectrepository.NewProjectRepository(f.db))
	cleanup := f.services.Index.(dbservice.ProjectIndexMaintenanceService)
	lifecycle.SetLifecycleSteps(nil, []projectservice.LifecycleStep{{Name: "database index artifacts", Run: cleanup.CleanupProjectIndexes}, {Name: "synthetic storage dependency", External: true, Run: func(context.Context, uuid.UUID) error { return errors.New("synthetic external cleanup unavailable") }}})
	f.app.Use("/api/v1/projects/:projectId", projectMaintenanceMutationGuard(f.db))
	projectroutes.RegisterProjectRoutes(f.app.Group("/api/v1"), projecthandler.NewProjectHandler(lifecycle), compositeSigningSecret)
	// This ordinary configuration mutation is behind the same main middleware.
	f.app.Post("/api/v1/projects/:projectId/maintenance-fixture-write", func(c *fiber.Ctx) error { return c.SendStatus(204) })
	path := "/api/v1/projects/" + f.project.String()
	first := f.request(t, "DELETE", path, f.dashboardJWT, nil, nil)
	requireCompositeStatus(t, first, 409)
	if first.code != "PROJECT_DELETE_INCOMPLETE" {
		t.Fatalf("wrong cleanup outcome %s", first.code)
	}
	var receipt uuid.UUID
	var state string
	if e = f.db.QueryRow("SELECT receipt_id,state FROM db_project_index_maintenance WHERE project_id=$1", f.project).Scan(&receipt, &state); e != nil || state != "ready" {
		t.Fatalf("missing durable completed cleanup %s %v", state, e)
	}
	for _, name := range names {
		var exists bool
		if e = f.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1)`, name).Scan(&exists); e != nil || exists {
			t.Fatal("parent retained live physical artifact", e)
		}
	}
	var records int
	if e = f.db.QueryRow("SELECT count(*) FROM projects WHERE id=$1", f.project).Scan(&records); e != nil || records != 1 {
		t.Fatal("external failure deleted project record", e)
	}
	requireCompositeStatus(t, f.request(t, "POST", path+"/restore", f.dashboardJWT, nil, nil), 409)
	requireCompositeStatus(t, f.request(t, "POST", path+"/maintenance-fixture-write", f.dashboardJWT, nil, nil), 409)
	var audits int
	if e = f.db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1 AND actor_id=$2 AND grant_id IS NULL AND operation_id IS NULL AND request_id=$3 AND event IN ('project.index_cleanup_started','project.index_cleanup_completed')`, f.project, f.owner, "maintenance:"+receipt.String()).Scan(&audits); e != nil || audits != 2 {
		t.Fatalf("lifecycle audit attribution count%d %v", audits, e)
	}
	var digests int
	if e = f.db.QueryRow("SELECT count(DISTINCT digest) FROM management_audit WHERE project_id=$1 AND request_id=$2 AND length(digest)=64", f.project, "maintenance:"+receipt.String()).Scan(&digests); e != nil || digests != 1 {
		t.Fatal("lifecycle audit omitted frozen-manifest digest", e)
	}
	// Only the explicitly external step may be skipped. The internal receipt is
	// rechecked before the real owner-authorized parent DELETE can cascade.
	final := f.request(t, "DELETE", path+"?force_external=true", f.dashboardJWT, nil, nil)
	requireCompositeStatus(t, final, 200)
	if e = f.db.QueryRow("SELECT count(*) FROM projects WHERE id=$1", f.project).Scan(&records); e != nil || records != 0 {
		t.Fatal("project not deleted after safe retry", e)
	}
	if e = f.db.QueryRow("SELECT count(*) FROM db_indexes WHERE project_id=$1", f.project).Scan(&records); e != nil || records != 0 {
		t.Fatal("index catalog not cascaded", e)
	}
	if e = f.db.QueryRow("SELECT count(*) FROM management_audit WHERE project_id=$1 AND event LIKE 'project.index_cleanup_%'", f.project).Scan(&audits); e != nil || audits != 2 {
		t.Fatal("audit lost or retry duplicated receipt events", e)
	}
}
