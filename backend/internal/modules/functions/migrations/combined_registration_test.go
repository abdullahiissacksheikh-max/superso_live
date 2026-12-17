package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	core "superso.io/core/internal/migrations"
	dm "superso.io/core/internal/modules/database/migrations"
)

// Test-only catalog. The ordinary API and worker catalogs must remain unchanged.
func TestHeldGraphAtomicUpgradeAndReplay(t *testing.T) {
	if len(All) != 10 {
		t.Fatal("renew registration decision")
	}
	ctx := context.Background()
	f := usageSetupRegistry(t, All)
	run := core.NewRunner(f.db)
	if err := run.Run(ctx, dm.All); err != nil {
		t.Fatal(err)
	}
	catalog := append([]core.Migration(nil), All...)
	for _, m := range []struct{ name, sql, pin, collision, column string }{
		{TriggerName, triggerAdmissionProofTestSQL, TriggerDigest, "functions_impl011_known_execution", "admission_proof"},
		{HTTPName, candidate012, HTTPDigest, "functions_impl012_http_execution", "http_execution_id"},
		{DocumentName, candidate013, DocumentDigest, "functions_impl013_document_execution", "document_execution_id"},
	} {
		digest := sha256.Sum256([]byte(m.sql))
		if hex.EncodeToString(digest[:]) != m.pin {
			t.Fatal("candidate changed", m.name)
		}
		if _, e := f.db.Exec("CREATE TABLE " + m.collision + "(id int)"); e != nil {
			t.Fatal(e)
		}
		catalog = append(catalog, core.Migration{Name: m.name, SQL: m.sql})
		if run.Run(ctx, catalog) == nil {
			t.Fatal("accepted conflicting graph", m.name)
		}
		var dirty bool
		if e := f.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM public.schema_migrations WHERE name=$1)
 OR EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND
 ((table_name='functions_deliveries' AND column_name=$2) OR
 (table_name='functions_outbox' AND column_name='document_creation_verified')))
 OR to_regprocedure('public.functions_impl013_source()') IS NOT NULL`, m.name, m.column).Scan(&dirty); e != nil || dirty {
			t.Fatal("partial registration", m.name, e)
		}
		if _, e := f.db.Exec("DROP TABLE " + m.collision); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 2; i++ {
			if e := run.Run(ctx, catalog); e != nil {
				t.Fatal(m.name, e)
			}
		}
		if len(catalog) >= 11 && checkInstalled(ctx, f.db) != nil || len(catalog) >= 12 && checkHTTPInstalled(ctx, f.db) != nil || len(catalog) >= 13 && checkDocumentInstalled(ctx, f.db) != nil {
			t.Fatal("installed graph", m.name)
		}
	}
	if e := run.Run(ctx, All); e != nil {
		t.Fatal("prior catalog replay", e)
	}
	var count int
	if e := f.db.QueryRow("SELECT count(*) FROM schema_migrations WHERE name IN ($1,$2,$3)", TriggerName, HTTPName, DocumentName).Scan(&count); e != nil || count != 3 || CheckDocumentStage(ctx, f.db.DB) != ErrTriggerHeld {
		t.Fatal("registry or activation drift", e)
	}
}
