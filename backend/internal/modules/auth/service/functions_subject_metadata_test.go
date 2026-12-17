package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	authmigrations "superso.io/core/internal/modules/auth/migrations"
	authmodel "superso.io/core/internal/modules/auth/model"
	extauthmigrations "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

type functionsSubjectFixture struct {
	db                  *sql.DB
	reader              *FunctionsSubjectReader
	scope               FunctionsSubjectScope
	owner, otherProject uuid.UUID
}

func newFunctionsSubjectFixture(t *testing.T) *functionsSubjectFixture {
	t.Helper()
	db, _ := testutil.New(t)
	// Native auth_005 alters auth_otps, created by the external-auth migration.
	// Apply the actual dependency order without disabling or faking any schema.
	for _, ms := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, authmigrations.All[:4], extauthmigrations.All, authmigrations.All[4:]} {
		if e := coremigrations.NewRunner(db).Run(context.Background(), ms); e != nil {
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
	f := &functionsSubjectFixture{db: db.DB}
	f.owner = id(`INSERT INTO admins(username,email,password_hash,full_name)VALUES('subject','subject@example.invalid','private-canary','Fixture')RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug)VALUES($1,'Fixture','subject-one')RETURNING id`, f.owner)
	f.otherProject = id(`INSERT INTO projects(developer_id,name,slug)VALUES($1,'Other','subject-two')RETURNING id`, f.owner)
	user := id(`INSERT INTO auth_users(project_id,email,password_hash,provider,provider_uid,full_name,verified,public_id,metadata)VALUES($1,'private-contact@example.invalid','private-password-canary','email','private-provider-canary','Private Name',true,$2,'{"private":"canary"}')RETURNING id`, project, authmodel.GeneratePublicID())
	f.scope = FunctionsSubjectScope{ProjectID: project, KeyID: uuid.New(), SubjectID: user, Environment: "development", ActorType: "application", Mode: "caller"}
	var e error
	f.reader, e = NewFunctionsSubjectReader(db.DB)
	if e != nil {
		t.Fatal(e)
	}
	return f
}

func (f *functionsSubjectFixture) withTx(t *testing.T, fn func(context.Context, *sql.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	fn(ctx, tx)
}
func subjectExec(t *testing.T, ctx context.Context, tx *sql.Tx, q string, args ...any) {
	t.Helper()
	if _, e := tx.ExecContext(ctx, q, args...); e != nil {
		t.Fatal(e)
	}
}

func TestFunctionsSubjectNativeProjectionAndColumnPermissions(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	if f.reader.Database() != f.db {
		t.Fatal("composition DB mismatch")
	}
	if _, e := f.db.Exec(`CREATE ROLE functions_subject_reader; GRANT USAGE ON SCHEMA public TO functions_subject_reader; GRANT SELECT(id,project_id,public_id,provider,provider_uid,phone_verified,verified,disabled,deleted_at) ON auth_users TO functions_subject_reader; GRANT SELECT(id,developer_id,environment,status,is_archived) ON projects TO functions_subject_reader; GRANT SELECT(id,status) ON admins TO functions_subject_reader`); e != nil {
		t.Fatal(e)
	}
	f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
		subjectExec(t, ctx, tx, `SET LOCAL ROLE functions_subject_reader`)
		out, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if e != nil {
			t.Fatal(e)
		}
		if out.ID != f.scope.SubjectID || out.PublicID == nil || *out.PublicID == "" {
			t.Fatal("native identity lost")
		}
		if e = f.reader.CheckFunctionsSubject(ctx, tx, f.scope); e != nil {
			t.Fatal(e)
		}
		if snapshot, err := f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope); err != nil || len(snapshot) != 64 {
			t.Fatal("bounded current snapshot", err)
		}
		b, e := json.Marshal(out)
		if e != nil || len(b) > 512 {
			t.Fatal("response bound", e)
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(b, &fields) != nil || len(fields) != 2 || fields["id"] == nil || fields["public_id"] == nil || strings.Contains(string(b), "private-") {
			t.Fatal("nonwhitelisted projection")
		}
	})
}

