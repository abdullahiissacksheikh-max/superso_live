package custody

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	h "superso.io/core/internal/modules/functions/httpingress"
	"testing"
)

func TestBoundedHTTPTransactions(t *testing.T) {
	f := newHTTPAuthFixture(t)
	f.body = append(bytes.Repeat([]byte(" "), 270<<10), []byte(`{"event_type":"test","data":{"n":1}}`)...)
	f.sign(t, 0)
	f.headers.Set("Content-Type", "application/json")
	budget, err := h.NewBodyBudget(1, h.MaxEventEnvelopeBytes+1)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	run := func(change bool) (bool, error) {
		wait, e := f.auth.WithVerifiedHTTP(context.Background(), budget, 4, f.trigger, f.headers, bytes.NewReader(f.body), func(c context.Context, tx *sql.Tx, v h.Authenticated, input h.SignedEventInput) error {
			calls++
			if v.Scope.TriggerID != f.trigger || input.EventType != "test" || string(input.Input) != `{"data":{"n":1},"event_type":"test"}` {
				t.Fatal("mapping")
			}
			if change {
				_, err := tx.ExecContext(c, "UPDATE functions_triggers SET revision=revision+1 WHERE id=$1", f.trigger)
				return err
			}
			return nil
		})
		return wait > 0, e
	}
	blocker, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback()
	if _, err := blocker.Exec("SELECT pg_advisory_xact_lock(1398097486,1793)"); err != nil {
		t.Fatal(err)
	}
	if limited, e := run(false); limited || !errors.Is(e, ErrUnavailable) || calls != 0 {
		t.Fatal("busy fence", limited, e)
	}
	if err := blocker.Rollback(); err != nil {
		t.Fatal(err)
	}
	f.body[0] = '\t'
	if limited, e := run(false); limited || !errors.Is(e, h.ErrUnauthenticated) || calls != 0 {
		t.Fatal("unsigned change", limited, e)
	}
	f.body[0] = ' '
	if limited, e := run(true); limited || e == nil || calls != 1 {
		t.Fatal("mutation not rolled back", limited, e)
	}
	if limited, e := run(false); limited || e != nil || calls != 2 {
		t.Fatal("valid request", limited, e)
	}
	if limited, _ := run(false); !limited || calls != 2 {
		t.Fatal("attempts not retained")
	}
}
