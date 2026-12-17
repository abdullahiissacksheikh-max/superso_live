package nativeauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	keys "superso.io/core/internal/modules/apikey/migrations"
	keyrepo "superso.io/core/internal/modules/apikey/repository"
	auth "superso.io/core/internal/modules/auth/migrations"
	authmodel "superso.io/core/internal/modules/auth/model"
	extmiddleware "superso.io/core/internal/modules/extauth/middleware"
	extauth "superso.io/core/internal/modules/extauth/migrations"
	extsvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

func TestNativeAPIKeyAndUserTokenBoundary(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), keys.All...)
	all = append(all, auth.All[:4]...)
	all = append(all, extauth.All...)
	all = append(all, auth.All[4:]...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	var owner, pid, keyID uuid.UUID
	if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('native-auth@example.invalid','fixture','Native','native-auth') RETURNING id`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Native','native-auth') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	const rawKey = "synthetic-native-api-key-fixture-only"
	hash := sha256.Sum256([]byte(rawKey))
	if e := db.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Native',$2,'fixture',$3,'["read","write","functions:invoke","functions:read-execution"]',true) RETURNING id`, pid, owner, hex.EncodeToString(hash[:])).Scan(&keyID); e != nil {
		t.Fatal(e)
	}
	user := authmodel.AuthUser{ProjectID: pid, Provider: "email", PublicID: authmodel.GeneratePublicID()}
	if e := db.QueryRow(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,$2,'email') RETURNING id`, pid, user.PublicID).Scan(&user.ID); e != nil {
		t.Fatal(e)
	}
	secret := strings.Repeat("native-user-token-fixture-", 2)
	token, _, e := extsvc.NewJWTService(secret, pid).IssueAccessTokenWithPolicy(&user, extsvc.AccessTokenPolicy{TTL: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	wrongUser := user
	wrongUser.ProjectID = uuid.New()
	wrongToken, _, e := extsvc.NewJWTService(secret, wrongUser.ProjectID).IssueAccessTokenWithPolicy(&wrongUser, extsvc.AccessTokenPolicy{TTL: time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	resolver := Resolver{DB: db.DB}
	authority := Authority{}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Set("Cache-Control", "no-store"); return c.Next() })
	app.Get("/identity", extmiddleware.APIKeyMiddleware(keyrepo.NewAPIKeyRepository(db), "functions:read-execution"), extmiddleware.OptionalUserAuthMiddleware(secret), func(c *fiber.Ctx) error {
		p, e := resolver.Resolve(c, "A02")
		if e != nil {
			return c.SendStatus(403)
		}
		if p.OwnerID != uuid.Nil || p.ProjectID != pid || p.KeyID != keyID {
			t.Error("native principal changed source")
		}
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback()
		if e = authority.Authorize(ctx, tx, p, "status"); e != nil {
			return c.SendStatus(403)
		}
		return c.SendStatus(204)
	})
	request := func(key, bearer string, want int) {
		t.Helper()
		req := httptest.NewRequest("GET", "/identity", nil)
		if key != "" {
			req.Header.Set("X-API-Key", key)
		}
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("identity status=%d want=%d", resp.StatusCode, want)
		}
	}
	request("", "", 401)
	request(rawKey, "", 204)
	request(rawKey, token, 204)
	request(rawKey, wrongToken, 401)
	if _, e = db.Exec(`UPDATE api_keys SET trusted_server=false WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	request(rawKey, "", 403)
	request(rawKey, token, 204)
	if _, e = db.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, user.ID); e != nil {
		t.Fatal(e)
	}
	request(rawKey, token, 403)
	if _, e = db.Exec(`UPDATE auth_users SET disabled=false,deleted_at=clock_timestamp() WHERE id=$1`, user.ID); e != nil {
		t.Fatal(e)
	}
	request(rawKey, token, 403)
	if _, e = db.Exec(`UPDATE api_keys SET permissions='["functions:invoke"]' WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	request(rawKey, token, 403)

	// Inline A01 status authority uses invocation permission without granting
	// standalone A02/A03 reads to that same key.
	if _, e = db.Exec(`UPDATE auth_users SET disabled=false,deleted_at=NULL WHERE id=$1`, user.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke"]' WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	principal := execution.Principal{ProjectID: pid, KeyID: keyID, Environment: "development", SubjectID: user.ID.String()}
	if e = authority.Authorize(ctx, tx, principal, "invoke-status"); e != nil {
		tx.Rollback()
		t.Fatal("inline invocation authority denied", e)
	}
	if e = authority.Authorize(ctx, tx, principal, "status"); !errors.Is(e, execution.ErrDenied) {
		tx.Rollback()
		t.Fatal("invocation authority widened read scope", e)
	}
	tx.Rollback()
	// Native middleware's documented async last-used update is fixture metadata.
	// Wait for its actual row write before this owned DB is stopped.
	deadline := time.Now().Add(time.Second)
	for {
		var used bool
		if e = db.QueryRow(`SELECT last_used_at IS NOT NULL FROM api_keys WHERE id=$1`, keyID).Scan(&used); e != nil {
			t.Fatal(e)
		}
		if used {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("native usage update missing")
		}
		time.Sleep(time.Millisecond)
	}
	if e = authority.Qualify(ctx, nil, execution.Principal{}, execution.DeploymentAuthority{}); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatal("missing runtime qualifier accepted")
	}
}
func TestMissingNativeAdaptersDeny(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		_, e := (Resolver{}).Resolve(c, "A01")
		if !errors.Is(e, execution.ErrUnavailable) {
			t.Fatal("missingDB didnotdeny")
		}
		return c.SendStatus(204)
	})
	resp, e := app.Test(httptest.NewRequest("GET", "/", nil))
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if e := (Authority{}).Authorize(context.Background(), nil, execution.Principal{}, "admit"); !errors.Is(e, execution.ErrDenied) {
		t.Fatal("missingtx didnotdeny")
	}
}
