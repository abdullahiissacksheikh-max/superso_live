package dashboardmanagement

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/testsupport"
)

type fixture struct {
	db                                                 *database.DB
	owner, otherOwner, project, otherProject, external uuid.UUID
}
type binding struct {
	id, grant, plan, approval, operation, createKey, applyKey, project, owner uuid.UUID
	session                                                                   int64
}

func newBinding(f fixture) binding {
	return binding{uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), f.project, f.owner, 0}
}
func setup(t *testing.T) fixture {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace MGMT_CORE_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	socket := "/Users/abdullahi/Desktop/superso_live/.run/p10/socket"
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Query().Get("host") != socket || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing nonfixture dashboard schema database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 {
			t.Fatal("duplicate fixture option")
		}
		if key != "host" && key != "port" && key != "user" && key != "sslmode" {
			t.Fatal("unexpected fixture option")
		}
	}
	admin, e := database.Connect(raw)
	if e != nil {
		t.Fatal("fixture unavailable")
	}
	if e = testsupport.EnsurePublicUUIDExtension(context.Background(), admin); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	schema := "dashboard_schema_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec("CREATE SCHEMA " + schema); e != nil {
		admin.Close()
		t.Fatal("fixture schema unavailable")
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
		t.Fatal("fixture schema connection unavailable")
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	for _, catalog := range [][]migrations.Migration{adminmigrations.All, projectmigrations.All, managementauth.Migrations, management.Migrations} {
		for _, m := range catalog {
			if _, e = db.Exec(m.SQL); e != nil {
				t.Fatalf("canonical fixture migration failed: %s", m.Name)
			}
		}
	}
	f := fixture{db, uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	for _, id := range []uuid.UUID{f.owner, f.otherOwner} {
		if _, e = db.Exec(`INSERT INTO admins(id,username,email,password_hash,full_name,role) VALUES($1,$2,$3,'synthetic-not-a-password','Schema fixture','developer')`, id, "owner_"+id.String()[:8], id.String()+"@example.invalid"); e != nil {
			t.Fatal("fixture owner unavailable")
		}
	}
	for _, v := range [][2]uuid.UUID{{f.project, f.owner}, {f.otherProject, f.otherOwner}} {
		if _, e = db.Exec(`INSERT INTO projects(id,developer_id,name,slug)VALUES($1,$2,'Schema fixture',$3)`, v[0], v[1], "schema-"+v[0].String()); e != nil {
			t.Fatal("fixture project unavailable")
		}
	}
	if _, e = db.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at)VALUES($1,$2,$3,0,'fixture',$4,'["configuration.read"]','external-before-migration',NOW()+INTERVAL '1 hour')`, f.external, f.project, f.owner, "synthetic-"+f.external.String()); e != nil {
		t.Fatal("old external grant unavailable")
	}
	for _, m := range Migrations {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatalf("dashboard schema migration failed: %s", m.Name)
		}
	}
	return f
}
func transact(t *testing.T, db *database.DB, fn func(*sql.Tx) error) error {
	t.Helper()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal("fixture transaction unavailable")
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func intent(tx *sql.Tx, b binding) error { return intentFor(tx, b, KindIndexCreate, nil) }
func intentFor(tx *sql.Tx, b binding, kind Kind, prior *uuid.UUID) error {
	_, e := tx.Exec(`INSERT INTO management_dashboard_intents(id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,expires_at,prior_recovery_operation_id)VALUES($1,$2,$3,$4,$5,$8,'{"name":"fixture-index"}',repeat('a',64),0,$6,$7,NOW()+INTERVAL '30 minutes',$9)`, b.id, b.project, b.owner, b.session, b.grant, b.createKey, b.applyKey, string(kind), prior)
	return e
}
func grant(tx *sql.Tx, b binding) error { return grantFor(tx, b, false) }
func grantFor(tx *sql.Tx, b binding, expired bool) error {
	expiry := `NOW()+INTERVAL '1 hour'`
	if expired {
		expiry = `NOW()-INTERVAL '1 minute'`
	}
	_, e := tx.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at,origin,dashboard_intent_id)VALUES($1,$2,$3,$4,'fixture',$6,'["configuration.plan"]','dashboard-schema-fixture',`+expiry+`,'dashboard_intent',$5)`, b.grant, b.project, b.owner, b.session, b.id, "synthetic-"+b.grant.String())
	return e
}
func pair(t *testing.T, f fixture, b binding) {
	t.Helper()
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intent(tx, b); e != nil {
			return e
		}
		return grant(tx, b)
	}); e != nil {
		t.Fatal("valid intent/grant pair rejected")
	}
}
func planRow(tx *sql.Tx, b binding, base int64) error {
	_, e := tx.Exec(`INSERT INTO management_plans(id,project_id,grant_id,actor_id,base_revision,digest,document,actor,expires_at)VALUES($1,$2,$3,$4,$5,repeat('a',64),'{}','{}',NOW()+INTERVAL '1 hour')`, b.plan, b.project, b.grant, b.owner, base)
	return e
}
func bindPlan(tx *sql.Tx, b binding) error {
	_, e := tx.Exec(`UPDATE management_dashboard_intents SET state='planned',plan_id=$2 WHERE id=$1`, b.id, b.plan)
	return e
}
func bindOperation(tx *sql.Tx, b binding) error {
	_, e := tx.Exec(`UPDATE management_dashboard_intents SET state='queued',operation_id=$2 WHERE id=$1`, b.id, b.operation)
	return e
}
func approvalRow(tx *sql.Tx, b binding) error {
	_, e := tx.Exec(`INSERT INTO management_approvals(id,project_id,plan_id,grant_id,approver_id,receipt_id,digest,scopes,expires_at)VALUES($1,$2,$3,$4,$5,$6,repeat('a',64),'[]',NOW()+INTERVAL '1 hour')`, b.approval, b.project, b.plan, b.grant, b.owner, uuid.New())
	return e
}
func operationRow(tx *sql.Tx, b binding) error {
	_, e := tx.Exec(`INSERT INTO management_operations(id,project_id,plan_id,approval_id,grant_id,actor_id,idempotency_key,request_digest,state,document,actor)VALUES($1,$2,$3,$4,$5,$6,$7,repeat('a',64),'queued','{}','{}')`, b.operation, b.project, b.plan, b.approval, b.grant, b.owner, b.applyKey)
	return e
}
func planned(t *testing.T, f fixture, b binding) {
	t.Helper()
	pair(t, f, b)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := bindPlan(tx, b); e != nil {
			return e
		}
		return planRow(tx, b, 0)
	}); e != nil {
		t.Fatal("valid pre-insert plan binding rejected")
	}
}
func queued(t *testing.T, f fixture, b binding) {
	t.Helper()
	planned(t, f, b)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := approvalRow(tx, b); e != nil {
			return e
		}
		if e := bindOperation(tx, b); e != nil {
			return e
		}
		return operationRow(tx, b)
	}); e != nil {
		t.Fatal("valid pre-insert operation binding rejected")
	}
}
func reject(t *testing.T, f fixture, query string, args ...any) {
	t.Helper()
	if e := transact(t, f.db, func(tx *sql.Tx) error { _, e := tx.Exec(query, args...); return e }); e == nil {
		t.Fatal("invalid mutation committed")
	}
}
func count(t *testing.T, f fixture, query string, args ...any) int {
	t.Helper()
	var n int
	if e := f.db.QueryRow(query, args...).Scan(&n); e != nil {
		t.Fatal("fixture count failed")
	}
	return n
}

