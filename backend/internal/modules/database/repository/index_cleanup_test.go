package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

type cleanupDriver struct {
	failure        string
	wait           bool
	opened, closed atomic.Int32
}
type cleanupConnection struct{ owner *cleanupDriver }

func (d *cleanupDriver) Open(string) (driver.Conn, error) {
	d.opened.Add(1)
	return &cleanupConnection{d}, nil
}
func (c *cleanupConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected statement preparation")
}
func (c *cleanupConnection) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected transaction")
}
func (c *cleanupConnection) Close() error { c.owner.closed.Add(1); return nil }
func (c *cleanupConnection) ExecContext(ctx context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if c.owner.failure != "" && strings.Contains(query, c.owner.failure) {
		if c.owner.wait {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return nil, errors.New("synthetic session cleanup failure")
	}
	return driver.RowsAffected(1), nil
}
func TestIndexCleanupDiscardsFailedSessionsAndRetainsHealthySessions(t *testing.T) {
	for _, scenario := range []struct {
		name, failure string
		reset, wait   bool
	}{{name: "healthy"}, {name: "unlock-error", failure: "pg_advisory_unlock"}, {name: "reset-error", failure: "SET lock_timeout", reset: true}, {name: "deadline", failure: "pg_advisory_unlock", wait: true}} {
		t.Run(scenario.name, func(t *testing.T) {
			d := &cleanupDriver{failure: scenario.failure, wait: scenario.wait}
			name := "index-cleanup-" + uuid.NewString()
			sql.Register(name, d)
			db, err := sql.Open(name, "")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			conn, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			started := time.Now()
			if scenario.reset {
				resetIndexSession(conn)
			} else {
				unlockIndexSession(conn, "synthetic-job")
			}
			if time.Since(started) > indexCleanupTimeout+time.Second {
				t.Fatal("cleanup did not honor its independent deadline")
			}
			if scenario.failure != "" {
				if d.closed.Load() != 1 {
					t.Fatal("failed session returned to the pool")
				}
				if _, err = conn.ExecContext(context.Background(), "SELECT 1"); !errors.Is(err, sql.ErrConnDone) {
					t.Fatalf("failed session remains usable: %v", err)
				}
			} else if d.closed.Load() != 0 {
				t.Fatal("healthy session was discarded")
			}
			conn.Close()
			next, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			next.Close()
			want := int32(1)
			if scenario.failure != "" {
				want = 2
			}
			if d.opened.Load() != want {
				t.Fatal("wrong session reuse/discard behavior")
			}
		})
	}
}
