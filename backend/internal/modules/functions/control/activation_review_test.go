package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/persistence"
)

// Qualified activation is simulated; these tests inspect native metadata/cache
// boundaries, not actual artifact or worker readiness.
func TestReviewNativeActivationRejectsCorruptReplayProjection(t *testing.T) {
	s, p, fid, did, _ := activationFixture(t)
	s.ActivationValidator = func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
		return false, nil
	}
	key := uuid.New()
	ctx := context.Background()
	if _, err := s.ActivateDeployment(ctx, p, fid, did, key, Activation{0}); err != nil {
		t.Fatal(err)
	}
	var original []byte
	if err := s.DB.QueryRow(`SELECT response_metadata FROM functions_idempotency WHERE operation='M27' AND key=$1`, key).Scan(&original); err != nil {
		t.Fatal(err)
	}
	mutations := []struct {
		name   string
		change func(map[string]any) any
	}{
		{"empty", func(map[string]any) any { return map[string]any{} }},
		{"null", func(map[string]any) any { return nil }},
		{"missing-required-false", func(m map[string]any) any { delete(m, "cancel_requested"); return m }},
		{"foreign-project", func(m map[string]any) any { m["project_id"] = uuid.NewString(); return m }},
		{"foreign-deployment", func(m map[string]any) any { m["id"] = uuid.NewString(); return m }},
		{"foreign-function", func(m map[string]any) any { m["function_id"] = uuid.NewString(); return m }},
		{"foreign-version", func(m map[string]any) any { m["version_id"] = uuid.NewString(); return m }},
		{"foreign-configuration", func(m map[string]any) any { m["configuration_id"] = uuid.NewString(); return m }},
		{"environment", func(m map[string]any) any { m["environment"] = "production"; return m }},
		{"nonactivation-state", func(m map[string]any) any { m["state"] = "superseded"; return m }},
		{"canceled", func(m map[string]any) any { m["cancel_requested"] = true; return m }},
		{"unknown", func(m map[string]any) any { m["private"] = true; return m }},
	}
	for _, tt := range mutations {
		t.Run(tt.name, func(t *testing.T) {
			var data map[string]any
			if err := json.Unmarshal(original, &data); err != nil {
				t.Fatal(err)
			}
			corrupt, _ := json.Marshal(tt.change(data))
			if _, err := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=$2 WHERE operation='M27' AND key=$1`, key, corrupt); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ActivateDeployment(ctx, p, fid, did, key, Activation{0}); err == nil {
				t.Error("corrupt cached activation returned as accepted wire result")
			}
		})
	}
}

func TestReviewNativeActivationHistoricalReplayDoesNotReactivateDisabledFunction(t *testing.T) {
	s, p, fid, a, b := activationFixture(t)
	ctx := context.Background()
	s.ActivationValidator = func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
		return false, nil
	}
	key := uuid.New()
	original, err := s.ActivateDeployment(ctx, p, fid, a, key, Activation{0})
	if err != nil {
		t.Fatal(err)
	}
	// Approved readiness plans are immutable. Create a fresh generation1 plan
	// rather than rewriting the original synthetic generation0 deployment.
	if err = s.DB.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) SELECT project_id,environment,function_id,version_id,configuration_id,'ready',1 FROM functions_deployments WHERE id=$1 RETURNING id`, b).Scan(&b); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ActivateDeployment(ctx, p, fid, b, uuid.New(), Activation{1}); err != nil {
		t.Fatal(err)
	}
	// An owner disable is represented by its committed metadata fence. No physical
	// lease or sandbox exists in this explicitly synthetic activation graph.
	if _, err = s.DB.Exec(`UPDATE functions_functions SET generation=generation+1,policy_epoch=policy_epoch+1,state='disabled',enabled=false,active_deployment_id=NULL WHERE id=$1`, fid); err != nil {
		t.Fatal(err)
	}
	got, err := s.ActivateDeployment(ctx, p, fid, a, key, Activation{0})
	if err != nil || got != original {
		t.Fatalf("immutable historical replay changed %+v %v", got, err)
	}
	var unchanged bool
	if err = s.DB.QueryRow(`SELECT generation=3 AND state='disabled' AND NOT enabled AND active_deployment_id IS NULL FROM functions_functions WHERE id=$1`, fid).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal("historical reply reactivated authority", err)
	}
}
