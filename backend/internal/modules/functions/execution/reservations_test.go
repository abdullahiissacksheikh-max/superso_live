package execution_test

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
)

func TestEntirePinnedReservationProfileRequiredBeforeSettlement(t *testing.T) {
	for _, mode := range []string{"cancel", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			out, err := f.store.Admit(ctx, f.p, f.request())
			if err != nil {
				t.Fatal(err)
			}
			if mode == "timeout" {
				if _, err = f.db.Exec(`WITH e AS (UPDATE functions_executions SET deadline_at=clock_timestamp()-interval '1 second' WHERE id=$1 RETURNING deadline_at), j AS (UPDATE functions_jobs SET deadline_at=e.deadline_at FROM e WHERE execution_id=$1) UPDATE functions_reservations SET expires_at=e.deadline_at FROM e WHERE execution_id=$1`, out.Execution.ID); err != nil {
					t.Fatal(err)
				}
			}
			var original []byte
			if err = f.db.QueryRow(`SELECT budget FROM functions_reservations WHERE execution_id=$1`, out.Execution.ID).Scan(&original); err != nil {
				t.Fatal(err)
			}
			for _, mutation := range []string{`'{"storage_bytes":0}'`, `'{"storage_bytes":-1}'`, `'{"max_attempts":0}'`, `'{"max_attempts":2}'`, `'{"cpu_ms":0}'`, `'{"memory_mib_ms":0}'`, `'{"unexpected":true}'`, `'{"Schema":"superso.functions.execution-reservation/1"}'`, `'{"schema":"other"}'`} {
				if _, err = f.db.Exec(`UPDATE functions_reservations SET budget=$2::jsonb || `+mutation+`::jsonb WHERE execution_id=$1`, out.Execution.ID, original); err != nil {
					t.Fatal(err)
				}
				if mode == "cancel" {
					_, err = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture")
				} else {
					_, err = f.store.TimeoutUnstarted(ctx, fixtureRecovery{}, 10)
				}
				if !errors.Is(err, execution.ErrUnavailable) {
					t.Fatalf("%s accepted corrupted profile %s: %v", mode, mutation, err)
				}
				var held bool
				if err = f.db.QueryRow(`SELECT q.queued=1 AND q.reserved_storage_bytes=1310720 AND r.settled_at IS NULL FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id WHERE r.execution_id=$1`, out.Execution.ID).Scan(&held); err != nil || !held {
					t.Fatalf("corruption changed accounting: %v", err)
				}
			}
		})
	}
}
