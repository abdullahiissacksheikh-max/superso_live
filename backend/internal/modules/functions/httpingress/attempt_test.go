package httpingress

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	functions "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projects "superso.io/core/internal/modules/project/migrations"
)

func TestAttemptCounterSQL(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, catalog := range [][]core.Migration{admin.All, projects.All, functions.All} {
		if err := core.NewRunner(db).Run(ctx, catalog); err != nil {
			t.Fatal(err)
		}
	}
	id := func(query string, args ...any) uuid.UUID {
		t.Helper()
		var value uuid.UUID
		if err := db.QueryRow(query, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('fixture@example.invalid','fixture','Fixture','fixture') RETURNING id`)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('usage','javascript','fixture',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','{}','disabled','node') RETURNING id`)
	setup := func(name string) (uuid.UUID, uuid.UUID, uuid.UUID) {
		p := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,$2,$2) RETURNING id`, owner, name)
		f := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','usage',$2,'draft') RETURNING id`, p, runtime)
		trigger := func(label string) uuid.UUID {
			return id(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision) VALUES($1,'development',$2,$3,'signed_http',true,1) RETURNING id`, p, f, label)
		}
		return p, trigger("first"), trigger("second")
	}
	project, first, second := setup("primary")
	_, other, _ := setup("secondary")
	check := func(trigger uuid.UUID, limit int, want error) {
		t.Helper()
		delay, e := ConsumeAttempt(ctx, db.DB, trigger, limit)
		if !errors.Is(e, want) || delay != 0 {
			t.Fatal(delay, e, want)
		}
	}
	check(uuid.New(), 2, ErrUnauthenticated)
	check(uuid.Nil, 2, ErrUnauthenticated)
	check(first, 0, ErrAttemptUnavailable)
	check(first, 1001, ErrAttemptUnavailable)
	var count int
	if err := db.QueryRow("SELECT count(*) FROM functions_idempotency").Scan(&count); err != nil || count != 0 {
		t.Fatal(err, count)
	}
	locker, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer locker.Rollback()
	if _, err = locker.Exec("SELECT id FROM projects WHERE id=$1 FOR UPDATE", project); err != nil {
		t.Fatal(err)
	}
	blocked, cancel := context.WithTimeout(ctx, 80*time.Millisecond)
	defer cancel()
	before := time.Now()
	if wait, err := ConsumeAttempt(blocked, db.DB, first, 3); wait != 0 || err != ErrAttemptUnavailable || time.Since(before) > time.Second {
		t.Fatal("busy project", wait, err)
	}
	if err = locker.Rollback(); err != nil {
		t.Fatal(err)
	}
	check(first, 3, nil)
	check(first, 4, ErrAttemptUnavailable)
	// Re-label the old counter to represent the preceding project environment.
	exec("UPDATE functions_idempotency SET environment='production' WHERE project_id=$1", project)
	var wg sync.WaitGroup
	var hits, limited atomic.Int32
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(trigger uuid.UUID) {
			defer wg.Done()
			delay, e := ConsumeAttempt(ctx, db.DB, trigger, 3)
			if e != nil || delay < 0 || delay > time.Minute {
				t.Error(delay, e)
				return
			}
			if delay > 0 {
				limited.Add(1)
			} else {
				hits.Add(1)
			}
		}([]uuid.UUID{first, second}[i%2])
	}
	wg.Wait()
	if hits.Load() != 2 || limited.Load() != 10 {
		t.Fatal(hits.Load(), limited.Load())
	}
	check(other, 1, nil)
	if err := db.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND environment='development' AND jsonb_array_length(response_metadata->'attempts')=3`, project).Scan(&count); err != nil || count != 1 {
		t.Fatal(err, count)
	}
	exec(`UPDATE functions_idempotency SET created_at=created_at-interval '55 seconds',response_metadata=jsonb_set(response_metadata,'{attempts,0}',to_jsonb((response_metadata->'attempts'->>0)::bigint-55000000)) WHERE project_id=$1`, project)
	delay, e := ConsumeAttempt(ctx, db.DB, first, 3)
	if e != nil || delay <= 0 || delay > 5*time.Second {
		t.Fatal(delay, e)
	}
	exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{attempts,0}',to_jsonb((response_metadata->'attempts'->>0)::bigint-5000000)), created_at=created_at-interval '5 seconds' WHERE project_id=$1`, project)
	check(first, 3, nil)
	exec(`INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,created_at,updated_at,expires_at)
 SELECT project_id,'production',actor_hash,operation,uuid_generate_v4(),request_hash,response_metadata,created_at,updated_at,expires_at FROM functions_idempotency WHERE project_id=$1`, project)
	check(first, 3, ErrAttemptUnavailable)
	exec(`DELETE FROM functions_idempotency WHERE project_id=$1 AND environment='production'`, project)
	exec(`UPDATE functions_idempotency SET operation='damaged' WHERE project_id=$1`, project)
	check(first, 3, ErrAttemptUnavailable)
	exec(`UPDATE functions_idempotency SET operation=$2 WHERE project_id=$1`, project, attemptOperation)
	exec(`UPDATE functions_idempotency SET response_metadata=response_metadata||'{"extra":false}'::jsonb WHERE project_id=$1`, project)
	check(first, 3, ErrAttemptUnavailable)
	exec(`UPDATE functions_idempotency SET response_metadata=response_metadata-'extra',actor_hash=repeat('x',64) WHERE project_id=$1`, project)
	check(first, 3, ErrAttemptUnavailable)
	exec(`UPDATE projects SET is_archived=true WHERE id=$1`, project)
	check(first, 3, ErrUnauthenticated)
	exec(`UPDATE projects SET is_archived=false WHERE id=$1`, project)
	exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, project)
	check(first, 3, ErrUnauthenticated)
}

func TestAttemptStrictWindow(t *testing.T) {
	now := time.UnixMicro(123456789)
	for _, times := range [][]int64{nil, {}, {0}, {123456790}, {123456789, 123456788}, {123456788, 123456789, 123456789}} {
		raw, _ := json.Marshal(attemptBucket{attemptSchema, 2, times})
		if _, err := decodeAttempts(raw, now, now.Add(time.Minute), now); err == nil {
			t.Fatal(times)
		}
	}
	raw, _ := json.Marshal(attemptBucket{attemptSchema, 2, []int64{123456789}})
	if _, err := decodeAttempts(raw, now, now.Add(time.Minute+time.Microsecond), now); err == nil {
		t.Fatal("expiry drift")
	}
}
