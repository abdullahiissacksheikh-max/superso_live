package execution_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/modules/functions/application"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
)

// Explicit SIMULATED policy/crypto/custody wrappers; these exercise actual Core
// SQL/ledger boundaries, not a real gateway, input encryption or runtime.
type reviewedPublisher struct {
	base                *publicationFixture
	mode                string
	fingerprints, plans int
}

func (p *reviewedPublisher) Database() *sql.DB { return p.base.Database() }
func (p *reviewedPublisher) Fingerprint(ctx context.Context, tx *sql.Tx, s execution.InputScope, key string, raw json.RawMessage) (execution.InputFingerprint, error) {
	p.fingerprints++
	if p.mode == "old-key-unavailable" && key == "fixture-v1" {
		return execution.InputFingerprint{}, execution.ErrUnavailable
	}
	fp, e := p.base.Fingerprint(ctx, tx, s, key, raw)
	if p.mode == "mutate-copy" && len(raw) > 0 {
		raw[0] = '!'
	}
	return fp, e
}
func (p *reviewedPublisher) Plan(ctx context.Context, tx *sql.Tx, s execution.InputScope, sha string, size int64) (execution.InputPlan, error) {
	p.plans++
	return p.base.Plan(ctx, tx, s, sha, size)
}
func (p *reviewedPublisher) Publish(ctx context.Context, tx *sql.Tx, a execution.AuthorizedInput, raw json.RawMessage) (execution.PublishedInput, error) {
	out, e := p.base.Publish(ctx, tx, a, raw)
	if e != nil {
		return out, e
	}
	switch p.mode {
	case "mutate-copy":
		if len(raw) > 0 {
			raw[0] = '!'
		}
		a.Scope.Principal.SubjectID = "modified-local-value"
		a.ObjectID = uuid.New()
	case "wrong-id":
		out.ObjectID = uuid.New()
	case "sha":
		_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET sha256=repeat('9',64) WHERE id=$1`, out.ObjectID)
	case "kind":
		_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET kind='result' WHERE id=$1`, out.ObjectID)
	case "unknown-charge":
		_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE id=$1`, out.ObjectID)
	case "quota-used":
		_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, a.Scope.Principal.ProjectID)
	case "quota-reserved":
		_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+1 WHERE project_id=$1`, a.Scope.Principal.ProjectID)
	case "quota-policy":
		_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET policy='{"modified":true}' WHERE project_id=$1`, a.Scope.Principal.ProjectID)
	}
	return out, e
}
func (p *reviewedPublisher) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, s execution.InputScope, id uuid.UUID, key string) (execution.VerifiedInput, error) {
	out, e := p.base.VerifyInputAtKey(ctx, tx, s, id, key)
	if p.mode == "mac" {
		out.RequestFingerprint = strings.Repeat("0", 64)
	}
	if p.mode == "size" {
		out.PlaintextBytes++
	}
	return out, e
}
func reviewPublisher(t *testing.T) (fixture, *reviewedPublisher) {
	f, base := withPublication(t)
	p := &reviewedPublisher{base: base}
	f.store.InputPublisher = p
	return f, p
}
func inputRollbackProof(t *testing.T, f fixture) {
	t.Helper()
	var valid bool
	e := f.db.QueryRow(`SELECT queued=0 AND storage_bytes=2 AND reserved_storage_bytes=0 AND policy='{}'::jsonb AND NOT EXISTS(SELECT 1 FROM functions_executions) AND NOT EXISTS(SELECT 1 FROM functions_jobs WHERE kind='execution') AND NOT EXISTS(SELECT 1 FROM functions_idempotency WHERE operation='A01') AND NOT EXISTS(SELECT 1 FROM functions_idempotency WHERE operation='internal_rate_bucket') AND (SELECT count(*) FROM functions_idempotency WHERE operation='internal_input_attempt_bucket')=3 AND (SELECT count(*) FROM functions_objects WHERE kind='input')=1 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&valid)
	if e != nil || !valid {
		t.Fatal("native SQL publication/admission rollback mismatch", valid, e)
	}
}
func TestReviewInputPublisherCannotMutateCanonicalAuthority(t *testing.T) {
	f, p := reviewPublisher(t)
	p.mode = "mutate-copy"
	req := inputRequest(f, `{"number":900719925474099312345,"a":true}`)
	original := append([]byte(nil), req.Input...)
	accepted, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(req.Input, original) || string(p.base.last) != `{"a":true,"number":900719925474099312345}` {
		t.Fatal("caller/original body mutated")
	}
	var sha string
	if e = f.db.QueryRow(`SELECT o.sha256 FROM functions_executions e JOIN functions_objects o ON o.id=e.input_object_id WHERE e.id=$1`, accepted.Execution.ID).Scan(&sha); e != nil || sha != inputFixtureDigest(p.base.last) {
		t.Fatal("original publication changed", sha, e)
	}
}
func TestReviewInputFaultyPublicationCannotForgeLedgerOrQuota(t *testing.T) {
	for _, mode := range []string{"wrong-id", "sha", "kind", "unknown-charge", "quota-used", "quota-reserved", "quota-policy", "mac", "size"} {
		t.Run(mode, func(t *testing.T) {
			f, p := reviewPublisher(t)
			p.mode = mode
			if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrUnavailable) {
				t.Fatal("faulty publisher accepted", mode, e)
			}
			if p.base.calls != 1 {
				t.Fatal("fixture did not reach publication", p.base.calls)
			}
			inputRollbackProof(t, f)
		})
	}
}
func TestReviewInputCorruptAttemptBudgetNeverReachesPublisher(t *testing.T) {
	for _, mode := range []string{"null", "recent-null", "future"} {
		t.Run(mode, func(t *testing.T) {
			f, p := reviewPublisher(t)
			p.base.fail = true
			if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrUnavailable) {
				t.Fatal(e)
			}
			var q string
			switch mode {
			case "null":
				q = `UPDATE functions_idempotency SET response_metadata='null' WHERE operation='internal_input_attempt_bucket'`
			case "recent-null":
				q = `UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{recent}','null') WHERE operation='internal_input_attempt_bucket'`
			case "future":
				q = `UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{updated_at}',to_jsonb(clock_timestamp()+interval '1 hour')) WHERE operation='internal_input_attempt_bucket'`
			}
			if _, e := f.db.Exec(q); e != nil {
				t.Fatal(e)
			}
			p.base.fail = false
			if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrUnavailable) {
				t.Fatal("corrupt budget refilled", e)
			}
			if p.base.calls != 1 {
				t.Fatal("corrupt budget published", p.base.calls)
			}
		})
	}
}
func TestReviewInputHistoricalMacUnavailableNeverRepublishes(t *testing.T) {
	f, p := reviewPublisher(t)
	req := inputRequest(f, `{"same":1}`)
	first, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil {
		t.Fatal(e)
	}
	p.mode = "old-key-unavailable"
	p.base.active = "fixture-v2"
	if _, e = f.store.AdmitWithInput(context.Background(), f.p, req); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatal("unknown old MAC key re-admitted", e)
	}
	if p.base.calls != 1 {
		t.Fatal("replay republished")
	}
	p.mode = ""
	again, e := f.store.AdmitWithInput(context.Background(), f.p, req)
	if e != nil || again.Execution.ID != first.Execution.ID || p.base.calls != 1 {
		t.Fatal("restored old-key replay changed handle", again, e)
	}
}

