// Package repository is the Media Engine's persistence layer.
//
// One Store type owns every Media table. It runs either against the shared
// connection pool (internal/database) or inside a transaction (Store.Tx),
// so race-sensitive operations — admission, breakout moves, queue
// reordering — are executed atomically with row locks rather than as
// SELECT-then-INSERT sequences.
//
// Tenant rule: every query that reads a session-owned row by its own id is
// also constrained by session_id (and the session by project_id) — callers
// never get a row back merely because they know its UUID.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
)

// querier is satisfied by *sql.DB and *sql.Tx.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

// Store is the Media repository.
type Store struct {
	db *database.DB
	q  querier
}

// New returns a Store backed by the shared connection pool.
func New(db *database.DB) *Store {
	return &Store{db: db, q: db.DB}
}

// Tx runs fn inside a single database transaction. fn receives a Store bound
// to the transaction. The transaction commits when fn returns nil and rolls
// back otherwise (including on panic).
func (s *Store) Tx(ctx context.Context, fn func(tx *Store) error) (err error) {
	if _, inTx := s.q.(*sql.Tx); inTx {
		return fn(s) // already transactional — join the outer transaction
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("media: begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(&Store{db: s.db, q: tx}); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("media: commit: %w", err)
	}
	return nil
}

// ErrNotFound is returned by single-row reads that match nothing.
var ErrNotFound = errors.New("media: not found")

// ErrUniqueViolation is returned when an insert races a unique index.
var ErrUniqueViolation = errors.New("media: unique violation")

// ErrNoAvailableNode is returned when no active node is available for placement
// (AT-17: new rooms avoid draining and offline nodes).
var ErrNoAvailableNode = errors.New("media: no available node for placement")

// scanner is satisfied by *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...interface{}) error
}

// notFound maps sql.ErrNoRows to ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// isUnique reports whether err is a PostgreSQL unique_violation (23505).
func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// wrap prefixes err (unless nil/ErrNotFound) with an operation name.
func wrap(op string, err error) error {
	if err == nil || errors.Is(err, ErrNotFound) || errors.Is(err, ErrUniqueViolation) {
		return err
	}
	if isUnique(err) {
		return ErrUniqueViolation
	}
	return fmt.Errorf("media: %s: %w", op, err)
}

// clampPage normalises limit/offset.
func clampPage(limit, offset, def, max int) (int, int) {
	if limit <= 0 {
		limit = def
	}
	if limit > max {
		limit = max
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
