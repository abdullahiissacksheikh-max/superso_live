package testsupport

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"superso.io/core/internal/database"
)

// EnsurePublicUUIDExtension prepares the shared dependency of canonical admin
// migrations ONLY in the designated disposable workspace database. Callers must
// additionally retain their strict DSN guards. A database-global extension must
// not be installed into a disposable schema that cleanup later cascades away.
// Only bootstrap is locked; fixture migrations/tests remain independent.
func EnsurePublicUUIDExtension(ctx context.Context, db *database.DB) error {
	if db == nil || db.DB == nil {
		return errors.New("fixture database required")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix bool
	if e := db.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories')`).Scan(&name, &user, &unix, &port, &sockets); e != nil {
		return errors.New("fixture server metadata unavailable")
	}
	if name != "prog12_core" || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" {
		return errors.New("refusing nonfixture extension bootstrap")
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return errors.New("fixture extension transaction unavailable")
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='5s'`); e != nil {
		return errors.New("fixture bootstrap lock policy unavailable")
	}
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('superso:fixture:uuid-ossp-public',0))`); e != nil {
		return errors.New("fixture extension bootstrap busy")
	}
	var namespace string
	query := `SELECT n.nspname FROM pg_extension e JOIN pg_namespace n ON n.oid=e.extnamespace WHERE e.extname='uuid-ossp'`
	e = tx.QueryRowContext(ctx, query).Scan(&namespace)
	if errors.Is(e, sql.ErrNoRows) {
		if _, e = tx.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public`); e != nil {
			return errors.New("fixture UUID extension unavailable")
		}
		if e = tx.QueryRowContext(ctx, query).Scan(&namespace); e != nil {
			return errors.New("fixture extension namespace unavailable")
		}
	} else if e != nil {
		return errors.New("fixture extension namespace unavailable")
	}
	if namespace != "public" {
		return errors.New("fixture extension namespace unexpected; left unchanged")
	}
	if e = tx.Commit(); e != nil {
		return errors.New("fixture extension bootstrap commit failed")
	}
	return nil
}
