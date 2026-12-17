package managementcore

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
)

func TestPGIndexActivationBindsEveryCommandToDurableOperationJob(t *testing.T) {
	for _, scenario := range []string{"unrelated-resource", "swapped-operation-resources", "changed-definition", "omitted-command"} {
		t.Run(scenario, func(t *testing.T) {
			db, p, _, collection, _, _, adapter, ctx := indexAdapterFixture(t)
			makeCommand := func(name, field string) management.Command {
				raw, _ := json.Marshal(map[string]any{"collection_id": collection, "name": name, "index_type": "single_field", "fields": []any{map[string]string{"field": field, "type": "string", "order": "asc"}}})
				return management.Command{ID: name, Method: "POST", Route: "/database/indexes", Spec: raw}
			}
			commands := []management.Command{makeCommand("first", "first")}
			if scenario == "swapped-operation-resources" || scenario == "omitted-command" {
				commands = append(commands, makeCommand("second", "second"))
			}
			op := uuid.New()
			var staged []management.Step
			if err := idxTx(t, db, func(tx *sql.Tx) error {
				var err error
				staged, err = adapter.StageTx(ctx, tx, p, op, commands)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if err := adapter.Prepare(ctx, p, op); err != nil {
				t.Fatal(err)
			}
			badSteps := append([]management.Step(nil), staged...)
			badCommands := append([]management.Command(nil), commands...)
			switch scenario {
			case "unrelated-resource":
				foreign := uuid.New()
				if _, err := db.Exec(`INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields) VALUES($1,$2,'notes','unrelated','single_field','[]')`, foreign, p); err != nil {
					t.Fatal(err)
				}
				badSteps[0].ResourceID = foreign.String()
			case "swapped-operation-resources":
				badSteps[0].ResourceID, badSteps[1].ResourceID = badSteps[1].ResourceID, badSteps[0].ResourceID
			case "changed-definition":
				badCommands[0] = makeCommand("first", "changed")
			case "omitted-command":
				badCommands = badCommands[:1]
			}
			if err := idxTx(t, db, func(tx *sql.Tx) error {
				_, err := adapter.ActivateTx(ctx, tx, p, op, badCommands, badSteps)
				return err
			}); err == nil {
				t.Fatal("unbound activation was accepted")
			}
			jobs, err := adapter.Jobs(ctx, p, op)
			if err != nil {
				t.Fatal(err)
			}
			for _, job := range jobs {
				if job.State != "prepared" {
					t.Fatalf("rejection changed durable job state %s", job.State)
				}
			}
			if err := idxTx(t, db, func(tx *sql.Tx) error { _, err := adapter.ActivateTx(ctx, tx, p, op, commands, staged); return err }); err != nil {
				t.Fatalf("valid operation binding rejected: %v", err)
			}
			if err := adapter.Retire(ctx, p, op); err != nil {
				t.Fatal(err)
			}
		})
	}
}
