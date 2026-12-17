package workersecrets

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"testing"
)

func TestSecretsRecoverySecondReleaseHookCannotRevokeSubjectAndReturnBytes(t *testing.T) {
	f := setupWithActor(t, true)
	f.authority.hook = func(ctx context.Context, tx *sql.Tx, n int) error {
		if n != 2 {
			return nil
		}
		_, e := tx.ExecContext(ctx, `UPDATE auth_users SET disabled=true WHERE id=$1`, f.user)
		return e
	}
	out, e := f.resolve()
	if e == nil || out.Bindings != nil {
		out.Destroy()
		t.Fatal("postIO current subject revocation returned material", e)
	}
	f.authority.hook = nil
	out, e = f.resolve()
	if e != nil {
		t.Fatal("failed release committed callback revocation", e)
	}
	out.Destroy()
}

func TestSecretsRecoveryUnknownNativeActorDeniedBeforeRelease(t *testing.T) {
	f := setup(t)
	var id uuid.UUID
	e := f.store.DB.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) SELECT project_id,environment,function_id,deployment_id,'unknown_review_actor','queued',clock_timestamp()+interval '30 seconds' FROM functions_executions WHERE id=(SELECT execution_id FROM functions_jobs WHERE id=$1) RETURNING id`, f.lease.JobID).Scan(&id)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.DB.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.DB.Exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT project_id,environment,id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.DB.Exec(`UPDATE functions_quotas SET queued=queued+1,reserved_storage_bytes=reserved_storage_bytes+1310720 WHERE project_id=$1`, f.project); e != nil {
		t.Fatal(e)
	}
	l, e := f.store.Engine.Claim(context.Background(), f.peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"secrets-fixture"}})
	if e != nil || l == nil {
		t.Fatal("native unknown-actor fixture claim", e)
	}
	m, e := f.store.Resolve(context.Background(), f.peer, l.JobID, workerengine.Proof{LeaseID: l.LeaseID, Generation: l.Generation, LeaseToken: l.LeaseToken})
	defer m.Destroy()
	if e == nil || len(m.Bindings) != 0 || f.keys.calls != 0 || f.authority.calls != 0 {
		t.Fatalf("unknown native actor reached W11 release: err=%v bindings=%d keyCalls=%d authorityCalls=%d", e, len(m.Bindings), f.keys.calls, f.authority.calls)
	}
}

type recoveryChangingAuthority struct{ calls int }

func (a *recoveryChangingAuthority) Validate(context.Context, *sql.Tx, workerlogs.Scope) (string, error) {
	a.calls++
	if a.calls == 1 {
		return strings.Repeat("a", 64), nil
	}
	return strings.Repeat("b", 64), nil
}
func TestSecretsRecoveryChangedReleaseIdentityDestroysMaterial(t *testing.T) {
	f := setup(t)
	f.store.Authority = &recoveryChangingAuthority{}
	out, e := f.resolve()
	if e == nil || out.Bindings != nil {
		out.Destroy()
		t.Fatal("changed qualified release identity returned bytes", e)
	}
}
func TestSecretsRecoveryEmptyRefsCannotUseTypedNilKeys(t *testing.T) {
	f := setupWithOptions(t, false, false)
	var keys *fixtureKeys
	f.store.Keys = keys
	out, e := f.resolve()
	if e == nil || out.Bindings != nil || f.authority.calls != 0 {
		out.Destroy()
		t.Fatal("empty refs bypassed retained keys capability", e)
	}
}