type reviewNoQualification struct{ base *fixtureAuthority }

func (a reviewNoQualification) Authorize(ctx context.Context, tx *sql.Tx, p execution.Principal, op string) error {
	return a.base.Authorize(ctx, tx, p, op)
}
func (reviewNoQualification) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return execution.ErrUnavailable
}
func TestReviewInputMissingQualificationCannotPublish(t *testing.T) {
	f, p := reviewPublisher(t)
	f.store.Authority = reviewNoQualification{f.authority}
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatal(e)
	}
	if p.base.calls != 0 {
		t.Fatal("published before qualification")
	}
	inputRollbackProof(t, f)
}
func TestReviewInputBurstAfterFailureDoesNotHalveAdmissionBudget(t *testing.T) {
	f, p := reviewPublisher(t)
	p.mode = "wrong-id"
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatal(e)
	}
	p.mode = ""
	for i := 0; i < 2; i++ {
		if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); e != nil {
			t.Fatal("independent attempt/admission buckets halved budget", i, e)
		}
	}
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, inputRequest(f, `null`)); !errors.Is(e, execution.ErrRate) {
		t.Fatal("attempt limit erased", e)
	}
	if p.base.calls != 3 {
		t.Fatal(p.base.calls)
	}
	var n int
	f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&n)
	if n != 2 {
		t.Fatal("wrong durable admissions", n)
	}
}
func TestReviewInputReplayStillNeedsCurrentKeyAuthority(t *testing.T) {
	f, p := reviewPublisher(t)
	req := inputRequest(f, `null`)
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, req); e != nil {
		t.Fatal(e)
	}
	before := p.fingerprints
	if _, e := f.db.Exec(`UPDATE api_keys SET is_active=false WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, req); !errors.Is(e, execution.ErrDenied) {
		t.Fatal("revoked key got cached authority", e)
	}
	if p.base.calls != 1 || p.fingerprints != before {
		t.Fatal("revoked replay reached custody")
	}
}
func TestReviewInputForeignFunctionDeniedBeforeFingerprint(t *testing.T) {
	f, p := reviewPublisher(t)
	var project, foreign uuid.UUID
	if e := f.db.QueryRow(`INSERT INTO projects(developer_id,name,slug) SELECT developer_id,'Foreign','foreign' FROM projects WHERE id=$1 RETURNING id`, f.p.ProjectID).Scan(&project); e != nil {
		t.Fatal(e)
	}
	if e := f.db.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','foreign',$2,'draft') RETURNING id`, project, f.runtime).Scan(&foreign); e != nil {
		t.Fatal(e)
	}
	req := inputRequest(f, `null`)
	req.FunctionID = foreign
	if _, e := f.store.AdmitWithInput(context.Background(), f.p, req); !errors.Is(e, execution.ErrNotFound) {
		t.Fatal("foreign parent visible", e)
	}
	if p.fingerprints != 0 || p.plans != 0 || p.base.calls != 0 {
		t.Fatal("foreign parent touched private custody")
	}
}

