package catalog_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/catalog"
)

func TestM33HistorySQLRangeAndDeployment(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	var at time.Time
	if err := f.store.DB.QueryRowContext(ctx, `SELECT created_at FROM functions_executions WHERE id=$1`, f.rows[0].ids[catalog.Executions]).Scan(&at); err != nil {
		t.Fatal(err)
	}
	all := catalog.Options{Limit: 100, From: at.Format(time.RFC3339Nano), To: at.Add(time.Microsecond).Format(time.RFC3339Nano)}
	page, err := f.store.List(ctx, f.principal(), f.function, catalog.Executions, all)
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("inclusive lower: rows=%d err=%v", len(page.Items), err)
	}
	upper := all
	upper.From = at.Add(-time.Microsecond).Format(time.RFC3339Nano)
	upper.To = at.Format(time.RFC3339Nano)
	page, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, upper)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("exclusive upper: rows=%d err=%v", len(page.Items), err)
	}
	grid := all
	grid.From = at.Add(time.Nanosecond).Format(time.RFC3339Nano)
	grid.To = at.Add(2 * time.Nanosecond).Format(time.RFC3339Nano)
	page, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, grid)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("equal rounded range: rows=%d err=%v", len(page.Items), err)
	}
	one := all
	one.DeploymentID = strings.ToUpper(f.rows[0].ids[catalog.Deployments].String())
	page, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, one)
	if err != nil || len(page.Items) != 1 || fieldID(t, page.Items[0]) != f.rows[0].ids[catalog.Executions] {
		t.Fatalf("deployment result err=%v rows=%d", err, len(page.Items))
	}
	// Equal-grid and future empty ranges still revalidate ALL ancestry.
	for _, options := range []catalog.Options{grid, {Limit: 20, From: "2999-01-01T00:00:00Z", To: "3000-01-01T00:00:00Z"}} {
		for _, id := range []uuid.UUID{uuid.New(), uuid.MustParse("04000000-0000-4000-8000-000000000004"), uuid.MustParse("04000000-0000-4000-8000-000000000005"), uuid.MustParse("04000000-0000-4000-8000-000000000006")} {
			options.DeploymentID = id.String()
			if _, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, options); !errors.Is(err, catalog.ErrNotFound) {
				t.Fatalf("foreign ancestry empty range: %v", err)
			}
		}
	}
	future := catalog.Options{Limit: 20, From: "2999-01-01T00:00:00Z", To: "3000-01-01T00:00:00Z"}
	page, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, future)
	if err != nil || len(page.Items) != 0 {
		t.Fatal("future range rejected or fabricated data")
	}
	wide := catalog.Options{Limit: 100, From: "0001-01-01T00:00:00Z", To: "9999-01-01T00:00:00Z"}
	page, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, wide)
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("wide range rows=%d err=%v", len(page.Items), err)
	}
	badOwner := f.principal()
	badOwner.DeveloperID = f.otherOwner
	if _, err = f.store.List(ctx, badOwner, f.function, catalog.Executions, grid); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("empty bypassed owner: %v", err)
	}
	for _, kind := range []catalog.Kind{catalog.Sources, catalog.Builds, catalog.Versions, catalog.Deployments} {
		if _, err = f.store.List(ctx, f.principal(), f.function, kind, all); !errors.Is(err, catalog.ErrInvalid) {
			t.Fatal("other kind accepted execution filters")
		}
	}
}

