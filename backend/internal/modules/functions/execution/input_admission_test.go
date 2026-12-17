package execution_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
)

func inputRequest(f fixture, body string) execution.InputAdmission {
	return execution.InputAdmission{FunctionID: f.function, IdempotencyKey: uuid.New(), Mode: "async", Input: []byte(body)}
}
func withPublication(t *testing.T) (fixture, *publicationFixture) {
	t.Helper()
	f := setup(t)
	p := &publicationFixture{db: f.db.DB}
	f.store.InputPublisher = p
	return f, p
}
func TestTransactionalInputCanonicalPrecisionReplayAndRotation(t *testing.T) {
	f, p := withPublication(t)
	ctx := context.Background()
	req := inputRequest(f, `{"z":1,"n":900719925474099312345}`)
	a, e := f.store.AdmitWithInput(ctx, f.p, req)
	if e != nil {
		t.Fatal(e)
	}
	if string(p.last) != `{"n":900719925474099312345,"z":1}` {
		t.Fatal("input integer precision changed")
	}
	p.active = "fixture-v2"
	req.Input = []byte(" { \"n\":900719925474099312345,\"z\":1 } ")
	again, e := f.store.AdmitWithInput(ctx, f.p, req)
	if e != nil || again.Execution.ID != a.Execution.ID || p.calls != 1 {
		t.Fatal("rotated/normalized exact replay published", e, p.calls)
	}
	req.Input = []byte(`{"z":1.0,"n":900719925474099312345}`)
	if _, e = f.store.AdmitWithInput(ctx, f.p, req); !errors.Is(e, execution.ErrConflict) {
		t.Fatal("lexically distinct finite number not conflicted", e)
	}
	var n int
	if e = f.db.QueryRow(`SELECT sum(jsonb_array_length(response_metadata->'recent')) FROM functions_idempotency WHERE operation='internal_input_attempt_bucket'`).Scan(&n); e != nil || n != 3 {
		t.Fatal("replay consumed attempt budget", n, e)
	}
}
func TestTransactionalInputFailedPublicationKeepsIndependentAttemptBudget(t *testing.T) {
	for _, after := range []bool{false, true} {
		name := "before-charge"
		if after {
			name = "after-charge"
		}
		t.Run(name, func(t *testing.T) {
			f, p := withPublication(t)
			p.fail = !after
			p.failAfterCharge = after
			for i := 0; i < 3; i++ {
				if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `{"failed":true}`)); !errors.Is(e, execution.ErrUnavailable) {
					t.Fatal(e)
				}
			}
			if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `{"failed":true}`)); !errors.Is(e, execution.ErrRate) {
				t.Fatal("failed publication erased durable attempt throttle", e)
			}
			if p.calls != 3 {
				t.Fatal("fourth denied attempt published", p.calls)
			}
			var valid bool
			e := f.db.QueryRow(`SELECT queued=0 AND storage_bytes=2 AND reserved_storage_bytes=0 AND NOT EXISTS(SELECT 1 FROM functions_executions) AND NOT EXISTS(SELECT 1 FROM functions_jobs WHERE kind='execution') AND NOT EXISTS(SELECT 1 FROM functions_idempotency WHERE operation='internal_rate_bucket') AND (SELECT count(*) FROM functions_objects WHERE kind='input')=1 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&valid)
			if e != nil || !valid {
				t.Fatal("publication failure SQL did not fully rollback", e)
			}
		})
	}
}
func TestTransactionalInputIndependentBucketsDoNotHalveAcceptedBurst(t *testing.T) {
	f, p := withPublication(t)
	for i := 0; i < 3; i++ {
		if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); e != nil {
			t.Fatal("independent same-ceiling budgets halved accepted burst", i, e)
		}
	}
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrRate) {
		t.Fatal(e)
	}
	if p.calls != 3 {
		t.Fatal(p.calls)
	}
	var used int64
	if e := f.db.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used); e != nil || used != 6 {
		t.Fatal("known charged input dedup charged repeatedly", used, e)
	}
}
func TestTransactionalInputDenialsNeverPublish(t *testing.T) {
	for _, mode := range []string{"key", "allowlist", "disabled", "runtime", "artifact-charge", "quota", "unknown-input", "wrong-db", "nil-publisher", "typed-nil-publisher"} {
		t.Run(mode, func(t *testing.T) {
			f, p := withPublication(t)
			var e error
			switch mode {
			case "key":
				_, e = f.db.Exec(`UPDATE api_keys SET permissions='[]' WHERE id=$1`, f.p.KeyID)
			case "allowlist":
				_, e = f.db.Exec(`UPDATE functions_configurations SET invocation_policy=jsonb_set(invocation_policy,'{allowed_key_ids}',jsonb_build_array($1::text)) WHERE function_id=$2`, uuid.NewString(), f.function)
			case "disabled":
				_, e = f.db.Exec(`UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, f.function)
			case "runtime":
				_, e = f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime)
			case "artifact-charge":
				_, e = f.db.Exec(`UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE kind='artifact'`)
			case "quota":
				_, e = f.db.Exec(`UPDATE functions_quotas SET max_storage_bytes=1048576 WHERE project_id=$1`, f.p.ProjectID)
			case "unknown-input":
				_, e = f.db.Exec(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','input','unknown-input',$2,4,'verified')`, f.p.ProjectID, inputFixtureDigest([]byte("null")))
			case "wrong-db":
				other := setup(t)
				p.db = other.db.DB
			case "nil-publisher":
				f.store.InputPublisher = nil
			case "typed-nil-publisher":
				var missing *publicationFixture
				f.store.InputPublisher = missing
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, "null")); e == nil {
				t.Fatal("denied invocation accepted")
			}
			if p.calls != 0 {
				t.Fatal("denied invocation published input", mode)
			}
		})
	}
}
func TestTransactionalInputConcurrentSameKeyPublishesOnce(t *testing.T) {
	f, p := withPublication(t)
	req := inputRequest(f, `{"same":true}`)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ids := []uuid.UUID{}
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, e := f.store.AdmitWithInput(context.Background(), f.p, req)
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				ids = append(ids, a.Execution.ID)
			} else if !errors.Is(e, execution.ErrRate) {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if len(ids) == 0 || p.calls != 1 {
		t.Fatal("same-key race publication mismatch", len(ids), p.calls)
	}
	for _, id := range ids {
		if id != ids[0] {
			t.Fatal("same key created extra execution")
		}
	}
	again, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil || again.Execution.ID != ids[0] || p.calls != 1 {
		t.Fatal("committed replay not free", e)
	}
}
func TestTransactionalInputCachedHistorySurvivesDisableButNewInvokeDenied(t *testing.T) {
	f, p := withPublication(t)
	req := inputRequest(f, `null`)
	a, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	b, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil || b.Execution.ID != a.Execution.ID {
		t.Fatal("original historical handle changed", e)
	}
	if _, e = f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrDenied) {
		t.Fatal("new disabled invocation admitted", e)
	}
	if p.calls != 1 {
		t.Fatal(p.calls)
	}
}
func TestTransactionalInputBodyLimitsBeforeCustody(t *testing.T) {
	f, p := withPublication(t)
	for _, body := range []string{`{"n":1e9999}`, `{"duplicate":1,"duplicate":2}`, `"` + strings.Repeat("x", 256<<10) + `"`} {
		if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, body)); !errors.Is(e, execution.ErrInvalid) {
			t.Fatal(e)
		}
	}
	if p.calls != 0 {
		t.Fatal("malformed input published")
	}
}

func TestTransactionalInputRechecksClockExpiredKeyAfterPublication(t *testing.T) {
	f, p := withPublication(t)
	p.delay = 0.5
	if _, e := f.db.Exec(`UPDATE api_keys SET expires_at=clock_timestamp()+interval '350 milliseconds' WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrDenied) {
		t.Fatal("expired key accepted after custody IO", e)
	}
	if p.calls != 1 {
		t.Fatal("fixture did not cross publication", p.calls)
	}
	var okay bool
	if e := f.db.QueryRow(`SELECT queued=0 AND storage_bytes=2 AND reserved_storage_bytes=0 AND NOT EXISTS(SELECT 1 FROM functions_executions) AND (SELECT count(*) FROM functions_idempotency WHERE operation='internal_input_attempt_bucket')=3 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&okay); e != nil || !okay {
		t.Fatal("expired-key publication did not rollback/retain attempt budget", e)
	}
}
