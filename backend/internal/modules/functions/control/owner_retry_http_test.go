package control

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestOwnerRetryHTTPNativeOwnerEnvelopeAndReplay(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	registerOwnerRetry(app.Group("/api/v1"), s.ExecutionPlane)
	base := fmt.Sprintf("/api/v1/projects/%s/functions/%s", p.ProjectID, fid)
	status, body := ownerRequest(t, app, token, "POST", base+"/invoke", `{"input":{"owner":"retry"},"mode":"async"}`, uuid.NewString(), "")
	if status != 202 {
		t.Fatal("source invocation", status, string(body))
	}
	var a struct {
		Data struct {
			Execution struct {
				ID uuid.UUID `json:"id"`
			} `json:"execution"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &a) != nil || a.Data.Execution.ID == uuid.Nil {
		t.Fatal("source ID", string(body))
	}
	source := a.Data.Execution.ID
	if status, body = ownerRequest(t, app, token, "POST", base+"/executions/"+source.String()+"/cancel", `{"reason":"synthetic unstarted"}`, uuid.NewString(), ""); status != 202 {
		t.Fatal("cancel", status, string(body))
	}
	path := base + "/executions/" + source.String() + "/retry"
	key := uuid.NewString()
	status, body = ownerRequest(t, app, token, "POST", path, `{"acknowledge_duplicate_risk":true}`, key, "")
	if status != 202 {
		t.Fatal("retry", status, string(body))
	}
	var result struct {
		Data struct {
			ID    uuid.UUID `json:"id"`
			State string    `json:"state"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &result) != nil || result.Data.ID == uuid.Nil || result.Data.ID == source || result.Data.State != "queued" || strings.Contains(string(body), `"kind"`) {
		t.Fatal("execution-only canonical envelope", string(body))
	}
	status, again := ownerRequest(t, app, token, "POST", path, `{"acknowledge_duplicate_risk":true}`, key, "")
	if status != 202 || string(again) != string(body) {
		t.Fatal("exact retry replay", status, string(again))
	}
}
func TestOwnerRetryHTTPRejectsMalformedRiskAndOrigin(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	registerOwnerRetry(app.Group("/api/v1"), s.ExecutionPlane)
	path := fmt.Sprintf("/api/v1/projects/%s/functions/%s/executions/%s/retry", p.ProjectID, fid, uuid.New())
	for _, body := range []string{`{}`, `{"acknowledge_duplicate_risk":false}`, `{"acknowledge_duplicate_risk":null}`, `{"acknowledge_duplicate_risk":"true"}`, `{"acknowledge_duplicate_risk":true,"subject_id":"forged"}`} {
		status, b := ownerRequest(t, app, token, "POST", path, body, uuid.NewString(), "")
		if status != 400 {
			t.Fatal("invalid risk body", body, status, string(b))
		}
	}
	if status, b := ownerRequest(t, app, token, "POST", path, `{"acknowledge_duplicate_risk":true}`, uuid.NewString(), "https://hostile.example.invalid"); status != 403 {
		t.Fatal("origin", status, string(b))
	}
	if status, b := ownerRequest(t, app, "", "POST", path, `{"acknowledge_duplicate_risk":true}`, uuid.NewString(), ""); status != 401 {
		t.Fatal("owner auth", status, string(b))
	}
	if status, b := ownerRequest(t, app, token, "POST", path, `{"acknowledge_duplicate_risk":true}`, "", ""); status != 400 {
		t.Fatal("missing idempotency key", status, string(b))
	}
}
