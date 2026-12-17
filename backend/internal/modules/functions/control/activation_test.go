package control

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/persistence"
	pkgauth "superso.io/core/pkg/auth"
)

func activationFixture(t *testing.T, knownVersion ...bool) (*Store, Principal, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	s, p, fid := retentionFixture(t)
	if _, e := s.PutQuotas(context.Background(), p, uuid.New(), QuotaPut{2, 100, 1073741824, 1}); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := s.DB.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	// This is operator-seeded synthetic readiness metadata. The fixture validator
	// never proves a real signed artifact or sandbox/worker qualification.
	var rid uuid.UUID
	if e := s.DB.QueryRow(`UPDATE functions_runtimes SET status='qualified' WHERE id=(SELECT runtime_id FROM functions_functions WHERE id=$1) RETURNING id`, fid).Scan(&rid); e != nil {
		t.Fatal(e)
	}
	o := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','activation-source',repeat('1',64),0,'verified') RETURNING id`, p.ProjectID)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, p.ProjectID, fid, o)
	b := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, p.ProjectID, fid, source, rid)
	a := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,'development','artifact','activation-artifact',repeat('2',64),1,'verified','uncharged',0) RETURNING id`, p.ProjectID)
	tx, e := s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	l := accounting.Ledger{}
	hold, e := l.ReserveDirect(context.Background(), tx, accounting.Scope{ProjectID: p.ProjectID, Environment: "development"}, 1)
	if e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = l.ChargeDirect(context.Background(), tx, hold, a); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	var v uuid.UUID
	if len(knownVersion) > 0 && knownVersion[0] {
		// New live preparation requires actual canonical retained identity. The
		// archive/host qualification remains explicitly simulated in this fixture.
		v = testutil.SignedVersion(t, s.DB, p.ProjectID, fid, b, rid, a, 1)
	} else {
		// Existing historical activation/replay tests retain their legacy inputs.
		v = id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, p.ProjectID, fid, b, rid, a)
	}
	c := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('3',64)) RETURNING id`, p.ProjectID, fid)
	deploy := func() uuid.UUID {
		return id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) VALUES($1,'development',$2,$3,$4,'ready',0) RETURNING id`, p.ProjectID, fid, v, c)
	}
	return s, p, fid, deploy(), deploy()
}

func TestNativeActivationReusesAtomicCASAndPreservesOldPointer(t *testing.T) {
	s, p, fid, a, b := activationFixture(t)
	ctx := context.Background()
	if _, e := s.ActivateDeployment(ctx, p, fid, a, uuid.New(), Activation{0}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("ready SQL flag bypassed missing validator", e)
	}
	if _, e := s.ActivateDeployment(ctx, Principal{p.ProjectID, uuid.New()}, fid, a, uuid.New(), Activation{0}); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign owner", e)
	}
	s.ActivationValidator = func(_ context.Context, _ *sql.Tx, scope persistence.Scope, f, d uuid.UUID) (bool, error) {
		if scope.ProjectID != p.ProjectID || scope.OwnerID != p.DeveloperID || f != fid || (d != a && d != b) {
			return false, errors.New("synthetic qualifier binding")
		}
		return false, nil
	}
	type result struct {
		id, key uuid.UUID
		value   persistence.Deployment
		e       error
	}
	ch := make(chan result, 2)
	var wg sync.WaitGroup
	for _, did := range []uuid.UUID{a, b} {
		wg.Add(1)
		go func(d uuid.UUID) {
			defer wg.Done()
			key := uuid.New()
			v, e := s.ActivateDeployment(ctx, p, fid, d, key, Activation{0})
			ch <- result{d, key, v, e}
		}(did)
	}
	wg.Wait()
	close(ch)
	var winner result
	success, conflict := 0, 0
	for r := range ch {
		if r.e == nil {
			winner = r
			success++
		} else if errors.Is(r.e, ErrConflict) {
			conflict++
		} else {
			t.Fatal(r.e)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatal("activation CAS", success, conflict)
	}
	if v, e := s.ActivateDeployment(ctx, p, fid, winner.id, winner.key, Activation{0}); e != nil || v != winner.value {
		t.Fatal("immutable activation replay", v, e)
	}
	other := a
	if other == winner.id {
		other = b
	}
	if _, e := s.ActivateDeployment(ctx, p, fid, other, winner.key, Activation{0}); !errors.Is(e, ErrConflict) {
		t.Fatal("path-bound replay", e)
	}
	var replacement uuid.UUID
	if e := s.DB.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) SELECT project_id,environment,function_id,version_id,configuration_id,'ready',1 FROM functions_deployments WHERE id=$1 RETURNING id`, other).Scan(&replacement); e != nil {
		t.Fatal(e)
	}
	s.ActivationValidator = func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
		return false, ErrUnavailable
	}
	if _, e := s.ActivateDeployment(ctx, p, fid, replacement, uuid.New(), Activation{1}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("failed fresh validation", e)
	}
	var current uuid.UUID
	var generation int
	if e := s.DB.QueryRow(`SELECT active_deployment_id,generation FROM functions_functions WHERE id=$1`, fid).Scan(&current, &generation); e != nil || current != winner.id || generation != 1 {
		t.Fatal("failed replacement changed working pointer", e)
	}
	if _, e := s.DB.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, p.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.ActivateDeployment(ctx, p, fid, winner.id, winner.key, Activation{0}); !errors.Is(e, ErrConflict) {
		t.Fatal("cached reply bypassed project deletion fence", e)
	}
}

func TestNativeActivationHTTPRequiresExactOwnerContract(t *testing.T) {
	s, p, fid, did, _ := activationFixture(t)
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("activation-synthetic-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	path := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/deployments/" + did.String() + "/activate"
	for _, tt := range []struct {
		name, body, query, origin string
		key                       bool
		want                      int
	}{
		{"missing-generation", `{}`, "", "", true, 400},
		{"case-alias", `{"Expected_generation":0}`, "", "", true, 400},
		{"duplicate", `{"expected_generation":0,"expected_generation":1}`, "", "", true, 400},
		{"null", `{"expected_generation":null}`, "", "", true, 400},
		{"negative", `{"expected_generation":-1}`, "", "", true, 400},
		{"missing-key", `{"expected_generation":0}`, "", "", false, 400},
		{"foreign-origin", `{"expected_generation":0}`, "", "https://foreign.invalid", true, 403},
		{"unknown-query", `{"expected_generation":0}`, "?force=true", "", true, 400},
		{"unqualified-ready", `{"expected_generation":0}`, "", "", true, 503},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", path+tt.query, strings.NewReader(tt.body))
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set("Content-Type", "application/json")
			if tt.key {
				r.Header.Set("Idempotency-Key", uuid.NewString())
			}
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%d want%d %s", resp.StatusCode, tt.want, b)
			}
		})
	}
}