type reviewActors struct{ principal execution.Principal }

func (a reviewActors) Resolve(*fiber.Ctx, string) (execution.Principal, error) {
	return a.principal, nil
}

type reviewLegacyCustody struct{ calls int }

func (c *reviewLegacyCustody) PutInput(context.Context, execution.Principal, uuid.UUID, uuid.UUID, json.RawMessage) (uuid.UUID, error) {
	c.calls++
	return uuid.New(), nil
}

type reviewLegacyService struct {
	store *execution.Store
	calls int
}

func (s *reviewLegacyService) Admit(ctx context.Context, p execution.Principal, a execution.Admission) (execution.Accepted, error) {
	s.calls++
	return s.store.Admit(ctx, p, a)
}
func (s *reviewLegacyService) Status(ctx context.Context, p execution.Principal, id uuid.UUID) (execution.Execution, error) {
	return s.store.Status(ctx, p, id)
}
func (s *reviewLegacyService) InvocationStatus(ctx context.Context, p execution.Principal, id uuid.UUID) (execution.Execution, error) {
	return s.store.InvocationStatus(ctx, p, id)
}
func (s *reviewLegacyService) Cancel(ctx context.Context, p execution.Principal, id, key uuid.UUID, reason string) (execution.Execution, error) {
	return s.store.Cancel(ctx, p, id, key, reason)
}
func TestReviewA01NeverFallsBackAndMismatchedDatabaseIs503(t *testing.T) {
	for _, mode := range []string{"legacy-service", "nil-publisher", "mismatched-db"} {
		t.Run(mode, func(t *testing.T) {
			f, p := reviewPublisher(t)
			legacy := &reviewLegacyCustody{}
			svc := application.Service(&f.store)
			old := &reviewLegacyService{store: &f.store}
			if mode == "legacy-service" {
				svc = old
			}
			if mode == "nil-publisher" {
				f.store.InputPublisher = nil
			}
			if mode == "mismatched-db" {
				p.base.db = &sql.DB{}
			}
			app := fiber.New()
			application.Register(app.Group("/v1"), application.Handler{Service: svc, Actors: reviewActors{f.p}, Inputs: legacy})
			req := httptest.NewRequest("POST", "/v1/functions/"+f.function.String()+"/invoke", strings.NewReader(`{"input":null,"mode":"async"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", uuid.NewString())
			response, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			defer response.Body.Close()
			if response.StatusCode != 503 || legacy.calls != 0 || old.calls != 0 || p.base.calls != 0 || p.fingerprints != 0 {
				t.Fatal("legacy/misbound publisher ran", response.StatusCode, legacy.calls, old.calls, p.base.calls, p.fingerprints)
			}
		})
	}
}
