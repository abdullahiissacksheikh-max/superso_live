package catalog_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/catalog"
)

// Uses only the existing approved metadata setup/principal/seed interface.
// No source/cipher/claim bridge or generic fixture API recovery is involved.
func TestM33HistoryRecoveryCursorAbsentFieldsCannotInherit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	page, e := f.store.List(ctx, f.principal(), f.function, catalog.Executions, catalog.Options{Limit: 1})
	if e != nil || page.Page.NextCursor == nil {
		t.Fatal("first unfiltered page", e)
	}
	token := *page.Page.NextCursor
	var at time.Time
	if e = f.store.DB.QueryRowContext(ctx, `SELECT created_at FROM functions_executions WHERE id=$1`, f.rows[0].ids[catalog.Executions]).Scan(&at); e != nil {
		t.Fatal(e)
	}
	for _, q := range []catalog.Options{{Limit: 1, Cursor: token, DeploymentID: f.rows[0].ids[catalog.Deployments].String()}, {Limit: 1, Cursor: token, From: at.Add(-time.Hour).Format(time.RFC3339Nano), To: at.Add(time.Hour).Format(time.RFC3339Nano)}} {
		if _, e = f.store.List(ctx, f.principal(), f.function, catalog.Executions, q); !errors.Is(e, catalog.ErrInvalid) {
			t.Fatal("unfiltered cursor adopted supplied filter", e)
		}
	}
	next, e := f.store.List(ctx, f.principal(), f.function, catalog.Executions, catalog.Options{Limit: 100, Cursor: token})
	if e != nil || len(next.Items) != 2 {
		t.Fatal("no-filter cursor or unbound limit broke", e, len(next.Items))
	}
}
func TestM33HistoryRecoveryRemovingFiltersInvalidatesCursor(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	q := catalog.Options{Limit: 1, From: "0001-01-01T00:00:00Z", To: "9999-01-01T00:00:00Z"}
	page, e := f.store.List(ctx, f.principal(), f.function, catalog.Executions, q)
	if e != nil || page.Page.NextCursor == nil {
		t.Fatal(e)
	}
	q.Cursor = *page.Page.NextCursor
	q.From = ""
	q.To = ""
	if _, e = f.store.List(ctx, f.principal(), f.function, catalog.Executions, q); !errors.Is(e, catalog.ErrInvalid) {
		t.Fatal("filtered cursor silently dropped range", e)
	}
}
func TestM33HistoryRecoveryEmptyRangeStillFencesDeletedFunction(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	var at time.Time
	if e := f.store.DB.QueryRowContext(ctx, `SELECT created_at FROM functions_executions WHERE id=$1`, f.rows[0].ids[catalog.Executions]).Scan(&at); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.DB.ExecContext(ctx, `UPDATE functions_functions SET state='deleted' WHERE id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	q := catalog.Options{Limit: 20, From: at.Add(time.Nanosecond).Format(time.RFC3339Nano), To: at.Add(2 * time.Nanosecond).Format(time.RFC3339Nano)}
	if _, e := f.store.List(ctx, f.principal(), f.function, catalog.Executions, q); !errors.Is(e, catalog.ErrNotFound) {
		t.Fatal("empty range bypassed current function", e)
	}
}
