package nativeauth

import (
	"context"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net/http/httptest"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	keys "superso.io/core/internal/modules/apikey/migrations"
	keymodel "superso.io/core/internal/modules/apikey/model"
	auth "superso.io/core/internal/modules/auth/migrations"
	extmiddleware "superso.io/core/internal/modules/extauth/middleware"
	ext "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"testing"
)

// Independent fixture: private database only; no real credentials/runtime proof.
func TestReviewCurrentAuthorityAndResolverTrustBoundaries(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), keys.All...)
	all = append(all, auth.All[:4]...)
	all = append(all, ext.All...)
	all = append(all, auth.All[4:]...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('review-native@example.invalid','fixture','Review','review-native') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Review','review-native') RETURNING id`, owner)
	other := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other','review-native-other') RETURNING id`, owner)
	key := id(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Review',$2,'fixture',repeat('a',64),'["write","functions:invoke"]',false) RETURNING id`, pid, owner)
	user := id(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,'usr_review_native','email') RETURNING id`, pid)
	foreign := id(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,'usr_review_foreign','email') RETURNING id`, other)
	a := Authority{}
	p := execution.Principal{ProjectID: pid, KeyID: key, Environment: "development", SubjectID: user.String()}
	check := func(principal execution.Principal, op string, want error) {
		t.Helper()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback()
		e = a.Authorize(ctx, tx, principal, op)
		if want == nil {
			if e != nil {
				t.Fatal(e)
			}
		} else if !errors.Is(e, want) {
			t.Fatalf("got %v want %v", e, want)
		}
	}
	check(p, "admit", nil)
	check(p, "status", execution.ErrDenied)
	foreignP := p
	foreignP.SubjectID = foreign.String()
	check(foreignP, "admit", execution.ErrDenied)
	mixed := p
	mixed.OwnerID = owner
	check(mixed, "admit", execution.ErrDenied)
	anonymous := p
	anonymous.SubjectID = ""
	check(anonymous, "admit", execution.ErrDenied)
	exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, user)
	check(p, "admit", execution.ErrDenied)
	exec(`UPDATE auth_users SET disabled=false WHERE id=$1`, user)
	exec(`UPDATE api_keys SET is_active=false WHERE id=$1`, key)
	check(p, "admit", execution.ErrDenied)
	exec(`UPDATE api_keys SET is_active=true,expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, key)
	check(p, "admit", execution.ErrDenied)
	exec(`UPDATE api_keys SET expires_at=NULL,permissions='["admin","read","functions:invoke:extra"]' WHERE id=$1`, key)
	check(p, "admit", execution.ErrDenied)
	ownerP := execution.Principal{ProjectID: pid, OwnerID: owner, Environment: "development"}
	check(ownerP, "status", nil)
	ownerP.Environment = "production"
	check(ownerP, "status", execution.ErrDenied)
	ownerP.Environment = "development"
	exec(`UPDATE admins SET status='inactive' WHERE id=$1`, owner)
	check(ownerP, "status", execution.ErrDenied)
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	_ = tx.Rollback()
	if e = a.Authorize(ctx, tx, p, "admit"); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatal("SQLfailure failed open", e)
	}
	// Request headers/body do not become trusted locals or dashboard ownership.
	resolver := Resolver{DB: db.DB}
	app := fiber.New()
	keyLocal := &keymodel.APIKey{ID: key, ProjectID: pid, IsActive: true, ProjectActive: true, TrustedServer: true, Permissions: []string{"write", "functions:invoke"}}
	app.Post("/identity", func(c *fiber.Ctx) error {
		c.Locals(extmiddleware.LocalAPIKey, keyLocal)
		c.Locals(extmiddleware.LocalProjectID, pid)
		out, e := resolver.Resolve(c, "A01")
		if e != nil {
			t.Error(e)
		}
		if out.OwnerID != uuid.Nil || out.SubjectID != "" || out.ProjectID != pid || out.KeyID != key {
			t.Error("request invented identity", out)
		}
		return c.SendStatus(204)
	})
	req := httptest.NewRequest("POST", "/identity?project_id="+other.String(), nil)
	req.Header.Set("X-User-ID", foreign.String())
	req.Header.Set("X-Owner-ID", owner.String())
	resp, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 {
		t.Fatal(resp.StatusCode)
	}
}
