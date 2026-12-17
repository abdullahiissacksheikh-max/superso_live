package migrations

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"testing"
)

//go:embed 012_http_admission_proof.sql
var candidate012 string

func TestHTTPGraphHoldAndInstallation(t *testing.T) {
	h := sha256.Sum256([]byte(candidate012))
	if hex.EncodeToString(h[:]) != HTTPDigest {
		t.Fatal("012 candidate changed")
	}
	for _, m := range All {
		if m.Name == HTTPName || m.SQL == candidate012 {
			t.Fatal("unauthorized 012 registration")
		}
	}
	f := usageSetup(t)
	ctx := context.Background()
	if _, e := f.db.Exec(candidate012); e == nil {
		t.Fatal("missing prerequisite accepted")
	}
	for _, q := range []string{triggerAdmissionProofTestSQL, candidate012, "CREATE TABLE IF NOT EXISTS schema_migrations(name text primary key)", "INSERT INTO schema_migrations(name) VALUES ('functions_011_trigger_admission_proof'),('functions_012_http_admission_proof')"} {
		if _, e := f.db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	if checkInstalled(ctx, f.db) != nil || checkHTTPInstalled(ctx, f.db) != nil || CheckHTTPStage(ctx, f.db.DB) != ErrTriggerHeld {
		t.Fatal("catalog proof must not override registration")
	}
	for _, q := range []string{"ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl012_http_guard", "ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl012_http_final", "ALTER TABLE functions_executions DISABLE TRIGGER functions_impl012_http_execution", "ALTER TABLE functions_deliveries DROP CONSTRAINT functions_impl012_http_link", "DROP INDEX functions_impl012_http_execution", "DELETE FROM schema_migrations WHERE name='functions_012_http_admission_proof'"} {
		tx, e := f.db.Begin()
		if e != nil {
			t.Fatal(e)
		}
		_, e = tx.Exec(q)
		held := checkHTTPInstalled(ctx, tx)
		if r := tx.Rollback(); e != nil || r != nil || held != ErrTriggerHeld {
			t.Fatal(q, e, r, held)
		}
	}
}
