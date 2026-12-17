package buildplane

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"superso.io/core/internal/modules/functions/persistence"
)

// A successful verifier cannot commit a version independently of its caller's
// transaction. Exercise this with the actual SQL store and Ed25519 fixture.
func TestRecoveryVersionIdentityCallerRollbackIsAtomic(t *testing.T) {
	f, c, identity, token, objectID, _ := versionIdentityFixture(t)
	ctx := context.Background()
	stop := errors.New("review fixture caller rollback")
	err := persistence.New(f.s.DB).WithLease(ctx, identity, token, func(tx *sql.Tx) error {
		if _, err := f.s.CommitVersion(ctx, tx, c, objectID); err != nil {
			return err
		}
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatal("caller rollback lost", err)
	}
	var empty bool
	err = f.s.DB.QueryRow(`SELECT
	 NOT EXISTS(SELECT 1 FROM functions_versions WHERE build_id=$1)
	 AND NOT EXISTS(SELECT 1 FROM functions_objects WHERE id=$2)
	 AND NOT EXISTS(SELECT 1 FROM functions_audit WHERE action='version.created' AND metadata->>'build_id'=$1::text)`, c.BuildID, objectID).Scan(&empty)
	if err != nil || !empty {
		t.Fatal("version, object or audit escaped caller transaction", empty, err)
	}
}
