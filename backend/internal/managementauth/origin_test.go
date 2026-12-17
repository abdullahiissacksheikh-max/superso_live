package managementauth

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestPGGrantOriginMigrationPreservesExistingExternalGrant(t *testing.T) {
	s, p, actor, _ := authFixture(t, Migrations[:1])
	token := approvedToken(t, s, p, actor, "127.0.0.1")
	if _, e := s.db.Exec(dashboardOriginMigration.SQL); e != nil {
		t.Fatal(e)
	}
	grant, e := s.authenticate(context.Background(), token.AccessToken, "127.0.0.1")
	if e != nil {
		t.Fatal("existing external grant rejected after additive migration", e)
	}
	var origin string
	var intent uuid.NullUUID
	if e = s.db.QueryRow(`SELECT origin,dashboard_intent_id FROM management_grants WHERE id=$1`, grant.ID).Scan(&origin, &intent); e != nil || origin != "external" || intent.Valid {
		t.Fatal("existing grant did not retain external origin")
	}
	if e = s.CheckGrant(context.Background(), grant.ID); e != nil {
		t.Fatal("existing external preflight changed", e)
	}
}

func TestPGInternalGrantOriginFailsClosedOnEveryGenericPath(t *testing.T) {
	s, p, actor, now := authFixture(t)
	ctx := context.Background()
	grant, intent := uuid.New(), uuid.New()
	raw, e := secret("smg_")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.db.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at,origin,dashboard_intent_id) VALUES($1,$2,$3,1,$4,$5,'["configuration.read"]','synthetic internal fixture',$6,'dashboard_intent',$7)`, grant, p, actor, s.opt.Audience, s.hash("grant", raw), now.Add(time.Hour), intent); e != nil {
		t.Fatal(e)
	}
	if _, e = s.authenticate(ctx, raw, "127.0.0.1"); errorCode(e) != "MANAGEMENT_UNAUTHENTICATED" {
		t.Fatal("internal grant accepted by public token authentication")
	}
	if e = s.CheckGrant(ctx, grant); errorCode(e) != "MANAGEMENT_UNAUTHENTICATED" {
		t.Fatal("internal grant accepted by generic preflight")
	}
	called := false
	s.opt.CurrentOwnerTx = func(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int64) error { called = true; return nil }
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.FenceGrantTx(ctx, tx, grant, p, actor, []string{"configuration.read"}); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal("internal grant accepted by generic commit fence")
	}
	tx.Rollback()
	if called {
		t.Fatal("internal grant reached owner callback without a bound internal port")
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/v1/management/projects/:projectId/probe", s.RequireProject("configuration.read"), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	req := httptest.NewRequest("GET", "/v1/management/projects/"+p.String()+"/probe", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	response, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal("raw HTTP internal grant accepted")
	}
	app.Post("/v1/management/revoke", s.transport, s.selfRevoke)
	revokeRequest := httptest.NewRequest("POST", "/v1/management/revoke", nil)
	revokeRequest.Header.Set("Authorization", "Bearer "+raw)
	revokeResponse, e := app.Test(revokeRequest)
	if e != nil {
		t.Fatal(e)
	}
	revokeResponse.Body.Close()
	if revokeResponse.StatusCode != 401 {
		t.Fatal("internal token accepted by public self-revocation")
	}
	var revoked bool
	if e = s.db.QueryRow(`SELECT revoked_at IS NOT NULL FROM management_grants WHERE id=$1`, grant).Scan(&revoked); e != nil || revoked {
		t.Fatal("public self-revocation changed internal grant")
	}
	for _, statement := range []string{`UPDATE management_grants SET origin='external',dashboard_intent_id=NULL WHERE id=$1`, `UPDATE management_grants SET dashboard_intent_id=gen_random_uuid() WHERE id=$1`} {
		if _, e = s.db.Exec(statement, grant); e == nil {
			t.Fatal("grant origin/intent mutation accepted")
		}
	}
	// Revocation remains possible; the immutable origin must not block recovery.
	if e = s.Revoke(ctx, p, actor, grant, false, "origin-owner-revoke"); e != nil {
		t.Fatal("revocation blocked", e)
	}
}

func TestPGGrantOriginConstraintsRejectIncompleteDiscriminators(t *testing.T) {
	s, p, actor, now := authFixture(t)
	for _, tc := range []struct {
		origin string
		intent any
	}{{"external", uuid.New()}, {"dashboard_intent", nil}, {"unknown", nil}} {
		_, e := s.db.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at,origin,dashboard_intent_id)VALUES($1,$2,$3,1,$4,$5,'[]','invalid fixture',$6,$7,$8)`, uuid.New(), p, actor, s.opt.Audience, uuid.NewString(), now.Add(time.Hour), tc.origin, tc.intent)
		if e == nil {
			t.Fatal("invalid origin discriminator accepted")
		}
	}
}
