package deployments

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// Supplemental independent cases target newly snapshotted dependencies while
// leaving the exact two original RC01 repro branches unchanged.
func TestRecoveryReadinessCandidateSnapshotRejectsOtherAuthenticatedRowDrift(t *testing.T) {
	for _, mode := range []string{"source-object", "owner-status", "version-timestamp"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			base := f.s.Validator
			f.s.Validator = validatorFunc(func(ctx context.Context, tx *sql.Tx, c Candidate) (Signed, error) {
				receipt, e := base.Validate(ctx, tx, c)
				if e != nil {
					return Signed{}, e
				}
				var result sql.Result
				switch mode {
				case "source-object":
					result, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'-late' WHERE id=(SELECT s.object_id FROM functions_sources s JOIN functions_builds b ON b.source_id=s.id JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$1)`, c.VersionID)
				case "owner-status":
					result, e = tx.ExecContext(ctx, `UPDATE admins SET status='disabled' WHERE id=$1`, f.p.DeveloperID)
				case "version-timestamp":
					result, e = tx.ExecContext(ctx, `UPDATE functions_versions SET updated_at=updated_at+interval '1 second' WHERE id=$1`, c.VersionID)
				}
				if e != nil {
					return Signed{}, e
				}
				if n, e := result.RowsAffected(); e != nil || n != 1 {
					return Signed{}, ErrUnavailable
				}
				return receipt, nil
			})
			var before string
			if e := f.s.DB.QueryRow(`SELECT jsonb_build_array((SELECT status FROM admins WHERE id=$1),(SELECT updated_at FROM functions_versions WHERE id=$2),(SELECT o.storage_key FROM functions_objects o JOIN functions_sources s ON s.object_id=o.id JOIN functions_builds b ON b.source_id=s.id JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$2))::text`, f.p.DeveloperID, f.version).Scan(&before); e != nil {
				t.Fatal(e)
			}
			if _, e := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) {
				t.Fatal("authenticated dependency mutation admitted", mode, e)
			}
			var after string
			if e := f.s.DB.QueryRow(`SELECT jsonb_build_array((SELECT status FROM admins WHERE id=$1),(SELECT updated_at FROM functions_versions WHERE id=$2),(SELECT o.storage_key FROM functions_objects o JOIN functions_sources s ON s.object_id=o.id JOIN functions_builds b ON b.source_id=s.id JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$2))::text`, f.p.DeveloperID, f.version).Scan(&after); e != nil || before != after {
				t.Fatal("failed callback mutation escaped rollback", mode, e)
			}
		})
	}
}
