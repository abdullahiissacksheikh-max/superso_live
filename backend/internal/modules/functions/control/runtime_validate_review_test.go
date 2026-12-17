package control

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Reviewer-owned PostgreSQL proof: an old successful cache is not authority
// after current ownership changes while this request is waiting for its lock.
func TestReviewRuntimeValidationOwnerTransferBeforeReplay(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	key := uuid.New()
	req := runtimeRequest("javascript")
	if _, e := s.ValidateRuntime(ctx, p, key, req); e != nil {
		t.Fatal(e)
	}
	var nextOwner uuid.UUID
	if e := s.DB.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('runtime-review-next@example.invalid','fixture','Next','runtime-review-next') RETURNING id`).Scan(&nextOwner); e != nil {
		t.Fatal(e)
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`UPDATE projects SET developer_id=$2 WHERE id=$1`, p.ProjectID, nextOwner); e != nil {
		t.Fatal(e)
	}
	ch := make(chan error, 1)
	go func() { _, e := s.ValidateRuntime(ctx, p, key, req); ch <- e }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		var waiting bool
		if e = s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT environment,status,is_archived FROM projects%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no actual project lock wait")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if e = <-ch; !errors.Is(e, ErrNotFound) {
		t.Fatal("old owner replayed cached validation after transfer", e)
	}
	if v, e := s.ValidateRuntime(ctx, Principal{p.ProjectID, nextOwner}, key, req); e != nil || !v.Valid {
		t.Fatal("new owner cannot independently validate", v, e)
	}
}

func TestReviewRuntimeValidationCallerDeadlineDoesNotWriteCache(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	key := uuid.New()
	tx, e := s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, p.ProjectID); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	if _, e = s.ValidateRuntime(ctx, p, key, runtimeRequest("javascript")); e == nil {
		t.Fatal("blocked request ignored caller deadline")
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	var count int
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE operation='M08' AND key=$1`, key).Scan(&count); e != nil || count != 0 {
		t.Fatal("expired request cached success", count, e)
	}
}
