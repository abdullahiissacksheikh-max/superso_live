package execution_test

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
)

func TestOwnerRetryRecoveryMissingCapabilitiesDenyBeforeIO(t *testing.T) {
	for _, mode := range []string{"nil-publisher", "typed-nil-publisher", "nil-authority", "typed-nil-authority"} {
		t.Run(mode, func(t *testing.T) {
			f, p, req, pub := setupOwnerRetry(t)
			switch mode {
			case "nil-publisher":
				f.store.InputPublisher = nil
			case "typed-nil-publisher":
				var missing *retryPublisherFixture
				f.store.InputPublisher = missing
			case "nil-authority":
				f.store.Authority = nil
			case "typed-nil-authority":
				var missing *fixtureAuthority
				f.store.Authority = missing
			}
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("missing capability panicked instead of failing closed: %v", r)
				}
			}()
			out, e := f.store.RetryOwner(context.Background(), p, req)
			if !errors.Is(e, execution.ErrUnavailable) || out.Execution.ID != uuid.Nil || pub.reads != 0 || pub.calls != 0 {
				t.Fatal("missing capability admitted or reached custody", e)
			}
			var n int
			if e = f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&n); e != nil || n != 1 {
				t.Fatal("denied retry mutated source/admission", n, e)
			}
		})
	}
}

func TestOwnerRetryRecoveryNamespaceAndCurrentRetryLinkBinding(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	ctx := context.Background()
	retry, e := f.store.RetryOwner(ctx, p, req)
	if e != nil {
		t.Fatal(e)
	}
	ordinary, e := f.store.Admit(ctx, p, execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: req.IdempotencyKey, Mode: "async"})
	if e != nil || ordinary.Execution.ID == retry.Execution.ID {
		t.Fatal("M38 collided with M32", e)
	}
	app, e := f.store.Admit(ctx, f.p, execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: req.IdempotencyKey, Mode: "async"})
	if e != nil || app.Execution.ID == retry.Execution.ID || app.Execution.ID == ordinary.Execution.ID {
		t.Fatal("M38 collided with A01", e)
	}
	reads := pub.reads
	if _, e = f.db.Exec(`UPDATE functions_executions SET retry_of=NULL WHERE id=$1`, retry.Execution.ID); e != nil {
		t.Fatal(e)
	}
	if out, e := f.store.RetryOwner(ctx, p, req); !errors.Is(e, execution.ErrUnavailable) || out.Execution.ID != uuid.Nil || pub.reads != reads {
		t.Fatal("cached child missing current retry_of was accepted/decrypted", e)
	}
	var count int
	if e = f.db.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE key=$1 AND operation IN ('M38','M32','A01')`, req.IdempotencyKey).Scan(&count); e != nil || count != 3 {
		t.Fatal("operation namespace mismatch", count, e)
	}
}

func TestOwnerRetryRecoverySharedLegacyInputCapabilityGuard(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	var missing *fixtureInputs
	f.store.Inputs = missing
	out, e := f.store.Admit(context.Background(), p, execution.Admission{FunctionID: req.FunctionID, InputObjectID: f.input, IdempotencyKey: uuid.New(), Mode: "async"})
	if !errors.Is(e, execution.ErrUnavailable) || out.Execution.ID != uuid.Nil || pub.reads != 0 || pub.calls != 0 {
		t.Fatal("shared legacy input typed-nil capability guard failed", e)
	}
}
