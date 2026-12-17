package execution_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
)

type unavailableAuthority struct{ *fixtureAuthority }

func (unavailableAuthority) Authorize(context.Context, *sql.Tx, execution.Principal, string) error {
	return execution.ErrUnavailable
}
func TestNativeAuthorityUnavailablePreservesCapabilityFailure(t *testing.T) {
	f := setup(t)
	f.store.Authority = unavailableAuthority{f.authority}
	ctx := context.Background()
	if _, err := f.store.Admit(ctx, f.p, f.request()); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatalf("admit unavailable mapped to denial: %v", err)
	}
	if _, err := f.store.Status(ctx, f.p, uuid.New()); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatalf("status unavailable mapped to denial: %v", err)
	}
	if _, err := f.store.Cancel(ctx, f.p, uuid.New(), uuid.New(), ""); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatalf("cancel unavailable mapped to denial: %v", err)
	}
}
