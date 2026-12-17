// Independent review fixtures exercise persisted owner projections only. They do
// not upload/run source, qualify runtimes, or connect to shared stage databases.
package catalog_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/catalog"
	"superso.io/core/internal/modules/functions/control"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

var reviewKinds = []catalog.Kind{catalog.Sources, catalog.Builds, catalog.Versions, catalog.Deployments, catalog.Executions}
var schemaNames = map[catalog.Kind]string{catalog.Sources: "Source", catalog.Builds: "Build", catalog.Versions: "Version", catalog.Deployments: "Deployment", catalog.Executions: "Execution"}

type chain struct {
	ids           map[catalog.Kind]uuid.UUID
	configuration uuid.UUID
}
type fixture struct {
	db                                                                                                                                                     *database.DB
	store                                                                                                                                                  *catalog.Store
	owner, otherOwner, project, siblingProject, foreignProject, productionProject, runtime, function, siblingFunction, foreignFunction, productionFunction uuid.UUID
	rows                                                                                                                                                   []chain
	queuedBuild                                                                                                                                            uuid.UUID
	manifest                                                                                                                                               string
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, m := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if err := coremigrations.NewRunner(db).Run(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	signer, err := cursor.New([]byte(strings.Repeat("catalog-review-fixture-only-", 3)))
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{db: db, store: &catalog.Store{DB: db.DB, Cursors: signer}}
	f.owner = f.id(t, `INSERT INTO admins(username,email,password_hash,full_name) VALUES('catalog-owner','catalog-owner@example.invalid','fixture','Owner') RETURNING id`)
	f.otherOwner = f.id(t, `INSERT INTO admins(username,email,password_hash,full_name) VALUES('catalog-other','catalog-other@example.invalid','fixture','Other') RETURNING id`)
	project := func(owner uuid.UUID, slug, env string) uuid.UUID {
		return f.id(t, `INSERT INTO projects(developer_id,name,slug,environment) VALUES($1,$2,$2,$3) RETURNING id`, owner, slug, env)
	}
	f.project = project(f.owner, "catalog-a", "development")
	f.siblingProject = project(f.owner, "catalog-b", "development")
	f.foreignProject = project(f.otherOwner, "catalog-foreign", "development")
	f.productionProject = project(f.owner, "catalog-production", "production")
	f.runtime = f.id(t, `INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-js-catalog-review-v1-linux-arm64','javascript','fixture',repeat('a',64),repeat('b',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := func(project uuid.UUID, env, name string) uuid.UUID {
		return f.id(t, `INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,$2,$3,$4,'draft') RETURNING id`, project, env, name, f.runtime)
	}
	f.function = function(f.project, "development", "catalog-a")
	f.siblingFunction = function(f.project, "development", "catalog-sibling")
	f.foreignFunction = function(f.foreignProject, "development", "catalog-foreign")
	f.productionFunction = function(f.productionProject, "production", "catalog-production")
	f.manifest = `{"runtime_id":"node-js-catalog-review-v1-linux-arm64","entry_point":"handler.mjs","dependency_manifest":"package.json","lockfile":"package-lock.json","protocol":"superso.functions/1"}`
	at := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	for i := 1; i <= 3; i++ {
		f.rows = append(f.rows, f.seed(t, f.project, f.function, "development", i, at))
	}
	f.seed(t, f.project, f.siblingFunction, "development", 4, at)
	f.seed(t, f.foreignProject, f.foreignFunction, "development", 5, at)
	f.seed(t, f.productionProject, f.productionFunction, "production", 6, at)
	f.queuedBuild = f.id(t, `INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',now()+interval '1 hour') RETURNING id`, f.project, f.function, f.rows[0].ids[catalog.Sources], f.runtime)
	return f
}
func (f *fixture) id(t *testing.T, q string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := f.db.QueryRow(q, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
func (f *fixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) principal() catalog.Principal {
	return catalog.Principal{ProjectID: f.project, DeveloperID: f.owner}
}
func (f *fixture) seed(t *testing.T, project, function uuid.UUID, env string, n int, at time.Time) chain {
	t.Helper()
	record := chain{ids: map[catalog.Kind]uuid.UUID{}}
	makeID := func(kind int) uuid.UUID { return uuid.MustParse(fmt.Sprintf("%08x-0000-4000-8000-%012d", kind, n)) }
	sourceObject := f.id(t, `INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,signing_key_id) VALUES($1,$2,'source',$3,$4,17,'verified','private-catalog-signing-marker') RETURNING id`, project, env, "private-catalog-source-"+uuid.NewString(), fmt.Sprintf("%064x", n))
	artifact := f.id(t, `INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,manifest_sha256) VALUES($1,$2,'artifact',$3,$4,23,'verified',repeat('f',64)) RETURNING id`, project, env, "private-catalog-artifact-"+uuid.NewString(), fmt.Sprintf("%064x", n+100))
	record.ids[catalog.Sources] = f.id(t, `INSERT INTO functions_sources(id,project_id,environment,function_id,object_id,manifest,state,diagnostics,created_at) VALUES($1,$2,$3,$4,$5,$6,'validated','[{"code":"PRIVATE_DIAGNOSTIC","path":"private-catalog-marker","message":"not part of Source projection"}]',$7) RETURNING id`, makeID(1), project, env, function, sourceObject, f.manifest, at)
	record.ids[catalog.Builds] = f.id(t, `INSERT INTO functions_builds(id,project_id,environment,function_id,source_id,runtime_id,state,deadline_at,created_at) VALUES($1,$2,$3,$4,$5,$6,'succeeded',now()+interval '1 hour',$7) RETURNING id`, makeID(2), project, env, function, record.ids[catalog.Sources], f.runtime, at)
	record.ids[catalog.Versions] = f.id(t, `INSERT INTO functions_versions(id,project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'{"private":"private-catalog-provenance-marker"}',$9) RETURNING id`, makeID(3), project, env, function, record.ids[catalog.Builds], f.runtime, artifact, n, at)
	record.configuration = f.id(t, `INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,$2,$3,$4,'{"PRIVATE_CONFIG":"private-catalog-marker"}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',$5) RETURNING id`, project, env, function, n, fmt.Sprintf("%064x", n+200))
	record.ids[catalog.Deployments] = f.id(t, `INSERT INTO functions_deployments(id,project_id,environment,function_id,version_id,configuration_id,state,created_at) VALUES($1,$2,$3,$4,$5,$6,'ready',$7) RETURNING id`, makeID(4), project, env, function, record.ids[catalog.Versions], record.configuration, at)
	record.ids[catalog.Executions] = f.id(t, `INSERT INTO functions_executions(id,project_id,environment,function_id,deployment_id,actor_type,subject_id,state,deadline_at,created_at) VALUES($1,$2,$3,$4,$5,'owner',$6,'queued',now()+interval '1 hour',$7) RETURNING id`, makeID(5), project, env, function, record.ids[catalog.Deployments], f.owner.String(), at)
	return record
}
func decode(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value map[string]any
	if err := d.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}
func fieldID(t *testing.T, raw []byte) uuid.UUID {
	t.Helper()
	return uuid.MustParse(decode(t, raw)["id"].(string))
}

// This independent verifier supports exactly the JSON-schema constructs used by
// Source/Build/Version/Deployment/Execution, not a claimed full OpenAPI validator.
func schemas(t *testing.T) map[string]any {
	t.Helper()
	_, file, _, _ := goruntime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../../../../../SUPERSO_FUNCTIONS_RESEARCH/openapi.functions.proposed.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc["components"].(map[string]any)["schemas"].(map[string]any)
}
func validateWire(t *testing.T, defs map[string]any, schema map[string]any, value any, path string) {
	t.Helper()
	if ref, ok := schema["$ref"].(string); ok {
		validateWire(t, defs, defs[strings.TrimPrefix(ref, "#/components/schemas/")].(map[string]any), value, path)
		return
	}
	if typ, ok := schema["type"].(string); ok {
		switch typ {
		case "object":
			obj, ok := value.(map[string]any)
			if !ok {
				t.Fatalf("%s: expected object, got %T", path, value)
			}
			props, _ := schema["properties"].(map[string]any)
			required, _ := schema["required"].([]any)
			for _, name := range required {
				if _, ok := obj[name.(string)]; !ok {
					t.Errorf("%s: missing required key %s", path, name)
				}
			}
			for name, field := range obj {
				prop, known := props[name]
				if !known {
					if schema["additionalProperties"] == false {
						t.Errorf("%s: forbidden/unknown key %s", path, name)
					}
					continue
				}
				validateWire(t, defs, prop.(map[string]any), field, path+"."+name)
			}
		case "string":
			v, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected string, got %T", path, value)
			}
			if pattern, ok := schema["pattern"].(string); ok && !regexp.MustCompile(pattern).MatchString(v) {
				t.Errorf("%s: invalid pattern", path)
			}
			switch schema["format"] {
			case "uuid":
				if _, err := uuid.Parse(v); err != nil {
					t.Errorf("%s: invalid UUID", path)
				}
			case "date-time":
				if _, err := time.Parse(time.RFC3339Nano, v); err != nil {
					t.Errorf("%s: invalid date-time", path)
				}
			}
		case "integer":
			v, ok := value.(json.Number)
			if !ok {
				t.Fatalf("%s: expected JSON integer, got %T", path, value)
			}
			n, err := v.Int64()
			if err != nil {
				t.Errorf("%s: invalid integer", path)
			}
			if min, ok := schema["minimum"].(float64); ok && float64(n) < min {
				t.Errorf("%s: below minimum", path)
			}
		case "boolean":
			if _, ok := value.(bool); !ok {
				t.Errorf("%s: expected boolean, got %T", path, value)
			}
		default:
			t.Fatalf("review validator missing schema type %s", typ)
		}
	}
	if allowed, ok := schema["enum"].([]any); ok {
		found := false
		for _, v := range allowed {
			found = found || reflect.DeepEqual(value, v)
		}
		if !found {
			t.Errorf("%s: invalid enum", path)
		}
	}
	if constant, ok := schema["const"]; ok && !reflect.DeepEqual(value, constant) {
		t.Errorf("%s: incorrect constant", path)
	}
}
func TestCatalogCanonicalOwnerProjections(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	defs := schemas(t)
	for _, kind := range reviewKinds {
		t.Run(string(kind), func(t *testing.T) {
			raw, err := f.store.Get(ctx, f.principal(), f.function, f.rows[0].ids[kind], kind)
			if err != nil {
				t.Fatal(err)
			}
			value := decode(t, raw)
			validateWire(t, defs, defs[schemaNames[kind]].(map[string]any), value, "$")
			if bytes.Contains(raw, []byte("private-catalog")) || bytes.Contains(raw, []byte(f.runtime.String())) {
				t.Fatal("internal storage/provenance/runtime UUID leaked")
			}
			for _, key := range []string{"actor_key_id", "subject_id", "actor_type", "storage_key", "object_id", "input_object_id", "result_object_id", "manifest_sha256", "signing_key_id", "runtime_uuid", "updated_at", "expected_generation", "rollback_of", "retry_of", "diagnostics"} {
				if _, ok := value[key]; ok {
					t.Errorf("private key leaked: %s", key)
				}
			}
			if value["project_id"] != f.project.String() || value["function_id"] != f.function.String() || value["environment"] != "development" {
				t.Fatal("ancestor projection mismatch")
			}
			listed, listErr := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 100})
			if listErr != nil {
				t.Fatal(listErr)
			}
			for _, item := range listed.Items {
				validateWire(t, defs, defs[schemaNames[kind]].(map[string]any), decode(t, item), "$.items")
			}
			if kind == catalog.Versions && value["runtime_id"] != "node-js-catalog-review-v1-linux-arm64" {
				t.Fatal("runtime public key projection mismatch")
			}
			if kind == catalog.Sources {
				if !reflect.DeepEqual(value["manifest"], decode(t, []byte(f.manifest))) {
					t.Fatal("source manifest projection mismatch")
				}
				if value["size_bytes"] != json.Number("17") {
					t.Fatal("wrong source object bytes")
				}
			}
		})
	}
	// NULL database columns must be absent where the public schema is optional,
	// while false booleans and numeric zero must remain explicit.
	build, err := f.store.Get(ctx, f.principal(), f.function, f.queuedBuild, catalog.Builds)
	if err != nil {
		t.Fatal(err)
	}
	b := decode(t, build)
	validateWire(t, defs, defs["Build"].(map[string]any), b, "$")
	for _, key := range []string{"version_id", "error_code"} {
		if _, ok := b[key]; ok {
			t.Errorf("NULL optional field %s was emitted", key)
		}
	}
	if b["cancel_requested"] != false || b["logs_incomplete"] != false {
		t.Fatal("false booleans omitted or changed")
	}
	deployment, err := f.store.Get(ctx, f.principal(), f.function, f.rows[0].ids[catalog.Deployments], catalog.Deployments)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := decode(t, deployment)["generation"]; ok {
		t.Fatal("NULL activation generation was emitted")
	}
	f.exec(t, `UPDATE functions_deployments SET activation_generation=0 WHERE id=$1`, f.rows[0].ids[catalog.Deployments])
	deployment, err = f.store.Get(ctx, f.principal(), f.function, f.rows[0].ids[catalog.Deployments], catalog.Deployments)
	if err != nil || decode(t, deployment)["generation"] != json.Number("0") {
		t.Fatalf("non-NULL zero generation not preserved: %v", err)
	}
	f.exec(t, `UPDATE functions_executions SET state='failed',error_code='USER_ERROR',logs_incomplete=true,cancel_requested_at=now(),terminal_at=now() WHERE id=$1`, f.rows[0].ids[catalog.Executions])
	raw, err := f.store.Get(ctx, f.principal(), f.function, f.rows[0].ids[catalog.Executions], catalog.Executions)
	if err != nil {
		t.Fatal(err)
	}
	e := decode(t, raw)
	validateWire(t, defs, defs["Execution"].(map[string]any), e, "$")
	if e["error_code"] != "USER_ERROR" || e["logs_incomplete"] != true || e["cancel_requested"] != true {
		t.Fatal("non-NULL optional execution fields lost")
	}
}
func TestCatalogKeysetPaginationFiltersAndScope(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for _, kind := range reviewKinds {
		t.Run(string(kind), func(t *testing.T) {
			// Build's extra queued fixture is removed by the supported status filter so
			// all remaining rows share exactly the same created_at; UUID tie-breaking is tested.
			status := ""
			switch kind {
			case catalog.Sources:
				status = "validated"
			case catalog.Builds:
				status = "succeeded"
			case catalog.Deployments:
				status = "ready"
			case catalog.Executions:
				status = "queued"
			}
			for _, sort := range []string{"created_at", "-created_at"} {
				options := catalog.Options{Limit: 1, Sort: sort, Status: status}
				var ids []uuid.UUID
				for {
					page, err := f.store.List(ctx, f.principal(), f.function, kind, options)
					if err != nil {
						t.Fatal(err)
					}
					if len(page.Items) != 1 {
						t.Fatalf("expected one record, got %d", len(page.Items))
					}
					ids = append(ids, fieldID(t, page.Items[0]))
					if !page.Page.HasMore {
						if page.Page.NextCursor != nil {
							t.Fatal("terminal page has cursor")
						}
						break
					}
					if page.Page.NextCursor == nil {
						t.Fatal("more page missing cursor")
					}
					options.Cursor = *page.Page.NextCursor
					if len(ids) > 4 {
						t.Fatal("pagination failed to terminate")
					}
				}
				want := []uuid.UUID{f.rows[0].ids[kind], f.rows[1].ids[kind], f.rows[2].ids[kind]}
				if sort == "-created_at" {
					want[0], want[2] = want[2], want[0]
				}
				if !reflect.DeepEqual(ids, want) {
					t.Fatalf("unstable keyset order: %v want %v", ids, want)
				}
			}
			found, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 20, Search: f.rows[1].ids[kind].String()})
			if err != nil || len(found.Items) != 1 || fieldID(t, found.Items[0]) != f.rows[1].ids[kind] {
				t.Fatalf("resource-ID search mismatch len=%d err=%v", len(found.Items), err)
			}
			empty, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 20, Search: "%_' OR true --"})
			if err != nil || len(empty.Items) != 0 || empty.Items == nil {
				t.Fatalf("literal search/empty list mismatch %+v %v", empty, err)
			}
			first, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 1})
			if err != nil || first.Page.NextCursor == nil {
				t.Fatalf("cursor setup %v", err)
			}
			base := catalog.Options{Limit: 1, Cursor: *first.Page.NextCursor}
			for _, change := range []struct {
				name string
				p    catalog.Principal
				fid  uuid.UUID
				kind catalog.Kind
				o    catalog.Options
			}{
				{"function", f.principal(), f.siblingFunction, kind, base}, {"project", catalog.Principal{ProjectID: f.siblingProject, DeveloperID: f.owner}, f.function, kind, base}, {"owner", catalog.Principal{ProjectID: f.project, DeveloperID: f.otherOwner}, f.function, kind, base}, {"kind", f.principal(), f.function, map[bool]catalog.Kind{true: catalog.Builds, false: catalog.Sources}[kind == catalog.Sources], base},
				{"search", f.principal(), f.function, kind, catalog.Options{Limit: 1, Cursor: base.Cursor, Search: "different"}}, {"sort", f.principal(), f.function, kind, catalog.Options{Limit: 1, Cursor: base.Cursor, Sort: "created_at"}}, {"environment", f.principal(), f.function, kind, catalog.Options{Limit: 1, Cursor: base.Cursor, Environment: "production"}},
			} {
				if _, err := f.store.List(ctx, change.p, change.fid, change.kind, change.o); err == nil {
					t.Errorf("cursor crossed %s scope", change.name)
				}
			}
		})
	}
	// Status filtering is actual persisted state, not post-page client filtering.
	queued, err := f.store.List(ctx, f.principal(), f.function, catalog.Builds, catalog.Options{Limit: 1, Status: "queued"})
	if err != nil || len(queued.Items) != 1 || fieldID(t, queued.Items[0]) != f.queuedBuild || queued.Page.HasMore {
		t.Fatalf("queued status filter mismatch %v", err)
	}
}
func TestCatalogAncestryAndEnvironmentDenials(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for _, kind := range reviewKinds {
		t.Run(string(kind), func(t *testing.T) {
			for _, request := range []struct {
				p       catalog.Principal
				fid, id uuid.UUID
			}{
				{catalog.Principal{ProjectID: f.project, DeveloperID: f.otherOwner}, f.function, f.rows[0].ids[kind]},
				{catalog.Principal{ProjectID: f.siblingProject, DeveloperID: f.owner}, f.function, f.rows[0].ids[kind]},
				{f.principal(), f.siblingFunction, f.rows[0].ids[kind]},
				{catalog.Principal{ProjectID: f.foreignProject, DeveloperID: f.owner}, f.foreignFunction, f.rows[0].ids[kind]},
				{catalog.Principal{ProjectID: f.productionProject, DeveloperID: f.owner}, f.productionFunction, f.rows[0].ids[kind]},
				{f.principal(), f.function, uuid.New()},
			} {
				if _, err := f.store.Get(ctx, request.p, request.fid, request.id, kind); !errors.Is(err, catalog.ErrNotFound) {
					t.Errorf("cross ancestor lookup should be not-found: %v", err)
				}
			}
			if _, err := f.store.List(ctx, catalog.Principal{ProjectID: f.project, DeveloperID: f.otherOwner}, f.function, kind, catalog.Options{Limit: 20}); !errors.Is(err, catalog.ErrNotFound) {
				t.Errorf("wrong owner list allowed: %v", err)
			}
			sibling, err := f.store.List(ctx, f.principal(), f.siblingFunction, kind, catalog.Options{Limit: 20, Search: f.rows[0].ids[kind].String()})
			if err != nil || len(sibling.Items) != 0 {
				t.Errorf("source function resource crossed sibling listing: %v", err)
			}
			if _, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 20, Environment: "production"}); !errors.Is(err, catalog.ErrConflict) {
				t.Errorf("wrong environment filter was not rejected: %v", err)
			}
		})
	}
	// Out-of-band project relabel is simulated only in this self-owned fixture.
	f.exec(t, `UPDATE projects SET environment='production' WHERE id=$1`, f.project)
	for _, kind := range reviewKinds {
		if _, err := f.store.Get(ctx, f.principal(), f.function, f.rows[0].ids[kind], kind); err == nil {
			t.Fatalf("relabel mismatch allowed %s", kind)
		}
		if _, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 20}); err == nil {
			t.Fatalf("relabel mismatch listed %s", kind)
		}
	}
}
func TestCatalogSignedCursorAndSnapshotBoundary(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	first, err := f.store.List(ctx, f.principal(), f.function, catalog.Sources, catalog.Options{Limit: 1, Sort: "created_at"})
	if err != nil || first.Page.NextCursor == nil {
		t.Fatalf("first page %v", err)
	}
	token := *first.Page.NextCursor
	// A forged raw base64 document must never substitute for a signed cursor.
	fake := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"t":"2000-01-01T00:00:00Z","i":%q,"Owner":%q,"Project":%q,"Function":%q,"Kind":"sources","Status":"","Search":"","Sort":"created_at","Environment":""}`, f.rows[0].ids[catalog.Sources], f.owner, f.project, f.function)))
	for _, forged := range []string{fake, token[:len(token)-3] + map[bool]string{true: "A", false: "B"}[token[len(token)-3] != 'A'] + token[len(token)-2:]} {
		if _, err := f.store.List(ctx, f.principal(), f.function, catalog.Sources, catalog.Options{Limit: 1, Sort: "created_at", Cursor: forged}); !errors.Is(err, catalog.ErrInvalid) {
			t.Errorf("forged cursor accepted: %v", err)
		}
	}
	// A newly committed record after the first page cannot enter this ascending
	// walk. Use the actual database clock, not fabricated future admission/event
	// timestamps: analytics008 correctly rejects future execution created_at.
	// This remains a logical timestamp boundary, not retained MVCC.
	body, err := f.store.Cursors.Open(token)
	if err != nil {
		t.Fatal(err)
	}
	var boundary struct {
		Snapshot time.Time `json:"snapshot"`
	}
	if err = json.Unmarshal(body, &boundary); err != nil || boundary.Snapshot.IsZero() {
		t.Fatal("invalid signed snapshot fixture", err)
	}
	var laterAt time.Time
	if err = f.db.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&laterAt); err != nil || !laterAt.After(boundary.Snapshot) {
		t.Fatal("database clock did not advance beyond first-page snapshot", err)
	}
	later := f.seed(t, f.project, f.function, "development", 7, laterAt)
	seen := []uuid.UUID{fieldID(t, first.Items[0])}
	options := catalog.Options{Limit: 1, Sort: "created_at", Cursor: token}
	for {
		page, err := f.store.List(ctx, f.principal(), f.function, catalog.Sources, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Items {
			seen = append(seen, fieldID(t, row))
		}
		if !page.Page.HasMore {
			break
		}
		if page.Page.NextCursor == nil || len(seen) > 5 {
			t.Fatal("invalid snapshot pagination")
		}
		options.Cursor = *page.Page.NextCursor
	}
	if len(seen) != 3 {
		t.Fatalf("snapshot walk returned %d records instead of three", len(seen))
	}
	for _, id := range seen {
		if id == later.ids[catalog.Sources] {
			t.Fatal("later record crossed first-page snapshot boundary")
		}
	}
}
func TestCatalogNativeOwnerHTTPContracts(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var state middleware.AccountState
		err := f.db.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&state.Email, &state.Role, &state.Status)
		return state, err
	})
	t.Cleanup(func() { middleware.ConfigureAccountLookup(nil) })
	secret := "catalog-fixture-only-dashboard-signing-material"
	token, err := pkgauth.GenerateToken(f.owner, "catalog-owner@example.invalid", "admin", secret)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := pkgauth.GenerateToken(f.otherOwner, "catalog-other@example.invalid", "admin", secret)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	control.RegisterOwner(app.Group("/api/v1"), control.Handler{Service: &control.Store{DB: f.db.DB, Cursors: f.store.Cursors}}, control.ManagementHandler{Store: &management.Store{DB: f.db.DB, Cursors: f.store.Cursors}}, secret)
	request := func(path, auth string) (int, []byte, string) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, body, res.Header.Get("Cache-Control")
	}
	defs := schemas(t)
	for _, kind := range reviewKinds {
		t.Run(string(kind), func(t *testing.T) {
			base := fmt.Sprintf("/api/v1/projects/%s/functions/%s/%s", f.project, f.function, kind)
			status, body, cache := request(base+"/"+f.rows[0].ids[kind].String(), token)
			if status != 200 {
				t.Fatalf("owner get HTTP%d: %s", status, body)
			}
			envelope := decode(t, body)
			if envelope["success"] != true {
				t.Fatal("missing success envelope")
			}
			validateWire(t, defs, defs[schemaNames[kind]].(map[string]any), envelope["data"], "$.data")
			if cache != "no-store" {
				t.Errorf("owner data response missing no-store: %q", cache)
			}
			status, body, _ = request(base+"?limit=1&sort=created_at", token)
			if status != 200 {
				t.Fatalf("owner list HTTP%d: %s", status, body)
			}
			data := decode(t, body)["data"].(map[string]any)
			if len(data["items"].([]any)) != 1 {
				t.Fatal("HTTP list limit not applied")
			}
			for _, auth := range []string{"", foreign} {
				status, _, cache = request(base, auth)
				want := 401
				if auth != "" {
					want = 404
				}
				if status != want {
					t.Errorf("auth boundary HTTP%d want%d", status, want)
				}
				if cache != "no-store" {
					t.Errorf("denial missing no-store: %q", cache)
				}
			}
			for _, query := range []string{"?limit=0", "?limit=101", "?limit=not-a-number", "?limit=", "?limit=1&limit=2", "?unknown_filter=1", "?environment=staging", "?sort=id", "?cursor=not-a-cursor", "?search=%00"} {
				status, _, _ := request(base+query, token)
				if status != 400 {
					t.Errorf("invalid query %s gave HTTP%d", query, status)
				}
			}
			if _, err := f.store.List(ctx, f.principal(), f.function, kind, catalog.Options{Limit: 20, Status: "invented-state"}); !errors.Is(err, catalog.ErrInvalid) {
				t.Errorf("unsupported status: %v", err)
			}
		})
	}
	expected := map[string]bool{}
	for kind, name := range map[catalog.Kind]string{catalog.Sources: "sourceId", catalog.Builds: "buildId", catalog.Versions: "versionId", catalog.Deployments: "deploymentId", catalog.Executions: "executionId"} {
		expected["/api/v1/projects/:projectId/functions/:functionId/"+string(kind)+"/:"+name] = false
	}
	for _, route := range app.GetRoutes() {
		if route.Method == "GET" {
			if _, ok := expected[route.Path]; ok {
				expected[route.Path] = true
			}
		}
	}
	for path, seen := range expected {
		if !seen {
			t.Errorf("canonical named parameter route missing: %s", path)
		}
	}
}

func TestCatalogMissingCursorSignerFailsClosed(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	unconfigured := catalog.Store{DB: f.db.DB}
	if _, err := unconfigured.List(ctx, f.principal(), f.function, catalog.Sources, catalog.Options{Limit: 1}); !errors.Is(err, cursor.ErrUnavailable) {
		t.Fatalf("missing signer emitted a cursor or wrong failure: %v", err)
	}
	if _, err := unconfigured.Get(ctx, f.principal(), f.function, f.rows[0].ids[catalog.Sources], catalog.Sources); err != nil {
		t.Fatalf("unpaginated owned lookup should not need signing material: %v", err)
	}
}