func TestPGDashboardSchemaDeferredBindings(t *testing.T) {
	f := setup(t)
	for _, order := range []string{"intent-first", "grant-first"} {
		t.Run(order, func(t *testing.T) {
			b := newBinding(f)
			if e := transact(t, f.db, func(tx *sql.Tx) error {
				if order == "intent-first" {
					if e := intent(tx, b); e != nil {
						return e
					}
					return grant(tx, b)
				}
				if e := grant(tx, b); e != nil {
					return e
				}
				return intent(tx, b)
			}); e != nil {
				t.Fatal("valid deferred pair rejected")
			}
		})
	}
	b := newBinding(f)
	queued(t, f, b)
	if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND state='queued' AND plan_id=$2 AND operation_id=$3`, b.id, b.plan, b.operation) != 1 {
		t.Fatal("binding state not retained")
	}
	for _, missing := range []string{"intent", "grant"} {
		t.Run("missing-"+missing, func(t *testing.T) {
			b := newBinding(f)
			e := transact(t, f.db, func(tx *sql.Tx) error {
				if missing == "intent" {
					return grant(tx, b)
				}
				return intent(tx, b)
			})
			if e == nil {
				t.Fatal("dangling grant/intent committed")
			}
			if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1`, b.grant) != 0 || count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1`, b.id) != 0 {
				t.Fatal("invalid deferred commit retained partial rows")
			}
		})
	}
}
func TestPGDashboardSchemaGrantTenantIdentityMismatch(t *testing.T) {
	f := setup(t)
	for _, field := range []string{"project", "owner", "session"} {
		t.Run(field, func(t *testing.T) {
			b := newBinding(f)
			other := b
			switch field {
			case "project":
				other.project = f.otherProject
			case "owner":
				other.owner = f.otherOwner
			case "session":
				other.session = 1
			}
			e := transact(t, f.db, func(tx *sql.Tx) error {
				if e := intent(tx, b); e != nil {
					return e
				}
				return grant(tx, other)
			})
			if e == nil {
				t.Fatal("grant identity mismatch committed")
			}
			if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1`, b.id) != 0 {
				t.Fatal("mismatch left intent row")
			}
		})
	}
	b := newBinding(f)
	pair(t, f, b)
	different := newBinding(f)
	different.grant = b.grant
	if e := transact(t, f.db, func(tx *sql.Tx) error { return intent(tx, different) }); e == nil {
		t.Fatal("grant reused across intents")
	}
}
func TestPGDashboardSchemaPlanAndOperationMismatch(t *testing.T) {
	f := setup(t)
	for _, field := range []string{"project", "owner", "grant", "base"} {
		t.Run("plan-"+field, func(t *testing.T) {
			b := newBinding(f)
			pair(t, f, b)
			wrong := b
			base := int64(0)
			switch field {
			case "project":
				wrong.project = f.otherProject
			case "owner":
				wrong.owner = f.otherOwner
			case "grant":
				wrong.grant = f.external
			case "base":
				base = 1
			}
			if e := transact(t, f.db, func(tx *sql.Tx) error {
				if e := bindPlan(tx, b); e != nil {
					return e
				}
				return planRow(tx, wrong, base)
			}); e == nil {
				t.Fatal("plan mismatch committed")
			}
			if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND state='planning' AND plan_id IS NULL`, b.id) != 1 {
				t.Fatal("failed plan link persisted")
			}
		})
	}
	for _, field := range []string{"project", "owner", "grant", "plan", "idempotency"} {
		t.Run("operation-"+field, func(t *testing.T) {
			b := newBinding(f)
			planned(t, f, b)
			wrong := b
			switch field {
			case "project":
				wrong.project = f.otherProject
			case "owner":
				wrong.owner = f.otherOwner
			case "grant":
				wrong.grant = f.external
			case "idempotency":
				wrong.applyKey = uuid.New()
			case "plan":
				foreign := newBinding(f)
				planned(t, f, foreign)
				wrong.plan = foreign.plan
			}
			if e := transact(t, f.db, func(tx *sql.Tx) error {
				if e := approvalRow(tx, b); e != nil {
					return e
				}
				if e := bindOperation(tx, b); e != nil {
					return e
				}
				return operationRow(tx, wrong)
			}); e == nil {
				t.Fatal("operation mismatch committed")
			}
			if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND state='planned' AND operation_id IS NULL`, b.id) != 1 {
				t.Fatal("failed operation link persisted")
			}
		})
	}
}
func TestPGDashboardSchemaImmutableAndLegalStates(t *testing.T) {
	f := setup(t)
	b := newBinding(f)
	pair(t, f, b)
	for _, assignment := range []string{`request='{}'::jsonb`, `request_digest=repeat('b',64)`, `kind='index.rebuild'`, `session_version=1`, `base_revision=1`, `expires_at=expires_at+INTERVAL '1 minute'`, `created_at=created_at-INTERVAL '1 minute'`, `create_idempotency_key=gen_random_uuid()`, `apply_idempotency_key=gen_random_uuid()`, `project_id=gen_random_uuid()`, `owner_id=gen_random_uuid()`, `grant_id=gen_random_uuid()`, `prior_recovery_operation_id=gen_random_uuid()`} {
		t.Run(assignment, func(t *testing.T) {
			reject(t, f, `UPDATE management_dashboard_intents SET `+assignment+` WHERE id=$1`, b.id)
		})
	}
	reject(t, f, `UPDATE management_dashboard_intents SET state='queued',plan_id=$2,operation_id=$3 WHERE id=$1`, b.id, b.plan, b.operation)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := bindPlan(tx, b); e != nil {
			return e
		}
		return planRow(tx, b, 0)
	}); e != nil {
		t.Fatal("legal plan transition rejected")
	}
	reject(t, f, `UPDATE management_dashboard_intents SET plan_id=NULL WHERE id=$1`, b.id)
	reject(t, f, `UPDATE management_dashboard_intents SET plan_id=$2 WHERE id=$1`, b.id, uuid.New())
	if _, e := f.db.Exec(`UPDATE management_dashboard_intents SET state='failed' WHERE id=$1`, b.id); e != nil {
		t.Fatal("legal failed transition rejected")
	}
	reject(t, f, `UPDATE management_dashboard_intents SET state='queued',operation_id=$2 WHERE id=$1`, b.id, b.operation)
	if _, e := f.db.Exec(`UPDATE management_dashboard_intents SET state='revoked',revoked_at=NOW() WHERE id=$1`, b.id); e != nil {
		t.Fatal("legal revocation rejected")
	}
	reject(t, f, `UPDATE management_dashboard_intents SET state='planned',revoked_at=NULL WHERE id=$1`, b.id)
	for _, state := range []string{"failed", "revoked"} {
		failed := newBinding(f)
		pair(t, f, failed)
		q := `UPDATE management_dashboard_intents SET state=$2`
		if state == "revoked" {
			q += `,revoked_at=NOW()`
		}
		if _, e := f.db.Exec(q+` WHERE id=$1`, failed.id, state); e != nil {
			t.Fatal("terminal state unavailable")
		}
		reject(t, f, `UPDATE management_dashboard_intents SET plan_id=$2 WHERE id=$1`, failed.id, uuid.New())
	}
}
func TestPGDashboardSchemaInternalGrantFrozenExternalCompatible(t *testing.T) {
	f := setup(t)
	b := newBinding(f)
	pair(t, f, b)
	for _, assignment := range []string{`project_id=gen_random_uuid()`, `actor_id=gen_random_uuid()`, `session_version=1`, `scopes='[]'::jsonb`, `expires_at=expires_at+INTERVAL '1 minute'`, `token_hash='changed-synthetic-hash'`, `client_label='changed-label'`, `created_at=created_at-INTERVAL '1 minute'`, `audience='changed-audience'`} {
		t.Run(assignment, func(t *testing.T) { reject(t, f, `UPDATE management_grants SET `+assignment+` WHERE id=$1`, b.grant) })
	}
	if _, e := f.db.Exec(`UPDATE management_grants SET revoked_at=NOW() WHERE id=$1`, b.grant); e != nil {
		t.Fatal("soft revocation rejected")
	}
	reject(t, f, `UPDATE management_grants SET revoked_at=NULL WHERE id=$1`, b.grant)
	if _, e := f.db.Exec(`UPDATE management_grants SET scopes='[]',expires_at=expires_at+INTERVAL '1 minute',client_label='external-compatible' WHERE id=$1`, f.external); e != nil {
		t.Fatal("old external grant behavior changed")
	}
	if _, e := f.db.Exec(`UPDATE admins SET session_version=session_version+1 WHERE id=$1`, f.owner); e != nil {
		t.Fatal("session change blocked by historical binding")
	}
	if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND session_version=0`, b.id) != 1 {
		t.Fatal("historical session rewritten")
	}
	if _, e := f.db.Exec(`UPDATE projects SET developer_id=$2 WHERE id=$1`, f.project, f.otherOwner); e != nil {
		t.Fatal("owner transfer blocked by historical binding")
	}
	if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND owner_id=$2`, b.id, f.owner) != 1 {
		t.Fatal("historical owner rewritten")
	}
}
func TestPGDashboardSchemaDeletionAndParentCascades(t *testing.T) {
	for _, parent := range []string{"project", "account"} {
		t.Run(parent, func(t *testing.T) {
			f := setup(t)
			b := newBinding(f)
			queued(t, f, b)
			reject(t, f, `DELETE FROM management_grants WHERE id=$1`, b.grant)
			if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1`, b.id) != 1 {
				t.Fatal("grant delete erased intent")
			}
			if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1`, b.grant) != 1 {
				t.Fatal("standalone delete removed grant")
			}
			q := `DELETE FROM projects WHERE id=$1`
			id := f.project
			if parent == "account" {
				q = `DELETE FROM admins WHERE id=$1`
				id = f.owner
			}
			if e := transact(t, f.db, func(tx *sql.Tx) error { _, e := tx.Exec(q, id); return e }); e != nil {
				t.Fatal("safe parent cascade rejected")
			}
			if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1`, b.id) != 0 || count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1`, b.grant) != 0 {
				t.Fatal("parent cascade retained bound child")
			}
		})
	}
}
func TestInternalIntentModelCannotSerializeAuthority(t *testing.T) {
	raw, e := json.Marshal(Intent{ID: uuid.New(), GrantID: uuid.New(), OwnerID: uuid.New(), Request: json.RawMessage(`{"private":"fixture"}`), State: StatePlanning})
	if e != nil || string(raw) != "{}" {
		t.Fatal("internal row accidentally serialized as public DTO")
	}
}

