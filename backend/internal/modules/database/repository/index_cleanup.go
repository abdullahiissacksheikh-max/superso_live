package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
	"time"
)

const indexCleanupTimeout = 2 * time.Second

// Cleanup must remain bounded even after the caller's build context expires.
// A connection whose session cleanup fails cannot return to the pool carrying
// an advisory lock or altered timeout settings. ErrBadConn discards its session.
func cleanupIndexSession(conn *sql.Conn, statement string, args ...any) {
	ctx, cancel := context.WithTimeout(context.Background(), indexCleanupTimeout)
	defer cancel()
	if _, err := conn.ExecContext(ctx, statement, args...); err != nil {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}
func unlockIndexSession(conn *sql.Conn, key string) {
	cleanupIndexSession(conn, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key)
}
func resetIndexSession(conn *sql.Conn) {
	cleanupIndexSession(conn, `SET lock_timeout=0;SET statement_timeout=0`)
}

// dropIndexArtifact is shared by normal retirement and parent maintenance.
// Callers bind names/generations before entry; only indexes on db_documents may
// be removed. No prefix scan, CASCADE or arbitrary relation deletion is allowed.
func dropIndexArtifact(ctx context.Context, conn *sql.Conn, schema, name string) error {
	stmt, err := boundDropStatement(ctx, conn, schema, name)
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, stmt)
	return err
}
func boundDropStatement(ctx context.Context, conn *sql.Conn, schema, name string) (string, error) {
	var exists, bound bool
	if err := conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname=$2),EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname=$2 AND i.indrelid=to_regclass(quote_ident($1)||'.db_documents'))`, schema, name).Scan(&exists, &bound); err != nil {
		return "", err
	}
	if exists && !bound {
		return "", model.ErrIndexRecoveryRequired
	}
	return `DROP INDEX CONCURRENTLY IF EXISTS ` + indexengine.QuoteIdentifier(schema) + "." + indexengine.QuoteIdentifier(name), nil
}
