package control

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/limits"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

func TestProjectQuotaCASReplayAndLiveReservationFloor(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	var owner, pid uuid.UUID
	if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('quota@example.invalid','fixture','Quota','quota') RETURNING id`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Quota','quota') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	s := &Store{DB: db.DB}
	p := Principal{pid, owner}
	q, e := s.GetQuotas(ctx, p)
	if e != nil || q.Revision != 1 || q.MaxConcurrency != limits.DefaultConcurrency || q.StorageBytes != 0 {
		t.Fatal("effective initial quota", q, e)
	}
	var rows int
	if e = db.QueryRow(`SELECT count(*) FROM functions_quotas`).Scan(&rows); e != nil || rows != 0 {
		t.Fatal("GET materialized domain metadata")
	}
	if _, e = s.GetQuotas(ctx, Principal{pid, uuid.New()}); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign owner", e)
	}
	key := uuid.New()
	req := QuotaPut{MaxConcurrency: 3, MaxQueue: 50, MaxStorageBytes: limits.DefaultStorageBytes, ExpectedRevision: 1}
	first, e := s.PutQuotas(ctx, p, key, req)
	if e != nil || first.Revision != 2 || first.MaxConcurrency != 3 {
		t.Fatal("put quota", e)
	}
	var wg sync.WaitGroup
	out := make(chan error, 2)
	for _, count := range []int{2, 4} {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, e := s.PutQuotas(ctx, p, uuid.New(), QuotaPut{MaxConcurrency: n, MaxQueue: 40, MaxStorageBytes: limits.DefaultStorageBytes, ExpectedRevision: 2})
			out <- e
		}(count)
	}
	wg.Wait()
	close(out)
	pass, conflict := 0, 0
	for e := range out {
		if e == nil {
			pass++
		} else if errors.Is(e, ErrConflict) {
			conflict++
		} else {
			t.Fatal(e)
		}
	}
	if pass != 1 || conflict != 1 {
		t.Fatal("quota CAS race")
	}
	replay, e := s.PutQuotas(ctx, p, key, req)
	if e != nil || replay != first {
		t.Fatal("quota replay changed", e)
	}
	changed := req
	changed.MaxQueue = 10
	if _, e = s.PutQuotas(ctx, p, key, changed); !errors.Is(e, ErrConflict) {
		t.Fatal("changed replay accepted", e)
	}
	if _, e = db.Exec(`UPDATE functions_quotas SET running=2,queued=4,storage_bytes=1048576,reserved_storage_bytes=1048576,environment='production' WHERE project_id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	for _, r := range []QuotaPut{{1, 40, limits.DefaultStorageBytes, 3}, {4, 3, limits.DefaultStorageBytes, 3}, {4, 40, limits.MinStorageBytes, 3}} {
		if _, e = s.PutQuotas(ctx, p, uuid.New(), r); !errors.Is(e, ErrConflict) {
			t.Fatal("lowered below in-flight reserve", e)
		}
	}
	current, e := s.GetQuotas(ctx, p)
	if e != nil || current.Revision != 3 || current.Running != 2 || current.Queued != 4 || current.StorageBytes != 1048576 {
		t.Fatal("historical label reset quota", current, e)
	}
	current, e = s.PutQuotas(ctx, p, uuid.New(), QuotaPut{4, 40, limits.DefaultStorageBytes, 3})
	if e != nil || current.Revision != 4 {
		t.Fatal("valid policy change", e)
	}
	var reserved int64
	var env string
	if e = db.QueryRow(`SELECT reserved_storage_bytes,environment FROM functions_quotas WHERE project_id=$1`, pid).Scan(&reserved, &env); e != nil || reserved != 1048576 || env != "development" {
		t.Fatal("policy changed held allocation", e)
	}
	if _, e = db.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, pid); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutQuotas(ctx, p, uuid.New(), QuotaPut{4, 40, limits.DefaultStorageBytes, 4}); !errors.Is(e, ErrConflict) {
		t.Fatal("quota mutation bypassed delete fence", e)
	}
	if _, e = s.GetQuotas(ctx, p); e != nil {
		t.Fatal("diagnostic read unexpectedly blocked", e)
	}
}
func TestQuotaPolicyBounds(t *testing.T) {
	for _, q := range []QuotaPut{{0, 100, limits.DefaultStorageBytes, 1}, {5, 100, limits.DefaultStorageBytes, 1}, {2, 101, limits.DefaultStorageBytes, 1}, {2, 100, limits.MinStorageBytes - 1, 1}, {2, 100, limits.DefaultStorageBytes + 1, 1}, {2, 100, limits.DefaultStorageBytes, 0}} {
		if !errors.Is(q.validate(), ErrInvalid) {
			t.Fatal("invalid policy allowed", q)
		}
	}
	if _, e := (*Store)(nil).GetQuotas(context.Background(), Principal{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
