package migrations

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	core "superso.io/core/internal/migrations"
	dm "superso.io/core/internal/modules/database/migrations"
	"testing"
)

//go:embed 013_document_admission_proof.sql
var candidate013 string

func TestDocumentStageRequiresGraphAndRegistration(t *testing.T) {
	h := sha256.Sum256([]byte(candidate013))
	if hex.EncodeToString(h[:]) != DocumentDigest {
		t.Fatal("013 candidate changed")
	}
	for _, m := range All {
		if m.Name == DocumentName || m.SQL == candidate013 {
			t.Fatal("unauthorized 013 registration")
		}
	}
	ctx := context.Background()
	f := usageSetup(t)
	if err := core.NewRunner(f.db).Run(ctx, dm.All); err != nil {
		t.Fatal(err)
	}
	if _, e := f.db.Exec(candidate013); e == nil {
		t.Fatal("missing prerequisite accepted")
	}
	for _, q := range []string{triggerAdmissionProofTestSQL, candidate012, candidate013, "CREATE TABLE IF NOT EXISTS schema_migrations(name text primary key)", "INSERT INTO schema_migrations(name) VALUES ('functions_011_trigger_admission_proof'),('functions_012_http_admission_proof'),('functions_013_document_admission_proof')"} {
		if _, e := f.db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	if checkInstalled(ctx, f.db) != nil || checkHTTPInstalled(ctx, f.db) != nil || checkDocumentInstalled(ctx, f.db) != nil || CheckDocumentStage(ctx, f.db.DB) != ErrTriggerHeld {
		t.Fatal("catalog proof must not override registration")
	}
	for _, q := range []string{"ALTER TABLE functions_outbox DISABLE TRIGGER functions_impl013_source", "ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl013_document_guard", "ALTER TABLE functions_deliveries DISABLE TRIGGER functions_impl013_document_final", "ALTER TABLE functions_executions DISABLE TRIGGER functions_impl013_document_execution", "ALTER TABLE functions_deliveries DROP CONSTRAINT functions_impl013_document_link", "DROP INDEX functions_impl013_document_execution", "DELETE FROM schema_migrations WHERE name='functions_013_document_admission_proof'"} {
		tx, e := f.db.Begin()
		if e != nil {
			t.Fatal(e)
		}
		_, e = tx.Exec(q)
		held := checkDocumentInstalled(ctx, tx)
		if r := tx.Rollback(); e != nil || r != nil || held != ErrTriggerHeld {
			t.Fatal(q, e, r, held)
		}
	}
}
