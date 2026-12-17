package migrations

import (
	"context"
	"testing"

	core "superso.io/core/internal/migrations"
)

func TestRecoveryVersionIdentityRegistered010Once(t *testing.T) {
	if len(All) != 10 || All[9].Name != "functions_010_version_signed_identity" || All[9].SQL != versionSignedIdentityTestSQL {
		t.Fatal("signed version identity embed/order mismatch")
	}
	f := usageSetup(t)
	if err := core.NewRunner(f.db).Run(context.Background(), All); err != nil {
		t.Fatal("registry replay", err)
	}
	var valid bool
	err := f.db.QueryRow(`SELECT
	 (SELECT count(*)=10 FROM schema_migrations WHERE name LIKE 'functions_%')
	 AND (SELECT count(*)=1 FROM schema_migrations WHERE name='functions_010_version_signed_identity')
	 AND (SELECT count(*)=3 FROM information_schema.columns WHERE table_schema='public' AND table_name='functions_versions' AND column_name IN ('signed_manifest','manifest_key_id','manifest_signature'))
	 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conname='functions_vi010_known')
	 AND EXISTS(SELECT 1 FROM pg_trigger WHERE tgname='functions_impl010_version_identity')
	 AND (SELECT count(*)=33 FROM pg_tables WHERE schemaname='public' AND tablename LIKE 'functions_%')`).Scan(&valid)
	if err != nil || !valid {
		t.Fatal("registered schema/ledger mismatch", valid, err)
	}
}