func TestFunctionsSubjectNativeProviderSensitiveActive(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	for _, tt := range []struct {
		name, provider, uid string
		email, phone, want  bool
	}{
		{"email-active", "email", "", true, false, true},
		{"email-unverified", "email", "", false, true, false},
		{"phone-active", "phone", "", false, true, true},
		{"phone-unverified", "phone", "", true, false, false},
		{"google-provider-identity", "google", "synthetic-identity", false, false, true},
		{"facebook-provider-identity", "facebook", "synthetic-identity", false, false, true},
		{"google-verified-email", "google", "", true, false, true},
		{"google-no-identity", "google", "", false, false, false},
		{"facebook-no-identity", "facebook", "", false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
				subjectExec(t, ctx, tx, `UPDATE auth_users SET provider=$2,provider_uid=$3,verified=$4,phone_verified=$5 WHERE id=$1`, f.scope.SubjectID, tt.provider, tt.uid, tt.email, tt.phone)
				out, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
				check := f.reader.CheckFunctionsSubject(ctx, tx, f.scope)
				if tt.want {
					if e != nil || check != nil || out.ID != f.scope.SubjectID {
						t.Fatal("native active account rejected", e, check)
					}
				} else if !errors.Is(e, ErrFunctionsSubjectDenied) || !errors.Is(check, ErrFunctionsSubjectDenied) || out.ID != uuid.Nil {
					t.Fatal("unverified identity accepted", e, check)
				}
			})
		})
	}
}

func TestFunctionsSubjectNativeCurrentTenantAndAccountFences(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	for _, name := range []string{"disabled", "deleted", "project-suspended", "project-archived", "owner-inactive", "environment-mismatch", "project-relabel", "other-project", "other-user", "user-moved"} {
		t.Run(name, func(t *testing.T) {
			f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
				scope := f.scope
				switch name {
				case "disabled":
					subjectExec(t, ctx, tx, `UPDATE auth_users SET disabled=true WHERE id=$1`, scope.SubjectID)
				case "deleted":
					subjectExec(t, ctx, tx, `UPDATE auth_users SET deleted_at=clock_timestamp() WHERE id=$1`, scope.SubjectID)
				case "project-suspended":
					subjectExec(t, ctx, tx, `UPDATE projects SET status='suspended' WHERE id=$1`, scope.ProjectID)
				case "project-archived":
					subjectExec(t, ctx, tx, `UPDATE projects SET is_archived=true WHERE id=$1`, scope.ProjectID)
				case "owner-inactive":
					subjectExec(t, ctx, tx, `UPDATE admins SET status='inactive' WHERE id=$1`, f.owner)
				case "environment-mismatch":
					scope.Environment = "production"
				case "project-relabel":
					subjectExec(t, ctx, tx, `UPDATE projects SET environment='production' WHERE id=$1`, scope.ProjectID)
				case "other-project":
					scope.ProjectID = f.otherProject
				case "other-user":
					scope.SubjectID = uuid.New()
				case "user-moved":
					subjectExec(t, ctx, tx, `UPDATE auth_users SET project_id=$2 WHERE id=$1`, scope.SubjectID, f.otherProject)
				}
				out, e := f.reader.ReadFunctionsSubject(ctx, tx, scope)
				if !errors.Is(e, ErrFunctionsSubjectDenied) || out.ID != uuid.Nil {
					t.Fatal("native boundary bypass", e)
				}
				if e = f.reader.CheckFunctionsSubject(ctx, tx, scope); !errors.Is(e, ErrFunctionsSubjectDenied) {
					t.Fatal("current check bypass", e)
				}
			})
		})
	}
}

func TestFunctionsSubjectNativePublicIDByteAndUnicodeBounds(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	for _, tt := range []struct {
		name  string
		value *string
		want  bool
	}{
		{"null", nil, true}, {"empty", subjectString(""), true}, {"64-ascii", subjectString(strings.Repeat("x", 64)), true}, {"65-ascii", subjectString(strings.Repeat("x", 65)), false},
		{"64-utf8-bytes", subjectString(strings.Repeat("é", 32)), true}, {"66-utf8-bytes", subjectString(strings.Repeat("é", 33)), false},
		{"Cc-newline", subjectString("x\ny"), false}, {"Cc-tab", subjectString("x\ty"), false}, {"Cc-del", subjectString("x\u007fy"), false},
		{"Cf-joiner", subjectString("x\u200dy"), false}, {"Cf-bom", subjectString("\ufeffx"), false}, {"Zl", subjectString("x\u2028y"), false}, {"Zp", subjectString("x\u2029y"), false},
		{"no-trim", subjectString("  opaque  "), true}, {"no-normalization", subjectString("e\u0301"), true}, {"escaped-64-bytes", subjectString(strings.Repeat("<&", 32)), true},
		{"large-text", subjectString(strings.Repeat("z", 2048)), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
				subjectExec(t, ctx, tx, `UPDATE auth_users SET public_id=$2 WHERE id=$1`, f.scope.SubjectID, tt.value)
				out, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
				if !tt.want {
					if e == nil || out.ID != uuid.Nil {
						t.Fatal("invalid present public_id accepted")
					}
					return
				}
				if e != nil {
					t.Fatal(e)
				}
				if tt.value == nil {
					if out.PublicID != nil {
						t.Fatal("NULL not retained")
					}
				} else if out.PublicID == nil || *out.PublicID != *tt.value {
					t.Fatal("public_id normalized/repaired")
				}
				b, e := json.Marshal(out)
				if e != nil || len(b) > 512 {
					t.Fatal("actual marshal output bound", e)
				}
			})
		})
	}
}
func subjectString(s string) *string { return &s }