func TestPGDashboardSchemaRecoveryKeepsHistoricalIdentity(t *testing.T) {
	f := setup(t)
	old := newBinding(f)
	queued(t, f, old)
	if _, e := f.db.Exec(`UPDATE management_grants SET revoked_at=NOW() WHERE id=$1`, old.grant); e != nil {
		t.Fatal("prior revocation failed")
	}
	if _, e := f.db.Exec(`UPDATE admins SET session_version=1 WHERE id=$1`, f.owner); e != nil {
		t.Fatal("new session unavailable")
	}
	fresh := newBinding(f)
	fresh.session = 1
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intentFor(tx, fresh, KindIndexRecover, &old.operation); e != nil {
			return e
		}
		return grant(tx, fresh)
	}); e != nil {
		t.Fatal("fresh recovery incorrectly required current prior grant/session")
	}
	for _, field := range []string{"project", "owner"} {
		t.Run(field, func(t *testing.T) {
			prior := newBinding(f)
			if field == "project" {
				prior.project = f.otherProject
			} else {
				prior.owner = f.otherOwner
			}
			queued(t, f, prior)
			b := newBinding(f)
			if e := transact(t, f.db, func(tx *sql.Tx) error {
				if e := intentFor(tx, b, KindIndexRecover, &prior.operation); e != nil {
					return e
				}
				return grant(tx, b)
			}); e == nil {
				t.Fatal("cross-bound recovery committed")
			}
		})
	}
	b := newBinding(f)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intentFor(tx, b, KindIndexRecover, nil); e != nil {
			return e
		}
		return grant(tx, b)
	}); e == nil {
		t.Fatal("recovery omitted historical operation")
	}
	b = newBinding(f)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intentFor(tx, b, KindIndexCreate, &old.operation); e != nil {
			return e
		}
		return grant(tx, b)
	}); e == nil {
		t.Fatal("ordinary intent smuggled recovery binding")
	}
	// An expired prior grant is also structural history, never current authority.
	expired := newBinding(f)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intent(tx, expired); e != nil {
			return e
		}
		return grantFor(tx, expired, true)
	}); e != nil {
		t.Fatal("expired history fixture unavailable")
	}
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := bindPlan(tx, expired); e != nil {
			return e
		}
		if e := planRow(tx, expired, 0); e != nil {
			return e
		}
		if e := approvalRow(tx, expired); e != nil {
			return e
		}
		if e := bindOperation(tx, expired); e != nil {
			return e
		}
		return operationRow(tx, expired)
	}); e != nil {
		t.Fatal("expired historical operation unavailable")
	}
	b = newBinding(f)
	if e := transact(t, f.db, func(tx *sql.Tx) error {
		if e := intentFor(tx, b, KindIndexRecover, &expired.operation); e != nil {
			return e
		}
		return grant(tx, b)
	}); e != nil {
		t.Fatal("expired prior grant prevented structural recovery link")
	}
}

