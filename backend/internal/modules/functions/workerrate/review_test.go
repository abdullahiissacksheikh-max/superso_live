package workerrate

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fnmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

func TestReviewRegisteredMigrationFreshAndExistingWorkerUpgrade(t *testing.T) {
	for _, upgrade := range []bool{false, true} {
		name := "fresh"
		if upgrade {
			name = "existing worker upgrade"
		}
		t.Run(name, func(t *testing.T) {
			db, _ := testutil.New(t)
			ctx := context.Background()
			runner := core.NewRunner(db)
			if e := runner.Run(ctx, append(append([]core.Migration{}, admin.All...), project.All...)); e != nil {
				t.Fatal(e)
			}
			rateIndex, rateCount := -1, 0
			for i, m := range fnmigrations.All {
				if m.Name == "functions_002_worker_request_rate" {
					rateIndex = i
					rateCount++
				}
			}
			if rateCount != 1 || rateIndex < 1 {
				t.Fatal("worker rate migration not registered exactly once after base schema")
			}
			worker := uuid.New()
			if upgrade {
				if e := runner.Run(ctx, fnmigrations.All[:rateIndex]); e != nil {
					t.Fatal(e)
				}
				if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'build',$2,'[]')`, worker, strings.Repeat("a", 64)); e != nil {
					t.Fatal(e)
				}
			}
			if e := runner.Run(ctx, fnmigrations.All); e != nil {
				t.Fatal(e)
			}
			if e := runner.Run(ctx, fnmigrations.All); e != nil {
				t.Fatal("same candidate rerun failed", e)
			}
			if !upgrade {
				if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'build',$2,'[]')`, worker, strings.Repeat("a", 64)); e != nil {
					t.Fatal(e)
				}
			}
			var safe bool
			if e := db.QueryRow(`SELECT cardinality(request_rate_timestamps)=0 AND last_claim_admitted_at IS NULL AND pool='build' AND certificate_fingerprint=$2 FROM functions_workers WHERE id=$1`, worker, strings.Repeat("a", 64)).Scan(&safe); e != nil || !safe {
				t.Fatal("upgrade lost identity/default accounting", safe, e)
			}
			id := Identity{WorkerID: worker, Pool: "build", CertificateFingerprint: strings.Repeat("a", 64)}
			if e := (Store{DB: db.DB}).Consume(ctx, id, true); e != nil {
				t.Fatal("upgraded worker cannot consume", e)
			}
			if e := db.QueryRow(`SELECT cardinality(request_rate_timestamps)=1 AND last_claim_admitted_at IS NOT NULL FROM functions_workers WHERE id=$1`, worker).Scan(&safe); e != nil || !safe {
				t.Fatal("registered migration not usable", safe, e)
			}
		})
	}
}
