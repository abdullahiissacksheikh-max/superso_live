package brokercap

import (
	"context"
	"database/sql"
)

type transactionKey struct{}

// WithTransaction supplies current key-policy providers the caller's existing
// ordered native transaction. They must not open another Core connection that
// waits behind its locks, nor commit/rollback or mutate the caller's SQL state.
func WithTransaction(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, transactionKey{}, tx)
}
func CurrentTransaction(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(transactionKey{}).(*sql.Tx)
	return tx, ok && tx != nil
}
