package control

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

// Fake dependency behavior exercises mandatory interface presence only. The
// native owner JWT/SQL service remains real; no wait, result or handler executes.
type reviewOwnerWaiter struct{}

func (*reviewOwnerWaiter) Wait(context.Context, execution.Principal, uuid.UUID) error {
	return application.ErrPending
}

func TestReviewOwnerExecutionRequiresExactExistingFunctionParent(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/"
	status, body := ownerRequest(t, app, token, "POST", base+fid.String()+"/invoke", `{"input":null,"mode":"async"}`, uuid.NewString(), "")
	var reply struct {
		Data application.Outcome `json:"data"`
	}
	if status != 202 || json.Unmarshal(body, &reply) != nil {
		t.Fatalf("admit %d %s", status, body)
	}
	var other uuid.UUID
	if e := s.DB.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT project_id,environment,'other-real-parent',runtime_id,'draft' FROM functions_functions WHERE id=$1 RETURNING id`, fid).Scan(&other); e != nil {
		t.Fatal(e)
	}
	path := base + other.String() + "/executions/" + reply.Data.Execution.ID.String()
	for _, suffix := range []string{"/result", "/cancel"} {
		method, payload, key := "GET", "", ""
		if suffix == "/cancel" {
			method, payload, key = "POST", `{"reason":"wrong parent"}`, uuid.NewString()
		}
		status, body = ownerRequest(t, app, token, method, path+suffix, payload, key, "")
		if status != 404 {
			t.Errorf("existing wrong function %s: %d %s", suffix, status, body)
		}
	}
	var queued bool
	if e := s.DB.QueryRow(`SELECT state='queued' AND cancel_requested_at IS NULL FROM functions_executions WHERE id=$1`, reply.Data.Execution.ID).Scan(&queued); e != nil || !queued {
		t.Fatal("wrong parent changed execution", e)
	}
}

func TestReviewOwnerExecutionCrossDatabaseInjectionFailsClosed(t *testing.T) {
	s, p, fid, _, token := ownerHTTPFixture(t)
	foreign, _ := testutil.New(t)
	s.ExecutionPlane.DB = foreign.DB
	s.ExecutionPlane.Service.DB = foreign.DB
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, strings.Repeat("owner-execution-fixture-", 2))
	status, body := ownerRequest(t, app, token, "POST", "/api/v1/projects/"+p.ProjectID.String()+"/functions/"+fid.String()+"/invoke", `{"input":null,"mode":"async"}`, uuid.NewString(), "")
	if status != 503 {
		t.Fatalf("cross-database plane %d %s", status, body)
	}
	var n int
	if e := s.DB.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&n); e != nil || n != 0 {
		t.Fatal("cross-database injection mutated management database", e, n)
	}
}

func TestReviewOwnerCancellationRejectsMalformedSharedReplayMetadata(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String()
	status, body := ownerRequest(t, app, token, "POST", base+"/invoke", `{"input":null,"mode":"async"}`, uuid.NewString(), "")
	var reply struct {
		Data application.Outcome `json:"data"`
	}
	if status != 202 || json.Unmarshal(body, &reply) != nil {
		t.Fatalf("admit %d %s", status, body)
	}
	path := base + "/executions/" + reply.Data.Execution.ID.String() + "/cancel"
	key := uuid.NewString()
	status, body = ownerRequest(t, app, token, "POST", path, `{"reason":"stop"}`, key, "")
	if status != 202 {
		t.Fatalf("cancel %d %s", status, body)
	}
	if _, e := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{state}','"invalid-wire-state"') WHERE project_id=$1 AND operation='M37' AND key=$2`, p.ProjectID, key); e != nil {
		t.Fatal(e)
	}
	status, body = ownerRequest(t, app, token, "POST", path, `{"reason":"stop"}`, key, "")
	if status != 503 {
		t.Errorf("malformed shared cancellation replay escaped: %d %s", status, body)
	}
}

type reviewOwnerResults struct{}

func (*reviewOwnerResults) Read(context.Context, execution.Principal, execution.Execution, string) (application.Result, error) {
	return application.Result{}, application.ErrUnavailable
}

func TestReviewOwnerSyncRejectsTypedNilCapabilitiesBeforeAdmission(t *testing.T) {
	for _, kind := range []string{"waiter", "results"} {
		t.Run(kind, func(t *testing.T) {
			s, p, fid, app, token := ownerHTTPFixture(t)
			s.ExecutionPlane.Waiter = &reviewOwnerWaiter{}
			s.ExecutionPlane.Results = &reviewOwnerResults{}
			if kind == "waiter" {
				s.ExecutionPlane.Waiter = (*reviewOwnerWaiter)(nil)
			} else {
				s.ExecutionPlane.Results = (*reviewOwnerResults)(nil)
			}
			path := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/invoke"
			status, body := ownerRequest(t, app, token, "POST", path, `{"input":null,"mode":"sync"}`, uuid.NewString(), "")
			if status != 503 {
				t.Errorf("absent typed %s accepted: %d %s", kind, status, body)
			}
			var n int
			if e := s.DB.QueryRow(`SELECT count(*) FROM functions_executions WHERE project_id=$1`, p.ProjectID).Scan(&n); e != nil {
				t.Fatal(e)
			}
			if n != 0 {
				t.Errorf("absent %s still admitted durable execution", kind)
			}
		})
	}
}
