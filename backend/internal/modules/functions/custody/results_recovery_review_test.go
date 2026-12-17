package custody

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
)

type recoveryResultGateway struct {
	buildplane.Gateway
	mutate func(*sql.Tx) error
}

func (g recoveryResultGateway) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	r, receipt, e := g.Gateway.Open(ctx, s)
	if e != nil {
		return r, receipt, e
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		r.Close()
		return nil, receipt, ErrUnavailable
	}
	if e = g.mutate(access.Transaction); e != nil {
		r.Close()
		return nil, receipt, e
	}
	return r, receipt, nil
}

func TestResultsRecoveryActorRevocationInsideCipherIOCannotReturnPayload(t *testing.T) {
	f := setupResult(t)
	p := resultApplication(t, f)
	f.claim(t)
	f.complete(t, `{"reviewer":"private native result"}`)
	if _, e := f.s.DB.Exec(`UPDATE api_keys SET permissions='["read","functions:read-execution"]' WHERE id=$1`, p.KeyID); e != nil {
		t.Fatal(e)
	}
	objects := *f.results.Objects
	objects.Gateway = recoveryResultGateway{Gateway: objects.Gateway, mutate: func(tx *sql.Tx) error {
		_, e := tx.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, p.SubjectID)
		return e
	}}
	reader := *f.results
	reader.Objects = &objects
	out, e := reader.Read(context.Background(), p, f.execution, "A03")
	if !errors.Is(e, execution.ErrDenied) || len(out.Output) != 0 || out.ExecutionID != uuid.Nil {
		t.Fatal("postIO actor revocation returned result", e)
	}
	if _, e = f.results.Read(context.Background(), p, f.execution, "A03"); e != nil {
		t.Fatal("failed read committed hostile callback mutation", e)
	}
}

func TestResultsRecoveryPhysicalCancellationCannotMasqueradeAsUnstarted(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	finish := f.finish("")
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	if _, e := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, finish); e != nil {
		t.Fatal(e)
	}
	if _, e := f.read(); e != nil {
		t.Fatal("valid physical cancellation", e)
	}
	// A corrupted/restored attempt count must not erase physical history and
	// downgrade a formerly started execution to the zero-history exception.
	if _, e := f.s.DB.Exec(`UPDATE functions_executions SET attempt_count=0 WHERE id=$1`, f.execution.ID); e != nil {
		t.Fatal(e)
	}
	if out, e := f.read(); e == nil || len(out.Output) != 0 || out.Error != nil {
		t.Fatal("physical history accepted as unstarted cancellation", e)
	}
}
