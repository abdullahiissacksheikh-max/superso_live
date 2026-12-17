package execution_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
)

// Application-operation A04 against real disposable SQL; subject/input/runtime
// qualifications come only from the explicitly SIMULATED existing fixture.
func TestReviewApplicationCancellationRejectsMalformedReplay(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	accepted, e := f.store.Admit(ctx, f.p, f.request())
	if e != nil {
		t.Fatal(e)
	}
	key := uuid.New()
	original, e := f.store.Cancel(ctx, f.p, accepted.Execution.ID, key, "stop")
	if e != nil {
		t.Fatal(e)
	}
	body, e := json.Marshal(original)
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"invalid-state", "null-id", "missing-required", "unknown-field", "alias", "negative-attempt", "wrong-project", "wrong-deployment", "malformed-error"} {
		t.Run(mode, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if e := json.Unmarshal(body, &fields); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "invalid-state":
				fields["state"] = json.RawMessage(`"invalid-state"`)
			case "null-id":
				fields["id"] = json.RawMessage(`null`)
			case "missing-required":
				delete(fields, "cancel_requested")
			case "unknown-field":
				fields["tenant_result"] = json.RawMessage(`true`)
			case "alias":
				fields["State"] = fields["state"]
			case "negative-attempt":
				fields["attempt_count"] = json.RawMessage(`-1`)
			case "wrong-project":
				fields["project_id"], _ = json.Marshal(uuid.New())
			case "wrong-deployment":
				fields["deployment_id"], _ = json.Marshal(uuid.New())
			case "malformed-error":
				fields["error_code"] = json.RawMessage(`"private unsafe error"`)
			}
			raw, _ := json.Marshal(fields)
			if _, e := f.db.Exec(`UPDATE functions_idempotency SET response_metadata=$3 WHERE operation='A04' AND project_id=$1 AND key=$2`, f.p.ProjectID, key, raw); e != nil {
				t.Fatal(e)
			}
			if _, e := f.store.Cancel(ctx, f.p, original.ID, key, "stop"); !errors.Is(e, execution.ErrUnavailable) {
				t.Fatalf("malformed %s cache accepted: %v", mode, e)
			}
		})
	}
	if _, e = f.db.Exec(`UPDATE functions_idempotency SET response_metadata=$3,response_status=200 WHERE operation='A04' AND project_id=$1 AND key=$2`, f.p.ProjectID, key, body); e != nil {
		t.Fatal(e)
	}
	if got, e := f.store.Cancel(ctx, f.p, original.ID, key, "stop"); e != nil || got != original {
		t.Fatal("valid historical 200 JSONB replay lost", e)
	}
	if _, e = f.store.Cancel(ctx, f.p, original.ID, key, "changed reason"); !errors.Is(e, execution.ErrConflict) {
		t.Fatal("changed request replay", e)
	}
}
