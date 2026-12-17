package workerlogs_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type aliasRedactor struct{ build uuid.UUID }

func (r aliasRedactor) Validate(_ context.Context, _ *sql.Tx, s workerlogs.Scope, _ []byte) error {
	*s.Job.BuildID = r.build
	return nil
}

func TestReviewLogHookCannotRedirectBuildParent(t *testing.T) {
	f, s, a, job := appendFixture(t)
	var other uuid.UUID
	if e := f.db.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'queued',deadline_at FROM functions_builds WHERE id=$1 RETURNING id`, f.build).Scan(&other); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT project_id,environment,$2,kind,budget,expires_at FROM functions_reservations WHERE build_id=$1`, f.build, other); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+(101*1024*1024) WHERE project_id=$1`, f.project); e != nil {
		t.Fatal(e)
	}
	s.Redactor = aliasRedactor{other}
	_, e := s.Append(context.Background(), f.peer, job, a)
	var redirected int
	if err := f.db.QueryRow(`SELECT count(*) FROM functions_log_chunks WHERE build_id=$1`, other).Scan(&redirected); err != nil {
		t.Fatal(err)
	}
	if redirected != 0 {
		t.Fatal("native append redirected an authenticated lease's log index and charge to another build through callback alias")
	}
	_ = e // A conservative failure or unmodified original-parent success is safe.
}
