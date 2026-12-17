package control

import (
	"fmt"
	"github.com/google/uuid"
	"testing"
)

func TestOwnerRetryRecoveryCanonicalRegistrationRejectsWireAmbiguity(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	// Deliberately do not register the route manually: verify native RegisterOwner.
	path := fmt.Sprintf("/api/v1/projects/%s/functions/%s/executions/%s/retry", p.ProjectID, fid, uuid.New())
	for _, c := range []struct{ suffix, body string }{
		{"", `{"acknowledge_duplicate_risk":true,"acknowledge_duplicate_risk":false}`},
		{"", `{"ACKNOWLEDGE_DUPLICATE_RISK":true}`},
		{"?force=true", `{"acknowledge_duplicate_risk":true}`},
	} {
		status, body := ownerRequest(t, app, token, "POST", path+c.suffix, c.body, uuid.NewString(), "")
		if status != 400 {
			t.Fatal("ambiguous owner retry body/query", status, string(body))
		}
	}
	var n int
	if e := s.DB.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&n); e != nil || n != 0 {
		t.Fatal("wire denial created execution", n, e)
	}
}