func TestM33HistorySQLCursorExactFilters(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	var at time.Time
	if err := f.store.DB.QueryRowContext(ctx, `SELECT created_at FROM functions_executions WHERE id=$1`, f.rows[0].ids[catalog.Executions]).Scan(&at); err != nil {
		t.Fatal(err)
	}
	for _, sort := range []string{"created_at", "-created_at"} {
		o := catalog.Options{Limit: 1, Sort: sort, From: at.Add(-time.Nanosecond).Format(time.RFC3339Nano), To: at.Add(time.Microsecond).Format(time.RFC3339Nano)}
		seen := map[uuid.UUID]bool{}
		for i := 0; i < 3; i++ {
			page, err := f.store.List(ctx, f.principal(), f.function, catalog.Executions, o)
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("pagination err=%v rows=%d", err, len(page.Items))
			}
			id := fieldID(t, page.Items[0])
			if seen[id] {
				t.Fatal("duplicate keyset result")
			}
			seen[id] = true
			if i == 0 {
				if page.Page.NextCursor == nil {
					t.Fatal("missing cursor")
				}
				token := *page.Page.NextCursor
				for changed, change := range []func(*catalog.Options){func(q *catalog.Options) { q.From = at.Add(-2 * time.Nanosecond).Format(time.RFC3339Nano) }, func(q *catalog.Options) { q.To = at.Add(2 * time.Microsecond).Format(time.RFC3339Nano) }, func(q *catalog.Options) { q.DeploymentID = f.rows[0].ids[catalog.Deployments].String() }, func(q *catalog.Options) { q.Status = "queued" }, func(q *catalog.Options) {
					q.Sort = "created_at"
					if sort == "created_at" {
						q.Sort = "-created_at"
					}
				}} {
					bad := o
					bad.Cursor = token
					change(&bad)
					if _, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, bad); !errors.Is(err, catalog.ErrInvalid) {
						t.Fatalf("cursor filter %d not bound: %v", changed, err)
					}
				}
				equivalent := o
				equivalent.Cursor = token
				equivalent.From = at.Add(-time.Nanosecond).In(time.FixedZone("offset", 3600)).Format(time.RFC3339Nano)
				if _, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, equivalent); err != nil {
					t.Fatalf("equivalent offset rejected: %v", err)
				}
			}
			if page.Page.NextCursor != nil {
				o.Cursor = *page.Page.NextCursor
			} else if i != 2 {
				t.Fatal("premature end")
			}
		}
	}
	// A valid deployment filter is rechecked on every page, not only first page.
	// New trusted fixture admissions share the same existing deployment.
	dep := f.rows[0].ids[catalog.Deployments]
	for i := 0; i < 2; i++ {
		if _, err := f.store.DB.ExecContext(ctx, `INSERT INTO functions_executions(id,project_id,environment,function_id,deployment_id,actor_type,subject_id,state,deadline_at,created_at) SELECT $1,project_id,environment,function_id,deployment_id,actor_type,subject_id,'queued',deadline_at,created_at FROM functions_executions WHERE id=$2`, uuid.New(), f.rows[0].ids[catalog.Executions]); err != nil {
			t.Fatal(err)
		}
	}
	o := catalog.Options{Limit: 1, DeploymentID: dep.String()}
	page, err := f.store.List(ctx, f.principal(), f.function, catalog.Executions, o)
	if err != nil || page.Page.NextCursor == nil {
		t.Fatalf("deployment cursor err=%v", err)
	}
	o.Cursor = *page.Page.NextCursor
	// Cross-scope cursor use must deny before returning a page.
	if _, err = f.store.List(ctx, f.principal(), f.siblingFunction, catalog.Executions, o); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("cursor crossed function: %v", err)
	}
	if _, err = f.store.DB.ExecContext(ctx, `UPDATE projects SET developer_id=$1 WHERE id=$2`, f.otherOwner, f.project); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.List(ctx, f.principal(), f.function, catalog.Executions, o); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("current owner not rechecked on filtered cursor: %v", err)
	}
}

func TestM33HistorySQLSnapshotWithWideFutureFilter(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	o := catalog.Options{Limit: 1, From: "0001-01-01T00:00:00Z", To: "9999-01-01T00:00:00Z", Sort: "created_at"}
	first, err := f.store.List(ctx, f.principal(), f.function, catalog.Executions, o)
	if err != nil || first.Page.NextCursor == nil {
		t.Fatalf("initial page: %v", err)
	}
	lateID := uuid.New()
	if _, err = f.store.DB.ExecContext(ctx, `INSERT INTO functions_executions(id,project_id,environment,function_id,deployment_id,actor_type,subject_id,state,deadline_at,created_at) SELECT $1,project_id,environment,function_id,deployment_id,actor_type,subject_id,'queued',deadline_at,clock_timestamp() FROM functions_executions WHERE id=$2`, lateID, f.rows[0].ids[catalog.Executions]); err != nil {
		t.Fatal(err)
	}
	total := 1
	o.Cursor = *first.Page.NextCursor
	for i := 0; i < 5; i++ {
		page, err := f.store.List(ctx, f.principal(), f.function, catalog.Executions, o)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			if fieldID(t, item) == lateID {
				t.Fatal("late admission crossed saved snapshot")
			}
			total++
		}
		if page.Page.NextCursor == nil {
			break
		}
		o.Cursor = *page.Page.NextCursor
	}
	if total != 3 {
		t.Fatalf("saved snapshot rows %d", total)
	}
}
