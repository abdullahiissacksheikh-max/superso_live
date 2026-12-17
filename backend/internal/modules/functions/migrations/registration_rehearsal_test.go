package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	core "superso.io/core/internal/migrations"
)

// Only this test binary may register the held SQL. Never mutate All, even
// temporarily. Each testutil cluster belongs to exactly one test.
func TestTriggerRegistrationRehearsal(t *testing.T) {
	ctx := context.Background()
	digest := sha256.Sum256([]byte(triggerAdmissionProofTestSQL))
	if hex.EncodeToString(digest[:]) != TriggerDigest || len(All) != 10 || All[9].Name != "functions_010_version_signed_identity" {
		t.Fatal("011 needs renewed review")
	}
	candidate := append(append([]core.Migration(nil), All...), core.Migration{Name: TriggerName, SQL: triggerAdmissionProofTestSQL})
	for _, fresh := range []bool{true, false} {
		name := "upgrade"
		if fresh {
			name = "fresh"
		}
		t.Run(name, func(t *testing.T) {
			registry := All
			if fresh {
				registry = candidate
			}
			f := usageSetupRegistry(t, registry)
			runner := core.NewRunner(f.db)
			if !fresh {
				if checkInstalled(ctx, f.db) != ErrTriggerHeld {
					t.Fatal("uninstalled graph accepted")
				}
				// A conflicting object must roll back the column addition as well.
				if _, err := f.db.Exec("CREATE TABLE functions_impl011_known_execution(id int)"); err != nil {
					t.Fatal(err)
				}
				if runner.Run(ctx, candidate) == nil {
					t.Fatal("conflicting index accepted")
				}
				var partial bool
				if err := f.db.QueryRow("SELECT EXISTS(SELECT FROM schema_migrations WHERE name=$1) OR EXISTS(SELECT FROM information_schema.columns WHERE table_schema='public' AND table_name='functions_deliveries' AND column_name='admission_proof')", TriggerName).Scan(&partial); err != nil || partial {
					t.Fatal("partial application", err)
				}
				if _, err := f.db.Exec("DROP TABLE functions_impl011_known_execution"); err != nil {
					t.Fatal(err)
				}
			}
			for i := 0; i < 2; i++ {
				if err := runner.Run(ctx, candidate); err != nil {
					t.Fatal(err)
				}
				if err := checkInstalled(ctx, f.db); err != nil {
					t.Fatal(err)
				}
			}
			var count int
			if err := f.db.QueryRow("SELECT count(*) FROM schema_migrations WHERE name LIKE 'functions\\_%'").Scan(&count); err != nil || count != 11 {
				t.Fatal(count, err)
			}
			if err := runner.Run(ctx, All); err != nil {
				t.Fatal(err)
			}
			if CheckTriggerStage(ctx, f.db.DB) != ErrTriggerHeld {
				t.Fatal("test catalog authorized runtime")
			}
		})
	}
}
