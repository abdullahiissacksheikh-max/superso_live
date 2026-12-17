// Package migrations applies the ordered catalog through the dedicated
// migrate command. API and worker startup verify the ledger read-only.
// Runner.Run remains for isolated module and historical schema fixtures.
package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"superso.io/core/internal/database"
)

// Migration represents a single, named, idempotent database migration.
//
// Name must be globally unique across all modules. Convention:
//
//	<module>_<NNN>_<description>
//	e.g. "admin_001_create_admins_table"
//
// SQL must be safe to inspect but should never be run twice —
// the runner guarantees it is applied at most once.
type Migration struct {
	Name string
	SQL  string
}

// Runner applies pending migrations and tracks applied ones in schema_migrations.
type Runner struct {
	db   *database.DB
	conn *sql.Conn
}

// NewRunner constructs a Runner using the application's shared DB connection.
func NewRunner(db *database.DB) *Runner {
	return &Runner{db: db}
}

// Run iterates migrations in order, skipping any that are already recorded
// in schema_migrations, and applying the rest one at a time inside individual
// transactions. Returns the first error encountered; subsequent migrations
// are not attempted.
func (r *Runner) Run(ctx context.Context, migrations []Migration) error {
	return locked(ctx, r.db.DB, func(c *sql.Conn) error {
		return (&Runner{conn: c}).runFixture(ctx, migrations)
	})
}
func (r *Runner) runFixture(ctx context.Context, migrations []Migration) error {
	if err := r.ensureTable(ctx); err != nil {
		return fmt.Errorf("migrations: cannot create schema_migrations table: %w", err)
	}

	for _, m := range migrations {
		applied, err := r.isApplied(ctx, m.Name)
		if err != nil {
			return fmt.Errorf("migrations: checking %q: %w", m.Name, err)
		}
		if applied {
			slog.Debug("migration already applied — skipping", "migration", m.Name)
			continue
		}

		slog.Info("applying migration", "migration", m.Name)
		if err := r.apply(ctx, m); err != nil {
			return fmt.Errorf("migrations: applying %q: %w", m.Name, err)
		}
		slog.Info("migration applied successfully", "migration", m.Name)
	}

	return nil
}

// ensureTable creates schema_migrations if it does not already exist.
// Safe to call on every startup.
func (r *Runner) ensureTable(ctx context.Context) error {
	_, err := r.conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id         BIGSERIAL    PRIMARY KEY,
			name       VARCHAR(255) NOT NULL UNIQUE,
			applied_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

// isApplied returns true when the named migration is already in schema_migrations.
func (r *Runner) isApplied(ctx context.Context, name string) (bool, error) {
	var exists bool
	err := r.conn.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name = $1)`,
		name,
	).Scan(&exists)
	return exists, err
}

// apply executes a single migration inside a transaction.
// Both the migration SQL and the schema_migrations INSERT succeed or both
// roll back, so the database is never left in a partially-migrated state.
func (r *Runner) apply(ctx context.Context, m Migration) error {
	tx, err := r.conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck — intentional best-effort rollback

	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return fmt.Errorf("execute migration SQL: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (name) VALUES ($1)`, m.Name,
	); err != nil {
		return fmt.Errorf("record migration in schema_migrations: %w", err)
	}

	if err := held(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}
