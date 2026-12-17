package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	keymigrations "superso.io/core/internal/modules/apikey/migrations"
	authmigrations "superso.io/core/internal/modules/auth/migrations"
	authservice "superso.io/core/internal/modules/auth/service"
	extauthmigrations "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/brokercap"
	fnmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"testing"
)

// Actual disposable native SQL/reader. Original Scope in these component tests
// is SIMULATED, not authenticated original lease/runtime acceptance.
type authNativeFixture struct {
	db                        *sql.DB
	r                         *Runtime
	s                         Scope
	a                         Authority
	owner, user, key, project uuid.UUID
}

func newAuthNativeFixture(t *testing.T) *authNativeFixture {
	t.Helper()
	db, _ := testutil.New(t)
	for _, ms := range [][]core.Migration{adminmigrations.All, projectmigrations.All, keymigrations.All, authmigrations.All[:4], extauthmigrations.All, authmigrations.All[4:], fnmigrations.All} {
		if e := core.NewRunner(db).Run(context.Background(), ms); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var out uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name)VALUES('authbroker','authbroker@example.invalid','SYNTHETIC_NONCREDENTIAL','Fixture')RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug)VALUES($1,'Fixture','auth-broker')RETURNING id`, owner)
	key := id(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions)VALUES($1,'Fixture',$2,'fixture',repeat('a',64),'["write","functions:invoke"]')RETURNING id`, project, owner)
	user := id(`INSERT INTO auth_users(project_id,email,password_hash,provider,provider_uid,full_name,verified,public_id)VALUES($1,'fixture@example.invalid','SYNTHETIC_NONCREDENTIAL','email','SYNTHETIC_PROVIDER','Fixture',true,'original-public')RETURNING id`, project)
	reader, e := authservice.NewFunctionsSubjectReader(db.DB)
	if e != nil {
		t.Fatal(e)
	}
	subject := user.String()
	s := Scope{Peer: workerengine.Peer{Pool: "execution"}, Job: workerengine.Job{Kind: "execution", ProjectID: project, Environment: "development", ActorType: "application", ActorKeyID: &key, SubjectID: &subject}, Claims: brokercap.Claims{ProjectID: project, Environment: "development", ActorType: "application", ActorKeyID: key, SubjectID: subject}}
	return &authNativeFixture{db: db.DB, r: &Runtime{DB: db.DB, AuthSubject: reader}, s: s, a: Authority{Mode: "caller", ProjectID: project, SubjectID: subject}, owner: owner, user: user, key: key, project: project}
}
func TestAuthSubjectCandidateCurrentNativeReadPolicyAndSnapshots(t *testing.T) {
	f := newAuthNativeFixture(t)
	ctx := context.Background()
	tx, e := f.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	first, e := f.r.checkAuthSubject(ctx, tx, f.s, f.a)
	if e != nil || !brokerSHA(first) {
		t.Fatal("actual current native policy", e)
	}
	if _, e = tx.Exec(`UPDATE auth_users SET public_id='changed-public' WHERE id=$1`, f.user); e != nil {
		t.Fatal(e)
	}
	next, e := f.r.checkAuthSubject(ctx, tx, f.s, f.a)
	if e != nil || first == next {
		t.Fatal("native projection mutation not fenced", e)
	}
	// This current hash is not part of the stable operation semantic identity.
	f.s.NativePolicySHA256 = first
	req := Call{Service: "auth", Action: authSubjectAction, Resource: authSubjectResource, Input: json.RawMessage(`{}`)}
	before := semanticBrokerRequest(f.s, req)
	f.s.NativePolicySHA256 = next
	after := semanticBrokerRequest(f.s, req)
	if string(before) != string(after) {
		t.Fatal("current alias incorrectly changes immutable operation identity")
	}
}
func TestAuthSubjectCandidateCurrentKeyReadHierarchyAndNoNetworkContext(t *testing.T) {
	f := newAuthNativeFixture(t)
	for _, row := range []struct {
		name, set string
		allow     bool
	}{
		{"read", "permissions='[\"read\"]'", true}, {"write", "permissions='[\"write\",\"functions:invoke\"]'", true}, {"delete", "permissions='[\"delete\"]'", true}, {"scope-only", "permissions='[\"functions:invoke\"]'", false}, {"revoked", "is_active=false", false}, {"expired", "expires_at=clock_timestamp()-interval '1 second'", false}, {"domain", "allowed_domains='[\"example.invalid\"]'", false}, {"ip", "allowed_ips='[\"127.0.0.1\"]'", false}, {"unknown-list", "allowed_domains='{}'", false},
	} {
		t.Run(row.name, func(t *testing.T) {
			tx, e := f.db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			if _, e = tx.Exec(`UPDATE api_keys SET `+row.set+` WHERE id=$1`, f.key); e != nil {
				t.Fatal(e)
			}
			scope, e := f.r.authSubjectScope(f.s, f.a)
			if e != nil {
				t.Fatal(e)
			}
			_, e = currentAuthKey(context.Background(), tx, scope)
			if (e == nil) != row.allow {
				t.Fatal("native key read/network decision", row.name, e)
			}
		})
	}
}
func TestAuthSubjectCandidateCurrentActorAccountAndProviderDeny(t *testing.T) {
	f := newAuthNativeFixture(t)
	for _, row := range []struct{ name, sql string }{
		{"disabled", `UPDATE auth_users SET disabled=true WHERE id=$1`}, {"unverified", `UPDATE auth_users SET verified=false WHERE id=$1`}, {"deleted", `UPDATE auth_users SET deleted_at=clock_timestamp() WHERE id=$1`}, {"owner-inactive", `UPDATE admins SET status='inactive' WHERE id=(SELECT developer_id FROM projects WHERE id=$2)`}, {"archive", `UPDATE projects SET is_archived=true WHERE id=$2`}, {"environment", `UPDATE projects SET environment='production' WHERE id=$2`},
	} {
		t.Run(row.name, func(t *testing.T) {
			tx, e := f.db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			stmt := row.sql
			// Explicitly bind only used metadata parameters so PostgreSQL never infers
			// unused placeholder types. No user-selected query or credential is accepted.
			if row.name == "owner-inactive" || row.name == "archive" || row.name == "environment" {
				stmt = replaceAuthSecondParameter(stmt)
				_, e = tx.Exec(stmt, f.project)
			} else {
				_, e = tx.Exec(stmt, f.user)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.r.checkAuthSubject(context.Background(), tx, f.s, f.a); e == nil {
				t.Fatal("inactive current identity allowed", row.name)
			}
		})
	}
	for _, actor := range []string{"owner", "trigger", "unknown"} {
		s := f.s
		s.Job.ActorType = actor
		s.Claims.ActorType = actor
		if _, e := f.r.authSubjectScope(s, f.a); e == nil {
			t.Fatal("nonapplication actor accepted", actor)
		}
	}
}
func replaceAuthSecondParameter(s string) string { // fixed test fixture text only
	out := ""
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i] == '$' && s[i+1] == '2' {
			out += "$1"
			i++
		} else {
			out += string(s[i])
		}
	}
	return out
}
func TestAuthSubjectCandidateNilTypedNilForeignReaderAndPublicGateDeny(t *testing.T) {
	f := newAuthNativeFixture(t)
	ctx := context.Background()
	tx, e := f.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	var absent *authservice.FunctionsSubjectReader
	for _, reader := range []AuthSubjectMetadataReader{nil, absent} {
		f.r.AuthSubject = reader
		if _, e = f.r.checkAuthSubject(ctx, tx, f.s, f.a); e == nil {
			t.Fatal("missing native reader allowed")
		}
	}
	foreign, e := authservice.NewFunctionsSubjectReader(new(sql.DB))
	if e != nil {
		t.Fatal(e)
	}
	f.r.AuthSubject = foreign
	if _, e = f.r.checkAuthSubject(ctx, tx, f.s, f.a); e == nil {
		t.Fatal("foreign database reader allowed")
	}
	req := Call{ExecutionID: uuid.New(), AttemptID: uuid.New(), OperationID: uuid.New(), Generation: 1, Service: "auth", Action: authSubjectAction, Resource: authSubjectResource, Input: json.RawMessage(`{}`)}
	if ValidWireCall(req) {
		t.Fatal("private candidate leaked into ordinary wire parser")
	}
	if _, e := security.ParseAction(req.Action, req.Resource); e == nil {
		t.Fatal("candidate globally registered")
	}
}
