package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestTriggerCandidateIdentityAndHold(t *testing.T) {
	h := sha256.Sum256([]byte(triggerAdmissionProofTestSQL))
	if hex.EncodeToString(h[:]) != TriggerDigest {
		t.Fatal("candidate changed, repeat migration review")
	}
	for _, m := range All {
		if m.Name == TriggerName || m.SQL == triggerAdmissionProofTestSQL {
			t.Fatal("011 registration requires owner decision")
		}
	}
	if CheckTriggerStage(context.Background(), nil) != ErrTriggerHeld {
		t.Fatal("stage hold lost")
	}
}

func TestTriggerInstallationRequiresCompleteGraph(t *testing.T) {
	f := usageSetup(t)
	ctx := context.Background()
	for _, stmt := range []string{triggerAdmissionProofTestSQL, "CREATE TABLE IF NOT EXISTS schema_migrations(name text primary key)", "INSERT INTO schema_migrations(name) VALUES ('functions_011_trigger_admission_proof')"} {
		if _, err := f.db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if checkInstalled(ctx, f.db) != nil || CheckTriggerStage(ctx, f.db.DB) != ErrTriggerHeld {
		t.Fatal("catalog proof must not imply registration")
	}
	for _, change := range []string{
		"ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl011_delivery_guard",
		"ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl011_final_graph",
		"ALTER TABLE functions_executions DISABLE TRIGGER functions_impl011_execution_guard",
		"ALTER TABLE functions_deliveries DROP CONSTRAINT functions_impl011_known_shape",
		"DROP INDEX functions_impl011_known_execution",
		"DELETE FROM schema_migrations",
		"DROP TRIGGER functions_impl011_final_graph ON functions_deliveries; CREATE TRIGGER functions_impl011_final_graph AFTER INSERT OR UPDATE ON functions_deliveries FOR EACH ROW EXECUTE FUNCTION functions_impl011_final_graph()",
	} {
		tx, err := f.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(change)
		held := checkInstalled(ctx, tx)
		if rollback := tx.Rollback(); rollback != nil || err != nil || held != ErrTriggerHeld {
			t.Errorf("incomplete graph %s: %v %v %v", change, rollback, err, held)
		}
	}
}
