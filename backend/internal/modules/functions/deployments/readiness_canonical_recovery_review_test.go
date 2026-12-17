package deployments

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// Owned native metadata and actual profile signing, with explicitly simulated
// artifact/host qualification. A qualified callback still must not rewrite the
// object it just authenticated and commit that mutation with readiness work.
func TestRecoveryReadinessLateArtifactMetadataDriftRollsBack(t *testing.T) {
	for _, mode := range []string{"charge-reference", "storage-key"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			snapshot := func() string {
				var raw string
				if e := f.s.DB.QueryRow(`SELECT to_jsonb(o)::text FROM functions_objects o JOIN functions_versions v ON v.object_id=o.id WHERE v.id=$1`, f.version).Scan(&raw); e != nil {
					t.Fatal(e)
				}
				return raw
			}
			before := snapshot()
			base := f.s.Validator
			f.s.Validator = validatorFunc(func(ctx context.Context, tx *sql.Tx, c Candidate) (Signed, error) {
				receipt, e := base.Validate(ctx, tx, c)
				if e != nil {
					return Signed{}, e
				}
				var result sql.Result
				if mode == "charge-reference" {
					result, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_ref=$2 WHERE id=$1`, c.ArtifactID, uuid.New())
				} else {
					result, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'-late' WHERE id=$1`, c.ArtifactID)
				}
				if e != nil {
					return Signed{}, e
				}
				if n, e := result.RowsAffected(); e != nil || n != 1 {
					return Signed{}, ErrUnavailable
				}
				return receipt, nil
			})
			if _, e := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) {
				t.Fatal("late native artifact metadata drift admitted/committed", mode, e)
			}
			if snapshot() != before {
				t.Fatal("rejected callback committed native metadata")
			}
		})
	}
}