func TestPGDashboardSchemaIdempotencyAndExternalIsolation(t *testing.T) {
	f := setup(t)
	b := newBinding(f)
	pair(t, f, b)
	for _, key := range []string{"create", "apply"} {
		t.Run(key, func(t *testing.T) {
			next := newBinding(f)
			if key == "create" {
				next.createKey = b.createKey
			} else {
				next.applyKey = b.applyKey
			}
			if e := transact(t, f.db, func(tx *sql.Tx) error {
				if e := intent(tx, next); e != nil {
					return e
				}
				return grant(tx, next)
			}); e == nil {
				t.Fatal("idempotency key reused across intents")
			}
			if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1`, next.grant) != 0 {
				t.Fatal("duplicate idempotency retained partial grant")
			}
		})
	}
	// Keys are owner/project scoped, matching coordinator operation idempotency.
	other := newBinding(f)
	other.project = f.otherProject
	other.owner = f.otherOwner
	other.createKey = b.createKey
	other.applyKey = b.applyKey
	pair(t, f, other)
	external := newBinding(f)
	external.grant = f.external
	if e := transact(t, f.db, func(tx *sql.Tx) error { return intent(tx, external) }); e == nil {
		t.Fatal("old external grant adopted into internal intent")
	}
	if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1 AND origin='external' AND dashboard_intent_id IS NULL`, f.external) != 1 {
		t.Fatal("external compatibility record changed")
	}
}

func TestPGDashboardSchemaDeleteInsertCannotReplaceImmutableRows(t *testing.T) {
	f := setup(t)
	b := newBinding(f)
	pair(t, f, b)
	if _, e := f.db.Exec(`UPDATE management_grants SET revoked_at=NOW() WHERE id=$1`, b.grant); e != nil {
		t.Fatal("revoked grant fixture unavailable")
	}
	t.Run("revoked-grant", func(t *testing.T) {
		e := transact(t, f.db, func(tx *sql.Tx) error {
			if _, e := tx.Exec(`DELETE FROM management_grants WHERE id=$1`, b.grant); e != nil {
				return e
			}
			return grant(tx, b)
		})
		if e == nil {
			t.Fatal("DELETE/INSERT reset internal grant revocation")
		}
		if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1 AND revoked_at IS NOT NULL`, b.grant) != 1 || count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1`, b.id) != 1 {
			t.Fatal("rejected grant replacement changed retained rows")
		}
	})
	t.Run("immutable-intent", func(t *testing.T) {
		e := transact(t, f.db, func(tx *sql.Tx) error {
			if _, e := tx.Exec(`DELETE FROM management_dashboard_intents WHERE id=$1`, b.id); e != nil {
				return e
			}
			_, e := tx.Exec(`INSERT INTO management_dashboard_intents(id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,expires_at)VALUES($1,$2,$3,$4,$5,'index.create','{"name":"replacement"}',repeat('b',64),0,$6,$7,NOW()+INTERVAL '30 minutes')`, b.id, b.project, b.owner, b.session, b.grant, b.createKey, b.applyKey)
			return e
		})
		if e == nil {
			t.Fatal("DELETE/INSERT replaced immutable intent")
		}
		if count(t, f, `SELECT count(*) FROM management_dashboard_intents WHERE id=$1 AND request='{"name":"fixture-index"}'::jsonb AND request_digest=repeat('a',64)`, b.id) != 1 {
			t.Fatal("rejected intent replacement changed immutable request")
		}
	})
	// Existing external grants have no intent-deletion policy added by this slice.
	if _, e := f.db.Exec(`DELETE FROM management_grants WHERE id=$1`, f.external); e != nil {
		t.Fatal("external grant deletion behavior changed")
	}
	if count(t, f, `SELECT count(*) FROM management_grants WHERE id=$1`, f.external) != 0 {
		t.Fatal("external grant remained after deletion")
	}
}
