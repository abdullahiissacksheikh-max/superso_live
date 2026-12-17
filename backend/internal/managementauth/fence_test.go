package managementauth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPGTransactionalGrantFenceSerializesRevocation(t *testing.T) {
	s, pid, actor, _ := authFixture(t)
	ctx := context.Background()
	token := approvedToken(t, s, pid, actor, "127.0.0.1")
	g, e := s.authenticate(ctx, token.AccessToken, "127.0.0.1")
	if e != nil {
		t.Fatal(e)
	}
	if tx, e := s.db.BeginTx(ctx, nil); e != nil {
		t.Fatal(e)
	} else {
		if e = s.FenceGrantTx(ctx, tx, g.ID, pid, actor, g.Scopes); errorCode(e) != "MANAGEMENT_UNAVAILABLE" {
			t.Fatal("missing transactional owner wiring must fail closed")
		}
		tx.Rollback()
	}
	s.opt.CurrentOwnerTx = func(ctx context.Context, tx *sql.Tx, p, a uuid.UUID, version int64) error {
		var current int64
		var active, projectActive bool
		e := tx.QueryRowContext(ctx, `SELECT a.version,a.active,p.active FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.id=$1 AND a.id=$2 FOR SHARE OF a,p`, p, a).Scan(&current, &active, &projectActive)
		if e != nil {
			return e
		}
		if current != version || !active || !projectActive {
			return errors.New("owner unavailable")
		}
		return nil
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = s.FenceGrantTx(ctx, tx, g.ID, pid, actor, g.Scopes); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		done <- s.Revoke(c, pid, actor, g.ID, false, "fence-revoke")
	}()
	// An unscheduled goroutine can outlast a fixed sleep. Require PostgreSQL
	// to observe an actual wait on this transaction in the private fixture.
	observe, stop := context.WithTimeout(ctx, 2*time.Second)
	defer stop()
	for {
		var waiting bool
		if err := tx.QueryRowContext(observe, `SELECT EXISTS(
    SELECT 1 FROM pg_locks
    WHERE NOT granted AND pid<>pg_backend_pid()
    AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
			t.Fatal("fixture lock witness unavailable", err)
		}
		if waiting {
			break
		}
		select {
		case e := <-done:
			t.Fatalf("revoke escaped held delegation fence: %v", e)
		case <-observe.Done():
			t.Fatal("revocation never reached the held grant")
		case <-time.After(5 * time.Millisecond):
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("revocation did not complete after commit")
	}
	if _, e = s.authenticate(ctx, token.AccessToken, "127.0.0.1"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal("revoked grant accepted")
	}
	after, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer after.Rollback()
	if err = s.FenceGrantTx(ctx, after, g.ID, pid, actor, g.Scopes); errorCode(err) != "MANAGEMENT_REVOKED" {
		t.Fatal("previously authorized grant still permitted a mutation")
	}
}
