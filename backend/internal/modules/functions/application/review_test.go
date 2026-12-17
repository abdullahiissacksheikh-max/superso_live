package application_test

import (
	"context"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
)

// Reviewer trusted custody/waiter fixtures verify HTTP contracts only; no
// function handler, encrypted result service or runtime is qualified/executed.
func TestReviewInvokeOnlyScopeCanWaitWithoutGeneralReadPermission(t *testing.T) {
	f := setup(t)
	if _, e := f.db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke"]' WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	a, _, _, _ := app(f)
	status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":null,"mode":"sync"}`, nil)
	if status != 202 {
		t.Errorf("valid invoke-only sync request unexpectedly needs execution-read scope: status=%d code=%s", status, errorCode(body))
	}
	var id string
	if e := f.db.QueryRowContext(context.Background(), `SELECT id::text FROM functions_executions WHERE project_id=$1`, f.p.ProjectID).Scan(&id); e != nil {
		t.Fatal(e)
	}
	if status, _ = requestHTTP(t, a, "GET", "/v1/functions/executions/"+id, "", nil); status != 403 {
		t.Fatal("A02 read scope was widened", status)
	}
}
func TestReviewSyncExpiredResultUsesCanonicalInvokeStatus(t *testing.T) {
	f := setup(t)
	a, _, results, waiter := app(f)
	results.expired = true
	waiter.state = "succeeded"
	status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":null,"mode":"sync"}`, nil)
	if status != 202 && status != 503 {
		t.Fatal("A01 returned unsupported expiry status (410 belongs to A03)", status, errorCode(body))
	}
	var id string
	if e := f.db.QueryRow(`SELECT id::text FROM functions_executions WHERE project_id=$1`, f.p.ProjectID).Scan(&id); e != nil {
		t.Fatal(e)
	}
	if status, body = requestHTTP(t, a, "GET", "/v1/functions/executions/"+id+"/result", "", nil); status != 410 || errorCode(body) != "RESULT_EXPIRED" {
		t.Fatal("A03 lost canonical expiry semantics", status, errorCode(body))
	}
}

type reviewOperationResults struct {
	inner fixtureResults
	seen  []string
}

func (r *reviewOperationResults) Read(ctx context.Context, p execution.Principal, e execution.Execution, op string) (application.Result, error) {
	r.seen = append(r.seen, op)
	return r.inner.Read(ctx, p, e, op)
}
func TestReviewCompletedInvokeUsesInvokeAuthorityAndResultReadKeepsReadScope(t *testing.T) {
	f := setup(t)
	if _, e := f.db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke"]' WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	reader := &reviewOperationResults{inner: fixtureResults{output: json.RawMessage("null")}}
	a := fiber.New()
	application.Register(a.Group("/v1"), application.Handler{Service: &f.store, Actors: fixtureActors{f.p}, Inputs: &fixtureCustody{object: f.input}, Results: reader, Waiter: &fixtureWaiter{db: f.db, state: "succeeded"}})
	status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":null,"mode":"sync"}`, nil)
	if status != 200 || len(reader.seen) != 1 || reader.seen[0] != "A01" {
		t.Fatal("completed invoke required read scope or lost operation binding", status, errorCode(body), reader.seen)
	}
	data := body["data"].(map[string]any)
	if data["kind"] != "completed" {
		t.Fatal("synchronous completed outcome missing")
	}
	result := data["result"].(map[string]any)
	if v, ok := result["output"]; !ok || v != nil {
		t.Fatal("explicit JSON null was lost")
	}
	id := data["execution"].(map[string]any)["id"].(string)
	path := "/v1/functions/executions/" + id + "/result"
	if status, _ = requestHTTP(t, a, "GET", path, "", nil); status != 403 || len(reader.seen) != 1 {
		t.Fatal("A03 read scope widened", status)
	}
	if _, e := f.db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke","functions:read-execution"]' WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	if status, _ = requestHTTP(t, a, "GET", path, "", nil); status != 200 || len(reader.seen) != 2 || reader.seen[1] != "A03" {
		t.Fatal("authorized A03 operation binding", status, reader.seen)
	}
}
