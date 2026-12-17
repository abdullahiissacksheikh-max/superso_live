package migrations

import (
	"context"
	core "superso.io/core/internal/migrations"
	"testing"
)

func TestRecoveryBrokerRegistrationNativeAllHasExactlyOneOrdered009(t *testing.T) {
	if len(All) != 10 || All[7].Name != "functions_008_analytics_events" || All[8].Name != "functions_009_broker_response_holds" || All[8].SQL != brokerResponseHoldsTestSQL {
		t.Fatal("009 native embed/order mismatch")
	}
	f := usageSetup(t)
	if e := core.NewRunner(f.db).Run(context.Background(), All); e != nil {
		t.Fatal("latest registry not idempotent", e)
	}
	var n int
	if e := f.db.QueryRow(`SELECT count(*) FROM schema_migrations WHERE name LIKE 'functions_%'`).Scan(&n); e != nil || n != 10 {
		t.Fatal("native migration ledger", n, e)
	}
	if e := f.db.QueryRow(`SELECT count(*) FROM schema_migrations WHERE name='functions_009_broker_response_holds'`).Scan(&n); e != nil || n != 1 {
		t.Fatal("009 duplicate/missing ledger", n, e)
	}
	if e := f.db.QueryRow(`SELECT (SELECT count(*) FROM pg_constraint WHERE conname ~ '^functions_c[0-9]+$')+(SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname ~ '^functions_c[0-9]+$' AND indexdef NOT LIKE '% UNIQUE %')`).Scan(&n); e != nil || n != 290 {
		t.Fatal("canonical constraint baseline", n, e)
	}
	if e := f.db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_name='functions_service_operations' AND column_name IN ('response_reserved_bytes','response_consumed_bytes','response_settled_at','fingerprint_key_id')`).Scan(&n); e != nil || n != 4 {
		t.Fatal("native All skipped009", n, e)
	}
	var exact bool
	if e := f.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='functions_br009_known') AND EXISTS(SELECT 1 FROM pg_trigger WHERE tgname='functions_impl009_response_delete') AND EXISTS(SELECT 1 FROM pg_indexes WHERE indexname='functions_br009_unsettled') AND (SELECT count(*)=33 FROM pg_tables WHERE schemaname='public' AND tablename LIKE 'functions_%')`).Scan(&exact); e != nil || !exact {
		t.Fatal("009 guards or33-entity inventory absent", exact, e)
	}
}
