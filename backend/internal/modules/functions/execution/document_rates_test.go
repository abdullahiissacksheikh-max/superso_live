package execution

import (
	"context"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"testing"
)

func TestProducerRollingWindowIncludesEveryGraph(t *testing.T) {
	db, _ := testutil.New(t)
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := tx.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE TEMP TABLE functions_executions(id uuid, project_id uuid, environment text, function_id uuid, actor_type text,created_at timestamptz)")
	exec("CREATE TEMP TABLE functions_deliveries(project_id uuid,environment text,trigger_id uuid,execution_id uuid)")
	for _, column := range []string{"execution_id", "http_execution_id", "document_execution_id"} {
		if column != "execution_id" {
			exec("ALTER TABLE functions_deliveries ADD COLUMN " + column + " uuid")
		}
		r := TriggerRequest{ProjectID: uuid.New(), FunctionID: uuid.New(), TriggerID: uuid.New(), Environment: "development"}
		exec("INSERT INTO functions_executions SELECT gen_random_uuid(),$1,'development',$2,'trigger',clock_timestamp()-interval '40 seconds' FROM generate_series(1,10)", r.ProjectID, r.FunctionID)
		exec("INSERT INTO functions_deliveries(project_id,environment,trigger_id,"+column+") SELECT project_id,environment,$1,id FROM functions_executions WHERE project_id=$2", r.TriggerID, r.ProjectID)
		if e := triggerRates(context.Background(), tx, r, 60); e != ErrRate {
			t.Fatalf("%s rate: %v", column, e)
		}
	}
}