func TestFunctionsSubjectNativeHistoricalProjectionAndCurrentRead(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
		original, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.db.Exec(`UPDATE auth_users SET public_id='new-opaque-public-id' WHERE id=$1`, f.scope.SubjectID); e != nil {
			t.Fatal(e)
		}
		if e = f.reader.CheckFunctionsSubject(ctx, tx, f.scope); e != nil {
			t.Fatal("public_id change broke current eligibility", e)
		}
		fresh, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if e != nil || fresh.PublicID == nil || *fresh.PublicID != "new-opaque-public-id" {
			t.Fatal("new read not current", e)
		}
		if original.PublicID == nil || *original.PublicID == *fresh.PublicID {
			t.Fatal("original value aliased refreshed row")
		}
		if _, e = f.db.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, f.scope.SubjectID); e != nil {
			t.Fatal(e)
		}
		if e = f.reader.CheckFunctionsSubject(ctx, tx, f.scope); !errors.Is(e, ErrFunctionsSubjectDenied) {
			t.Fatal("committed revoke not current", e)
		}
	})
}

func TestFunctionsSubjectNativeMissingAndMalformedScope(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	if _, e := NewFunctionsSubjectReader(nil); e == nil {
		t.Fatal("nil DB accepted")
	}
	var nilReader *FunctionsSubjectReader
	if nilReader.Database() != nil {
		t.Fatal("nil receiver DB")
	}
	f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
		for _, name := range []string{"project", "key", "subject", "owner", "trigger", "service", "environment"} {
			t.Run(name, func(t *testing.T) {
				s := f.scope
				switch name {
				case "project":
					s.ProjectID = uuid.Nil
				case "key":
					s.KeyID = uuid.Nil
				case "subject":
					s.SubjectID = uuid.Nil
				case "owner":
					s.ActorType = "owner"
				case "trigger":
					s.ActorType = "trigger"
				case "service":
					s.Mode = "service"
				case "environment":
					s.Environment = "staging"
				}
				if _, e := f.reader.ReadFunctionsSubject(ctx, tx, s); !errors.Is(e, ErrFunctionsSubjectDenied) {
					t.Fatal("scope not denied", e)
				}
				if e := f.reader.CheckFunctionsSubject(ctx, tx, s); !errors.Is(e, ErrFunctionsSubjectDenied) {
					t.Fatal("check scope not denied", e)
				}
			})
		}
		if _, e := nilReader.ReadFunctionsSubject(ctx, tx, f.scope); e == nil {
			t.Fatal("nil reader accepted")
		}
		if _, e := f.reader.ReadFunctionsSubject(ctx, nil, f.scope); e == nil {
			t.Fatal("nil tx accepted")
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, e := f.reader.ReadFunctionsSubject(cancelled, tx, f.scope); e == nil {
			t.Fatal("canceled context accepted")
		}
		if e := f.reader.CheckFunctionsSubject(cancelled, tx, f.scope); e == nil {
			t.Fatal("canceled check accepted")
		}
	})
}

func TestFunctionsSubjectNativeCurrentSnapshotSeparateFromReplay(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
		original, e := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if e != nil {
			t.Fatal(e)
		}
		previous, e := f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope)
		if e != nil {
			t.Fatal(e)
		}
		for _, value := range []*string{subjectString("changed"), nil, subjectString(""), subjectString("changed-again"), subjectString("x\u200dy"), subjectString(strings.Repeat("q", 2048))} {
			subjectExec(t, ctx, tx, `UPDATE auth_users SET public_id=$2 WHERE id=$1`, f.scope.SubjectID, value)
			if e = f.reader.CheckFunctionsSubject(ctx, tx, f.scope); e != nil {
				t.Fatal("alias became an authentication credential", e)
			}
			snapshot, e := f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope)
			if e != nil || len(snapshot) != 64 || snapshot == previous {
				t.Fatal("current mutation not fenced", e)
			}
			previous = snapshot
		}
		if original.PublicID == nil || strings.Contains(*original.PublicID, "changed") {
			t.Fatal("original projection mutated")
		}
		subjectExec(t, ctx, tx, `UPDATE auth_users SET disabled=true WHERE id=$1`, f.scope.SubjectID)
		if _, e = f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope); !errors.Is(e, ErrFunctionsSubjectDenied) {
			t.Fatal("snapshot authorized revoked account", e)
		}
	})
}
