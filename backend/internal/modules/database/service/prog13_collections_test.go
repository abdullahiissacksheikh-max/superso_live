package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
	sdkHandler "superso.io/core/internal/modules/database/sdk/handler"
	"superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

func collectionPG(t *testing.T) (*database.DB, uuid.UUID, *service.DatabaseServices) {
	t.Helper()
	raw := os.Getenv("PROG13_COLLECTIONS_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PostgreSQL PROG13_COLLECTIONS_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.Path != "/prog13_collections" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture collections database")
	}
	admin, err := database.Connect(raw)
	if err != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "collections_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	if _, err = db.Exec(`CREATE TABLE projects(id uuid PRIMARY KEY);CREATE TABLE project_policies(project_id uuid,name text,expression jsonb);`); err != nil {
		t.Fatal(err)
	}
	p := uuid.New()
	if _, err = db.Exec(`INSERT INTO projects(id)VALUES($1)`, p); err != nil {
		t.Fatal(err)
	}
	for _, migration := range dbMigrations.All {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(migration.SQL); err != nil {
			tx.Rollback()
			t.Fatalf("%s: %v", migration.Name, err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	svcs := service.NewDatabaseServices(db)
	svcs.Roles.SetCollectionGuard(svcs.Collection.(service.ManagedCollectionService).Guard)
	return db, p, svcs
}
func collectionTx(t *testing.T, db *database.DB, fn func(*sql.Tx) error) error {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func provision(t *testing.T, db *database.DB, p uuid.UUID, m service.ManagedCollectionService, path string) *model.Collection {
	t.Helper()
	var out *model.Collection
	err := collectionTx(t, db, func(tx *sql.Tx) error {
		var err error
		out, err = m.ProvisionTx(context.Background(), tx, p, path, "", nil, nil, "test:owner")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func publishPublic(t *testing.T, db *database.DB, p uuid.UUID, svcs *service.DatabaseServices, path string) {
	t.Helper()
	rules := svcs.Rules.(service.TransactionalRulesService)
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		draft, err := rules.SaveDraftTx(context.Background(), tx, p, &path, model.PublicRuleSet, nil, "test:owner")
		if err != nil {
			return err
		}
		return rules.DeployRevisionTx(context.Background(), tx, p, &path, &draft.HeadRevision, draft.Version, "test:owner")
	}); err != nil {
		t.Fatal(err)
	}
}
func seedRetainedDocument(t *testing.T, db *database.DB, p uuid.UUID, path string) {
	t.Helper()
	var id uuid.UUID
	err := db.QueryRow(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,$2,'d1',$3,'{"value":"retained_fixture"}') RETURNING id`, p, path, path+"/d1").Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO db_document_history(project_id,document_id,document_path,version,operation,data)VALUES($1,$2,$3,1,'create','{}')`, p, id, path+"/d1")
	if err != nil {
		t.Fatal(err)
	}
}
func TestPROG13ManagedProvisionAtomicDenyAndRollback(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	managed := svcs.Collection.(service.ManagedCollectionService)
	c := provision(t, db, p, managed, "notes")
	if !c.IsManaged || c.ManagedRevision != 1 || c.ManagedTombstone {
		t.Fatalf("unexpected initial managed metadata: %+v", c)
	}
	if ok, err := svcs.Rules.Evaluate(ctx, p, "notes", "read", nil); err != nil || ok {
		t.Fatal("new collection did not atomically deny")
	}
	before := c.ID
	c = provision(t, db, p, managed, "notes")
	if c.ID != before {
		t.Fatal("same definition created duplicate metadata")
	}
	var revisions int
	if err := db.QueryRow(`SELECT count(*) FROM db_rule_revisions WHERE project_id=$1 AND scope_key='notes'`, p).Scan(&revisions); err != nil {
		t.Fatal(err)
	}
	if revisions != 1 {
		t.Fatal("idempotent matching collection changed rules")
	}
	orphan := "orphan"
	if _, err := svcs.Rules.Upsert(ctx, p, &orphan, model.PublicRuleSet); err != nil {
		t.Fatal(err)
	}
	err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := managed.ProvisionTx(ctx, tx, p, orphan, "", nil, nil, "test:owner")
		return err
	})
	if !errors.Is(err, model.ErrRuleVersionConflict) {
		t.Fatalf("preexisting hidden rule must conflict, got %v", err)
	}
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections WHERE project_id=$1 AND path='orphan')`, p).Scan(&exists); err != nil || exists {
		t.Fatal("failed rule operation left collection metadata")
	}
	// Caller rollback also removes initialized rule heads, history and domain audit.
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = managed.ProvisionTx(ctx, tx, p, "rolled_back", "", nil, nil, "test:owner"); err != nil {
		t.Fatal(err)
	}
	tx.Rollback()
	if err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections WHERE project_id=$1 AND path='rolled_back') OR EXISTS(SELECT 1 FROM db_rules WHERE project_id=$1 AND collection='rolled_back') OR EXISTS(SELECT 1 FROM db_rule_revisions WHERE project_id=$1 AND scope_key='rolled_back')`, p).Scan(&exists); err != nil || exists {
		t.Fatal("caller rollback was not atomic")
	}
}
func TestPROG13ManagedDeletePreservesDataAndRestoreDeny(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	root := provision(t, db, p, m, "a_b")
	child := provision(t, db, p, m, "a_b/doc/children")
	nested := provision(t, db, p, m, "a_b/doc/independent")
	provision(t, db, p, m, "axb")
	publishPublic(t, db, p, svcs, root.Path)
	publishPublic(t, db, p, svcs, child.Path)
	seedRetainedDocument(t, db, p, root.Path)
	seedRetainedDocument(t, db, p, child.Path)
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, nested.Path, nested.ManagedRevision, nested.Name, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var deleted *model.Collection
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		var err error
		deleted, err = m.SoftDeleteTx(ctx, tx, p, root.Path, root.ManagedRevision, root.Name, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{root.Path, child.Path, "a_b/future/collection"} {
		if err := m.Guard(ctx, p, path); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
			t.Fatalf("%s guard=%v", path, err)
		}
	}
	if err := m.Guard(ctx, p, "axb"); err != nil {
		t.Fatal("literal-prefix sibling blocked")
	}
	other := uuid.New()
	if _, err := db.Exec(`INSERT INTO projects(id)VALUES($1)`, other); err != nil {
		t.Fatal(err)
	}
	if err := m.Guard(ctx, other, root.Path); err != nil {
		t.Fatal("other project blocked")
	}
	if _, err := svcs.Document.Get(ctx, p, root.Path, "d1"); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatalf("direct get bypass: %v", err)
	}
	if _, err := svcs.Query.Execute(ctx, p, &dto.QueryRequest{Collection: root.Path, Count: true}); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatalf("direct query bypass: %v", err)
	}
	if _, err := svcs.Document.Create(ctx, p, root.Path, "new", map[string]interface{}{}, nil); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatalf("implicit revival: %v", err)
	}
	if _, err := svcs.Collection.Create(ctx, p, root.Path, root.Name, nil); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatalf("explicit runtime revival: %v", err)
	}
	for _, query := range []string{`INSERT INTO db_documents(project_id,collection,doc_id,path)VALUES($1,'a_b','new','a_b/new')`, `UPDATE db_documents SET data='{}' WHERE project_id=$1 AND collection='a_b'`, `DELETE FROM db_documents WHERE project_id=$1 AND collection='a_b'`} {
		if _, err := db.Exec(query, p); err == nil || !strings.Contains(err.Error(), "COLLECTION_MANAGED_TOMBSTONE") {
			t.Fatalf("SQL write fence: %v", err)
		}
	}
	var docs, history int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM db_documents WHERE project_id=$1),(SELECT count(*) FROM db_document_history WHERE project_id=$1)`, p).Scan(&docs, &history); err != nil || docs != 2 || history != 2 {
		t.Fatalf("retained data/history changed: %d/%d %v", docs, history, err)
	}
	err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.RestoreTx(ctx, tx, p, root.Path, root.ManagedRevision, "test:owner")
		return err
	})
	if !errors.Is(err, model.ErrCollectionVersionConflict) {
		t.Fatalf("stale restore must conflict: %v", err)
	}
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.RestoreTx(ctx, tx, p, root.Path, deleted.ManagedRevision, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{root.Path, child.Path} {
		if err := m.Guard(ctx, p, path); err != nil {
			t.Fatal(err)
		}
		if ok, err := svcs.Rules.Evaluate(ctx, p, path, "read", nil); err != nil || ok {
			t.Fatalf("restore reactivated permissive rules for %s", path)
		}
	}
	if err := m.Guard(ctx, p, nested.Path); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatal("parent restore undid independent child tombstone")
	}
}
func TestPROG13ManagedDeleteRejectsRuleAndPolicyRoleSources(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	roles := provision(t, db, p, m, "members")
	provision(t, db, p, m, "protected")
	expression := map[string]interface{}{"role": map[string]interface{}{"collection": "members", "field": "role", "in": []interface{}{"admin"}}}
	rules := svcs.Rules.(service.TransactionalRulesService)
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := rules.SaveDraftTx(ctx, tx, p, ptr("protected"), model.RuleSet{Read: expression, Write: false}, nil, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, roles.Path, roles.ManagedRevision, roles.Name, "test:owner")
		return err
	}); !errors.Is(err, model.ErrCollectionDependency) {
		t.Fatalf("draft role dependency not protected: %v", err)
	}
	policyRoles := provision(t, db, p, m, "policy_members")
	if _, err := db.Exec(`INSERT INTO project_policies(project_id,name,expression)VALUES($1,'users.read','{"role":{"collection":"policy_members","field":"role","in":["admin"]}}')`, p); err != nil {
		t.Fatal(err)
	}
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, policyRoles.Path, policyRoles.ManagedRevision, policyRoles.Name, "test:owner")
		return err
	}); !errors.Is(err, model.ErrCollectionDependency) {
		t.Fatalf("policy role dependency not protected: %v", err)
	}
}
func ptr(v string) *string { return &v }
func TestPROG13ManagedTombstoneSDKHTTPGuardsBeforeTrustedBypass(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	c := provision(t, db, p, m, "notes")
	publishPublic(t, db, p, svcs, c.Path)
	seedRetainedDocument(t, db, p, c.Path)
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, c.Path, c.ManagedRevision, c.Name, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, trusted := range []bool{false, true} {
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			c.Locals(extMiddleware.LocalProjectID, p)
			c.Locals(extMiddleware.LocalAPIKey, &apiKeyModel.APIKey{ProjectID: p, TrustedServer: trusted})
			return c.Next()
		})
		doc := sdkHandler.NewSDKDocumentHandler(svcs)
		query := sdkHandler.NewSDKQueryHandler(svcs)
		batch := sdkHandler.NewSDKBatchHandler(svcs)
		app.Get("/documents/:collection/:docId", doc.GetDocument)
		app.Get("/list/:collection", doc.ListDocuments)
		app.Post("/documents/:collection", doc.CreateDocument)
		app.Put("/documents/:collection/:docId", doc.UpdateDocument)
		app.Patch("/documents/:collection/:docId", doc.PatchDocument)
		app.Delete("/documents/:collection/:docId", doc.DeleteDocument)
		app.Post("/restore/:collection/:docId", doc.RestoreDocument)
		app.Post("/query", query.ExecuteQuery)
		app.Post("/count", query.Count)
		app.Post("/exists", query.Exists)
		app.Post("/bulk", batch.Bulk)
		app.Post("/batch", batch.Batch)
		for _, tc := range []struct{ method, path, body string }{
			{"GET", "/documents/notes/d1", ""}, {"GET", "/list/notes", ""}, {"POST", "/documents/notes", `{"data":{}}`}, {"PUT", "/documents/notes/d1", `{"data":{}}`}, {"PATCH", "/documents/notes/d1", `{"data":{}}`}, {"DELETE", "/documents/notes/d1", ""}, {"POST", "/restore/notes/d1", "{}"},
			{"POST", "/query", `{"collection":"notes"}`}, {"POST", "/count", `{"collection":"notes"}`}, {"POST", "/exists", `{"collection":"notes","doc_id":"d1"}`}, {"POST", "/exists", `{"collection":"notes"}`}, {"POST", "/bulk", `{"collection":"notes","documents":[{"doc_id":"new","data":{}}]}`},
			{"POST", "/batch", `{"operations":[{"operation":"create","collection":"notes","doc_id":"new","data":{}}]}`},
		} {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			if tc.path == "/batch" {
				var result struct {
					Data dto.BulkWriteResult `json:"data"`
				}
				if err = json.Unmarshal(body, &result); err != nil || result.Data.Succeeded != 0 || result.Data.Failed != 1 {
					t.Fatalf("batch bypass trusted=%t: %s", trusted, body)
				}
			} else if resp.StatusCode != 403 && resp.StatusCode != 404 {
				t.Fatalf("%s %s trusted=%t status=%d", tc.method, tc.path, trusted, resp.StatusCode)
			}
			if strings.Contains(string(body), "retained_fixture") {
				t.Fatal("blocked HTTP response disclosed retained document")
			}
		}
	}
}
func TestPROG13ManagedDeleteFencesConcurrentWriter(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	c := provision(t, db, p, m, "notes")
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = m.SoftDeleteTx(ctx, tx, p, c.Path, c.ManagedRevision, c.Name, "test:owner"); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path)VALUES($1,'notes','racing','notes/racing')`, p)
		result <- err
	}()
	select {
	case err := <-result:
		t.Fatalf("writer did not wait for configuration lock: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "COLLECTION_MANAGED_TOMBSTONE") {
			t.Fatalf("waiting writer bypassed committed tombstone: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("writer did not finish")
	}
}

func TestPROG13LegacyTombstoneRejectsBeforeRuleInitialization(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	// Legacy metadata intentionally has no exact or project-default rule row.
	if _, err := db.Exec(`INSERT INTO db_collections(project_id,path,name)VALUES($1,'legacy','legacy')`, p); err != nil {
		t.Fatal(err)
	}
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, "legacy", 1, "legacy", "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(extMiddleware.LocalProjectID, p)
		c.Locals(extMiddleware.LocalAPIKey, &apiKeyModel.APIKey{ProjectID: p, TrustedServer: true})
		return c.Next()
	})
	docs := sdkHandler.NewSDKDocumentHandler(svcs)
	batch := sdkHandler.NewSDKBatchHandler(svcs)
	app.Post("/create/:collection", docs.CreateDocument)
	app.Post("/bulk", batch.Bulk)
	app.Post("/batch", batch.Batch)
	for _, tc := range []struct{ path, body string }{
		{"/create/legacy", `{"doc_id":"new","data":{}}`},
		{"/bulk", `{"collection":"legacy","documents":[{"doc_id":"new","data":{}}]}`},
		{"/batch", `{"operations":[{"operation":"create","collection":"legacy","doc_id":"new","data":{}}]}`},
	} {
		req := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	var ruleRows, docsCount int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM db_rules WHERE project_id=$1),(SELECT count(*) FROM db_documents WHERE project_id=$1)`, p).Scan(&ruleRows, &docsCount); err != nil {
		t.Fatal(err)
	}
	if ruleRows != 0 || docsCount != 0 {
		t.Fatalf("blocked request provisioned %d rules or %d documents", ruleRows, docsCount)
	}
}

func TestPROG13PinnedSnapshotsCannotWriteAfterManagedDelete(t *testing.T) {
	for _, isolation := range []sql.IsolationLevel{sql.LevelReadCommitted, sql.LevelRepeatableRead, sql.LevelSerializable} {
		for _, metadataExisted := range []bool{true, false} {
			name := isolation.String() + "/metadata_before_snapshot=" + strconv.FormatBool(metadataExisted)
			t.Run(name, func(t *testing.T) {
				db, p, svcs := collectionPG(t)
				ctx := context.Background()
				m := svcs.Collection.(service.ManagedCollectionService)
				var c *model.Collection
				if metadataExisted {
					c = provision(t, db, p, m, "notes")
				}
				writer, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: isolation})
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Rollback()
				var rows int
				if err = writer.QueryRowContext(ctx, `SELECT count(*) FROM db_collections WHERE project_id=$1`, p).Scan(&rows); err != nil {
					t.Fatal(err)
				}
				if !metadataExisted {
					c = provision(t, db, p, m, "notes")
				}
				if err = collectionTx(t, db, func(tx *sql.Tx) error {
					_, err := m.SoftDeleteTx(ctx, tx, p, c.Path, c.ManagedRevision, c.Name, "test:owner")
					return err
				}); err != nil {
					t.Fatal(err)
				}
				_, err = writer.ExecContext(ctx, `INSERT INTO db_documents(project_id,collection,doc_id,path)VALUES($1,'notes','stale','notes/stale')`, p)
				var pg *pgconn.PgError
				if !errors.As(err, &pg) {
					t.Fatalf("write must fail at state fence; got %v", err)
				}
				expected := "40001"
				if isolation == sql.LevelReadCommitted {
					expected = "P0001"
				}
				if pg.Code != expected {
					t.Fatalf("wrong fence error: got %s want %s", pg.Code, expected)
				}
			})
		}
	}
}

type prog13InterleavedInitializer struct {
	service.RulesService
	before func()
}

func (s *prog13InterleavedInitializer) EnsureDefault(ctx context.Context, p uuid.UUID, path, actor string) error {
	s.before()
	return s.RulesService.EnsureDefault(ctx, p, path, actor)
}
func TestPROG13DeleteBetweenSDKPreflightAndInitializationHasNoSideEffects(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	if _, err := db.Exec(`INSERT INTO db_collections(project_id,path,name)VALUES($1,'legacy','legacy')`, p); err != nil {
		t.Fatal(err)
	}
	svcs.Rules = &prog13InterleavedInitializer{RulesService: svcs.Rules, before: func() {
		if err := collectionTx(t, db, func(tx *sql.Tx) error {
			_, err := m.SoftDeleteTx(ctx, tx, p, "legacy", 1, "legacy", "test:owner")
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(extMiddleware.LocalProjectID, p)
		c.Locals(extMiddleware.LocalAPIKey, &apiKeyModel.APIKey{ProjectID: p, TrustedServer: true})
		return c.Next()
	})
	app.Post("/create/:collection", sdkHandler.NewSDKDocumentHandler(svcs).CreateDocument)
	req := httptest.NewRequest("POST", "/create/legacy", strings.NewReader(`{"doc_id":"new","data":{}}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 && resp.StatusCode != 404 {
		t.Fatalf("interleaved request status=%d", resp.StatusCode)
	}
	var rules, docs int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM db_rules WHERE project_id=$1),(SELECT count(*) FROM db_documents WHERE project_id=$1)`, p).Scan(&rules, &docs); err != nil {
		t.Fatal(err)
	}
	if rules != 0 || docs != 0 {
		t.Fatalf("interleaved initializer changed %d rules/%d docs", rules, docs)
	}
}
func TestPROG13SQLMoveCannotEscapeOldManagedTombstone(t *testing.T) {
	db, p, svcs := collectionPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	c := provision(t, db, p, m, "notes")
	provision(t, db, p, m, "safe")
	seedRetainedDocument(t, db, p, "notes")
	if err := collectionTx(t, db, func(tx *sql.Tx) error {
		_, err := m.SoftDeleteTx(ctx, tx, p, c.Path, c.ManagedRevision, c.Name, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE db_documents SET collection='safe',path='safe/d1' WHERE project_id=$1 AND collection='notes'`, p); err == nil || !strings.Contains(err.Error(), "COLLECTION_MANAGED_TOMBSTONE") {
		t.Fatalf("SQL moved retained data out of tombstone: %v", err)
	}
}
